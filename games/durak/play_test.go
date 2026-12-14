package durak

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"os"
	"runtime"
	"strconv"
	"testing"
	"time"

	"gamespaper/kit/cards"
)

// A second, simple rule check, written from the rules alone: it does not use the bout code of play.go.

// judge keeps what the simple check needs across a bout: the defender's hand when the bout began.
type judge struct {
	held  int
	first bool
}

// legal tells whether place p may do a in game g, by the rules text.
func (j *judge) legal(g *state, p int, a action) bool {
	if g.Over || p != g.Turn {
		return false
	}
	hand := g.Hands[p]
	in := func(c cards.Card) bool {
		for _, x := range hand {
			if x == c {
				return true
			}
		}
		return false
	}
	limit := 6
	if j.first {
		limit = 5
	}
	if j.held < limit {
		limit = j.held
	}
	attack := len(g.Table)
	openCards := 0
	ranks := map[int]bool{}
	for _, x := range g.Table {
		ranks[x.A.Rank()] = true
		if x.Beaten {
			ranks[x.B.Rank()] = true
		} else {
			openCards++
		}
	}
	switch {
	case a.Lead != nil:
		if attack != 0 || p != g.Attacker || len(a.Lead) == 0 || len(a.Lead) > limit {
			return false
		}
		seen := map[cards.Card]bool{}
		for _, c := range a.Lead {
			if !in(c) || seen[c] || c.Rank() != a.Lead[0].Rank() {
				return false
			}
			seen[c] = true
		}
		return true
	case a.Beat != nil:
		if p != g.Defender || openCards == 0 || !in(*a.Beat) || *a.On < 0 || *a.On >= len(g.Table) || g.Table[*a.On].Beaten {
			return false
		}
		d, x := *a.Beat, g.Table[*a.On].A
		trump := g.TrumpCard.Suit()
		rank := func(c cards.Card) int {
			if c.Rank() == 1 {
				return 14
			}
			return c.Rank()
		}
		return d.Suit() == x.Suit() && rank(d) > rank(x) || d.Suit() == trump && x.Suit() != trump
	case a.Take:
		return p == g.Defender && openCards > 0
	case a.Add != nil:
		taking := g.Step == stepPile
		return p != g.Defender && attack > 0 && (openCards == 0 || taking) && in(*a.Add) && ranks[a.Add.Rank()] && attack < limit
	case a.Done:
		return p != g.Defender && attack > 0 && (openCards == 0 || g.Step == stepPile)
	}
	return false
}

// candidates: every action place p might try now, legal or not: each card as a lead, each rank as a lead of
// all its cards, each card on each place of the table, each card as an add, take and done, and a card of
// another hand.
func candidates(g *state, p int) []action {
	var out []action
	hand := g.Hands[p]
	for _, c := range hand {
		out = append(out, action{Lead: []cards.Card{c}}, action{Add: ptr(c)})
		var same []cards.Card
		for _, x := range hand {
			if x.Rank() == c.Rank() {
				same = append(same, x)
			}
		}
		if len(same) > 1 && same[0] == c {
			out = append(out, action{Lead: same})
		}
		for i := range len(g.Table) + 1 {
			out = append(out, action{Beat: ptr(c), On: ptr(i)})
		}
	}
	if len(hand) >= 2 && hand[0].Rank() != hand[1].Rank() {
		out = append(out, action{Lead: []cards.Card{hand[0], hand[1]}})
	}
	for q := range g.N {
		if q != p && len(g.Hands[q]) > 0 {
			c := g.Hands[q][0]
			out = append(out, action{Lead: []cards.Card{c}}, action{Add: ptr(c)}, action{Beat: ptr(c), On: ptr(0)})
			break
		}
	}
	return append(out, action{Take: true}, action{Done: true})
}

