package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBrowserFamily(t *testing.T) {
	cases := map[string]string{
		"zen.desktop": "firefox", "/usr/lib/firefox/firefox": "firefox", "LibreWolf": "firefox",
		"FirefoxURL-308046B0AF4A39CB": "firefox", "app.zen-browser.zen": "firefox",
		"google-chrome.desktop": "chromium", "MSEdgeHTM": "chromium", `C:\Program Files\BraveSoftware\brave.exe`: "chromium",
		"com.apple.safari": "", "org.gnome.Epiphany.desktop": "",
	}
	for in, want := range cases {
		if got := browserFamily(in); got != want {
			t.Errorf("browserFamily(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDesktopExec(t *testing.T) {
	cases := map[string][]string{
		"/home/u/.tarball-installations/zen/zen %u": {"/home/u/.tarball-installations/zen/zen"},
		"/usr/bin/flatpak run --branch=stable --arch=x86_64 --command=launch-script.sh --file-forwarding app.zen_browser.zen @@u %u @@": {
			"/usr/bin/flatpak", "run", "--branch=stable", "--arch=x86_64", "--command=launch-script.sh", "--file-forwarding", "app.zen_browser.zen"},
		"env BAMF_DESKTOP_FILE_HINT=/var/lib/snapd/desktop/applications/firefox_firefox.desktop /snap/bin/firefox %u": {"/snap/bin/firefox"},
		`"/opt/My Browser/browser" --flag %U`: {"/opt/My Browser/browser", "--flag"},
	}
	dir := t.TempDir()
	for exec, want := range cases {
		p := filepath.Join(dir, "b.desktop")
		body := "[Desktop Entry]\nName=B\nExec=" + exec + "\n\n[Desktop Action new-window]\nExec=other --new-window %u\n"
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		if got := desktopExec(p); !reflect.DeepEqual(got, want) {
			t.Errorf("Exec=%s\n got  %q\n want %q", exec, got, want)
		}
	}
}

func TestNewBrowser(t *testing.T) {
	b := newBrowser([]string{"/usr/bin/flatpak", "run", "--branch=stable", "app.zen_browser.zen"}, "app.zen_browser.zen.desktop")
	if b.Name != "zen" || b.Family != "firefox" || b.Sandbox != "flatpak:app.zen_browser.zen" {
		t.Errorf("flatpak zen: %+v", b)
	}
	b = newBrowser([]string{"/snap/bin/chromium"}, "")
	if b.Name != "chromium" || b.Family != "chromium" || b.Sandbox != "snap:chromium" {
		t.Errorf("snap chromium: %+v", b)
	}
	b = newBrowser([]string{"/usr/bin/google-chrome-stable"}, "google-chrome.desktop")
	if b.Name != "google-chrome" || b.Family != "chromium" {
		t.Errorf("chrome: %+v", b)
	}
}

func TestWindowsExe(t *testing.T) {
	cases := map[string]string{
		`"C:\Program Files\Google\Chrome\Application\chrome.exe" --single-argument %1`: `C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Zen\zen.exe -osint -url "%1"`:                                              `C:\Zen\zen.exe`,
	}
	for in, want := range cases {
		if got := windowsExe(in); got != want {
			t.Errorf("windowsExe(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMacHTTPSHandler(t *testing.T) {
	out := `(
        {
        LSHandlerPreferredVersions =         {
            LSHandlerRoleAll = "-";
        };
        LSHandlerRoleAll = "app.zen-browser.zen";
        LSHandlerURLScheme = https;
    },
        {
        LSHandlerRoleAll = "com.apple.mail";
        LSHandlerURLScheme = mailto;
    }
)`
	m := macHTTPSHandler.FindStringSubmatch(out)
	if m == nil || m[1] != "app.zen-browser.zen" {
		t.Errorf("mac handler = %v", m)
	}
}

func TestSameApp(t *testing.T) {
	chrome := "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
	if !sameApp(chrome, "/Applications/Google Chrome.app/Contents/MacOS/other") {
		t.Error("same bundle not matched")
	}
	if sameApp(chrome, "/Applications/Zen.app/Contents/MacOS/zen") {
		t.Error("different bundles matched")
	}
}
