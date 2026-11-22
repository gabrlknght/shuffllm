package main

// Capabilities shown as icons on cards: vision, thinking, coding, reasoning.
// Stored as a comma-separated list in models.caps. Import fills them from
// what it detects; you can change them in the card's edit form.

import (
	"database/sql"
	"log"
	"regexp"
	"strings"
)

var capOrder = []string{"vision", "thinking", "coding", "reasoning"}

// cleanCaps keeps known capabilities, once each, in a fixed order.
func cleanCaps(in []string) []string {
	have := map[string]bool{}
	for _, c := range in {
		have[strings.ToLower(strings.TrimSpace(c))] = true
	}
	out := []string{}
	for _, c := range capOrder {
		if have[c] {
			out = append(out, c)
		}
	}
	return out
}

func joinCaps(in []string) string { return strings.Join(cleanCaps(in), ",") }

func splitCaps(s string) []string {
	if s == "" {
		return []string{}
	}
	return cleanCaps(strings.Split(s, ","))
}

var (
	visionNote = regexp.MustCompile(`(?i)(^|[^a-z])vision([^a-z]|$)`)
	thinkName  = regexp.MustCompile(`(?i)think|(^|[^a-z0-9])r1([^a-z0-9]|$)|qwq`)
)

// detectCaps guesses capabilities from what Import knows: importers write
// "vision" into the notes when a model has a vision projector; names and the
// guessed category hint at the rest. Conservative on purpose.
func detectCaps(name, category, notes string) []string {
	var caps []string
	if visionNote.MatchString(notes) {
		caps = append(caps, "vision")
	}
	if thinkName.MatchString(name) {
		caps = append(caps, "thinking", "reasoning")
	}
	switch category {
	case "coder":
		caps = append(caps, "coding")
	case "reasoning":
		caps = append(caps, "reasoning")
	}
	return cleanCaps(caps)
}

// backfillCaps fills caps once for cards made before capabilities existed
// (caps IS NULL). Cards edited afterwards keep whatever was chosen.
func backfillCaps(db *sql.DB) {
	rows, err := db.Query(`SELECT id, name, COALESCE(category,''), COALESCE(notes,'') FROM models WHERE caps IS NULL`)
	if err != nil {
		return
	}
	type row struct {
		id                    int64
		name, category, notes string
	}
	var todo []row
	for rows.Next() {
		var r row
		if rows.Scan(&r.id, &r.name, &r.category, &r.notes) == nil {
			todo = append(todo, r)
		}
	}
	rows.Close()
	for _, r := range todo {
		if _, err := db.Exec(`UPDATE models SET caps=? WHERE id=?`, joinCaps(detectCaps(r.name, r.category, r.notes)), r.id); err != nil {
			log.Println("caps backfill:", err)
		}
	}
}
