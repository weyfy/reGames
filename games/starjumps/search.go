package starjumps

import (
	"context"
	"math/rand/v2"
	"sort"
)

// The tablet player. Each tablet seat races for itself: it looks for the move that brings its own pegs nearest
// to its goal, counted by score (lower is better). The work of one turn is capped by a count of positions (Nodes),
// never by the clock, so the same position gives the same work on every tablet.
//   - Level 1 (for a child): one move ahead, with a good deal of chance mixed into the choice.
//   - Level 2: two own moves ahead: the first move that leaves the best second one, among the first moves that
//     score best alone (the cap ends the list early).
//   - Level 3: with two sides, its move, the other side's best few answers and its own next move, counted as its
//     own score less the other side's, so it leaves the other side no long ladders and blocks where it pays.
//     With more sides, three own moves ahead, following the best few second moves.

// Nodes: per level, the count of positions one turn may score (index 0 is unused).
var Nodes = [4]int{0, 300, 600, 100000}

// depth: per level, how many own moves ahead the tablet looks (level 3 with more than two sides).
var depth = [4]int{0, 1, 2, 3}

// beam: how many second moves level 3 follows with more than two sides; answers: how many of the other side's
// answers it weighs with two.
const (
	beam    = 14
	answers = 5
)

// Late is the weight of the last peg: a peg far behind the others costs more, so the tablet brings it along and
// finishes a won race without wandering.
const Late = 2

// score is how far a side with goal zone goal and pegs on the holes pegs still has to go, with the last peg
// counted Late more times.
func score(b *board, goal int, pegs []int) int {
	d := b.dist[goal]
	sum, worst := 0, 0
	for _, h := range pegs {
		x := d[h]
		if int(b.zone[h]) != goal {
			x++
		}
		sum += x
		worst = max(worst, x)
	}
	return sum + Late*worst
}

// pegs lists the holes of side s.
func (p *pos) pegs(s int) []int {
	var out []int
	for h, x := range p.at {
		if int(x) == s {
			out = append(out, h)
		}
	}
	return out
}

// ends lists where the peg on hole h may end its turn, like reach but without the ways. seen is scratch space of
// the board's size, all -1 on entry and on return.
func (p *pos) ends(h int, seen []int, out []int) []int {
	s := int(p.at[h])
	b := p.b
	for _, j := range b.near[h] {
		if p.at[j] < 0 && p.mayEnd(s, h, j) {
			out = append(out, j)
			seen[j] = 1 // a step end: a jump landing there adds no new end
		}
	}
	seen[h] = 2
	queue := []int{h}
	for k := 0; k < len(queue); k++ {
		x := queue[k]
		for d := range b.dirs {
			m := b.step[x][d]
			if m < 0 || m == h || p.at[m] < 0 {
				continue
			}
			l := b.step[m][d]
			if l < 0 || l != h && p.at[l] >= 0 || seen[l] == 2 {
				continue
			}
			step := seen[l] == 1
			seen[l] = 2
			queue = append(queue, l)
			if !step && p.mayEnd(s, h, l) {
				out = append(out, l)
			}
		}
	}
	for _, j := range queue {
		seen[j] = -1
	}
	for _, j := range b.near[h] {
		seen[j] = -1
	}
	return out
}

type move struct{ from, to int }

// moves lists every legal move of side s, peg by peg in hole order.
func (p *pos) moves(s int, seen []int) []move {
	var out []move
	var buf []int
	for h, x := range p.at {
		if int(x) != s {
			continue
		}
		buf = p.ends(h, seen, buf[:0])
		for _, e := range buf {
			out = append(out, move{h, e})
		}
	}
	return out
}

func newSeen(n int) []int {
	seen := make([]int, n)
	for i := range seen {
		seen[i] = -1
	}
	return seen
}

// searcher holds one turn's work: the pegs of every side by hole, as a list per side.
type searcher struct {
	ctx   context.Context
	p     *pos
	pegs  [][]int
	seen  []int
	nodes int
	cap   int
}

const homeScore = -1e6 // a position where the side is home: better than any other

type scored struct {
	i, to int // the peg (its place in the side's list) and where it goes
	sc    float64
}

// rate scores side s's position after moving its peg i to hole to (one node).
func (sr *searcher) rate(s, i, to int) float64 {
	sr.nodes++
	from := sr.do(s, i, to)
	sc := sr.now(s)
	sr.undo(s, i, from)
	return sc
}

// now is side s's score as the pegs stand (not a node).
func (sr *searcher) now(s int) float64 {
	if sr.p.home(s) {
		return homeScore
	}
	return float64(score(sr.p.b, sr.p.goal[s], sr.pegs[s]))
}

