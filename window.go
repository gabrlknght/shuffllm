package main

// The app window: LLM Deckbuilder opens in its own window, not as a tab in
// your everyday browser. It uses a browser that's already installed,
// preferably your default one (browsers.go picks it), with a separate
// profile. That window has its own taskbar entry, size and settings, and
// none of your browsing history, sign-ins or extensions.
//
//   Chromium family: --app mode (no tabs or address bar)
//   Firefox family:  a separate instance (--new-instance --profile) whose
//                    profile turns on Zen's compact mode or, in Firefox and
//                    its other forks, hides the tab strip and toolbars
//
// Closing the window quits the program. Links to other sites open in your
// normal browser (POST /api/open), where you're signed in.
//
// Shipping our own Chromium would add 150+ MB to every download and leave us
// patching a browser. A webview library needs cgo, which ends the pure-Go
// cross-compiled builds. So we borrow the browser you have. With none that
// can make a window, or with --browser, the app opens as a tab, and a tab
// left from an earlier run is reused rather than opening another.

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// A browser that exits this soon handed the window to a copy of itself that
// was already running with our profile (or failed to start).
const handoffWindow = 4 * time.Second

var (
	windowOpen atomic.Bool // our own app window is (or was) showing the app
	windowMu   sync.Mutex
	windowCmd  *exec.Cmd
	extraCmds  []*exec.Cmd                                  // later "open another window" launches, closed with the app
	bootTime   = time.Now()                                 // when this run started
	bootID     = strconv.FormatInt(bootTime.UnixNano(), 36) // tells pages a new run has started
)

// windowProfileDir is the app window's own browser profile. It sits beside
// the deck, one per browser, except for Snap and Flatpak browsers, which can
// only write inside their own folders.
func windowProfileDir(b *appBrowser) string {
	home, _ := os.UserHomeDir()
	switch {
	case strings.HasPrefix(b.Sandbox, "snap:") && home != "":
		return filepath.Join(home, "snap", strings.TrimPrefix(b.Sandbox, "snap:"), "common", "llm-deckbuilder-window")
	case strings.HasPrefix(b.Sandbox, "flatpak:") && home != "":
		return filepath.Join(home, ".var", "app", strings.TrimPrefix(b.Sandbox, "flatpak:"), "llm-deckbuilder-window")
	}
	return filepath.Join(defaultDataDir(), "window-"+b.Name)
}

// appWindowArgs is the full command for a window. again: one of our windows
// is already open, so the running browser should just open another.
// windowClass names the app window to the desktop (X11 WM_CLASS, Wayland
// app id), so the taskbar shows LLM Deckbuilder's icon via the launcher
// entry with the same StartupWMClass (see install.go).
const windowClass = "llm-deckbuilder"

// appWindowCmd is the command that opens a window. Firefox-family browsers
// take their window class from MOZ_APP_REMOTINGNAME (it also keeps our
// instance apart from your everyday one); Flatpak needs it passed in.
func appWindowCmd(b *appBrowser, appURL string, again bool) *exec.Cmd {
	args := appWindowArgs(b, appURL, again)
	if b.Family == "firefox" && strings.HasPrefix(b.Sandbox, "flatpak:") {
		for i, a := range args {
			if a == "run" {
				args = append(args[:i+1], append([]string{"--env=MOZ_APP_REMOTINGNAME=" + windowClass}, args[i+1:]...)...)
				break
			}
		}
	}
	cmd := exec.Command(b.Cmd[0], args...)
	if b.Family == "firefox" {
		cmd.Env = append(os.Environ(), "MOZ_APP_REMOTINGNAME="+windowClass)
	}
	if runtime.GOOS == "linux" {
		ensureWindowEntry(strings.HasPrefix(b.Sandbox, "flatpak:"))
	}
	return cmd
}

