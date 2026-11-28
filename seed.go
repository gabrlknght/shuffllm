package main

// Importing: builds deck cards from local model sources (llama.cpp models.ini,
// Ollama, LM Studio, OpenAI-compatible servers). It only ever INSERTs cards
// that don't exist yet — it never updates or deletes, so ratings, notes and
// edits are always preserved.

import (
	"bufio"
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Candidate is one model a source found, before it becomes a card.
type Candidate struct {
	Key      string // stable id, "<source>:<model>", stored as seed_key
	Name     string
	AltNames []string // other names this model goes by (e.g. llama-server aliases), for de-duplication
	Provider string
	Quant    string
	SizeGB   float64
	Category string
	Notes    string
	Path     string // resolved model file path, if known — de-duplicates across sources
	Via      string // for folder scans: which tool's folder ("lmstudio"), else ""
}

// Source is anything that can list local models.
type Source interface {
	ID() string
	Label() string
	// List returns the models found. errNotConfigured means "skip quietly".
	List(ctx context.Context) ([]Candidate, error)
}

// slowSource lets a source ask for more time than the default (e.g. disk scans).
type slowSource interface{ Timeout() time.Duration }

func (ggufSource) Timeout() time.Duration { return 30 * time.Second }

type SourceReport struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Status string `json:"status"` // ok | unavailable | error
	Found  int    `json:"found"`
	Added  int    `json:"added"`
	Hidden int    `json:"hidden"` // skipped because you deleted them earlier
	Error  string `json:"error,omitempty"`
}

type ImportResult struct {
	Added   []string       `json:"added"`
	Hidden  int            `json:"hidden"`
	Sources []SourceReport `json:"sources"`
	Missing []MissingCard  `json:"missing"`
	// HiddenCards: found again, but you deleted their cards earlier. Keys
	// are what /api/seed/restore takes to bring them back.
	HiddenCards []HiddenCard `json:"hidden_cards"`
	// New: models a dry run found that would become new cards
	New []NewCard `json:"new,omitempty"`
}

// NewCard is a model a source lists that has no card yet (a dry run).
type NewCard struct {
	Key      string  `json:"key"`
	Name     string  `json:"name"`
	Provider string  `json:"provider"`
	SizeGB   float64 `json:"size_gb"`
}

// importOpts: dryRun inserts nothing and reports what would be added (New);
// only, when set, limits inserts to candidates with these keys.
type importOpts struct {
	dryRun bool
	only   map[string]bool
}

type HiddenCard struct {
	Name     string   `json:"name"`
	Provider string   `json:"provider"`
	Keys     []string `json:"keys"`
}

// MissingCard is an imported card whose model its source no longer lists,
// for example after the cleanup prompt removed it.
type MissingCard struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Provider string `json:"provider"`
	Approved *bool  `json:"approved"`
	Source   string `json:"source"`
}

// keyPrefixer: the seed_key prefix a source's cards carry, so a card can be
// checked against the source it came from.
type keyPrefixer interface{ KeyPrefix() string }

func (iniSource) KeyPrefix() string  { return "llamacpp:" }
func (ggufSource) KeyPrefix() string { return "gguf:" }
func (e endpoint) KeyPrefix() string { return e.keyPrefix }

type listResult struct {
	cands []Candidate
	err   error
}

// listSources asks every source for its models, in parallel.
func listSources(sources []Source) []listResult {
	results := make([]listResult, len(sources))
	var wg sync.WaitGroup
	for i, s := range sources {
		wg.Add(1)
		go func(i int, s Source) {
			defer wg.Done()
			timeout := 4 * time.Second
			if ss, ok := s.(slowSource); ok {
				timeout = ss.Timeout()
			}
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()
			c, err := s.List(ctx)
			results[i] = listResult{c, err}
		}(i, s)
	}
	wg.Wait()
	return results
}

