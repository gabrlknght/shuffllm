package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func withAccess(t *testing.T, host, env string) {
	t.Helper()
	t.Setenv("ACCESS_KEY", env)
	accessKey, accessTag = "", ""
	setupAccess(host, t.TempDir())
	t.Cleanup(func() { accessKey, accessTag = "", ""; loginFails = map[string][]time.Time{} })
}

func TestSetupAccess(t *testing.T) {
	withAccess(t, "127.0.0.1", "")
	if accessKey == "" {
		t.Error("loopback: the key must still exist (a reverse proxy forwards others from 127.0.0.1)")
	}
	t.Setenv("ALLOW_OPEN_NETWORK", "1")
	withAccess(t, "0.0.0.0", "off")
	if accessKey != "" {
		t.Error("ACCESS_KEY=off: sign-in should be off")
	}
	t.Setenv("ALLOW_OPEN_NETWORK", "")
	withAccess(t, "0.0.0.0", "my-own-key-123")
	if accessKey != "my-own-key-123" {
		t.Errorf("ACCESS_KEY: got %q", accessKey)
	}

	dir := t.TempDir()
	t.Setenv("ACCESS_KEY", "")
	setupAccess("0.0.0.0", dir)
	first := accessKey
	if len(first) != 14 || strings.Count(first, "-") != 2 {
		t.Errorf("made-up key looks wrong: %q", first)
	}
	if st, err := os.Stat(filepath.Join(dir, "access-key")); err != nil || st.Mode().Perm() != 0600 {
		t.Errorf("key file: %v %v", st, err)
	}
	setupAccess("0.0.0.0", dir)
	if accessKey != first {
		t.Error("the saved key should be reused")
	}
}

