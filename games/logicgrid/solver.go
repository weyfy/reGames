package logicgrid

// The solver: it marks cells with named steps, the way a person does, in three tiers. A tick crosses the open
// cells of its row and column in the block, as on the page.
//
//   - Tier 1, single steps (Gentle): a sentence read directly (is, is not, either, and that an order sentence
//     names two different things); one cell left open in a row or column of a block; a tick carried through a
//     third group; a cross carried over a tick through a third group; the bounds of a "before" or "after"
//     sentence; an either-or sentence with one side gone.
//   - Tier 2 (Fair): the same steps on the harder sentences: an "of two" sentence read directly (no third thing is
//     either of the two) and as an either-or with one side gone; the bounds of an "exactly" or "next to" sentence;
//     and a cross carried through the open cells of a third group (no item of it goes with both).
//   - Tier 3, what-if (Strong): a tick (or a cross) in a cell, followed by tiers 1 and 2 on a copy, breaks a
//     sentence or the one-each rule, so the cell takes the other mark. As in the number squares (numsquare.MaxIfs,
//     MaxDepth), a what-if counts only when the rule breaks within MaxDepth more marks, and a puzzle may need at
//     most MaxIfs of them.
//
// The level of a puzzle is the lowest tier that solves it.

import "gamespaper/games/numsquare"

// The reasons of a step.
const (
	whyClue       = iota // a sentence read directly
	whyLeft              // one cell left open in a line
	whyTaken             // a line has its tick already
	whyCarryTick         // a tick carried through a third group
	whyCarryCross        // a cross carried over a tick
	whyBounds            // the bounds of an order sentence
	whyEither            // an either-or with one side gone
	whyVia               // a cross carried through the open cells of a third group
	whyIfTick            // a tick here breaks a rule
	whyIfCross           // a cross here breaks a rule
	whyCount
)

// The rules a what-if can break.
const (
	clashClue  = iota // a sentence can no longer hold
	clashEmpty        // a line has no tick and no open cell
	clashTwo          // a line has two ticks
	clashCarry        // two ticks join across a cross
)

type clash struct{ kind, at int } // at: the sentence, the line or the cross

// ifStep is one what-if: cell i marked try, and after depth more marks the clash showed; the first of those marks
// was first with fm (the hint names it).
type ifStep struct {
	i, depth, first int
	try, fm         int8
	c               clash
}

type step struct {
	I    int
	M    int8
	Why  int
	Clue int // the sentence the step follows from, or -1
	A, B int // carry: the two cells; a line step: the line in A; via: the third group in A
	Tier int
	If   ifStep
}

type solver struct {
	b     *board
	st    []int8
	steps []step
	tier  int
	log   bool
	next  int // where the next what-if starts (round-robin)
	ifs   int // the what-ifs so far
	cl    clash
	// maxIfs: the what-ifs a run may use; depth: how many more marks a what-if's clash may take; limit, marked: a
	// what-if's bound and its marks.
	maxIfs, depth, limit, marked int
	first                        int // the first cell this run marked, and its mark
	fm                           int8
}

const noLimit = 1 << 30

func newSolver(b *board, st []int8) *solver {
	return &solver{b: b, st: append([]int8(nil), st...), log: true, maxIfs: numsquare.MaxIfs,
		depth: numsquare.MaxDepth, limit: noLimit}
}

func (s *solver) clone() *solver {
	return &solver{b: s.b, st: append([]int8(nil), s.st...), limit: noLimit}
}

// put marks a cell; a tick crosses the open cells of its row and column in the block.
func (s *solver) put(i int, m int8) {
	s.st[i] = m
	if m != tick {
		return
	}
	x, y := s.b.ends(i)
	for j := 0; j < s.b.k; j++ {
		for _, c := range [2]int{s.b.cell(x, el{y.G, j}), s.b.cell(el{x.G, j}, y)} {
			if s.st[c] == open {
				s.st[c] = cross
			}
		}
	}
}

func (s *solver) set(i int, m int8, why, clue, a, bb, tier int, f ifStep) {
	s.put(i, m)
	s.tier = max(s.tier, tier)
	if s.marked == 0 {
		s.first, s.fm = i, m
	}
	s.marked++
	if s.log {
		s.steps = append(s.steps, step{I: i, M: m, Why: why, Clue: clue, A: a, B: bb, Tier: tier, If: f})
	}
}

