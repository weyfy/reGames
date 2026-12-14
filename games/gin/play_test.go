package gin

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"

	"gamespaper/kit/cards"
)

// A second, simple rule check, written from the rules alone: it counts a rest with slowBest (gin_test.go), not
// with the grouping of melds.go, and tests a lay-off by the meld rule itself.

// legal tells whether player p may do a now, by the rules text.
func legal(g *state, p int, a action) bool {
	if g.Over || p != g.Turn {
		return false
	}
	in := func(c cards.Card) bool {
		for _, x := range g.Hands[p] {
			if x == c {
				return true
			}
		}
		return false
	}
	switch g.Step {
	case stepFirst:
		return a.Pass || a.Take
	case stepDraw:
		return a.Draw || a.Take && !g.StockOnly && len(g.Pile) > 0
	case stepDiscard:
		c := a.Discard
		if c == nil {
			c = a.Knock
		}
		if c == nil || !in(*c) || len(g.Taken) == 1 && g.Taken[0] == *c {
			return false
		}
		if a.Knock != nil {
			var left []cards.Card
			for _, x := range g.Hands[p] {
				if x != *c {
					left = append(left, x)
				}
			}
			return slowRest(left) <= 10
		}
		return true
	case stepLayoff:
		if a.Done {
			return true
		}
		if a.Layoff == nil {
			return false
		}
		k, i := g.Knocker, *a.Onto
		if !cards.Has(g.Dead[p], *a.Layoff) || i < 0 || i >= len(g.Melds[k]) || len(g.Dead[k]) == 0 {
			return false
		}
		m := g.Melds[k][i]
		for _, x := range m {
			if x == *a.Layoff {
				return false
			}
		}
		return isMeld(append(append([]cards.Card{}, m...), *a.Layoff))
	}
	return false
}

func ptr[T any](x T) *T { return &x }

// candidates: every action player p might try now, legal or not: each card laid and knocked, each card laid off
// onto each meld, the plain actions, and a card of the other hand.
func candidates(g *state, p int) []action {
	out := []action{{Take: true}, {Draw: true}, {Pass: true}, {Done: true}}
	for _, c := range g.Hands[p] {
		out = append(out, action{Discard: ptr(c)}, action{Knock: ptr(c)})
		for i := range 4 {
			out = append(out, action{Layoff: ptr(c), Onto: ptr(i)})
		}
	}
	if o := g.Hands[1-p]; len(o) > 0 {
		out = append(out, action{Discard: ptr(o[0])}, action{Knock: ptr(o[0])})
	}
	return out
}

func actionText(a action) string {
	b, _ := json.Marshal(a)
	return string(b)
}

// slowRest: slowBest, kept per hand: the judge asks about the same hands many times.
var slowSeen = map[string]int{}

func slowRest(h []cards.Card) int {
	k := slices.Clone(h)
	slices.SortFunc(k, func(a, b cards.Card) int { return order(a) - order(b) })
	key := fmt.Sprint(k)
	if v, ok := slowSeen[key]; ok {
		return v
	}
	if len(slowSeen) > 1_000_000 {
		clear(slowSeen)
	}
	v := slowBest(h)
	slowSeen[key] = v
	return v
}

// randomLegal: a random legal action.
func randomLegal(g *state, p int, r *rand.Rand) action {
	var ok []action
	for _, a := range candidates(g, p) {
		if legal(g, p, a) {
			ok = append(ok, a)
		}
	}
	return ok[r.IntN(len(ok))]
}

// randomPlayer: draws from the stock or the pile at random, lays a random card, knocks whenever it may (with a
// random card that allows it), lays off at random.
func randomPlayer(g *state, p int, r *rand.Rand) action {
	if g.Step == stepDiscard {
		var knocks []action
		for _, a := range candidates(g, p) {
			if a.Knock != nil && legal(g, p, a) {
				knocks = append(knocks, a)
			}
		}
		if len(knocks) > 0 {
			return knocks[r.IntN(len(knocks))]
		}
		var lays []action
		for _, a := range candidates(g, p) {
			if a.Discard != nil && legal(g, p, a) {
				lays = append(lays, a)
			}
		}
		return lays[r.IntN(len(lays))]
	}
	return randomLegal(g, p, r)
}

