package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// A stand-in for a browser: a shell loop whose command line carries the
// given --profile, like a Firefox-family browser's does.
func fakeBrowser(t *testing.T, profile string, ignoreTerm bool) *exec.Cmd {
	t.Helper()
	script := "while :; do sleep 0.2; done"
	if ignoreTerm {
		script = "trap '' TERM; " + script
	}
	cmd := exec.Command("bash", "-c", script, "zen", "--profile", profile, "http://localhost:9876")
	if err := cmd.Start(); err != nil {
		t.Skip("no bash:", err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	return cmd
}

func exited(cmd *exec.Cmd, within time.Duration) bool {
	done := make(chan struct{})
	go func() { cmd.Wait(); close(done) }()
	select {
	case <-done:
		return true
	case <-time.After(within):
		return false
	}
}

func TestClearStaleWindowBrowser(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("pgrep/pkill: macOS and Linux")
	}
	if _, err := exec.LookPath("pgrep"); err != nil {
		t.Skip("no pgrep")
	}
	t.Setenv("DB_DIR", filepath.Join(t.TempDir(), "Application Support", "llm-deckbuilder")) // a space, as on macOS
	b := &appBrowser{Name: "zen", Family: "firefox"}
	stale := fakeBrowser(t, windowProfileDir(b), false)
	everyday := fakeBrowser(t, filepath.Join(t.TempDir(), "Zen", "Profiles", "abcd.default"), false)
	time.Sleep(200 * time.Millisecond)

	clearStaleWindowBrowser(b)
	if !exited(stale, 2*time.Second) {
		t.Error("the browser left on the window's profile should be closed")
	}
	if exited(everyday, 500*time.Millisecond) {
		t.Error("a browser on any other profile must never be touched")
	}
}

func TestEndProcessForcesAStuckBrowser(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("windows ends processes outright")
	}
	stuck := fakeBrowser(t, "/tmp/some-profile", true) // ignores the polite request
	time.Sleep(200 * time.Millisecond)
	start := time.Now()
	go func() { stuck.Wait() }() // like openAppWindow, which waits on the window's browser
	endProcess(stuck.Process)
	if d := time.Since(start); d > 4*time.Second {
		t.Errorf("took %v", d)
	}
	time.Sleep(200 * time.Millisecond)
	if stuck.ProcessState == nil {
		t.Error("a browser that ignores SIGTERM should still be ended")
	}
}

func TestClearStaleFindsTheLockHolder(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("lsof: macOS and Linux")
	}
	for _, tool := range []string{"lsof", "python3"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("no " + tool)
		}
	}
	t.Setenv("DB_DIR", filepath.Join(t.TempDir(), "Application Support", "llm-deckbuilder"))
	b := &appBrowser{Name: "zen", Family: "firefox"}
	profile := windowProfileDir(b)
	if err := os.MkdirAll(profile, 0700); err != nil {
		t.Fatal(err)
	}
	// Holds .parentlock open and locked, like a running browser, with a
	// command line that doesn't mention the profile at all.
	holder := exec.Command("python3", "-c", `import fcntl, sys, time
f = open(sys.argv[1], "w"); fcntl.lockf(f, fcntl.LOCK_EX | fcntl.LOCK_NB)
print("locked", flush=True); time.sleep(60)`, filepath.Join(profile, ".parentlock"))
	out, _ := holder.StdoutPipe()
	if err := holder.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { holder.Process.Kill(); holder.Wait() })
	buf := make([]byte, 16)
	out.Read(buf) // wait until it holds the lock

	if pids := staleWindowPIDs(b); len(pids) != 1 || pids[0] != holder.Process.Pid {
		t.Fatalf("found %v, want the lock holder %d", pids, holder.Process.Pid)
	}
	clearStaleWindowBrowser(b)
	if !exited(holder, 2*time.Second) {
		t.Error("the process holding the window profile's lock should be closed")
	}
}

// Closing the window on macOS leaves the browser running; the app should
// still quit once no page is open, but not during a reload.
func TestWatchWindowPagesQuits(t *testing.T) {
	quits := make(chan bool, 1)
	oldQuit, oldOpen := quitApp, windowOpen.Load()
	defer func() { quitApp = oldQuit; windowOpen.Store(oldOpen); localPages.Store(0) }()
	quitApp = func() { quits <- true }
	windowOpen.Store(true)
	localPages.Store(1)
	go watchWindowPages(2 * time.Second)
	time.Sleep(1500 * time.Millisecond)
	localPages.Store(0) // a reload: gone for a moment, then back
	time.Sleep(1200 * time.Millisecond)
	localPages.Store(1)
	time.Sleep(2500 * time.Millisecond)
	select {
	case <-quits:
		t.Fatal("quit during a reload")
	default:
	}
	localPages.Store(0) // the window closed
	select {
	case <-quits:
	case <-time.After(6 * time.Second):
		t.Fatal("didn't quit after the window closed")
	}
}
