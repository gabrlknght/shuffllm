package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	t.Setenv("DB_DIR", t.TempDir())
	db := openDB()
	t.Cleanup(func() { db.Close() })
	return db
}

func api(t *testing.T, db *sql.DB, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	w := httptest.NewRecorder()
	handleMiddleware(db).ServeHTTP(w, r)
	if w.Code >= 400 {
		t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
	}
	return w
}

func kinds(t *testing.T, db *sql.DB, id int64) string {
	t.Helper()
	var es []HistoryEntry
	json.Unmarshal(api(t, db, "GET", fmt.Sprintf("/api/history?model=%d", id), "").Body.Bytes(), &es)
	var ks []string
	for _, e := range es {
		k := e.Kind
		if e.Detail != "" {
			k += "(" + e.Detail + ")"
		}
		ks = append(ks, k)
	}
	return strings.Join(ks, " ")
}

func TestBattleRecord(t *testing.T) {
	db := testDB(t)
	var m Model
	json.Unmarshal(api(t, db, "POST", "/api/models", `{"name":"qwen3:8b","category":"general"}`).Body.Bytes(), &m)
	put := func(body string) {
		db.Exec(`UPDATE history SET at=datetime(at, '-5 minutes')`) // each change a while after the last
		api(t, db, "PUT", fmt.Sprintf("/api/models/%d", m.ID), body)
	}
	put(`{"name":"qwen3:8b","approved":true,"rating":4}`)
	put(`{"name":"qwen3:8b","approved":true,"rating":4,"notes":"just a note"}`) // no change of verdict or rating
	put(`{"name":"qwen3:8b","approved":false,"rating":2}`)
	put(`{"name":"qwen3:8b","approved":null,"rating":2}`)
	if got, want := kinds(t, db, m.ID), "added kept rated(0>4) dropped rated(4>2) cleared"; got != want {
		t.Errorf("record = %q\nwant      %q", got, want)
	}

	// Delete, then undo: the record follows the re-created card, and the undo leaves no trace
	var full Model
	json.Unmarshal(api(t, db, "GET", fmt.Sprintf("/api/models/%d", m.ID), "").Body.Bytes(), &full)
	api(t, db, "DELETE", fmt.Sprintf("/api/models/%d", m.ID), "")
	if got := kinds(t, db, m.ID); !strings.HasSuffix(got, "cleared deleted") {
		t.Errorf("after delete: %q", got)
	}
	b, _ := json.Marshal(full)
	var back Model
	json.Unmarshal(api(t, db, "POST", "/api/models/restore", string(b)).Body.Bytes(), &back)
	if got, want := kinds(t, db, back.ID), "added kept rated(0>4) dropped rated(4>2) cleared"; got != want {
		t.Errorf("after undo = %q\nwant         %q", got, want)
	}
}

func TestMakerAndArtKeptUnlessSent(t *testing.T) {
	db := testDB(t)
	var m Model
	json.Unmarshal(api(t, db, "POST", "/api/models", `{"name":"my-model","maker":"Qwen","art":"emoji"}`).Body.Bytes(), &m)
	if m.Maker != "qwen" || m.Art != "emoji" {
		t.Fatalf("maker/art on create: %q %q", m.Maker, m.Art)
	}
	api(t, db, "PUT", fmt.Sprintf("/api/models/%d", m.ID), `{"name":"my-model","approved":true}`) // a swipe sends neither
	json.Unmarshal(api(t, db, "GET", fmt.Sprintf("/api/models/%d", m.ID), "").Body.Bytes(), &m)
	if m.Maker != "qwen" || m.Art != "emoji" {
		t.Errorf("a swipe must not clear maker/art: %q %q", m.Maker, m.Art)
	}
	api(t, db, "PUT", fmt.Sprintf("/api/models/%d", m.ID), `{"name":"my-model","maker":"<script>","art":"weird"}`)
	json.Unmarshal(api(t, db, "GET", fmt.Sprintf("/api/models/%d", m.ID), "").Body.Bytes(), &m)
	if m.Maker != "" || m.Art != "" {
		t.Errorf("bad values must be cleaned: %q %q", m.Maker, m.Art)
	}
}

func TestReachKeptUnlessSent(t *testing.T) {
	db := testDB(t)
	var m Model
	json.Unmarshal(api(t, db, "POST", "/api/models", `{"name":"Claude Opus 5.5","reach":"frontier"}`).Body.Bytes(), &m)
	if m.Reach != "frontier" {
		t.Fatalf("reach on create: %q", m.Reach)
	}
	api(t, db, "PUT", fmt.Sprintf("/api/models/%d", m.ID), `{"name":"Claude Opus 5.5","approved":false}`) // a swipe doesn't send it
	json.Unmarshal(api(t, db, "GET", fmt.Sprintf("/api/models/%d", m.ID), "").Body.Bytes(), &m)
	if m.Reach != "frontier" {
		t.Errorf("a swipe must not clear reach: %q", m.Reach)
	}
	for in, want := range map[string]string{"local": "local", "": "", "cloud": ""} {
		api(t, db, "PUT", fmt.Sprintf("/api/models/%d", m.ID), fmt.Sprintf(`{"name":"Claude Opus 5.5","reach":%q}`, in))
		json.Unmarshal(api(t, db, "GET", fmt.Sprintf("/api/models/%d", m.ID), "").Body.Bytes(), &m)
		if m.Reach != want {
			t.Errorf("reach %q saved as %q, want %q", in, m.Reach, want)
		}
	}
}