// playChecked plays one game where each place picks among the actions the simple check allows (with the
// chooser), and the game must agree with the simple check on every candidate. It checks the cards after each
// action and returns the number of actions.
func playChecked(t *testing.T, g *state, r *rand.Rand, choose func(g *state, p int, legal []action) action) int {
	t.Helper()
	j := &judge{}
	n := 0
	for !g.Over {
		p := g.Turn
		if g.Step == stepLead {
			j.held, j.first = len(g.Hands[g.Defender]), g.FirstBout
		}
		var legal []action
		for _, a := range candidates(g, p) {
			if j.legal(g, p, a) {
				legal = append(legal, a)
			} else if r.IntN(4) == 0 { // the game must refuse it, and stay the same
				var before []byte
				if n%32 == 0 {
					before, _ = g.Save()
				}
				if err := g.do(p, a); err == nil {
					t.Fatalf("the game took %s that the simple check refuses", actionText(a))
				}
				if before != nil {
					if after, _ := g.Save(); string(after) != string(before) {
						t.Fatalf("a refused %s changed the game", actionText(a))
					}
				}
			}
		}
		if len(legal) == 0 {
			b, _ := g.Save()
			t.Fatalf("no legal action for place %d\n%s", p, b)
		}
		a := choose(g, p, legal)
		if !j.legal(g, p, a) {
			t.Fatalf("the chooser picked %s that the simple check refuses", actionText(a))
		}
		if err := g.do(p, a); err != nil {
			b, _ := g.Save()
			t.Fatalf("the game refused %s that the simple check allows: %v\n%s", actionText(a), err, b)
		}
		n++
		piles := [][]cards.Card{g.Stock, g.Gone, g.bout().laid()}
		for q := range g.N {
			piles = append(piles, g.Hands[q])
		}
		if err := cards.Check(cards.Deck36(), true, piles...); err != nil {
			t.Fatalf("after %s: %v", actionText(a), err)
		}
		if len(g.Table) > maxBout || len(g.Table) > g.Limit {
			t.Fatalf("a bout of %d cards, limit %d", len(g.Table), g.Limit)
		}
	}
	return n
}

func actionText(a action) string {
	b, _ := json.Marshal(a)
	return string(b)
}

func randomChoice(r *rand.Rand) func(g *state, p int, legal []action) action {
	return func(g *state, p int, legal []action) action { return legal[r.IntN(len(legal))] }
}

// TestRandomGames: 20,000 games of two to four places; every action of every game checked by the simple rule
// check; at random, the places play the tablet's levels instead of random cards.
func TestRandomGames(t *testing.T) {
	games := 20_000
	if testing.Short() {
		games = 2000
	}
	r := rand.New(rand.NewPCG(20, 30))
	acts, ends := 0, map[string]int{}
	for i := range games {
		n := 2 + i%3
		g := mk(t, `{"mode":"tablet","level":1,"seats":`+strconv.Itoa(n)+`}`, uint64(i))
		lv := [maxPlaces]int{}
		for p := range n {
			lv[p] = r.IntN(4) // 0: random
			if lv[p] == 3 && i%8 != 0 {
				lv[p] = 2 // level 3's search is slow when random places take big hands: one game in 8
			}
		}
		acts += playChecked(t, g, r, func(g *state, p int, legal []action) action {
			if lv[p] == 0 {
				return legal[r.IntN(len(legal))]
			}
			return decide(g.knowFor(p), lv[p], r)
		})
		if g.Fool < 0 {
			ends["draw"]++
		} else {
			ends["fool"]++
		}
		if err := g.valid(); err != nil {
			t.Fatalf("game %d over: not valid: %v", i, err)
		}
	}
	t.Logf("%d games, %d actions checked, ends %v", games, acts, ends)
}

