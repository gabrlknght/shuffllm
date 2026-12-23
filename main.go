package main

import (
	"database/sql"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	_ "modernc.org/sqlite" // pure Go: no C compiler needed, cross-compiles anywhere
)

//go:embed static
var staticFiles embed.FS

// version is set at release build time: -ldflags "-X main.version=v1.2.3"
var version = "dev"

const (
	appDirName = "shuffllm"
)

// legacyDirNames are the app's data folders under earlier names, newest
// first: LLM Deckbuilder, and before that LLM Model Deck.
var legacyDirNames = []string{"llm-deckbuilder", "llm-model-deck"}

// defaultDataDir: DB_DIR if set (Docker sets /data — unaffected by renames),
// else the OS's per-user data directory, e.g. ~/.local/share/shuffllm
// on Linux, ~/Library/Application Support/shuffllm on macOS,
// %AppData%\shuffllm on Windows.
func defaultDataDir() string {
	if d := os.Getenv("DB_DIR"); d != "" {
		return d
	}
	base := ""
	if runtime.GOOS == "linux" {
		if x := os.Getenv("XDG_DATA_HOME"); x != "" {
			base = x
		} else if home, err := os.UserHomeDir(); err == nil {
			base = filepath.Join(home, ".local", "share")
		}
	}
	if base == "" {
		if d, err := os.UserConfigDir(); err == nil {
			base = d
		}
	}
	if base == "" {
		return "."
	}
	current := filepath.Join(base, appDirName)
	for _, name := range legacyDirNames {
		if d := migrateDataDir(filepath.Join(base, name), current); d != current {
			return d // the move failed: keep using that old folder
		}
		if _, err := os.Stat(current); err == nil {
			return current
		}
	}
	return current
}

// migrateDataDir moves the pre-rename data folder to the new name, once.
// Never overwrites: if both exist the new one wins and the old is left alone.
// If the move fails, keep using the old folder rather than starting empty.
func migrateDataDir(legacy, current string) string {
	if _, err := os.Stat(current); err == nil {
		return current
	}
	if _, err := os.Stat(legacy); err != nil {
		return current // nothing to migrate
	}
	if err := os.Rename(legacy, current); err != nil {
		log.Printf("data dir: couldn't move %s to %s (%v), still using the old folder", legacy, current, err)
		return legacy
	}
	log.Printf("data dir: moved %s to %s", legacy, current)
	return current
}

type Model struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Provider  string    `json:"provider"`
	Quant     string    `json:"quant"`
	SizeGB    float64   `json:"size_gb"`
	Rating    int       `json:"rating"`
	Approved  *bool     `json:"approved"`
	Notes     string    `json:"notes"`
	Category  string    `json:"category"`
	Emoji     string    `json:"emoji"`
	Caps      []string  `json:"caps"`       // vision, thinking, coding, reasoning
	SeedKey   string    `json:"seed_key"`   // where an imported card came from (read-only)
	ModelPath string    `json:"model_path"` // its model file, if known (read-only; "host:port:/path" if remote)
	Maker     string    `json:"maker"`      // who made it (qwen, gemma...): "" = recognise from the name, "none" = no maker
	Art       string    `json:"art"`        // card art: "" = the maker's logo when known, "emoji" = the emoji
	Reach     string    `json:"reach"`      // "frontier" (a cloud model), "local", or "" = decide from the card (hand-added Claude, GPT, Gemini are frontier)
	Tier      string    `json:"tier"`       // S A B C D E F, or "" for none (grading.go)
	LadderPos int       `json:"ladder_pos"` // its place within its row on the Tiers view, left to right; 0 = not placed by hand
	CopyOf    string    `json:"copy_of"`    // a duplicated card: which model it stands for (its original's seed_key, or "name:" + its name); set once
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// modelColumns and scanTargets keep every card query reading the same fields.
const modelColumns = "id,name,provider,quant,size_gb,rating,approved,notes,category,COALESCE(emoji,''),COALESCE(caps,''),COALESCE(seed_key,''),COALESCE(model_path,''),COALESCE(maker,''),COALESCE(art,''),COALESCE(reach,''),COALESCE(tier,''),COALESCE(ladder_pos,0),COALESCE(copy_of,''),created_at,updated_at"

