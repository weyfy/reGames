package draughts

import (
	"context"
	"math/rand/v2"
	"time"
)

// ---- the tablet's search ----

// Levels: the deepest search (turns) and the share of random moves; [0] is the hint. Under English and German
// rules a turn ends at its level's time limit, as before the large boards came. On the large board and the Turkish
// board it ends at a count of positions (nodes): the same work on every tablet, under 3 s on the tablet's one slow
// core for positions of a game. There the cap holds for the whole turn, the first depth and its captures included:
// one turn searches at most its cap and one node more for each move of the turn.
// Over all of it stands turnLimit, for the hint and the turn on every board. A board built so that its capture
// lists reach their cap (engine.go) costs far more a node: on review Z's board (crowded_test.go, black to move) the
// node cap alone let the hint and the turn take 9.5 s on a desktop (review AC, L-2), and no game of 12,240 random
// ones came near that cap. When turnLimit ends, the turn is the best move of the deepest search that ended; in the
// first depth, the best of the moves scored so far, or the first move: always a legal move. The search stops at
// once when the player leaves. The processor's work is the battery's cost.
var (
	depth  = [levels + 1]int{4, 1, 3, 6, 14}
	slip   = [levels + 1]int{0, 50, 15, 0, 0}
	budget = [levels + 1]time.Duration{0, time.Second / 2, time.Second / 2, time.Second, 2 * time.Second}
	// Nodes: the caps of the large and the Turkish board, per level ([0]: the hint).
	Nodes = [levels + 1]int{50_000, 2_000, 12_000, 50_000, 130_000}
)

const winScore = 100_000

// turnLimit: the most one search may take, the hint's and the tablet's turn on every board (the time a turn of
// the large boards is meant to stay under). The level's own limits under English and German rules are shorter.
const turnLimit = 3 * time.Second

// bestMove returns the tablet's turn at level lv (0: the hint) under a time limit (0: none), or an empty move.
// It is the search of English and German rules; the tests use it to play fast games.
func bestMove(ctx context.Context, p pos, lv int, limit time.Duration, rnd *rand.Rand) move {
	m, _ := searchWith(ctx, p, lv, limit, 0, rnd)
	return m
}

// search is the tablet's turn as the game plays it, and the hint (lv 0): the time limit of the level under
// English and German rules, the node cap on the large and the Turkish board, and turnLimit over all of it. It also
// gives the count of positions searched.
func search(ctx context.Context, p pos, lv int, rnd *rand.Rand) (move, int) {
	if p.vt().capped {
		return searchWith(ctx, p, lv, turnLimit, Nodes[lv], rnd)
	}
	limit := budget[lv]
	if lv == 0 {
		limit = turnLimit
	}
	return searchWith(ctx, p, lv, limit, 0, rnd)
}