func (s *solver) at(x, y el) int8 { return s.st[s.b.cell(x, y)] }

// tickIn: the item of group g ticked with e, or -1.
func (s *solver) tickIn(e el, g int) int {
	for j := 0; j < s.b.k; j++ {
		if s.at(e, el{g, j}) == tick {
			return j
		}
	}
	return -1
}

// cand: the order places item e may still have, a bit each.
func (s *solver) cand(e el) uint {
	if t := s.tickIn(e, s.b.order); t >= 0 {
		return 1 << t
	}
	var m uint
	for p := 0; p < s.b.k; p++ {
		if s.at(e, el{s.b.order, p}) != cross {
			m |= 1 << p
		}
	}
	return m
}

// mark: an open cell gets m, a step of the given reason; false when the cell is not open.
func (s *solver) mark(c int, m int8, why, clue, a, bb, tier int) bool {
	if s.st[c] != open {
		return false
	}
	s.set(c, m, why, clue, a, bb, tier, ifStep{})
	return true
}

// direct reads a sentence on its own: is, is not, either, the two different things of an order sentence, and
// (tier 2) an "of two" sentence: A and B belong to different things, and no third thing is either.
func (s *solver) direct(ci int, c clue, tier int) bool {
	b, it := s.b, c.It
	switch c.Kind {
	case kIs:
		return s.mark(b.cell(it[0], it[1]), tick, whyClue, ci, -1, -1, 1)
	case kNot:
		return s.mark(b.cell(it[0], it[1]), cross, whyClue, ci, -1, -1, 1)
	case kEither:
		for j := 0; j < b.k; j++ {
			if j != it[1].I && j != it[2].I && s.mark(b.cell(it[0], el{it[1].G, j}), cross, whyClue, ci, -1, -1, 1) {
				return true
			}
		}
	case kPair:
		if tier < 2 {
			return false
		}
		if it[2].G != it[3].G && s.mark(b.cell(it[2], it[3]), cross, whyClue, ci, -1, -1, 2) {
			return true
		}
		for x := 0; x < b.k; x++ {
			if x == it[0].I || x == it[1].I {
				continue
			}
			if s.mark(b.cell(el{0, x}, it[2]), cross, whyClue, ci, -1, -1, 2) ||
				s.mark(b.cell(el{0, x}, it[3]), cross, whyClue, ci, -1, -1, 2) {
				return true
			}
		}
	default:
		if it[0].G != it[1].G {
			return s.mark(b.cell(it[0], it[1]), cross, whyClue, ci, -1, -1, 1)
		}
	}
	return false
}

// lineStep: a line with one tick has its other cells crossed; a line with one open cell and no tick gets it.
func (s *solver) lineStep() bool {
	for li := range s.b.lines {
		ticks, opens, last := 0, 0, -1
		for _, c := range s.b.lines[li].cells {
			switch s.st[c] {
			case tick:
				ticks++
			case open:
				opens++
				last = c
			}
		}
		if ticks == 1 && opens > 0 {
			s.set(last, cross, whyTaken, -1, li, -1, 1, ifStep{})
			return true
		}
		if ticks == 0 && opens == 1 {
			s.set(last, tick, whyLeft, -1, li, -1, 1, ifStep{})
			return true
		}
	}
	return false
}

// carry: X ticked with Z, and Z ticked (crossed) with Y, so X is ticked (crossed) with Y.
func (s *solver) carry() bool {
	b := s.b
	for c := 0; c < b.ncell; c++ {
		if s.st[c] != tick {
			continue
		}
		p, q := b.ends(c)
		for _, xz := range [2][2]el{{p, q}, {q, p}} {
			x, z := xz[0], xz[1]
			for h := 0; h < b.n; h++ {
				if h == x.G || h == z.G {
					continue
				}
				for j := 0; j < b.k; j++ {
					y := el{h, j}
					zy, xy := b.cell(z, y), b.cell(x, y)
					if s.st[zy] == tick && s.st[xy] == open {
						s.set(xy, tick, whyCarryTick, -1, c, zy, 1, ifStep{})
						return true
					}
					if s.st[zy] == cross && s.st[xy] == open {
						s.set(xy, cross, whyCarryCross, -1, c, zy, 1, ifStep{})
						return true
					}
				}
			}
		}
	}
	return false
}