func appWindowArgs(b *appBrowser, appURL string, again bool) []string {
	profile := windowProfileDir(b)
	_, err := os.Stat(profile)
	firstRun := os.IsNotExist(err)
	args := append([]string{}, b.Cmd[1:]...)
	if b.Family == "firefox" {
		if err := prepareFirefoxProfile(profile, b.Name == "zen", firstRun); err != nil {
			log.Printf("app window: profile %s: %v", profile, err)
		}
		if !again {
			args = append(args, "--new-instance")
		}
		args = append(args, "--profile", profile)
		if again {
			args = append(args, "--new-window")
		}
		return append(args, appURL)
	}
	args = append(args,
		"--app="+appURL,
		"--user-data-dir="+profile,
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-sync",
		"--disable-background-networking", // it only ever shows this local page
		"--disable-features=Translate,MediaRouter",
		"--hide-crash-restore-bubble",
	)
	if firstRun {
		args = append(args, "--window-size=1360,900") // later runs keep the size you leave it at
	}
	if runtime.GOOS == "darwin" {
		args = append(args, "--use-mock-keychain") // no Keychain prompt: the window stores no passwords
	}
	if runtime.GOOS == "linux" {
		args = append(args, "--class="+windowClass) // matches StartupWMClass in the launcher entry
	}
	return args
}

// Settings for the Firefox-family window profile: no first-run pages,
// telemetry or session restore, the system title bar (so the window keeps
// its close button), and nothing around the page.
const firefoxUserJS = `// Written by LLM Deckbuilder for its app window. Rewritten on each start.
user_pref("browser.shell.checkDefaultBrowser", false);
user_pref("browser.startup.homepage_override.mstone", "ignore");
user_pref("browser.aboutwelcome.enabled", false);
user_pref("startup.homepage_welcome_url", "");
user_pref("startup.homepage_welcome_url.additional", "");
user_pref("browser.startup.page", 0);
user_pref("browser.sessionstore.resume_from_crash", false);
user_pref("browser.tabs.warnOnClose", false);
user_pref("browser.tabs.inTitlebar", 0);
user_pref("browser.toolbars.bookmarks.visibility", "never");
user_pref("toolkit.legacyUserProfileCustomizations.stylesheets", true);
user_pref("datareporting.policy.dataSubmissionEnabled", false);
user_pref("datareporting.healthreport.uploadEnabled", false);
user_pref("toolkit.telemetry.enabled", false);
user_pref("app.normandy.enabled", false);
user_pref("app.update.auto", false);
user_pref("extensions.pocket.enabled", false);
user_pref("browser.translations.automaticallyPopup", false);
user_pref("signon.rememberSignons", false);
user_pref("ui.key.menuAccessKeyFocuses", false);
user_pref("zen.welcome-screen.seen", true);
user_pref("zen.view.compact.enable-at-startup", true);
user_pref("zen.view.compact.hide-tabbar", true);
user_pref("zen.view.compact.hide-toolbar", true);
user_pref("zen.view.compact.show-sidebar-and-toolbar-on-hover", false);
user_pref("zen.view.compact.show-background-tab-toast", false);
`

// Firefox and its forks other than Zen (Zen hides its own UI in compact mode).
const firefoxUserChrome = `/* Written by LLM Deckbuilder: its app window shows only the page. */
#TabsToolbar, #nav-bar, #PersonalToolbar, #toolbar-menubar, #titlebar,
#sidebar-box, #sidebar-main, #sidebar-splitter { visibility: collapse !important; }
`

func prepareFirefoxProfile(dir string, zen, firstRun bool) error {
	if err := os.MkdirAll(filepath.Join(dir, "chrome"), 0700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "user.js"), []byte(firefoxUserJS), 0600); err != nil {
		return err
	}
	css := firefoxUserChrome
	if zen {
		css = "/* Written by LLM Deckbuilder. Zen's compact mode hides its UI; see user.js. */\n"
	}
	if err := os.WriteFile(filepath.Join(dir, "chrome", "userChrome.css"), []byte(css), 0600); err != nil {
		return err
	}
	if firstRun { // starting window size; later runs keep the size you leave it at
		size := `{"chrome://browser/content/browser.xhtml":{"main-window":{"width":"1360","height":"900","sizemode":"normal"}}}`
		return os.WriteFile(filepath.Join(dir, "xulstore.json"), []byte(size), 0600)
	}
	return nil
}