// playChecked plays one game where each player picks among the actions the simple check allows, and the game
// must agree with the simple check on every candidate. Each hand's count is checked against slowBest.
func playChecked(t *testing.T, g *state, r *rand.Rand, choose func(g *state, p int) action) (acts, hands int) {
	t.Helper()
	for !g.Over && hands < 3000 {
		if g.Step == stepScore {
			if err := g.ActFor(0, json.RawMessage(`{"next":true}`)); err != nil {
				t.Fatal(err)
			}
			if g.Mode == cards.Linked {
				if err := g.ActFor(1, json.RawMessage(`{"next":true}`)); err != nil {
					t.Fatal(err)
				}
			}
			continue
		}
		p := g.Turn
		before, _ := g.Save()
		for _, a := range candidates(g, p) {
			if r.IntN(3) != 0 || legal(g, p, a) { // a third of the candidates, each time
				continue
			}
			if err := g.do(p, a); err == nil {
				t.Fatalf("the game took %s that the simple check refuses\n%s", actionText(a), before)
			}
			if after, _ := g.Save(); string(after) != string(before) {
				t.Fatalf("a refused %s changed the game", actionText(a))
			}
		}
		a := choose(g, p)
		if !legal(g, p, a) {
			b, _ := g.Save()
			t.Fatalf("the chooser picked %s that the simple check refuses\n%s", actionText(a), b)
		}
		rows := len(g.Sheet)
		stock := len(g.Stock)
		if err := g.do(p, a); err != nil {
			b, _ := g.Save()
			t.Fatalf("the game refused %s that the simple check allows: %v\n%s", actionText(a), err, b)
		}
		acts++
		if err := g.valid(); err != nil {
			b, _ := g.Save()
			t.Fatalf("after %s: not valid: %v\n%s", actionText(a), err, b)
		}
		if len(g.Sheet) > rows {
			hands++
			x := lastRow(g)
			if x.Kind == kindVoid {
				if a.Discard == nil || stock > lastTwo {
					t.Fatalf("a void hand with %d cards in the stock", stock)
				}
				continue
			}
			k := x.Knocker
			lay := 0
			for _, c := range g.Laid {
				lay += value(c)
			}
			// The other's melds are chosen for the lay-off, not by its lowest rest (TestOtherReachesLeastRest):
			// its rest is what lies in none of them, less the cards laid off. After gin it is the lowest.
			want := [2]int{}
			want[k] = slowBest(g.Hands[k])
			want[1-k] = sum(g.Hands[1-k]) - lay
			for _, m := range g.Melds[1-k] {
				want[1-k] -= sum(m)
			}
			if want != x.Rest {
				t.Fatalf("rests %v, the simple count %v", x.Rest, want)
			}
			if want[k] == 0 && want[1-k] != slowBest(g.Hands[1-k]) {
				t.Fatalf("after gin the other's rest is %d, not its lowest", want[1-k])
			}
			kr, or := x.Rest[k], x.Rest[1-k]
			switch {
			case kr == 0 && (x.Winner != k || x.Points != or+25 || len(g.Laid) > 0):
				t.Fatalf("gin scored %+v", x)
			case kr > 0 && or > kr && (x.Winner != k || x.Points != or-kr):
				t.Fatalf("a knock scored %+v", x)
			case kr > 0 && or <= kr && (x.Winner != 1-k || x.Points != kr-or+25):
				t.Fatalf("a beaten knock scored %+v", x)
			}
			if g.Dealer != x.Winner {
				t.Fatal("the winner does not deal")
			}
		} else if stock <= lastTwo && a.Discard != nil {
			t.Fatal("no void hand with two cards left")
		}
	}
	return acts, hands
}