// capsScanner reads the comma-separated caps column into a slice.
type capsScanner struct{ dst *[]string }

func (c capsScanner) Scan(v interface{}) error {
	var s string
	switch x := v.(type) {
	case string:
		s = x
	case []byte:
		s = string(x)
	}
	*c.dst = splitCaps(s)
	return nil
}

func (m *Model) scanTargets() []interface{} {
	return []interface{}{&m.ID, &m.Name, &m.Provider, &m.Quant, &m.SizeGB, &m.Rating, &m.Approved, &m.Notes, &m.Category, &m.Emoji, capsScanner{&m.Caps}, &m.SeedKey, &m.ModelPath, &m.Maker, &m.Art, &m.Reach, &m.Tier, &m.LadderPos, &m.CopyOf, &m.CreatedAt, &m.UpdatedAt}
}

type ReviewRequest struct {
	Name     string   `json:"name"`
	Provider string   `json:"provider"`
	Quant    string   `json:"quant"`
	SizeGB   float64  `json:"size_gb"`
	Rating   int      `json:"rating"`
	Approved *bool    `json:"approved"`
	Notes    string   `json:"notes"`
	Category string   `json:"category"`
	Emoji    string   `json:"emoji"`
	Caps     []string `json:"caps"`
	Maker    *string  `json:"maker"`   // nil: leave as it is
	Art      *string  `json:"art"`     // nil: leave as it is
	Reach    *string  `json:"reach"`   // nil: leave as it is
	Tier     *string  `json:"tier"`    // nil: leave as it is; "" clears it
	CopyOf   string   `json:"copy_of"` // only read when a card is created
}

// cleanMaker keeps a maker id to the form makers.js uses (or "none").
func cleanMaker(p *string) interface{} {
	if p == nil {
		return nil
	}
	s := strings.ToLower(strings.TrimSpace(*p))
	if len(s) > 32 {
		return ""
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
			return ""
		}
	}
	return s
}

// cleanReach keeps a card's reach to "frontier", "local" or "" (decide from the card).
func cleanReach(p *string) interface{} {
	if p == nil {
		return nil
	}
	if *p == "frontier" || *p == "local" {
		return *p
	}
	return ""
}

func cleanArt(p *string) interface{} {
	if p == nil {
		return nil
	}
	if *p == "emoji" {
		return "emoji"
	}
	return ""
}