// openAppWindow shows the app in its own window and calls onClose when the
// person closes it. It reports false if no window could be opened, so the
// caller can fall back to a browser tab.
func openAppWindow(b *appBrowser, appURL string, onClose func()) bool {
	return openAppWindowTry(b, appURL, onClose, 1)
}

func openAppWindowTry(b *appBrowser, appURL string, onClose func(), attempt int) bool {
	if macFirefoxFamily(b) {
		clearStaleWindowBrowser(b)
	}
	cmd := appWindowCmd(b, appURL, false)
	cmd.Stdout, cmd.Stderr = nil, nil // browsers are chatty on stderr
	started := time.Now()
	if err := cmd.Start(); err != nil {
		log.Printf("app window: couldn't start %s (%v)", b.Name, err)
		return false
	}
	log.Printf("app window: %s (%s)", b.Name, b.Family)
	windowMu.Lock()
	windowCmd = cmd
	windowMu.Unlock()
	windowOpen.Store(true)

	err := cmd.Wait()
	log.Printf("app window: %s exited after %v (%v); pages open: %d", b.Name, time.Since(started).Round(time.Second), err, localPages.Load())
	windowMu.Lock()
	windowCmd = nil
	windowMu.Unlock()
	if replacingWindow.Swap(false) {
		return true // showApp replaced it with a fresh window: not a close
	}
	// On macOS a Firefox-family browser that can't get its profile (another
	// copy holds it) shows "already open" and exits. If the page never
	// loaded, that was a failed start, not someone closing the window.
	pageLoaded := lastAlive.Load() > started.UnixNano()
	if macFirefoxFamily(b) && !pageLoaded && time.Since(started) < 20*time.Second && attempt == 1 {
		log.Printf("app window: %s exited after %v before the page loaded (%v); clearing its profile and trying again", b.Name, time.Since(started).Round(time.Second), err)
		return openAppWindowTry(b, appURL, onClose, 2)
	}
	if time.Since(started) >= handoffWindow {
		onClose()
		return true
	}
	if err != nil {
		windowOpen.Store(false)
		log.Printf("app window: %s exited right away (%v)", b.Name, err)
		return false
	}
	// Exited at once with success: an app window from an earlier run took
	// over. It still pings /api/alive, so app mode notices when it closes.
	return true
}

var (
	appURL    string // where the app is served, for windows opened later
	useWindow bool   // open the app window rather than a browser tab
	serving   bool   // --serve: closing a window never stops the server
)

// showApp opens the app: in its own window when possible, else in a tab of
// the default browser. starting: this is the program's first start, so a
// tab left open by an earlier run may reconnect and be reused.
func showApp(starting bool) {
	if useWindow {
		if b := findAppBrowser(); b != nil {
			windowMu.Lock()
			busy := windowCmd != nil
			windowMu.Unlock()
			if busy && runtime.GOOS == "darwin" {
				if localPages.Load() > 0 { // the window is showing: bring it forward
					windowMu.Lock()
					pid := 0
					if windowCmd != nil && windowCmd.Process != nil {
						pid = windowCmd.Process.Pid
					}
					windowMu.Unlock()
					if pid > 0 {
						bringToFront(pid)
					}
					return
				}
				// Running with no window (macOS keeps apps open): start afresh
				if macFirefoxFamily(b) {
					replaceWindowBrowser()
					busy = false
				}
			}
			if busy { // a window is open: its browser opens another and this launch exits
				cmd := appWindowCmd(b, appURL, true)
				if cmd.Start() == nil {
					windowMu.Lock()
					extraCmds = append(extraCmds, cmd)
					windowMu.Unlock()
					go cmd.Wait() // usually exits at once; if it became a browser of its own, quitting closes it
					return
				}
			} else if openAppWindow(b, appURL, func() {
				if serving {
					return
				}
				log.Println("app window closed, quitting")
				if quitApp != nil {
					quitApp()
				}
			}) {
				return
			}
		}
	}
	if starting && pageReconnects(5*time.Second) {
		log.Println("reusing the LLM Deckbuilder tab that's already open")
		return
	}
	if err := openBrowser(appURL); err != nil {
		log.Printf("couldn't open a browser (%v). Open %s yourself", err, appURL)
	}
}

