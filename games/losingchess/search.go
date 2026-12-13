package losingchess

import (
	"context"
	"math/rand/v2"
)

// ---- the tablet's search ----

// Levels: 1 is for a child, 4 the strongest. Each searches deeper turn by turn until its count of positions
// (nodes) is used: the same work on every tablet, under 3 s on the tablet's slow core. The cap holds for the
// whole turn, the first depth included: a turn searches at most its cap and one node more for each move.
// A share of the turns of the low levels are a random legal move: seven in ten at level 1, so that a child who
// gives a piece away whenever it can wins most games (TestLevelOneForAChild). The search stops at once when the
// player leaves.
const levels = 4

var (
	depth = [levels + 1]int{0, 1, 2, 5, 40}
	slip  = [levels + 1]int{0, 70, 10, 0, 0}
	// Nodes: the cap of each level.
	Nodes = [levels + 1]int{0, 400, 4_000, 40_000, 150_000}
)

const (
	winScore = 100_000
	maxPly   = 64 // the search goes no further from the root, forced moves included
)

// search gives the tablet's move at level lv and the count of positions searched. The position must have a
// legal move.
func search(ctx context.Context, p pos, lv int, rnd *rand.Rand) (move, int) {
	return searchCap(ctx, p, lv, Nodes[lv], rnd)
}

func searchCap(ctx context.Context, p pos, lv, cap int, rnd *rand.Rand) (move, int) {
	moves := p.legal()
	if len(moves) == 0 {
		return move{}, 0
	}
	if len(moves) == 1 {
		return moves[0], 0
	}
	if rnd.IntN(100) < slip[lv] {
		return moves[rnd.IntN(len(moves))], 0
	}
	s := &searcher{ctx: ctx, cap: cap}
	scores := make([]int, len(moves))
	best := []move{moves[0]}
	for d := 1; d <= depth[lv]; d++ {
		sortBy(moves, scores)
		alpha := -2 * winScore
		var ties []move
		done := true
		s.armed = d > 1 // the first depth always ends: it gives a move
		s.first = d == 1
		for i, m := range moves {
			if s.first {
				// Each move gets its share of what is left of the cap; a share not used goes to the next moves.
				s.limit = s.nodes + (cap-s.nodes)/(len(moves)-i)
			}
			q := p.play(m)
			sc := -s.negamax(&q, d-1, -2*winScore, -alpha+1, 1)
			if d > 1 && s.stopped() {
				done = false
				break
			}
			scores[i] = sc
			switch {
			case sc > alpha:
				alpha, ties = sc, []move{m}
			case sc == alpha:
				ties = append(ties, m)
			}
		}
		s.first = false
		if !done {
			break
		}
		best = ties
		if alpha >= winScore-maxPly || alpha <= -winScore+maxPly || s.nodes >= cap {
			break // a forced end is found, or the cap is used
		}
	}
	return best[rnd.IntN(len(best))], s.nodes
}

func sortBy(moves []move, scores []int) {
	for i := 1; i < len(moves); i++ {
		for j := i; j > 0 && scores[j] > scores[j-1]; j-- {
			moves[j], moves[j-1] = moves[j-1], moves[j]
			scores[j], scores[j-1] = scores[j-1], scores[j]
		}
	}
}

type searcher struct {
	ctx   context.Context
	nodes int
	cap   int
	stop  bool
	armed bool
	// The first depth: its move's share ends at limit. There the search scores the position as it stands, and
	// each search above it keeps the best it has: a move is never left unscored.
	first bool
	limit int
}

// stopped: the search must end now (the cap, or the player left). The first depth always ends.
func (s *searcher) stopped() bool {
	if s.armed && !s.stop && (s.ctx.Err() != nil || s.nodes >= s.cap) {
		s.stop = true
	}
	return s.stop
}

// negamax scores the position for the side to move. A sooner win scores higher. A forced move does not use up
// depth, and captures are searched on past the depth: they are compulsory, so the score does not stop in the
// middle of an exchange.
func (s *searcher) negamax(p *pos, d, alpha, beta, ply int) int {
	if s.stop {
		return 0
	}
	if p.pieces(p.white) == 0 {
		return winScore - ply
	}
	if s.first {
		if s.nodes >= s.limit {
			return eval(p) // the move's share is used: the position as it stands
		}
	} else if s.armed && s.nodes >= s.cap {
		s.stop = true
		return 0
	}
	s.nodes++
	if s.nodes&1023 == 0 && s.stopped() {
		return 0
	}
	moves := p.gen(make([]move, 0, 32), true)
	capture := len(moves) > 0
	if !capture {
		moves = p.gen(moves, false)
		if len(moves) == 0 {
			return winScore - ply
		}
		if d <= 0 {
			return eval(p) // a quiet position at the end of the depth
		}
	}
	if ply >= maxPly {
		return eval(p)
	}
	next := d - 1
	if len(moves) == 1 || d <= 0 {
		next = d // a forced move, or a capture past the depth
	}
	best := -2 * winScore
	for _, m := range moves {
		q := p.play(m)
		sc := -s.negamax(&q, next, -beta, -alpha, ply+1)
		if s.stop {
			return 0
		}
		best = max(best, sc)
		alpha = max(alpha, sc)
		if alpha >= beta || s.first && s.nodes >= s.limit {
			break
		}
	}
	return best
}

// value: what a piece of one's own costs. Fewer pieces is better; a queen or a bishop runs into captures and
// costs most, a king and a knight least.
var value = [7]int{0, 100, 90, 120, 110, 140, 70}

// eval scores a quiet position for the side to move: the other side's pieces minus one's own, by value. A
// position with few own pieces against many is good: the player is close to giving the last one away.
func eval(p *pos) int {
	sc := 0
	for _, v := range p.b {
		switch {
		case v == 0:
		case (v > 0) == p.white:
			sc -= value[abs(v)]
		default:
			sc += value[abs(v)]
		}
	}
	return sc
}
