package main

// App mode: started from an icon (macOS "LLM Deckbuilder.app", or the Linux
// launcher with --app) there's no terminal to quit from, so the program
// quits by itself once no browser tab has had it open for a few minutes.
// Open pages ping /api/alive every 20 seconds (static/alive.js). The
// countdown only starts after the first ping, so a browser that's slow to
// open never makes it quit early. Started any other way, nothing changes.

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
)

// Background tabs may be throttled to one timer a minute, so allow a few.
const appIdleQuit = 3 * time.Minute

var lastAlive atomic.Int64 // unix nanoseconds of the latest ping; 0 = none yet

// A page sends ?bye when it closes. In the app window, if no page pings
// again soon after (a reload or a link to another page does), the window was
// closed: quit. This matters on macOS, where closing a browser's last window
// leaves the browser running, so openAppWindow never sees it exit.
var byeGrace = 6 * time.Second

var quitApp func() // set by main once the server is up

func handleAlive(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
	if _, bye := r.URL.Query()["bye"]; !bye {
		lastAlive.Store(time.Now().UnixNano())
		return
	}
	// Only a POST (the page's sendBeacon) may close the window's app: the
	// cross-site check covers POSTs, so another website can't quit it.
	if r.Method != http.MethodPost {
		return
	}
	if !windowOpen.Load() || !localRequest(r) || quitApp == nil || serving {
		return
	}
	at := time.Now().UnixNano()
	log.Printf("app window: page closed; quitting in %v unless a page comes back", byeGrace)
	time.AfterFunc(byeGrace, func() {
		if lastAlive.Load() < at {
			log.Println("app window closed, quitting")
			quitApp()
		} else {
			log.Println("app window: a page came back (reload), staying")
		}
	})
}

// appLogPath: started from an icon there's no terminal to show the log, so
// it goes to a file (macOS: Console.app lists it under Log Reports).
func appLogPath() string {
	if home, err := os.UserHomeDir(); err == nil && runtime.GOOS == "darwin" {
		return filepath.Join(home, "Library", "Logs", "llm-deckbuilder-app.log")
	}
	return filepath.Join(ensureDataDir(), "app.log")
}

// startAppLog sends the log to appLogPath as well as stderr, starting the
// file afresh once it passes 1 MB.
func startAppLog() {
	p := appLogPath()
	os.MkdirAll(filepath.Dir(p), 0700)
	flags := os.O_CREATE | os.O_APPEND | os.O_WRONLY
	if fi, err := os.Stat(p); err == nil && fi.Size() > 1<<20 {
		flags |= os.O_TRUNC
	}
	f, err := os.OpenFile(p, flags, 0600)
	if err != nil {
		return
	}
	log.SetOutput(io.MultiWriter(os.Stderr, f))
	log.Printf("── LLM Deckbuilder %s starting (%s/%s, pid %d)", version, runtime.GOOS, runtime.GOARCH, os.Getpid())
}

// watchWindowPages quits once no page has been open for a while (macOS).
// In the app window: closing a browser's last window leaves the browser
// running, and the page's "bye" may never arrive. In a tab (the macOS
// default): the app has no Dock icon, and opening it again while it runs
// does nothing, so it shouldn't linger after the tab closes. The page's
// event stream is a sturdy sign: it drops whenever the page goes, however
// that happens. A reload reconnects within a second or two, well inside the
// grace period.
func watchWindowPages(grace time.Duration) {
	seen := false
	var emptySince time.Time
	for range time.Tick(time.Second) {
		if serving || quitApp == nil || (useWindow && !windowOpen.Load()) {
			continue
		}
		if localPages.Load() > 0 {
			seen, emptySince = true, time.Time{}
			continue
		}
		if !seen {
			continue // the window hasn't shown the page yet
		}
		if emptySince.IsZero() {
			emptySince = time.Now()
			log.Printf("no page open; quitting in %v unless one comes back", grace)
			continue
		}
		if time.Since(emptySince) >= grace {
			log.Println("still no page open, quitting")
			quitApp()
			return
		}
	}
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
			log.Printf("no LLM Deckbuilder page open for %v, quitting", appIdleQuit)
			cleanup()
			os.Exit(0)
		}
	}
}

// handleEvents keeps one connection open per page (Server-Sent Events). It
// sends this run's id, so a page left open across a restart notices the new
// run and reloads. The browser reconnects by itself within 2 seconds after
// the app stops, which is how a new run finds a tab it can reuse. An open
// connection also counts as a page being open.
// localPages counts pages open on this computer right now (each holds an
// event stream), so the app knows whether its window is showing.
var localPages atomic.Int32

func handleEvents(w http.ResponseWriter, r *http.Request) {
	f, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	// A program such as Home Assistant isn't a page: it mustn't keep the app
	// window's run alive or count as the window showing.
	page := !fromIntegration(r)
	if page && localRequest(r) { // pages open on this computer, e.g. the app window
		localPages.Add(1)
		defer localPages.Add(-1)
	}
	deck, rev := subscribeDeck()
	defer unsubscribeDeck(deck)
	if page {
		lastAlive.Store(time.Now().UnixNano())
	}
	fmt.Fprintf(w, "retry: 2000\ndata: %s\n\n", bootID)
	if rev != "" {
		writeDeckEvent(w, rev)
	}
	f.Flush()
	tick := time.NewTicker(25 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case rev := <-deck:
			writeDeckEvent(w, rev)
			f.Flush()
		case <-tick.C:
			if page {
				lastAlive.Store(time.Now().UnixNano())
			}
			fmt.Fprint(w, ": still here\n\n")
			f.Flush()
		}
	}
}
