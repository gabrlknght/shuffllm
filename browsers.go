package main

// Which browser shows the app window. The person's default browser comes
// first, so the window comes from the browser they chose. How it's opened
// depends on its family:
//
//   chromium  Chrome, Edge, Brave, Chromium, Vivaldi: --app window
//   firefox   Firefox, Zen, LibreWolf, Floorp, Waterfox: a separate instance
//             whose profile hides the tabs and toolbars
//
// If the default browser is neither (Safari, say), an installed browser of
// either family is used. Failing that, the app opens as a tab in the default
// browser. LLM_DECK_BROWSER overrides all of this.
//
// macOS is different: the window must not come from the browser you browse
// with. The Dock gives each app one icon, so a second copy of your own
// browser would catch your Dock clicks and links. There the window comes
// from an installed Chromium-family browser that isn't your default (say,
// Chrome when you browse with Zen or Safari), and failing that the app
// opens as a tab. APP_WINDOW=1 brings back the old rule.

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

type appBrowser struct {
	Name    string   // short id for the profile folder, e.g. "zen", "google-chrome"
	Cmd     []string // program and any leading arguments (flatpak run … <app id>)
	Family  string   // "chromium", "firefox" or "" (can't make an app window)
	Sandbox string   // "snap:<name>", "flatpak:<app id>" or ""
}

// browserFamily guesses a browser's family from its name, path or id.
func browserFamily(s string) string {
	s = strings.ToLower(s)
	for _, k := range []string{"firefox", "zen", "librewolf", "floorp", "waterfox", "mullvad", "icecat", "iceweasel"} {
		if strings.Contains(s, k) {
			return "firefox"
		}
	}
	for _, k := range []string{"chrome", "chromium", "brave", "msedge", "microsoft-edge", "microsoft.edge", "vivaldi", "thorium"} {
		if strings.Contains(s, k) {
			return "chromium"
		}
	}
	return ""
}

var nonID = regexp.MustCompile(`[^a-z0-9]+`)

// newBrowser describes a browser started by cmd.
func newBrowser(cmd []string, hint string) *appBrowser {
	if len(cmd) == 0 {
		return nil
	}
	if !filepath.IsAbs(cmd[0]) {
		if p, err := exec.LookPath(cmd[0]); err == nil {
			cmd = append([]string{p}, cmd[1:]...)
		}
	}
	b := &appBrowser{Cmd: cmd}
	prog := cmd[0]
	base := strings.TrimSuffix(strings.ToLower(filepath.Base(prog)), ".exe")
	switch {
	case base == "flatpak":
		if id := flatpakAppID(cmd); id != "" {
			b.Sandbox = "flatpak:" + id
			base = strings.ToLower(id[strings.LastIndex(id, ".")+1:])
		}
	case strings.Contains(prog, "/flatpak/exports/bin/"):
		b.Sandbox = "flatpak:" + filepath.Base(prog)
		base = strings.ToLower(base[strings.LastIndex(base, ".")+1:])
	case strings.HasPrefix(prog, "/snap/"):
		b.Sandbox = "snap:" + filepath.Base(prog)
	}
	for _, suffix := range []string{"-stable", "-bin", "-browser"} {
		base = strings.TrimSuffix(base, suffix)
	}
	b.Name = strings.Trim(nonID.ReplaceAllString(base, "-"), "-")
	if b.Name == "" {
		b.Name = "browser"
	}
	b.Family = browserFamily(hint + " " + strings.Join(cmd, " "))
	return b
}

// flatpakAppID finds the app id in "flatpak run [options] <app id> …".
func flatpakAppID(cmd []string) string {
	for i := 1; i < len(cmd); i++ {
		if cmd[i] == "run" {
			for _, a := range cmd[i+1:] {
				if !strings.HasPrefix(a, "-") {
					return a
				}
			}
		}
	}
	return ""
}

// findAppBrowser picks the browser for the app window (see the top of this
// file). It returns nil when no browser can make a window.
func findAppBrowser() *appBrowser {
	if v := os.Getenv("LLM_DECK_BROWSER"); v != "" {
		if p, err := exec.LookPath(v); err == nil {
			b := newBrowser([]string{p}, "")
			if b.Family == "" {
				b.Family = "chromium" // most browsers that aren't Firefox-based are Chromium-based
			}
			return b
		}
	}
	if runtime.GOOS == "darwin" && os.Getenv("APP_WINDOW") != "1" {
		return macWindowBrowser()
	}
	if b := defaultBrowser(); b != nil && b.Family != "" {
		return b
	}
	for _, cmd := range installedBrowsers() {
		if b := newBrowser(cmd, ""); b != nil && b.Family != "" {
			return b
		}
	}
	return nil
}

