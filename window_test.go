package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWindowProfileDir(t *testing.T) {
	t.Setenv("HOME", "/home/u")
	t.Setenv("DB_DIR", "/data/deck")
	cases := map[string]*appBrowser{
		"/home/u/snap/chromium/common/llm-deckbuilder-window":         {Name: "chromium", Sandbox: "snap:chromium"},
		"/home/u/.var/app/app.zen_browser.zen/llm-deckbuilder-window": {Name: "zen", Sandbox: "flatpak:app.zen_browser.zen"},
		"/data/deck/window-google-chrome":                             {Name: "google-chrome"},
	}
	for want, b := range cases {
		if got := windowProfileDir(b); got != filepath.FromSlash(want) {
			t.Errorf("%+v: profile = %q, want %q", b, got, want)
		}
	}
}

func TestAppWindowArgs(t *testing.T) {
	t.Setenv("DB_DIR", t.TempDir())
	chrome := &appBrowser{Name: "chromium", Cmd: []string{"/usr/bin/chromium"}, Family: "chromium"}
	args := strings.Join(appWindowArgs(chrome, "http://localhost:9876", false), " ")
	for _, want := range []string{"--app=http://localhost:9876", "--user-data-dir=", "--no-first-run", "--window-size="} {
		if !strings.Contains(args, want) {
			t.Errorf("chromium args missing %q: %s", want, args)
		}
	}

	zen := &appBrowser{Name: "zen", Cmd: []string{"/opt/zen/zen"}, Family: "firefox"}
	first := appWindowArgs(zen, "http://localhost:9876", false)
	if strings.Join(first[:3], " ") != "--new-instance --profile "+windowProfileDir(zen) || first[len(first)-1] != "http://localhost:9876" {
		t.Errorf("firefox first args: %v", first)
	}
	again := strings.Join(appWindowArgs(zen, "http://localhost:9876", true), " ")
	if strings.Contains(again, "--new-instance") || !strings.Contains(again, "--new-window") {
		t.Errorf("firefox again args: %s", again)
	}
	userJS, err := os.ReadFile(filepath.Join(windowProfileDir(zen), "user.js"))
	if err != nil || !strings.Contains(string(userJS), `"zen.view.compact.enable-at-startup", true`) {
		t.Errorf("zen user.js not written (%v)", err)
	}

	flatpak := &appBrowser{Name: "zen", Cmd: []string{"/usr/bin/flatpak", "run", "app.zen_browser.zen"}, Family: "firefox", Sandbox: "flatpak:app.zen_browser.zen"}
	t.Setenv("HOME", t.TempDir())
	if a := appWindowArgs(flatpak, "http://x", false); a[0] != "run" || a[1] != "app.zen_browser.zen" {
		t.Errorf("flatpak args should keep the run prefix: %v", a)
	}
}

func TestHandleOpenRefusals(t *testing.T) {
	post := func(body, remote string) int {
		r := httptest.NewRequest(http.MethodPost, "/api/open", strings.NewReader(body))
		r.RemoteAddr = remote
		w := httptest.NewRecorder()
		handleOpen(w, r)
		return w.Code
	}
	windowOpen.Store(false)
	if c := post(`{"url":"https://example.com"}`, "127.0.0.1:5000"); c != http.StatusConflict {
		t.Errorf("no window: got %d, want 409", c)
	}
	windowOpen.Store(true)
	defer windowOpen.Store(false)
	if c := post(`{"url":"https://example.com"}`, "192.168.1.20:5000"); c != http.StatusConflict {
		t.Errorf("remote caller: got %d, want 409", c)
	}
	for _, u := range []string{"http://example.com", "file:///etc/passwd", "javascript:alert(1)", "https://"} {
		if c := post(`{"url":"`+u+`"}`, "127.0.0.1:5000"); c != http.StatusBadRequest {
			t.Errorf("%s: got %d, want 400", u, c)
		}
	}
}

func TestWindowClass(t *testing.T) {
	t.Setenv("DB_DIR", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	zen := &appBrowser{Name: "zen", Cmd: []string{"/opt/zen/zen"}, Family: "firefox"}
	cmd := appWindowCmd(zen, "http://x", false)
	if !strings.Contains(strings.Join(cmd.Env, "\n"), "MOZ_APP_REMOTINGNAME="+windowClass) {
		t.Error("firefox window should get MOZ_APP_REMOTINGNAME")
	}
	flat := &appBrowser{Name: "zen", Cmd: []string{"/usr/bin/flatpak", "run", "app.zen_browser.zen"}, Family: "firefox", Sandbox: "flatpak:app.zen_browser.zen"}
	t.Setenv("HOME", t.TempDir())
	if a := appWindowCmd(flat, "http://x", false).Args; len(a) < 3 || a[2] != "--env=MOZ_APP_REMOTINGNAME="+windowClass {
		t.Errorf("flatpak should pass the class with --env right after run: %v", a)
	}
	chrome := &appBrowser{Name: "chromium", Cmd: []string{"/usr/bin/chromium"}, Family: "chromium"}
	if cmd := appWindowCmd(chrome, "http://x", false); cmd.Env != nil {
		t.Error("chromium uses --class, not the environment")
	}
}

func TestWindowEntry(t *testing.T) {
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	ensureWindowEntry(false)
	entry, err := os.ReadFile(filepath.Join(data, "applications", "llm-deckbuilder-window.desktop"))
	if err != nil || !strings.Contains(string(entry), "NoDisplay=true") || !strings.Contains(string(entry), "StartupWMClass=llm-deckbuilder") {
		t.Fatalf("hidden window entry: %v\n%s", err, entry)
	}
	if !isFile(filepath.Join(data, "icons", "hicolor", "scalable", "apps", "llm-deckbuilder.svg")) {
		t.Error("icon not installed")
	}
	if !strings.Contains(string(entry), "Categories=Development;") || !strings.Contains(string(entry), "Icon=/") {
		t.Errorf("hidden entry needs a category (Cinnamon's app list) and an icon path:\n%s", entry)
	}
	// An entry from an older --install (no StartupWMClass) is brought up to
	// date, and the hidden one goes away
	installed := filepath.Join(data, "applications", "llm-deckbuilder.desktop")
	os.WriteFile(installed, []byte("[Desktop Entry]\nName=LLM Deckbuilder\nExec=old --app\nIcon=llm-deckbuilder\n"), 0644)
	ensureWindowEntry(false)
	up, _ := os.ReadFile(installed)
	if !strings.Contains(string(up), "StartupWMClass=llm-deckbuilder") || !strings.Contains(string(up), "--app") {
		t.Errorf("old installed entry not upgraded:\n%s", up)
	}
	if isFile(windowEntryPath()) {
		t.Error("hidden entry kept although the app is installed")
	}
}

func TestFlatpakWindowEntry(t *testing.T) {
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	ensureWindowEntry(true)
	entry, err := os.ReadFile(flatpakEntryPath())
	if err != nil {
		t.Fatal(err)
	}
	// Cinnamon treats an entry as a Flatpak one when its Exec program path contains "flatpak"
	exec := ""
	for _, line := range strings.Split(string(entry), "\n") {
		if strings.HasPrefix(line, "Exec=") {
			exec = strings.Trim(strings.TrimPrefix(line, "Exec="), `"`)
		}
	}
	if !strings.Contains(exec, "flatpak") || !strings.Contains(string(entry), "StartupWMClass=llm-deckbuilder") {
		t.Errorf("flatpak entry:\n%s", entry)
	}
	if target, err := os.Readlink(exec); err != nil || target == "" {
		t.Errorf("Exec should be a link to this program: %v", err)
	}
}
