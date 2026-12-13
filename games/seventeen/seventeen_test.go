package seventeen

import (
	"encoding/json"
	"math"
	"math/rand/v2"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

func fresh(t testing.TB, seed uint64) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(`{}`), kit.Rand(seed, seed^0x5eed))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func whole(t testing.TB, g *state) {
	t.Helper()
	piles := [][]cards.Card{g.Pack, g.Dealer}
	for _, h := range g.Hands {
		piles = append(piles, h.Cards)
	}
	if err := cards.Check(cards.Deck52(), true, piles...); err != nil {
		t.Fatalf("the pack is not whole: %v", err)
	}
}

// TestPackWholeAndFair: each round deals from one whole pack, each card once; over 20,000 seeded rounds each
// of the 52 cards is the first card dealt within 3 standard deviations of 20,000/52.
func TestPackWholeAndFair(t *testing.T) {
	const rounds = 20_000
	g := fresh(t, 7)
	var first [cards.Size]int
	for range rounds {
		g.Chips = 1000
		if err := g.Act(json.RawMessage(`{"deal":1}`)); err != nil {
			t.Fatal(err)
		}
		whole(t, g)
		first[g.Hands[0].Cards[0]]++
		for g.Play {
			if err := g.Act(json.RawMessage(`{"stand":true}`)); err != nil {
				t.Fatal(err)
			}
		}
		whole(t, g)
	}
	p := 1.0 / cards.Size
	mean, sd := rounds*p, math.Sqrt(rounds*p*(1-p))
	worst := 0.0
	for c, n := range first {
		z := math.Abs(float64(n)-mean) / sd
		worst = max(worst, z)
		if z > 3 {
			t.Errorf("%s came first %d times: %.1f standard deviations from %.0f", cards.Card(c), n, z, mean)
		}
	}
	t.Logf("first card: mean %.1f, sd %.1f, the farthest card %.2f sd away", mean, sd, worst)
}

// standFrom17: take a card below 17, stand from 17. No double, no split.
func standFrom17(g *state) {
	for g.Play {
		n, _ := count(g.Hands[g.At].Cards)
		a := `{"stand":true}`
		if n < 17 {
			a = `{"card":true}`
		}
		if err := g.Act(json.RawMessage(a)); err != nil {
			panic(err)
		}
	}
}

// exactStandFrom17 is the expected result of one round of "stand from 17", in stakes, worked out over every
// order of the pack (a second count that shares no code with the game): one pack of 52, the dealer looks at
// the face-down card, draws to 16 and stands on 17; 21 from two cards pays 3 to 2.
func exactStandFrom17() float64 {
	var c [11]int // cards left of each value 1..10
	for v := 1; v <= 9; v++ {
		c[v] = 4
	}
	c[10] = 16
	left := 52
	pick := func(f func(v int, p float64) float64) float64 {
		s := 0.0
		for v := 1; v <= 10; v++ {
			if c[v] == 0 {
				continue
			}
			p := float64(c[v]) / float64(left)
			c[v]--
			left--
			s += p * f(v, p)
			c[v]++
			left++
		}
		return s
	}
	best := func(hard int, ace bool) int {
		if ace && hard+10 <= 21 {
			return hard + 10
		}
		return hard
	}
	var dealer func(person, hard int, ace bool) float64
	dealer = func(person, hard int, ace bool) float64 {
		d := best(hard, ace)
		switch {
		case d > 21 || d >= 17 && person > d:
			return 1
		case d >= 17 && person == d:
			return 0
		case d >= 17:
			return -1
		}
		return pick(func(v int, _ float64) float64 { return dealer(person, hard+v, ace || v == 1) })
	}
	var person func(hard int, ace bool, dHard int, dAce bool) float64
	person = func(hard int, ace bool, dHard int, dAce bool) float64 {
		n := best(hard, ace)
		if n > 21 {
			return -1
		}
		if n >= 17 {
			return dealer(n, dHard, dAce)
		}
		return pick(func(v int, _ float64) float64 { return person(hard+v, ace || v == 1, dHard, dAce) })
	}
	return pick(func(p1 int, _ float64) float64 {
		return pick(func(d1 int, _ float64) float64 {
			return pick(func(p2 int, _ float64) float64 {
				return pick(func(d2 int, _ float64) float64 {
					pn := p1+p2 == 11 && (p1 == 1 || p2 == 1)
					dn := d1+d2 == 11 && (d1 == 1 || d2 == 1)
					switch {
					case pn && dn:
						return 0
					case pn:
						return 1.5
					case dn:
						return -1
					}
					return person(p1+p2, p1 == 1 || p2 == 1, d1+d2, d1 == 1 || d2 == 1)
				})
			})
		})
	})
}