// macWindowBrowser: an installed Chromium-family browser other than the
// default one (see the top of this file), or nil.
func macWindowBrowser() *appBrowser {
	def := defaultBrowser()
	for _, cmd := range installedBrowsers() {
		b := newBrowser(cmd, "")
		if b == nil || b.Family != "chromium" {
			continue
		}
		if def != nil && (sameApp(def.Cmd[0], cmd[0]) || def.Name == b.Name) {
			continue
		}
		return b
	}
	return nil
}

// sameApp: two executable paths inside the same .app bundle.
func sameApp(a, b string) bool {
	app := func(p string) string {
		if i := strings.Index(p, ".app/"); i >= 0 {
			return strings.ToLower(p[:i+4])
		}
		return strings.ToLower(p)
	}
	return app(a) == app(b)
}

// defaultBrowser reports the person's default web browser, or nil.
func defaultBrowser() *appBrowser {
	switch runtime.GOOS {
	case "linux", "freebsd", "openbsd", "netbsd":
		return linuxDefaultBrowser()
	case "windows":
		return windowsDefaultBrowser()
	case "darwin":
		return macDefaultBrowser()
	}
	return nil
}

// ── Linux: xdg-settings names a .desktop file; its Exec line runs it ──

func linuxDefaultBrowser() *appBrowser {
	id := commandOutput("xdg-settings", "get", "default-web-browser")
	if id == "" {
		id = commandOutput("xdg-mime", "query", "default", "x-scheme-handler/https")
	}
	if id == "" {
		return nil
	}
	path := findDesktopFile(id)
	if path == "" {
		return nil
	}
	cmd := desktopExec(path)
	if len(cmd) == 0 {
		return nil
	}
	return newBrowser(cmd, id)
}

func desktopDirs() []string {
	home, _ := os.UserHomeDir()
	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		dataHome = filepath.Join(home, ".local", "share")
	}
	dirs := []string{dataHome}
	dataDirs := os.Getenv("XDG_DATA_DIRS")
	if dataDirs == "" {
		dataDirs = "/usr/local/share:/usr/share"
	}
	dirs = append(dirs, filepath.SplitList(dataDirs)...)
	dirs = append(dirs, filepath.Join(dataHome, "flatpak", "exports", "share"), "/var/lib/flatpak/exports/share", "/var/lib/snapd/desktop")
	for i, d := range dirs {
		dirs[i] = filepath.Join(d, "applications")
	}
	return dirs
}

func findDesktopFile(id string) string {
	for _, d := range desktopDirs() {
		if p := filepath.Join(d, id); isFile(p) {
			return p
		}
	}
	return ""
}

// desktopExec reads the main Exec line of a .desktop file as arguments,
// without field codes (%u) and Flatpak's file-forwarding markers (@@u, @@).
// Leading "env VAR=value" (Snap launchers use it) is dropped.
func desktopExec(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	section := ""
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") {
			section = line
			continue
		}
		if section == "[Desktop Entry]" && strings.HasPrefix(line, "Exec=") {
			return cleanExec(splitExec(strings.TrimPrefix(line, "Exec=")))
		}
	}
	return nil
}

// splitExec splits an Exec value into arguments (double quotes, backslash escapes).
func splitExec(s string) []string {
	var args []string
	var cur strings.Builder
	inQuote, have := false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\\' && i+1 < len(s):
			i++
			cur.WriteByte(s[i])
			have = true
		case c == '"':
			inQuote, have = !inQuote, true
		case (c == ' ' || c == '\t') && !inQuote:
			if have {
				args = append(args, cur.String())
				cur.Reset()
				have = false
			}
		default:
			cur.WriteByte(c)
			have = true
		}
	}
	if have {
		args = append(args, cur.String())
	}
	return args
}

func cleanExec(args []string) []string {
	var out []string
	for _, a := range args {
		if (len(a) == 2 && a[0] == '%') || strings.HasPrefix(a, "@@") {
			continue
		}
		out = append(out, a)
	}
	if len(out) > 0 && filepath.Base(out[0]) == "env" {
		out = out[1:]
		for len(out) > 0 && strings.Contains(out[0], "=") && !strings.HasPrefix(out[0], "-") {
			out = out[1:]
		}
	}
	return out
}

// ── Windows: the https UserChoice ProgId, then its open command ──

var regValue = regexp.MustCompile(`REG_(?:EXPAND_)?SZ\s+(.+)`)

