package main

// App mode: started from an icon (macOS "LLM Deckbuilder.app", or the Linux
// launcher with --app) there's no terminal to quit from, so the program
// quits by itself once no browser tab has had it open for a few minutes.
// Open pages ping /api/alive every 20 seconds (static/alive.js). The
// countdown only starts after the first ping, so a browser that's slow to
// open never makes it quit early. Started any other way, nothing changes.

import (
	"log"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

// Background tabs may be throttled to one timer a minute, so allow a few.
const appIdleQuit = 3 * time.Minute

var lastAlive atomic.Int64 // unix nanoseconds of the latest ping; 0 = none yet

func handleAlive(w http.ResponseWriter, r *http.Request) {
	lastAlive.Store(time.Now().UnixNano())
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

// inAppBundle reports whether this binary runs from inside a macOS .app.
func inAppBundle() bool {
	exe, err := os.Executable()
	return err == nil && strings.Contains(exe, ".app/Contents/MacOS/")
}

// quitWhenIdle exits (after cleanup) once pages stop pinging.
func quitWhenIdle(cleanup func()) {
	for range time.Tick(15 * time.Second) {
		last := lastAlive.Load()
		if last != 0 && time.Since(time.Unix(0, last)) > appIdleQuit {
			log.Printf("no LLM Deckbuilder page open for %v — quitting", appIdleQuit)
			cleanup()
			os.Exit(0)
		}
	}
}
