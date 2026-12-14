package gin

import (
	"encoding/json"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

func init() { cards.Pause = 0 }

func mk(t *testing.T, opts string, seed uint64) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 1))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func parse(s string) []cards.Card {
	out := []cards.Card{}
	for _, f := range strings.Fields(s) {
		c, err := cards.Parse(f)
		if err != nil {
			panic(f)
		}
		out = append(out, c)
	}
	return out
}

func one(s string) cards.Card { return parse(s)[0] }

func viewOf(t *testing.T, g *state, seat int) view {
	t.Helper()
	b, err := json.Marshal(g.ViewFor(seat))
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckView(b); err != nil {
		t.Fatalf("CheckView: %v\n%s", err, b)
	}
	var v view
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// deal: a hand set up by hand: ten cards each, the open card, the stock's first draws in order (the rest of the
// deck lies under them in a fixed order). A linked game, so both seats act.
type deal struct {
	h      [2]string
	pile   string
	draws  string
	dealer int
	goal   int
	points [2]int // points so far, as rows on the sheet
	won    [2]int
}

func build(t *testing.T, d deal) *state {
	t.Helper()
	goal := d.goal
	if goal == 0 {
		goal = 100
	}
	g := &state{Match: cards.Match{Mode: cards.Linked, Level: 2}, Goal: goal, Dealer: d.dealer, FirstDealer: d.dealer,
		Winner: -1, Sheet: []row{}, rnd: rand.New(rand.NewPCG(1, 2))}
	h0, h1, top, draws := parse(d.h[0]), parse(d.h[1]), one(d.pile), parse(d.draws)
	if len(h0) != dealt || len(h1) != dealt {
		t.Fatalf("hands of %d and %d cards", len(h0), len(h1))
	}
	used := append(append(append(slices.Clone(h0), h1...), top), draws...)
	if cards.CheckList(used, cards.Size) != nil {
		t.Fatal("a card twice in the set-up")
	}
	deck := make([]cards.Card, 0, cards.Size)
	hands := [2][]cards.Card{h0, h1}
	o := 1 - d.dealer
	for i := range dealt {
		deck = append(deck, hands[o][i], hands[d.dealer][i])
	}
	deck = append(deck, top)
	for _, c := range cards.Deck52() {
		if !cards.Has(used, c) {
			deck = append(deck, c)
		}
	}
	for i := len(draws) - 1; i >= 0; i-- {
		deck = append(deck, draws[i])
	}
	g.dealFrom(deck)
	for p := range 2 {
		if d.points[p] == 0 {
			continue
		}
		for range d.won[p] - 1 {
			g.Sheet = append(g.Sheet, row{Winner: p, Points: 1, Kind: kindKnock, Knocker: p, Rest: rests(p, 1, 2)})
		}
		rem := d.points[p] - (d.won[p] - 1)
		g.Sheet = append(g.Sheet, row{Winner: p, Points: rem, Kind: kindKnock, Knocker: p, Rest: rests(p, 1, 1+rem)})
		g.Points[p], g.Won[p] = d.points[p], d.won[p]
	}
	if err := g.valid(); err != nil {
		t.Fatalf("set-up not valid: %v", err)
	}
	return g
}

// rests: a sheet row's rests with the knocker p at k and the other at o.
func rests(p, k, o int) [2]int {
	r := [2]int{}
	r[p], r[1-p] = k, o
	return r
}

// shrink: leave only n cards in the stock (the others go under the pile), its top cards kept.
func shrink(g *state, n int) {
	cut := len(g.Stock) - n
	g.Pile = append(slices.Clone(g.Stock[:cut]), g.Pile...)
	g.Stock = slices.Clone(g.Stock[cut:])
}

// meldWith: the index of the knocker's meld that holds card c, else 9.
func meldWith(g *state, c cards.Card) int {
	if g.Knocker < 0 {
		return 9
	}
	for i, m := range g.Melds[g.Knocker] {
		if cards.Has(m, c) {
			return i
		}
	}
	return 9
}

// step: one line of a script: "<seat> take", "draw", "pass", "lay XX", "knock XX", "off XX @YY" (onto the meld
// that holds YY) or "off XX N", "done", "next", "again", or a raw action. A line that starts with "!" must be
// refused and leave the game as it was; the text after "|" must be in the error.
func step(t *testing.T, g *state, line string) {
	t.Helper()
	want := strings.HasPrefix(line, "!")
	line = strings.TrimPrefix(line, "!")
	msg := ""
	if i := strings.Index(line, "|"); i >= 0 {
		line, msg = strings.TrimSpace(line[:i]), strings.TrimSpace(line[i+1:])
	}
	f := strings.Fields(line)
	seat, _ := strconv.Atoi(f[0])
	var raw string
	switch f[1] {
	case "take", "draw", "pass", "done", "next", "again":
		raw = `{"` + f[1] + `":true}`
	case "lay":
		raw = `{"discard":"` + f[2] + `"}`
	case "knock":
		raw = `{"knock":"` + f[2] + `"}`
	case "off":
		onto := f[3]
		if strings.HasPrefix(onto, "@") {
			onto = strconv.Itoa(meldWith(g, one(onto[1:])))
		}
		raw = `{"layoff":"` + f[2] + `","onto":` + onto + `}`
	default:
		raw = f[1]
	}
	before, _ := g.Save()
	err := g.ActFor(seat, json.RawMessage(raw))
	if want {
		if err == nil {
			t.Fatalf("%q: accepted", line)
		}
		if msg != "" && !strings.Contains(err.Error(), msg) {
			t.Fatalf("%q: error %q, want %q", line, err, msg)
		}
		if after, _ := g.Save(); string(after) != string(before) {
			t.Fatalf("%q: refused but the game changed", line)
		}
		return
	}
	if err != nil {
		t.Fatalf("%q: %v", line, err)
	}
	if err := g.valid(); err != nil {
		b, _ := g.Save()
		t.Fatalf("%q: not valid after it: %v\n%s", line, err, b)
	}
	b, _ := g.Save()
	if _, err := load(b); err != nil {
		t.Fatalf("%q: the save does not load: %v", line, err)
	}
	for s := range 2 {
		viewOf(t, g, s)
	}
}

func run(t *testing.T, g *state, script string) {
	t.Helper()
	for _, l := range strings.Split(script, ";") {
		if l = strings.TrimSpace(l); l != "" {
			step(t, g, l)
		}
	}
}

// The hands of the rule table.
const (
	// A0: A-2-3 of spades, three sevens, 9-10-J of hearts; the king of diamonds left: rest 10.
	A0 = "AS 2S 3S 7H 7D 7C 9H TH JH KD"
	// B1: no meld; rest 67. Nothing of it fits a meld of A0.
	B1 = "KS QD JC 9S 8D 6C 5H 4C 2H 3C"
	// B2: no meld, rest 68; the 8 of hearts fits A0's run, the 7 of spades its sevens.
	B2 = "KS QD JC 9S 8H 7S 5H 4C 2H 3C"
	// B3: kings, 4-5-6 of clubs, 2-3-4 of diamonds; the ten of spades left: rest 10.
	B3 = "KS KH KC 4C 5C 6C 2D 3D 4D TS"
	// B4: as B3 with the 5 of hearts left: rest 5.
	B4 = "KS KH KC 4C 5C 6C 2D 3D 4D 5H"
	// K: A-4 of spades, four sevens; 5 of clubs and 6 of diamonds left: rest 11.
	K = "AS 2S 3S 4S 7H 7D 7C 7S 5C 6D"
)

type rcase struct {
	name   string
	d      deal
	pre    string // run first
	stock  int    // then leave only this many cards in the stock (0: as dealt)
	script string
	check  func(t *testing.T, g *state)
}

func is(t *testing.T, what string, got, want any) {
	t.Helper()
	gb, _ := json.Marshal(got)
	wb, _ := json.Marshal(want)
	if string(gb) != string(wb) {
		t.Fatalf("%s: %s, want %s", what, gb, wb)
	}
}

func lastRow(g *state) row { return g.Sheet[len(g.Sheet)-1] }

func ruleCases() []rcase {
	base := deal{h: [2]string{A0, B1}, pile: "8S", draws: "5D QC 4H 9D", dealer: 1}
	with := func(h1, pile, draws string) deal {
		d := base
		if h1 != "" {
			d.h[1] = h1
		}
		if pile != "" {
			d.pile = pile
		}
		if draws != "" {
			d.draws = draws
		}
		return d
	}
	return []rcase{
		// the first turn
		{name: "the dealer's other is offered the open card first", d: base, check: func(t *testing.T, g *state) {
			is(t, "turn", g.Turn, 0)
			is(t, "step", g.Step, stepFirst)
			v := viewOf(t, g, 0)
			is(t, "take pass draw", []bool{v.CanTake, v.CanPass, v.CanDraw}, []bool{true, true, false})
			w := viewOf(t, g, 1)
			is(t, "the dealer's buttons", []bool{w.CanTake, w.CanPass}, []bool{false, false})
		}},
		{name: "the dealer may not act first", d: base, script: "!1 pass|wait for your turn; !1 take|wait"},
		{name: "no draw from the stock on the first offer", d: base, script: "!0 draw|take the open card"},
		{name: "after a pass the dealer is offered it", d: base, script: "0 pass", check: func(t *testing.T, g *state) {
			is(t, "turn", g.Turn, 1)
			is(t, "step", g.Step, stepFirst)
		}},
		{name: "the dealer takes the passed card", d: base, script: "0 pass; 1 take", check: func(t *testing.T, g *state) {
			is(t, "turn", g.Turn, 1)
			is(t, "step", g.Step, stepDiscard)
			is(t, "taken", g.Taken, parse("8S"))
			is(t, "hand", len(g.Hands[1]), 11)
		}},
		{name: "the non-dealer takes the open card", d: base, script: "0 take", check: func(t *testing.T, g *state) {
			is(t, "step", g.Step, stepDiscard)
			is(t, "pile", len(g.Pile), 0)
			is(t, "picks", g.Picks[0], parse("8S"))
		}},
		{name: "both pass: the non-dealer draws from the stock", d: base, script: "0 pass; 1 pass", check: func(t *testing.T, g *state) {
			is(t, "turn", g.Turn, 0)
			is(t, "step", g.Step, stepDraw)
			is(t, "stock only", g.StockOnly, true)
			v := viewOf(t, g, 0)
			is(t, "take draw", []bool{v.CanTake, v.CanDraw}, []bool{false, true})
			if !strings.Contains(v.Status, "Both passed") {
				t.Fatal(v.Status)
			}
		}},
		{name: "after both passes the open card may not be taken", d: base, script: "0 pass; 1 pass; !0 take|both passed"},
		{name: "after both passes the draw is the stock's top", d: base, script: "0 pass; 1 pass; 0 draw", check: func(t *testing.T, g *state) {
			is(t, "drawn", g.Hands[0][10], one("5D"))
			is(t, "stock only", g.StockOnly, false)
			is(t, "stock", len(g.Stock), 52-21-1)
		}},
		{name: "the passed card may be taken by the dealer on a later turn", d: base,
			script: "0 pass; 1 pass; 0 draw; 0 lay 5D; 1 take", check: func(t *testing.T, g *state) {
				is(t, "taken", g.Taken, parse("5D"))
				is(t, "pile", g.Pile, parse("8S"))
			}},
		// the card just taken
		{name: "the card just taken may not be laid back", d: base, script: "0 take; !0 lay 8S|stays this turn"},
		{name: "the card just taken may not go face down", d: base, script: "0 take; !0 knock 8S|stays this turn"},
		{name: "the card taken earlier may be laid later", d: base,
			script: "0 take; 0 lay KD; 1 draw; 1 lay 5D; 0 draw; 0 lay 8S", check: func(t *testing.T, g *state) {
				is(t, "top", g.Pile[len(g.Pile)-1], one("8S"))
				is(t, "picks", g.Picks[0], []cards.Card{})
			}},
		{name: "a drawn card may be laid at once", d: base, script: "0 pass; 1 pass; 0 draw; 0 lay 5D", check: func(t *testing.T, g *state) {
			is(t, "turn", g.Turn, 1)
			is(t, "step", g.Step, stepDraw)
		}},
		// turns and hostile seats
		{name: "a draw out of turn", d: base, script: "0 pass; 1 pass; !1 draw|wait for your turn"},
		{name: "a second draw", d: base, script: "0 pass; 1 pass; 0 draw; !0 draw|lay a card"},
		{name: "a lay before the draw", d: base, script: "0 pass; 1 pass; !0 lay KD|draw a card first"},
		{name: "a knock before the draw", d: base, script: "!0 knock KD|draw a card first"},
		{name: "a card not in the hand", d: base, script: "0 take; !0 lay 4C|not in your hand; !0 knock QS|not in your hand"},
		{name: "two actions at once", d: base, script: `!0 {"take":true,"pass":true}|unknown action`},
		{name: "an unknown action", d: base, script: `!0 {"steal":true}|unknown action`},
		{name: "a target without a lay-off", d: base, script: `!0 {"done":true,"onto":0}|unknown action`},
		{name: "a seat that does not exist", d: base, script: "!2 pass; !-1 pass"},
		{name: "a lay-off before any knock", d: base, script: "0 take; !0 off KD 0"},
		{name: "Next before the hand is over", d: base, script: "!0 next|not over"},
		{name: "again before the game is over", d: base, script: "!0 again|not over"},
		// melds and the grouping on the screen
		{name: "the view shows the best grouping and its rest", d: base, check: func(t *testing.T, g *state) {
			v := viewOf(t, g, 0)
			is(t, "melds", len(v.Melds), 3)
			is(t, "rest", v.Rest, 10)
			is(t, "the rest card last", v.Hand[9], one("KD"))
		}},
		{name: "the ace counts one in the rest", d: with("KS KH KC 4C 5C 6C 2D 3D 4D AH", "", ""), check: func(t *testing.T, g *state) {
			is(t, "rest", viewOf(t, g, 1).Rest, 1)
		}},
		{name: "a court card counts ten", d: base, check: func(t *testing.T, g *state) {
			is(t, "rest", rest(parse("KD QS JH")), 30)
		}},
		{name: "per card the rest after laying it", d: base, script: "0 pass; 1 pass; 0 draw", check: func(t *testing.T, g *state) {
			v := viewOf(t, g, 0)
			i := slices.Index(v.Hand, one("KD"))
			is(t, "after the king", v.After[i], 5)
			is(t, "knock", []bool{v.CanKnock, v.CanGin}, []bool{true, false})
		}},
		// the knock
		{name: "a knock at a rest of 10", d: base, script: "0 pass; 1 pass; 0 draw; 0 knock 5D", check: func(t *testing.T, g *state) {
			is(t, "knocker", g.Knocker, 0)
			is(t, "down", g.Down, parse("5D"))
			is(t, "row", lastRow(g), row{Winner: 0, Points: 57, Kind: kindKnock, Knocker: 0, Rest: [2]int{10, 67}})
		}},
		{name: "a knock at a rest of 11 is refused", d: deal{h: [2]string{K, B1}, pile: "8S", draws: "KH", dealer: 1},
			script: "0 pass; 1 pass; 0 draw; !0 knock KH|yours would be 11; 0 lay KH"},
		{name: "a knock that breaks a meld counts the broken cards", d: deal{h: [2]string{K, B1}, pile: "8S", draws: "5D", dealer: 1},
			script: "0 pass; 1 pass; 0 draw; !0 knock 7S|would be 16; 0 knock 6D", check: func(t *testing.T, g *state) {
				is(t, "rest", lastRow(g).Rest[0], 10)
			}},
		{name: "the Knock button only at a rest of 10 or less", d: deal{h: [2]string{K, B1}, pile: "8S", draws: "KH", dealer: 1},
			script: "0 pass; 1 pass; 0 draw", check: func(t *testing.T, g *state) {
				is(t, "knock", viewOf(t, g, 0).CanKnock, false)
			}},
		{name: "the face-down card is in no view", d: base, script: "0 pass; 1 pass; 0 draw; 0 knock 5D", check: func(t *testing.T, g *state) {
			for s := range 2 {
				b, _ := json.Marshal(g.ViewFor(s))
				if strings.Contains(string(b), `"5D"`) {
					t.Fatalf("seat %d sees the face-down card", s)
				}
			}
		}},
		{name: "after a knock both hands lie open", d: with(B2, "", ""), script: "0 pass; 1 pass; 0 draw; 0 knock 5D", check: func(t *testing.T, g *state) {
			v := viewOf(t, g, 1)
			is(t, "shown", len(v.Shown), 10)
			is(t, "open", v.Open != nil && !v.Open.ByMe && !v.Open.Gin, true)
			is(t, "fits", len(v.Fits), 10)
		}},
		// the lay-off
		{name: "the other lays off onto a run", d: with(B2, "", ""),
			script: "0 pass; 1 pass; 0 draw; 0 knock 5D; 1 off 8H @9H", check: func(t *testing.T, g *state) {
				is(t, "step", g.Step, stepLayoff)
				is(t, "run", g.Melds[0][meldWith(g, one("9H"))], parse("8H 9H TH JH"))
				is(t, "laid", g.Laid, parse("8H"))
				is(t, "the hand keeps its cards", len(g.Hands[1]), 10)
			}},
		{name: "the other lays off the fourth of a set", d: with(B2, "", ""),
			script: "0 pass; 1 pass; 0 draw; 0 knock 5D; 1 off 7S @7H", check: func(t *testing.T, g *state) {
				is(t, "set", len(g.Melds[0][meldWith(g, one("7S"))]), 4)
			}},
		{name: "the hand is counted when nothing more fits", d: with(B2, "", ""),
			script: "0 pass; 1 pass; 0 draw; 0 knock 5D; 1 off 8H @9H; 1 off 7S @7H", check: func(t *testing.T, g *state) {
				is(t, "row", lastRow(g), row{Winner: 0, Points: 43, Kind: kindKnock, Knocker: 0, Rest: [2]int{10, 53}})
				is(t, "laid marked", viewOf(t, g, 0).Open.Laid, parse("8H 7S"))
			}},
		{name: "Done ends the lay-off", d: with(B2, "", ""),
			script: "0 pass; 1 pass; 0 draw; 0 knock 5D; 1 off 8H @9H; 1 done", check: func(t *testing.T, g *state) {
				is(t, "points", lastRow(g).Points, 50)
			}},
		{name: "a lay-off that fits no meld", d: with(B2, "", ""),
			script: "0 pass; 1 pass; 0 draw; 0 knock 5D; !1 off 8H @7H|fits no meld; !1 off KS @9H|fits no meld; !1 off 8H 7|fits no meld"},
		{name: "a lay-off of a card not in the rest", d: with(B2, "", ""),
			script: "0 pass; 1 pass; 0 draw; 0 knock 5D; !1 off 9H @9H|only a card of your rest"},
		{name: "the knocker may not lay off", d: with(B2, "", ""),
			script: "0 pass; 1 pass; 0 draw; 0 knock 5D; !0 off 8H @9H|wait for your turn; !0 done|wait"},
		{name: "no lay-off when nothing fits", d: base, script: "0 pass; 1 pass; 0 draw; 0 knock 5D", check: func(t *testing.T, g *state) {
			is(t, "step", g.Step, stepScore)
		}},
		// The other's melds are those best for the lay-off: 7S 8S 9S, so the 9 and then the 8 of hearts go onto the
		// knocker's run. With the lowest grouping (three nines, rest 48) nothing would fit.
		{name: "the other's melds are chosen for the lay-off", d: deal{h: [2]string{"TH JH QH AC 2C 3C 4D 5D 6D 2S",
			"7S 8S 9S 9H 9D 5C 6C 8H 4H KS"}, pile: "AD", draws: "KC", dealer: 1},
			script: "0 pass; 1 pass; 0 draw; 0 knock KC; 1 off 9H @TH; 1 off 8H @TH", check: func(t *testing.T, g *state) {
				is(t, "row", lastRow(g), row{Winner: 0, Points: 32, Kind: kindKnock, Knocker: 0, Rest: [2]int{2, 34}})
			}},
		// the result of a knock
		{name: "the beaten knocker at an equal rest", d: with(B3, "", ""), script: "0 pass; 1 pass; 0 draw; 0 knock 5D", check: func(t *testing.T, g *state) {
			is(t, "row", lastRow(g), row{Winner: 1, Points: 25, Kind: kindUnder, Knocker: 0, Rest: [2]int{10, 10}})
			is(t, "dealer", g.Dealer, 1)
		}},
		{name: "the beaten knocker at a higher rest", d: with(B4, "", ""), script: "0 pass; 1 pass; 0 draw; 0 knock 5D", check: func(t *testing.T, g *state) {
			is(t, "row", lastRow(g), row{Winner: 1, Points: 30, Kind: kindUnder, Knocker: 0, Rest: [2]int{10, 5}})
		}},
		{name: "a lay-off can beat the knocker", d: deal{h: [2]string{A0, "KS KH KC 4C 5C 6C 2D 3D 4D 8H"}, pile: "8S", draws: "5D", dealer: 1},
			script: "0 pass; 1 pass; 0 draw; 0 knock 5D; 1 off 8H @9H", check: func(t *testing.T, g *state) {
				is(t, "row", lastRow(g), row{Winner: 1, Points: 35, Kind: kindUnder, Knocker: 0, Rest: [2]int{10, 0}})
			}},
		{name: "gin scores the other's rest and 25", d: with(B1, "", "4S"), script: "0 pass; 1 pass; 0 draw; 0 knock KD", check: func(t *testing.T, g *state) {
			is(t, "row", lastRow(g), row{Winner: 0, Points: 92, Kind: kindGin, Knocker: 0, Rest: [2]int{0, 67}})
		}},
		{name: "gin allows no lay-off", d: with(B2, "", "4S"), script: "0 pass; 1 pass; 0 draw; 0 knock KD; !1 off 8H @9H|hand is over", check: func(t *testing.T, g *state) {
			is(t, "row", lastRow(g), row{Winner: 0, Points: 93, Kind: kindGin, Knocker: 0, Rest: [2]int{0, 68}})
			is(t, "laid", g.Laid, []cards.Card{})
			is(t, "gin shown", viewOf(t, g, 1).Open.Gin, true)
		}},
		{name: "gin with the open card", d: with(B1, "4S", ""), script: "0 take; 0 knock KD", check: func(t *testing.T, g *state) {
			is(t, "kind", lastRow(g).Kind, kindGin)
		}},
		{name: "the button says Gin at a rest of 0", d: with(B1, "", "4S"), script: "0 pass; 1 pass; 0 draw", check: func(t *testing.T, g *state) {
			v := viewOf(t, g, 0)
			is(t, "gin", []bool{v.CanKnock, v.CanGin}, []bool{true, true})
		}},
		// the stock down to two cards
		{name: "two cards left with no knock: a draw with no score", d: base, pre: "0 pass; 1 pass", stock: 3,
			script: "0 draw; 0 lay 5D", check: func(t *testing.T, g *state) {
				is(t, "row", lastRow(g), row{Winner: -1, Kind: kindVoid, Knocker: -1})
				is(t, "points", g.Points, [2]int{})
				is(t, "step", g.Step, stepScore)
			}},
		{name: "after a void hand the same dealer deals", d: base, pre: "0 pass; 1 pass", stock: 3,
			script: "0 draw; 0 lay 5D; 0 next; 1 next", check: func(t *testing.T, g *state) {
				is(t, "dealer", g.Dealer, 1)
				is(t, "turn", g.Turn, 0)
				is(t, "step", g.Step, stepFirst)
			}},
		{name: "a knock with the third-last card still counts", d: base, pre: "0 pass; 1 pass", stock: 3,
			script: "0 draw; 0 knock 5D", check: func(t *testing.T, g *state) {
				is(t, "kind", lastRow(g).Kind, kindKnock)
			}},
		{name: "three cards left: play goes on", d: base, pre: "0 pass; 1 pass", stock: 4,
			script: "0 draw; 0 lay 5D", check: func(t *testing.T, g *state) {
				is(t, "step", g.Step, stepDraw)
				is(t, "stock", len(g.Stock), 3)
			}},
		// the next hand and the dealer rule
		{name: "the winner of a hand deals the next", d: base, script: "0 pass; 1 pass; 0 draw; 0 knock 5D; 0 next; 1 next", check: func(t *testing.T, g *state) {
			is(t, "dealer", g.Dealer, 0)
			is(t, "turn", g.Turn, 1)
			is(t, "points", g.Points, [2]int{57, 0})
		}},
		{name: "Next waits for both tablets", d: base, script: "0 pass; 1 pass; 0 draw; 0 knock 5D; 0 next; !0 take|hand is over", check: func(t *testing.T, g *state) {
			is(t, "step", g.Step, stepScore)
			is(t, "the seat still to tap Next is the one to act", []bool{viewOf(t, g, 0).MyTurn, viewOf(t, g, 1).MyTurn}, []bool{false, true})
		}},
		// the end of the game
		{name: "the game ends at the goal with the bonuses", d: deal{h: [2]string{A0, B1}, pile: "8S", draws: "5D", dealer: 1,
			points: [2]int{50, 30}, won: [2]int{1, 2}}, script: "0 pass; 1 pass; 0 draw; 0 knock 5D", check: func(t *testing.T, g *state) {
			is(t, "over", g.Over, true)
			is(t, "winner", g.Winner, 0)
			is(t, "totals", g.Totals, [2]int{107 + 50 + 100, 30 + 50})
			is(t, "the loser's view", viewOf(t, g, 1).Totals, [2]int{80, 257})
		}},
		{name: "a loser with no hand won doubles the winner's total", d: deal{h: [2]string{A0, B1}, pile: "8S", draws: "5D", dealer: 1,
			points: [2]int{50, 0}, won: [2]int{1, 0}}, script: "0 pass; 1 pass; 0 draw; 0 knock 5D", check: func(t *testing.T, g *state) {
			is(t, "totals", g.Totals, [2]int{(107 + 50 + 100) * 2, 0})
		}},
		{name: "below the goal the game goes on", d: deal{h: [2]string{A0, B1}, pile: "8S", draws: "5D", dealer: 1,
			points: [2]int{40, 0}, won: [2]int{1, 0}}, script: "0 pass; 1 pass; 0 draw; 0 knock 5D", check: func(t *testing.T, g *state) {
			is(t, "over", g.Over, false)
			is(t, "points", g.Points, [2]int{97, 0})
		}},
		{name: "a goal of 50", d: deal{h: [2]string{A0, B1}, pile: "8S", draws: "5D", dealer: 1, goal: 50},
			script: "0 pass; 1 pass; 0 draw; 0 knock 5D", check: func(t *testing.T, g *state) {
				is(t, "totals", g.Totals, [2]int{(57 + 25 + 100) * 2, 0})
			}},
		{name: "after the end only Again", d: deal{h: [2]string{A0, B1}, pile: "8S", draws: "5D", dealer: 1, goal: 50},
			script: "0 pass; 1 pass; 0 draw; 0 knock 5D; !0 next|game is over; 0 again; 1 again", check: func(t *testing.T, g *state) {
				is(t, "over", g.Over, false)
				is(t, "points", g.Points, [2]int{})
				is(t, "first dealer", g.FirstDealer, 0)
				is(t, "turn", g.Turn, 1)
				is(t, "wins", g.Wins, [2]int{1, 0})
			}},
	}
}

// TestRules: the rule table, each case a hand set up by hand and a script of both seats.
func TestRules(t *testing.T) {
	cases := ruleCases()
	if len(cases) < 50 {
		t.Fatalf("only %d cases", len(cases))
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := build(t, c.d)
			run(t, g, c.pre)
			if c.stock > 0 {
				shrink(g, c.stock)
				if err := g.valid(); err != nil {
					t.Fatal(err)
				}
			}
			run(t, g, c.script)
			if c.check != nil {
				c.check(t, g)
			}
		})
	}
}

