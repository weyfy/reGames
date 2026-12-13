package neighbours

// The solver: it marks cells black or white with named steps, the way a person does, in three tiers. A number's
// square is the cells around it and the cell itself: nine, fewer at the edge.
//
//   - Tier 1, single steps, each about one number: a number with all its black cells leaves the open cells of its
//     square white (whyFull); a number that needs every open cell of its square gets them black (whyNeed).
//   - Tier 2, two numbers whose squares overlap: the black cells the one needs and the other allows leave no
//     black cell for a cell (whyPairWhite), or need it black (whyPairBlack).
//   - Tier 3, what-if: black (or white) in a cell, followed by tiers 1 and 2 on a copy, breaks a rule, so the
//     cell takes the other colour (whyIfBlack, whyIfWhite). As in the number squares (numsquare.MaxIfs,
//     MaxDepth), a what-if counts only when its rule breaks within MaxDepth more marks, and a puzzle may need at
//     most MaxIfs.
//
// The level of a puzzle is the lowest tier that solves it.

import (
	"math/bits"
	"strconv"
	"sync/atomic"

	"gamespaper/games/numsquare"
)

// none: a cell without a number; 0 to 9 are numbers.
const none int8 = -1

// The marks of a cell, the solver's and the player's: open, black, or a ring (white).
const (
	open  int8 = 0
	black int8 = 1
	ring  int8 = 2
)

const (
	whyFull = iota
	whyNeed
	whyPairWhite
	whyPairBlack
	whyIfBlack
	whyIfWhite
	whyCount
)

// The rules a what-if can break: a number with too many black cells, or one that can no longer get them.
const (
	clashOver = iota
	clashUnder
)

type clash struct{ kind, at int }

// ifStep is one what-if: cell i marked try, and after depth more marks the clash showed.
type ifStep struct {
	i, depth int
	try      int8
	c        clash
}

type step struct {
	I     int
	M     int8 // black or ring
	Why   int
	At    int // the number the reason names
	Other int // for a pair: the second number
	Tier  int
	If    ifStep // for whyIfBlack and whyIfWhite: the what-if
}

// board: the numbers, per cell its square, and the cells with a number.
type board struct {
	n      int
	nums   []int8
	square [][]int // the cells around a cell and the cell itself, in order
	sq     []cells // the same as sets
	clues  []int   // the cells with a number
	pairs  [][2]int
	// For the solver's running counts (index): per cell the numbers whose square holds it, and per number the
	// pairs it is in, both as places in clues and pairs.
	cover   [][]int
	pairsOf [][]int
	pairAt  [][2]int // pairs, as places in clues
	place   []int    // per cell its place in clues, -1 for none
}

func newBoard(n int, nums []int8) *board {
	b := &board{n: n, nums: nums, square: make([][]int, n*n), sq: make([]cells, n*n)}
	all := make([]int, 0, 9*n*n) // every square in one array: a maker draws thousands of boards
	for i := range nums {
		r, c, from := i/n, i%n, len(all)
		for rr := max(r-1, 0); rr <= min(r+1, n-1); rr++ {
			for cc := max(c-1, 0); cc <= min(c+1, n-1); cc++ {
				all = append(all, rr*n+cc)
				b.sq[i].add(rr*n + cc)
			}
		}
		b.square[i] = all[from:len(all):len(all)]
	}
	b.index()
	return b
}

// index lists the cells with a number and the pairs of them whose squares overlap.
func (b *board) index() {
	n := b.n
	b.clues, b.pairs, b.pairAt = b.clues[:0], b.pairs[:0], b.pairAt[:0]
	if b.cover == nil {
		// Room for the most at once, so a board's index makes no garbage: nine numbers cover a cell, a number
		// pairs with up to 24 others (two rows and two columns each way), and so with up to 12 after it.
		nn := len(b.nums)
		b.cover, b.pairsOf, b.place = make([][]int, nn), make([][]int, nn), make([]int, nn)
		cover, pairsOf := make([]int, 9*nn), make([]int, 24*nn)
		for i := range nn {
			b.cover[i], b.pairsOf[i] = cover[9*i:9*i:9*i+9], pairsOf[24*i:24*i:24*i+24]
		}
		b.clues, b.pairs, b.pairAt = make([]int, 0, nn), make([][2]int, 0, 12*nn), make([][2]int, 0, 12*nn)
	}
	for i, k := range b.nums {
		b.place[i] = -1
		if k != none {
			b.place[i] = len(b.clues)
			b.clues = append(b.clues, i)
		}
	}
	for i := range b.nums {
		b.cover[i], b.pairsOf[i] = b.cover[i][:0], b.pairsOf[i][:0]
	}
	for x, a := range b.clues {
		for _, j := range b.square[a] {
			b.cover[j] = append(b.cover[j], x)
		}
		// The numbers after a whose square overlaps a's lie within two rows and two columns of it; row by row
		// they come in the order of clues.
		r, c := a/n, a%n
		for rr := r; rr <= min(r+2, n-1); rr++ {
			from := max(c-2, 0)
			if rr == r {
				from = c + 1
			}
			for cc := from; cc <= min(c+2, n-1); cc++ {
				y := b.place[rr*n+cc]
				if y < 0 {
					continue
				}
				b.pairsOf[x] = append(b.pairsOf[x], len(b.pairs))
				b.pairsOf[y] = append(b.pairsOf[y], len(b.pairs))
				b.pairs = append(b.pairs, [2]int{a, b.clues[y]})
				b.pairAt = append(b.pairAt, [2]int{x, y})
			}
		}
	}
}