func openDB() *sql.DB {
	dbDir := defaultDataDir()
	// Owner-only: the database holds saved API keys.
	if err := os.MkdirAll(dbDir, 0700); err != nil {
		log.Fatalf("data dir %s: %v", dbDir, err)
	}
	dbPath := filepath.Join(dbDir, "models.db")
	log.Printf("database: %s", dbPath)

	// Migrate: if old relative path exists, copy it to the new location
	oldPath := "./models.db"
	if _, err := os.Stat(oldPath); err == nil {
		if _, err := os.Stat(dbPath); os.IsNotExist(err) {
			data, err := os.ReadFile(oldPath)
			if err != nil {
				log.Fatalf("migration: read %s: %v", oldPath, err)
			}
			os.MkdirAll(dbDir, 0700)
			if err := os.WriteFile(dbPath, data, 0644); err != nil {
				log.Fatalf("migration: write %s: %v", dbPath, err)
			}
			os.Rename(oldPath, oldPath+".migrated")
		} else {
			log.Printf("migration skipped: %s already exists, leaving %s untouched", dbPath, oldPath)
		}
	}

	db, err := sql.Open("sqlite", "file:"+dbPath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		log.Fatal(err)
	}
	db.Exec(`CREATE TABLE IF NOT EXISTS models (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		provider TEXT DEFAULT '',
		quant TEXT DEFAULT '',
		size_gb REAL DEFAULT 0,
		rating INTEGER DEFAULT 0 CHECK(rating BETWEEN 0 AND 5),
		approved INTEGER DEFAULT NULL,
		notes TEXT DEFAULT '',
		category TEXT DEFAULT 'general',
		emoji TEXT DEFAULT '',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)
	// Migrate: add columns introduced after the first release (no-op if present)
	for _, col := range []string{"emoji TEXT DEFAULT ''", "seed_key TEXT DEFAULT NULL", "model_path TEXT DEFAULT NULL", "caps TEXT DEFAULT NULL", "maker TEXT DEFAULT NULL", "art TEXT DEFAULT NULL", "reach TEXT DEFAULT NULL", "tier TEXT DEFAULT NULL", "ladder_pos INTEGER DEFAULT NULL", "copy_of TEXT DEFAULT NULL"} {
		if _, err := db.Exec("ALTER TABLE models ADD COLUMN " + col); err != nil && !strings.Contains(err.Error(), "duplicate column") {
			log.Println("column migration:", err)
		}
	}
	migrateSeedKeys(db)
	backfillCaps(db)
	migrateSources(db)
	fixIPLabels(db)
	migrateHistory(db)
	migrateSettings(db)
	// Imported cards you delete are remembered so Import doesn't bring them back.
	db.Exec(`CREATE TABLE IF NOT EXISTS deleted_imports (key TEXT PRIMARY KEY, name TEXT, deleted_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP)`)

	// Owner-only data (it holds saved API keys). Done after setup, once SQLite
	// has created the files. Docker's /data volume is private to the container.
	if dbDir != "/data" {
		os.Chmod(dbDir, 0700)
	}
	for _, f := range []string{dbPath, dbPath + "-wal", dbPath + "-shm"} {
		os.Chmod(f, 0600)
	}
	return db
}

func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func handleModels(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			rows, err := db.Query("SELECT " + modelColumns + ` FROM models ORDER BY created_at DESC`)
			if err != nil {
				writeJSON(w, 500, map[string]string{"error": err.Error()})
				return
			}
			defer rows.Close()
			models := []Model{}
			for rows.Next() {
				var m Model
				if err := rows.Scan(m.scanTargets()...); err != nil {
					log.Println("scan model:", err)
					continue
				}
				models = append(models, m)
			}
			if isViewer(r) {
				for i := range models {
					models[i] = forViewer(models[i])
				}
			}
			writeJSON(w, 200, models)

		case "POST":
			var req ReviewRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeJSON(w, 400, map[string]string{"error": "invalid JSON"})
				return
			}
			if req.Name == "" {
				writeJSON(w, 400, map[string]string{"error": "name is required"})
				return
			}
			var approved *int
			if req.Approved != nil {
				v := 0
				if *req.Approved {
					v = 1
				}
				approved = &v
			}
			res, err := db.Exec(`INSERT INTO models(name,provider,quant,size_gb,rating,approved,notes,category,emoji,caps,maker,art,reach,tier,copy_of) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
				req.Name, req.Provider, req.Quant, req.SizeGB, req.Rating, approved, req.Notes, cleanCategory(req.Category), req.Emoji, joinCaps(req.Caps), cleanMaker(req.Maker), cleanArt(req.Art), cleanReach(req.Reach), nullTier(req.Tier), req.CopyOf)
			if err != nil {
				writeJSON(w, 500, map[string]string{"error": err.Error()})
				return
			}
			id, _ := res.LastInsertId()
			logHistory(db, id, req.Name, "added", "")
			logChanges(db, id, req.Name, nil, 0, "", req.Approved, req.Rating, derefTier(req.Tier, ""))
			var m Model
			db.QueryRow("SELECT "+modelColumns+` FROM models WHERE id=?`, id).Scan(m.scanTargets()...)
			writeJSON(w, 201, m)

		default:
			writeJSON(w, 405, map[string]string{"error": "method not allowed"})
		}
	}
}

