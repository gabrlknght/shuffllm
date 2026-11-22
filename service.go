package main

// `llm-deckbuilder --install-service`: keep LLM Deckbuilder running in the
// background and reachable from other devices on your network, starting
// when you log in. Everything goes in your own account, so no sudo:
//
//   Linux    a systemd user service  ~/.config/systemd/user/llm-deckbuilder.service
//   macOS    a LaunchAgent           ~/Library/LaunchAgents/net.harbinger-industries.llm-deckbuilder.plist
//   Windows  a logon task            Task Scheduler → "LLM Deckbuilder"
//
// The service runs `llm-deckbuilder --service` (serve mode, no window) with
// the settings you had when you installed it (PORT, MODEL_DIRS, ...).
// --uninstall-service removes it; your cards stay where they are.

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	serviceName  = "llm-deckbuilder"
	launchdLabel = "net.harbinger-industries.llm-deckbuilder"
	windowsTask  = "LLM Deckbuilder"
)

// Settings carried into the service, if set when it's installed.
var serviceEnvKeys = []string{"PORT", "HOST", "DB_DIR", "ACCESS_KEY", "ALLOWED_HOSTS", "OLLAMA_URL", "LMSTUDIO_URL",
	"OPENAI_ENDPOINTS", "MODEL_DIRS", "GGUF_SCAN", "SEED_INI", "SCAN_SUBNETS", "SCAN_PORTS", "HF_HUB_CACHE", "HF_HOME", "LLAMA_CACHE"}

func serviceEnv() map[string]string {
	env := map[string]string{}
	for _, k := range serviceEnvKeys {
		if v, ok := os.LookupEnv(k); ok {
			if strings.ContainsAny(v, "\r\n\x00") {
				// A line break would end the value and start a new
				// directive in the unit or plist: leave it out.
				fmt.Fprintf(os.Stderr, "  skipped %s: its value spans more than one line\n", k)
				continue
			}
			env[k] = v
		}
	}
	return env
}

func selfPath() (string, error) {
	p, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(p)
}

func installService() error {
	switch runtime.GOOS {
	case "linux":
		return installSystemd()
	case "darwin":
		return installLaunchd()
	case "windows":
		return installWindowsTask()
	}
	return fmt.Errorf("--install-service isn't supported on %s; run `llm-deckbuilder --serve` from your init system", runtime.GOOS)
}

func uninstallService() error {
	switch runtime.GOOS {
	case "linux":
		run("systemctl", "--user", "disable", "--now", serviceName+".service")
		p := systemdUnitPath()
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
		run("systemctl", "--user", "daemon-reload")
		fmt.Println("  removed", p)
	case "darwin":
		run("launchctl", "bootout", fmt.Sprintf("gui/%d/%s", os.Getuid(), launchdLabel))
		p := launchdPlistPath()
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
		fmt.Println("  removed", p)
	case "windows":
		run("schtasks", "/End", "/TN", windowsTask)
		if err := run("schtasks", "/Delete", "/TN", windowsTask, "/F"); err != nil {
			return err
		}
	default:
		return fmt.Errorf("no service to remove on %s", runtime.GOOS)
	}
	fmt.Println("✓ LLM Deckbuilder service removed. Your cards are kept in", defaultDataDir())
	return nil
}

// ── Before and after: is the port free, and did the service start? ──

func servicePort() string {
	if p := os.Getenv("PORT"); p != "" {
		return p
	}
	return "9876"
}

func serviceHost() string {
	if h := os.Getenv("HOST"); h != "" {
		return h
	}
	return "0.0.0.0"
}

func portFree(host, port string) bool {
	ln, err := net.Listen("tcp", net.JoinHostPort(host, port))
	if err != nil {
		return false
	}
	ln.Close()
	return true
}

// waitPortFree gives a service that was just stopped a moment to let go.
func waitPortFree(host, port string) bool {
	for i := 0; i < 10; i++ {
		if portFree(host, port) {
			return true
		}
		time.Sleep(300 * time.Millisecond)
	}
	return false
}

// dockerOn names the Docker containers publishing this port, if any.
func dockerOn(port string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "docker", "ps", "--filter", "publish="+port, "--format", "{{.Names}}").Output()
	if err != nil {
		return ""
	}
	return strings.Join(strings.Fields(string(out)), ", ")
}

