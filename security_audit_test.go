package main

import (
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuditLog(t *testing.T) {
	dir := t.TempDir()
	setupAudit(dir)
	t.Cleanup(func() { auditPath = "" })
	r := httptest.NewRequest("POST", "/api/audit", bytes.NewBufferString(`{"event":"instructions-copied","machine":"10.0.0.9","models":3,"mode":"agent"}`))
	w := httptest.NewRecorder()
	handleAudit(w, r)
	if w.Code != 204 {
		t.Fatalf("audit: %d", w.Code)
	}
	handleAudit(httptest.NewRecorder(), httptest.NewRequest("POST", "/api/audit", bytes.NewBufferString(`{"event":"rm -rf"}`)))
	b, _ := os.ReadFile(filepath.Join(dir, "audit.log"))
	s := string(b)
	if !strings.Contains(s, `"action":"instructions-copied"`) || !strings.Contains(s, `"machine":"10.0.0.9"`) || strings.Contains(s, "rm -rf") {
		t.Fatalf("audit.log: %s", s)
	}
	if st, _ := os.Stat(filepath.Join(dir, "audit.log")); st.Mode().Perm() != 0600 {
		t.Errorf("audit.log mode %v, want owner-only", st.Mode().Perm())
	}
}