func handleModel(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/api/models/")
		if idStr == "" {
			writeJSON(w, 400, map[string]string{"error": "id required"})
			return
		}
		var id int64
		fmt.Sscanf(idStr, "%d", &id)

		switch r.Method {
		case "GET":
			var m Model
			err := db.QueryRow("SELECT "+modelColumns+` FROM models WHERE id=?`, id).
				Scan(m.scanTargets()...)
			if err == sql.ErrNoRows {
				writeJSON(w, 404, map[string]string{"error": "not found"})
				return
			}
			if isViewer(r) {
				m = forViewer(m)
			}
			writeJSON(w, 200, m)

		case "PUT":
			var req ReviewRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeJSON(w, 400, map[string]string{"error": "invalid JSON"})
				return
			}
			var approved *int
			if req.Approved != nil {
				v := 0
				if *req.Approved {
					v = 1
				}
				approved = &v
			}
			var before Model
			if err := db.QueryRow("SELECT "+modelColumns+` FROM models WHERE id=?`, id).Scan(before.scanTargets()...); err == sql.ErrNoRows {
				writeJSON(w, 404, map[string]string{"error": "not found"})
				return
			}
			_, err := db.Exec(`UPDATE models SET name=?,provider=?,quant=?,size_gb=?,rating=?,approved=?,notes=?,category=?,emoji=?,caps=?,
				maker=COALESCE(?,maker),art=COALESCE(?,art),reach=COALESCE(?,reach),tier=CASE WHEN ? THEN ? ELSE tier END,updated_at=CURRENT_TIMESTAMP WHERE id=?`,
				req.Name, req.Provider, req.Quant, req.SizeGB, req.Rating, approved, req.Notes, cleanCategory(req.Category), req.Emoji, joinCaps(req.Caps),
				cleanMaker(req.Maker), cleanArt(req.Art), cleanReach(req.Reach), req.Tier != nil, nullTier(req.Tier), id)
			if err != nil {
				writeJSON(w, 500, map[string]string{"error": err.Error()})
				return
			}
			logChanges(db, id, req.Name, before.Approved, before.Rating, before.Tier, req.Approved, req.Rating, derefTier(req.Tier, before.Tier))
			writeJSON(w, 200, map[string]string{"status": "ok"})

		case "DELETE":
			var name, seedKey, modelPath string
			err := db.QueryRow(`SELECT name, COALESCE(seed_key,''), COALESCE(model_path,'') FROM models WHERE id=?`, id).Scan(&name, &seedKey, &modelPath)
			if err == sql.ErrNoRows {
				writeJSON(w, 404, map[string]string{"error": "not found"})
				return
			} else if err != nil {
				writeJSON(w, 500, map[string]string{"error": err.Error()})
				return
			}
			if _, err := db.Exec("DELETE FROM models WHERE id=?", id); err != nil {
				writeJSON(w, 500, map[string]string{"error": err.Error()})
				return
			}
			// ?gone=1: removed because its model is gone from the system, so
			// don't hide it from Import: reinstalling it brings the card back
			detail := ""
			if r.URL.Query().Get("gone") == "1" {
				detail = "gone"
			} else {
				rememberDeleted(db, name, seedKey, modelPath)
			}
			logHistory(db, id, name, "deleted", detail)
			writeJSON(w, 200, map[string]string{"status": "deleted"})

		default:
			writeJSON(w, 405, map[string]string{"error": "method not allowed"})
		}
	}
}

