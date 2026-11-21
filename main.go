package main

import (
	"database/sql"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite" // pure Go: no C compiler needed, cross-compiles anywhere
)

//go:embed static
var staticFiles embed.FS

// version is set at release build time: -ldflags "-X main.version=v1.2.3"
var version = "dev"

const (
	appDirName    = "llm-deckbuilder"
	legacyDirName = "llm-model-deck" // app's name before the rename
)

// defaultDataDir: DB_DIR if set (Docker sets /data — unaffected by renames),
// else the OS's per-user data directory, e.g. ~/.local/share/llm-deckbuilder
// on Linux, ~/Library/Application Support/llm-deckbuilder on macOS,
// %AppData%\llm-deckbuilder on Windows.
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
	return migrateDataDir(filepath.Join(base, legacyDirName), filepath.Join(base, appDirName))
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
		log.Printf("data dir: couldn't move %s → %s (%v); still using the old folder", legacy, current, err)
		return legacy
	}
	log.Printf("data dir: moved %s → %s", legacy, current)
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
	SeedKey   string    `json:"seed_key"`   // where an imported card came from (read-only)
	ModelPath string    `json:"model_path"` // its model file, if known (read-only; "host:port:/path" if remote)
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ReviewRequest struct {
	Name     string  `json:"name"`
	Provider string  `json:"provider"`
	Quant    string  `json:"quant"`
	SizeGB   float64 `json:"size_gb"`
	Rating   int     `json:"rating"`
	Approved *bool   `json:"approved"`
	Notes    string  `json:"notes"`
	Category string  `json:"category"`
	Emoji    string  `json:"emoji"`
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
	for _, col := range []string{"emoji TEXT DEFAULT ''", "seed_key TEXT DEFAULT NULL", "model_path TEXT DEFAULT NULL"} {
		if _, err := db.Exec("ALTER TABLE models ADD COLUMN " + col); err != nil && !strings.Contains(err.Error(), "duplicate column") {
			log.Println("column migration:", err)
		}
	}
	migrateSeedKeys(db)
	migrateSources(db)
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
			rows, err := db.Query(`SELECT id,name,provider,quant,size_gb,rating,approved,notes,category,COALESCE(emoji,''),COALESCE(seed_key,''),COALESCE(model_path,''),created_at,updated_at FROM models ORDER BY created_at DESC`)
			if err != nil {
				writeJSON(w, 500, map[string]string{"error": err.Error()})
				return
			}
			defer rows.Close()
			models := []Model{}
			for rows.Next() {
				var m Model
				if err := rows.Scan(&m.ID, &m.Name, &m.Provider, &m.Quant, &m.SizeGB, &m.Rating, &m.Approved, &m.Notes, &m.Category, &m.Emoji, &m.SeedKey, &m.ModelPath, &m.CreatedAt, &m.UpdatedAt); err != nil {
					log.Println("scan model:", err)
					continue
				}
				models = append(models, m)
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
			res, err := db.Exec(`INSERT INTO models(name,provider,quant,size_gb,rating,approved,notes,category,emoji) VALUES(?,?,?,?,?,?,?,?,?)`,
				req.Name, req.Provider, req.Quant, req.SizeGB, req.Rating, approved, req.Notes, cleanCategory(req.Category), req.Emoji)
			if err != nil {
				writeJSON(w, 500, map[string]string{"error": err.Error()})
				return
			}
			id, _ := res.LastInsertId()
			var m Model
			db.QueryRow(`SELECT id,name,provider,quant,size_gb,rating,approved,notes,category,COALESCE(emoji,''),COALESCE(seed_key,''),COALESCE(model_path,''),created_at,updated_at FROM models WHERE id=?`, id).Scan(&m.ID, &m.Name, &m.Provider, &m.Quant, &m.SizeGB, &m.Rating, &m.Approved, &m.Notes, &m.Category, &m.Emoji, &m.SeedKey, &m.ModelPath, &m.CreatedAt, &m.UpdatedAt)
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
			err := db.QueryRow(`SELECT id,name,provider,quant,size_gb,rating,approved,notes,category,COALESCE(emoji,''),COALESCE(seed_key,''),COALESCE(model_path,''),created_at,updated_at FROM models WHERE id=?`, id).
				Scan(&m.ID, &m.Name, &m.Provider, &m.Quant, &m.SizeGB, &m.Rating, &m.Approved, &m.Notes, &m.Category, &m.Emoji, &m.SeedKey, &m.ModelPath, &m.CreatedAt, &m.UpdatedAt)
			if err == sql.ErrNoRows {
				writeJSON(w, 404, map[string]string{"error": "not found"})
				return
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
			_, err := db.Exec(`UPDATE models SET name=?,provider=?,quant=?,size_gb=?,rating=?,approved=?,notes=?,category=?,emoji=?,updated_at=CURRENT_TIMESTAMP WHERE id=?`,
				req.Name, req.Provider, req.Quant, req.SizeGB, req.Rating, approved, req.Notes, cleanCategory(req.Category), req.Emoji, id)
			if err != nil {
				writeJSON(w, 500, map[string]string{"error": err.Error()})
				return
			}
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
			rememberDeleted(db, name, seedKey, modelPath)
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
	res, err := db.Exec(`INSERT INTO models(name,provider,quant,size_gb,rating,approved,notes,category,emoji,seed_key,model_path,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`,
		m.Name, m.Provider, m.Quant, m.SizeGB, m.Rating, approved, m.Notes, cleanCategory(m.Category), m.Emoji,
		nullable(m.SeedKey), nullable(m.ModelPath), created)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	db.Exec(`DELETE FROM deleted_imports WHERE key IN (?, ?)`, "key:"+m.SeedKey, "path:"+m.ModelPath)
	id, _ := res.LastInsertId()
	var out Model
	db.QueryRow(`SELECT id,name,provider,quant,size_gb,rating,approved,notes,category,COALESCE(emoji,''),COALESCE(seed_key,''),COALESCE(model_path,''),created_at,updated_at FROM models WHERE id=?`, id).
		Scan(&out.ID, &out.Name, &out.Provider, &out.Quant, &out.SizeGB, &out.Rating, &out.Approved, &out.Notes, &out.Category, &out.Emoji, &out.SeedKey, &out.ModelPath, &out.CreatedAt, &out.UpdatedAt)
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
	noBrowser := flag.Bool("no-browser", false, "don't open a browser window on start (or set NO_BROWSER=1)")
	showVersion := flag.Bool("version", false, "print the version and exit")
	appFlag := flag.Bool("app", false, "app mode: quit by itself a few minutes after the last browser tab closes\n(automatic when started from the macOS LLM Deckbuilder.app)")
	var install, uninstall *bool
	if runtime.GOOS == "linux" {
		install = flag.Bool("install", false, "add LLM Deckbuilder to your app menu (copies it to ~/.local/bin)")
		uninstall = flag.Bool("uninstall", false, "remove it from your app menu again (your cards are kept)")
	}
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "LLM Deckbuilder %s — rate your local LLMs like trading cards\n\n", version)
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [flags]\n\nFlags:\n", filepath.Base(os.Args[0]))
		flag.PrintDefaults()
		fmt.Fprintln(flag.CommandLine.Output(), "\nEnvironment: PORT (9876), HOST (127.0.0.1), DB_DIR, OLLAMA_URL, LMSTUDIO_URL,\nOPENAI_ENDPOINTS, MODEL_DIRS, GGUF_SCAN, SEED_INI — see the README.")
	}
	flag.Parse()
	if *showVersion {
		fmt.Println("llm-deckbuilder", version)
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
	appMode := *appFlag || inAppBundle()

	// Local-only by default. Docker sets HOST=0.0.0.0 inside the container
	// (compose still publishes the port on 127.0.0.1 only).
	host := os.Getenv("HOST")
	if host == "" {
		host = "127.0.0.1"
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
	openUI := shouldOpenBrowser(*noBrowser)

	// Claim the port before touching the database. If it's taken by another
	// copy of this app (e.g. launched twice), just show that one.
	ln, err := net.Listen("tcp", net.JoinHostPort(host, port))
	if err != nil {
		if running, ok := runningVersion("http://127.0.0.1:" + port); ok {
			if running == version {
				fmt.Printf("🎴 LLM Deckbuilder is already running — %s\n", url)
				if openUI {
					openBrowser(url)
				}
				return
			}
			// Don't silently show the other version (e.g. right after an upgrade).
			who := "LLM Deckbuilder " + running
			if running == "an older version" {
				who = "An older version of LLM Deckbuilder"
			}
			next := "9877"
			if n, err := strconv.Atoi(port); err == nil {
				next = strconv.Itoa(n + 1)
			}
			fmt.Fprintf(os.Stderr, "⚠  %s is already running on port %s, so this copy (%s) didn't start.\n", who, port, version)
			fmt.Fprintf(os.Stderr, "   Quit it first (Ctrl+C in its terminal, or: pkill -f llm-deckbuilder), then run this again —\n")
			fmt.Fprintf(os.Stderr, "   or run both side by side:  PORT=%s %s\n", next, os.Args[0])
			os.Exit(1)
		}
		log.Fatalf("can't listen on %s:%s (%v) — is something else using it? Try PORT=9877", host, port, err)
	}

	db := openDB()
	defer db.Close()
	// Go's built-in table lacks web fonts; serve the bundled ones correctly.
	mime.AddExtensionType(".woff2", "font/woff2")
	static, _ := fs.Sub(staticFiles, "static")
	http.Handle("/api/", handleMiddleware(db))
	http.HandleFunc("/api/alive", handleAlive)
	files := http.FileServer(http.FS(static))
	http.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Always revalidate, so a browser never shows a previous version's page.
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	}))

	seedIfEmpty(db) // first run: import local models before the page loads
	fmt.Printf("🎴 LLM Deckbuilder %s — %s\n", version, url)
	if openUI {
		go func() {
			if err := openBrowser(url); err != nil {
				log.Printf("couldn't open a browser (%v) — open %s yourself", err, url)
			}
		}()
		if appMode {
			fmt.Println("   Opening your browser… (quits by itself a few minutes after you close the last tab)")
		} else {
			fmt.Println("   Opening your browser… (Ctrl+C here to quit)")
		}
	}
	if appMode {
		go quitWhenIdle(func() { db.Close() })
	}
	log.Fatal(http.Serve(ln, secure(http.DefaultServeMux)))
}

func handleMiddleware(db *sql.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}

		path := r.URL.Path
		if path == "/api/models" {
			handleModels(db)(w, r)
		} else if path == "/api/models/restore" && r.Method == "POST" {
			handleRestore(db, w, r)
		} else if strings.HasPrefix(path, "/api/models/") {
			handleModel(db)(w, r)
		} else if path == "/api/seed" && r.Method == "POST" {
			// ?restore=1 forgets deleted imports first, so they come back
			if r.URL.Query().Get("restore") == "1" {
				db.Exec("DELETE FROM deleted_imports")
			}
			writeJSON(w, 200, importModels(db))
		} else if path == "/api/sources" || strings.HasPrefix(path, "/api/sources/") {
			handleSources(db)(w, r)
		} else if path == "/api/version" {
			writeJSON(w, 200, map[string]string{"app": "llm-deckbuilder", "version": version})
		} else if path == "/api/stats" {
			handleStats(db)(w, r)
		} else {
			writeJSON(w, 404, map[string]string{"error": "not found"})
		}
	})
}