// TestSecrecy: in every step of random games, no view of any seat names a card of another hand or of the
// stock, except the trump card while it lies face up under the stock.
func TestSecrecy(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	views := 0
	for i := range 300 {
		n := 2 + i%3
		mode := cards.Tablet
		if i%2 == 1 {
			mode = cards.Linked
		}
		g := mk(t, `{"mode":"`+mode+`","level":2,"seats":`+strconv.Itoa(n)+`}`, uint64(i))
		look := func() {
			for seat := range g.Seats() {
				me := g.place(seat)
				var hidden []cards.Card
				for q := range g.N {
					if q != me {
						hidden = append(hidden, g.Hands[q]...)
					}
				}
				for _, c := range g.Stock {
					if c != g.TrumpCard {
						hidden = append(hidden, c)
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
			p := g.Turn
			if err := g.do(p, decide(g.knowFor(p), 1+r.IntN(3), r)); err != nil {
				t.Fatal(err)
			}
		}
		look()
	}
	t.Logf("%d views read", views)
}

// hideSwap: the same game as place p knows it, with every card p cannot know dealt anew among the other hands
// and the stock (each keeps its count; the trump card stays under the stock; known cards stay where they are).
func hideSwap(g *state, p int, r *rand.Rand) *state {
	b, _ := g.Save()
	h0, err := load(b)
	if err != nil {
		panic(err)
	}
	h := h0.(*state)
	var pool []cards.Card
	free := func(q int, c cards.Card) bool { return !cards.Has(h.Known[q], c) }
	for q := range h.N {
		if q == p {
			continue
		}
		for _, c := range h.Hands[q] {
			if free(q, c) {
				pool = append(pool, c)
			}
		}
	}
	for i, c := range h.Stock {
		if i > 0 {
			pool = append(pool, c)
		}
	}
	r.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	at := 0
	for q := range h.N {
		if q == p {
			continue
		}
		for i, c := range h.Hands[q] {
			if free(q, c) {
				h.Hands[q][i] = pool[at]
				at++
			}
		}
	}
	for i := range h.Stock {
		if i > 0 {
			h.Stock[i] = pool[at]
			at++
		}
	}
	return h
}

// TestBlind: the tablet's choice is the same when the hidden cards and the order of the stock change.
func TestBlind(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 8))
	checked, changed := 0, 0
	for i := range 400 {
		n := 2 + i%3
		g := mk(t, `{"mode":"tablet","level":3,"seats":`+strconv.Itoa(n)+`}`, uint64(1000+i))
		for !g.Over {
			p := g.Turn
			lv := 1 + r.IntN(3)
			seed := r.Uint64()
			a := decide(g.knowFor(p), lv, rand.New(rand.NewPCG(seed, 1)))
			h := hideSwap(g, p, r)
			if err := h.valid(); err != nil {
				t.Fatalf("the swapped game is not valid: %v", err)
			}
			if b1, b2 := mustJSON(g.Hands), mustJSON(h.Hands); b1 != b2 || mustJSON(g.Stock) != mustJSON(h.Stock) {
				changed++
			}
			if b := decide(h.knowFor(p), lv, rand.New(rand.NewPCG(seed, 1))); actionText(a) != actionText(b) {
				t.Fatalf("level %d: %s, but %s when the hidden cards change", lv, actionText(a), actionText(b))
			}
			checked++
			if err := g.do(p, a); err != nil {
				t.Fatalf("level %d chose %s: %v", lv, actionText(a), err)
			}
		}
	}
	if changed < checked/2 {
		t.Fatalf("the swap changed only %d of %d positions", changed, checked)
	}
	t.Logf("%d choices, %d with other hidden cards", checked, changed)
}

func mustJSON(x any) string {
	b, err := json.Marshal(x)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// duel: games of two places, level a at place 0 and level b at place 1 (0: random legal); the fools at each.
func duel(t *testing.T, a, b, games int, seed uint64) (fools [2]int, draws int) {
	r := rand.New(rand.NewPCG(seed, 99))
	lv := [2]int{a, b}
	for i := range games {
		g := mk(t, `{"mode":"tablet","level":1,"seats":2}`, seed*100_000+uint64(i))
		for !g.Over {
			p := g.Turn
			var x action
			if lv[p] == 0 {
				x = randomLegal(g, p, r)
			} else {
				x = decide(g.knowFor(p), lv[p], r)
			}
			if err := g.do(p, x); err != nil {
				t.Fatalf("level %d: %s: %v", lv[p], actionText(x), err)
			}
		}
		if g.Fool < 0 {
			draws++
		} else {
			fools[g.Fool]++
		}
	}
	return fools, draws
}

// randomLegal: a random legal action: each candidate the game takes is equally likely.
func randomLegal(g *state, p int, r *rand.Rand) action {
	j := &judge{held: g.Limit, first: false}
	var legal []action
	for _, a := range candidates(g, p) {
		if j.legal(g, p, a) {
			legal = append(legal, a)
		}
	}
	return legal[r.IntN(len(legal))]
}

// TestStrength: over 200 games each way, each level is the fool at most 42 of 100 against the next lower level,
// and level 1 at most 25 of 100 against a random legal player. DURAK_GAMES sets more games.
func TestStrength(t *testing.T) {
	games := 200
	if s := os.Getenv("DURAK_GAMES"); s != "" {
		games, _ = strconv.Atoi(s)
	}
	if testing.Short() {
		games = 40
	}
	for _, c := range []struct {
		hi, lo int
		most   float64
	}{{1, 0, 25}, {2, 1, 42}, {3, 2, 42}} {
		f1, d1 := duel(t, c.hi, c.lo, games, uint64(10*c.hi+1))
		f2, d2 := duel(t, c.lo, c.hi, games, uint64(10*c.hi+2))
		hiFool := f1[0] + f2[1]
		rate := float64(hiFool) * 100 / float64(2*games)
		t.Logf("level %d against %d: fool %d of %d (%.1f of 100), the other fool %d, draws %d",
			c.hi, c.lo, hiFool, 2*games, rate, f1[1]+f2[0], d1+d2)
		if !testing.Short() && rate > c.most {
			t.Errorf("level %d is the fool %.1f of 100 against level %d; at most %.0f", c.hi, rate, c.lo, c.most)
		}
	}
}

// TestThinkTime: the tablet's turn at each level, and the search's count cap: the slowest choice seen and the
// most positions visited.
func TestThinkTime(t *testing.T) {
	r := rand.New(rand.NewPCG(41, 42))
	for lv := 1; lv <= levels; lv++ {
		var slow, sum time.Duration
		n := 0
		for i := range 60 {
			g := mk(t, `{"mode":"tablet","level":1,"seats":`+strconv.Itoa(2+i%3)+`}`, uint64(5000+i))
			for !g.Over {
				p := g.Turn
				t0 := time.Now()
				a := decide(g.knowFor(p), lv, r)
				d := time.Since(t0)
				slow, sum, n = max(slow, d), sum+d, n+1
				if err := g.do(p, a); err != nil {
					t.Fatal(err)
				}
			}
		}
		t.Logf("level %d on %s/%s: %d choices, mean %v, slowest %v", lv, runtime.GOOS, runtime.GOARCH, n, sum/time.Duration(n), slow)
	}
}

// TestSearchCap: an open end game of two long hands: the search stops at its count of positions, and the choice
// is legal.
func TestSearchCap(t *testing.T) {
	g := build(t, table{hands: []string{"6S 7S 8S 9S TS 6D 7D 8D 9D TD 6C 7C 8C 9C TC 6H 7H",
		"JS QS KS AS JD QD KD AD JC QC KC AC JH QH KH AH 8H"}, trump: "9H", att: 0})
	k := g.knowFor(0)
	b := k.boutOf()
	b.Hands[1] = g.Hands[1]
	s := &searcher{me: 0, opp: 1, memo: map[memoKey]memoVal{}}
	t0 := time.Now()
	for _, m := range s.moves(b) {
		nb, e := s.play(b, m)
		if _, ok := s.value(nb, e, -1, 1); !ok {
			break
		}
	}
	if s.nodes > nodeCap+1 {
		t.Fatalf("the search visited %d positions; cap %d", s.nodes, nodeCap)
	}
	t.Logf("%d positions in %v (cap %d)", s.nodes, time.Since(t0), nodeCap)
	t0 = time.Now()
	a := decide(g.knowFor(0), 3, rand.New(rand.NewPCG(1, 1)))
	t.Logf("level 3 chose %s in %v", actionText(a), time.Since(t0))
	if err := g.do(0, a); err != nil {
		t.Fatal(err)
	}
}

// TestEndgameSearch: a small open end game the search must win: the sixes lose, alone or together; only the
// trump ace led first wins.
func TestEndgameSearch(t *testing.T) {
	g := build(t, table{hands: []string{"6S 6D AH", "7S 7D"}, trump: "TH", att: 0})
	a, ok := endgame(g.knowFor(0))
	if !ok {
		t.Fatal("the search found nothing")
	}
	if err := g.do(0, a); err != nil {
		t.Fatal(err)
	}
	for !g.Over {
		p := g.Turn
		if err := g.do(p, decide(g.knowFor(p), 3, rand.New(rand.NewPCG(1, 1)))); err != nil {
			t.Fatal(err)
		}
	}
	if g.Fool != 1 {
		t.Fatalf("place 0 should win from here; fool %d after %s", g.Fool, actionText(a))
	}
}

// TestThinkRoom: the room's way: Think plays each tablet place until it is the person's turn, and the job does
// nothing when the game moved on before it ended.
func TestThinkRoom(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		g := mk(t, `{"mode":"tablet","level":3,"seats":`+strconv.Itoa(n)+`}`, uint64(n))
		for steps := 0; !g.Over && steps < 5000; steps++ {
			if g.person(g.Turn) {
				if g.Think() != nil {
					t.Fatal("Think on the person's turn")
				}
				if err := g.do(g.Turn, decide(g.knowFor(g.Turn), 1, rand.New(rand.NewPCG(1, 1)))); err != nil {
					t.Fatal(err)
				}
				continue
			}
			job := g.Think()
			if job == nil {
				t.Fatalf("no job on the turn of tablet place %d", g.Turn)
			}
			apply := job(context.Background())
			moves := g.Moves
			apply()
			if g.Moves == moves && !g.Over {
				t.Fatal("the job did not play")
			}
		}
		if !g.Over {
			t.Fatalf("%d places: the game did not end", n)
		}
	}
	g := mk(t, `{"mode":"tablet","level":2,"seats":2}`, 77)
	for g.person(g.Turn) {
		if err := g.do(g.Turn, decide(g.knowFor(g.Turn), 1, rand.New(rand.NewPCG(1, 1)))); err != nil {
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