// findMissing lists imported cards whose model is gone. Only sources that
// answered count: a server that's down or switched off says nothing about
// its models. A card also counts as present if any source that answered
// lists the same file or the same name (one model, two sources).
func findMissing(db *sql.DB, sources []Source, results []listResult) []MissingCard {
	var prefixes []string
	keys, names, paths := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for i, s := range sources {
		if results[i].err != nil {
			continue
		}
		if kp, ok := s.(keyPrefixer); ok && kp.KeyPrefix() != "" {
			prefixes = append(prefixes, kp.KeyPrefix())
		}
		for _, c := range results[i].cands {
			keys[c.Key] = true
			names[strings.ToLower(c.Name)] = true
			for _, a := range c.AltNames {
				names[strings.ToLower(a)] = true
			}
			if c.Path != "" {
				paths[c.Path] = true
			}
		}
	}
	out := []MissingCard{}
	if len(prefixes) == 0 {
		return out
	}
	rows, err := db.Query(`SELECT id, name, COALESCE(provider,''), approved, seed_key, COALESCE(model_path,'')
		FROM models WHERE seed_key IS NOT NULL AND seed_key != '' ORDER BY id`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var m MissingCard
		var approved sql.NullBool
		var key, path string
		if rows.Scan(&m.ID, &m.Name, &m.Provider, &approved, &key, &path) != nil {
			continue
		}
		owner := ""
		for _, p := range prefixes {
			if strings.HasPrefix(key, p) && len(p) > len(owner) {
				owner = p
			}
		}
		if owner == "" || keys[key] || paths[path] || names[strings.ToLower(m.Name)] || names[strings.ToLower(strings.TrimPrefix(key, owner))] {
			continue
		}
		if approved.Valid {
			b := approved.Bool
			m.Approved = &b
		}
		m.Source = strings.TrimSuffix(owner, ":")
		out = append(out, m)
	}
	return out
}

// checkMissing: cards whose models are gone (read-only).
func checkMissing(db *sql.DB) []MissingCard {
	sources := configuredSources(db)
	return findMissing(db, sources, listSources(sources))
}

// checkChanges: the read-only check the page runs when it opens: cards whose
// models are gone, and models that have no card yet.
func checkChanges(db *sql.DB) ImportResult {
	return importModelsWith(db, importOpts{dryRun: true})
}

var errDeletedByUser = fmt.Errorf("deleted by user")

var errNotConfigured = fmt.Errorf("not configured")

// importModels queries every source in parallel, then inserts missing cards.
func importModels(db *sql.DB) ImportResult { return importModelsWith(db, importOpts{}) }

func importModelsWith(db *sql.DB, opt importOpts) ImportResult {
	sources := configuredSources(db)
	results := listSources(sources)
	// Before anything is filtered or inserted: everything each source listed
	missing := findMissing(db, sources, results)

	// LM Studio's API doesn't report file paths, so if it answered, skip
	// scanning its model folder (those files would duplicate its cards).
	lmstudioOK := false
	for i, s := range sources {
		if s.ID() == "lmstudio" && results[i].err == nil {
			lmstudioOK = true
		}
	}

	// Insert in source order: models.ini / APIs first (they know paths and
	// nicer names), folder scan last so it only adds what nothing else knew.
	out := ImportResult{Added: []string{}, Sources: []SourceReport{}, HiddenCards: []HiddenCard{}}
	hidden := map[string]bool{}  // one deleted model may be found by several sources
	seenNew := map[string]bool{} // dry run: one new model may be found by several sources
	out.New = []NewCard{}
	for i, s := range sources {
		r := results[i]
		if lmstudioOK {
			kept := r.cands[:0]
			for _, c := range r.cands {
				if c.Via != "lmstudio" {
					kept = append(kept, c)
				}
			}
			r.cands = kept
		}
		rep := SourceReport{ID: s.ID(), Label: s.Label(), Status: "ok", Found: len(r.cands)}
		if r.err != nil {
			if r.err == errNotConfigured {
				continue
			}
			rep.Status = "unavailable"
			rep.Error = r.err.Error()
			out.Sources = append(out.Sources, rep)
			continue
		}
		for _, c := range r.cands {
			// Cards imported before FastFlowLM was recognised say "Ollama",
			// so their cleanup steps used ollama commands. Fix the label
			// the app wrote itself (never one you changed), even in a dry
			// run: it's a correction, not a change to your deck.
			relabelFastFlowLM(db, c)
			if opt.only != nil && !opt.only[c.Key] {
				continue
			}
			ok, err := insertCandidateWith(db, c, opt.dryRun)
			if err == errDeletedByUser {
				rep.Hidden++
				id := c.Path
				if id == "" {
					id = c.Key
				}
				if !hidden[id] {
					keys := []string{"key:" + c.Key}
					if c.Path != "" {
						keys = append(keys, "path:"+c.Path)
					}
					out.HiddenCards = append(out.HiddenCards, HiddenCard{Name: c.Name, Provider: c.Provider, Keys: keys})
				}
				hidden[id] = true
				continue
			}
			if err != nil {
				rep.Status, rep.Error = "error", err.Error()
				break
			}
			if ok && opt.dryRun {
				name := strings.ToLower(c.Name)
				if !seenNew[name] && (c.Path == "" || !seenNew["path:"+c.Path]) {
					out.New = append(out.New, NewCard{Key: c.Key, Name: c.Name, Provider: c.Provider, SizeGB: c.SizeGB})
				}
				seenNew[name] = true
				if c.Path != "" {
					seenNew["path:"+c.Path] = true
				}
			} else if ok {
				rep.Added++
				out.Added = append(out.Added, c.Name)
			}
		}
		out.Sources = append(out.Sources, rep)
	}
	out.Hidden = len(hidden)
	out.Missing = missing
	return out
}