func portBusyError(port, docker string) error {
	who := "another program"
	if docker != "" {
		who = "the Docker container " + docker
	} else if v, ok := runningVersion("http://127.0.0.1:" + port); ok {
		who = "LLM Deckbuilder " + v + " (another copy, in a terminal or a window)"
	}
	next := "9877"
	if n, err := strconv.Atoi(port); err == nil {
		next = strconv.Itoa(n + 1)
	}
	stop := "Quit it"
	if docker != "" {
		stop = "Stop it (docker compose down, in its folder)"
	}
	return fmt.Errorf("port %s is in use by %s, so the service couldn't run there. Nothing was installed.\n"+
		"  %s and try again, or give the service its own port:\n"+
		"    PORT=%s llm-deckbuilder --install-service", port, who, stop, next)
}

// waitForService: the service is installed only once it answers as this version.
func waitForService(port string, logs string) error {
	base := "http://127.0.0.1:" + port
	for i := 0; i < 30; i++ {
		if v, ok := runningVersion(base); ok && v == version {
			return nil
		}
		time.Sleep(300 * time.Millisecond)
	}
	return fmt.Errorf("the service was installed but isn't answering on port %s.\n  See why: %s", port, logs)
}

func run(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %v %s", name, strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

// ── Linux: systemd user service ──

func systemdUnitPath() string {
	cfg := os.Getenv("XDG_CONFIG_HOME")
	if cfg == "" {
		home, _ := os.UserHomeDir()
		cfg = filepath.Join(home, ".config")
	}
	return filepath.Join(cfg, "systemd", "user", serviceName+".service")
}

func systemdUnit(bin string, env map[string]string) string {
	var b strings.Builder
	b.WriteString("# Written by `llm-deckbuilder --install-service`. Remove with --uninstall-service.\n")
	b.WriteString("[Unit]\nDescription=LLM Deckbuilder, served to your network\nWants=network-online.target\nAfter=network-online.target\n\n")
	b.WriteString("[Service]\n")
	fmt.Fprintf(&b, "ExecStart=%s --service\n", systemdQuote(bin))
	for _, k := range serviceEnvKeys {
		if v, ok := env[k]; ok {
			fmt.Fprintf(&b, "Environment=%s\n", systemdQuote(k+"="+v))
		}
	}
	b.WriteString("Restart=on-failure\nRestartSec=5\n\n[Install]\nWantedBy=default.target\n")
	return b.String()
}

func systemdQuote(s string) string {
	if !strings.ContainsAny(s, " \t\"\\%$") {
		return s
	}
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, `%`, `%%`, `$`, `$$`)
	return `"` + r.Replace(s) + `"`
}

func installSystemd() error {
	host, port := serviceHost(), servicePort()
	unitName := serviceName + ".service"
	// Reinstalling: stop the old one first, so it lets go of its port and its program file
	wasActive := run("systemctl", "--user", "is-active", "--quiet", unitName) == nil
	if wasActive {
		run("systemctl", "--user", "stop", unitName)
	}
	if !waitPortFree(host, port) {
		if wasActive {
			run("systemctl", "--user", "start", unitName)
		}
		return portBusyError(port, dockerOn(port))
	}
	bin, _, _ := installPaths()
	if err := copySelf(bin); err != nil { // a stable path, as for the app menu
		return err
	}
	unit := systemdUnitPath()
	if err := os.MkdirAll(filepath.Dir(unit), 0755); err != nil {
		return err
	}
	if err := os.WriteFile(unit, []byte(systemdUnit(bin, serviceEnv())), 0644); err != nil {
		return err
	}
	fmt.Println("✓ Wrote", unit)
	if err := run("systemctl", "--user", "daemon-reload"); err != nil {
		return fmt.Errorf("%v\n  Start it yourself: systemctl --user enable --now %s", err, serviceName)
	}
	if err := run("systemctl", "--user", "enable", "--now", unitName); err != nil {
		return fmt.Errorf("%v\n  Is another copy using the port? Quit it, then: systemctl --user restart %s", err, serviceName)
	}
	if err := waitForService(port, "journalctl --user -u "+serviceName+" -n 20"); err != nil {
		return err
	}
	fmt.Println("✓ LLM Deckbuilder runs as a service now, and starts when you log in.")
	printServiceNext()
	fmt.Println("  Logs:     journalctl --user -u", serviceName, "-f")
	fmt.Println("  To keep it running while you're logged out (a server or a headless box):")
	fmt.Println("            loginctl enable-linger $USER")
	return nil
}

// ── macOS: LaunchAgent ──

func launchdPlistPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", launchdLabel+".plist")
}

func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}

func launchdPlist(bin string, env map[string]string, logPath string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>` + launchdLabel + `</string>
  <key>ProgramArguments</key><array><string>` + xmlEscape(bin) + `</string><string>--service</string></array>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><dict><key>SuccessfulExit</key><false/></dict>
  <key>StandardOutPath</key><string>` + xmlEscape(logPath) + `</string>
  <key>StandardErrorPath</key><string>` + xmlEscape(logPath) + `</string>
`)
	if len(env) > 0 {
		b.WriteString("  <key>EnvironmentVariables</key><dict>\n")
		for _, k := range serviceEnvKeys {
			if v, ok := env[k]; ok {
				fmt.Fprintf(&b, "    <key>%s</key><string>%s</string>\n", k, xmlEscape(v))
			}
		}
		b.WriteString("  </dict>\n")
	}
	b.WriteString("</dict>\n</plist>\n")
	return b.String()
}

func installLaunchd() error {
	bin, err := selfPath() // inside the .app in /Applications, or wherever you keep it
	if err != nil {
		return err
	}
	home, _ := os.UserHomeDir()
	logPath := filepath.Join(home, "Library", "Logs", "llm-deckbuilder.log")
	p := launchdPlistPath()
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return err
	}
	if err := os.WriteFile(p, []byte(launchdPlist(bin, serviceEnv(), logPath)), 0644); err != nil {
		return err
	}
	fmt.Println("✓ Wrote", p)
	domain := fmt.Sprintf("gui/%d", os.Getuid())
	run("launchctl", "bootout", domain+"/"+launchdLabel) // replace an older one
	if port := servicePort(); !waitPortFree(serviceHost(), port) {
		os.Remove(p)
		return portBusyError(port, dockerOn(port))
	}
	if err := run("launchctl", "bootstrap", domain, p); err != nil {
		return err
	}
	if err := waitForService(servicePort(), "tail -n 20 "+logPath); err != nil {
		return err
	}
	fmt.Println("✓ LLM Deckbuilder runs in the background now, and starts when you log in.")
	fmt.Println("  It runs the program at", bin, "so keep it there (or reinstall the service after moving it).")
	printServiceNext()
	fmt.Println("  Logs:     ", logPath)
	return nil
}

// ── Windows: a task that starts at logon ──

func installWindowsTask() error {
	bin, err := selfPath()
	if err != nil {
		return err
	}
	run("schtasks", "/End", "/TN", windowsTask) // replace an older one
	if port := servicePort(); !waitPortFree(serviceHost(), port) {
		return portBusyError(port, dockerOn(port))
	}
	tr := fmt.Sprintf(`"%s" --service`, bin)
	if err := run("schtasks", "/Create", "/F", "/SC", "ONLOGON", "/RL", "LIMITED", "/TN", windowsTask, "/TR", tr); err != nil {
		return err
	}
	if err := run("schtasks", "/Run", "/TN", windowsTask); err != nil {
		return err
	}
	if err := waitForService(servicePort(), filepath.Join(defaultDataDir(), "service.log")); err != nil {
		return err
	}
	fmt.Println("✓ LLM Deckbuilder runs in the background now, and starts when you log in.")
	fmt.Println("  It runs the program at", bin, "so keep it there (or reinstall the service after moving it).")
	fmt.Println("  Settings such as PORT come from your user environment variables (setx PORT 9876).")
	fmt.Println("  Windows may ask whether to allow it on private networks: allow it.")
	printServiceNext()
	fmt.Println("  Logs:     ", filepath.Join(defaultDataDir(), "service.log"))
	return nil
}

func printServiceNext() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "9876"
	}
	fmt.Println("  Open it here: http://localhost:" + port)
	if urls := lanURLs(port); len(urls) > 0 {
		fmt.Println("  Other devices:", strings.Join(urls, "  "))
	}
	if !strings.EqualFold(os.Getenv("ACCESS_KEY"), "off") {
		key := os.Getenv("ACCESS_KEY")
		if key == "" {
			key = loadOrMakeKey(filepath.Join(ensureDataDir(), "access-key"))
		}
		fmt.Println("  Access key:  ", key, " (other devices ask for it once)")
	}
	fmt.Println("  Remove it:     llm-deckbuilder --uninstall-service")
}

func ensureDataDir() string {
	d := defaultDataDir()
	os.MkdirAll(d, 0700)
	return d
}