// TestViewRestOfElevenCards: after the draw a hand holds eleven cards, so its rest may pass 100 (106 here); the
// view of such a hand passes the check a tablet makes on a game room's view. Eleven tens are the most: 111 is refused.
func TestViewRestOfElevenCards(t *testing.T) {
	g := build(t, deal{h: [2]string{"TS TH JC JD QS QH KC KD 9C 9D", "2C 3C 4C 5H 6H 7H 2D 3D 4D 5S"}, pile: "AS",
		draws: "8S", dealer: 1})
	run(t, g, "0 pass; 1 pass")
	if err := g.ActFor(0, json.RawMessage(`{"draw":true}`)); err != nil {
		t.Fatal(err)
	}
	is(t, "step", g.Step, stepDiscard)
	b, err := json.Marshal(g.ViewFor(0))
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckView(b); err != nil {
		t.Fatalf("CheckView: %v\n%s", err, b)
	}
	var v view
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	is(t, "rest", v.Rest, 106)
	v.Rest = 111
	if b, err = json.Marshal(v); err != nil {
		t.Fatal(err)
	}
	if CheckView(b) == nil {
		t.Error("a rest of 111 passes the check")
	}
}

func TestMelds(t *testing.T) {
	for _, c := range []struct {
		cs   string
		want bool
	}{
		{"7H 7D 7C", true},
		{"7H 7D 7C 7S", true},
		{"7H 7D", false},
		{"AS 2S 3S", true},
		{"QS KS AS", false},
		{"KS AS 2S", false},
		{"5H 6H 7H 8H 9H", true},
		{"9H 5H 7H 6H 8H", true},
		{"5H 6H 8H", false},
		{"5H 6D 7H", false},
		{"TC JC QC KC", true},
	} {
		if got := isMeld(parse(c.cs)); got != c.want {
			t.Errorf("isMeld(%s) = %v, want %v", c.cs, got, c.want)
		}
	}
	for _, c := range []struct {
		m, c string
		want bool
	}{
		{"7H 7D 7C", "7S", true},
		{"7H 7D 7C 7S", "7S", false},
		{"2S 3S 4S", "AS", true},
		{"2S 3S 4S", "5S", true},
		{"JS QS KS", "AS", false},
		{"2S 3S 4S", "6S", false},
		{"2S 3S 4S", "5H", false},
	} {
		if got := fits(parse(c.m), one(c.c)); got != c.want {
			t.Errorf("fits(%s, %s) = %v, want %v", c.m, c.c, got, c.want)
		}
	}
}

