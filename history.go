package main

// Each card's battle record: when it was added, kept, dropped, cleared,
// re-rated, deleted. Written by the server whenever a card changes, so every
// way of changing a card (swipes, the edit sheet, Import) is recorded the
// same way. The Stats view and the back of each card read it.

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type HistoryEntry struct {
	ID      int64     `json:"id"`
	ModelID int64     `json:"model_id"`
	Name    string    `json:"name"`
	Kind    string    `json:"kind"`   // added, kept, dropped, cleared, rated, tiered, deleted
	Detail  string    `json:"detail"` // rated: "3>5"; tiered: "B>A" (an empty side: no tier); added: "import" for Import; kept/dropped: "first" when backfilled
	At      time.Time `json:"at"`
}

// migrateHistory creates the table. On the first run with it, cards that
// already exist get a starting record from what they carry: added at their
// creation time, and their current verdict at their last change.
func migrateHistory(db *sql.DB) {
	var have int
	db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='history'`).Scan(&have)
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS history (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		model_id INTEGER NOT NULL,
		name TEXT NOT NULL DEFAULT '',
		kind TEXT NOT NULL,
		detail TEXT NOT NULL DEFAULT '',
		at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`); err != nil {
		log.Println("history table:", err)
		return
	}
	db.Exec(`CREATE INDEX IF NOT EXISTS history_model ON history(model_id)`)
	if have > 0 {
		return
	}
	db.Exec(`INSERT INTO history(model_id, name, kind, detail, at) SELECT id, name, 'added', '', created_at FROM models`)
	db.Exec(`INSERT INTO history(model_id, name, kind, detail, at)
		SELECT id, name, CASE approved WHEN 1 THEN 'kept' ELSE 'dropped' END, 'first', updated_at FROM models WHERE approved IS NOT NULL`)
}

func logHistory(db *sql.DB, id int64, name, kind, detail string) {
	if _, err := db.Exec(`INSERT INTO history(model_id, name, kind, detail) VALUES(?, ?, ?, ?)`, id, name, kind, detail); err != nil {
		log.Println("history:", err)
	}
}

// verdictKind names a change of verdict, or "" if it didn't change.
func verdictKind(before, after *bool) string {
	switch {
	case after == nil && before == nil:
		return ""
	case after == nil:
		return "cleared"
	case before != nil && *before == *after:
		return ""
	case *after:
		return "kept"
	default:
		return "dropped"
	}
}

// logChanges records what an edit changed: the verdict, the rating and the tier.
// Changes made within a minute of the last one fold into it: an undo (or a
// swipe straight back) cancels the entry it reverses, and a few star clicks
// in a row become one "rated" entry. The record shows changes of mind, not slips.
func logChanges(db *sql.DB, id int64, name string, beforeApproved *bool, beforeRating int, beforeTier string, afterApproved *bool, afterRating int, afterTier string) {
	if k := verdictKind(beforeApproved, afterApproved); k != "" && !foldVerdict(db, id, afterApproved) {
		logHistory(db, id, name, k, "")
	}
	if beforeRating != afterRating && !foldRating(db, id, afterRating) {
		logHistory(db, id, name, "rated", fmt.Sprintf("%d>%d", beforeRating, afterRating))
	}
	if beforeTier != afterTier && !foldTier(db, id, afterTier) {
		logHistory(db, id, name, "tiered", beforeTier+">"+afterTier)
	}
}

// foldTier: a re-grade under a minute after the last one updates it, like foldRating.
func foldTier(db *sql.DB, id int64, after string) bool {
	var hid int64
	var detail string
	err := db.QueryRow(`SELECT id, detail FROM history WHERE model_id=? AND id=(SELECT MAX(id) FROM history WHERE model_id=?)
		AND kind='tiered' AND at >= datetime('now', ?)`, id, id, foldWindow).Scan(&hid, &detail)
	if err != nil {
		return false
	}
	from, _, ok := strings.Cut(detail, ">")
	if !ok {
		return false
	}
	if from == after {
		db.Exec(`DELETE FROM history WHERE id=?`, hid)
	} else {
		db.Exec(`UPDATE history SET detail=?, at=CURRENT_TIMESTAMP WHERE id=?`, from+">"+after, hid)
	}
	return true
}

