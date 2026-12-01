package main

// Access key for network use. When the app listens beyond this machine
// (--serve, HOST=0.0.0.0, Docker), browsers on other devices sign in once
// with the access key and get a cookie for a year. Requests from this
// machine itself never need it. Without the key, other devices see only the
// sign-in page.
//
// The key is made on first use and saved as <data dir>/access-key (owner
// only). ACCESS_KEY sets your own (8+ characters), and ACCESS_KEY=off turns
// sign-in off, for a network where everyone may edit the deck.

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const accessCookie = "deck_access"

var (
	accessKey string // "" = sign-in off
	accessTag string // the cookie value that proves the key: sha256 of it
	// VIEW_KEY, optional: a second key for people who may only look. They
	// see the deck, Ranks, Stats and Trends; they can't change anything, and
	// they don't see where models are (servers, paths, machines), the
	// sources, the network page or cleanup instructions.
	viewKey string
	viewTag string
)

// isLoopbackHost: does this listen address keep the app on this machine?
func isLoopbackHost(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

// setupAccess turns sign-in on when the app listens beyond this machine.
// setupAccess makes (or loads) the access key. It exists even when the
// app listens only on this machine, because a reverse proxy on the same
// host forwards other people's requests from 127.0.0.1; those must sign in
// too (see localRequest). Desktop use never sees the sign-in page.
func setupAccess(host, dataDir string) {
	env := strings.TrimSpace(os.Getenv("ACCESS_KEY"))
	if strings.EqualFold(env, "off") {
		if !isLoopbackHost(host) {
			// Open to the whole network only when asked for twice
			if os.Getenv("ALLOW_OPEN_NETWORK") != "1" {
				fatalf("ACCESS_KEY=off would let anyone on your network view and edit this deck, scan the network and read where your models are. Set ALLOW_OPEN_NETWORK=1 as well if that's what you want.")
			}
			log.Println("⚠  ACCESS_KEY=off and ALLOW_OPEN_NETWORK=1: anyone on your network can view and edit this deck")
			openNetwork = true
		}
		return
	}
	key := env
	if key != "" && len(key) < 8 {
		log.Fatalf("ACCESS_KEY must be at least 8 characters (or \"off\")")
	}
	if key == "" {
		key = loadOrMakeKey(filepath.Join(dataDir, "access-key"))
	}
	accessKey = key
	// The old name stays in the salt: changing it would sign every browser out.
	sum := sha256.Sum256([]byte("llm-deckbuilder access:" + key))
	accessTag = hex.EncodeToString(sum[:])
	if vk := strings.TrimSpace(os.Getenv("VIEW_KEY")); vk != "" {
		if len(vk) < 8 || strings.EqualFold(vk, key) {
			fatalf("VIEW_KEY must be at least 8 characters and differ from the access key")
		}
		viewKey = vk
		vs := sha256.Sum256([]byte("shuffllm view:" + vk))
		viewTag = hex.EncodeToString(vs[:])
	}
}

// fatalf stops the app on a setting that isn't safe (tests replace it).
var fatalf = log.Fatalf

// openNetwork: sign-in turned off on purpose for a network listener.
var openNetwork bool

// isViewer: signed in with the view-only key (never this machine itself).
func isViewer(r *http.Request) bool {
	if viewTag == "" || localRequest(r) {
		return false
	}
	c, err := r.Cookie(accessCookie)
	return err == nil && subtle.ConstantTimeCompare([]byte(c.Value), []byte(viewTag)) == 1
}

// Owner-only API paths: what's on the network and where models are.
var viewerBlocked = []string{"/api/sources", "/api/network", "/api/integration", "/api/missing", "/api/seed", "/api/audit", "/api/update"}

// viewerRefused answers a view-only request that would change something or
// reach owner-only data. It reports whether it did.
func viewerRefused(w http.ResponseWriter, r *http.Request) bool {
	if !isViewer(r) || !strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api/login" {
		return false
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "view-only access: this key can't change the deck"})
		return true
	}
	for _, p := range viewerBlocked {
		if r.URL.Path == p || strings.HasPrefix(r.URL.Path, p+"/") {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "view-only access"})
			return true
		}
	}
	return false
}