// pageReconnects waits briefly for a tab from an earlier run to reconnect
// (see handleEvents).
func pageReconnects(wait time.Duration) bool {
	since := bootTime.UnixNano()
	for end := time.Now().Add(wait); time.Now().Before(end); time.Sleep(250 * time.Millisecond) {
		if lastAlive.Load() > since {
			return true
		}
	}
	return false
}

// runningServes reports whether the copy on base is a network server
// (--serve or a service), which has no window of its own to show.
func runningServes(base string) bool {
	client := http.Client{Timeout: 1500 * time.Millisecond}
	resp, err := client.Get(base + "/api/network")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var n struct{ Network bool }
	return json.NewDecoder(resp.Body).Decode(&n) == nil && n.Network
}

// openWindowFor opens a window onto a server that runs elsewhere (the
// service), from this launch, which has the desktop. It isn't tracked:
// closing it leaves the server running.
func openWindowFor(url string) {
	if useWindow {
		if b := findAppBrowser(); b != nil {
			if macFirefoxFamily(b) {
				clearStaleWindowBrowser(b) // macOS: a running copy would only say it's already open
			}
			if appWindowCmd(b, url, false).Start() == nil {
				return
			}
		}
	}
	openBrowser(url)
}

// handleShow: a second launch asks the running copy to show itself.
func handleShow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !localRequest(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "local POST only"})
		return
	}
	log.Printf("app window: another launch asked to show the window (pages open: %d)", localPages.Load())
	go showApp(false)
	w.WriteHeader(http.StatusNoContent)
}

// askRunningToShow asks the copy already running on base to open its window.
// False if it's an older version without /api/show.
func askRunningToShow(base string) bool {
	client := http.Client{Timeout: 2 * time.Second}
	resp, err := client.Post(base+"/api/show", "application/json", nil)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusNoContent
}

// closeAppWindow ends the window's browser, if this run started it.
func closeAppWindow() {
	windowMu.Lock()
	defer windowMu.Unlock()
	if windowCmd != nil && windowCmd.Process != nil {
		endProcess(windowCmd.Process)
	}
	for _, c := range extraCmds {
		endProcess(c.Process) // harmless if it already exited
	}
}

// endProcess asks a browser to quit, and ends it outright if it's still
// running 3 seconds later (a Firefox-family browser on macOS can stay
// running with no window, holding the window profile).
func endProcess(p *os.Process) {
	if p == nil {
		return
	}
	terminate(p)
	if runtime.GOOS == "windows" {
		return // terminate already ended it
	}
	for i := 0; i < 30; i++ {
		if p.Signal(syscall.Signal(0)) != nil {
			return // gone
		}
		time.Sleep(100 * time.Millisecond)
	}
	p.Kill()
}

// replacingWindow is set while showApp swaps a windowless browser for a
// fresh one, so the old one's exit doesn't count as the window closing.
var replacingWindow atomic.Bool

