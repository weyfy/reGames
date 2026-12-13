package xiangqi

import (
	"context"
	"math/rand/v2"
	"slices"
)

// ---- the tablet's search ----

// Levels (named as chess names them on its sheet: Gentle, Fair, Strong): the deepest search in plies, the count of
// positions one search may look at, and a margin: at a margin above 0 the tablet scores every move fully and picks
// at random among the moves no more than that much below the best. The count, not the clock, ends a search.
// Level 0 is the hint.
var (
	maxDepth = [levels + 1]int{8, 2, 5, 16}
	Nodes    = [levels + 1]int{60_000, 4_000, 20_000, 120_000}
	margin   = [levels + 1]int{0, 60, 0, 0}
)

const (
	winScore = 100_000
	maxPly   = 64
)

// Piece values (a soldier before the river is 100) and the point tables, both our own.
var value = [8]int{0, 0, 120, 120, 400, 900, 450, 100}

// table[kind][point]: a bonus for a red piece on that point; Black reads it mirrored top to bottom.
var table [8][nPoints]int

func init() {
	abs := func(a int) int {
		if a < 0 {
			return -a
		}
		return a
	}
	for q := int8(0); q < nPoints; q++ {
		x, y := xy(q)
		mid := 4 - abs(x-4) // 0 at the edge, 4 on the middle file
		fwd := 9 - y        // 0 on Red's back rank, 9 on Black's
		// The general: at home on the back rank, out of the middle file a little.
		table[general][q] = -15 * (9 - y)
		if x == 4 {
			table[general][q] -= 5
		}
		table[advisor][q] = 0
		if x == 4 && y == 8 {
			table[advisor][q] = 10
		}
		table[elephant][q] = 0
		if x == 4 && y == 7 {
			table[elephant][q] = 15
		}
		// The horse: toward the middle and forward, not on the edge, best just over the river and before the palace.
		h := 6*mid + 6*min(fwd, 7)
		if x == 0 || x == 8 {
			h -= 30
		}
		if y == 0 {
			h -= 30
		}
		table[horse][q] = h
		// The chariot: open files and the other half.
		table[chariot][q] = 3 * mid
		if y <= 4 {
			table[chariot][q] += 15
		}
		if y == 1 {
			table[chariot][q] += 15
		}
		// The cannon: the middle file at home, the back of the other side.
		c := 0
		if x == 4 && y >= 5 {
			c += 25
		}
		if y <= 2 {
			c += 10
		}
		table[cannon][q] = c + 2*mid
		// The soldier: worth twice as much over the river, more near the palace, little on the last row.
		s := 0
		if y <= 4 {
			s = 90 + 8*mid
			if y <= 2 && x >= 2 && x <= 6 {
				s += 40
			}
			if y == 0 {
				s -= 70
			}
		} else if y == 5 || (y == 6 && x == 4) {
			s = 10
		}
		table[soldier][q] = s
	}
}

func mirror(q int8) int8 { x, y := xy(q); return int8((9-y)*files + x) }

// evaluate scores the position for the side to move.
func evaluate(p *pos) int {
	sc := 0
	for q := int8(0); q < nPoints; q++ {
		c := p.b[q]
		if c == 0 {
			continue
		}
		k := kindOf(c)
		if sideOf(c) == red {
			sc += value[k] + table[k][q]
		} else {
			sc -= value[k] + table[k][mirror(q)]
		}
	}
	if p.turn == black {
		sc = -sc
	}
	return sc + 10 // a small bonus for the move
}

func bestMove(ctx context.Context, p pos, lv int, hist []uint64, check []bool, calm int, rnd *rand.Rand) mv {
	m, _ := search(ctx, p, lv, hist, check, calm, rnd)
	return m
}

type searcher struct {
	ctx    context.Context
	cap    int
	nodes  int
	stop   bool
	path   []uint64 // positions since the last capture: of the game, then of the search line
	killer [maxPly][2]mv
	hist   [nPoints][nPoints]int32
	buf    [maxPly + 16][]mv
	keys   [maxPly + 16][]int32
}