func windowsDefaultBrowser() *appBrowser {
	out := commandOutput("reg", "query", `HKCU\Software\Microsoft\Windows\Shell\Associations\UrlAssociations\https\UserChoice`, "/v", "ProgId")
	m := regValue.FindStringSubmatch(out)
	if m == nil {
		return nil
	}
	progID := strings.TrimSpace(m[1])
	out = commandOutput("reg", "query", `HKCR\`+progID+`\shell\open\command`, "/ve")
	m = regValue.FindStringSubmatch(out)
	if m == nil {
		return nil
	}
	exe := windowsExe(strings.TrimSpace(m[1]))
	if exe == "" || !isFile(exe) {
		return nil
	}
	return newBrowser([]string{exe}, progID)
}

// windowsExe takes the program from a command line like
// "C:\Program Files\Google\Chrome\Application\chrome.exe" --single-argument %1
func windowsExe(cmdline string) string {
	if strings.HasPrefix(cmdline, `"`) {
		if end := strings.Index(cmdline[1:], `"`); end >= 0 {
			return cmdline[1 : end+1]
		}
	}
	if i := strings.Index(strings.ToLower(cmdline), ".exe"); i >= 0 {
		return cmdline[:i+4]
	}
	return ""
}

// ── macOS: LaunchServices' https handler, found by its bundle id ──

var macHTTPSHandler = regexp.MustCompile(`LSHandlerRoleAll = "?([^";\s]+)"?;\s*LSHandlerURLScheme = https;`)

func macDefaultBrowser() *appBrowser {
	out := commandOutput("defaults", "read", "com.apple.LaunchServices/com.apple.launchservices.secure", "LSHandlers")
	m := macHTTPSHandler.FindStringSubmatch(out)
	if m == nil {
		return nil // never changed: Safari
	}
	bundleID := m[1]
	app := ""
	for _, line := range strings.Split(commandOutput("mdfind", "kMDItemCFBundleIdentifier == '"+bundleID+"'"), "\n") {
		if strings.HasSuffix(line, ".app") {
			app = line
			break
		}
	}
	if app == "" {
		return nil
	}
	exe := commandOutput("defaults", "read", filepath.Join(app, "Contents", "Info"), "CFBundleExecutable")
	if exe == "" {
		return nil
	}
	return newBrowser([]string{filepath.Join(app, "Contents", "MacOS", exe)}, bundleID)
}

func commandOutput(name string, args ...string) string {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// ── Installed browsers, when the default can't make a window ──

func installedBrowsers() [][]string {
	var found [][]string
	add := func(p string) { found = append(found, []string{p}) }
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		apps := []string{
			"Google Chrome.app/Contents/MacOS/Google Chrome",
			"Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
			"Brave Browser.app/Contents/MacOS/Brave Browser",
			"Chromium.app/Contents/MacOS/Chromium",
			"Vivaldi.app/Contents/MacOS/Vivaldi",
			"Firefox.app/Contents/MacOS/firefox",
			"Zen.app/Contents/MacOS/zen",
			"LibreWolf.app/Contents/MacOS/librewolf",
			"Floorp.app/Contents/MacOS/floorp",
		}
		for _, a := range apps {
			for _, dir := range []string{"/Applications", filepath.Join(home, "Applications")} {
				if p := filepath.Join(dir, a); isFile(p) {
					add(p)
				}
			}
		}
	case "windows":
		exes := []string{
			`Google\Chrome\Application\chrome.exe`,
			`Microsoft\Edge\Application\msedge.exe`,
			`BraveSoftware\Brave-Browser\Application\brave.exe`,
			`Chromium\Application\chrome.exe`,
			`Vivaldi\Application\vivaldi.exe`,
			`Mozilla Firefox\firefox.exe`,
			`Zen Browser\zen.exe`,
			`LibreWolf\librewolf.exe`,
			`Floorp\floorp.exe`,
		}
		for _, e := range exes {
			for _, env := range []string{"LOCALAPPDATA", "ProgramFiles", "ProgramFiles(x86)"} {
				if base := os.Getenv(env); base != "" {
					if p := filepath.Join(base, e); isFile(p) {
						add(p)
					}
				}
			}
		}
	default:
		for _, name := range []string{
			"google-chrome-stable", "google-chrome", "chromium", "chromium-browser",
			"brave-browser", "microsoft-edge-stable", "microsoft-edge", "vivaldi-stable",
			"firefox", "zen", "zen-browser", "librewolf", "floorp", "waterfox",
		} {
			if p, err := exec.LookPath(name); err == nil {
				add(p)
			}
		}
		if p := filepath.Join(home, ".tarball-installations", "zen", "zen"); isFile(p) {
			add(p)
		}
		for _, dir := range []string{filepath.Join(home, ".local", "share", "flatpak", "exports", "bin"), "/var/lib/flatpak/exports/bin"} {
			for _, id := range []string{
				"com.google.Chrome", "org.chromium.Chromium", "com.brave.Browser", "com.microsoft.Edge",
				"io.github.ungoogled_software.ungoogled_chromium", "com.vivaldi.Vivaldi",
				"org.mozilla.firefox", "app.zen_browser.zen", "io.gitlab.librewolf-community", "one.ablaze.floorp",
			} {
				if p := filepath.Join(dir, id); isFile(p) {
					add(p)
				}
			}
		}
	}
	return found
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