// relabelFastFlowLM corrects an "Ollama" label the app gave a FastFlowLM
// model before it could tell them apart. A label you edited stays.
func relabelFastFlowLM(db *sql.DB, c Candidate) {
	if rest, ok := strings.CutPrefix(c.Provider, "FastFlowLM"); ok {
		db.Exec(`UPDATE models SET provider=? WHERE seed_key=? AND provider=?`, c.Provider, c.Key, "Ollama"+rest)
	}
}

// insertCandidate adds a card unless one with the same seed_key, or the same
// name/alias (case-insensitive), already exists. Same name from two vendors
// (e.g. Ollama and llama.cpp both serving "qwen2.5-coder:7b") is treated as
// the same model: one card to rate.
func insertCandidate(db *sql.DB, c Candidate) (bool, error) { return insertCandidateWith(db, c, false) }

// insertCandidateWith: dry reports whether it would insert, changing nothing.
func insertCandidateWith(db *sql.DB, c Candidate, dry bool) (bool, error) {
	// 0. You deleted this one before → leave it out.
	var gone int
	db.QueryRow(`SELECT COUNT(*) FROM deleted_imports WHERE key IN (?, ?)`, "key:"+c.Key, "path:"+c.Path).Scan(&gone)
	if gone > 0 {
		return false, errDeletedByUser
	}

	// 1. Same source entry or same file on disk → already have it.
	var id int64
	var havePath string
	err := db.QueryRow(`SELECT id, COALESCE(model_path,'') FROM models
		WHERE seed_key=? OR (?<>'' AND model_path=?) LIMIT 1`, c.Key, c.Path, c.Path).Scan(&id, &havePath)
	if err == nil {
		if !dry {
			backfillPath(db, id, havePath, c.Path)
		}
		return false, nil
	} else if err != sql.ErrNoRows {
		return false, err
	}

	// 2. Same name/alias (case-insensitive) → same model, unless both sides
	//    know their files and they differ (e.g. two quants of one model
	//    found on disk): then keep both, telling them apart by quant.
	for attempt := 0; attempt < 2; attempt++ {
		names := append([]string{c.Name}, c.AltNames...)
		args := []interface{}{}
		ph := make([]string, len(names))
		for i, n := range names {
			ph[i] = "?"
			args = append(args, n)
		}
		err = db.QueryRow(`SELECT id, COALESCE(model_path,'') FROM models
			WHERE name COLLATE NOCASE IN (`+strings.Join(ph, ",")+`) LIMIT 1`, args...).Scan(&id, &havePath)
		if err == sql.ErrNoRows {
			break
		} else if err != nil {
			return false, err
		}
		if havePath == "" || c.Path == "" || havePath == c.Path || c.Quant == "" || attempt == 1 {
			if !dry {
				backfillPath(db, id, havePath, c.Path)
			}
			return false, nil
		}
		c.Name = c.Name + " (" + c.Quant + ")"
		c.AltNames = nil
	}
	if dry {
		return true, nil
	}
	if c.Category == "" {
		c.Category = detectCategory(c.Name)
	}
	var path interface{}
	if c.Path != "" {
		path = c.Path
	}
	res, err := db.Exec(`INSERT INTO models(name,provider,quant,size_gb,rating,approved,notes,category,emoji,caps,seed_key,model_path) VALUES(?,?,?,?,0,NULL,?,?,?,?,?,?)`,
		c.Name, c.Provider, c.Quant, c.SizeGB, c.Notes, c.Category, categoryEmoji[c.Category], joinCaps(detectCaps(c.Name, c.Category, c.Notes)), c.Key, path)
	if err != nil {
		return false, err
	}
	newID, _ := res.LastInsertId()
	logHistory(db, newID, c.Name, "added", "import")
	flagUnsafeImport(c.Name, c.Provider, c.Key, c.Path)
	return true, nil
}