// all scores every move of side s one ply deep, best first (up to the cap).
func (sr *searcher) all(s int) []scored {
	var out []scored
	for i, h := range sr.pegs[s] {
		for _, e := range sr.p.ends(h, sr.seen, nil) {
			if sr.nodes >= sr.cap {
				break
			}
			out = append(out, scored{i, e, sr.rate(s, i, e)})
		}
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].sc < out[b].sc })
	return out
}

// do and undo move side s's peg i to hole to and back.
func (sr *searcher) do(s, i, to int) (from int) {
	from = sr.pegs[s][i]
	sr.pegs[s][i] = to
	sr.p.at[from], sr.p.at[to] = -1, int8(s)
	return from
}

func (sr *searcher) undo(s, i, from int) {
	to := sr.pegs[s][i]
	sr.pegs[s][i] = from
	sr.p.at[from], sr.p.at[to] = int8(s), -1
}

// ahead is the best score side s reaches in d more own moves (d >= 1) from the position now.
func (sr *searcher) ahead(s, d int) float64 {
	ms := sr.all(s)
	if len(ms) == 0 {
		return sr.now(s)
	}
	if d == 1 || ms[0].sc == homeScore {
		return ms[0].sc
	}
	best := 1e9
	for k, m := range ms {
		if k >= beam || sr.nodes >= sr.cap || sr.ctx.Err() != nil {
			break
		}
		from := sr.do(s, m.i, m.to)
		best = min(best, sr.ahead(s, d-1))
		sr.undo(s, m.i, from)
	}
	return best
}

// duel is level 3's worth of the position for side s against side o, o to move: o's best few answers by its own
// score, each followed by s's best move; the answer that leaves s worst off counts. When the cap runs out before
// one answer is followed, the move was not looked at: it gets the worst worth, so it is not picked for that.
func (sr *searcher) duel(s, o int) float64 {
	if sr.p.home(o) {
		return -homeScore
	}
	replies := sr.all(o)
	if len(replies) == 0 {
		return sr.ahead(s, 1) - sr.now(o)
	}
	worst := -1e18
	for k, r := range replies {
		if k >= answers || sr.nodes >= sr.cap {
			break
		}
		if r.sc == homeScore {
			return -homeScore
		}
		from := sr.do(o, r.i, r.to)
		worst = max(worst, sr.ahead(s, 1)-r.sc)
		sr.undo(o, r.i, from)
	}
	if worst == -1e18 {
		return 1e18 // lower is better
	}
	return worst
}

// bestMove is the tablet's move for side s at level lv, and the count of positions it scored; {-1,-1} when the
// side has no move.
func bestMove(ctx context.Context, p *pos, s, lv int, rnd *rand.Rand) ([2]int, int) {
	n := len(p.start)
	sr := &searcher{ctx: ctx, p: p, seen: newSeen(p.b.n), cap: Nodes[lv]}
	for k := 0; k < n; k++ {
		sr.pegs = append(sr.pegs, p.pegs(k))
	}
	// The pegs in a random order, so equal moves vary from game to game.
	own := sr.pegs[s]
	rnd.Shuffle(len(own), func(i, j int) { own[i], own[j] = own[j], own[i] })
	first := sr.all(s)
	if len(first) == 0 {
		return [2]int{-1, -1}, sr.nodes
	}
	pick := func(m scored) [2]int { return [2]int{own[m.i], m.to} }
	if first[0].sc == homeScore {
		return pick(first[0]), sr.nodes
	}
	if depth[lv] == 1 {
		// A child's choice: often good, seldom the best.
		best, bestSc := first[0], 1e18
		for _, m := range first {
			if sc := m.sc + rnd.Float64()*4; sc < bestSc {
				best, bestSc = m, sc
			}
		}
		return pick(best), sr.nodes
	}
	// The first moves best first, each with what follows it; the cap ends the list. The first move's own score
	// breaks ties, so a gain now beats the same gain later.
	best, bestSc := first[0], 1e18
	for _, m := range first {
		if sr.nodes >= sr.cap || ctx.Err() != nil {
			break
		}
		from := sr.do(s, m.i, m.to)
		var sc float64
		if lv == 3 && n == 2 {
			sc = sr.duel(s, 1-s)
		} else {
			sc = sr.ahead(s, depth[lv]-1)
		}
		sr.undo(s, m.i, from)
		if sc = sc*1000 + m.sc; sc < bestSc {
			best, bestSc = m, sc
		}
	}
	return pick(best), sr.nodes
}
