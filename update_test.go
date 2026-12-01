package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestVersionOrder(t *testing.T) {
	later := [][2]string{
		{"v1.0.1", "v1.0.0"},
		{"v1.1.0", "v1.0.9"},
		{"v2.0.0", "v1.99.99"},
		{"v1.0.0", "v1.0.0-rc.1"},
		{"v1.0.0-rc.2", "v1.0.0-rc.1"},
		{"v1.0.0-rc.10", "v1.0.0-rc.9"},
		{"v1.0.0-rc.1", "v1.0.0-beta.3"},
		{"v1.0.0-rc.1.1", "v1.0.0-rc.1"},
		{"1.0.1", "v1.0.0"},
	}
	for _, c := range later {
		a, ok1 := parseVersion(c[0])
		b, ok2 := parseVersion(c[1])
		if !ok1 || !ok2 {
			t.Fatalf("parse %q, %q: %v %v", c[0], c[1], ok1, ok2)
		}
		if !a.newer(b) || b.newer(a) {
			t.Errorf("%s should be later than %s", c[0], c[1])
		}
	}
	same, _ := parseVersion("v1.0.0")
	if same.newer(same) {
		t.Error("a version isn't later than itself")
	}
	// git describe: a build some commits after v1.0.0 is still v1.0.0
	if d, ok := parseVersion("v1.0.0-5-g1a2b3c4-dirty"); !ok || d != same {
		t.Errorf("git describe output: %+v %v", d, ok)
	}
	for _, bad := range []string{"", "dev", "1a2b3c4", "v1.0", "v1.0.0;rm", "latest", "v1.0.0-" + strings.Repeat("x", 50)} {
		if _, ok := parseVersion(bad); ok {
			t.Errorf("%q parsed as a version", bad)
		}
	}
}

// fakeGitHub answers like GitHub's latest-release API, with tag.
func fakeGitHub(t *testing.T, tag string, calls *atomic.Int32) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Cookie") != "" || r.Header.Get("User-Agent") != "ShuffLLM" {
			t.Errorf("the check sent more than it should: %v", r.Header)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"tag_name":"` + tag + `","draft":false,"prerelease":false,"body":"notes"}`))
	}))
	t.Cleanup(srv.Close)
	oldAPI := updateAPI
	updateAPI = srv.URL
	t.Cleanup(func() { updateAPI = oldAPI })
}

func withVersion(t *testing.T, v string) {
	old := version
	version = v
	t.Cleanup(func() { version = old })
}

func TestUpdateAsksOnceAndChecksOnlyAfterYes(t *testing.T) {
	db := testDB(t)
	withVersion(t, "v1.0.0")
	t.Setenv("UPDATE_CHECK", "")
	var calls atomic.Int32
	fakeGitHub(t, "v1.1.0", &calls)

	if s := readUpdateStatus(db); s.State != "ask" || s.Latest != "" {
		t.Fatalf("first start: %+v", s)
	}
	if updateDue(db) {
		t.Fatal("no answer yet, so no check is due")
	}
	checkForUpdate(db)
	if calls.Load() != 0 {
		t.Fatal("checked before the owner said yes")
	}

	// No: never asks again, never checks
	api(t, db, "POST", "/api/update", `{"check": false}`)
	if s := readUpdateStatus(db); s.State != "off" || calls.Load() != 0 {
		t.Fatalf("after no: %+v, %d calls", s, calls.Load())
	}

	// Yes (in About): checks right away and says what's out
	w := api(t, db, "POST", "/api/update", `{"check": true}`)
	if calls.Load() != 1 || !strings.Contains(w.Body.String(), `"newer":true`) {
		t.Fatalf("after yes: %d calls, %s", calls.Load(), w.Body)
	}
	s := readUpdateStatus(db)
	if s.Latest != "v1.1.0" || s.URL != updatePage+"v1.1.0" || s.Current != "v1.0.0" || s.Failed {
		t.Fatalf("status: %+v", s)
	}
	if updateDue(db) {
		t.Fatal("just checked: the next one is due in a day")
	}

	// "Check now" right after a check doesn't ask GitHub again
	if w := api(t, db, "POST", "/api/update", `{"now": true}`); !strings.Contains(w.Body.String(), `"recent":true`) {
		t.Fatalf("a skipped check should say so: %s", w.Body)
	}
	if calls.Load() != 1 {
		t.Fatalf("checked again within a minute: %d calls", calls.Load())
	}

	// A day later it's due again
	setSetting(db, "update_checked", time.Now().Add(-25*time.Hour).UTC().Format(time.RFC3339))
	if !updateDue(db) {
		t.Fatal("a day-old check should be due")
	}

	// Turned off: the last answer isn't shown any more
	api(t, db, "POST", "/api/update", `{"check": false}`)
	if s := readUpdateStatus(db); s.Latest != "" || s.Newer {
		t.Fatalf("off but still showing a version: %+v", s)
	}
}

func TestUpdateSameOrOlderIsNotNews(t *testing.T) {
	db := testDB(t)
	withVersion(t, "v1.1.0")
	t.Setenv("UPDATE_CHECK", "on")
	var calls atomic.Int32
	fakeGitHub(t, "v1.0.0", &calls)
	checkForUpdate(db)
	if s := readUpdateStatus(db); calls.Load() != 1 || s.Newer || s.Latest != "v1.0.0" {
		t.Fatalf("%d calls, %+v", calls.Load(), s)
	}
}

func TestUpdateBadAnswersAreIgnored(t *testing.T) {
	db := testDB(t)
	withVersion(t, "v1.0.0")
	t.Setenv("UPDATE_CHECK", "on")
	var calls atomic.Int32
	fakeGitHub(t, "v9.9.9", &calls)
	checkForUpdate(db)
	for _, tag := range []string{`v2.0.0\"><script>`, "javascript:alert(1)", "", "v3"} {
		fakeGitHub(t, tag, &calls)
		checkForUpdate(db)
		if s := readUpdateStatus(db); s.Latest != "v9.9.9" || !s.Failed {
			t.Fatalf("tag %q: %+v", tag, s)
		}
	}
	// No answer at all (GitHub down, no internet): keeps the last one
	updateAPI = "http://127.0.0.1:1"
	checkForUpdate(db)
	if s := readUpdateStatus(db); s.Latest != "v9.9.9" || !s.Failed {
		t.Fatalf("offline: %+v", s)
	}
}

