package main

import (
	"encoding/json"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// withLockdown sets the lock-down environment and reads it, as at start.
func withLockdown(t *testing.T, scan, locked, ro string) {
	t.Helper()
	t.Setenv("SCAN", scan)
	t.Setenv("SOURCES_LOCKED", locked)
	t.Setenv("READ_ONLY", ro)
	setupLockdown()
	t.Cleanup(func() { scanOff, sourcesLocked, readOnly = false, false, false })
}

// lockApp: the app as served, called from this computer (no sign-in needed),
// so every refusal below comes from the lock-down settings alone.
func lockApp(t *testing.T) func(method, path, body string) *httptest.ResponseRecorder {
	db := testDB(t)
	migrateSources(db)
	db.Exec(`INSERT INTO models(name,provider,rating) VALUES('m','Ollama',3)`)
	db.Exec(`INSERT INTO sources(url,label,kind,enabled) VALUES('http://10.0.0.5:8080','rig','llamacpp',1)`)
	app := secure(handleMiddleware(db))
	return func(method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://127.0.0.1:9876"+path, strings.NewReader(body))
		r.RemoteAddr = "127.0.0.1:50000"
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		return w
	}
}

func refusedBy(w *httptest.ResponseRecorder, setting string) bool {
	var b struct{ Setting string }
	json.Unmarshal(w.Body.Bytes(), &b)
	return w.Code == 403 && b.Setting == setting
}

// READ_ONLY=1: no change goes through, from anyone, this computer included.
// Looking still works, and so do sign-in and the app window's controls.
func TestReadOnly(t *testing.T) {
	withLockdown(t, "", "", "1")
	do := lockApp(t)
	for _, c := range []struct{ method, path, body string }{
		{"POST", "/api/models", `{"name":"x"}`},
		{"PUT", "/api/models/1", `{"rating":5}`},
		{"DELETE", "/api/models/1", ""},
		{"POST", "/api/models/restore", `{}`},
		{"POST", "/api/seed", `{}`},
		{"POST", "/api/seed/restore", `{"keys":[]}`},
		{"POST", "/api/sources", `{"url":"10.0.0.6:8080"}`},
		{"DELETE", "/api/sources/1", ""},
		{"POST", "/api/sources/scan", `{}`},
		{"POST", "/api/integration", `{}`},
		{"POST", "/api/audit", `{"action":"x"}`},
	} {
		if w := do(c.method, c.path, c.body); !refusedBy(w, "READ_ONLY") {
			t.Errorf("READ_ONLY=1 let %s %s through: %d %s", c.method, c.path, w.Code, w.Body.String())
		}
	}
	for _, p := range []string{"/api/models", "/api/stats", "/api/sources", "/api/scoreboard"} {
		if w := do("GET", p, ""); w.Code != 200 {
			t.Errorf("READ_ONLY=1 blocked looking at %s: %d", p, w.Code)
		}
	}
	for _, p := range readOnlyAllowed {
		if w := do("POST", p, `{}`); refusedBy(w, "READ_ONLY") {
			t.Errorf("READ_ONLY=1 refused %s, which changes nothing", p)
		}
	}
	var m []map[string]any
	json.Unmarshal(do("GET", "/api/models", "").Body.Bytes(), &m)
	if len(m) != 1 || m[0]["rating"] != float64(3) {
		t.Errorf("the deck changed under READ_ONLY=1: %v", m)
	}
}

// SOURCES_LOCKED=1: the server list can't change and no address can be
// tried, scanned or added; the rest of the deck works as usual.
func TestSourcesLocked(t *testing.T) {
	withLockdown(t, "", "1", "")
	do := lockApp(t)
	for _, c := range []struct{ method, path, body string }{
		{"POST", "/api/sources", `{"url":"10.0.0.6:8080"}`},
		{"PUT", "/api/sources/1", `{"url":"10.0.0.7:8080"}`},
		{"DELETE", "/api/sources/1", ""},
		{"POST", "/api/sources/test", `{"url":"10.0.0.6:8080"}`},
		{"POST", "/api/sources/scan", `{}`},
	} {
		if w := do(c.method, c.path, c.body); !refusedBy(w, "SOURCES_LOCKED") {
			t.Errorf("SOURCES_LOCKED=1 let %s %s through: %d %s", c.method, c.path, w.Code, w.Body.String())
		}
	}
	if w := do("GET", "/api/sources", ""); w.Code != 200 || !strings.Contains(w.Body.String(), "10.0.0.5") {
		t.Errorf("the saved servers should still be listed: %d %s", w.Code, w.Body.String())
	}
	if w := do("PUT", "/api/models/1", `{"rating":5}`); w.Code != 200 {
		t.Errorf("rating should still work: %d %s", w.Code, w.Body.String())
	}
}

// SCAN=off: no scan; adding a server by its address still works.
func TestScanOff(t *testing.T) {
	withLockdown(t, "off", "", "")
	do := lockApp(t)
	if w := do("POST", "/api/sources/scan", `{}`); !refusedBy(w, "SCAN") {
		t.Errorf("SCAN=off let a scan through: %d %s", w.Code, w.Body.String())
	}
	if w := do("POST", "/api/sources/test", `{"url":"not a url"}`); w.Code == 403 {
		t.Errorf("SCAN=off shouldn't block testing an address: %s", w.Body.String())
	}
}

// The page learns what's off from /api/version, so it can hide those controls.
func TestLockdownInVersion(t *testing.T) {
	for _, c := range []struct {
		scan, locked, ro string
		want             map[string]bool
	}{
		{"", "", "", map[string]bool{"read_only": false, "sources_locked": false, "scan": true}},
		{"off", "", "", map[string]bool{"read_only": false, "sources_locked": false, "scan": false}},
		{"", "1", "", map[string]bool{"read_only": false, "sources_locked": true, "scan": false}},
		{"", "", "yes", map[string]bool{"read_only": true, "sources_locked": false, "scan": true}},
		{"no", "0", "false", map[string]bool{"read_only": false, "sources_locked": false, "scan": true}},
	} {
		withLockdown(t, c.scan, c.locked, c.ro)
		var v map[string]any
		json.Unmarshal(lockApp(t)("GET", "/api/version", "").Body.Bytes(), &v)
		for k, want := range c.want {
			if v[k] != want {
				t.Errorf("SCAN=%q SOURCES_LOCKED=%q READ_ONLY=%q: %s = %v, want %v", c.scan, c.locked, c.ro, k, v[k], want)
			}
		}
	}
}

// Installing the service keeps the security settings that were set.
func TestServiceKeepsSecuritySettings(t *testing.T) {
	for _, k := range []string{"ACCESS_KEY", "VIEW_KEY", "ALLOWED_HOSTS", "ALLOW_OPEN_NETWORK", "ALLOW_PUBLIC_SOURCES", "SCAN", "SOURCES_LOCKED", "READ_ONLY"} {
		if !slices.Contains(serviceEnvKeys, k) {
			t.Errorf("%s isn't carried into the service", k)
		}
	}
}