func replaceWindowBrowser() {
	windowMu.Lock()
	var p *os.Process
	if windowCmd != nil {
		p = windowCmd.Process
	}
	windowMu.Unlock()
	if p == nil {
		return
	}
	replacingWindow.Store(true)
	endProcess(p)
	for i := 0; i < 30; i++ { // let openAppWindow see it go
		windowMu.Lock()
		gone := windowCmd == nil
		windowMu.Unlock()
		if gone {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// macFirefoxFamily: on macOS, a Firefox-family browser can't be handed a
// URL by a second launch on the same profile; it only says it's already
// open. So there the app never relies on that hand-off.
func macFirefoxFamily(b *appBrowser) bool {
	return runtime.GOOS == "darwin" && b.Family == "firefox"
}

// windowProfilePattern matches the command line of a browser running on the
// app window's own profile (never the person's everyday profile).
func windowProfilePattern(b *appBrowser) string {
	return "--profile " + regexp.QuoteMeta(windowProfileDir(b))
}

// clearStaleWindowBrowser ends a copy of the browser left running on the app
// window's profile, e.g. with no window after an earlier run, so a new
// window can start. Uses pgrep/pkill, which macOS and Linux have.
func clearStaleWindowBrowser(b *appBrowser) {
	pids := staleWindowPIDs(b)
	if len(pids) == 0 {
		return
	}
	log.Printf("app window: closing %s left running on the window's profile (pid %v)", b.Name, pids)
	for _, pid := range pids {
		if p, err := os.FindProcess(pid); err == nil {
			p.Signal(syscall.SIGTERM)
		}
	}
	for i := 0; i < 30 && len(staleWindowPIDs(b)) > 0; i++ {
		time.Sleep(100 * time.Millisecond)
	}
	if left := staleWindowPIDs(b); len(left) > 0 {
		log.Printf("app window: %v didn't quit, ending it", left)
		for _, pid := range left {
			if p, err := os.FindProcess(pid); err == nil {
				p.Kill()
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
}

// staleWindowPIDs lists processes using the app window's profile: whoever
// holds its lock file (a Firefox-family browser locks .parentlock while it
// runs; lsof finds the holder whatever its command line says), plus any
// process whose command line names the profile. Never this process.
func staleWindowPIDs(b *appBrowser) []int {
	profile := windowProfileDir(b)
	seen := map[int]bool{}
	var pids []int
	add := func(out []byte) {
		for _, f := range strings.Fields(string(out)) {
			if pid, err := strconv.Atoi(f); err == nil && pid > 1 && pid != os.Getpid() && !seen[pid] {
				seen[pid] = true
				pids = append(pids, pid)
			}
		}
	}
	for _, lock := range []string{".parentlock", "parent.lock"} {
		if p := filepath.Join(profile, lock); fileExists(p) {
			out, _ := exec.Command("lsof", "-t", "--", p).Output()
			add(out)
		}
	}
	out, _ := exec.Command("pgrep", "-f", "--", windowProfilePattern(b)).Output()
	add(out)
	return pids
}

func fileExists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

// bringToFront activates the app with this process id (macOS). It goes
// through AppKit, so it needs no permission prompt.
func bringToFront(pid int) {
	js := fmt.Sprintf(`ObjC.import("AppKit"); $.NSRunningApplication.runningApplicationWithProcessIdentifier(%d).activateWithOptions(3)`, pid)
	if err := exec.Command("osascript", "-l", "JavaScript", "-e", js).Run(); err != nil {
		log.Printf("app window: couldn't bring the window forward (%v)", err)
	}
}

// handleOpen opens an outside link in the person's normal browser. Used only
// by the app window, which would otherwise open links in its own blank
// profile. It's refused for any other caller, such as a page viewed from
// another device, since it would open a browser on this machine instead.
func handleOpen(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST only"})
		return
	}
	if !windowOpen.Load() || !localRequest(r) {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "not in the app window"})
		return
	}
	var req struct{ URL string }
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	u, err := url.Parse(req.URL)
	if err != nil || u.Scheme != "https" || u.Host == "" || len(req.URL) > 4096 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "only https links can be opened"})
		return
	}
	if err := openBrowser(u.String()); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func fromLoopback(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// terminate asks the browser to close (it then saves its window size);
// Windows has no such signal, so there it's ended outright.
func terminate(p *os.Process) {
	if runtime.GOOS == "windows" || p.Signal(syscall.SIGTERM) != nil {
		p.Kill()
	}
}
