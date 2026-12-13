package tafl

import (
	"context"
	"math/rand/v2"
)

// ---- the tablet's search ----

// Levels: the deepest search (moves), the share of random moves in percent, and the count of positions one search
// may look at. The count, not the clock, ends a search. Level 0 is the hint.
var (
	depth = [levels + 1]int{6, 2, 4, 12}
	slip  = [levels + 1]int{0, 20, 0, 0}
	Nodes = [levels + 1]int{40_000, 800, 8_000, 150_000}
)

const winScore = 100_000

// circle: what a move back to a position of the game costs, each time it was there.
const circle = 40

func bestMove(ctx context.Context, p pos, lv int, seen map[pos]int, rnd *rand.Rand) mv {
	m, _ := search(ctx, p, lv, seen, rnd)
	return m
}

// search returns the move at level lv and the count of positions it looked at. seen counts the positions of the
// game so far: a move back to one of them scores lower, and one that comes back a third time is a draw.
func search(ctx context.Context, p pos, lv int, seen map[pos]int, rnd *rand.Rand) (mv, int) {
	moves := p.moves(nil)
	if len(moves) == 0 {
		return mv{-1, -1}, 0
	}
	if rnd.IntN(100) < slip[lv] || len(moves) == 1 {
		return moves[rnd.IntN(len(moves))], 0
	}
	s := &searcher{ctx: ctx, cap: Nodes[lv]}
	// A move that wins at once is played at once.
	for _, m := range moves {
		q := p
		q.do(m)
		if q.done() == p.turn {
			return m, 1
		}
	}
	scores := make([]int, len(moves))
	for i, m := range moves { // a first order: by a shallow look
		q := p
		q.do(m)
		scores[i] = -evaluate(&q)
	}
	best := moves
	for d := 1; d <= depth[lv]; d++ {
		sortBy(moves, scores)
		alpha := -2 * winScore
		var ties []mv
		done := true
		for i, m := range moves {
			q := p
			q.do(m)
			var sc int
			if n := seen[q]; n >= 2 {
				sc = 0 // a third time: a draw
			} else {
				sc = -s.negamax(&q, d-1, -2*winScore, -alpha+1, 1)
				if n > 0 && sc < winScore-1000 {
					sc -= circle * n
				}
			}
			if s.stop {
				done = false
				break
			}
			scores[i] = sc
			switch {
			case sc > alpha:
				alpha, ties = sc, []mv{m}
			case sc == alpha:
				ties = append(ties, m)
			}
		}
		if !done {
			break
		}
		if alpha <= -winScore+1000 && d > 1 {
			break // every move loses against best play: keep the moves that looked best before, the other side may slip
		}
		best = ties
		if alpha >= winScore-1000 {
			break
		}
	}
	return best[rnd.IntN(len(best))], s.nodes
}

func sortBy(moves []mv, scores []int) {
	for i := 1; i < len(moves); i++ {
		for j := i; j > 0 && scores[j] > scores[j-1]; j-- {
			moves[j], moves[j-1] = moves[j-1], moves[j]
			scores[j], scores[j-1] = scores[j-1], scores[j]
		}
	}
}

type searcher struct {
	ctx     context.Context
	nodes   int
	cap     int
	stop    bool
	buf     [64][]mv
	killer  [64]mv
	history [81][81]int32
}

// negamax scores the position for the side to move. A sooner win scores higher.
func (s *searcher) negamax(p *pos, d, alpha, beta, ply int) int {
	if s.stop || s.nodes >= s.cap || s.nodes&1023 == 1023 && s.ctx.Err() != nil {
		s.stop = true
		return 0
	}
	s.nodes++
	if p.king < 0 {
		if p.turn == attackers {
			return winScore - ply
		}
		return -winScore + ply
	}
	if p.escape(int(p.king)) {
		if p.turn == defenders {
			return winScore - ply
		}
		return -winScore + ply
	}
	// The king with a free line to his goal and the defenders to move: he escapes next.
	if p.turn == defenders && routes(p, 1) > 0 {
		return winScore - ply - 1
	}
	if d <= 0 || ply >= 63 {
		return evaluate(p)
	}
	ms := p.moves(s.buf[ply][:0])
	s.buf[ply] = ms
	if len(ms) == 0 {
		return -winScore + ply
	}
	s.order(p, ms, ply)
	best := -2 * winScore
	for i, m := range ms {
		q := *p
		q.do(m)
		sc := -s.negamax(&q, d-1, -beta, -alpha, ply+1)
		if s.stop {
			return 0
		}
		if sc > best {
			best = sc
		}
		if sc > alpha {
			alpha = sc
		}
		if alpha >= beta {
			s.killer[ply] = m
			s.history[m.f][m.t] += int32(d * d)
			_ = i
			break
		}
	}
	return best
}

// order puts likely good moves first: the killer of this depth, king moves, moves next to the king, then by history.
func (s *searcher) order(p *pos, ms []mv, ply int) {
	key := make([]int32, len(ms))
	k := int(p.king)
	for i, m := range ms {
		v := s.history[m.f][m.t]
		if m == s.killer[ply] {
			v += 1 << 20
		}
		if int(m.f) == k {
			v += 1 << 18
		}
		for d := 0; d < 4; d++ {
			if p.step(int(m.t), d) == k {
				v += 1 << 17
			}
		}
		key[i] = v
	}
	for i := 1; i < len(ms); i++ {
		for j := i; j > 0 && key[j] > key[j-1]; j-- {
			ms[j], ms[j-1] = ms[j-1], ms[j]
			key[j], key[j-1] = key[j-1], key[j]
		}
	}
}

// routes counts the king's free lines to a square where he wins, up to most.
func routes(p *pos, most int) int {
	k := int(p.king)
	n := 0
	for d := 0; d < 4; d++ {
		for t := p.step(k, d); t >= 0 && p.b[t] == empty; t = p.step(t, d) {
			if p.escape(t) {
				n++
				if n >= most {
					return n
				}
				break
			}
		}
	}
	return n
}

// evaluate scores a quiet position for the side to move: the pieces on the board, the king's free lines to his
// goal, his room, how close he is to his goal, and the attackers next to him.
func evaluate(p *pos) int {
	a, d := p.count()
	n := int(p.n)
	k := int(p.king)
	kx, ky := k%n, k/n
	sc := 0 // for the attackers
	if p.r().corners {
		sc += 90*a - 160*(d-1)
	} else {
		sc += 70*a - 110*(d-1)
	}
	free := routes(p, 4)
	switch {
	case free >= 2:
		sc -= 2_000 // two lines: one block cannot stop him
	case free == 1:
		sc -= 300
	}
	room := 0
	for dd := 0; dd < 4; dd++ {
		for t := p.step(k, dd); t >= 0 && p.b[t] == empty; t = p.step(t, dd) {
			room++
		}
		if q := p.step(k, dd); q >= 0 && p.b[q] == att {
			sc += 35
		}
	}
	sc -= 6 * room
	if p.r().corners {
		dist := min(kx, n-1-kx) + min(ky, n-1-ky)
		sc += 12 * dist
		// Attackers that watch the corners from a slant square in front of them.
		for _, q := range [4]int{n + 1, 2*n - 2, n*(n-2) + 1, n*(n-1) - 2} {
			if p.b[q] == att {
				sc += 20
			}
		}
	} else {
		dist := min(kx, n-1-kx, ky, n-1-ky)
		sc += 25 * dist
	}
	if p.turn == attackers {
		return sc
	}
	return -sc
}
