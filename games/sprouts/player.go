package sprouts

import (
	"context"
	"math/rand/v2"
	"time"
)

// The tablet player. Its candidates are real lines: for each move by the rule the maker's plain line, a few
// with chance, and (Strong) one round each other dot with free ends: they leave other parts of the drawing on
// either side. Each candidate's drawing is made abstract (abstract.go) and searched: who wins from there, as far
// as the cap on looked-at positions allows. A candidate after which the other side loses is played; else one
// whose outcome is not known; else any.
//
// Levels: Gentle plays a line at random; Fair searches a little; Strong searches far more and tries more lines.

// level: the search of one level.
type level struct {
	tries int  // lines with chance per move, beside the plain one
	round bool // and for each dot with free ends, a line round it (maker.round)
	cap   int  // looked-at positions, over all candidates
}

var levels = [Levels + 1]level{1: {}, 2: {tries: 1, cap: 300}, 3: {tries: 3, round: true, cap: 20000}}

// thinkTime: the longest search; then the best line found so far is played (a line is always there by then).
// Strong reaches it on one emulated arm64 core (about 4 times slower than this machine) and gives its line
// within 2.3 s there; here its slowest line takes about 1 s.
const thinkTime = 2 * time.Second

// play: the tablet's line on p at level lv, with its new dot; false when it finds none.
func play(ctx context.Context, p *pos, ds Dists, lv int, r *rand.Rand) (line, bool) {
	l, _, ok := search(ctx, p, ds, lv, r)
	return l, ok
}

// search: play, with the positions the search looked at. The line played is softened (soften.go).
func search(ctx context.Context, p *pos, ds Dists, lv int, r *rand.Rand) (line, int, bool) {
	if lv <= 1 || lv > Levels {
		l, ok := anyLine(p, ds, r)
		if ok {
			l = p.soften(l, ds)
		}
		return l, 0, ok
	}
	end := time.Now().Add(thinkTime)
	stop := func() bool { return ctx.Err() != nil || time.Now().After(end) }
	cs := candidates(p, ds, r, levels[lv].tries, levels[lv].round, stop)
	if len(cs) == 0 {
		l, ok := anyLine(p, ds, r)
		if ok {
			l = p.soften(l, ds)
		}
		return l, 0, ok
	}
	s := &solver{memo: map[string]bool{}, stop: stop}
	i, _ := s.choose(cs, levels[lv].cap)
	return p.soften(cs[i].l, ds), s.nodes, true
}

// cand: a line and the drawing after it, abstract.
type cand struct {
	l   line
	a   sketch
	key string
}

// candidates: lines for the moves by the rule, each abstract outcome once, in a random order.
func candidates(p *pos, ds Dists, r *rand.Rand, tries int, round bool, stop func() bool) []cand {
	return candidatesOf(p.maker(p.topo(), ds), r, tries, round, stop, nil)
}

// candidatesOf: candidates, with the maker m (its distances and cells).
func candidatesOf(m *maker, r *rand.Rand, tries int, round bool, stop, halt func() bool) []cand {
	p := m.p
	vs := m.moves()
	r.Shuffle(len(vs), func(i, j int) { vs[i], vs[j] = vs[j], vs[i] })
	var out []cand
	seen := map[string]bool{}
	put := func(l line) {
		q := p.clone()
		q.add(l)
		a := q.abstract(q.topo())
		if k := a.key(); !seen[k] {
			seen[k] = true
			out = append(out, cand{l, a, k})
		}
	}
	for _, v := range vs {
		if len(out) > 0 && stop() || halt != nil && halt() {
			break
		}
		if l, ok := m.plain(v); ok {
			put(l)
		}
		for range tries {
			if halt != nil && halt() {
				break
			}
			if l, ok := m.any(v, r, 3); ok {
				put(l)
			}
		}
		if !round {
			continue
		}
		for d, q := range p.dots {
			if halt != nil && halt() {
				break
			}
			if d != v.A && d != v.B && p.free(d) > 0 {
				if l, ok := m.round(v, q); ok {
					put(l)
				}
			}
		}
	}
	return out
}

// solver: who wins, by a search with memory and a cap.
type solver struct {
	memo  map[string]bool // key → the side to move wins
	nodes int             // positions looked at
	cap   int             // the most nodes for this search
	out   bool            // the cap or the time ran out
	stop  func() bool
}