// TestRandomGames: games of all goals, each action checked by the simple rule check; the players are random,
// or the tablet's levels. GIN_GAMES sets the count.
func TestRandomGames(t *testing.T) {
	games := 600 // about 3800 hands and 150,000 checked actions; the 20,000 hands of the brief are the grouping test's
	if s := os.Getenv("GIN_GAMES"); s != "" {
		games, _ = strconv.Atoi(s)
	}
	if testing.Short() {
		games = 100
	}
	r := rand.New(rand.NewPCG(20, 30))
	acts, hands, ends := 0, 0, map[string]int{}
	for i := range games {
		goal := []int{50, 100, 150}[i%3]
		g := mk(t, `{"mode":"tablet","level":1,"goal":`+strconv.Itoa(goal)+`}`, uint64(i))
		lv := [2]int{r.IntN(4), r.IntN(4)} // 0: random
		a, h := playChecked(t, g, r, func(g *state, p int) action {
			if lv[p] == 0 { // any legal action, but a knock whenever it may: else two such seats void forever
				return randomPlayer(g, p, r)
			}
			return decide(g.knowFor(p), lv[p], r)
		})
		acts, hands = acts+a, hands+h
		for _, x := range g.Sheet {
			ends[x.Kind]++
		}
	}
	t.Logf("%d games, %d hands, %d actions checked, hands by end %v", games, hands, acts, ends)
	if hands < 4*games || ends[kindGin] == 0 || ends[kindVoid] == 0 || ends[kindUnder] == 0 {
		t.Fatalf("only %d hands", hands)
	}
}

// TestSecrecy: in every step of random games, no view of either seat names a card of the other hand (before a
// knock), of the stock, or the card laid face down.
func TestSecrecy(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	views := 0
	for i := range 200 {
		mode := cards.Tablet
		if i%2 == 1 {
			mode = cards.Linked
		}
		g := mk(t, `{"mode":"`+mode+`","level":2,"goal":50}`, uint64(i))
		look := func() {
			for seat := range g.Seats() {
				hidden := append(append([]cards.Card{}, g.Stock...), g.Down...)
				if g.Knocker < 0 {
					for _, c := range g.Hands[1-seat] {
						if !cards.Has(g.Picks[1-seat], c) { // a card taken from the pile was seen by both
							hidden = append(hidden, c)
						}
					}
				}
				b, err := json.Marshal(g.ViewFor(seat))
				if err != nil {
					t.Fatal(err)
				}
				if err := CheckView(b); err != nil {
					t.Fatalf("CheckView: %v\n%s", err, b)
				}
				if l := cards.Leaks(b, hidden); len(l) > 0 {
					t.Fatalf("seat %d sees %v\n%s", seat, l, b)
				}
				views++
			}
		}
		for !g.Over {
			look()
			if g.Step == stepScore {
				for s := range g.Seats() {
					if err := g.ActFor(s, json.RawMessage(`{"next":true}`)); err != nil {
						t.Fatal(err)
					}
				}
				continue
			}
			p := g.Turn
			if err := g.do(p, decide(g.knowFor(p), 1+r.IntN(3), r)); err != nil {
				t.Fatal(err)
			}
		}
		look()
	}
	t.Logf("%d views read", views)
}

// hideSwap: the same game as player p knows it, with every card p cannot know dealt anew between the other hand
// and the stock: the other's cards taken from the pile stay, each keeps its count.
func hideSwap(g *state, p int, r *rand.Rand) *state {
	b, _ := g.Save()
	h0, err := load(b)
	if err != nil {
		panic(err)
	}
	h := h0.(*state)
	o := 1 - p
	free := func(c cards.Card) bool { return !cards.Has(h.Picks[o], c) }
	pool := append([]cards.Card{}, h.Stock...)
	for _, c := range h.Hands[o] {
		if free(c) {
			pool = append(pool, c)
		}
	}
	r.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	at := 0
	for i, c := range h.Hands[o] {
		if free(c) {
			h.Hands[o][i] = pool[at]
			at++
		}
	}
	for i := range h.Stock {
		h.Stock[i] = pool[at]
		at++
	}
	return h
}