func TestBestGrouping(t *testing.T) {
	for _, c := range []struct {
		hand string
		rest int
		dead string
	}{
		{"7H 7S 7D 8H 9H", 14, "7S 7D"}, // the 7 of hearts fits the set and the run: the run leaves less
		{"5H 6H 7H 7S 7D 7C", 0, ""},    // the 7 of hearts in the run, the other sevens a set
		{"5H 6H 7H 7S 7D", 11, "5H 6H"}, // the set leaves 5+6, the run 7+7
		{"AS 2S 3S KH", 10, "KH"},       // the ace low
		{"QS KS AS", 21, "QS KS AS"},    // no run round the corner
		{"AH AS AD 2H 3H", 2, "AS AD"},  // the run leaves 1+1, the aces 2+3
		{"KS KH KD KC QS JS", 0, ""},    // J-Q-K of spades and three kings beat four kings
		{A0, 10, "KD"},
		{B1, 67, B1},
		{K, 11, "5C 6D"},
		{"", 0, ""},
	} {
		g := best(parse(c.hand))
		if g.Rest != c.rest || sum(g.Dead) != g.Rest {
			t.Errorf("best(%s): rest %d (dead %v), want %d", c.hand, g.Rest, g.Dead, c.rest)
		}
		if d := parse(c.dead); len(d) != len(g.Dead) || !cards.HasAll(g.Dead, d) {
			t.Errorf("best(%s): dead %v, want %s", c.hand, g.Dead, c.dead)
		}
		for _, m := range g.Melds {
			if !isMeld(m) {
				t.Errorf("best(%s): %v is no meld", c.hand, m)
			}
		}
	}
}