// cells: a set of cells of a grid up to 11 by 11, one bit a cell (the pair step runs on these while a puzzle
// is made, so it must be quick).
type cells [2]uint64

func (x *cells) add(i int)           { x[i>>6] |= 1 << (i & 63) }
func (x cells) and(y cells) cells    { return cells{x[0] & y[0], x[1] & y[1]} }
func (x cells) andNot(y cells) cells { return cells{x[0] &^ y[0], x[1] &^ y[1]} }
func (x cells) count() int           { return bits.OnesCount64(x[0]) + bits.OnesCount64(x[1]) }
func (x cells) empty() bool          { return x[0]|x[1] == 0 }
func (x cells) first() int {
	if x[0] != 0 {
		return bits.TrailingZeros64(x[0])
	}
	return 64 + bits.TrailingZeros64(x[1])
}

// The solver keeps running counts while it marks, so a step does not look at every number again: per number (its
// place in clues) the black and open cells of its square and the open ones as a set; the numbers a single step can
// use (ready) and those whose rule is broken (bad); and the pairs that may give a step (dirty: a pair whose
// numbers saw no new mark since it gave nothing still gives nothing). The steps are the same as from a fresh look
// at every number and pair, in the same order (TestSolverSteps).
type solver struct {
	b     *board
	st    []int8
	blk   []int8  // per number: its black cells
	opn   []int8  // per number: its open cells
	os    []cells // per number: its open cells as a set
	ready cells   // the numbers (places in clues) with an open cell and all their black cells, or all needed
	bad   cells   // the numbers with too many black cells, or too few left
	dirty []uint64
	steps []step
	tier  int
	log   bool
	next  int // where the next what-if starts (round-robin)
	ifs   int // the what-ifs so far
	clash clash
	// maxIfs: the what-ifs a run may use; depth: how many more marks a what-if's clash may take (MaxDepth; a
	// hint goes deeper only where nothing within it is left); limit, marked: a what-if's bound and its marks.
	maxIfs, depth, limit, marked int
	spare                        *solver // the board of a what-if, kept so a what-if makes no garbage
}

const noLimit = 1 << 30

func newSolver(b *board, st []int8) *solver {
	s := &solver{}
	s.start(b, st)
	return s
}

// start sets s up afresh on board b from the marks st (nil: none), in the slices it has.
func (s *solver) start(b *board, st []int8) {
	nc := len(b.clues)
	*s = solver{b: b, st: fresh(s.st, len(b.nums)), log: true, maxIfs: numsquare.MaxIfs, depth: numsquare.MaxDepth,
		limit: noLimit, blk: fresh(s.blk, nc), opn: fresh(s.opn, nc), os: fresh(s.os, nc),
		dirty: fresh(s.dirty, (len(b.pairs)+63)/64), spare: s.spare}
	copy(s.st, st)
	for x, c := range b.clues {
		for _, j := range b.square[c] {
			switch s.st[j] {
			case black:
				s.blk[x]++
			case open:
				s.opn[x]++
				s.os[x].add(j)
			}
		}
		s.judge(x)
	}
	for p := range b.pairs {
		s.dirty[p>>6] |= 1 << (p & 63)
	}
}

// fresh: x with length n, all zero, in x's room if it has enough.
func fresh[T any](x []T, n int) []T {
	if cap(x) < n {
		return make([]T, n)
	}
	x = x[:n]
	clear(x)
	return x
}

// judge sets number x's place in ready and bad from its counts.
func (s *solver) judge(x int) {
	k, blk, opn := s.b.nums[s.b.clues[x]], s.blk[x], s.opn[x]
	s.ready.put(x, opn > 0 && (blk == k || blk+opn == k))
	s.bad.put(x, blk > k || blk+opn < k)
}

// put: cell (or place) i in the set or out of it.
func (x *cells) put(i int, in bool) {
	if in {
		x[i>>6] |= 1 << (i & 63)
	} else {
		x[i>>6] &^= 1 << (i & 63)
	}
}