// bounds: an order place of X (or Y) that no place left for the other fits is crossed.
func (s *solver) bounds(ci int, c clue, tier int) bool {
	b := s.b
	x, y := c.It[0], c.It[1]
	cx, cy := s.cand(x), s.cand(y)
	for _, side := range [2]bool{false, true} {
		e, mine, theirs := x, cx, cy
		if side {
			e, mine, theirs = y, cy, cx
		}
		for p := 0; p < b.k; p++ {
			if mine&(1<<p) == 0 {
				continue
			}
			fits := false
			for q := 0; q < b.k && !fits; q++ {
				if theirs&(1<<q) != 0 && q != p {
					if side {
						fits = relates(c, b.val(q), b.val(p))
					} else {
						fits = relates(c, b.val(p), b.val(q))
					}
				}
			}
			if !fits && s.mark(b.cell(e, el{b.order, p}), cross, whyBounds, ci, -1, -1, tier) {
				return true
			}
		}
	}
	return false
}

// eitherStep: "either Y1 or Y2" with Y1 crossed gives Y2; an "of two" sentence with one way crossed gives the other.
func (s *solver) eitherStep(ci int, c clue) bool {
	b, it := s.b, c.It
	if c.Kind == kEither {
		a, o := b.cell(it[0], it[1]), b.cell(it[0], it[2])
		if s.st[a] == cross && s.mark(o, tick, whyEither, ci, -1, -1, 1) {
			return true
		}
		return s.st[o] == cross && s.mark(a, tick, whyEither, ci, -1, -1, 1)
	}
	ways := [2][2]int{{b.cell(it[0], it[2]), b.cell(it[1], it[3])}, {b.cell(it[0], it[3]), b.cell(it[1], it[2])}}
	for w := range ways {
		gone, other := ways[w], ways[1-w]
		if s.st[gone[0]] != cross && s.st[gone[1]] != cross {
			continue
		}
		if s.mark(other[0], tick, whyEither, ci, -1, -1, 2) || s.mark(other[1], tick, whyEither, ci, -1, -1, 2) {
			return true
		}
	}
	return false
}

// via: no item of a third group goes with both X and Y, so X and Y do not go together.
func (s *solver) via() bool {
	b := s.b
	for c := 0; c < b.ncell; c++ {
		if s.st[c] != open {
			continue
		}
		x, y := b.ends(c)
		for f := 0; f < b.n; f++ {
			if f == x.G || f == y.G {
				continue
			}
			none := true
			for z := 0; z < b.k && none; z++ {
				e := el{f, z}
				none = s.at(x, e) == cross || s.at(e, y) == cross
			}
			if none {
				s.set(c, cross, whyVia, -1, f, -1, 2, ifStep{})
				return true
			}
		}
	}
	return false
}

func (s *solver) tier1() bool {
	for ci, c := range s.b.clues {
		if s.direct(ci, c, 1) {
			return true
		}
	}
	if s.lineStep() || s.carry() {
		return true
	}
	for ci, c := range s.b.clues {
		switch c.Kind {
		case kLess, kMore:
			if s.bounds(ci, c, 1) {
				return true
			}
		case kEither:
			if s.eitherStep(ci, c) {
				return true
			}
		}
	}
	return false
}

func (s *solver) tier2() bool {
	for ci, c := range s.b.clues {
		switch c.Kind {
		case kPair:
			if s.direct(ci, c, 2) || s.eitherStep(ci, c) {
				return true
			}
		case kExact, kNext:
			if s.bounds(ci, c, 2) {
				return true
			}
		}
	}
	return s.via()
}