// search returns the move at level lv and the count of positions it looked at. hist and check are the game so
// far (xiangqi.go), calm the plies since the last capture: a move that ends the game by the repeat rule scores as
// its end, and a move back to a position of the game since the last capture scores as a draw.
func search(ctx context.Context, p pos, lv int, hist []uint64, check []bool, calm int, rnd *rand.Rand) (mv, int) {
	var root [128]mv
	moves := p.moves(root[:0])
	if len(moves) == 0 {
		return noMove, 0
	}
	if len(moves) == 1 {
		return moves[0], 0
	}
	s := &searcher{ctx: ctx, cap: Nodes[lv]}
	// The line of the game since the last capture: earlier positions cannot come back.
	calm = min(max(calm, 0), len(hist)-1)
	s.path = append(s.path, hist[len(hist)-1-calm:]...)
	// Moves that end the game by the repeat rule get their score now.
	fixed := map[mv]int{}
	for _, m := range moves {
		q := p
		q.do(m)
		h := append(append([]uint64{}, hist...), q.hash)
		c := append(append([]bool{}, check...), q.inCheck())
		switch r := repeatResult(h, c); {
		case r == 0:
		case r < 0:
			fixed[m] = 0
		case r == p.turn:
			fixed[m] = winScore - 1
		default:
			fixed[m] = -winScore + 1
		}
	}
	scores := make([]int, len(moves))
	for i, m := range moves { // a first order: captures of the most valuable piece first
		scores[i] = s.key(&p, m, 0)
	}
	best, bestScore := moves[0], -2*winScore
	for d := 1; d <= maxDepth[lv]; d++ {
		order(moves, scores)
		alpha := -2 * winScore
		iterBest, iterScore := noMove, -2*winScore
		for i, m := range moves {
			var sc int
			if f, ok := fixed[m]; ok {
				sc = f
			} else {
				q := p
				took := q.do(m)
				lo := alpha
				if margin[lv] > 0 {
					lo = -2 * winScore // every move scored in full
				}
				s.path = append(s.path, q.hash)
				ext := 0
				if q.inCheck() {
					ext = 1
				}
				c := calm + 1
				if took != 0 {
					c = 0
				}
				sc = -s.negamax(&q, d-1+ext, 1, -2*winScore, -lo, c)
				s.path = s.path[:len(s.path)-1]
			}
			if s.stop {
				break
			}
			scores[i] = sc
			if sc > iterScore {
				iterBest, iterScore = m, sc
			}
			if sc > alpha {
				alpha = sc
			}
		}
		if s.stop {
			// An unfinished round: its first move is the best of the round before, so its best so far is at least as
			// good, and searched deeper.
			if iterBest != noMove && margin[lv] == 0 {
				best, bestScore = iterBest, iterScore
			}
			break
		}
		best, bestScore = iterBest, iterScore
		if margin[lv] > 0 && d == maxDepth[lv] {
			var near []mv
			for i, m := range moves {
				if scores[i] >= iterScore-margin[lv] {
					near = append(near, m)
				}
			}
			return near[rnd.IntN(len(near))], s.nodes
		}
		if iterScore >= winScore-maxPly {
			break // a mate is found
		}
	}
	if margin[lv] > 0 {
		// Cut short: among the moves of the last whole round.
		var near []mv
		for i, m := range moves {
			if scores[i] >= bestScore-margin[lv] {
				near = append(near, m)
			}
		}
		if len(near) > 0 {
			return near[rnd.IntN(len(near))], s.nodes
		}
	}
	return best, s.nodes
}

// order sorts the moves by their scores, highest first.
func order(moves []mv, scores []int) {
	idx := make([]int, len(moves))
	for i := range idx {
		idx[i] = i
	}
	slices.SortStableFunc(idx, func(a, b int) int { return scores[b] - scores[a] })
	m2, s2 := slices.Clone(moves), slices.Clone(scores)
	for i, j := range idx {
		moves[i], scores[i] = m2[j], s2[j]
	}
}

// key: a move's order: captures by the taken piece's value less a little of the taker's, then killers, then history.
func (s *searcher) key(p *pos, m mv, ply int) int {
	if c := p.b[m.t]; c != 0 {
		return 1_000_000 + 10*value[kindOf(c)] - value[kindOf(p.b[m.f])]/10
	}
	if ply < maxPly && (s.killer[ply][0] == m || s.killer[ply][1] == m) {
		return 900_000
	}
	return int(s.hist[m.f][m.t])
}

