package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGradePoints(t *testing.T) {
	stars, tiers := defaultGrading(), defaultGrading()
	tiers.Mode = "tiers"
	both := defaultGrading()
	both.Mode = "both"
	yes := true
	// Tiers: even steps of 50/7 from F to S; unrated stays 0, below F
	for tier, want := range map[string]int{"S": 100, "A": 93, "B": 86, "C": 79, "D": 71, "E": 64, "F": 57, "": 50} {
		if got := scoreOf(&yes, 0, tier, tiers); got != want {
			t.Errorf("tiers %q kept: %d, want %d", tier, got, want)
		}
	}
	// Stars mode ignores tiers: the old score exactly
	if got := scoreOf(&yes, 4, "S", stars); got != 90 {
		t.Errorf("stars mode 4★ with tier S: %d, want 90", got)
	}
	if got := scoreOf(nil, 3, "", stars); got != 30 {
		t.Errorf("stars mode 3★ unreviewed: %d, want 30", got)
	}
	// Tiers mode ignores stars
	if got := scoreOf(nil, 5, "", tiers); got != 0 {
		t.Errorf("tiers mode 5★ with no tier: %d, want 0", got)
	}
	// Both: whichever is set; when both are, blend% of the tier
	if got := scoreOf(nil, 0, "A", both); got != 43 {
		t.Errorf("both, tier A only: %d, want 43", got)
	}
	if got := scoreOf(nil, 2, "", both); got != 20 {
		t.Errorf("both, 2★ only: %d, want 20", got)
	}
	if got := scoreOf(nil, 2, "S", both); got != 35 { // (50 + 20) / 2
		t.Errorf("both 50:50, 2★ + S: %d, want 35", got)
	}
	both.Blend = 100
	if got := scoreOf(nil, 2, "S", both); got != 50 {
		t.Errorf("both 100%% tiers, 2★ + S: %d, want 50", got)
	}
	if cleanTier(" a ") != "A" || cleanTier("Z") != "" || cleanTier("SS") != "" {
		t.Error("cleanTier")
	}
}

func TestSettingsAPI(t *testing.T) {
	db := testDB(t)
	var g Grading
	json.Unmarshal(api(t, db, "GET", "/api/settings", "").Body.Bytes(), &g)
	if g.Mode != "stars" || g.Blend != 50 {
		t.Fatalf("defaults: %+v", g)
	}
	json.Unmarshal(api(t, db, "PUT", "/api/settings", `{"grading":"both","blend":70,"row_colors":{"tiers":{"S":"#E64980","Q":"#000000","A":"red"},"stars":{"5":"#15aabf"},"other":{"S":"#ffffff"}}}`).Body.Bytes(), &g)
	if g.Mode != "both" || g.Blend != 70 {
		t.Fatalf("after PUT: %+v", g)
	}
	if len(g.RowColors) != 2 || g.RowColors["tiers"]["S"] != "#e64980" || len(g.RowColors["tiers"]) != 1 || g.RowColors["stars"]["5"] != "#15aabf" {
		t.Fatalf("row colours not cleaned: %+v", g.RowColors)
	}
	// A PUT of one field leaves the others alone
	json.Unmarshal(api(t, db, "PUT", "/api/settings", `{"blend":20}`).Body.Bytes(), &g)
	if g.Mode != "both" || g.Blend != 20 || g.RowColors["tiers"]["S"] != "#e64980" {
		t.Fatalf("partial PUT: %+v", g)
	}
	for _, bad := range []string{`{"grading":"letters"}`, `{"blend":101}`, `{"blend":-1}`, `not json`} {
		r := httptest.NewRequest("PUT", "/api/settings", strings.NewReader(bad))
		w := httptest.NewRecorder()
		handleMiddleware(db).ServeHTTP(w, r)
		if w.Code != 400 {
			t.Errorf("%s: %d, want 400", bad, w.Code)
		}
	}
}

