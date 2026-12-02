package main

import (
	"reflect"
	"testing"
	"time"
)

func TestTrends(t *testing.T) {
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.Local)
	old, recent := now.AddDate(0, 0, -60), now.AddDate(0, 0, -10)
	var es []HistoryEntry
	at := func(id int64, name, kind, detail string, when time.Time) {
		es = append(es, HistoryEntry{ModelID: id, Name: name, Kind: kind, Detail: detail, At: when})
	}
	// 60 days ago: bravo 5★, charlie 4★, alpha 3★, delta 2★, foxtrot 1★ kept; golf dropped
	for _, c := range []struct {
		id     int64
		name   string
		rating string
	}{{1, "alpha", ""}, {2, "bravo", "0>5"}, {3, "charlie", "0>4"}, {4, "delta", "0>2"}, {5, "foxtrot", "0>1"}} {
		at(c.id, c.name, "added", "", old)
		at(c.id, c.name, "kept", "", old)
		if c.rating != "" {
			at(c.id, c.name, "rated", c.rating, old)
		}
	}
	at(7, "golf", "added", "", old)
	at(7, "golf", "dropped", "", old)
	// The last 30 days: delta re-rated 2★ → 5★, "new" added and kept at 5★,
	// foxtrot dropped, golf kept, dropped and kept again
	at(4, "delta", "rated", "2>5", recent)
	at(6, "new", "added", "", recent)
	at(6, "new", "kept", "", recent.Add(time.Minute))
	at(6, "new", "rated", "0>5", recent.Add(2*time.Minute))
	at(5, "foxtrot", "dropped", "", recent)
	for i, k := range []string{"kept", "dropped", "kept"} {
		at(7, "golf", k, "", recent.Add(time.Duration(i)*time.Hour))
	}
	yes, no := true, false
	models := []ScoreModel{
		{ID: 2, Name: "bravo", Rating: 5, Approved: &yes, Place: 1},
		{ID: 4, Name: "delta", Rating: 5, Approved: &yes, Place: 2},
		{ID: 6, Name: "new", Rating: 5, Approved: &yes, Place: 3},
		{ID: 3, Name: "charlie", Rating: 4, Approved: &yes, Place: 4},
		{ID: 1, Name: "alpha", Rating: 3, Approved: &yes, Place: 5},
		{ID: 7, Name: "golf", Rating: 0, Approved: &yes, Place: 6},
		{ID: 5, Name: "foxtrot", Rating: 1, Approved: &no, Place: 1},
	}
	tr := buildTrends(models, es, now, defaultGrading())
	d := recent.Format("2006-01-02")
	want := []TrendItem{
		{Kind: "held", ID: 2, Name: "bravo", To: 1},
		{Kind: "new", ID: 6, Name: "new", To: 3, Date: d},
		{Kind: "up", ID: 4, Name: "delta", From: 4, To: 2, Why: "rated", Detail: "2>5", Date: d},
		{Kind: "entered", ID: 7, Name: "golf", To: 6, Why: "kept", Date: d},
		{Kind: "down", ID: 3, Name: "charlie", From: 2, To: 4, Why: "passed"},
		{Kind: "down", ID: 1, Name: "alpha", From: 3, To: 5, Why: "passed"},
		{Kind: "dropped", ID: 5, Name: "foxtrot", From: 5, Date: d},
		{Kind: "mind", ID: 7, Name: "golf", Flips: 3},
	}
	if !reflect.DeepEqual(tr.Items, want) {
		t.Errorf("items:\n got %+v\nwant %+v", tr.Items, want)
	}
	if tr.Added != 1 || tr.Kept != 3 || tr.Dropped != 2 || tr.Rated != 2 {
		t.Errorf("counts: %+v", tr)
	}
	if !reflect.DeepEqual(tr.KeptIDs, []int64{6, 7}) || tr.Since != now.AddDate(0, 0, -30).Format("2006-01-02") || tr.Last != d {
		t.Errorf("kept %v since %s last %s", tr.KeptIDs, tr.Since, tr.Last)
	}

	// A quiet month: nothing in the window, the #1 held
	quiet := buildTrends(models[:1], es[2:5], now, defaultGrading()) // bravo's entries only
	if len(quiet.Items) != 1 || quiet.Items[0].Kind != "held" || quiet.Added+quiet.Kept+quiet.Dropped+quiet.Rated != 0 {
		t.Errorf("quiet: %+v", quiet)
	}
}
