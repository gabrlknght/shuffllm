package main

// Request hardening for a local web app with no login:
//
//   - DNS rebinding: a malicious site can point its own domain at 127.0.0.1
//     and then talk to this app "same-origin". Requests must therefore be
//     addressed to an IP literal, localhost, a single-label or local-only
//     name (homelab, rig.lan, box.local, x.home.arpa, x.internal), or a
//     name listed in ALLOWED_HOSTS.
//   - Cross-site requests: changes (POST/PUT/DELETE) coming from another
//     site are refused, using the browser's Origin and Sec-Fetch-Site
//     headers. Requests with a body must be JSON, which browsers can't send
//     cross-site without a preflight this app never approves.
//   - Security headers on every response, and a 1 MB cap on request bodies.

import (
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
)

const maxBodyBytes = 1 << 20

var localSuffixes = []string{".local", ".lan", ".home.arpa", ".internal", ".localhost"}

func allowedHost(hostport string) bool {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	host = strings.ToLower(strings.Trim(host, "[]"))
	if host == "" {
		return false
	}
	if net.ParseIP(host) != nil || host == "localhost" {
		return true
	}
	if !strings.Contains(host, ".") { // single-label names can't come from public DNS
		return true
	}
	for _, s := range localSuffixes {
		if strings.HasSuffix(host, s) {
			return true
		}
	}
	for _, h := range strings.Split(os.Getenv("ALLOWED_HOSTS"), ",") {
		if h = strings.ToLower(strings.TrimSpace(h)); h != "" && h == host {
			return true
		}
	}
	return false
}

// sameOrigin reports whether a state-changing request may proceed.
func sameOrigin(r *http.Request) bool {
	switch r.Header.Get("Sec-Fetch-Site") {
	case "", "same-origin", "none":
	default: // "cross-site" or "same-site" (another port or subdomain)
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true // browsers always send Origin cross-site; none means curl or similar
	}
	u, err := url.Parse(origin) // "null" (sandboxed/opaque origins) fails the host match below
	return err == nil && u.Host != "" && strings.EqualFold(u.Host, r.Host)
}

func securityHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Content-Security-Policy",
		"default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; "+
			"img-src 'self' data: blob:; font-src 'self'; connect-src 'self'; "+
			"object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
}

func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		securityHeaders(w)
		if !allowedHost(r.Host) {
			http.Error(w, "Unrecognized host. If you reach ShuffLLM by a custom name, add it to ALLOWED_HOSTS.", http.StatusMisdirectedRequest)
			return
		}
		if requireAccess(w, r) {
			return
		}
		if viewerRefused(w, r) {
			return
		}
		if lockdownRefused(w, r) {
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") && r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			if !sameOrigin(r) {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "cross-site request refused"})
				return
			}
			if r.ContentLength != 0 && !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
				writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "requests with a body must be application/json"})
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		}
		next.ServeHTTP(w, r)
	})
}

var validCategories = map[string]bool{"general": true, "coder": true, "reasoning": true, "chat": true, "creative": true}

// cleanCategory keeps category to the known set (it ends up in HTML class names).
func cleanCategory(c string) string {
	c = strings.ToLower(strings.TrimSpace(c))
	if validCategories[c] {
		return c
	}
	return "general"
}