func TestTierEditsAndLadder(t *testing.T) {
	db := testDB(t)
	add := func(name string) Model {
		var m Model
		json.Unmarshal(api(t, db, "POST", "/api/models", `{"name":"`+name+`","approved":true}`).Body.Bytes(), &m)
		return m
	}
	a, b, c := add("alpha"), add("bravo"), add("charlie")
	put := func(m Model, body string) {
		db.Exec(`UPDATE history SET at=datetime(at, '-5 minutes')`)
		api(t, db, "PUT", fmt.Sprintf("/api/models/%d", m.ID), body)
	}
	put(a, `{"name":"alpha","approved":true,"tier":"b"}`)
	put(a, `{"name":"alpha","approved":true,"rating":3}`) // no "tier": it stays B
	var got Model
	json.Unmarshal(api(t, db, "GET", fmt.Sprintf("/api/models/%d", a.ID), "").Body.Bytes(), &got)
	if got.Tier != "B" || got.Rating != 3 {
		t.Fatalf("tier kept through an edit without it: %+v", got)
	}
	put(a, `{"name":"alpha","approved":true,"rating":3,"tier":"S"}`)
	put(a, `{"name":"alpha","approved":true,"rating":3,"tier":""}`)
	if k := kinds(t, db, a.ID); k != "added kept tiered(>B) rated(0>3) tiered(B>S) tiered(S>)" {
		t.Fatalf("record: %s", k)
	}
	// Quick re-grades fold into one entry, and going back cancels it
	api(t, db, "PUT", fmt.Sprintf("/api/models/%d", b.ID), `{"name":"bravo","approved":true,"tier":"C"}`)
	api(t, db, "PUT", fmt.Sprintf("/api/models/%d", b.ID), `{"name":"bravo","approved":true,"tier":"A"}`)
	if k := kinds(t, db, b.ID); !strings.HasSuffix(k, "tiered(>A)") || strings.Count(k, "tiered") != 1 {
		t.Fatalf("fold: %s", k)
	}
	api(t, db, "PUT", fmt.Sprintf("/api/models/%d", b.ID), `{"name":"bravo","approved":true,"tier":""}`)
	if k := kinds(t, db, b.ID); strings.Contains(k, "tiered") {
		t.Fatalf("fold back: %s", k)
	}

	// Tiers mode: all three in tier A tie on score, so the row's order decides
	api(t, db, "PUT", "/api/settings", `{"grading":"tiers"}`)
	for _, m := range []Model{a, b, c} {
		api(t, db, "PUT", fmt.Sprintf("/api/models/%d", m.ID), `{"name":"`+m.Name+`","approved":true,"tier":"A"}`)
	}
	api(t, db, "POST", "/api/ladder", fmt.Sprintf(`{"order":[%d,%d,%d]}`, c.ID, a.ID, b.ID))
	sb, err := buildScoreboard(db)
	if err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, m := range sb.Models {
		order = append(order, fmt.Sprintf("%s:%d:%s", m.Name, m.Score, m.Tier))
	}
	if strings.Join(order, " ") != "charlie:93:A alpha:93:A bravo:93:A" {
		t.Fatalf("ladder order: %v", order)
	}
	if sb.Grading.Mode != "tiers" {
		t.Fatalf("scoreboard grading: %+v", sb.Grading)
	}
	// Undo of a delete brings the tier and the place back
	var full Model
	json.Unmarshal(api(t, db, "GET", fmt.Sprintf("/api/models/%d", a.ID), "").Body.Bytes(), &full)
	api(t, db, "DELETE", fmt.Sprintf("/api/models/%d", a.ID), "")
	body, _ := json.Marshal(full)
	var back Model
	json.Unmarshal(api(t, db, "POST", "/api/models/restore", string(body)).Body.Bytes(), &back)
	if back.Tier != "A" || back.LadderPos != 2 {
		t.Fatalf("restore: tier %q pos %d", back.Tier, back.LadderPos)
	}
}

func TestTrendsTiered(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.Local)
	old, recent := now.AddDate(0, 0, -60), now.AddDate(0, 0, -5)
	var es []HistoryEntry
	at := func(id int64, name, kind, detail string, when time.Time) {
		es = append(es, HistoryEntry{ModelID: id, Name: name, Kind: kind, Detail: detail, At: when})
	}
	at(1, "alpha", "added", "", old)
	at(1, "alpha", "kept", "", old)
	at(1, "alpha", "tiered", ">A", old)
	at(2, "bravo", "added", "", old)
	at(2, "bravo", "kept", "", old)
	at(2, "bravo", "tiered", ">D", old)
	at(2, "bravo", "rated", "0>5", old)
	at(2, "bravo", "tiered", "D>S", recent) // bravo climbs from 2nd to 1st on a tier
	yes := true
	models := []ScoreModel{
		{ID: 2, Name: "bravo", Approved: &yes, Rating: 5, Tier: "S", Place: 1},
		{ID: 1, Name: "alpha", Approved: &yes, Tier: "A", Place: 2},
	}
	g := defaultGrading()
	g.Mode = "tiers"
	tr := buildTrends(models, es, now, g)
	var up *TrendItem
	for i, it := range tr.Items {
		if it.Kind == "up" {
			up = &tr.Items[i]
		}
	}
	if up == nil || up.ID != 2 || up.From != 2 || up.To != 1 || up.Why != "tiered" || up.Detail != "D>S" {
		t.Fatalf("tiered climb: %+v", tr.Items)
	}
	// In stars mode the same history means nothing moved bravo (5★ both times)
	tr = buildTrends(models, es, now, defaultGrading())
	for _, it := range tr.Items {
		if it.Why == "tiered" {
			t.Fatalf("stars mode used a tier: %+v", it)
		}
	}
}
