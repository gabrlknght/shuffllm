package main

// New versions: the app tells its owner when one is out, but only after they
// say yes. The deck asks once (GET /api/update answers "ask"); the answer is
// kept in the settings table and can be changed in About.
//
// With a yes, the app asks GitHub's releases API for the latest version, at
// most once a day: one GET to api.github.com with no cookie, no ID and
// nothing about the deck. GitHub sees the request's IP address, like any
// website. The answer is a version number, compared with this one.
//
// UPDATE_CHECK=on|off answers for the owner (Docker, a service, a kiosk), and
// the deck doesn't ask. A build that doesn't know its version never checks.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// sourceVersion is the release this source tree belongs to. A build without
// a version from git (plain `docker compose up --build`, `go run .`) compares
// with it. Bump it in the commit you tag: `make release` refuses a tag
// that doesn't match.
const sourceVersion = "0.9.0"

const (
	updateRepo  = "gabrlknght/shuffllm"
	updateEvery = 24 * time.Hour
)

// Where the check asks, and where the note links (tests point it elsewhere).
var (
	updateAPI   = "https://api.github.com/repos/" + updateRepo + "/releases/latest"
	updatePage  = "https://github.com/" + updateRepo + "/releases/tag/"
	updateHosts = map[string]bool{"api.github.com": true}
)

var updateClient = &http.Client{
	Timeout: 15 * time.Second,
	// GitHub answers a renamed repository with a redirect: follow it only
	// within its API, over HTTPS
	CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 3 || r.URL.Scheme != "https" || !updateHosts[r.URL.Hostname()] {
			return errors.New("redirect outside GitHub's API")
		}
		return nil
	},
}

var updateMu sync.Mutex // one check at a time

// semver is a version as numbers, plus a pre-release label ("rc.1") if any.
type semver struct {
	n   [3]int
	pre string
}

var semverRE = regexp.MustCompile(`^v?(\d{1,6})\.(\d{1,6})\.(\d{1,6})(?:-([0-9A-Za-z.-]{1,40}))?$`)

// gitDescribe is the part `git describe` adds after a tag: commits since it
// and their hash, and -dirty. A build from there is still that release.
var gitDescribe = regexp.MustCompile(`(-\d+-g[0-9a-f]{4,40})?(-dirty)?$`)

func parseVersion(s string) (semver, bool) {
	s = gitDescribe.ReplaceAllString(strings.TrimSpace(s), "")
	m := semverRE.FindStringSubmatch(s)
	if m == nil {
		return semver{}, false
	}
	var v semver
	for i := range v.n {
		v.n[i], _ = strconv.Atoi(m[i+1])
	}
	v.pre = m[4]
	return v, true
}

// newer: a is a later release than b, as semver orders them. 1.0.0 is
// later than 1.0.0-rc.10, which is later than 1.0.0-rc.9.
func (a semver) newer(b semver) bool {
	for i := range a.n {
		if a.n[i] != b.n[i] {
			return a.n[i] > b.n[i]
		}
	}
	if a.pre == b.pre {
		return false
	}
	if a.pre == "" || b.pre == "" {
		return a.pre == ""
	}
	ap, bp := strings.Split(a.pre, "."), strings.Split(b.pre, ".")
	for i := 0; i < len(ap) && i < len(bp); i++ {
		if ap[i] == bp[i] {
			continue
		}
		ai, aerr := strconv.Atoi(ap[i])
		bi, berr := strconv.Atoi(bp[i])
		switch {
		case aerr == nil && berr == nil:
			return ai > bi
		case aerr == nil: // numbers come before words
			return false
		case berr == nil:
			return true
		}
		return ap[i] > bp[i]
	}
	return len(ap) > len(bp)
}

// currentVersion: this build's version, or the source tree's when the
// build doesn't know it. ok is false when there's nothing to compare.
func currentVersion() (semver, string, bool) {
	if v, ok := parseVersion(version); ok {
		return v, version, true
	}
	if version == "dev" {
		v, ok := parseVersion(sourceVersion)
		return v, "v" + sourceVersion, ok
	}
	return semver{}, version, false // a hash from git describe with no tag
}

func getSetting(db *sql.DB, key string) string {
	var v string
	db.QueryRow(`SELECT value FROM settings WHERE key=?`, key).Scan(&v)
	return v
}

