package main

// Saved model servers (the Sources panel). Stored in the database so the
// desktop app needs no environment variables. API keys are write-only: they
// are never sent back out by the API (the app has no login and may be
// reachable from the LAN).

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type dbQuerier = *sql.DB

type savedSource struct {
	ID      int64  `json:"id"`
	Label   string `json:"label"`
	Kind    string `json:"kind"` // ollama | lmstudio | llamacpp | openai
	URL     string `json:"url"`
	HasKey  bool   `json:"has_key"`
	Enabled bool   `json:"enabled"`
	Remote  bool   `json:"remote"`
	apiKey  string
}

var kindNames = map[string]string{
	"ollama": "Ollama", "lmstudio": "LM Studio", "llamacpp": "llama.cpp", "openai": "OpenAI-compatible",
}

func migrateSources(db *sql.DB) {
	db.Exec(`CREATE TABLE IF NOT EXISTS sources (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		label TEXT NOT NULL,
		kind TEXT NOT NULL DEFAULT 'openai',
		url TEXT NOT NULL,
		api_key TEXT NOT NULL DEFAULT '',
		enabled INTEGER NOT NULL DEFAULT 1,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)
	// Owner settings that aren't env vars: scan_networks (Sources → scan)
	db.Exec(`CREATE TABLE IF NOT EXISTS settings (key TEXT PRIMARY KEY, value TEXT NOT NULL)`)
}

// fixIPLabels renames servers that an older scan saved under the first part
// of their IP address ("192" for 192.168.50.50), and the cards that show it,
// to the whole address. Rename them under Sources to something friendlier.
func fixIPLabels(db *sql.DB) {
	for _, src := range loadSources(db, false) {
		u, err := url.Parse(src.URL)
		if err != nil {
			continue
		}
		host := u.Hostname()
		ip := net.ParseIP(host)
		if ip == nil || ip.To4() == nil || src.Label != strings.SplitN(host, ".", 2)[0] {
			continue
		}
		if _, err := db.Exec(`UPDATE sources SET label=? WHERE id=?`, host, src.ID); err == nil {
			relabelSourceCards(db, src.URL, src.Label, host)
		}
	}
}

// relabelSourceCards changes "Kind @ old" to "Kind @ new" on the cards that
// came from the server at base, so renaming a server renames its cards.
func relabelSourceCards(db *sql.DB, base, oldLabel, newLabel string) {
	u, err := url.Parse(base)
	if err != nil || u.Host == "" || oldLabel == newLabel {
		return
	}
	prefix, oldEnd := "remote:"+u.Host+":", " @ "+oldLabel
	db.Exec(`UPDATE models SET provider = substr(provider, 1, length(provider) - length(?)) || ?
		WHERE substr(seed_key, 1, length(?)) = ? AND length(provider) > length(?) AND substr(provider, -length(?)) = ?`,
		oldEnd, " @ "+newLabel, prefix, prefix, oldEnd, oldEnd, oldEnd)
}

func loadSources(db *sql.DB, withKeys bool) []savedSource {
	rows, err := db.Query(`SELECT id, label, kind, url, api_key, enabled FROM sources ORDER BY id`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []savedSource
	for rows.Next() {
		var s savedSource
		var key string
		if rows.Scan(&s.ID, &s.Label, &s.Kind, &s.URL, &key, &s.Enabled) != nil {
			continue
		}
		s.HasKey = key != ""
		s.Remote = remoteHostOf(s.URL) != ""
		if withKeys {
			s.apiKey = key
		}
		out = append(out, s)
	}
	return out
}

func getSource(db *sql.DB, id int64) (savedSource, bool) {
	for _, s := range loadSources(db, true) {
		if s.ID == id {
			return s, true
		}
	}
	return savedSource{}, false
}

// toSource builds the importer for a saved server. Card keys use the
// server's host:port (not the editable label) so renaming keeps de-dup stable.
func (s savedSource) toSource() Source {
	hostport := s.URL
	if u, err := url.Parse(s.URL); err == nil && u.Host != "" {
		hostport = u.Host
	}
	e := endpoint{
		id:         fmt.Sprintf("src:%d", s.ID),
		label:      s.Label,
		provider:   kindNames[s.Kind] + " @ " + s.Label,
		base:       s.URL,
		apiKey:     s.apiKey,
		keyPrefix:  "remote:" + hostport + ":",
		remoteHost: remoteHostOf(s.URL),
	}
	switch s.Kind {
	case "ollama":
		return ollamaSource{e}
	case "lmstudio":
		return lmstudioSource{e}
	default:
		return openaiSource{e}
	}
}

// normalizeURL accepts "192.168.1.5:8080", "http://rig:8080/", "…/v1".
func normalizeURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("URL is required")
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", fmt.Errorf("not a valid http(s) URL")
	}
	u.Path = strings.TrimSuffix(strings.TrimRight(u.Path, "/"), "/v1")
	u.RawQuery, u.Fragment = "", ""
	return strings.TrimRight(u.String(), "/"), nil
}

// ── Probing: what is at this URL? ──

type probeResult struct {
	OK       bool   `json:"ok"`
	Kind     string `json:"kind,omitempty"`
	KindName string `json:"kind_name,omitempty"`
	Models   int    `json:"models"`
	NeedsKey bool   `json:"needs_key"`
	Error    string `json:"error,omitempty"`
}

func isAuthErr(err error) bool {
	he, ok := err.(httpStatusError)
	return ok && (he.code == 401 || he.code == 403)
}

// probeServer detects the server type (unless kind is given) and counts its
// models. Order matters: Ollama and LM Studio also speak /v1/models.
func probeServer(ctx context.Context, base, apiKey, kind string) probeResult {
	res := func(kind string, n int) probeResult {
		return probeResult{OK: true, Kind: kind, KindName: kindNames[kind], Models: n}
	}
	fail := func(err error) probeResult {
		if isAuthErr(err) {
			return probeResult{NeedsKey: true, Kind: kind, KindName: kindNames[kind], Error: "needs an API key"}
		}
		return probeResult{Kind: kind, KindName: kindNames[kind], Error: err.Error()}
	}
	auto := kind == "" || kind == "auto"
	var lastErr error

	if auto || kind == "ollama" {
		var r struct {
			Models []json.RawMessage `json:"models"`
		}
		err := getJSON(ctx, base+"/api/tags", apiKey, &r)
		if err == nil && r.Models != nil {
			pr := res("ollama", len(r.Models))
			if isFastFlowLM(ctx, base, apiKey) {
				pr.KindName = "FastFlowLM" // speaks Ollama's API; saved as an Ollama server
			}
			return pr
		}
		if isAuthErr(err) || !auto {
			return fail(orErr(err, "not an Ollama server"))
		}
		lastErr = err
	}
	if auto || kind == "lmstudio" {
		var r struct {
			Data []struct {
				Type string `json:"type"`
			} `json:"data"`
		}
		err := getJSON(ctx, base+"/api/v0/models", apiKey, &r)
		if err == nil && r.Data != nil {
			return res("lmstudio", len(r.Data))
		}
		if isAuthErr(err) || !auto {
			return fail(orErr(err, "not an LM Studio server"))
		}
		lastErr = err
	}
	// llama.cpp / generic OpenAI-compatible
	var r openaiModels
	err := getJSON(ctx, modelsURL(base), apiKey, &r)
	if err == nil {
		k := "openai"
		if kind == "llamacpp" || (len(r.Data) > 0 && r.Data[0].OwnedBy == "llamacpp") {
			k = "llamacpp"
		}
		return res(k, len(r.Data))
	}
	if !isAuthErr(err) && lastErr != nil && auto {
		// Prefer the most informative error (e.g. "connection refused" over a 404)
		if _, is404 := err.(httpStatusError); is404 {
			err = lastErr
		}
	}
	return fail(err)
}

func orErr(err error, msg string) error {
	if err != nil {
		return err
	}
	return fmt.Errorf("%s", msg)
}

// ── HTTP API: /api/sources… ──

type sourceInput struct {
	Label    string `json:"label"`
	URL      string `json:"url"`
	Kind     string `json:"kind"`
	APIKey   string `json:"api_key"`   // non-empty replaces the stored key
	ClearKey bool   `json:"clear_key"` // removes the stored key
	Enabled  *bool  `json:"enabled"`
	ID       int64  `json:"id"` // for /test: reuse this source's stored key
}

func handleSources(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/sources"), "/")
		switch {
		case rest == "" && r.Method == "GET":
			writeJSON(w, 200, map[string]interface{}{"saved": orEmpty(loadSources(db, false)), "builtin": builtinSources(), "scan": scanInfo(db, r)})
		case rest == "" && r.Method == "POST":
			saveSource(db, w, r, 0)
		case rest == "test" && r.Method == "POST":
			testSource(db, w, r)
		case rest == "scan" && r.Method == "POST":
			handleScan(db, w, r)
		case rest == "scan/networks" && r.Method == "PUT":
			handleScanNetworks(db, w, r)
		default:
			id, err := strconv.ParseInt(rest, 10, 64)
			if err != nil {
				writeJSON(w, 404, map[string]string{"error": "not found"})
				return
			}
			switch r.Method {
			case "PUT":
				saveSource(db, w, r, id)
			case "DELETE":
				old, _ := getSource(db, id)
				res, _ := db.Exec(`DELETE FROM sources WHERE id=?`, id)
				if n, _ := res.RowsAffected(); n == 0 {
					writeJSON(w, 404, map[string]string{"error": "not found"})
					return
				}
				audit(r, "server-removed", map[string]any{"url": old.URL, "label": old.Label})
				writeJSON(w, 200, map[string]string{"status": "deleted"})
			default:
				writeJSON(w, 405, map[string]string{"error": "method not allowed"})
			}
		}
	}
}

func orEmpty(s []savedSource) []savedSource {
	if s == nil {
		return []savedSource{}
	}
	return s
}

func saveSource(db *sql.DB, w http.ResponseWriter, r *http.Request, id int64) {
	var in sourceInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid JSON"})
		return
	}
	base, err := normalizeURL(in.URL)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	var existing savedSource
	if id != 0 {
		var ok bool
		if existing, ok = getSource(db, id); !ok {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
	}
	// A stored key goes only to the address it was saved for: moving the
	// server to another address needs the key typed again, so nobody who can
	// edit the deck can send it to a server of their own.
	key := existing.apiKey
	if id != 0 && base != existing.URL {
		key = ""
	}
	if in.ClearKey {
		key = ""
	}
	if in.APIKey != "" {
		key = strings.TrimSpace(in.APIKey)
	}
	// Probe so we can store the detected kind and report status.
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	probe := probeServer(ctx, base, key, in.Kind)
	kind := in.Kind
	if kind == "" || kind == "auto" {
		kind = probe.Kind
		if kind == "" {
			kind = existing.Kind
		}
		if kind == "" {
			kind = "openai"
		}
	}
	if _, ok := kindNames[kind]; !ok {
		writeJSON(w, 400, map[string]string{"error": "unknown server type"})
		return
	}
	label := strings.TrimSpace(in.Label)
	if label == "" {
		if u, err := url.Parse(base); err == nil {
			label = u.Hostname()
		}
	}
	enabled := true
	if id != 0 {
		enabled = existing.Enabled
	}
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	if id == 0 {
		res, err := db.Exec(`INSERT INTO sources(label, kind, url, api_key, enabled) VALUES(?,?,?,?,?)`, label, kind, base, key, enabled)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		id, _ = res.LastInsertId()
	} else if _, err := db.Exec(`UPDATE sources SET label=?, kind=?, url=?, api_key=?, enabled=? WHERE id=?`, label, kind, base, key, enabled, id); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	} else {
		relabelSourceCards(db, existing.URL, existing.Label, label)
	}
	saved, _ := getSource(db, id)
	saved.apiKey = ""
	action := "server-added"
	if id != 0 {
		action = "server-changed"
	}
	audit(r, action, map[string]any{"url": saved.URL, "label": saved.Label})
	writeJSON(w, 200, map[string]interface{}{"source": saved, "probe": probe})
}

func testSource(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	var in sourceInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid JSON"})
		return
	}
	base, err := normalizeURL(in.URL)
	if err != nil {
		writeJSON(w, 200, probeResult{Error: err.Error()})
		return
	}
	key := strings.TrimSpace(in.APIKey)
	if key == "" && in.ID != 0 {
		if s, ok := getSource(db, in.ID); ok && s.URL == base { // the stored key, only to its own address
			key = s.apiKey
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	writeJSON(w, 200, probeServer(ctx, base, key, in.Kind))
}

func getenv(k string) string { return os.Getenv(k) }

func statDir(p string) (bool, error) {
	st, err := os.Stat(p)
	if err != nil {
		return false, err
	}
	return st.IsDir(), nil
}

// builtinSources describes what Import checks without any setup (no keys).
func builtinSources() []map[string]string {
	var out []map[string]string
	add := func(label, detail string) { out = append(out, map[string]string{"label": label, "detail": detail}) }
	if p := iniPath(); p != "" {
		add("llama.cpp models.ini", p)
	}
	if u := sourceURL("OLLAMA_URL", 11434); u != "" {
		add("Ollama", u)
	}
	if u := sourceURL("LMSTUDIO_URL", 1234); u != "" {
		add("LM Studio", u)
	}
	for _, spec := range strings.Split(getenv("OPENAI_ENDPOINTS"), ",") {
		if parts := strings.Split(strings.TrimSpace(spec), "|"); len(parts) >= 2 && parts[0] != "" {
			add(strings.TrimSpace(parts[0])+" (OPENAI_ENDPOINTS)", strings.TrimSpace(parts[1]))
		}
	}
	if !strings.EqualFold(getenv("GGUF_SCAN"), "off") {
		n := 0
		for _, root := range scanRoots() {
			if st, err := statDir(root.Path); err == nil && st {
				n++
			}
		}
		add(".gguf folder scan", fmt.Sprintf("%d folder(s) found on this machine", n))
	}
	return out
}
