package sprouts

import (
	"context"
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

// randomPos: a drawing of 2 to 5 dots after some random lines, not at its end (nil when the game ended first).
func randomPos(k int) (*pos, int, Dists) {
	r := rand.New(rand.NewPCG(uint64(k), 11))
	p := start(MinDots + k%(MaxDots-MinDots+1))
	depth := r.IntN(3 * len(p.dots))
	for range depth {
		st, ds := p.status()
		if st == Done || st == NoRoom {
			return nil, st, ds
		}
		l, ok := anyLine(p, ds, r)
		if !ok {
			return nil, NoRoom, ds
		}
		p.add(l)
	}
	st, ds := p.status()
	if st == Done || st == NoRoom {
		return nil, st, ds
	}
	return p, st, ds
}

// accepts: the tablet's line passes as a loaded save's line passes (load), and its new dot sits on a spot.
func accepts(p *pos, l line, ds Dists) string {
	m, ok := p.chain(kept{P: flat(l.P), K: l.K})
	if !ok || l.K < 1 {
		return "no chain"
	}
	if r := p.judge(&m, ds); r != "" {
		return r
	}
	if !slices.Contains(p.spots(&m, ds), l.K) {
		return "the new dot is on no spot"
	}
	return ""
}

// TestTabletLines: in 2,000 drawings at every level the judge takes the tablet's line, as a save is judged, and
// the search stays within its cap.
func TestTabletLines(t *testing.T) {
	n := 2000
	if testing.Short() {
		n = 300
	}
	done, most := 0, [Levels + 1]int{}
	var slowest time.Duration
	for k := 0; done < n; k++ {
		p, st, ds := randomPos(k)
		if p == nil {
			continue
		}
		lv := 1 + done%Levels
		t0 := time.Now()
		l, nodes, ok := search(context.Background(), p, ds, lv, rand.New(rand.NewPCG(uint64(k), 5)))
		slowest = max(slowest, time.Since(t0))
		if !ok {
			t.Fatalf("drawing %d (status %d), level %d: no line", k, st, lv)
		}
		if r := accepts(p, l, ds); r != "" {
			t.Fatalf("drawing %d, level %d: the judge refuses the tablet's line: %s", k, lv, r)
		}
		if nodes > levels[lv].cap {
			t.Fatalf("drawing %d, level %d: %d positions, cap %d", k, lv, nodes, levels[lv].cap)
		}
		most[lv] = max(most[lv], nodes)
		done++
	}
	t.Logf("%d drawings: the most positions a level looked at %v (caps %v), slowest line %v", n, most[1:],
		[]int{levels[1].cap, levels[2].cap, levels[3].cap}, slowest.Round(time.Millisecond))
}

// TestSearchCap: the cap bites at the start of 5 dots (the search would look at more), and the line is legal;
// a search out of time (here: called off before it starts) still gives a legal line.
func TestSearchCap(t *testing.T) {
	p := start(5)
	_, ds := p.status()
	for lv := 2; lv <= Levels; lv++ {
		l, nodes, ok := search(context.Background(), p, ds, lv, rand.New(rand.NewPCG(1, 1)))
		if !ok || accepts(p, l, ds) != "" {
			t.Fatalf("level %d: no legal line", lv)
		}
		// The whole game of 5 dots needs some 4,300 positions: so the cap of Fair bites, and its search stops
		// at the cap (less what the shares of the candidates leave over).
		if lv == 2 && nodes < levels[lv].cap*9/10 {
			t.Fatalf("level %d: %d positions, the cap %d did not bite", lv, nodes, levels[lv].cap)
		}
		if nodes > levels[lv].cap {
			t.Fatalf("level %d: %d positions, over the cap %d", lv, nodes, levels[lv].cap)
		}
		t.Logf("level %d at the start of 5 dots: %d positions (cap %d)", lv, nodes, levels[lv].cap)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for k := 0; k < 40; k++ {
		q, _, ds := randomPos(k)
		if q == nil {
			continue
		}
		l, nodes, ok := search(ctx, q, ds, Levels, rand.New(rand.NewPCG(uint64(k), 2)))
		if !ok || accepts(q, l, ds) != "" || nodes > 1 {
			t.Fatalf("drawing %d out of time: ok %v, %d positions", k, ok, nodes)
		}
	}
}

// TestAbstractKnown: the search over abstract drawings finds the known outcomes of the starts: the first player
// loses with 1 and 2 dots and wins with 3, 4 and 5 (and loses with 6, a check of the search only).
func TestAbstractKnown(t *testing.T) {
	want := map[int]bool{1: false, 2: false, 3: true, 4: true, 5: true, 6: false}
	for n := 1; n <= 6; n++ {
		if n == 6 && testing.Short() {
			continue
		}
		a := sketch{regs: [][][]int{{}}}
		for d := range n {
			a.lives = append(a.lives, 3)
			a.regs[0] = append(a.regs[0], []int{d})
		}
		a.trim()
		s := &solver{memo: map[string]bool{}, stop: func() bool { return false }, cap: 1 << 30}
		w, ok := s.win(a, a.key())
		if !ok || w != want[n] {
			t.Fatalf("%d dots: the first player wins %v (known %v), want %v", n, w, ok, want[n])
		}
		t.Logf("%d dots: %d positions", n, s.nodes)
	}
}

// TestAbstractMatchesDrawing: after each line the tablet could draw, the abstract drawing is one of the
// abstract moves from the drawing before; and a drawing with no move by the rule is an abstract end. The
// region strings follow the real regions.
func TestAbstractMatchesDrawing(t *testing.T) {
	n := 300
	if testing.Short() {
		n = 60
	}
	lines, ends, most := 0, 0, 0
	for k := 0; k < n; k++ {
		p, _, ds := randomPos(k)
		if p == nil {
			continue
		}
		a := p.abstract(p.topo())
		next, _ := a.next()
		var keys []string // without names: the names of two alike dots may fall either way (key)
		for _, c := range next {
			keys = append(keys, c.keyOf(false))
		}
		for _, bs := range a.regs {
			most = max(most, len(bs))
		}
		cs := candidates(p, ds, rand.New(rand.NewPCG(uint64(k), 3)), 2, true, func() bool { return false })
		for _, c := range cs {
			if !slices.Contains(keys, c.a.keyOf(false)) {
				t.Fatalf("drawing %d: a line gives %q, not among the %d abstract moves from %q", k, c.key, len(keys), a.key())
			}
			q := p.clone()
			q.add(c.l)
			if q.moves(q.topo()) == c.a.over() {
				t.Fatalf("drawing %d: the end by the rule %v, the abstract end %v", k, !q.moves(q.topo()), c.a.over())
			}
			if c.a.over() {
				ends++
			}
			lines++
		}
	}
	// A region holds at most one border of each connected part, and there are at most MaxDots parts: so a split
	// has at most MaxDots-1 other borders to share out, and splitCap never bites.
	if most > MaxDots || MaxDots-1 > splitCap {
		t.Fatalf("a region with %d borders; splitCap %d", most, splitCap)
	}
	t.Logf("%d lines checked, %d to an end; the most borders in a region %d", lines, ends, most)
}

// TestStrongBeatsGentle: Strong wins more than half the games against Gentle on 3 to 5 dots, each side starting
// half of them, and more than it loses (a game may end with no room: a draw). The shares: TestTune.
func TestStrongBeatsGentle(t *testing.T) {
	games := 30
	if testing.Short() {
		games = 6
	}
	won, lost := 0, 0
	for g := range games {
		first := g % 2 // 0: Strong starts
		lv := [2]int{Levels, 1}
		if first == 1 {
			lv = [2]int{1, Levels}
		}
		switch w := duel(3+g/2%3, lv[0], lv[1], uint64(g)); {
		case w == first:
			won++
		case w >= 0:
			lost++
		}
	}
	t.Logf("Strong against Gentle: %d won, %d lost, %d with no room", won, lost, games-won-lost)
	if 2*won <= games || won <= lost {
		t.Fatalf("Strong won only %d of %d against Gentle, and lost %d", won, games, lost)
	}
}

// TestSoften: a softened line is legal, keeps its ends and parts the paper as the maker's line does; most lines
// are softened, and a softened line has fewer sharp bends than the maker's.
func TestSoften(t *testing.T) {
	n := 400
	if testing.Short() {
		n = 100
	}
	lines, soft, sharpBefore, sharpAfter, loops, petals := 0, 0, 0, 0, 0, 0
	for k := 0; lines < n; k++ {
		p, _, ds := randomPos(k)
		if p == nil {
			continue
		}
		l, ok := anyLine(p, ds, rand.New(rand.NewPCG(uint64(k), 6)))
		if !ok {
			continue
		}
		lines++
		s := p.soften(l, ds)
		if r := accepts(p, s, ds); r != "" {
			t.Fatalf("drawing %d: the judge refuses the softened line: %s", k, r)
		}
		if s.A != l.A || s.B != l.B {
			t.Fatalf("drawing %d: the ends moved", k)
		}
		q, w := p.clone(), p.clone()
		q.add(l)
		w.add(s)
		qa, wa := q.abstract(q.topo()), w.abstract(w.topo())
		if qa.keyOf(false) != wa.keyOf(false) {
			t.Fatalf("drawing %d: the softened line parts the paper otherwise", k)
		}
		if !slices.Equal(s.P, l.P) {
			soft++
		}
		if l.A == l.B {
			loops++
			if _, ok := p.petal(l, ds); ok {
				petals++
			}
		}
		sharpBefore += sharp(l.P)
		sharpAfter += sharp(s.P)
	}
	t.Logf("%d lines, %d softened; turns of more than 60° in a step: %d before, %d after; %d loops, %d as petals",
		lines, soft, sharpBefore, sharpAfter, loops, petals)
	// Measured: 363 of 400 softened, 945 such turns before, 299 after; the rest lie in passages too narrow to round.
	if 100*soft < 85*lines || 2*sharpAfter > sharpBefore {
		t.Errorf("too few lines softened")
	}
}

// sharp: the steps of a chain that turn by more than 60° (sin² 60° = 3/4 against the steps' lengths).
func sharp(ps []pt) int {
	n := 0
	for i := 1; i+1 < len(ps); i++ {
		u, w := ps[i].sub(ps[i-1]), ps[i+1].sub(ps[i])
		c := int64(u.X)*int64(w.Y) - int64(u.Y)*int64(w.X)
		d := int64(u.X)*int64(w.X) + int64(u.Y)*int64(w.Y)
		if d < 0 || 4*c*c > 3*len2(u)*len2(w) {
			n++
		}
	}
	return n
}