func searchWith(ctx context.Context, p pos, lv int, limit time.Duration, cap int, rnd *rand.Rand) (move, int) {
	moves := p.moves()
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
	if limit > 0 {
		var cancel context.CancelFunc
		s.ctx, cancel = context.WithTimeout(ctx, limit)
		defer cancel()
	}
	scores := make([]int, len(moves))
	best := []move{moves[0]}
	for d := 1; d <= depth[lv]; d++ {
		sortBy(moves, scores) // the best moves of the last depth first
		alpha := -2 * winScore
		var ties []move
		done := true
		s.armed = d > 1 // the first depth always ends: it gives a move
		s.first = d == 1 && cap > 0
		for i, m := range moves {
			if s.first {
				// Each move gets its share of what is left of the cap; a share not used goes to the next moves.
				s.limit = s.nodes + (cap-s.nodes)/(len(moves)-i)
			}
			q := p
			q.do(m)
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
			if s.late {
				// The time ended in the first depth: the moves scored so far give the turn (this one is scored).
				done = false
				best = ties
				break
			}
		}
		s.first = false
		if !done {
			break
		}
		best = ties
		if alpha >= winScore-100 || alpha <= -winScore+100 {
			break // a forced end is found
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
	cap   int // 0: no cap
	stop  bool
	armed bool
	// The first depth under a node cap: its move's share ends at limit. There a capture search stops and scores
	// the position as it stands, and each search above it keeps the best it has: a move is never left unscored.
	first bool
	limit int
	late  bool // the time ended or the player left (ctx): no position is searched on
}

// out: the time ended or the player left. Read at every node: on a crowded board one node can cost tens of
// milliseconds.
func (s *searcher) out() bool {
	if !s.late && s.ctx.Err() != nil {
		s.late = true
	}
	return s.late
}

// stopped: the search must end now (the time, the cap, or the player left). The first depth always ends.
func (s *searcher) stopped() bool {
	if s.armed && !s.stop && (s.out() || s.cap > 0 && s.nodes >= s.cap) {
		s.stop = true
	}
	return s.stop
}

// negamax scores the position for the side to move. A sooner win scores higher. Captures are searched on past
// the depth, a few turns at most, so the score does not stop in the middle of an exchange.
func (s *searcher) negamax(p *pos, d, alpha, beta, ply int) int {
	if s.stop {
		return 0
	}
	if s.armed && s.cap > 0 && s.nodes >= s.cap {
		s.stop = true
		return 0
	}
	s.nodes++
	if s.out() {
		if s.armed {
			s.stop = true
			return 0
		}
		// The first depth: the position is scored as it stands, without its moves, and the turn ends after it.
		return evaluate(p)
	}
	if p.vt().lone {
		if l := lone(p); l != 0 {
			if l < 0 {
				return 0
			}
			if l == p.turn {
				return -winScore + ply
			}
			return winScore - ply
		}
	}
	ms := p.moves()
	if len(ms) == 0 {
		return -winScore + ply
	}
	if d <= 0 && (len(ms[0].caps) == 0 || d < -6 || s.first && s.nodes >= s.limit) {
		return evaluate(p)
	}
	for _, m := range ms {
		q := *p
		q.do(m)
		sc := -s.negamax(&q, d-1, -beta, -alpha, ply+1)
		if sc > alpha {
			alpha = sc
		}
		if alpha >= beta || s.first && s.nodes >= s.limit {
			break
		}
	}
	return alpha
}

// lone: the Turkish end of one piece against a king, for the search: the side that lost (1 or 2), -1 for one
// king against one king, else 0. The game's own check is state.lone; both read the same counts.
func lone(p *pos) int8 {
	var n, k [3]int
	for s := int8(1); s <= 2; s++ {
		m, kk := p.count(s)
		n[s], k[s] = m+kk, kk
	}
	switch {
	case n[1] == 1 && n[2] == 1 && k[1] == 1 && k[2] == 1:
		return -1
	case n[1] == 1 && k[2] > 0:
		return 1
	case n[2] == 1 && k[1] > 0:
		return 2
	}
	return 0
}

// evaluate: the score of the position for the side to move.
func evaluate(p *pos) int {
	switch p.v {
	case vLarge:
		return evalLarge(p)
	case vTurkish:
		return evalTurkish(p)
	}
	return eval8(p)
}

// eval8: material, men's progress, and the guard of the own back row (8 by 8, as before the large boards).
func eval8(p *pos) int {
	king := 160
	if p.v == vGerman {
		king = 320 // a flying king
	}
	sc := 0
	for sq, v := range p.b[:64] {
		if v == 0 {
			continue
		}
		r, c := sq/8, sq%8
		val := king
		if !isKing(v) {
			adv := 7 - r // rows from player 1's back row
			if side(v) == 2 {
				adv = r
			}
			val = 100 + 3*adv
			if adv == 0 {
				val += 8 // the back row keeps the other side from crowning
			}
		} else if c >= 2 && c <= 5 && r >= 2 && r <= 5 {
			val += 6 // a king in the middle
		}
		if side(v) == p.turn {
			sc += val
		} else {
			sc -= val
		}
	}
	return sc
}

// The large board's tables (own values). A man by its rows from its own back row: the guard of the back row,
// a calm middle, then more the nearer it comes to the crown. By its column: the middle holds the game together,
// the edge men have half the moves. A king is worth three men and a little, more in the middle.
var (
	largeRow  = [10]int{8, 0, 1, 3, 5, 8, 12, 18, 26, 0}
	largeCol  = [10]int{-4, 0, 2, 4, 5, 5, 4, 2, 0, -4}
	largeKing = 330
)

func evalLarge(p *pos) int {
	sc := 0
	for sq, v := range p.b[:100] {
		if v == 0 {
			continue
		}
		r, c := sq/10, sq%10
		var val int
		if isKing(v) {
			val = largeKing
			if r >= 2 && r <= 7 && c >= 2 && c <= 7 {
				val += 10
			}
		} else {
			adv := 9 - r
			if side(v) == 2 {
				adv = r
			}
			val = 100 + largeRow[adv] + largeCol[c]
		}
		if side(v) == p.turn {
			sc += val
		} else {
			sc -= val
		}
	}
	return sc
}

// The Turkish board's tables (own values). A man by its rows from its own edge: the men start on rows 1 and 2,
// and a man near the crown is worth more. By its column: a man in the middle has three ways to go. A king rules
// rows and columns at once and is worth about three men; the lone-piece end makes each extra piece count.
var (
	turkRow  = [8]int{0, 0, 2, 5, 9, 15, 24, 0}
	turkCol  = [8]int{0, 2, 3, 4, 4, 3, 2, 0}
	turkKing = 300
)

func evalTurkish(p *pos) int {
	sc := 0
	for sq, v := range p.b[:64] {
		if v == 0 {
			continue
		}
		r, c := sq/8, sq%8
		var val int
		if isKing(v) {
			val = turkKing
		} else {
			adv := 7 - r
			if side(v) == 2 {
				adv = r
			}
			val = 100 + turkRow[adv] + turkCol[c]
		}
		if side(v) == p.turn {
			sc += val
		} else {
			sc -= val
		}
	}
	return sc
}