// slowBest: a second, plain search: every split of the hand into melds and a rest, over the subsets of the hand.
func slowBest(h []cards.Card) int {
	n := len(h)
	meld := make([]bool, 1<<n)
	cs := make([]cards.Card, 0, n)
	for m := range 1 << n {
		if bits.OnesCount(uint(m)) >= 3 {
			cs = cs[:0]
			for i := range n {
				if m>>i&1 == 1 {
					cs = append(cs, h[i])
				}
			}
			meld[m] = isMeld(cs)
		}
	}
	memo := make([]int, 1<<n)
	for i := range memo {
		memo[i] = -1
	}
	var f func(free int) int
	f = func(free int) int {
		if free == 0 {
			return 0
		}
		if memo[free] >= 0 {
			return memo[free]
		}
		i := bits.TrailingZeros(uint(free))
		v := value(h[i]) + f(free&^(1<<i))
		others := free &^ (1 << i)
		for s := others; ; s = (s - 1) & others {
			if m := s | 1<<i; meld[m] {
				v = min(v, f(free&^m))
			}
			if s == 0 {
				break
			}
		}
		memo[free] = v
		return v
	}
	return f(1<<n - 1)
}

// TestGroupingAgainstSlowSearch: the exact grouping agrees with the plain search on 20,000 hands of 10 and 11
// cards; half come from a narrow deck (few ranks) so the melds cross each other often.
func TestGroupingAgainstSlowSearch(t *testing.T) {
	r := rand.New(rand.NewPCG(30, 2))
	n := 20_000
	if testing.Short() {
		n = 2000
	}
	for i := range n {
		var pool []cards.Card
		if i%2 == 0 {
			pool = cards.Deck52()
		} else {
			lo := 1 + r.IntN(8)
			for rk := lo; rk < lo+5+r.IntN(2); rk++ {
				for s := range 4 {
					pool = append(pool, cards.Of(rk, s))
				}
			}
		}
		r.Shuffle(len(pool), func(a, b int) { pool[a], pool[b] = pool[b], pool[a] })
		h := pool[:10+i%2]
		g := best(h)
		if want := slowBest(h); g.Rest != want {
			t.Fatalf("hand %v: best %d, slow search %d", h, g.Rest, want)
		}
		var all []cards.Card
		for _, m := range g.Melds {
			if !isMeld(m) {
				t.Fatalf("hand %v: %v is no meld", h, m)
			}
			all = append(all, m...)
		}
		all = append(all, g.Dead...)
		if len(all) != len(h) || !cards.HasAll(all, h) || sum(g.Dead) != g.Rest {
			t.Fatalf("hand %v: the grouping %v / %v does not split it", h, g.Melds, g.Dead)
		}
	}
}

