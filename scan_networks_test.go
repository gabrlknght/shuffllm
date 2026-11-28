package main

import (
	"database/sql"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// The networks to scan: what the owner may save under Sources, and what's refused.
func TestParseScanNetworks(t *testing.T) {
	for _, c := range []struct {
		in, want string
		bad      bool
	}{
		{"192.168.50.0/24", "192.168.50.0/24", false},
		{"192.168.50.50", "192.168.50.0/24", false}, // a bare address means its /24
		{" 10.0.0.0/22 , 172.16.5.0/24 ", "10.0.0.0/22,172.16.5.0/24", false},
		{"192.168.1.0/24,192.168.1.9/24", "192.168.1.0/24", false}, // same network once
		{"", "", false},
		{"10.0.0.0/16", "", true}, // bigger than /22
		{"8.8.8.0/24", "", true},  // not private
		{"fd00::/64", "", true},   // not IPv4
		{"my network", "", true},  // not a network
		{"10.0.0.0/24,10.0.1.0/24,10.0.2.0/24,10.0.3.0/24,10.0.4.0/24", "", true}, // more than 4
	} {
		nets, err := parseScanNetworks(c.in)
		if c.bad != (err != nil) {
			t.Errorf("%q: err = %v, want bad = %v", c.in, err, c.bad)
			continue
		}
		var got []string
		for _, n := range nets {
			got = append(got, n.String())
		}
		if !c.bad && strings.Join(got, ",") != c.want {
			t.Errorf("%q: got %v, want %s", c.in, got, c.want)
		}
	}
}

// Inside Docker the scan sees only Docker's own network, so the Sources panel
// is told it isn't ready until networks are set; then it is, and the scan
// uses them. Outside Docker it's ready as it is.
func TestScanNetworksSetting(t *testing.T) {
	real := inDocker
	t.Cleanup(func() { inDocker = real })
	dir := t.TempDir()
	setupAudit(dir)
	t.Cleanup(func() { auditPath = "" })
	t.Setenv("SCAN_SUBNETS", "")
	withLockdown(t, "", "", "")
	do := lockApp(t)
	info := func() map[string]any {
		var v struct{ Scan map[string]any }
		json.Unmarshal(do("GET", "/api/sources", "").Body.Bytes(), &v)
		return v.Scan
	}

	inDocker = func() bool { return false }
	if s := info(); s["ready"] != true {
		t.Errorf("outside Docker: %v", s)
	}
	inDocker = func() bool { return true }
	if s := info(); s["ready"] != false || s["networks"] != "" {
		t.Errorf("Docker, nothing set: %v", s)
	}
	if w := do("PUT", "/api/sources/scan/networks", `{"networks":"10.0.0.0/16"}`); w.Code != 400 {
		t.Errorf("a /16 was saved: %d %s", w.Code, w.Body.String())
	}
	if w := do("PUT", "/api/sources/scan/networks", `{"networks":"192.168.50.20"}`); w.Code != 200 {
		t.Fatalf("save: %d %s", w.Code, w.Body.String())
	}
	if s := info(); s["ready"] != true || s["networks"] != "192.168.50.0/24" || s["from_env"] != false {
		t.Errorf("Docker, set in the app: %v", s)
	}
	if b, _ := os.ReadFile(dir + "/audit.log"); !strings.Contains(string(b), `"action":"scan-networks-changed"`) || !strings.Contains(string(b), `"networks":"192.168.50.0/24"`) {
		t.Errorf("the change isn't in audit.log:\n%s", b)
	}
	if nets, err := scanSubnets(testDBWithSetting(t, "192.168.50.0/24")); err != nil || len(nets) != 1 || nets[0].String() != "192.168.50.0/24" {
		t.Errorf("the scan doesn't use the saved networks: %v %v", nets, err)
	}

	// SCAN_SUBNETS wins, and the app can't change it
	t.Setenv("SCAN_SUBNETS", "10.1.2.0/24")
	if s := info(); s["networks"] != "10.1.2.0/24" || s["from_env"] != true {
		t.Errorf("SCAN_SUBNETS set: %v", s)
	}
	if w := do("PUT", "/api/sources/scan/networks", `{"networks":"192.168.8.0/24"}`); w.Code != 409 {
		t.Errorf("changed networks set by SCAN_SUBNETS: %d %s", w.Code, w.Body.String())
	}
	t.Setenv("SCAN_SUBNETS", "")

	// Clearing them hides the scan again
	if w := do("PUT", "/api/sources/scan/networks", `{"networks":""}`); w.Code != 200 {
		t.Fatalf("clear: %d %s", w.Code, w.Body.String())
	}
	if s := info(); s["ready"] != false {
		t.Errorf("after clearing: %v", s)
	}
}

// SCAN=off and SOURCES_LOCKED=1 refuse setting the networks, like the scan.
func TestScanNetworksLocked(t *testing.T) {
	for _, c := range []struct{ scan, locked, setting string }{{"off", "", "SCAN"}, {"", "1", "SOURCES_LOCKED"}} {
		withLockdown(t, c.scan, c.locked, "")
		if w := lockApp(t)("PUT", "/api/sources/scan/networks", `{"networks":"192.168.50.0/24"}`); !refusedBy(w, c.setting) {
			t.Errorf("%s let the networks change: %d %s", c.setting, w.Code, w.Body.String())
		}
	}
}

func testDBWithSetting(t *testing.T, v string) *sql.DB {
	db := testDB(t)
	migrateSources(db)
	db.Exec(`INSERT INTO settings (key, value) VALUES ('scan_networks', ?)`, v)
	return db
}
