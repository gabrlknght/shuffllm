package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A visitor signed in with VIEW_KEY can look but not change anything, and
// doesn't see where models are or what's on the network.
func TestViewOnlyKey(t *testing.T) {
	t.Setenv("VIEW_KEY", "just-looking-123")
	withAccess(t, "0.0.0.0", "owner-key-12345")
	t.Cleanup(func() { viewKey, viewTag = "", "" })
	db := testDB(t)
	migrateSources(db)
	db.Exec(`INSERT INTO models(name,provider,rating,seed_key,model_path) VALUES('m','Ollama @ finance-server',3,'remote:10.0.0.9:11434:m','/srv/models/m.gguf')`)
	app := secure(handleMiddleware(db))

	do := func(method, path, cookie string, body any) *httptest.ResponseRecorder {
		var b []byte
		if body != nil {
			b, _ = json.Marshal(body)
		}
		r := httptest.NewRequest(method, "http://192.168.50.137:9876"+path, bytes.NewReader(b))
		r.Host = "192.168.50.137:9876"
		if body != nil {
			r.Header.Set("Content-Type", "application/json")
		}
		if cookie != "" {
			r.AddCookie(&http.Cookie{Name: accessCookie, Value: cookie})
		}
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		return w
	}

	// Signing in with the view key gives the viewer cookie
	lw := httptest.NewRecorder()
	lr := httptest.NewRequest("POST", "http://192.168.50.137:9876/api/login", strings.NewReader(`{"key":"just-looking-123"}`))
	lr.Header.Set("Content-Type", "application/json")
	handleLogin(lw, lr)
	var cookie string
	for _, c := range lw.Result().Cookies() {
		if c.Name == accessCookie {
			cookie = c.Value
		}
	}
	if cookie != viewTag || cookie == accessTag {
		t.Fatalf("view key cookie = %q", cookie)
	}

	if w := do("GET", "/api/models", cookie, nil); w.Code != 200 {
		t.Fatalf("viewer can't see the deck: %d", w.Code)
	} else if s := w.Body.String(); strings.Contains(s, "finance-server") || strings.Contains(s, "/srv/models") || strings.Contains(s, "10.0.0.9") {
		t.Fatalf("viewer sees where models are: %s", s)
	}
	for _, c := range []struct{ method, path string }{
		{"PUT", "/api/models/1"}, {"POST", "/api/models"}, {"DELETE", "/api/models/1"},
		{"GET", "/api/sources"}, {"POST", "/api/sources/scan"}, {"PUT", "/api/sources/scan/networks"}, {"GET", "/api/network"}, {"GET", "/api/integration"}, {"POST", "/api/seed"},
	} {
		if w := do(c.method, c.path, cookie, map[string]any{"rating": 1}); w.Code != http.StatusForbidden {
			t.Errorf("viewer %s %s: %d, want 403", c.method, c.path, w.Code)
		}
	}
	var v map[string]any
	json.Unmarshal(do("GET", "/api/version", cookie, nil).Body.Bytes(), &v)
	if v["role"] != "viewer" || v["hostname"] != nil {
		t.Errorf("version for a viewer: %v", v)
	}

	// The owner's key still does everything
	if w := do("PUT", "/api/models/1", accessTag, map[string]any{"name": "m", "rating": 4}); w.Code != 200 {
		t.Errorf("owner PUT: %d %s", w.Code, w.Body.String())
	}
	if w := do("GET", "/api/sources", accessTag, nil); w.Code != 200 {
		t.Errorf("owner sources: %d", w.Code)
	}
}