func TestRequireAccess(t *testing.T) {
	withAccess(t, "0.0.0.0", "correct-horse-1")
	h := secure(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	get := func(path, remote string, cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		r.Host = "192.168.1.5:9876"
		r.RemoteAddr = remote
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	const lan, local = "192.168.1.20:5000", "127.0.0.1:5000"
	if w := get("/", lan, nil); w.Code != http.StatusSeeOther || !strings.HasPrefix(w.Header().Get("Location"), "/login.html") {
		t.Errorf("page without key: %d %s", w.Code, w.Header().Get("Location"))
	}
	if w := get("/api/models", lan, nil); w.Code != http.StatusUnauthorized {
		t.Errorf("API without key: %d", w.Code)
	}
	if w := get("/fonts/inter-var.woff2", lan, nil); w.Code != 200 {
		t.Errorf("sign-in page assets should be public: %d", w.Code)
	}
	if w := get("/api/models", local, nil); w.Code != 200 {
		t.Errorf("this machine needs no key: %d", w.Code)
	}
	if w := get("/api/models", lan, &http.Cookie{Name: accessCookie, Value: "forged"}); w.Code != http.StatusUnauthorized {
		t.Errorf("forged cookie: %d", w.Code)
	}

	login := func(key string, extra ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/login", strings.NewReader(`{"key":"`+key+`"`+strings.Join(extra, "")+`}`))
		r.RemoteAddr = lan
		w := httptest.NewRecorder()
		handleLogin(w, r)
		return w
	}
	if w := login("wrong-key"); w.Code != http.StatusForbidden {
		t.Errorf("wrong key: %d", w.Code)
	}
	w := login(" Correct-Horse-1 ")
	if w.Code != http.StatusNoContent {
		t.Fatalf("right key: %d", w.Code)
	}
	cookies := w.Result().Cookies()
	// Lax, so opening the deck from a link elsewhere (Home Assistant) keeps
	// the sign-in; remembered for a year unless the box is unticked
	if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode || cookies[0].MaxAge != 365*24*3600 {
		t.Fatalf("cookie: %+v", cookies)
	}
	if c := login("Correct-Horse-1", `,"remember":false`).Result().Cookies(); len(c) != 1 || c[0].MaxAge != 0 || c[0].Expires.Year() > 1 {
		t.Errorf("not remembered: a session cookie, got %+v", c)
	}
	if w := get("/api/models", lan, cookies[0]); w.Code != 200 {
		t.Errorf("signed in: %d", w.Code)
	}
}

func TestLoginRateLimit(t *testing.T) {
	withAccess(t, "0.0.0.0", "correct-horse-1")
	login := func(remote string) int {
		r := httptest.NewRequest("POST", "/api/login", strings.NewReader(`{"key":"correct-horse-1"}`))
		r.RemoteAddr = remote
		w := httptest.NewRecorder()
		handleLogin(w, r)
		return w.Code
	}
	for i := 0; i < failsPerClient; i++ {
		noteFailure("192.168.1.66")
	}
	if c := login("192.168.1.66:4000"); c != http.StatusTooManyRequests {
		t.Errorf("the guessing device after %d failures: %d, want 429", failsPerClient, c)
	}
	if c := login("192.168.1.20:4000"); c != http.StatusNoContent {
		t.Errorf("another device must still be able to sign in: %d", c)
	}
	for i := 0; i < failsTotal; i++ {
		noteFailure(fmt.Sprintf("10.0.0.%d", i))
	}
	if c := login("192.168.1.21:4000"); c != http.StatusTooManyRequests {
		t.Errorf("after %d failures in all: %d, want 429", failsTotal, c)
	}
}

func TestServiceFiles(t *testing.T) {
	unit := systemdUnit("/home/u/.local/bin/shuffllm", map[string]string{"PORT": "9877", "MODEL_DIRS": "/mnt/my models"})
	for _, want := range []string{"ExecStart=/home/u/.local/bin/shuffllm --service", "Environment=PORT=9877", `Environment="MODEL_DIRS=/mnt/my models"`, "WantedBy=default.target"} {
		if !strings.Contains(unit, want) {
			t.Errorf("unit missing %q:\n%s", want, unit)
		}
	}
	plist := launchdPlist("/Applications/ShuffLLM.app/Contents/MacOS/shuffllm", map[string]string{"ACCESS_KEY": "a&b"}, "/tmp/x.log")
	for _, want := range []string{"<string>--service</string>", "<key>ACCESS_KEY</key><string>a&amp;b</string>", "<key>RunAtLoad</key><true/>"} {
		if !strings.Contains(plist, want) {
			t.Errorf("plist missing %q", want)
		}
	}
}

func TestReverseProxyNeedsKey(t *testing.T) {
	withAccess(t, "127.0.0.1", "correct-horse-1")
	h := secure(http.DefaultServeMux)
	do := func(path string, hdr map[string]string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		r.Host = "localhost:9876"
		r.RemoteAddr = "127.0.0.1:5555"
		for k, v := range hdr {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	proxied := map[string]string{"X-Forwarded-For": "203.0.113.9"}
	if w := do("/api/network", proxied); w.Code != http.StatusUnauthorized {
		t.Errorf("proxied request to /api/network: %d, want 401", w.Code)
	}
	if w := do("/", map[string]string{"Forwarded": "for=203.0.113.9"}); w.Code != http.StatusSeeOther {
		t.Errorf("proxied page: %d, want the sign-in redirect", w.Code)
	}
	r := httptest.NewRequest("GET", "/api/network", nil)
	r.RemoteAddr = "127.0.0.1:5555"
	r.Header.Set("X-Real-IP", "203.0.113.9")
	w := httptest.NewRecorder()
	handleNetwork(w, r)
	if strings.Contains(w.Body.String(), "correct-horse-1") {
		t.Error("the key must never go to a proxied caller")
	}
	r = httptest.NewRequest("GET", "/api/network", nil)
	r.RemoteAddr = "127.0.0.1:5555"
	w = httptest.NewRecorder()
	handleNetwork(w, r)
	if !strings.Contains(w.Body.String(), "correct-horse-1") {
		t.Error("this machine should still see its key")
	}
}

func TestSignInRedirectEscapesPath(t *testing.T) {
	withAccess(t, "0.0.0.0", "correct-horse-1")
	r := httptest.NewRequest("GET", "/a&next=//evil.com", nil)
	r.RemoteAddr = "192.168.1.20:5000"
	w := httptest.NewRecorder()
	requireAccess(w, r)
	if loc := w.Header().Get("Location"); loc != "/login.html?next=%2Fa%26next%3D%2F%2Fevil.com" {
		t.Errorf("redirect = %q", loc)
	}
}

func TestByeNeedsPost(t *testing.T) {
	windowOpen.Store(true)
	defer windowOpen.Store(false)
	quit := make(chan bool, 1)
	quitApp = func() { quit <- true }
	defer func() { quitApp = nil }()
	old := byeGrace
	byeGrace = 50 * time.Millisecond
	defer func() { byeGrace = old }()
	r := httptest.NewRequest("GET", "/api/alive?bye", nil) // e.g. <img src> on another website
	r.RemoteAddr = "127.0.0.1:5000"
	handleAlive(httptest.NewRecorder(), r)
	select {
	case <-quit:
		t.Fatal("a GET bye must not quit the app")
	case <-time.After(200 * time.Millisecond):
	}
	r = httptest.NewRequest("POST", "/api/alive?bye", nil)
	r.RemoteAddr = "127.0.0.1:5000"
	handleAlive(httptest.NewRecorder(), r)
	select {
	case <-quit:
	case <-time.After(time.Second):
		t.Fatal("the page's POST bye should still quit the app")
	}
}

func TestServiceEnvSkipsMultiline(t *testing.T) {
	t.Setenv("MODEL_DIRS", "/models\nExecStartPre=/bin/evil")
	t.Setenv("PORT", "9877")
	env := serviceEnv()
	if _, ok := env["MODEL_DIRS"]; ok {
		t.Error("a value with a line break must not reach the unit file")
	}
	if env["PORT"] != "9877" {
		t.Error("ordinary values still pass")
	}
}

func TestNetworkReportsMode(t *testing.T) {
	withAccess(t, "0.0.0.0", "correct-horse-1")
	oldURLs, oldMode := networkURLs, runMode
	networkURLs, runMode = []string{"http://192.168.1.5:9876"}, "service"
	defer func() { networkURLs, runMode = oldURLs, oldMode }()
	r := httptest.NewRequest("GET", "/api/network", nil)
	r.RemoteAddr = "192.168.1.20:5000"
	w := httptest.NewRecorder()
	handleNetwork(w, r)
	body := w.Body.String()
	if !strings.Contains(body, `"mode":"service"`) || !strings.Contains(body, `"network":true`) {
		t.Errorf("the badge needs network and mode: %s", body)
	}
	if strings.Contains(body, "correct-horse-1") || strings.Contains(body, "data_dir") {
		t.Errorf("another device must not get the key or the data folder: %s", body)
	}
}

func TestServicePortCheck(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	if portFree("127.0.0.1", port) {
		t.Error("a port something listens on is not free")
	}
	msg := portBusyError(port, "shuffllm").Error()
	for _, want := range []string{"Docker container shuffllm", "docker compose down", "Nothing was installed", "PORT="} {
		if !strings.Contains(msg, want) {
			t.Errorf("message missing %q:\n%s", want, msg)
		}
	}
	ln.Close()
	if !waitPortFree("127.0.0.1", port) {
		t.Error("a closed port should be free again")
	}
}

// Sign-in off for a network listener needs ALLOW_OPEN_NETWORK=1 too.
func TestOpenNetworkNeedsTwoSettings(t *testing.T) {
	stopped := ""
	fatalf = func(f string, a ...any) { stopped = f; panic("stop") }
	t.Cleanup(func() { fatalf = log.Fatalf })
	t.Setenv("ALLOW_OPEN_NETWORK", "")
	func() {
		defer func() { recover() }()
		withAccess(t, "0.0.0.0", "off")
	}()
	if stopped == "" {
		t.Fatal("ACCESS_KEY=off on the network started without ALLOW_OPEN_NETWORK=1")
	}
	stopped = ""
	withAccess(t, "127.0.0.1", "off") // this machine only: fine
	if stopped != "" {
		t.Fatal("ACCESS_KEY=off on loopback was refused")
	}
}