// can: the sentence may still hold with the marks.
func (s *solver) can(c clue) bool {
	b, it := s.b, c.It
	switch c.Kind {
	case kIs:
		return s.at(it[0], it[1]) != cross
	case kNot:
		return s.at(it[0], it[1]) != tick
	case kEither:
		t := s.tickIn(it[0], it[1].G)
		return (s.at(it[0], it[1]) != cross || s.at(it[0], it[2]) != cross) && (t < 0 || t == it[1].I || t == it[2].I)
	case kPair:
		if it[2].G != it[3].G && s.at(it[2], it[3]) == tick {
			return false
		}
		for x := 0; x < b.k; x++ {
			if x != it[0].I && x != it[1].I && (s.at(el{0, x}, it[2]) == tick || s.at(el{0, x}, it[3]) == tick) {
				return false
			}
		}
		one := s.at(it[0], it[2]) != cross && s.at(it[1], it[3]) != cross
		two := s.at(it[0], it[3]) != cross && s.at(it[1], it[2]) != cross
		return one || two
	}
	if it[0].G != it[1].G && s.at(it[0], it[1]) == tick {
		return false
	}
	cx, cy := s.cand(it[0]), s.cand(it[1])
	for p := 0; p < b.k; p++ {
		for q := 0; q < b.k; q++ {
			if p != q && cx&(1<<p) != 0 && cy&(1<<q) != 0 && relates(c, b.val(p), b.val(q)) {
				return true
			}
		}
	}
	return false
}

// broken: a sentence can no longer hold, or the one-each rule breaks: a line with two ticks or with neither a
// tick nor an open cell, or two ticks that join across a cross.
func (s *solver) broken() bool {
	b := s.b
	for li := range b.lines {
		ticks, opens := 0, 0
		for _, c := range b.lines[li].cells {
			switch s.st[c] {
			case tick:
				ticks++
			case open:
				opens++
			}
		}
		if ticks > 1 {
			s.cl = clash{clashTwo, li}
			return true
		}
		if ticks == 0 && opens == 0 {
			s.cl = clash{clashEmpty, li}
			return true
		}
	}
	if c := s.carryClash(); c >= 0 {
		s.cl = clash{clashCarry, c}
		return true
	}
	for ci, c := range b.clues {
		if !s.can(c) {
			s.cl = clash{clashClue, ci}
			return true
		}
	}
	return false
}

// carryClash: a cross between two items that both are ticked with a third, or -1.
func (s *solver) carryClash() int {
	b := s.b
	for c := 0; c < b.ncell; c++ {
		if s.st[c] != tick {
			continue
		}
		x, z := b.ends(c)
		for h := 0; h < b.n; h++ {
			if h == x.G || h == z.G {
				continue
			}
			for j := 0; j < b.k; j++ {
				y := el{h, j}
				if s.at(z, y) == tick && s.at(x, y) == cross {
					return b.cell(x, y)
				}
				if s.at(x, y) == tick && s.at(z, y) == cross {
					return b.cell(z, y)
				}
			}
		}
	}
	return -1
}

// try is the what-if "cell i takes mark m": its clash within limit more marks, or false.
func (s *solver) try(i int, m int8, limit int) (ifStep, bool) {
	c := s.clone()
	c.put(i, m)
	c.limit = limit
	if c.settle(2) {
		return ifStep{}, false
	}
	f := ifStep{i: i, depth: c.marked, first: -1, try: m, c: c.cl}
	if c.marked > 0 {
		f.first, f.fm = c.first, c.fm
	}
	return f, true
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
		for _, try := range [2]int8{tick, cross} {
			if f, ok := s.try(i, try, s.depth); ok {
				s.next = i
				s.ifs++
				if try == tick {
					s.set(i, cross, whyIfTick, -1, -1, -1, 3, f)
				} else {
					s.set(i, tick, whyIfCross, -1, -1, -1, 3, f)
				}
				return true
			}
		}
	}
	return false
}

// settle takes steps up to maxTier until none is left, or until it marked more than limit cells; false when the
// marks break a rule on the way.
func (s *solver) settle(maxTier int) bool {
	for {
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

// solve: the one answer (tick or cross per cell), with the steps and the highest tier used; ok false when the
// tiers up to maxTier do not finish it, or it breaks a rule.
func solve(b *board, maxTier int) (sol []int8, steps []step, tier int, ok bool) {
	s := newSolver(b, make([]int8, b.ncell))
	if !s.settle(maxTier) || !s.full() {
		return nil, nil, 0, false
	}
	return s.st, s.steps, s.tier, true
}

// tierOf: the lowest tier that solves the puzzle, 0 for none.
func tierOf(b *board) int {
	for t := 1; t <= 3; t++ {
		if _, _, _, ok := solve(b, t); ok {
			return t
		}
	}
	return 0
}
