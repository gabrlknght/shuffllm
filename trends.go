package main

// Trends: what changed in the last 30 days, worked out from the battle record
// with plain rules (no model involved). Each card's place on the Ranks board
// is rebuilt as it stood 30 days ago and compared with today: climbers and
// fallers, newcomers, drops, cards you keep changing your mind on, and
// whether your #1 held. The app's Stats view, Share and the Home Assistant
// card all draw from this one summary.

import (
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	trendDays    = 30
	trendPassive = 2  // a place moved only because others did must be at least this far to mention
	trendItems   = 20 // the most items in one summary (up to 5 rising and 5 falling are shown)
)

type Trends struct {
	Since   string      `json:"since"` // the window's first day (this machine's date)
	Days    int         `json:"days"`
	Added   int         `json:"added"` // in the window
	Kept    int         `json:"kept"`
	Dropped int         `json:"dropped"`
	Rated   int         `json:"rated"`
	Items   []TrendItem `json:"items"`    // most telling first
	KeptIDs []int64     `json:"kept_ids"` // cards kept in the window, for "maker of the month" (makers are worked out in the page)
	Last    string      `json:"last"`     // the newest entry's day, "" if none
}

// TrendItem kinds:
//
//	held     your #1 is the same card as 30 days ago
//	new      added in the window and now on the board at To
//	up       climbed From → To
//	entered  joined the board at To (kept again, or first kept) without being new
//	down     fell From → To
//	dropped  dropped in the window (From: its place then, 0 if it wasn't kept)
//	mind     changed your mind Flips times in the window
//
// Why says what moved it: "rated" (Detail "3>5"), "tiered" (Detail "B>A"),
// "kept", or "passed" (other cards moved around it). Date is the day of that change.
type TrendItem struct {
	Kind   string `json:"kind"`
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	From   int    `json:"from,omitempty"`
	To     int    `json:"to,omitempty"`
	Why    string `json:"why,omitempty"`
	Detail string `json:"detail,omitempty"`
	Date   string `json:"date,omitempty"`
	Flips  int    `json:"flips,omitempty"`
}