// layOffByTablet: the other's lay-off as the tablet's seat plays it, to the count of the hand.
func layOffByTablet(t *testing.T, g *state, lv int, r *rand.Rand) {
	t.Helper()
	for g.Step == stepLayoff {
		p := g.Turn
		if a := decide(g.knowFor(p), lv, r); g.do(p, a) != nil {
			t.Fatalf("level %d: %s is refused", lv, actionText(a))
		}
	}
}

// TestTabletLaysOffRunsFirst: the 7 of hearts fits the knocker's sevens and, below it, the run from the 8. The
// tablet's seat puts it on the run, so the 6 of hearts goes too.
func TestTabletLaysOffRunsFirst(t *testing.T) {
	g := build(t, deal{h: [2]string{"7S 7D 7C 8H 9H TH AC 2C 3C 2S", "6H 7H KS KD KC QS QD QC 4D 5S"}, pile: "AD",
		draws: "JS", dealer: 1})
	run(t, g, "0 pass; 1 pass; 0 draw; 0 knock JS")
	layOffByTablet(t, g, 1, rand.New(rand.NewPCG(1, 1)))
	is(t, "row", lastRow(g), row{Winner: 0, Points: 7, Kind: kindKnock, Knocker: 0, Rest: [2]int{2, 9}})
}

