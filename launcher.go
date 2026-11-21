package main

// Desktop-app behaviour for the native binary: open the browser on start,
// and if an instance is already running, just open that one.

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"runtime"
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

// runningVersion reports which LLM Deckbuilder (if any) answers on this
// address. Builds before /api/version existed report "an older version".
func runningVersion(base string) (string, bool) {
	client := http.Client{Timeout: 1500 * time.Millisecond}
	if resp, err := client.Get(base + "/api/version"); err == nil {
		var v struct{ App, Version string }
		ok := resp.StatusCode == 200 && json.NewDecoder(resp.Body).Decode(&v) == nil && v.App == "llm-deckbuilder"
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

// alreadyRunning reports whether an LLM Deckbuilder answers on this address,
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