// A copy remembers its original through edits and undo (the cleanup's warning
// depends on it), and a view-only visitor never sees it.
func TestCopyOfKept(t *testing.T) {
	const from = "remote:10.0.0.9:11434:qwen3:8b"
	db := testDB(t)
	var m, back Model
	json.Unmarshal(api(t, db, "POST", "/api/models", `{"name":"qwen3:8b (copy)","copy_of":"`+from+`"}`).Body.Bytes(), &m)
	path := fmt.Sprintf("/api/models/%d", m.ID)
	api(t, db, "PUT", path, `{"name":"my variant","approved":true,"copy_of":"changed"}`)
	json.Unmarshal(api(t, db, "GET", path, "").Body.Bytes(), &m)
	if m.Name != "my variant" || m.CopyOf != from {
		t.Errorf("after a rename: %q copy of %q", m.Name, m.CopyOf)
	}
	b, _ := json.Marshal(m)
	api(t, db, "DELETE", path, "")
	json.Unmarshal(api(t, db, "POST", "/api/models/restore", string(b)).Body.Bytes(), &back)
	if back.CopyOf != from {
		t.Errorf("after undo: copy of %q", back.CopyOf)
	}
	if v := forViewer(back); v.CopyOf != "" {
		t.Errorf("a viewer sees %q", v.CopyOf)
	}
}

func TestHistoryBackfill(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DB_DIR", dir)
	// A deck from before the battle record existed
	raw, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "models.db"))
	if err != nil {
		t.Fatal(err)
	}
	raw.Exec(`CREATE TABLE models (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, provider TEXT DEFAULT '', quant TEXT DEFAULT '',
		size_gb REAL DEFAULT 0, rating INTEGER DEFAULT 0, approved INTEGER DEFAULT NULL, notes TEXT DEFAULT '', category TEXT DEFAULT 'general',
		emoji TEXT DEFAULT '', created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP, updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP)`)
	raw.Exec(`INSERT INTO models(name, approved, created_at, updated_at) VALUES ('kept-one', 1, '2026-11-01 10:00:00', '2026-11-02 10:00:00'),
		('dropped-one', 0, '2026-11-01 10:00:00', '2026-11-03 10:00:00'), ('unseen-one', NULL, '2026-11-01 10:00:00', '2026-11-01 10:00:00')`)
	raw.Close()

	db := openDB()
	defer db.Close()
	for id, want := range map[int64]string{1: "added kept(first)", 2: "added dropped(first)", 3: "added"} {
		if got := kinds(t, db, id); got != want {
			t.Errorf("card %d: %q, want %q", id, got, want)
		}
	}
	var es []HistoryEntry
	json.Unmarshal(api(t, db, "GET", "/api/history?model=2", "").Body.Bytes(), &es)
	if len(es) == 2 && es[1].At.Format("2006-01-02") != "2026-11-03" {
		t.Errorf("the verdict should be dated by the card's last change: %v", es[1].At)
	}
	// Opening it again doesn't add the starting record twice
	db.Close()
	db = openDB()
	if got := kinds(t, db, 1); got != "added kept(first)" {
		t.Errorf("reopened: %q", got)
	}
}

func TestQuickChangesFold(t *testing.T) {
	db := testDB(t)
	var m Model
	json.Unmarshal(api(t, db, "POST", "/api/models", `{"name":"gemma4:4b"}`).Body.Bytes(), &m)
	put := func(body string) { api(t, db, "PUT", fmt.Sprintf("/api/models/%d", m.ID), body) }
	put(`{"name":"gemma4:4b","approved":true}`)
	put(`{"name":"gemma4:4b","approved":null}`) // undo straight away
	if got := kinds(t, db, m.ID); got != "added" {
		t.Errorf("a swipe and its undo should cancel out: %q", got)
	}
	put(`{"name":"gemma4:4b","approved":false,"rating":3}`)
	put(`{"name":"gemma4:4b","approved":false,"rating":4}`)
	put(`{"name":"gemma4:4b","approved":false,"rating":5}`)
	if got := kinds(t, db, m.ID); got != "added dropped rated(0>5)" {
		t.Errorf("star clicks in a row should make one entry: %q", got)
	}
	db.Exec(`UPDATE history SET at=datetime(at, '-5 minutes')`)
	put(`{"name":"gemma4:4b","approved":null,"rating":5}`) // a later change of mind stays
	if got := kinds(t, db, m.ID); got != "added dropped rated(0>5) cleared" {
		t.Errorf("a change a while later is recorded: %q", got)
	}
}

func TestDataDirMovesFromLLMDeckbuilder(t *testing.T) {
	base := t.TempDir()
	t.Setenv("XDG_DATA_HOME", base)
	t.Setenv("DB_DIR", "")
	old := filepath.Join(base, "llm-deckbuilder")
	os.MkdirAll(old, 0700)
	os.WriteFile(filepath.Join(old, "models.db"), []byte("x"), 0600)
	if runtime.GOOS != "linux" {
		t.Skip("XDG_DATA_HOME only applies on Linux")
	}
	got := defaultDataDir()
	if got != filepath.Join(base, "shuffllm") {
		t.Fatalf("data dir = %s", got)
	}
	if b, err := os.ReadFile(filepath.Join(got, "models.db")); err != nil || string(b) != "x" {
		t.Fatalf("deck not moved: %v", err)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatalf("old folder still there")
	}
}
