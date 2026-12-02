package main

// Grading: stars, tiers (S A B C D E F), or both. Both turn into the same
// grade points, 0 to 50, which is what stars always gave the score (10 a
// star). Keeping a card still adds 50, so every score stays 0–100 and a deck
// graded only in stars scores exactly as before.
//
//	tier points = step × 50 ÷ 7   (F = 1 … S = 7)
//	both set    = blend% of the tier's points + the rest from the stars
//
// 0 stars means "not rated yet", so F is worth 7 points: an F card still
// ranks above one nobody has graded. The page (share-draw.js grade()) and
// the Home Assistant card use the same rules.

import (
	"database/sql"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

var Tiers = []string{"S", "A", "B", "C", "D", "E", "F"}

// Grading is the deck's setting, shared by every device and the HA card.
type Grading struct {
	Mode      string                       `json:"grading"`    // stars, tiers, both
	Blend     int                          `json:"blend"`      // 0–100: how much a tier counts when a card has both
	RowColors map[string]map[string]string `json:"row_colors"` // the Tiers view's own row colours: {"tiers": {"S": "#e64980"}, "stars": {"5": …}}
}

func defaultGrading() Grading {
	return Grading{Mode: "stars", Blend: 50, RowColors: map[string]map[string]string{}}
}

// tierStep: S = 7 … F = 1, 0 for none.
func tierStep(t string) int {
	for i, x := range Tiers {
		if x == t {
			return 7 - i
		}
	}
	return 0
}

// cleanTier keeps a tier letter, or "" for none.
func cleanTier(t string) string {
	t = strings.ToUpper(strings.TrimSpace(t))
	if tierStep(t) > 0 {
		return t
	}
	return ""
}

// nullTier: a request's tier for SQL (NULL for none or a bad letter).
func nullTier(t *string) interface{} {
	if t == nil {
		return nil
	}
	if c := cleanTier(*t); c != "" {
		return c
	}
	return nil
}

// derefTier: the tier after an edit (nil leaves it as it was).
func derefTier(t *string, before string) string {
	if t == nil {
		return before
	}
	return cleanTier(*t)
}

func tierPoints(t string) float64 { return float64(tierStep(t)) * 50 / 7 }

// gradePoints: the 0–50 part of the score, by the deck's grading.
func gradePoints(rating int, tier string, g Grading) float64 {
	stars := float64(rating * 10)
	switch g.Mode {
	case "tiers":
		return tierPoints(tier)
	case "both":
		hasT, hasS := tierStep(tier) > 0, rating > 0
		switch {
		case hasT && hasS:
			w := float64(g.Blend) / 100
			return w*tierPoints(tier) + (1-w)*stars
		case hasT:
			return tierPoints(tier)
		}
	}
	return stars
}

// scoreOf matches the page's (share-draw.js): the grade points, plus 50 for a keep.
func scoreOf(approved *bool, rating int, tier string, g Grading) int {
	s := gradePoints(rating, tier, g)
	if approved != nil && *approved {
		s += 50
	}
	return int(math.Round(s))
}

// ladderCmp orders two cards of a tie by their place in a Tiers row: a card
// placed by hand (ladder_pos > 0) comes before one that wasn't.
func ladderCmp(a, b int) int {
	switch {
	case a == b:
		return 0
	case a == 0:
		return 1
	case b == 0:
		return -1
	case a < b:
		return -1
	}
	return 1
}

// ── Settings ──

func migrateSettings(db *sql.DB) {
	db.Exec(`CREATE TABLE IF NOT EXISTS settings (key TEXT PRIMARY KEY, value TEXT NOT NULL DEFAULT '')`)
}

func loadGrading(db *sql.DB) Grading {
	g := defaultGrading()
	rows, err := db.Query(`SELECT key, value FROM settings WHERE key IN ('grading','blend','row_colors')`)
	if err != nil {
		return g
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if rows.Scan(&k, &v) != nil {
			continue
		}
		switch k {
		case "grading":
			if v == "tiers" || v == "both" || v == "stars" {
				g.Mode = v
			}
		case "blend":
			if n, err := strconv.Atoi(v); err == nil && n >= 0 && n <= 100 {
				g.Blend = n
			}
		case "row_colors":
			var rc map[string]map[string]string
			if json.Unmarshal([]byte(v), &rc) == nil {
				g.RowColors = cleanRowColors(rc)
			}
		}
	}
	return g
}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// cleanRowColors keeps only known rows and #rrggbb colours.
func cleanRowColors(in map[string]map[string]string) map[string]map[string]string {
	out := map[string]map[string]string{}
	rows := map[string][]string{"tiers": Tiers, "stars": {"5", "4", "3", "2", "1"}}
	for set, names := range rows {
		for _, r := range names {
			if c := in[set][r]; hexColor.MatchString(c) {
				if out[set] == nil {
					out[set] = map[string]string{}
				}
				out[set][r] = strings.ToLower(c)
			}
		}
	}
	return out
}

// GET /api/settings: the grading. PUT: change any of its fields (others stay).
func handleSettings(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		writeJSON(w, 200, loadGrading(db))
	case http.MethodPut:
		var req struct {
			Mode      *string                      `json:"grading"`
			Blend     *int                         `json:"blend"`
			RowColors map[string]map[string]string `json:"row_colors"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid JSON"})
			return
		}
		set := func(k, v string) {
			db.Exec(`INSERT INTO settings(key, value) VALUES(?, ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, k, v)
		}
		if req.Mode != nil {
			if *req.Mode != "stars" && *req.Mode != "tiers" && *req.Mode != "both" {
				writeJSON(w, 400, map[string]string{"error": "grading must be stars, tiers or both"})
				return
			}
			set("grading", *req.Mode)
		}
		if req.Blend != nil {
			if *req.Blend < 0 || *req.Blend > 100 {
				writeJSON(w, 400, map[string]string{"error": "blend must be 0–100"})
				return
			}
			set("blend", strconv.Itoa(*req.Blend))
		}
		if req.RowColors != nil {
			b, _ := json.Marshal(cleanRowColors(req.RowColors))
			set("row_colors", string(b))
		}
		writeJSON(w, 200, loadGrading(db))
	default:
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
	}
}

// POST /api/ladder {"order": [ids]}: one row of the Tiers view, in its new
// order, left to right. Only the order is stored here; a card's tier or
// stars change through PUT /api/models/ID like any other edit.
func handleLadder(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
		return
	}
	var req struct {
		Order []int64 `json:"order"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil || len(req.Order) > 10000 {
		writeJSON(w, 400, map[string]string{"error": "invalid order"})
		return
	}
	tx, err := db.Begin()
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	for i, id := range req.Order {
		if _, err := tx.Exec(`UPDATE models SET ladder_pos=? WHERE id=?`, i+1, id); err != nil {
			tx.Rollback()
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
	}
	if err := tx.Commit(); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}