// mark: open cell i takes m, and the counts follow.
func (s *solver) mark(i int, m int8) {
	s.st[i] = m
	for _, x := range s.b.cover[i] {
		s.opn[x]--
		s.os[x].put(i, false)
		if m == black {
			s.blk[x]++
		}
		s.judge(x)
		for _, p := range s.b.pairsOf[x] {
			s.dirty[p>>6] |= 1 << (p & 63)
		}
	}
}

func (s *solver) set(i int, m int8, why, at, other, tier int, f ifStep) {
	s.mark(i, m)
	s.tier = max(s.tier, tier)
	s.marked++
	if s.log {
		s.steps = append(s.steps, step{I: i, M: m, Why: why, At: at, Other: other, Tier: tier, If: f})
	}
}

// around: a number's black cells and the open cells of its square, the latter in buf (the view's look at the
// numbers; the solver keeps its own counts).
func (s *solver) around(c int, buf *[9]int) (blacks int, opens []int) {
	opens = buf[:0]
	for _, j := range s.b.square[c] {
		switch s.st[j] {
		case black:
			blacks++
		case open:
			opens = append(opens, j)
		}
	}
	return blacks, opens
}

// tier1 takes one single step: the first number in clues that is ready, at the first open cell of its square.
func (s *solver) tier1() bool {
	if s.ready.empty() {
		return false
	}
	x := s.ready.first()
	c := s.b.clues[x]
	if s.blk[x] == s.b.nums[c] {
		s.set(s.os[x].first(), ring, whyFull, c, -1, 1, ifStep{})
	} else {
		s.set(s.os[x].first(), black, whyNeed, c, -1, 1, ifStep{})
	}
	return true
}

// tier2 takes one step from two numbers whose squares overlap. Of the open cells, x black ones lie in both
// squares; the first number's own part then holds need(a)-x, the second's need(b)-x. The x that fit both bound
// each part; a part with no room for a black cell is white, a part that must be all black is black.
// Only the dirty pairs are looked at, in the order of pairs; one that gives nothing is clean until a mark in the
// square of one of its numbers.
func (s *solver) tier2() bool {
	for w := range s.dirty {
		for s.dirty[w] != 0 {
			p := w<<6 | bits.TrailingZeros64(s.dirty[w])
			if s.pair(p) {
				return true
			}
			s.dirty[w] &^= 1 << (p & 63)
		}
	}
	return false
}

// pair: the step of pair p, if it gives one. The open cells in both squares are the same set from either
// number, and so are the bounds; the first number's own part comes first, then the shared part, then the
// second number's own part.
func (s *solver) pair(p int) bool {
	b := s.b
	xa, xc := b.pairAt[p][0], b.pairAt[p][1]
	a, c := b.clues[xa], b.clues[xc]
	onlyA, both, onlyC := s.os[xa].andNot(b.sq[c]), s.os[xa].and(b.sq[c]), s.os[xc].andNot(b.sq[a])
	nA, nB, nC := onlyA.count(), both.count(), onlyC.count()
	if nA+nB+nC == 0 {
		return false
	}
	needA, needC := int(b.nums[a]-s.blk[xa]), int(b.nums[c]-s.blk[xc])
	lo := max(0, needA-nA, needC-nC)
	hi := min(nB, needA, needC)
	switch {
	case lo > hi:
		return false // the marks break a rule; broken() or a what-if finds it
	case nA > 0 && needA-lo == 0:
		s.set(onlyA.first(), ring, whyPairWhite, a, c, 2, ifStep{})
	case nA > 0 && needA-hi == nA:
		s.set(onlyA.first(), black, whyPairBlack, a, c, 2, ifStep{})
	case nB > 0 && hi == 0:
		s.set(both.first(), ring, whyPairWhite, a, c, 2, ifStep{})
	case nB > 0 && lo == nB:
		s.set(both.first(), black, whyPairBlack, a, c, 2, ifStep{})
	case nC > 0 && needC-lo == 0:
		s.set(onlyC.first(), ring, whyPairWhite, c, a, 2, ifStep{})
	case nC > 0 && needC-hi == nC:
		s.set(onlyC.first(), black, whyPairBlack, c, a, 2, ifStep{})
	default:
		return false
	}
	return true
}

// broken: a number has too many black cells, or can no longer get them.
// The first such number in clues is named.
func (s *solver) broken() bool {
	if s.bad.empty() {
		return false
	}
	x := s.bad.first()
	c := s.b.clues[x]
	if s.blk[x] > s.b.nums[c] {
		s.clash = clash{clashOver, c}
	} else {
		s.clash = clash{clashUnder, c}
	}
	return true
}

// says: a clash in words, as the end of a what-if.
func (c clash) says(b *board) string {
	num := "the " + strconv.Itoa(int(b.nums[c.at])) + " in " + numsquare.Where(b.n, c.at)
	if c.kind == clashOver {
		return num + " would have too many black cells"
	}
	return num + " could no longer get its black cells"
}