// TestPayoutStandFrom17: 200,000 seeded rounds of "stand from 17" at a stake of 10. The sum of what came back
// minus the stakes lies within 4 standard deviations of what the rules give: the exact expectation times the
// rounds. The exact expectation is about -0.057 of a stake (the person can go over 21 first): about -114,000.
func TestPayoutStandFrom17(t *testing.T) {
	rounds := 200_000
	if testing.Short() {
		rounds = 20_000
	}
	const stake = 10
	exact := exactStandFrom17()
	g := fresh(t, 17)
	sum, sq := 0, 0.0
	for range rounds {
		g.Chips = 1000
		if err := g.Act(json.RawMessage(`{"deal":10}`)); err != nil {
			t.Fatal(err)
		}
		standFrom17(g)
		sum += g.Net
		sq += float64(g.Net * g.Net)
	}
	n := float64(rounds)
	sd := math.Sqrt(sq/n - math.Pow(float64(sum)/n, 2))
	want := exact * stake * n
	lo, hi := want-4*sd*math.Sqrt(n), want+4*sd*math.Sqrt(n)
	t.Logf("exact %.5f of a stake; %d rounds: sum %d, the rules give %.0f, range %.0f to %.0f", exact, rounds, sum, want, lo, hi)
	if float64(sum) < lo || float64(sum) > hi {
		t.Fatalf("sum %d outside %.0f to %.0f", sum, lo, hi)
	}
	if exact > -0.04 || exact < -0.08 {
		t.Fatalf("the exact expectation %.4f is not the few hundredths a stake the dealer's rule gives", exact)
	}
}

// randomAct: any action, legal or not, with stakes the stack may not pay.
func randomAct(r *rand.Rand) string {
	all := []string{`{"card":true}`, `{"stand":true}`, `{"double":true}`, `{"split":true}`, `{"again":true}`,
		`{"deal":1}`, `{"deal":5}`, `{"deal":10}`, `{"deal":25}`, `{"deal":7}`, `{"deal":-1}`, `{"deal":1000}`,
		`{"card":true,"stand":true}`, `{}`, `{"nosuch":1}`, `{"deal":"10"}`}
	return all[r.IntN(len(all))]
}

// TestChipsNeverBelowZero: random play, legal and not, from many seeds: the stack never goes below 0, a refused
// action changes nothing, every state saves and loads, and the pack stays whole.
func TestChipsNeverBelowZero(t *testing.T) {
	steps := 0
	for seed := range uint64(300) {
		g := fresh(t, seed)
		r := rand.New(rand.NewPCG(seed, 99))
		for range 600 {
			before, _ := g.Save()
			err := g.Act(json.RawMessage(randomAct(r)))
			after, _ := g.Save()
			if err != nil && string(before) != string(after) {
				t.Fatalf("a refused action changed the game")
			}
			if g.Chips < 0 {
				t.Fatalf("chips %d", g.Chips)
			}
			if len(g.Hands) > 0 {
				whole(t, g)
			}
			h, err := load(after)
			if err != nil {
				t.Fatalf("seed %d: a state of play does not load: %v\n%s", seed, err, after)
			}
			if b, _ := h.Save(); string(b) != string(after) {
				t.Fatalf("the save changed on a load")
			}
			steps++
		}
	}
	t.Logf("%d steps", steps)
}