const foldWindow = "-60 seconds"

// foldVerdict: if the card's last verdict change was under a minute ago and
// this one puts the verdict back to what it was before it, drop that entry.
func foldVerdict(db *sql.DB, id int64, after *bool) bool {
	rows, err := db.Query(`SELECT id, kind, at >= datetime('now', ?) FROM history
		WHERE model_id=? AND kind IN ('added','kept','dropped','cleared') ORDER BY id DESC LIMIT 2`, foldWindow, id)
	if err != nil {
		return false
	}
	type entry struct {
		id     int64
		kind   string
		recent bool
	}
	var es []entry
	for rows.Next() {
		var e entry
		rows.Scan(&e.id, &e.kind, &e.recent)
		es = append(es, e)
	}
	rows.Close()
	if len(es) < 2 || !es[0].recent || es[0].kind == "added" {
		return false
	}
	var prior *bool // the verdict before the last change
	switch es[1].kind {
	case "kept":
		v := true
		prior = &v
	case "dropped":
		v := false
		prior = &v
	}
	if (prior == nil) != (after == nil) || (prior != nil && *prior != *after) {
		return false
	}
	db.Exec(`DELETE FROM history WHERE id=?`, es[0].id)
	return true
}

// foldRating: a re-rating under a minute after the last one updates it.
func foldRating(db *sql.DB, id int64, after int) bool {
	var hid int64
	var detail string
	err := db.QueryRow(`SELECT id, detail FROM history WHERE model_id=? AND id=(SELECT MAX(id) FROM history WHERE model_id=?)
		AND kind='rated' AND at >= datetime('now', ?)`, id, id, foldWindow).Scan(&hid, &detail)
	if err != nil {
		return false
	}
	var from, to int
	if _, err := fmt.Sscanf(detail, "%d>%d", &from, &to); err != nil {
		return false
	}
	if from == after {
		db.Exec(`DELETE FROM history WHERE id=?`, hid)
	} else {
		db.Exec(`UPDATE history SET detail=?, at=CURRENT_TIMESTAMP WHERE id=?`, fmt.Sprintf("%d>%d", from, after), hid)
	}
	return true
}

// relinkHistory moves a deleted card's record to the card that undo
// re-created. An undo isn't a change of mind, so its "deleted" entry goes.
func relinkHistory(db *sql.DB, oldID, newID int64) {
	if oldID <= 0 {
		return
	}
	db.Exec(`DELETE FROM history WHERE id = (SELECT id FROM history WHERE model_id=? ORDER BY id DESC LIMIT 1) AND kind='deleted'`, oldID)
	db.Exec(`UPDATE history SET model_id=? WHERE model_id=?`, newID, oldID)
}

// GET /api/history            every entry, oldest first (for Stats)
// GET /api/history?model=ID   one card's record
func handleHistory(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			writeJSON(w, 405, map[string]string{"error": "method not allowed"})
			return
		}
		q, args := `SELECT id, model_id, name, kind, detail, at FROM history`, []interface{}{}
		if s := r.URL.Query().Get("model"); s != "" {
			id, err := strconv.ParseInt(s, 10, 64)
			if err != nil {
				writeJSON(w, 400, map[string]string{"error": "bad model id"})
				return
			}
			q += ` WHERE model_id=?`
			args = append(args, id)
		}
		rows, err := db.Query(q+` ORDER BY at, id LIMIT 50000`, args...)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		defer rows.Close()
		out := []HistoryEntry{}
		for rows.Next() {
			var e HistoryEntry
			if err := rows.Scan(&e.ID, &e.ModelID, &e.Name, &e.Kind, &e.Detail, &e.At); err == nil {
				out = append(out, e)
			}
		}
		writeJSON(w, 200, out)
	}
}