// plainLeast: the least rest a hand can reach against the knocker's melds, by a plain search of its own: every
// split of the hand into melds and loose cards, and every order of laying loose cards off, onto any meld.
func plainLeast(hand []cards.Card, knock [][]cards.Card) int {
	n := len(hand)
	var melds []int
	for m := range 1 << n {
		var cs []cards.Card
		for i := range n {
			if m>>i&1 == 1 {
				cs = append(cs, hand[i])
			}
		}
		if isMeld(cs) {
			melds = append(melds, m)
		}
	}
	seen := map[string]bool{} // lay-off states already tried: the loose cards and the knocker's melds
	least := 1 << 30
	var lay func(dead []cards.Card, onto [][]cards.Card)
	lay = func(dead []cards.Card, onto [][]cards.Card) {
		key := fmt.Sprint(dead, onto)
		if seen[key] {
			return
		}
		seen[key] = true
		least = min(least, sum(dead))
		for j, c := range dead {
			for i, m := range onto {
				grown := sortMeld(append(slices.Clone(m), c))
				if !isMeld(grown) {
					continue
				}
				next := slices.Clone(onto)
				next[i] = grown
				lay(append(slices.Clone(dead[:j]), dead[j+1:]...), next)
			}
		}
	}
	var split func(free, loose int)
	split = func(free, loose int) {
		if free == 0 {
			var dead []cards.Card
			for i := range n {
				if loose>>i&1 == 1 {
					dead = append(dead, hand[i])
				}
			}
			lay(dead, knock)
			return
		}
		low := free & -free
		split(free&^low, loose|low)
		for _, m := range melds {
			if m&low != 0 && m&free == m {
				split(free&^m, loose)
			}
		}
	}
	split(1<<n-1, 0)
	return least
}