// choose: the candidate to play, with the share of the cap each candidate's search gets, and whether the choice
// wins for sure.
func (s *solver) choose(cs []cand, cap int) (int, bool) {
	per := max(1, cap/len(cs))
	pick := -1
	for i, c := range cs {
		s.cap, s.out = min(s.nodes+per, cap), false
		w, ok := s.win(c.a, c.key)
		if ok && !w {
			return i, true
		}
		if !ok && pick < 0 {
			pick = i
		}
	}
	return max(pick, 0), false
}

// win: whether the side to move wins from a, and whether that is known.
func (s *solver) win(a sketch, key string) (bool, bool) {
	if v, ok := s.memo[key]; ok {
		return v, true
	}
	if a.over() {
		return false, true
	}
	if s.out || s.nodes >= s.cap || s.nodes&63 == 0 && s.stop() {
		s.out = true
		return false, false
	}
	s.nodes++
	cs, ks := a.next()
	known := true
	for i := range cs {
		w, ok := s.win(cs[i], ks[i])
		if !ok {
			known = false
			if s.out {
				return false, false
			}
			continue
		}
		if !w {
			s.memo[key] = true
			return true, true
		}
	}
	if !known {
		return false, false
	}
	s.memo[key] = false
	return false, true
}

// move: the tablet's line for its turn on p of status st (the distances ds), within the think time from begin.
// Where the maker finds no line (NoRoom), the tablet tries harder before it calls its own turn a draw (rescue).
// Where the status found room but play still finds no line (the status and play should agree, but a draw is
// better than no answer), the last tries get their full time from then: play may have used the whole think time.
// False: it finds none, and the game is a draw.
func move(ctx context.Context, p *pos, st int, ds Dists, lv int, r *rand.Rand, begin time.Time) (line, bool) {
	if st != NoRoom {
		if l, ok := play(ctx, p, ds, lv, r); ok || ctx.Err() != nil {
			return l, ok
		}
		begin = time.Now()
	}
	return rescue(ctx, p, lv, r, begin.Add(thinkTime-rescueSlack))
}

// rescue: the tablet's last tries at the tight distances, whatever its level: Strong's candidates (each move's
// plain line, lines with chance, lines round each other dot) on the maker's cells, then on the fine cells; then
// lines with chance on both and on the tight makers, round after round until the time ends. A line found is
// chosen as the level chooses and softened; every one of them goes the hand's way (made). False: none found.
func rescue(ctx context.Context, p *pos, lv int, r *rand.Rand, end time.Time) (line, bool) {
	stop := func() bool { return ctx.Err() != nil || time.Now().After(end) }
	t := p.topo()
	ms := []*maker{p.makerCell(t, Floor, cellSize(Floor)), p.makerCell(t, Floor, fineCell)}
	for _, m := range ms {
		if stop() {
			return line{}, false
		}
		if cs := candidatesOf(m, r, levels[Levels].tries, true, stop, stop); len(cs) > 0 {
			s := &solver{memo: map[string]bool{}, stop: stop}
			i, _ := s.choose(cs, levels[lv].cap)
			return p.soften(cs[i].l, Floor), true
		}
	}
	// Then lines with chance, also from the tight makers: each wall margin finds lines the others miss.
	for _, extra := range tightWalls {
		if stop() {
			return line{}, false
		}
		ms = append(ms, p.makerTight(t, extra))
	}
	vs := ms[0].moves()
	for len(vs) > 0 {
		for _, m := range ms {
			r.Shuffle(len(vs), func(i, j int) { vs[i], vs[j] = vs[j], vs[i] })
			for _, v := range vs {
				if stop() {
					return line{}, false
				}
				if l, ok := m.anyStop(v, r, 3, stop); ok {
					return p.soften(l, Floor), true
				}
			}
		}
	}
	return line{}, false
}

// rescueSlack: rescue stops this much before the think time ends; its last try may run on that long (a step
// of three tries looks at the clock between them: review AN saw a whole step take 505 ms at a quarter of this
// machine's speed).
const rescueSlack = 300 * time.Millisecond

// tightWalls: the wall margins of the tight makers in rescue (maker.go, makerTight).
var tightWalls = [2]int64{1, 3}

// anyLine: a legal line between a random pair of ends that the maker joins, else the first line it finds.
func anyLine(p *pos, ds Dists, r *rand.Rand) (line, bool) {
	t := p.topo()
	m := p.maker(t, ds)
	vs := m.moves()
	r.Shuffle(len(vs), func(i, j int) { vs[i], vs[j] = vs[j], vs[i] })
	for _, v := range vs {
		if l, ok := m.any(v, r, 3); ok {
			return l, true
		}
	}
	return p.someLine(t, ds)
}
