package main

// Audit log: <data dir>/audit.log, one JSON object per line, owner-only.
// It records what matters for the network and for cleanup: sign-ins (and
// failed ones), network scans and changes to the networks to scan, saved
// servers added, changed or removed, the Home Assistant token made or
// revoked, and cleanup instructions copied or downloaded (for which computer, how many models). Never keys, tokens or
// the prompt's text. At 1 MB it moves to audit.log.1, replacing the older one.

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const auditMax = 1 << 20

var (
	auditMu   sync.Mutex
	auditPath string
)

func setupAudit(dataDir string) { auditPath = filepath.Join(dataDir, "audit.log") }

// audit writes one entry: what happened, who asked (address and role) and details.
func audit(r *http.Request, action string, details map[string]any) {
	if auditPath == "" {
		return
	}
	e := map[string]any{"at": time.Now().UTC().Format(time.RFC3339), "action": action}
	if r != nil {
		e["from"] = clientAddr(r)
		switch {
		case strings.HasPrefix(action, "sign-in"): // not signed in yet: "as" says which key
		case localRequest(r):
			e["role"] = "this computer"
		case isViewer(r):
			e["role"] = "viewer"
		default:
			e["role"] = "owner"
		}
	}
	for k, v := range details {
		e[k] = v
	}
	line, err := json.Marshal(e)
	if err != nil {
		return
	}
	auditMu.Lock()
	defer auditMu.Unlock()
	if st, err := os.Stat(auditPath); err == nil && st.Size() > auditMax {
		os.Rename(auditPath, auditPath+".1")
	}
	f, err := os.OpenFile(auditPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		log.Println("audit:", err)
		return
	}
	defer f.Close()
	f.Write(append(line, '\n'))
}

// handleAudit: the page reports what only it sees (cleanup instructions
// copied or downloaded). Owners only; the details are checked, not trusted
// to be anything but short labels and numbers.
func handleAudit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST only"})
		return
	}
	var in struct {
		Event   string `json:"event"`
		Machine string `json:"machine"`
		Models  int    `json:"models"`
		Mode    string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid JSON"})
		return
	}
	switch in.Event {
	case "instructions-copied", "instructions-downloaded":
	default:
		writeJSON(w, 400, map[string]string{"error": "unknown event"})
		return
	}
	short := func(s string) string {
		if len(s) > 80 {
			return s[:80]
		}
		return s
	}
	machine := short(in.Machine)
	if machine == "" {
		machine = "this computer"
	}
	audit(r, in.Event, map[string]any{"machine": machine, "models": in.Models, "mode": short(in.Mode)})
	w.WriteHeader(http.StatusNoContent)
}