// reason: the hint's sentence for a step; for a what-if, the tried colour and where its rule breaks. A cell has
// only one other colour to try, so a hint never needs to say that several were tried.
func reason(b *board, st step) string {
	n := b.n
	num := func(c int) string { return "the " + strconv.Itoa(int(b.nums[c])) + " in " + numsquare.Where(n, c) }
	switch st.Why {
	case whyFull:
		return "T" + num(st.At)[1:] + " has all its black cells, so this cell stays white."
	case whyNeed:
		return "T" + num(st.At)[1:] + " needs every open cell of its square black, so this cell is black."
	case whyPairWhite:
		return "Take " + num(st.At) + " and " + num(st.Other) + ". Together they leave no black cell here. So this cell stays white."
	case whyPairBlack:
		return "Take " + num(st.At) + " and " + num(st.Other) + ". Together they need this cell black. So it is black."
	}
	f, tried, so := st.If, "If this cell were black", "So it stays white."
	if st.Why == whyIfWhite {
		tried, so = "If this cell stayed white", "So it is black."
	}
	return tried + ", " + after(f.depth) + " " + f.c.says(b) + ". " + so
}

// after: how soon a what-if's rule breaks.
func after(depth int) string {
	switch depth {
	case 0:
		return "at once"
	case 1:
		return "after 1 more mark"
	}
	return "after " + strconv.Itoa(depth) + " more marks"
}

// try is the what-if "cell i takes mark m": its clash within limit more marks, or false.
func (s *solver) try(i int, m int8, limit int) (ifStep, bool) {
	if s.spare == nil {
		s.spare = &solver{}
	}
	c := s.spare
	*c = solver{b: s.b, st: append(c.st[:0], s.st...), limit: limit, blk: append(c.blk[:0], s.blk...),
		opn: append(c.opn[:0], s.opn...), os: append(c.os[:0], s.os...), ready: s.ready, bad: s.bad,
		dirty: append(c.dirty[:0], s.dirty...)}
	c.mark(i, m)
	if c.settle(2) {
		return ifStep{}, false
	}
	return ifStep{i: i, depth: c.marked, try: m, c: c.clash}, true
}

// tier3 takes one what-if step: the first, from where the last one left off, whose rule breaks within the depth;
// at most maxIfs in a run.
func (s *solver) tier3() bool {
	if s.ifs >= s.maxIfs {
		return false
	}
	all := len(s.st)
	for k := range all {
		i := (s.next + k) % all
		if s.st[i] != open {
			continue
		}
		for _, try := range []int8{black, ring} {
			if f, ok := s.try(i, try, s.depth); ok {
				s.next = i
				s.ifs++
				if try == black {
					s.set(i, ring, whyIfBlack, i, -1, 3, f)
				} else {
					s.set(i, black, whyIfWhite, i, -1, 3, f)
				}
				return true
			}
		}
	}
	return false
}

// settleRounds counts the rounds of settle in every solver. Only tests read it: TestGeneratorTime bounds the
// maker's work by it, the same on a busy machine as on an idle one.
var settleRounds atomic.Int64

// settle takes steps up to maxTier until none is left, or until it marked more than limit cells; false when the
// marks break a rule on the way.
func (s *solver) settle(maxTier int) bool {
	for {
		settleRounds.Add(1)
		if s.marked > s.limit {
			return true
		}
		if s.broken() {
			return false
		}
		switch {
		case s.tier1():
		case maxTier >= 2 && s.tier2():
		case maxTier >= 3 && s.tier3():
		default:
			return true
		}
	}
}

func (s *solver) full() bool {
	for _, m := range s.st {
		if m == open {
			return false
		}
	}
	return true
}

// solve: the one answer (black or ring per cell), with the steps and the highest tier used; ok false when the
// tiers up to maxTier do not finish it, or it breaks a rule.
func solve(b *board, maxTier int) (sol []int8, steps []step, tier int, ok bool) {
	s := newSolver(b, make([]int8, b.n*b.n))
	if !s.settle(maxTier) || !s.full() {
		return nil, nil, 0, false
	}
	return s.st, s.steps, s.tier, true
}

// solves: whether the tiers up to maxTier finish the puzzle; solve without the steps, in s's slices (thin runs it
// thousands of times a puzzle).
func (s *solver) solves(b *board, maxTier int) bool {
	s.start(b, nil)
	s.log = false
	return s.settle(maxTier) && s.full()
}

// tierOf: the lowest tier that solves the puzzle, 0 for none.
func tierOf(b *board) int {
	var s solver
	for t := 1; t <= 3; t++ {
		if s.solves(b, t) {
			return t
		}
	}
	return 0
}
