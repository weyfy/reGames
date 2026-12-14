package main

import (
	"fmt"
	"math/rand/v2"
)

// g30Cards: the drivers of the card games of pack G30 (Durak, Gin). Each plays against the tablet at its lowest and
// its highest level; the candidates hold every move of the view's own hand and some that the game must refuse.
func g30Cards(d map[string]driver, over func(view) bool) {
	tab := []string{`{"mode":"tablet","level":1}`, `{"mode":"tablet","level":3}`}
	// Durak: two, three and four places; the people play one place, the tablet the others.
	duOpts := []string{`{"mode":"tablet","level":1}`, `{"mode":"tablet","level":2,"seats":3}`, `{"mode":"tablet","level":3,"seats":4}`}
	d["durak"] = driver{opts: duOpts, tablet: tab, keys: []string{"lead", "beat", "on", "take", "add", "done", "again"}, max: 4000, over: over,
		cands: durakCands}
	// Gin: each goal once; the people play seat 0 against the tablet.
	ginOpts := []string{`{"mode":"tablet","level":1,"goal":50}`, `{"mode":"tablet","level":2,"goal":100}`, `{"mode":"tablet","level":3,"goal":150}`}
	d["gin"] = driver{opts: ginOpts, tablet: []string{`{"mode":"tablet","level":1,"goal":50}`, `{"mode":"tablet","level":3,"goal":50}`},
		keys: []string{"take", "draw", "pass", "discard", "knock", "layoff", "onto", "done", "next", "again"}, max: 8000, over: over,
		cands: ginCands}
}

// ginCands: take, draw, pass, each hand card laid or knocked with, each card of the open rest laid off onto
// each meld place, Done, Next, and some the game must refuse (a card not in the hand, a meld place off the table).
func ginCands(v view, r *rand.Rand, step int) []string {
	out := []string{`{"take":true}`, `{"draw":true}`, `{"pass":true}`, `{"done":true}`, `{"next":true}`,
		`{"discard":"ZZ"}`, `{"knock":"ZZ"}`, `{"layoff":"AS","onto":9}`}
	for _, c := range hand(v) {
		out = append(out, `{"discard":`+card(c)+`}`, `{"knock":`+card(c)+`}`)
	}
	if o := obj(v["open"]); o != nil {
		if dead, _ := o["dead"].([]any); len(dead) > 0 {
			mine, _ := dead[0].([]any)
			for _, c := range mine {
				for i := range 4 {
					out = append(out, fmt.Sprintf(`{"layoff":%q,"onto":%d}`, c, i))
				}
			}
		}
	}
	return append(out, rare(r, 40, `{"again":true}`)...)
}

// durakCands: a lead of each card and of each rank whole, each card on each place of the table, each add, Take,
// Done, and some the game must refuse (a card not in the hand, a place off the table, two ranks at once).
func durakCands(v view, r *rand.Rand, step int) []string {
	h := hand(v)
	n := len(arr(v, "table"))
	out := []string{`{"take":true}`, `{"done":true}`, `{"lead":[]}`, `{"lead":["ZZ"]}`, `{"beat":"AS","on":9}`, `{"add":"ZZ"}`}
	byRank := map[int][]int{}
	for _, c := range h {
		byRank[c%13] = append(byRank[c%13], c)
		out = append(out, `{"lead":[`+card(c)+`]}`, `{"add":`+card(c)+`}`)
		for i := 0; i <= n && i < 6; i++ {
			out = append(out, fmt.Sprintf(`{"beat":%s,"on":%d}`, card(c), i))
		}
	}
	for _, cs := range byRank {
		if len(cs) > 1 {
			out = append(out, `{"lead":`+cardList(cs)+`}`)
		}
	}
	if len(h) > 1 && h[0]%13 != h[1]%13 {
		out = append(out, `{"lead":`+cardList(h[:2])+`}`)
	}
	return append(out, rare(r, 40, `{"again":true}`)...)
}