// buildTrends compares the board now (models, in Ranks order with places)
// with the board rebuilt from history at now - 30 days. entries are oldest first.
func buildTrends(models []ScoreModel, entries []HistoryEntry, now time.Time, g Grading) Trends {
	t0 := now.AddDate(0, 0, -trendDays)
	tr := Trends{Since: t0.Local().Format("2006-01-02"), Days: trendDays, Items: []TrendItem{}, KeptIDs: []int64{}}
	if len(entries) > 0 {
		tr.Last = entries[len(entries)-1].At.Local().Format("2006-01-02")
	}
	day := func(t time.Time) string { return t.Local().Format("2006-01-02") }

	type then struct {
		exists   bool
		approved *bool
		rating   int
		rated    bool // a rating is known from history at or before t0
		tier     string
		tiered   bool // a tier is known from history at or before t0
		name     string
	}
	past := map[int64]*then{}
	firstAfter := map[int64]string{}     // the first "rated" detail after t0
	firstTierAfter := map[int64]string{} // the first "tiered" detail after t0
	type recent struct {
		added, kept, dropped string // the latest day of each in the window
		rated, ratedDay      string
		tiered, tieredDay    string
		flips                int
		last                 string // kept or dropped, to count flips
	}
	win := map[int64]*recent{}
	names := map[int64]string{}
	for _, e := range entries {
		names[e.ModelID] = e.Name
		if !e.At.After(t0) {
			p := past[e.ModelID]
			if p == nil {
				p = &then{}
				past[e.ModelID] = p
			}
			p.name = e.Name
			switch e.Kind {
			case "deleted":
				p.exists = false
			case "rated":
				p.exists = true
				if _, b, ok := ratedPair(e.Detail); ok {
					p.rating, p.rated = b, true
				}
			case "tiered":
				p.exists = true
				if _, b, ok := strings.Cut(e.Detail, ">"); ok {
					p.tier, p.tiered = b, true
				}
			case "kept":
				p.exists, p.approved = true, boolPtr(true)
			case "dropped":
				p.exists, p.approved = true, boolPtr(false)
			case "cleared":
				p.exists, p.approved = true, nil
			default:
				p.exists = true
			}
			continue
		}
		r := win[e.ModelID]
		if r == nil {
			r = &recent{}
			win[e.ModelID] = r
		}
		d := day(e.At)
		switch e.Kind {
		case "added":
			r.added = d
			tr.Added++
		case "kept", "dropped":
			if r.last != "" && r.last != e.Kind {
				r.flips++
			} else if r.last == "" {
				if p := past[e.ModelID]; p != nil && p.approved != nil && *p.approved != (e.Kind == "kept") {
					r.flips++
				}
			}
			r.last = e.Kind
			if e.Kind == "kept" {
				r.kept = d
				tr.Kept++
			} else {
				r.dropped = d
				tr.Dropped++
			}
		case "rated":
			if _, ok := firstAfter[e.ModelID]; !ok {
				firstAfter[e.ModelID] = e.Detail
			}
			r.rated, r.ratedDay = e.Detail, d
			tr.Rated++
		case "tiered":
			if _, ok := firstTierAfter[e.ModelID]; !ok {
				firstTierAfter[e.ModelID] = e.Detail
			}
			r.tiered, r.tieredDay = e.Detail, d
			tr.Rated++
		}
	}

	// The board then: ratings not known from earlier history come from the
	// first change after t0, or else today's rating.
	current := map[int64]ScoreModel{}
	for _, m := range models {
		current[m.ID] = m
	}
	type row struct {
		id    int64
		name  string
		score int
	}
	var board []row
	for id, p := range past {
		if !p.exists || p.approved == nil || !*p.approved {
			continue
		}
		rating := p.rating
		if !p.rated {
			if a, _, ok := ratedPair(firstAfter[id]); ok {
				rating = a
			} else if m, ok := current[id]; ok {
				rating = m.Rating
			}
		}
		tier := p.tier
		if !p.tiered {
			if a, _, ok := strings.Cut(firstTierAfter[id], ">"); ok {
				tier = a
			} else if m, ok := current[id]; ok {
				tier = m.Tier
			}
		}
		board = append(board, row{id, p.name, scoreOf(p.approved, rating, tier, g)})
	}
	sort.Slice(board, func(i, j int) bool {
		if board[i].score != board[j].score {
			return board[i].score > board[j].score
		}
		return strings.ToLower(board[i].name) < strings.ToLower(board[j].name)
	})
	placeThen := map[int64]int{}
	for i, r := range board {
		placeThen[r.id] = i + 1
	}

	var held, news, ups, entered, downs, drops, minds []TrendItem
	nowFirst := int64(0)
	for _, m := range models {
		if m.Approved != nil && *m.Approved && m.Place == 1 {
			nowFirst = m.ID
		}
	}
	if nowFirst != 0 && len(board) > 0 && board[0].id == nowFirst {
		held = append(held, TrendItem{Kind: "held", ID: nowFirst, Name: current[nowFirst].Name, To: 1})
	}
	why := func(r *recent) (string, string, string) {
		if r == nil {
			return "passed", "", ""
		}
		// the latest grade change, if it came after the keep (a tier, if both on one day)
		// (only what counts in the deck's grading: no tiers in stars mode, no stars in tiers mode)
		if g.Mode != "stars" && r.tiered != "" && r.tieredDay >= r.kept && (r.tieredDay >= r.ratedDay || g.Mode == "tiers") {
			return "tiered", r.tiered, r.tieredDay
		}
		if g.Mode != "tiers" && r.rated != "" && r.ratedDay >= r.kept {
			return "rated", r.rated, r.ratedDay
		}
		if r.kept != "" {
			return "kept", "", r.kept
		}
		return "passed", "", ""
	}
	for _, m := range models {
		r := win[m.ID]
		if r != nil && r.kept != "" {
			tr.KeptIDs = append(tr.KeptIDs, m.ID)
		}
		if m.Approved == nil || !*m.Approved {
			continue
		}
		to, from := m.Place, placeThen[m.ID]
		w, detail, date := why(r)
		// A rating explains a move only in its own direction
		if a, b, ok := ratedPair(detail); ok && w == "rated" && from != 0 && (to < from) != (b > a) {
			w, detail, date = "passed", "", ""
		}
		if a, b, ok := strings.Cut(detail, ">"); ok && w == "tiered" && from != 0 && (to < from) != (tierStep(b) > tierStep(a)) {
			w, detail, date = "passed", "", ""
		}
		switch {
		case r != nil && r.added != "" && from == 0:
			news = append(news, TrendItem{Kind: "new", ID: m.ID, Name: m.Name, To: to, Date: r.added})
		case from == 0 && r != nil:
			entered = append(entered, TrendItem{Kind: "entered", ID: m.ID, Name: m.Name, To: to, Why: w, Detail: detail, Date: date})
		case to < from && (w != "passed" || from-to >= trendPassive):
			ups = append(ups, TrendItem{Kind: "up", ID: m.ID, Name: m.Name, From: from, To: to, Why: w, Detail: detail, Date: date})
		case to > from && (w != "passed" || to-from >= trendPassive):
			downs = append(downs, TrendItem{Kind: "down", ID: m.ID, Name: m.Name, From: from, To: to, Why: w, Detail: detail, Date: date})
		}
	}
	// Dropped in the window and still dropped (or deleted since)
	for id, r := range win {
		if r.dropped == "" {
			continue
		}
		if m, ok := current[id]; ok && (m.Approved == nil || *m.Approved) {
			continue
		}
		name := names[id]
		if m, ok := current[id]; ok {
			name = m.Name
		}
		drops = append(drops, TrendItem{Kind: "dropped", ID: id, Name: name, From: placeThen[id], Date: r.dropped})
	}
	for id, r := range win {
		if r.flips >= 2 {
			name := names[id]
			if m, ok := current[id]; ok {
				name = m.Name
			}
			minds = append(minds, TrendItem{Kind: "mind", ID: id, Name: name, Flips: r.flips})
		}
	}
	sort.Slice(news, func(i, j int) bool { return news[i].To < news[j].To })
	sort.Slice(entered, func(i, j int) bool { return entered[i].To < entered[j].To })
	sort.Slice(ups, func(i, j int) bool {
		if a, b := ups[i].From-ups[i].To, ups[j].From-ups[j].To; a != b {
			return a > b
		}
		return ups[i].To < ups[j].To
	})
	sort.Slice(downs, func(i, j int) bool {
		if a, b := downs[i].To-downs[i].From, downs[j].To-downs[j].From; a != b {
			return a > b
		}
		return downs[i].From < downs[j].From
	})
	sort.Slice(drops, func(i, j int) bool {
		if drops[i].Date != drops[j].Date {
			return drops[i].Date > drops[j].Date
		}
		return drops[i].ID < drops[j].ID
	})
	sort.Slice(minds, func(i, j int) bool {
		if minds[i].Flips != minds[j].Flips {
			return minds[i].Flips > minds[j].Flips
		}
		return minds[i].ID < minds[j].ID
	})
	sort.Slice(tr.KeptIDs, func(i, j int) bool { return tr.KeptIDs[i] < tr.KeptIDs[j] })
	take := func(l []TrendItem, n int) []TrendItem {
		if len(l) > n {
			return l[:n]
		}
		return l
	}
	for _, l := range [][]TrendItem{held, take(news, 5), take(ups, 5), take(entered, 3), take(downs, 5), take(drops, 5), take(minds, 3)} {
		for _, it := range l {
			if len(tr.Items) < trendItems {
				tr.Items = append(tr.Items, it)
			}
		}
	}
	return tr
}

// ratedPair reads a "rated" entry's detail, "3>5".
func ratedPair(detail string) (int, int, bool) {
	a, b, ok := strings.Cut(detail, ">")
	if !ok {
		return 0, 0, false
	}
	x, err1 := strconv.Atoi(a)
	y, err2 := strconv.Atoi(b)
	return x, y, err1 == nil && err2 == nil
}

func boolPtr(b bool) *bool { return &b }
