package main

// Lock-down settings, for a deck that should be able to do less. All are off
// unless set, and each can only take abilities away:
//
//   SCAN=off          no network scan: the app never sweeps your network
//                     for model servers.
//   SOURCES_LOCKED=1  the list of servers is fixed: nobody can add, change,
//                     remove or test an address through the app, and there's
//                     no scan. Import still reads the servers already saved
//                     (and those set with OLLAMA_URL, OPENAI_ENDPOINTS…).
//   READ_ONLY=1       nothing changes through the app, for anyone, this
//                     computer included: no ratings, edits, imports, deletes,
//                     sources, tokens. Signing in and the app window's own
//                     controls still work. It also skips the first-run import.
//
// They're read once at start, so changing them means restarting the app;
// whoever can do that controls the deck anyway.

import (
	"log"
	"net/http"
	"os"
	"strings"
)

var (
	scanOff       bool
	sourcesLocked bool
	readOnly      bool
)

func envOn(k string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(k))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

func setupLockdown() {
	scanOff = strings.EqualFold(strings.TrimSpace(os.Getenv("SCAN")), "off")
	sourcesLocked = envOn("SOURCES_LOCKED")
	readOnly = envOn("READ_ONLY")
	if readOnly {
		log.Println("   READ_ONLY=1: nobody can change the deck through the app")
	}
	if sourcesLocked {
		log.Println("   SOURCES_LOCKED=1: the server list can't be changed, and there's no network scan")
	} else if scanOff {
		log.Println("   SCAN=off: no network scan")
	}
}

// Requests read-only mode still lets through: they change nothing in the deck.
var readOnlyAllowed = []string{"/api/login", "/api/quit", "/api/show", "/api/open"}

// lockdownRefused answers a request that a lock-down setting forbids. It
// reports whether it did. It applies to every caller, this computer included.
func lockdownRefused(w http.ResponseWriter, r *http.Request) bool {
	p := r.URL.Path
	if !strings.HasPrefix(p, "/api/") || r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
		return false
	}
	refuse := func(setting, msg string) bool {
		audit(r, "refused", map[string]any{"setting": setting, "method": r.Method, "path": p})
		writeJSON(w, http.StatusForbidden, map[string]string{"error": msg, "setting": setting})
		return true
	}
	if readOnly {
		for _, ok := range readOnlyAllowed {
			if p == ok {
				return false
			}
		}
		return refuse("READ_ONLY", "this deck is read-only (READ_ONLY=1)")
	}
	inSources := p == "/api/sources" || strings.HasPrefix(p, "/api/sources/")
	if sourcesLocked && inSources {
		return refuse("SOURCES_LOCKED", "the server list is locked (SOURCES_LOCKED=1)")
	}
	if scanOff && (p == "/api/sources/scan" || strings.HasPrefix(p, "/api/sources/scan/")) {
		return refuse("SCAN", "network scan is turned off (SCAN=off)")
	}
	return false
}

// lockdownInfo: what the page needs to hide the controls that would be refused.
func lockdownInfo() map[string]bool {
	return map[string]bool{"read_only": readOnly, "sources_locked": sourcesLocked, "scan": !scanOff && !sourcesLocked}
}