// handleRestore re-creates a deleted card exactly as it was (for undo),
// including where it was imported from, and forgets that it was deleted so
// Import treats it normally again.
func handleRestore(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	var m Model
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil || m.Name == "" {
		writeJSON(w, 400, map[string]string{"error": "invalid card"})
		return
	}
	var approved interface{}
	if m.Approved != nil {
		approved = 0
		if *m.Approved {
			approved = 1
		}
	}
	nullable := func(s string) interface{} {
		if s == "" {
			return nil
		}
		return s
	}
	created := m.CreatedAt
	if created.IsZero() {
		created = time.Now()
	}
	var ladderPos interface{}
	if m.LadderPos > 0 {
		ladderPos = m.LadderPos
	}
	res, err := db.Exec(`INSERT INTO models(name,provider,quant,size_gb,rating,approved,notes,category,emoji,caps,seed_key,model_path,maker,art,reach,tier,ladder_pos,copy_of,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		m.Name, m.Provider, m.Quant, m.SizeGB, m.Rating, approved, m.Notes, cleanCategory(m.Category), m.Emoji, joinCaps(m.Caps),
		nullable(m.SeedKey), nullable(m.ModelPath), cleanMaker(&m.Maker), cleanArt(&m.Art), cleanReach(&m.Reach), nullTier(&m.Tier), ladderPos, m.CopyOf, created)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	db.Exec(`DELETE FROM deleted_imports WHERE key IN (?, ?)`, "key:"+m.SeedKey, "path:"+m.ModelPath)
	id, _ := res.LastInsertId()
	relinkHistory(db, m.ID, id)
	var out Model
	db.QueryRow("SELECT "+modelColumns+` FROM models WHERE id=?`, id).
		Scan(out.scanTargets()...)
	writeJSON(w, 201, out)
}

func handleStats(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var total, approvedCount, rejectedCount int
		db.QueryRow("SELECT COUNT(*) FROM models").Scan(&total)
		db.QueryRow("SELECT COUNT(*) FROM models WHERE approved=1").Scan(&approvedCount)
		db.QueryRow("SELECT COUNT(*) FROM models WHERE approved=0").Scan(&rejectedCount)

		var avgRating float64
		db.QueryRow("SELECT COALESCE(AVG(rating),0) FROM models WHERE rating > 0").Scan(&avgRating)

		type catStat struct {
			Category string `json:"category"`
			Count    int    `json:"count"`
		}
		cats := []catStat{}
		rows, err := db.Query("SELECT category, COUNT(*) FROM models GROUP BY category ORDER BY COUNT(*) DESC")
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		defer rows.Close()
		for rows.Next() {
			var c catStat
			rows.Scan(&c.Category, &c.Count)
			cats = append(cats, c)
		}

		writeJSON(w, 200, map[string]interface{}{
			"total":      total,
			"approved":   approvedCount,
			"rejected":   rejectedCount,
			"unreviewed": total - approvedCount - rejectedCount,
			"avg_rating": avgRating,
			"categories": cats,
		})
	}
}

func main() {
	noBrowser := flag.Bool("no-browser", false, "don't open a browser (same as NO_BROWSER=1)")
	showVersion := flag.Bool("version", false, "print the version and exit")
	appFlag := flag.Bool("app", false, "quit a few minutes after the last browser tab closes\n(automatic for the macOS app)")
	useBrowser := flag.Bool("browser", false, "open in your default browser instead of the app's own window\n(same as APP_WINDOW=0)")
	serve := flag.Bool("serve", false, "run as a server for your network: no window, listens on all\naddresses (unless HOST is set), other devices sign in with the access key")
	asService := flag.Bool("service", false, "how an installed service starts it (--serve, in the background)")
	installSvc := flag.Bool("install-service", false, "keep it running in the background, reachable from your network,\nstarting when you log in (no sudo)")
	uninstallSvc := flag.Bool("uninstall-service", false, "remove that service (keeps your cards)")
	var install, uninstall *bool
	if runtime.GOOS == "linux" {
		install = flag.Bool("install", false, "add to your app menu (copies the program to ~/.local/bin)")
		uninstall = flag.Bool("uninstall", false, "remove from your app menu (keeps your cards)")
	}
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "ShuffLLM %s: your local LLMs, rated and tidy.\n\n", version)
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [flags]\n\nFlags:\n", filepath.Base(os.Args[0]))
		flag.PrintDefaults()
		fmt.Fprintln(flag.CommandLine.Output(), "\nEnvironment: PORT (9876), HOST (127.0.0.1), ACCESS_KEY, VIEW_KEY, ALLOW_OPEN_NETWORK,\nALLOW_PUBLIC_SOURCES, DB_DIR, OLLAMA_URL, LMSTUDIO_URL, OPENAI_ENDPOINTS, MODEL_DIRS,\nGGUF_SCAN, SEED_INI, SCAN=off, SOURCES_LOCKED, READ_ONLY, UPDATE_CHECK. The README explains each.")
		fmt.Fprintln(flag.CommandLine.Output(), "\nFree, open-source software (GPLv3), provided as is, without warranty of any kind.\nYou use it at your own risk; its author, Avik Nandy, and Harbinger Industries\nare not liable for any damage or loss that results.")
	}
	flag.Parse()
	if *showVersion {
		fmt.Println("shuffllm", version)
		return
	}
	if install != nil && (*install || *uninstall) {
		run := installDesktop
		if *uninstall {
			run = uninstallDesktop
		}
		if err := run(); err != nil {
			fmt.Fprintln(os.Stderr, "✗", err)
			os.Exit(1)
		}
		return
	}
	if *installSvc || *uninstallSvc {
		do := installService
		if *uninstallSvc {
			do = uninstallService
		}
		if err := do(); err != nil {
			fmt.Fprintln(os.Stderr, "✗", err)
			os.Exit(1)
		}
		return
	}
	if *asService {
		*serve = true
		backgroundService()
	}
	appMode := (*appFlag || inAppBundle()) && !*serve
	if appMode {
		startAppLog()
	}

	// Local-only by default. Docker sets HOST=0.0.0.0 inside the container
	// (compose still publishes the port on 127.0.0.1 only).
	host := os.Getenv("HOST")
	if host == "" {
		host = "127.0.0.1"
		if *serve {
			host = "0.0.0.0"
		}
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "9876"
	}
	publicPort := os.Getenv("PUBLIC_PORT")
	if publicPort == "" {
		publicPort = port
	}
	url := "http://localhost:" + publicPort
	openUI := shouldOpenBrowser(*noBrowser) && !*serve
	// macOS opens the window only in a browser you don't browse with (see
	// findAppBrowser); with none installed, a tab.
	appURL, useWindow = url, !*useBrowser && os.Getenv("APP_WINDOW") != "0"
	if useWindow && openUI && findAppBrowser() == nil {
		useWindow = false // a tab: app mode watches its pages instead
	}
	serving = *serve

	// Claim the port before touching the database. If it's taken by another
	// copy of this app (e.g. launched twice), just show that one.
	ln, err := net.Listen("tcp", net.JoinHostPort(host, port))
	if err != nil {
		base := "http://127.0.0.1:" + port
		running, ok := runningVersion(base)
		if ok && running == version {
			fmt.Printf("ShuffLLM is already running at %s\n", url)
			if openUI {
				if runningServes(base) { // the service: open a window from here, it has none
					openWindowFor(url)
				} else if !askRunningToShow(base) {
					openBrowser(url)
				}
			}
			return
		}
		// Started from its icon after an upgrade: the old copy has no
		// terminal to quit from, and this one's warning would go unseen. Ask
		// it to step aside, then start in its place (its open tab reloads
		// into this version).
		if ok && appMode && takeOver(base, port, running) {
			ln, err = net.Listen("tcp", net.JoinHostPort(host, port))
		}
		if err != nil && ok {
			// Don't silently show the other version (e.g. right after an upgrade).
			who := "ShuffLLM " + running
			if running == "an older version" {
				who = "An older version of ShuffLLM"
			}
			next := "9877"
			if n, err := strconv.Atoi(port); err == nil {
				next = strconv.Itoa(n + 1)
			}
			log.Printf("⚠  %s is already running on port %s, so this copy (%s) didn't start.", who, port, version)
			fmt.Fprintf(os.Stderr, "   Quit it (Ctrl+C in its terminal, or pkill -f shuffllm) and try again,\n")
			fmt.Fprintf(os.Stderr, "   or run both at once:  PORT=%s %s\n", next, os.Args[0])
			os.Exit(1)
		}
		if err != nil {
			log.Fatalf("can't listen on %s:%s (%v). Is something else using it? Try PORT=9877", host, port, err)
		}
	}

	db := openDB()
	setupAccess(host, defaultDataDir())
	setupAudit(defaultDataDir())
	setupLockdown()
	setupIntegration(defaultDataDir())
	if !isLoopbackHost(host) {
		networkURLs = []string{}
		if _, err := os.Stat("/.dockerenv"); err != nil { // in Docker, the published port is what counts
			networkURLs = lanURLs(publicPort)
		} else {
			runMode = "docker"
		}
		if runMode == "" && *asService {
			runMode = "service"
		} else if runMode == "" && *serve {
			runMode = "serve"
		}
	}
	defer db.Close()
	// Go's built-in table lacks web fonts; serve the bundled ones correctly.
	mime.AddExtensionType(".woff2", "font/woff2")
	mime.AddExtensionType(".webmanifest", "application/manifest+json")
	static, _ := fs.Sub(staticFiles, "static")
	http.Handle("/api/", handleMiddleware(db))
	http.HandleFunc("/api/alive", handleAlive)
	http.HandleFunc("/api/events", handleEvents)
	http.HandleFunc("/api/login", handleLogin)
	http.HandleFunc("/api/network", handleNetwork)
	files := http.FileServer(http.FS(static))
	http.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Always revalidate, so a browser never shows a previous version's page.
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	}))

	if !readOnly {
		seedIfEmpty(db) // first run: import local models before the page loads
	}
	refreshDeckRevision(db) // the revision event streams start from
	go watchForUpdates(db)  // only if the owner said yes (update.go)
	quit := func() {
		closeAppWindow()
		db.Close()
		os.Exit(0)
	}
	quitApp = quit
	go func() { // Ctrl+C or a shutdown: close the app window too
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		log.Printf("quitting (%v)", <-sig)
		quit()
	}()
	fmt.Printf("ShuffLLM %s at %s\n", version, url)
	if networkURLs != nil {
		if len(networkURLs) > 0 {
			fmt.Println("   Other devices: " + strings.Join(networkURLs, "  "))
		} else {
			fmt.Println("   Other devices: this machine's address, on the port you published")
		}
		if accessKey != "" {
			fmt.Println("   Access key:    " + accessKey + "  (other devices ask for it once; saved in the data folder)")
			if _, err := os.Stat("/.dockerenv"); err == nil {
				fmt.Println("   Read it again any time:  docker compose exec shuffllm cat /data/access-key")
			}
		}
	}
	if openUI {
		go showApp(true)
		switch {
		case useWindow && findAppBrowser() != nil:
			fmt.Println("   Opening the app window. Close it to quit (or press Ctrl+C here).")
		case appMode && runtime.GOOS == "darwin":
			fmt.Println("   Opening your browser. Quits a few seconds after you close the tab.")
		case appMode:
			fmt.Println("   Opening your browser. Quits a few minutes after you close the last tab.")
		default:
			fmt.Println("   Opening your browser. Press Ctrl+C here to quit.")
		}
	}
	if appMode {
		go quitWhenIdle(func() { closeAppWindow(); db.Close() })
		if runtime.GOOS == "darwin" {
			go watchWindowPages(10 * time.Second) // the window or, by default on macOS, the tab
		}
	}
	log.Fatal(http.Serve(ln, secure(http.DefaultServeMux)))
}

func handleMiddleware(db *sql.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}

		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			defer deckMayHaveChanged(db) // tell Home Assistant and other listeners
		}
		path := r.URL.Path
		if path == "/api/scoreboard" {
			handleScoreboard(db)(w, r)
		} else if path == "/api/integration" {
			handleIntegration(w, r)
		} else if path == "/api/models" {
			handleModels(db)(w, r)
		} else if path == "/api/models/restore" && r.Method == "POST" {
			handleRestore(db, w, r)
		} else if strings.HasPrefix(path, "/api/models/") {
			handleModel(db)(w, r)
		} else if path == "/api/missing" && r.Method == "GET" {
			// Read-only: cards whose models are gone, and models with no card yet
			ch := checkChanges(db)
			writeJSON(w, 200, map[string]any{"missing": ch.Missing, "new": ch.New})
		} else if path == "/api/seed/restore" && r.Method == "POST" {
			// Bring back chosen cards you deleted earlier: forget those
			// deletions, then import again
			var req struct {
				Keys []string `json:"keys"`
			}
			if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
				writeJSON(w, 400, map[string]string{"error": "bad request"})
				return
			}
			for _, k := range req.Keys {
				if strings.HasPrefix(k, "key:") || strings.HasPrefix(k, "path:") {
					db.Exec(`DELETE FROM deleted_imports WHERE key=?`, k)
				}
			}
			writeJSON(w, 200, importModels(db))
		} else if path == "/api/seed" && r.Method == "POST" {
			// ?restore=1 forgets deleted imports first, so they come back
			if r.URL.Query().Get("restore") == "1" {
				db.Exec("DELETE FROM deleted_imports")
			}
			// {"only": [keys]} adds just those models (the page's "new models" prompt)
			var req struct {
				Only []string `json:"only"`
			}
			json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req)
			if req.Only != nil {
				only := map[string]bool{}
				for _, k := range req.Only {
					only[k] = true
				}
				writeJSON(w, 200, importModelsWith(db, importOpts{only: only}))
				return
			}
			writeJSON(w, 200, importModels(db))
		} else if path == "/api/sources" || strings.HasPrefix(path, "/api/sources/") {
			handleSources(db)(w, r)
		} else if path == "/api/version" {
			// window: this page is in the app window, so outside links go through /api/open
			v := map[string]interface{}{"app": "shuffllm", "version": version, "window": windowOpen.Load() && localRequest(r), "boot": bootID, "os": runtime.GOOS}
			// this computer's name, so the cleanup prompt can tell the AI which computer it's for
			if hn, err := os.Hostname(); err == nil && !isViewer(r) {
				v["hostname"] = hn
			}
			if isViewer(r) {
				v["role"] = "viewer"
			} else {
				v["role"] = "owner"
			}
			v["open_network"] = openNetwork     // ACCESS_KEY=off with ALLOW_OPEN_NETWORK=1: the page warns
			for k, on := range lockdownInfo() { // READ_ONLY, SOURCES_LOCKED, SCAN=off: the page hides what's refused
				v[k] = on
			}
			if localRequest(r) { // this computer's own names, so the cleanup prompt can tell "here" from another machine
				v["self"] = selfAddrs()
				// the home folder, so the cleanup prompt can give coding tools' files by full path
				if h, err := os.UserHomeDir(); err == nil {
					v["home"] = h
				}
			}
			writeJSON(w, 200, v)
		} else if path == "/api/update" {
			handleUpdate(db, w, r)
		} else if path == "/api/audit" {
			handleAudit(w, r)
		} else if path == "/api/open" {
			handleOpen(w, r)
		} else if path == "/api/quit" {
			handleQuit(w, r)
		} else if path == "/api/show" {
			handleShow(w, r)
		} else if path == "/api/stats" {
			handleStats(db)(w, r)
		} else if path == "/api/history" {
			handleHistory(db)(w, r)
		} else if path == "/api/settings" {
			handleSettings(db, w, r)
		} else if path == "/api/ladder" {
			handleLadder(db, w, r)
		} else {
			writeJSON(w, 404, map[string]string{"error": "not found"})
		}
	})
}

// forViewer hides where a model is for view-only visitors: no machine in the
// provider, no file path, and only the kind of source ("ollama:"), which the
// page needs to tell imported cards from hand-added ones.
func forViewer(m Model) Model {
	m.Provider = publicProvider(m.Provider)
	m.ModelPath = ""
	m.CopyOf = "" // can name a server's address, like seed_key
	if i := strings.Index(m.SeedKey, ":"); i >= 0 {
		m.SeedKey = m.SeedKey[:i+1]
	}
	return m
}