func (s *searcher) tick() bool {
	s.nodes++
	if s.nodes >= s.cap {
		s.stop = true
	}
	if s.nodes&1023 == 0 && s.ctx.Err() != nil {
		s.stop = true
	}
	return s.stop
}

// seen: the position came before on the line (the game since the last capture, then the search), with the same
// side to move. The search scores that as a draw.
func (s *searcher) seen(h uint64, calm int) bool {
	n := len(s.path)
	for i := n - 3; i >= 0 && i >= n-1-calm; i -= 2 {
		if s.path[i] == h {
			return true
		}
	}
	return false
}

// sorted lists the moves of p by the pieces' rules (the check rule comes later), best first.
func (s *searcher) sorted(p *pos, ply int, caps bool) []mv {
	b := ply
	if b >= len(s.buf) {
		b = len(s.buf) - 1
	}
	ms := p.pseudo(s.buf[b][:0], caps)
	s.buf[b] = ms
	keys := s.keys[b][:0]
	for _, m := range ms {
		keys = append(keys, int32(s.key(p, m, ply)))
	}
	s.keys[b] = keys
	// Insertion sort: the lists are short.
	for i := 1; i < len(ms); i++ {
		m, k := ms[i], keys[i]
		j := i - 1
		for j >= 0 && keys[j] < k {
			ms[j+1], keys[j+1] = ms[j], keys[j]
			j--
		}
		ms[j+1], keys[j+1] = m, k
	}
	return ms
}

// negamax: the score of p for the side to move, searched depth plies deep; calm: the plies since the last capture.
func (s *searcher) negamax(p *pos, depth, ply, alpha, beta, calm int) int {
	if s.tick() {
		return 0
	}
	if s.seen(p.hash, calm) {
		return 0
	}
	if depth <= 0 || ply >= maxPly {
		return s.quiet(p, ply, alpha, beta, 0)
	}
	ms := slices.Clone(s.sorted(p, ply, false))
	legal := 0
	for _, m := range ms {
		q := *p
		c := q.do(m)
		if q.gen[p.turn] < 0 || q.attacked(q.gen[p.turn], p.turn) {
			continue
		}
		legal++
		ext := 0
		if ply < maxPly/2 && q.inCheck() {
			ext = 1
		}
		s.path = append(s.path, q.hash)
		nc := calm + 1
		if c != 0 {
			nc = 0
		}
		sc := -s.negamax(&q, depth-1+ext, ply+1, -beta, -alpha, nc)
		s.path = s.path[:len(s.path)-1]
		if s.stop {
			return 0
		}
		if sc > alpha {
			alpha = sc
			if sc >= beta {
				if c == 0 {
					if s.killer[ply][0] != m {
						s.killer[ply][1], s.killer[ply][0] = s.killer[ply][0], m
					}
					s.hist[m.f][m.t] += int32(depth * depth)
				}
				return beta
			}
		}
	}
	if legal == 0 {
		return -winScore + ply // no legal move loses, mate or not
	}
	return alpha
}

// quiet searches captures only until the position is calm; in check it searches every move.
func (s *searcher) quiet(p *pos, ply, alpha, beta, qd int) int {
	if s.tick() {
		return 0
	}
	inCheck := p.inCheck()
	if !inCheck {
		stand := evaluate(p)
		if stand >= beta {
			return beta
		}
		if stand > alpha {
			alpha = stand
		}
		if qd >= 8 || ply >= maxPly {
			return alpha
		}
	} else if qd >= 8 || ply >= maxPly {
		return evaluate(p)
	}
	ms := slices.Clone(s.sorted(p, ply, !inCheck))
	legal := 0
	for _, m := range ms {
		q := *p
		q.do(m)
		if q.gen[p.turn] < 0 || q.attacked(q.gen[p.turn], p.turn) {
			continue
		}
		legal++
		sc := -s.quiet(&q, ply+1, -beta, -alpha, qd+1)
		if s.stop {
			return 0
		}
		if sc > alpha {
			alpha = sc
			if sc >= beta {
				return beta
			}
		}
	}
	if inCheck && legal == 0 {
		return -winScore + ply
	}
	return alpha
}
