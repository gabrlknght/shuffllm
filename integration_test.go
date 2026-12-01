package main

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func withIntegration(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	setupIntegration(dir)
	t.Cleanup(func() { setupIntegration(t.TempDir()) })
	return dir
}

func TestIntegrationToken(t *testing.T) {
	withAccess(t, "0.0.0.0", "correct-horse-1")
	dir := withIntegration(t)
	h := secure(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	const lan = "192.168.1.30:5000"
	call := func(method, path, tok string) int {
		r := httptest.NewRequest(method, path, nil)
		r.Host = "192.168.1.5:9876"
		r.RemoteAddr = lan
		if tok != "" {
			r.Header.Set("Authorization", "Bearer "+tok)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if c := call("GET", "/api/scoreboard", "ldb_ro_nothing"); c != http.StatusUnauthorized {
		t.Errorf("no token made yet: %d", c)
	}

	// Made from this machine (or a signed-in browser)
	w := httptest.NewRecorder()
	handleIntegration(w, httptest.NewRequest("POST", "/api/integration", nil))
	var made struct{ Token string }
	json.Unmarshal(w.Body.Bytes(), &made)
	if !strings.HasPrefix(made.Token, tokenPrefix) || len(made.Token) != len(tokenPrefix)+32 {
		t.Fatalf("token looks wrong: %q", made.Token)
	}
	b, err := os.ReadFile(filepath.Join(dir, "integration-token.json"))
	if err != nil || strings.Contains(string(b), made.Token) {
		t.Errorf("only the token's hash may be saved: %s %v", b, err)
	}
	if st, _ := os.Stat(filepath.Join(dir, "integration-token.json")); st == nil || st.Mode().Perm() != 0600 {
		t.Errorf("token file must be owner-only: %v", st)
	}

	for _, p := range []string{"/api/scoreboard", "/api/events", "/api/version"} {
		if c := call("GET", p, made.Token); c != 200 {
			t.Errorf("token should open %s: %d", p, c)
		}
	}
	if c := call("GET", "/api/scoreboard", "Bearer"); c != http.StatusUnauthorized {
		t.Errorf("garbage token: %d", c)
	}
	for _, c := range []struct{ method, path string }{
		{"GET", "/api/models"}, {"GET", "/api/integration"}, {"POST", "/api/integration"},
		{"DELETE", "/api/models/1"}, {"POST", "/api/seed"}, {"GET", "/api/network"}, {"GET", "/"},
	} {
		if code := call(c.method, c.path, made.Token); code != http.StatusForbidden {
			t.Errorf("token must not open %s %s: %d", c.method, c.path, code)
		}
	}

	// Survives a restart, and GET reports when it was used
	setupIntegration(dir)
	if c := call("GET", "/api/scoreboard", made.Token); c != 200 {
		t.Errorf("token after restart: %d", c)
	}
	w = httptest.NewRecorder()
	handleIntegration(w, httptest.NewRequest("GET", "/api/integration", nil))
	if !strings.Contains(w.Body.String(), `"token":true`) || !strings.Contains(w.Body.String(), `"last_from":"192.168.1.30"`) {
		t.Errorf("status: %s", w.Body.String())
	}
	if strings.Contains(w.Body.String(), made.Token) {
		t.Error("the token is shown only once")
	}

	// A new token replaces the old one; revoking closes it
	w = httptest.NewRecorder()
	handleIntegration(w, httptest.NewRequest("POST", "/api/integration", nil))
	var again struct{ Token string }
	json.Unmarshal(w.Body.Bytes(), &again)
	if c := call("GET", "/api/scoreboard", made.Token); c != http.StatusUnauthorized {
		t.Errorf("replaced token still works: %d", c)
	}
	handleIntegration(httptest.NewRecorder(), httptest.NewRequest("DELETE", "/api/integration", nil))
	if c := call("GET", "/api/scoreboard", again.Token); c != http.StatusUnauthorized {
		t.Errorf("revoked token still works: %d", c)
	}
	if _, err := os.Stat(filepath.Join(dir, "integration-token.json")); !os.IsNotExist(err) {
		t.Errorf("revoking should remove the file: %v", err)
	}
}

func TestIntegrationTokenRateLimit(t *testing.T) {
	withAccess(t, "0.0.0.0", "correct-horse-1")
	withIntegration(t)
	h := secure(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	code := 0
	for i := 0; i <= failsPerClient; i++ {
		r := httptest.NewRequest("GET", "/api/scoreboard", nil)
		r.Host, r.RemoteAddr = "192.168.1.5:9876", "192.168.1.31:5000"
		r.Header.Set("Authorization", "Bearer ldb_ro_guess")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		code = w.Code
	}
	if code != http.StatusTooManyRequests {
		t.Errorf("guessing tokens should be limited like the access key: %d", code)
	}
}

func TestScoreboard(t *testing.T) {
	db := testDB(t)
	add := func(body string) {
		api(t, db, "POST", "/api/models", body)
	}
	add(`{"name":"b-kept","rating":3,"approved":true}`)
	add(`{"name":"a-kept","rating":3,"approved":true}`)
	add(`{"name":"best","rating":5,"approved":true,"notes":"great"}`)
	add(`{"name":"worst","rating":1,"approved":false}`)
	add(`{"name":"meh","rating":2,"approved":false}`)
	add(`{"name":"new one"}`)

	var sb Scoreboard
	if err := json.Unmarshal(api(t, db, "GET", "/api/scoreboard", "").Body.Bytes(), &sb); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range sb.Models {
		got = append(got, m.Name)
	}
	want := "best a-kept b-kept worst meh new one"
	if strings.Join(got, " ") != want {
		t.Errorf("order: %q, want %q", strings.Join(got, " "), want)
	}
	if sb.Models[0].Score != 100 || sb.Models[0].Place != 1 || sb.Models[2].Place != 3 {
		t.Errorf("best: %+v, third: %+v", sb.Models[0], sb.Models[2])
	}
	if sb.Models[3].Place != 1 || sb.Models[3].Score != 10 || sb.Models[5].Place != 0 {
		t.Errorf("worst dropped: %+v, unreviewed: %+v", sb.Models[3], sb.Models[5])
	}
	if sb.Stats != (ScoreStats{Total: 6, Kept: 3, Dropped: 2, Left: 1}) {
		t.Errorf("stats: %+v", sb.Stats)
	}
	if sb.Revision == "" || sb.App != "shuffllm" {
		t.Errorf("header: %+v", sb)
	}

	// The same deck gives the same revision (and a 304); a change, a new one
	r := httptest.NewRequest("GET", "/api/scoreboard", nil)
	r.Header.Set("If-None-Match", `"`+sb.Revision+`"`)
	w := httptest.NewRecorder()
	handleMiddleware(db).ServeHTTP(w, r)
	if w.Code != http.StatusNotModified {
		t.Errorf("unchanged deck: %d", w.Code)
	}
	api(t, db, "PUT", "/api/models/6", `{"name":"new one","rating":4,"approved":true}`)
	again, _ := buildScoreboard(db)
	if again.Revision == sb.Revision {
		t.Error("revision should change with the deck")
	}
}

// The Home Assistant card draws Frontier cards with the app's rule: it gets
// each card's reach and whether Import made it, but never where from.
func TestScoreboardFrontierFields(t *testing.T) {
	db := testDB(t)
	api(t, db, "POST", "/api/models", `{"name":"Claude Opus 5.5","provider":"Claude Code","reach":"frontier","approved":true}`)
	api(t, db, "POST", "/api/models", `{"name":"Claude Distill 8B","reach":"local"}`)
	if _, err := db.Exec("INSERT INTO models(name, provider, seed_key, model_path) VALUES(?, ?, ?, ?)",
		"qwen3:8b", "Ollama @ studio-box", "remote:studio-box:11434:qwen3:8b", "studio-box:11434:/models/qwen3"); err != nil {
		t.Fatal(err)
	}
	body := api(t, db, "GET", "/api/scoreboard", "").Body.String()
	var sb Scoreboard
	if err := json.Unmarshal([]byte(body), &sb); err != nil {
		t.Fatal(err)
	}
	got := map[string]ScoreModel{}
	for _, m := range sb.Models {
		got[m.Name] = m
	}
	if m := got["Claude Opus 5.5"]; m.Reach != "frontier" || m.Imported {
		t.Errorf("frontier card: %+v", m)
	}
	if m := got["Claude Distill 8B"]; m.Reach != "local" || m.Imported {
		t.Errorf("local card: %+v", m)
	}
	if m := got["qwen3:8b"]; !m.Imported || m.Reach != "" {
		t.Errorf("imported card: %+v", m)
	}
	if strings.Contains(body, "studio-box") || strings.Contains(body, "seed_key") || strings.Contains(body, "model_path") {
		t.Errorf("the scoreboard names a machine or a path: %s", body)
	}
}

func TestDeckEvents(t *testing.T) {
	t.Setenv("ALLOW_OPEN_NETWORK", "1")
	withAccess(t, "0.0.0.0", "off")
	db := testDB(t)
	deckMu.Lock()
	deckRevision = ""
	deckMu.Unlock()
	refreshDeckRevision(db)

	mux := http.NewServeMux()
	mux.Handle("/api/", handleMiddleware(db))
	mux.HandleFunc("/api/events", handleEvents)
	srv := httptest.NewServer(secure(mux))
	defer srv.Close()

	before := lastAlive.Load()
	req, _ := http.NewRequest("GET", srv.URL+"/api/events", nil)
	req.Header.Set("Authorization", "Bearer x") // sign-in is off, so any token passes
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	lines := make(chan string, 64)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			lines <- sc.Text()
		}
		close(lines)
	}()
	next := func(prefix string) string {
		t.Helper()
		deadline := time.After(3 * time.Second)
		for {
			select {
			case l, ok := <-lines:
				if !ok {
					t.Fatalf("stream closed waiting for %q", prefix)
				}
				if strings.HasPrefix(l, prefix) {
					return strings.TrimPrefix(l, prefix)
				}
			case <-deadline:
				t.Fatalf("no %q line", prefix)
			}
		}
	}
	next("event: deck")
	first := next("data: ")

	post, _ := http.NewRequest("POST", srv.URL+"/api/models", strings.NewReader(`{"name":"qwen3:8b","rating":5,"approved":true}`))
	post.Header.Set("Content-Type", "application/json")
	if r, err := http.DefaultClient.Do(post); err != nil || r.StatusCode >= 400 {
		t.Fatalf("add card: %v %v", r, err)
	}
	next("event: deck")
	if rev := next("data: "); rev == first || rev == "" {
		t.Errorf("revision after a change: %q (was %q)", rev, first)
	}
	if lastAlive.Load() != before {
		t.Error("a program's event stream must not count as an open page")
	}
}

func TestScoreboardHistory(t *testing.T) {
	db := testDB(t)
	api(t, db, "POST", "/api/models", `{"name":"flip"}`)
	api(t, db, "POST", "/api/models", `{"name":"steady"}`)
	now := time.Now()
	log := func(id int, name, kind, detail string, at time.Time) {
		t.Helper()
		if _, err := db.Exec(`INSERT INTO history (model_id, name, kind, detail, at) VALUES (?, ?, ?, ?, ?)`, id, name, kind, detail, at.UTC()); err != nil {
			t.Fatal(err)
		}
	}
	old := now.AddDate(-1, 0, 0) // before the 12 weeks: counts for changes of mind and "first", not for days
	log(2, "steady", "kept", "", old)
	for i, k := range []string{"kept", "dropped", "kept"} { // two changes of mind
		log(1, "flip", k, "", now.Add(time.Duration(i-10)*time.Hour))
	}
	log(2, "steady", "rated", "3>5", now.Add(-time.Hour))

	sb, err := buildScoreboard(db)
	if err != nil {
		t.Fatal(err)
	}
	h := sb.History
	if h.Flips != 2 || len(h.Mind) != 1 || h.Mind[0] != (HistoryMind{ID: 1, Name: "flip", Flips: 2, Kept: 2, Dropped: 1}) {
		t.Errorf("changes of mind: %d, %+v", h.Flips, h.Mind)
	}
	if h.First != old.Format("2006-01-02") {
		t.Errorf("first: %q, want %q", h.First, old.Format("2006-01-02"))
	}
	added, kept, dropped := 0, 0, 0
	for _, d := range h.Days {
		added, kept, dropped = added+d.Added, kept+d.Kept, dropped+d.Dropped
	}
	if added != 2 || kept != 2 || dropped != 1 { // the two adds came from the API
		t.Errorf("days: added %d kept %d dropped %d, %+v", added, kept, dropped, h.Days)
	}
	if len(h.Recent) != 7 || h.Recent[2].Kind != "rated" || h.Recent[6].At.Year() != old.Year() {
		t.Errorf("recent, newest first (the API's two adds, then the rating): %+v", h.Recent)
	}

	// A change to the battle record alone changes the revision
	log(1, "flip", "dropped", "", now)
	if after, _ := buildScoreboard(db); after.Revision == sb.Revision || after.History.Flips != 3 {
		t.Errorf("after one more change of mind: %+v", after.History)
	}
}