func loadOrMakeKey(path string) string {
	if b, err := os.ReadFile(path); err == nil {
		if k := strings.TrimSpace(string(b)); len(k) >= 8 {
			return k
		}
	}
	key := newAccessKey()
	if err := os.WriteFile(path, []byte(key+"\n"), 0600); err != nil {
		log.Printf("couldn't save the access key to %s (%v); it changes on each start", path, err)
	}
	return key
}

// newAccessKey: 12 characters from an alphabet without look-alikes
// (about 60 bits), grouped for reading aloud: "k7m2-q9xp-4tfa".
func newAccessKey() string {
	const alphabet = "abcdefghjkmnpqrstuvwxyz23456789"
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		log.Fatal(err)
	}
	out := make([]byte, 0, 14)
	for i, c := range b {
		if i == 4 || i == 8 {
			out = append(out, '-')
		}
		out = append(out, alphabet[int(c)%len(alphabet)])
	}
	return string(out)
}

// Files the sign-in page needs before you're signed in.
var publicPaths = []string{"/login.html", "/api/login", "/page.css", "/footer.css", "/i18n.js", "/logo.svg",
	"/favicon.svg", "/icon.svg", "/icon-192.png", "/icon-512.png", "/apple-touch-icon.png", "/manifest.webmanifest", "/fonts/", "/i18n/", "/badges/"}

func isPublicPath(p string) bool {
	for _, pub := range publicPaths {
		if p == pub || (strings.HasSuffix(pub, "/") && strings.HasPrefix(p, pub)) {
			return true
		}
	}
	return false
}

// signedIn: sign-in is off, the request comes from this machine, or it
// carries the cookie.
func signedIn(r *http.Request) bool {
	if accessKey == "" || localRequest(r) {
		return true
	}
	c, err := r.Cookie(accessCookie)
	return err == nil && (subtle.ConstantTimeCompare([]byte(c.Value), []byte(accessTag)) == 1 ||
		(viewTag != "" && subtle.ConstantTimeCompare([]byte(c.Value), []byte(viewTag)) == 1))
}

// requireAccess answers for requests that aren't signed in. It reports
// whether it did.
func requireAccess(w http.ResponseWriter, r *http.Request) bool {
	if signedIn(r) || isPublicPath(r.URL.Path) {
		return false
	}
	// A program with the read-only token (Home Assistant) gets the
	// scoreboard and its events, and nothing else.
	if bearer(r) != "" {
		client := clientAddr(r)
		switch {
		case tooManyFailures(client):
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too many attempts, wait a minute"})
		case !tokenOK(r):
			noteFailure(client)
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "wrong or revoked token"})
		case !integrationPath(r):
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "the read-only token opens only the scoreboard"})
		default:
			return false
		}
		return true
	}
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "sign in with the access key"})
		return true
	}
	next := r.URL.Path
	if next == "" || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") {
		next = "/"
	}
	http.Redirect(w, r, "/login.html?next="+url.QueryEscape(next), http.StatusSeeOther)
	return true
}

// Failed sign-ins: 10 a minute per address, so one device can't lock the
// others out, and 60 a minute in all, which keeps guessing a ~59-bit key
// hopeless even from many addresses.
const (
	failsPerClient = 10
	failsTotal     = 60
)

var (
	loginMu    sync.Mutex
	loginFails = map[string][]time.Time{}
)

// clientAddr: who is signing in. Behind a reverse proxy on this machine,
// the proxy appends the real client as the last X-Forwarded-For entry.
func clientAddr(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if fromLoopback(r) {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			return strings.TrimSpace(parts[len(parts)-1])
		}
	}
	return host
}

func tooManyFailures(client string) bool {
	loginMu.Lock()
	defer loginMu.Unlock()
	cut := time.Now().Add(-time.Minute)
	total := 0
	for c, times := range loginFails {
		kept := times[:0]
		for _, t := range times {
			if t.After(cut) {
				kept = append(kept, t)
			}
		}
		if len(kept) == 0 {
			delete(loginFails, c)
			continue
		}
		loginFails[c] = kept
		total += len(kept)
	}
	return len(loginFails[client]) >= failsPerClient || total >= failsTotal
}

