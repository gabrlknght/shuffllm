package main

// Read-only access for other programs, such as the Home Assistant
// integration. They get the scoreboard and a "deck changed" event stream,
// and nothing else: no edits, no imports, no deletes, no access key.
//
// The token is made in the app (Share → Home Assistant) and shown once.
// Only its SHA-256 is kept, in <data dir>/integration-token.json (owner
// only). Making a new one replaces the old; revoking removes it. Programs
// send it as "Authorization: Bearer <token>".
//
// With sign-in off (ACCESS_KEY=off), or from this machine, the scoreboard
// needs no token, the same as the rest of the app.

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const tokenPrefix = "ldb_ro_"

var (
	tokenMu   sync.Mutex
	tokenFile string // "" until setupIntegration
	tokenInfo integrationToken
)

type integrationToken struct {
	Hash     string    `json:"hash"` // hex SHA-256 of the token; "" = none
	Created  time.Time `json:"created"`
	LastUsed time.Time `json:"-"` // in memory only
	LastFrom string    `json:"-"`
}

func setupIntegration(dataDir string) {
	tokenMu.Lock()
	defer tokenMu.Unlock()
	tokenFile = filepath.Join(dataDir, "integration-token.json")
	tokenInfo = integrationToken{}
	if b, err := os.ReadFile(tokenFile); err == nil {
		if err := json.Unmarshal(b, &tokenInfo); err != nil {
			log.Printf("integration token: couldn't read %s (%v), ignoring it", tokenFile, err)
			tokenInfo = integrationToken{}
		}
	}
}

func hashToken(tok string) string {
	// The old name stays in the salt: changing it would unpair Home Assistant.
	sum := sha256.Sum256([]byte("llm-deckbuilder integration:" + tok))
	return hex.EncodeToString(sum[:])
}

// newToken: the prefix plus 32 characters (160 bits) without look-alikes.
func newToken() string {
	const alphabet = "abcdefghjkmnpqrstuvwxyz23456789"
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		log.Fatal(err)
	}
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return tokenPrefix + string(b)
}