func setSetting(db *sql.DB, key, value string) error {
	_, err := db.Exec(`INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

// updateChoice: "on", "off" or "ask", and whether UPDATE_CHECK decided it.
func updateChoice(db *sql.DB) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("UPDATE_CHECK"))) {
	case "1", "true", "yes", "on":
		return "on", true
	case "0", "false", "no", "off":
		return "off", true
	}
	if _, _, ok := currentVersion(); !ok {
		return "off", true // nothing to compare with: never ask
	}
	switch getSetting(db, "update_check") {
	case "on":
		return "on", false
	case "off":
		return "off", false
	}
	if readOnly {
		return "off", false // nobody can answer: don't ask, don't check
	}
	return "ask", false
}

type updateStatus struct {
	State     string `json:"state"`           // "ask", "on" or "off"
	Fixed     bool   `json:"fixed,omitempty"` // set by UPDATE_CHECK (or a build with no version): the page can't change it
	Current   string `json:"current"`
	Latest    string `json:"latest,omitempty"`
	URL       string `json:"url,omitempty"` // the release's page on GitHub
	Newer     bool   `json:"newer"`
	CheckedAt string `json:"checked_at,omitempty"` // RFC 3339
	Failed    bool   `json:"failed,omitempty"`     // the last check got no answer
	Recent    bool   `json:"recent,omitempty"`     // "Check now" came within a minute of the last check, so it didn't ask again
	Docker    bool   `json:"docker,omitempty"`     // update with git pull + docker compose, not a download
}

func readUpdateStatus(db *sql.DB) updateStatus {
	state, fixed := updateChoice(db)
	cur, curText, _ := currentVersion()
	s := updateStatus{State: state, Fixed: fixed, Current: curText, Docker: runMode == "docker"}
	if state != "on" {
		return s // an earlier answer isn't news once checks are off
	}
	s.CheckedAt = getSetting(db, "update_checked")
	s.Failed = getSetting(db, "update_failed") == "1"
	if tag := getSetting(db, "update_latest"); tag != "" {
		if v, ok := parseVersion(tag); ok {
			s.Latest, s.URL, s.Newer = tag, updatePage+tag, v.newer(cur)
		}
	}
	return s
}

// fetchLatest asks GitHub for the latest release's tag. Pre-releases and
// drafts are never "latest" there.
func fetchLatest(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, updateAPI, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "ShuffLLM") // GitHub requires one; no version, no ID
	res, err := updateClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub answered %s", res.Status)
	}
	var rel struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&rel); err != nil {
		return "", err
	}
	if _, ok := parseVersion(rel.Tag); !ok || len(rel.Tag) > 64 || rel.Draft || rel.Prerelease {
		return "", fmt.Errorf("not a release version: %.64q", rel.Tag)
	}
	return rel.Tag, nil
}

// checkForUpdate asks GitHub now, if checks are on, and keeps the answer.
// A failed check keeps the last answer and tries again in a day.
func checkForUpdate(db *sql.DB) {
	updateMu.Lock()
	defer updateMu.Unlock()
	if state, _ := updateChoice(db); state != "on" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	tag, err := fetchLatest(ctx)
	setSetting(db, "update_checked", time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		setSetting(db, "update_failed", "1")
		log.Printf("update check: %v", err)
		return
	}
	setSetting(db, "update_failed", "0")
	setSetting(db, "update_latest", tag)
	latest, _ := parseVersion(tag)
	if cur, _, _ := currentVersion(); latest.newer(cur) {
		log.Printf("ShuffLLM %s is out: %s%s", tag, updatePage, tag)
	}
}

// updateDue: checks are on and the last one is a day old (or never ran).
func updateDue(db *sql.DB) bool {
	if state, _ := updateChoice(db); state != "on" {
		return false
	}
	t, err := time.Parse(time.RFC3339, getSetting(db, "update_checked"))
	return err != nil || time.Since(t) >= updateEvery || t.After(time.Now().Add(time.Hour))
}

// watchForUpdates checks once a day while the app runs. The app is often
// started and quit many times a day, so the day is counted from the last
// check, which is kept in the database, not from this start.
func watchForUpdates(db *sql.DB) {
	time.Sleep(30 * time.Second) // let the deck load first
	for {
		if updateDue(db) {
			checkForUpdate(db)
		}
		time.Sleep(time.Hour)
	}
}

// handleUpdate: GET the state; POST {"check": true|false} answers the
// question (or changes it in About) and, with a yes, checks right away;
// POST {"now": true} checks again (at most once a minute).
func handleUpdate(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		writeJSON(w, http.StatusOK, readUpdateStatus(db))
	case http.MethodPost:
		var req struct {
			Check *bool `json:"check"`
			Now   bool  `json:"now"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<10)).Decode(&req); err != nil || (req.Check == nil && !req.Now) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": `send {"check": true} or {"check": false}`})
			return
		}
		if _, fixed := updateChoice(db); fixed && req.Check != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "set by UPDATE_CHECK", "setting": "UPDATE_CHECK"})
			return
		}
		if req.Check != nil {
			choice := map[bool]string{true: "on", false: "off"}[*req.Check]
			if err := setSetting(db, "update_check", choice); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			audit(r, "update-check", map[string]any{"choice": choice})
		}
		on, recent := req.Check != nil && *req.Check, false
		if req.Now {
			t, err := time.Parse(time.RFC3339, getSetting(db, "update_checked"))
			on = err != nil || time.Since(t) >= time.Minute
			recent = !on
		}
		if on {
			checkForUpdate(db)
		}
		s := readUpdateStatus(db)
		s.Recent = recent && s.State == "on"
		writeJSON(w, http.StatusOK, s)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET or POST"})
	}
}