// rememberDeleted records an imported card's identity so Import skips it.
// Hand-made cards (no seed_key/model_path) have nothing to remember.
func rememberDeleted(db *sql.DB, name, seedKey, modelPath string) {
	if seedKey != "" {
		db.Exec(`INSERT OR REPLACE INTO deleted_imports(key, name) VALUES(?, ?)`, "key:"+seedKey, name)
	}
	if modelPath != "" {
		db.Exec(`INSERT OR REPLACE INTO deleted_imports(key, name) VALUES(?, ?)`, "path:"+modelPath, name)
	}
}

// backfillPath records a card's model file if it wasn't known yet (cards
// imported before paths were tracked). Only touches this bookkeeping column —
// never anything you edit.
func backfillPath(db *sql.DB, id int64, have, path string) {
	if have == "" && path != "" {
		db.Exec(`UPDATE models SET model_path=? WHERE id=? AND (model_path IS NULL OR model_path='')`, path, id)
	}
}

// seedIfEmpty pre-populates a brand-new deck on first start.
func seedIfEmpty(db *sql.DB) {
	var n int
	db.QueryRow("SELECT COUNT(*) FROM models").Scan(&n)
	if n > 0 {
		return
	}
	res := importModels(db)
	for _, s := range res.Sources {
		log.Printf("import: %-12s %-11s found=%d added=%d %s", s.ID, s.Status, s.Found, s.Added, s.Error)
	}
}

// migrateSeedKeys prefixes seed_keys written before multi-source import
// (bare models.ini section names) with "llamacpp:". Idempotent.
func migrateSeedKeys(db *sql.DB) {
	db.Exec(`UPDATE models SET seed_key = 'llamacpp:' || seed_key
		WHERE seed_key IS NOT NULL AND seed_key != ''
		AND seed_key NOT LIKE 'llamacpp:%' AND seed_key NOT LIKE 'ollama:%'
		AND seed_key NOT LIKE 'lmstudio:%' AND seed_key NOT LIKE 'openai:%'
		AND seed_key NOT LIKE 'gguf:%' AND seed_key NOT LIKE 'remote:%'`)
}

// ── Shared helpers ──

var (
	quantRe = regexp.MustCompile(`(?i)\b(UD-)?(IQ\d_[A-Z]+|Q\d_K(_[SMLX]+)?|Q\d_\d|MXFP4|BF16|F16|F32)\b`)
	shardRe = regexp.MustCompile(`-(\d{5})-of-(\d{5})\.gguf$`)
)

func detectQuant(s string) string {
	s = strings.ReplaceAll(s, ".", "-")
	if m := quantRe.FindStringSubmatch(s); m != nil {
		return strings.ToUpper(m[1] + m[2])
	}
	return ""
}

func detectCategory(name string) string {
	n := strings.ToLower(name)
	switch {
	case strings.Contains(n, "coder") || strings.Contains(n, "code"):
		return "coder"
	case strings.Contains(n, "reason") || strings.Contains(n, "think") || strings.Contains(n, "-r1"):
		return "reasoning"
	case strings.Contains(n, "chat"):
		return "chat"
	}
	return "general"
}