// TestHostileSaves: saves that no play can make are refused.
func TestHostileSaves(t *testing.T) {
	g := stacked(t, 100, 10, "8S TH 8D 7D TC 3C")
	act(g, "split")
	mid, _ := g.Save()
	g2 := stacked(t, 100, 10, "TS TH 9S 6D 5C")
	act(g2, "stand")
	end, _ := g2.Save()
	for _, s := range [][]byte{mid, end} {
		if _, err := load(s); err != nil {
			t.Fatalf("a good save is refused: %v\n%s", err, s)
		}
	}
	// grow moves the top n cards of the pack into hand i, so the pack stays whole; fix sets the rest true.
	grow := func(src []byte, i, n int, fix func(g *state)) string {
		var g state
		if err := json.Unmarshal(src, &g); err != nil {
			t.Fatal(err)
		}
		for range n {
			g.Hands[i].Cards = append(g.Hands[i].Cards, g.Pack[len(g.Pack)-1])
			g.Pack = g.Pack[:len(g.Pack)-1]
		}
		if fix != nil {
			fix(&g)
		}
		b, _ := json.Marshal(&g)
		return string(b)
	}
	g3 := stacked(t, 100, 10, "TS 9D TH 8D 5C")
	act(g3, "card") // TS TH 5C: over 21, the round ends lost
	bust, _ := g3.Save()
	g4 := stacked(t, 100, 10, "TS 9D 6H 8D 5C")
	act(g4, "card") // TS 6H 5C: 21, the hand stands by itself and wins against 17
	full, _ := g4.Save()
	for _, s := range [][]byte{bust, full} {
		if _, err := load(s); err != nil {
			t.Fatalf("a good save is refused: %v\n%s", err, s)
		}
	}
	g5 := stacked(t, 100, 10, "8S TH 8D 7D 2C 3C 4C")
	act(g5, "split") // 8S 2C in play, 8D 3C waits, 4C on top of the pack
	split, _ := g5.Save()
	if _, err := load(split); err != nil {
		t.Fatalf("a good save is refused: %v\n%s", err, split)
	}
	lost := func(g *state) { g.Hands[0].Result, g.Hands[0].Back, g.Net, g.Chips = "loss", 0, -10, 90 }
	edit := func(src []byte, from, to string) string {
		s := string(src)
		if !strings.Contains(s, from) {
			t.Fatalf("no %q in %s", from, s)
		}
		return strings.Replace(s, from, to, 1)
	}
	bad := map[string]string{
		"not json":                    "{",
		"empty":                       "",
		"null":                        "null",
		"an unknown field":            edit(end, `{"chips"`, `{"cheat":1,"chips"`),
		"chips below 0":               edit(end, `"chips":90`, `"chips":-1`),
		"chips too many":              edit(end, `"chips":90`, `"chips":1000000000`),
		"high below chips":            edit(end, `"chips":90`, `"chips":150`),
		"a stake not offered":         edit(end, `"stake":10`, `"stake":7`),
		"rounds below 0":              edit(end, `"rounds":1`, `"rounds":-1`),
		"a card twice":                edit(end, `"dealer":["TH","6D"`, `"dealer":["TH","TH"`),
		"a card that is none":         edit(end, `"dealer":["TH"`, `"dealer":["ZZ"`),
		"a card as a number":          edit(end, `"dealer":["TH"`, `"dealer":[9`),
		"no pack":                     edit(end, `"pack":[`, `"pack":null,"x":[`),
		"a result untrue":             edit(end, `"result":"loss"`, `"result":"win"`),
		"trailing text":               string(end) + "x",
		"a payout untrue":             edit(end, `"back":0`, `"back":20`),
		"three hands":                 edit(mid, `"hands":[`, `"hands":[{"cards":["2S","3S"],"stake":10,"doubled":false,"done":true,"result":"","back":0},`),
		"stake of a hand":             edit(mid, `"stake":10,"doubled":false,"done":false`, `"stake":25,"doubled":false,"done":false`),
		"hand in play past":           edit(mid, `"at":0`, `"at":5`),
		"net untrue":                  edit(end, `"net":-10`, `"net":10`),
		"play with a result":          edit(mid, `"result":""`, `"result":"win"`),
		"a huge number":               edit(end, `"chips":90`, `"chips":1e400`),
		"a long text":                 edit(end, `"result":"loss"`, `"result":"`+strings.Repeat("x", 100_000)+`"`),
		"many cards":                  edit(end, `"pack":[`, `"pack":[`+strings.Repeat(`"2S",`, 5000)),
		"cards after over 21":         grow(bust, 0, 2, nil),
		"a card after 21":             grow(full, 0, 1, lost),
		"an unplayed split hand of 3": grow(split, 1, 1, nil),
	}
	for name, s := range bad {
		if _, err := load([]byte(s)); err == nil {
			t.Errorf("%s: loaded", name)
		}
	}
}

// FuzzLoad: any save either is refused or loads to a game that draws, plays and saves again.
func FuzzLoad(f *testing.F) {
	g := fresh(f, 1)
	b, _ := g.Save()
	f.Add(b)
	for seed := range uint64(12) {
		g := fresh(f, seed)
		r := rand.New(rand.NewPCG(seed, 3))
		for range 40 {
			g.Act(json.RawMessage(randomAct(r)))
			b, _ := g.Save()
			f.Add(b)
		}
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		h, err := load(data)
		if err != nil {
			return
		}
		g := h.(*state)
		r := rand.New(rand.NewPCG(uint64(len(data)), 5))
		for range 8 {
			json.Marshal(g.View())
			g.Act(json.RawMessage(randomAct(r)))
			if g.Chips < 0 {
				t.Fatalf("chips %d", g.Chips)
			}
			b, _ := g.Save()
			if _, err := load(b); err != nil {
				t.Fatalf("a loaded game played to a state that does not load: %v\n%s\nfrom %s", err, b, data)
			}
		}
	})
}