func saveTokenLocked() error {
	if tokenInfo.Hash == "" {
		err := os.Remove(tokenFile)
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	b, _ := json.Marshal(tokenInfo)
	return os.WriteFile(tokenFile, append(b, '\n'), 0600)
}

// bearer returns the token a request carries, or "".
func bearer(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if len(h) > 7 && strings.EqualFold(h[:7], "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

// fromIntegration: the request says it's a program using a token (whether
// or not the token is right). Such connections never count as open pages.
func fromIntegration(r *http.Request) bool { return bearer(r) != "" }

// tokenOK checks the request's token and notes when it was last used.
func tokenOK(r *http.Request) bool {
	tok := bearer(r)
	if tok == "" {
		return false
	}
	tokenMu.Lock()
	defer tokenMu.Unlock()
	if tokenInfo.Hash == "" || subtle.ConstantTimeCompare([]byte(hashToken(tok)), []byte(tokenInfo.Hash)) != 1 {
		return false
	}
	tokenInfo.LastUsed = time.Now()
	tokenInfo.LastFrom = clientAddr(r)
	return true
}

// The only things a token opens.
func integrationPath(r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	switch r.URL.Path {
	case "/api/scoreboard", "/api/events", "/api/version":
		return true
	}
	return false
}

// handleIntegration: GET says whether a token exists and when it was last
// used; POST makes a new one (shown once, replaces the old); DELETE revokes.
func handleIntegration(w http.ResponseWriter, r *http.Request) {
	tokenMu.Lock()
	defer tokenMu.Unlock()
	switch r.Method {
	case http.MethodGet:
		resp := map[string]interface{}{"token": tokenInfo.Hash != "", "signin": accessKey != ""}
		if tokenInfo.Hash != "" {
			resp["created"] = tokenInfo.Created
		}
		if !tokenInfo.LastUsed.IsZero() {
			resp["last_used"] = tokenInfo.LastUsed
			resp["last_from"] = tokenInfo.LastFrom
		}
		writeJSON(w, 200, resp)
	case http.MethodPost:
		tok := newToken()
		old := tokenInfo
		tokenInfo = integrationToken{Hash: hashToken(tok), Created: time.Now().UTC().Truncate(time.Second)}
		if err := saveTokenLocked(); err != nil {
			tokenInfo = old
			writeJSON(w, 500, map[string]string{"error": "couldn't save the token: " + err.Error()})
			return
		}
		audit(r, "ha-token-made", nil)
		writeJSON(w, 200, map[string]interface{}{"token": tok, "created": tokenInfo.Created})
	case http.MethodDelete:
		old := tokenInfo
		tokenInfo = integrationToken{}
		if err := saveTokenLocked(); err != nil {
			tokenInfo = old
			writeJSON(w, 500, map[string]string{"error": "couldn't remove the token: " + err.Error()})
			return
		}
		audit(r, "ha-token-revoked", nil)
		w.WriteHeader(http.StatusNoContent)
	default:
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
	}
}

// ── Scoreboard ──

type ScoreModel struct {
	ID       int64    `json:"id"`
	Name     string   `json:"name"`
	Provider string   `json:"provider"`
	Quant    string   `json:"quant"`
	SizeGB   float64  `json:"size_gb"`
	Rating   int      `json:"rating"`
	Approved *bool    `json:"approved"`
	Notes    string   `json:"notes"`
	Category string   `json:"category"`
	Emoji    string   `json:"emoji"`
	Caps     []string `json:"caps"`
	Maker    string   `json:"maker"`
	Art      string   `json:"art"`
	Score    int      `json:"score"`
	Place    int      `json:"place,omitempty"` // 1 = best kept or worst dropped; 0 = not reviewed
	// For the Frontier look: the card's reach as set, and whether Import
	// made it (never where from), so the card applies the app's own rule
	Reach    string `json:"reach,omitempty"`
	Imported bool   `json:"imported,omitempty"`
	// The Tiers view: the card's tier (S–F, "" for none) and its place in its row
	Tier      string `json:"tier,omitempty"`
	LadderPos int    `json:"ladder_pos,omitempty"`
}

type Scoreboard struct {
	App      string       `json:"app"`
	Version  string       `json:"version"`
	Revision string       `json:"revision"` // changes whenever anything below does
	Stats    ScoreStats   `json:"stats"`
	Grading  Grading      `json:"grading"` // stars, tiers or both, and the Tiers view's row colours (grading.go)
	Models   []ScoreModel `json:"models"`
	History  ScoreHistory `json:"history"`
}

// ScoreHistory is what the Stats view draws from the battle record, summed
// up small enough for a Home Assistant attribute.
type ScoreHistory struct {
	Days   []HistoryDay   `json:"days"`   // the last 12 weeks' adds, keeps and drops by day (this machine's dates), oldest first
	First  string         `json:"first"`  // the day of the first entry, "" if none
	Flips  int            `json:"flips"`  // changes of mind (kept → dropped or back) across the deck
	Mind   []HistoryMind  `json:"mind"`   // the cards changed most, up to 6
	Recent []HistoryEntry `json:"recent"` // newest first, up to 8
	Trends Trends         `json:"trends"` // the last 30 days, summed up (trends.go)
}

type HistoryDay struct {
	Date    string `json:"date"` // YYYY-MM-DD
	Added   int    `json:"added"`
	Kept    int    `json:"kept"`
	Dropped int    `json:"dropped"`
}

type HistoryMind struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Flips   int    `json:"flips"`
	Kept    int    `json:"kept"`
	Dropped int    `json:"dropped"`
}

const (
	historyWeeks  = 12
	historyMind   = 6
	historyRecent = 8
)

// buildScoreHistory sums the history table the way the Stats view does
// (index.html: statsTime, statsMind, statsRecent, recordTally).
func buildScoreHistory(db *sql.DB, models []ScoreModel, now time.Time, g Grading) (ScoreHistory, error) {
	h := ScoreHistory{Days: []HistoryDay{}, Mind: []HistoryMind{}, Recent: []HistoryEntry{}}
	rows, err := db.Query(`SELECT id, model_id, name, kind, detail, at FROM history ORDER BY at, id`)
	if err != nil {
		return h, err
	}
	defer rows.Close()
	since := now.AddDate(0, 0, -7*(historyWeeks+1)).Format("2006-01-02")
	days := map[string]*HistoryDay{}
	type tally struct {
		HistoryMind
		last string
	}
	cards := map[int64]*tally{}
	var all []HistoryEntry
	for rows.Next() {
		var e HistoryEntry
		if err := rows.Scan(&e.ID, &e.ModelID, &e.Name, &e.Kind, &e.Detail, &e.At); err != nil {
			return h, err
		}
		all = append(all, e)
		day := e.At.Local().Format("2006-01-02")
		if h.First == "" {
			h.First = day
		}
		if e.Kind == "added" || e.Kind == "kept" || e.Kind == "dropped" {
			if day >= since {
				d := days[day]
				if d == nil {
					d = &HistoryDay{Date: day}
					days[day] = d
				}
				switch e.Kind {
				case "added":
					d.Added++
				case "kept":
					d.Kept++
				default:
					d.Dropped++
				}
			}
		}
		if e.Kind != "kept" && e.Kind != "dropped" {
			continue
		}
		c := cards[e.ModelID]
		if c == nil {
			c = &tally{HistoryMind: HistoryMind{ID: e.ModelID}}
			cards[e.ModelID] = c
		}
		c.Name = e.Name
		if e.Kind == "kept" {
			c.Kept++
		} else {
			c.Dropped++
		}
		if c.last != "" && c.last != e.Kind {
			c.Flips++
			h.Flips++
		}
		c.last = e.Kind
	}
	if err := rows.Err(); err != nil {
		return h, err
	}
	for _, d := range days {
		h.Days = append(h.Days, *d)
	}
	sort.Slice(h.Days, func(i, j int) bool { return h.Days[i].Date < h.Days[j].Date })
	for _, c := range cards {
		if c.Flips > 0 {
			h.Mind = append(h.Mind, c.HistoryMind)
		}
	}
	sort.Slice(h.Mind, func(i, j int) bool {
		a, b := h.Mind[i], h.Mind[j]
		if a.Flips != b.Flips {
			return a.Flips > b.Flips
		}
		if a.Kept+a.Dropped != b.Kept+b.Dropped {
			return a.Kept+a.Dropped > b.Kept+b.Dropped
		}
		return a.ID < b.ID
	})
	if len(h.Mind) > historyMind {
		h.Mind = h.Mind[:historyMind]
	}
	for i := len(all) - 1; i >= 0 && len(h.Recent) < historyRecent; i-- {
		h.Recent = append(h.Recent, all[i])
	}
	h.Trends = buildTrends(models, all, now, g)
	return h, nil
}

type ScoreStats struct {
	Total   int `json:"total"`
	Kept    int `json:"kept"`
	Dropped int `json:"dropped"`
	Left    int `json:"left"`
}

func buildScoreboard(db *sql.DB) (Scoreboard, error) {
	sb := Scoreboard{App: "shuffllm", Version: version, Models: []ScoreModel{}, Grading: loadGrading(db)}
	rows, err := db.Query("SELECT " + modelColumns + " FROM models")
	if err != nil {
		return sb, err
	}
	defer rows.Close()
	for rows.Next() {
		var m Model
		if err := rows.Scan(m.scanTargets()...); err != nil {
			return sb, err
		}
		sb.Models = append(sb.Models, ScoreModel{
			ID: m.ID, Name: m.Name, Provider: publicProvider(m.Provider), Quant: m.Quant, SizeGB: m.SizeGB,
			Rating: m.Rating, Approved: m.Approved, Notes: m.Notes, Category: m.Category,
			Emoji: m.Emoji, Caps: m.Caps, Maker: m.Maker, Art: m.Art, Score: scoreOf(m.Approved, m.Rating, m.Tier, sb.Grading),
			Reach: m.Reach, Imported: m.SeedKey != "" || m.ModelPath != "", Tier: m.Tier, LadderPos: m.LadderPos,
		})
	}
	if err := rows.Err(); err != nil {
		return sb, err
	}
	// Same order as the Ranks view: kept best first, dropped worst first,
	// ties by their order on the Tiers view, then by name. Unreviewed cards
	// follow, by name.
	group := func(m ScoreModel) int {
		switch {
		case m.Approved == nil:
			return 2
		case *m.Approved:
			return 0
		}
		return 1
	}
	sort.SliceStable(sb.Models, func(i, j int) bool {
		a, b := sb.Models[i], sb.Models[j]
		if ga, gb := group(a), group(b); ga != gb {
			return ga < gb
		}
		if a.Score != b.Score {
			if group(a) == 0 {
				return a.Score > b.Score
			}
			return a.Score < b.Score
		}
		if group(a) != 2 {
			if c := ladderCmp(a.LadderPos, b.LadderPos); c != 0 {
				return (c < 0) == (group(a) == 0) // kept: left of the row first; dropped: worst first
			}
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	})
	kept, dropped := 0, 0
	for i := range sb.Models {
		m := &sb.Models[i]
		switch group(*m) {
		case 0:
			kept++
			m.Place = kept
		case 1:
			dropped++
			m.Place = dropped
		}
	}
	sb.Stats = ScoreStats{Total: len(sb.Models), Kept: kept, Dropped: dropped, Left: len(sb.Models) - kept - dropped}
	if sb.History, err = buildScoreHistory(db, sb.Models, time.Now(), sb.Grading); err != nil {
		return sb, err
	}
	body, _ := json.Marshal(struct {
		S ScoreStats
		G Grading
		M []ScoreModel
		H ScoreHistory
	}{sb.Stats, sb.Grading, sb.Models, sb.History})
	sum := sha256.Sum256(body)
	sb.Revision = hex.EncodeToString(sum[:8])
	return sb, nil
}

func handleScoreboard(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			writeJSON(w, 405, map[string]string{"error": "method not allowed"})
			return
		}
		sb, err := buildScoreboard(db)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("ETag", `"`+sb.Revision+`"`)
		if r.Header.Get("If-None-Match") == `"`+sb.Revision+`"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		writeJSON(w, 200, sb)
	}
}

// ── "Deck changed" events ──
// After any change through the API, the scoreboard is rebuilt (once things
// go quiet for a moment) and, if it's different, every event stream gets
// "event: deck" with the new revision.

var (
	deckMu       sync.Mutex
	deckRevision string
	deckSubs     = map[chan string]struct{}{}
	deckTimer    *time.Timer
)

const deckSettle = 300 * time.Millisecond

func subscribeDeck() (chan string, string) {
	ch := make(chan string, 1)
	deckMu.Lock()
	deckSubs[ch] = struct{}{}
	rev := deckRevision
	deckMu.Unlock()
	return ch, rev
}

func unsubscribeDeck(ch chan string) {
	deckMu.Lock()
	delete(deckSubs, ch)
	deckMu.Unlock()
}

// refreshDeckRevision rebuilds the revision now and tells listeners if it
// changed.
func refreshDeckRevision(db *sql.DB) {
	sb, err := buildScoreboard(db)
	if err != nil {
		return
	}
	deckMu.Lock()
	defer deckMu.Unlock()
	if sb.Revision == deckRevision {
		return
	}
	first := deckRevision == ""
	deckRevision = sb.Revision
	if first {
		return
	}
	for ch := range deckSubs {
		select {
		case <-ch: // drop a revision nobody read yet: only the newest matters
		default:
		}
		ch <- sb.Revision
	}
}

// deckMayHaveChanged schedules a refresh, so a burst of changes (an import)
// sends one event.
func deckMayHaveChanged(db *sql.DB) {
	deckMu.Lock()
	defer deckMu.Unlock()
	if deckTimer != nil {
		deckTimer.Stop()
	}
	deckTimer = time.AfterFunc(deckSettle, func() { refreshDeckRevision(db) })
}

func writeDeckEvent(w http.ResponseWriter, rev string) {
	fmt.Fprintf(w, "event: deck\ndata: %s\n\n", rev)
}

// publicProvider drops the machine from a card's provider ("Ollama @ rig" →
// "Ollama"): Home Assistant shows the scoreboard on dashboards and in
// pictures, which needn't name the machines on your network.
func publicProvider(p string) string {
	if i := strings.Index(p, " @ "); i >= 0 {
		return p[:i]
	}
	return p
}