// TestBlind: the tablet's choice is the same when the other hand and the stock change (before a knock; after it
// the hands lie open).
func TestBlind(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 8))
	checked, changed := 0, 0
	for i := range 120 {
		g := mk(t, `{"mode":"linked","level":3,"goal":50}`, uint64(1000+i))
		for !g.Over {
			if g.Step == stepScore {
				g.ActFor(0, json.RawMessage(`{"next":true}`))
				g.ActFor(1, json.RawMessage(`{"next":true}`))
				continue
			}
			p := g.Turn
			lv := 1 + r.IntN(3)
			seed := r.Uint64() // both choices draw the same chance numbers
			a := decide(g.knowFor(p), lv, rand.New(rand.NewPCG(seed, 1)))
			if g.Knocker < 0 {
				h := hideSwap(g, p, r)
				if err := h.valid(); err != nil {
					t.Fatalf("the swapped game is not valid: %v", err)
				}
				if mustJSON(g.Hands) != mustJSON(h.Hands) {
					changed++
				}
				if b := decide(h.knowFor(p), lv, rand.New(rand.NewPCG(seed, 1))); actionText(a) != actionText(b) {
					t.Fatalf("level %d: %s, but %s when the hidden cards change", lv, actionText(a), actionText(b))
				}
				checked++
			}
			if err := g.do(p, a); err != nil {
				t.Fatalf("level %d chose %s: %v", lv, actionText(a), err)
			}
		}
	}
	if changed < checked/2 {
		t.Fatalf("the swap changed only %d of %d positions", changed, checked)
	}
	t.Logf("%d choices, %d with another hidden hand", checked, changed)
}