// TestOtherReachesLeastRest: over 2,000 random knocks, the rest the other reaches, its melds chosen by the game and
// its cards laid off by the tablet's seat, is the least a plain search finds. The knocker holds three melds and a
// card; half the hands come from eight ranks, so that melds cross and many cards fit.
func TestOtherReachesLeastRest(t *testing.T) {
	r := rand.New(rand.NewPCG(30, 7))
	knocks, regrouped := 0, 0
	for knocks < 2000 {
		lo, width := 1, 13
		if r.IntN(2) == 0 {
			lo, width = 1+r.IntN(6), 8
		}
		var used []cards.Card
		add := func(cs ...cards.Card) bool {
			for _, c := range cs {
				if cards.Has(used, c) {
					return false
				}
			}
			used = append(used, cs...)
			return true
		}
		for melds := 0; melds < 3; {
			var m []cards.Card
			if r.IntN(2) == 0 {
				rank, out := lo+r.IntN(width), r.IntN(4)
				for s := range 4 {
					if s != out {
						m = append(m, cards.Of(rank, s))
					}
				}
			} else {
				from, s := lo+r.IntN(width-2), r.IntN(4)
				m = []cards.Card{cards.Of(from, s), cards.Of(from+1, s), cards.Of(from+2, s)}
			}
			if add(m...) {
				melds++
			}
		}
		var pool []cards.Card
		for _, c := range cards.Deck52() {
			if c.Rank() >= lo && c.Rank() < lo+width && !cards.Has(used, c) {
				pool = append(pool, c)
			}
		}
		r.Shuffle(len(pool), func(a, b int) { pool[a], pool[b] = pool[b], pool[a] })
		// the knocker's tenth card, the other's ten, the open card, the knocker's draw (laid face down)
		mine := append(slices.Clone(used), pool[0])
		theirs, pile, down := pool[1:11], pool[11], pool[12]
		if rest(mine) == 0 {
			continue // gin: nothing is laid off
		}
		g := build(t, deal{h: [2]string{strings.Trim(fmt.Sprint(mine), "[]"), strings.Trim(fmt.Sprint(theirs), "[]")},
			pile: pile.String(), draws: down.String(), dealer: 1})
		for _, a := range []action{{Pass: true}, {Pass: true}, {Draw: true}, {Knock: ptr(down)}} {
			if err := g.do(g.Turn, a); err != nil {
				t.Fatalf("%s: %v", actionText(a), err)
			}
		}
		knocks++
		var onto [][]cards.Card
		for _, m := range g.Melds[0] {
			onto = append(onto, slices.Clone(m))
		}
		layOffByTablet(t, g, 1+r.IntN(levels), r)
		want := plainLeast(theirs, onto)
		if got := lastRow(g).Rest[1]; got != want {
			t.Fatalf("knocker %v melds %v; other %v: rest %d, a plain search finds %d", mine, onto, theirs, got, want)
		}
		if want < afterLayOff(best(theirs).Dead, onto) {
			regrouped++
		}
		if err := g.valid(); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("%d knocks; %d where another grouping than the lowest ends lower", knocks, regrouped)
	if regrouped < 20 {
		t.Fatalf("only %d knocks where the grouping matters", regrouped)
	}
}

// TestHostileSaves: a save with a wrong number anywhere does not load.
func TestHostileSaves(t *testing.T) {
	g := build(t, deal{h: [2]string{A0, B2}, pile: "8S", draws: "5D", dealer: 1})
	run(t, g, "0 pass; 1 pass; 0 draw; 0 knock 5D; 1 off 8H @9H")
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatalf("the good save: %v", err)
	}
	g2 := build(t, deal{h: [2]string{A0, B1}, pile: "8S", draws: "5D", dealer: 1})
	run(t, g2, "0 pass; 1 pass; 0 draw")
	mid, _ := g2.Save()
	bad := []struct {
		name string
		from []byte
		edit func(m map[string]any)
	}{
		{"a goal of 70", good, func(m map[string]any) { m["goal"] = 70 }},
		{"a dealer of 2", good, func(m map[string]any) { m["dealer"] = 2 }},
		{"a card twice", mid, func(m map[string]any) { m["pile"] = []any{"8S", "AS"} }},
		{"a card missing", mid, func(m map[string]any) { m["pile"] = []any{} }},
		{"a hand of 12 in the lay step", mid, func(m map[string]any) {
			h := m["hands"].([]any)
			h[0] = append(h[0].([]any), m["pile"].([]any)[0])
			m["pile"] = []any{}
		}},
		{"the turn of the other", mid, func(m map[string]any) { m["turn"] = 1 }},
		{"a step that does not exist", mid, func(m map[string]any) { m["step"] = "cheat" }},
		{"points beside the sheet", mid, func(m map[string]any) { m["points"] = []any{30, 0} }},
		{"a sheet row of a knock at 11", mid, func(m map[string]any) {
			m["sheet"] = []any{map[string]any{"winner": 0, "points": 9, "kind": "knock", "knocker": 0, "rest": []any{11, 20}}}
			m["points"], m["won"] = []any{9, 0}, []any{1, 0}
		}},
		{"a sheet row with a wrong sum", mid, func(m map[string]any) {
			m["sheet"] = []any{map[string]any{"winner": 0, "points": 12, "kind": "knock", "knocker": 0, "rest": []any{5, 20}}}
			m["points"], m["won"] = []any{12, 0}, []any{1, 0}
		}},
		{"two passes kept", mid, func(m map[string]any) { m["passes"] = 2 }},
		{"a taken card not in the hand", mid, func(m map[string]any) { m["taken"] = []any{"8S"} }},
		{"a laid-off card the other never held", good, func(m map[string]any) { m["laid"] = []any{"QH"} }},
		{"a meld that is none", good, func(m map[string]any) {
			ms := m["melds"].([]any)
			ms[0] = []any{[]any{"AS", "2S", "TH"}}
		}},
		{"two cards face down", good, func(m map[string]any) { m["down"] = []any{"5D", "4H"} }},
		{"over with wrong totals", good, func(m map[string]any) {
			m["over"], m["winner"], m["totals"] = true, 0, []any{1, 1}
		}},
		{"a pick the hand does not hold", mid, func(m map[string]any) { m["picks"] = []any{[]any{"QC"}, []any{}} }},
		{"an unknown field", mid, func(m map[string]any) { m["cheat"] = 1 }},
		{"a stock of one card", mid, func(m map[string]any) {
			s := m["stock"].([]any)
			m["pile"] = append(slices.Clone(s[:len(s)-1]), m["pile"].([]any)...)
			m["stock"] = s[len(s)-1:]
		}},
		{"a long last line", mid, func(m map[string]any) { m["last"] = []any{strings.Repeat("x", 90), ""} }},
	}
	for _, c := range bad {
		var m map[string]any
		if err := json.Unmarshal(c.from, &m); err != nil {
			t.Fatal(err)
		}
		c.edit(m)
		b, _ := json.Marshal(m)
		if _, err := load(b); err == nil {
			t.Errorf("%s: the save loads", c.name)
		}
	}
	for _, s := range []string{"", "null", "[]", `{"goal":100}`, "{"} {
		if _, err := load([]byte(s)); err == nil {
			t.Errorf("%q loads", s)
		}
	}
}

func TestNewGameOptions(t *testing.T) {
	for _, o := range []string{`{"goal":70}`, `{"level":4}`, `{"mode":"x"}`, `{"goal":"100"}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("%s: accepted", o)
		}
	}
	for _, goal := range []int{50, 100, 150} {
		g := mk(t, `{"goal":`+strconv.Itoa(goal)+`}`, 3)
		if g.Goal != goal || g.Dealer != 1 || g.Turn != 0 {
			t.Errorf("goal %d: dealer %d turn %d", g.Goal, g.Dealer, g.Turn)
		}
	}
}
