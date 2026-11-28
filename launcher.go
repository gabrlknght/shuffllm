package main

// Desktop-app behaviour for the native binary: open the browser on start,
// and if an instance is already running, just open that one.

import (
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// shouldOpenBrowser: yes for a normal desktop launch; no in Docker, on a
// machine with no display, or when disabled with --no-browser / NO_BROWSER=1.
func shouldOpenBrowser(disabled bool) bool {
	if disabled || os.Getenv("NO_BROWSER") != "" {
		return false
	}
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return false
	}
	if runtime.GOOS == "linux" && os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return false // headless server / SSH session
	}
	return true
}

func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	cmd.Stdout, cmd.Stderr = nil, nil
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait() // reap; xdg-open may linger briefly
	return nil
}

// runningVersion reports which ShuffLLM (if any) answers on this
// address. Builds before /api/version existed report "an older version".
func runningVersion(base string) (string, bool) {
	client := http.Client{Timeout: 1500 * time.Millisecond}
	if resp, err := client.Get(base + "/api/version"); err == nil {
		var v struct{ App, Version string }
		ok := resp.StatusCode == 200 && json.NewDecoder(resp.Body).Decode(&v) == nil && (v.App == "shuffllm" || v.App == "llm-deckbuilder")
		resp.Body.Close()
		if ok {
			return v.Version, true
		}
	}
	if alreadyRunning(base) {
		return "an older version", true
	}
	return "", false
}

// alreadyRunning reports whether a ShuffLLM answers on this address,
// as opposed to some unrelated program holding the port.
func alreadyRunning(base string) bool {
	client := http.Client{Timeout: 1500 * time.Millisecond}
	resp, err := client.Get(base + "/api/stats")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var stats map[string]interface{}
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&stats) != nil {
		return false
	}
	_, hasTotal := stats["total"]
	_, hasUnreviewed := stats["unreviewed"]
	return hasTotal && hasUnreviewed
}

// handleQuit: a newer copy started from its icon asks this one to step
// aside. Local POST only (the cross-site check covers POSTs), and never a
// network server, which other devices rely on.
func handleQuit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !localRequest(r) || serving || quitApp == nil {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "local POST to the desktop app only"})
		return
	}
	log.Println("another version is starting in this one's place, quitting")
	w.WriteHeader(http.StatusNoContent)
	go func() { time.Sleep(200 * time.Millisecond); quitApp() }()
}

// takeOver asks the copy on base (another version) to quit, and waits for
// the port to come free. Copies older than /api/quit are ended by process
// id, but only if the port's owner is this program. Never a network server.
func takeOver(base, port, running string) bool {
	if runningServes(base) {
		return false
	}
	log.Printf("ShuffLLM %s is running; this is %s, so taking over", running, version)
	client := http.Client{Timeout: 2 * time.Second}
	resp, err := client.Post(base+"/api/quit", "application/json", nil)
	asked := err == nil && resp.StatusCode == http.StatusNoContent
	if resp != nil {
		resp.Body.Close()
	}
	if !asked && runtime.GOOS != "windows" {
		out, _ := exec.Command("lsof", "-t", "-i", "tcp:"+port, "-sTCP:LISTEN").Output()
		for _, f := range strings.Fields(string(out)) {
			pid, err := strconv.Atoi(f)
			if err != nil || pid == os.Getpid() {
				continue
			}
			name, _ := exec.Command("ps", "-p", f, "-o", "comm=").Output()
			if n := string(name); strings.Contains(n, "shuffllm") || strings.Contains(n, "llm-deckbuilder") {
				if p, err := os.FindProcess(pid); err == nil && p.Signal(syscall.SIGTERM) == nil {
					asked = true
				}
			}
		}
	}
	if !asked {
		return false
	}
	for i := 0; i < 50; i++ { // up to 5 s
		time.Sleep(100 * time.Millisecond)
		if ln, err := net.Listen("tcp", "127.0.0.1:"+port); err == nil {
			ln.Close()
			return true
		}
	}
	return false
}

// selfAddrs: names and addresses that reach this computer (its hostname and
// every interface address), lower-case. Shown only to pages on this
// computer.
func selfAddrs() []string {
	out := []string{"localhost", "127.0.0.1", "::1"}
	if h, err := os.Hostname(); err == nil && h != "" {
		h = strings.ToLower(h)
		out = append(out, h)
		if short, _, ok := strings.Cut(h, "."); ok {
			out = append(out, short)
		} else {
			out = append(out, h+".local")
		}
	}
	if addrs, err := net.InterfaceAddrs(); err == nil {
		for _, a := range addrs {
			if ipn, ok := a.(*net.IPNet); ok {
				out = append(out, ipn.IP.String())
			}
		}
	}
	return out
}