func mustJSON(x any) string {
	b, err := json.Marshal(x)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// duel: games to the goal, level a at seat 0 and level b at seat 1 (0: the random player); the games each won
// and the hands played.
func duel(t *testing.T, a, b, games int, seed uint64) (wins [2]int, hands int) {
	r := rand.New(rand.NewPCG(seed, 99))
	lv := [2]int{a, b}
	for i := range games {
		g := mk(t, `{"mode":"linked","level":1,"goal":100}`, seed*100_000+uint64(i))
		g.FirstDealer = i % 2
		g.rnd = rand.New(rand.NewPCG(seed*100_000+uint64(i), 2)) // a linked game deals from the secure source; the duel's deals come from its seed
		g.start()
		for !g.Over {
			if g.Step == stepScore {
				g.ActFor(0, json.RawMessage(`{"next":true}`))
				g.ActFor(1, json.RawMessage(`{"next":true}`))
				continue
			}
			p := g.Turn
			var x action
			if lv[p] == 0 {
				x = randomPlayer(g, p, r)
			} else {
				x = decide(g.knowFor(p), lv[p], r)
			}
			if err := g.do(p, x); err != nil {
				t.Fatalf("level %d: %s: %v", lv[p], actionText(x), err)
			}
		}
		hands += len(g.Sheet)
		if g.Totals[0] > g.Totals[1] {
			wins[0]++
		} else if g.Totals[1] > g.Totals[0] {
			wins[1]++
		}
	}
	return wins, hands
}

// TestDuelRepeats: a duel deals from its seed, not from the secure source of a linked game, so the strength
// numbers are the same on every run.
func TestDuelRepeats(t *testing.T) {
	w1, h1 := duel(t, 3, 2, 4, 5)
	w2, h2 := duel(t, 3, 2, 4, 5)
	if w1 != w2 || h1 != h2 {
		t.Errorf("the same duel twice: wins %v and %v, hands %d and %d", w1, w2, h1, h2)
	}
}

// TestStrength: games to 100, half with each level at each seat: each level wins more points than the next lower
// one in at least 58 of 100 games, and level 1 beats the random player in at least 90 of 100. 300 games each way:
// Strong's lead over Fair is some 65 of 100, and 200 games left a run of bad deals too near the bar. GIN_DUELS sets
// the games each way.
func TestStrength(t *testing.T) {
	games := 300
	if s := os.Getenv("GIN_DUELS"); s != "" {
		games, _ = strconv.Atoi(s)
	}
	if testing.Short() {
		games = 10
	}
	for _, c := range []struct {
		hi, lo int
		least  float64
	}{{1, 0, 90}, {2, 1, 58}, {3, 2, 58}} {
		w1, h1 := duel(t, c.hi, c.lo, games, uint64(10*c.hi+1))
		w2, h2 := duel(t, c.lo, c.hi, games, uint64(10*c.hi+2))
		won := w1[0] + w2[1]
		rate := float64(won) * 100 / float64(2*games)
		t.Logf("level %d against %d: wins %d of %d games (%.1f of 100); hands %d and %d each way",
			c.hi, c.lo, won, 2*games, rate, h1, h2)
		if !testing.Short() && (rate < c.least || h1 < 200 || h2 < 200) {
			t.Errorf("level %d wins %.1f of 100 against level %d; at least %.0f", c.hi, rate, c.lo, c.least)
		}
	}
}

// TestThinkTime: the tablet's turn at each level: the mean and slowest choice, and the most groupings weighed,
// which the cap holds.
func TestThinkTime(t *testing.T) {
	r := rand.New(rand.NewPCG(41, 42))
	for lv := 1; lv <= levels; lv++ {
		var slow, sum time.Duration
		n, most := 0, 0
		for i := range 30 {
			g := mk(t, `{"mode":"linked","level":1,"goal":100}`, uint64(5000+i))
			for !g.Over {
				if g.Step == stepScore {
					g.ActFor(0, json.RawMessage(`{"next":true}`))
					g.ActFor(1, json.RawMessage(`{"next":true}`))
					continue
				}
				p := g.Turn
				t0 := time.Now()
				a, used := decideCount(g.knowFor(p), lv, r)
				d := time.Since(t0)
				slow, sum, n, most = max(slow, d), sum+d, n+1, max(most, used)
				if used > evalCap {
					t.Fatalf("a choice weighed %d groupings; cap %d", used, evalCap)
				}
				if err := g.do(p, a); err != nil {
					t.Fatal(err)
				}
			}
		}
		t.Logf("level %d on %s/%s: %d choices, mean %v, slowest %v, most groupings %d (cap %d)",
			lv, runtime.GOOS, runtime.GOARCH, n, sum/time.Duration(n), slow, most, evalCap)
	}
}

// TestCapHolds: with the cap nearly spent, the choice still comes, legal.
func TestCapHolds(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":3}`, 9)
	g.do(0, action{Pass: true})
	g.do(1, action{Pass: true})
	g.do(0, action{Draw: true})
	k := g.knowFor(0)
	left := 1
	k.left = &left
	a := choose(k, 3, rand.New(rand.NewPCG(1, 1)))
	if left < 0 {
		t.Fatalf("the count went below zero: %d", left)
	}
	if !legal(g, 0, a) {
		t.Fatalf("%s is not legal", actionText(a))
	}
}

// TestThinkRoom: the room's way: Think plays the tablet's seat until it is the person's turn, and a job does
// nothing when the game moved on before it ended.
func TestThinkRoom(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":3,"goal":50}`, 4)
	r := rand.New(rand.NewPCG(1, 1))
	for steps := 0; !g.Over && steps < 20_000; steps++ {
		if g.Step == stepScore {
			if g.Think() != nil {
				t.Fatal("Think while the hand is counted")
			}
			if err := g.ActFor(0, json.RawMessage(`{"next":true}`)); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if g.person(g.Turn) {
			if g.Think() != nil {
				t.Fatal("Think on the person's turn")
			}
			if err := g.do(g.Turn, decide(g.knowFor(g.Turn), 1, r)); err != nil {
				t.Fatal(err)
			}
			continue
		}
		job := g.Think()
		if job == nil {
			t.Fatal("no job on the tablet's turn")
		}
		apply := job(context.Background())
		moves := g.Moves
		apply()
		if g.Moves == moves && !g.Over {
			t.Fatal("the job did not play")
		}
	}
	if !g.Over {
		t.Fatal("the game did not end")
	}
	g = mk(t, `{"mode":"tablet","level":2}`, 77)
	for g.person(g.Turn) {
		if err := g.do(g.Turn, decide(g.knowFor(g.Turn), 1, r)); err != nil {
			t.Fatal(err)
		}
	}
	job := g.Think()
	apply := job(context.Background())
	g.Moves++ // the game moved on
	before, _ := g.Save()
	apply()
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatal("a late job changed the game")
	}
}