func noteFailure(client string) {
	loginMu.Lock()
	loginFails[client] = append(loginFails[client], time.Now())
	loginMu.Unlock()
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST only"})
		return
	}
	if accessKey == "" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	client := clientAddr(r)
	if tooManyFailures(client) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too many attempts, wait a minute"})
		return
	}
	var req struct {
		Key      string
		Remember *bool // "Remember this device": a cookie for a year (the default), else until the browser closes
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	given := strings.ToLower(strings.TrimSpace(req.Key))
	tag := ""
	switch {
	case subtle.ConstantTimeCompare([]byte(given), []byte(strings.ToLower(accessKey))) == 1:
		tag = accessTag
	case viewKey != "" && subtle.ConstantTimeCompare([]byte(given), []byte(strings.ToLower(viewKey))) == 1:
		tag = viewTag
	}
	if tag == "" {
		audit(r, "sign-in-failed", nil)
		noteFailure(client)
		time.Sleep(400 * time.Millisecond)
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "wrong access key"})
		return
	}
	role := "owner"
	if tag == viewTag {
		role = "viewer"
	}
	audit(r, "sign-in", map[string]any{"as": role})
	maxAge := 365 * 24 * 3600
	if req.Remember != nil && !*req.Remember {
		maxAge = 0 // a session cookie
	}
	// Lax, not Strict: Strict leaves the cookie off when a link on another
	// site opens the deck (a Home Assistant dashboard), so the sign-in page
	// came back every time. Lax still keeps it off other sites' requests that
	// change things, and sameOrigin (security.go) refuses those anyway.
	http.SetCookie(w, &http.Cookie{
		Name: accessCookie, Value: tag, Path: "/", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: r.TLS != nil,
	})
	w.WriteHeader(http.StatusNoContent)
}

// handleNetwork tells the page how the app is reachable, for the tour. The
// key itself is only shown on this machine.
func handleNetwork(w http.ResponseWriter, r *http.Request) {
	resp := map[string]interface{}{"network": networkURLs != nil, "urls": networkURLs, "signin": accessKey != "", "mode": runMode}
	if localRequest(r) {
		resp["key"] = accessKey
		resp["data_dir"] = defaultDataDir()
	}
	writeJSON(w, 200, resp)
}

var networkURLs []string // set when the app listens beyond this machine

// How it was started, for the "Server active" badge: "service" (installed
// with --install-service), "serve" (--serve in a terminal), "docker", or ""
// (any other way, e.g. HOST=0.0.0.0).
var runMode string

// lanURLs lists addresses other devices can use: this machine's name and
// its private IPv4 addresses.
func lanURLs(port string) []string {
	var urls []string
	if h, err := os.Hostname(); err == nil && h != "" && !strings.Contains(h, ".") {
		urls = append(urls, "http://"+strings.ToLower(h)+":"+port)
	}
	ifaces, _ := net.Interfaces()
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		name := strings.ToLower(ifc.Name)
		if strings.HasPrefix(name, "docker") || strings.HasPrefix(name, "br-") || strings.HasPrefix(name, "veth") || strings.HasPrefix(name, "virbr") {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			if ipn, ok := a.(*net.IPNet); ok {
				if ip := ipn.IP.To4(); ip != nil && ip.IsPrivate() {
					urls = append(urls, "http://"+ip.String()+":"+port)
				}
			}
		}
	}
	return urls
}

// localRequest: made on this machine, not passed on by a reverse proxy.
// A proxy on the same host connects from 127.0.0.1 too, but it adds a
// forwarding header, which the remote client can't remove.
func localRequest(r *http.Request) bool {
	if !fromLoopback(r) {
		return false
	}
	for _, h := range []string{"X-Forwarded-For", "Forwarded", "X-Real-Ip", "X-Forwarded-Host"} {
		if r.Header.Get(h) != "" {
			return false
		}
	}
	return true
}