var categoryEmoji = map[string]string{"general": "🤖", "coder": "💻", "reasoning": "🧠", "chat": "💬", "creative": "🎨"}

func bytesToGB(b int64) float64 {
	gb := float64(b) / (1 << 30)
	return float64(int(gb*10+0.5)) / 10
}

func ctxLabel(n int) string {
	if n >= 1024 {
		return fmt.Sprintf("ctx %dK", n/1024)
	}
	return fmt.Sprintf("ctx %d", n)
}

func joinNotes(parts ...string) string {
	var keep []string
	for _, p := range parts {
		if p != "" {
			keep = append(keep, p)
		}
	}
	return strings.Join(keep, " · ")
}

// ── llama.cpp router preset (models.ini) ──

type iniSource struct{}

func (iniSource) ID() string    { return "llamacpp" }
func (iniSource) Label() string { return "llama.cpp (models.ini)" }

// iniPath: SEED_INI, else the Docker mount, else ~/models.ini.
func iniPath() string {
	if p := os.Getenv("SEED_INI"); p != "" {
		return p
	}
	if _, err := os.Stat("/seed/models.ini"); err == nil {
		return "/seed/models.ini"
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, "models.ini")
	}
	return ""
}

type iniSection struct {
	Key    string
	Fields map[string]string
}

func parseModelsINI(path string) ([]iniSection, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []iniSection
	var cur *iniSection
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			out = append(out, iniSection{Key: strings.TrimSpace(line[1 : len(line)-1]), Fields: map[string]string{}})
			cur = &out[len(out)-1]
			continue
		}
		if cur == nil {
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok {
			cur.Fields[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return out, sc.Err()
}

func (iniSource) List(ctx context.Context) ([]Candidate, error) {
	path := iniPath()
	if path == "" {
		return nil, errNotConfigured
	}
	if _, err := os.Stat(path); os.IsNotExist(err) && os.Getenv("SEED_INI") == "" {
		return nil, errNotConfigured // no models.ini on this machine: not a llama.cpp router user
	}
	sections, err := parseModelsINI(path)
	if err != nil {
		return nil, err
	}
	var out []Candidate
	for _, s := range sections {
		f := s.Fields
		name := f["alias"]
		if name == "" {
			name = s.Key
		}
		model := f["model"]
		quant := detectQuant(filepath.Base(model))
		if quant == "" {
			quant = detectQuant(filepath.Base(filepath.Dir(model)))
		}
		var ctxNote, mtp, vision, temp string
		var n int
		if _, err := fmt.Sscanf(f["ctx-size"], "%d", &n); err == nil {
			ctxNote = ctxLabel(n)
		}
		if strings.Contains(f["spec-type"], "mtp") {
			mtp = "MTP spec decode"
		}
		if f["mmproj"] != "" {
			vision = "vision"
		}
		if f["temp"] != "" {
			temp = "temp " + f["temp"]
		}
		out = append(out, Candidate{
			Key: "llamacpp:" + s.Key, Name: name, Provider: "llama.cpp",
			Quant: quant, SizeGB: ggufSizeGB(model), Path: resolvePath(model),
			Notes: joinNotes(ctxNote, mtp, vision, temp),
		})
	}
	return out, nil
}

// ggufSizeGB sums all shards of a split GGUF (…-00001-of-00004.gguf).
// Returns 0 if the file isn't readable (e.g. models dir not mounted).
func ggufSizeGB(modelPath string) float64 {
	if modelPath == "" {
		return 0
	}
	files := []string{modelPath}
	if m := shardRe.FindStringSubmatch(modelPath); m != nil {
		prefix := strings.TrimSuffix(modelPath, m[0])
		if matches, err := filepath.Glob(prefix + "-*-of-" + m[2] + ".gguf"); err == nil && len(matches) > 0 {
			files = matches
		}
	}
	var total int64
	for _, f := range files {
		if st, err := os.Stat(f); err == nil {
			total += st.Size()
		}
	}
	return bytesToGB(total)
}