func TestUpdateCheckSettingAnswersForTheOwner(t *testing.T) {
	db := testDB(t)
	withVersion(t, "v1.0.0")
	var calls atomic.Int32
	fakeGitHub(t, "v1.1.0", &calls)

	t.Setenv("UPDATE_CHECK", "off")
	if s := readUpdateStatus(db); s.State != "off" || !s.Fixed {
		t.Fatalf("UPDATE_CHECK=off: %+v", s)
	}
	r := httptest.NewRequest("POST", "/api/update", strings.NewReader(`{"check": true}`))
	w := httptest.NewRecorder()
	handleMiddleware(db).ServeHTTP(w, r)
	if w.Code != http.StatusConflict || calls.Load() != 0 {
		t.Fatalf("the page changed UPDATE_CHECK=off: %d %s", w.Code, w.Body)
	}

	t.Setenv("UPDATE_CHECK", "on")
	if s := readUpdateStatus(db); s.State != "on" || !s.Fixed || !updateDue(db) {
		t.Fatalf("UPDATE_CHECK=on: %+v", s)
	}
}

func TestUpdateVersionlessBuilds(t *testing.T) {
	db := testDB(t)
	t.Setenv("UPDATE_CHECK", "")

	// Plain docker compose / go run: compares with the source tree's version
	withVersion(t, "dev")
	if s := readUpdateStatus(db); s.State != "ask" || s.Current != "v"+sourceVersion {
		t.Fatalf("dev build: %+v", s)
	}
	// A git hash with no tag: nothing to compare, so it never asks or checks
	version = "1a2b3c4-dirty"
	if s := readUpdateStatus(db); s.State != "off" || !s.Fixed {
		t.Fatalf("untagged build: %+v", s)
	}
	if _, ok := parseVersion(sourceVersion); !ok {
		t.Fatalf("sourceVersion %q isn't a version", sourceVersion)
	}
}

func TestUpdateReadOnlyDoesNotAsk(t *testing.T) {
	db := testDB(t)
	withVersion(t, "v1.0.0")
	t.Setenv("UPDATE_CHECK", "")
	readOnly = true
	t.Cleanup(func() { readOnly = false })
	if s := readUpdateStatus(db); s.State != "off" {
		t.Fatalf("READ_ONLY: %+v", s)
	}
}

func TestUpdateRedirectsStayOnGitHubAPI(t *testing.T) {
	for _, u := range []string{"http://api.github.com/x", "https://evil.example/x", "https://127.0.0.1/x"} {
		r := httptest.NewRequest("GET", u, nil)
		if updateClient.CheckRedirect(r, []*http.Request{r}) == nil {
			t.Errorf("followed a redirect to %s", u)
		}
	}
	r := httptest.NewRequest("GET", "https://api.github.com/repositories/1/releases/latest", nil)
	if err := updateClient.CheckRedirect(r, []*http.Request{r}); err != nil {
		t.Errorf("a renamed repo's redirect: %v", err)
	}
}
