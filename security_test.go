package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAllowedHost(t *testing.T) {
	t.Setenv("ALLOWED_HOSTS", "deck.example.com")
	ok := []string{"localhost:9876", "127.0.0.1:9876", "[::1]:9876", "192.168.1.20:9876", "homelab:9876", "rig.lan", "box.local:9876", "nas.home.arpa", "deck.example.com"}
	bad := []string{"evil.com", "attacker.example.net:9876", "127.0.0.1.nip.io", ""}
	for _, h := range ok {
		if !allowedHost(h) {
			t.Errorf("%q should be allowed", h)
		}
	}
	for _, h := range bad {
		if allowedHost(h) {
			t.Errorf("%q should be refused (DNS rebinding)", h)
		}
	}
}

func TestSecureMiddleware(t *testing.T) {
	h := secure(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	cases := []struct {
		name, method, host, origin, site, ctype, body string
		want                                          int
	}{
		{"page from localhost", "GET", "localhost:9876", "", "", "", "", 200},
		{"rebinding host", "GET", "evil.com:9876", "", "", "", "", 421},
		{"same-origin JSON write", "POST", "localhost:9876", "http://localhost:9876", "same-origin", "application/json", "{}", 200},
		{"curl JSON write", "PUT", "127.0.0.1:9876", "", "", "application/json", "{}", 200},
		{"bodyless POST from the app", "POST", "localhost:9876", "http://localhost:9876", "same-origin", "", "", 200},
		{"cross-site POST", "POST", "localhost:9876", "https://evil.com", "cross-site", "text/plain", "{}", 403},
		{"cross-site without fetch metadata", "POST", "localhost:9876", "https://evil.com", "", "application/json", "{}", 403},
		{"opaque origin", "DELETE", "localhost:9876", "null", "", "", "", 403},
		{"other port on same machine", "POST", "localhost:9876", "http://localhost:3000", "same-site", "application/json", "{}", 403},
		{"text/plain body (no preflight)", "POST", "localhost:9876", "", "", "text/plain", `{"name":"x"}`, 415},
	}
	for _, c := range cases {
		req := httptest.NewRequest(c.method, "http://"+c.host+"/api/models", strings.NewReader(c.body))
		req.Host = c.host
		if c.origin != "" {
			req.Header.Set("Origin", c.origin)
		}
		if c.site != "" {
			req.Header.Set("Sec-Fetch-Site", c.site)
		}
		if c.ctype != "" {
			req.Header.Set("Content-Type", c.ctype)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s: got %d, want %d", c.name, rec.Code, c.want)
		}
		if rec.Header().Get("Content-Security-Policy") == "" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: security headers missing", c.name)
		}
	}
}

func TestCleanCategory(t *testing.T) {
	for in, want := range map[string]string{"Coder": "coder", " chat ": "chat", `"><img src=x onerror=alert(1)>`: "general", "": "general"} {
		if got := cleanCategory(in); got != want {
			t.Errorf("cleanCategory(%q) = %q, want %q", in, got, want)
		}
	}
}
