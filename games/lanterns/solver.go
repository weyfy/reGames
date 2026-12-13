package lanterns

// The solver: it marks white cells "lantern" or "no lantern" with named steps, the way a person does, in three
// tiers.
//
//   - Tier 1, single steps, each about one cell and what it sees: a cell a lantern lights gets no lantern (whyLit);
//     the free sides of a number that has all its lanterns get none (whyFull); a number that needs a lantern on
//     each of its free sides gets them (whyNeed); a dark cell that only one cell can still light gets its lantern
//     there (whyOnly).
//   - Tier 2, one look ahead: a lantern here would leave a dark cell with no cell that can light it (whyDark), or
//     would light the free sides a number needs, so that it can no longer get its lanterns (whyStarve).
//   - Tier 3, what-if: a lantern (or none) in a cell, followed by tiers 1 and 2 on a copy, breaks a rule, so the
//     cell takes the other mark (whyIfLamp, whyIfDot). As in the number squares (numsquare.MaxIfs, MaxDepth), a
//     what-if counts only when its rule breaks within MaxDepth more marks, and a puzzle may need at most MaxIfs.
//
// The level of a puzzle is the lowest tier that solves it.

import (
	"strconv"

	"gamespaper/games/numsquare"
)

// The grid: a white cell, a black cell with a number 0 to 4, or a black cell without one.
const (
	white int8 = -1
	plain int8 = 5
)

// The marks of a white cell, the solver's and the player's: open, a lantern, or a dot (no lantern).
const (
	open int8 = 0
	lamp int8 = 1
	dot  int8 = 2
)

const (
	whyLit = iota
	whyFull
	whyNeed
	whyOnly
	whyDark
	whyStarve
	whyIfLamp
	whyIfDot
	whyCount
)

// The rules a what-if can break.
const (
	clashSee   = iota // the lanterns at and other light each other
	clashOver         // the number at has too many lanterns
	clashUnder        // the number at can no longer get its lanterns
	clashDark         // the cell at can no longer be lit
)

type clash struct{ kind, at, other int }

// ifStep is one what-if: cell i marked try, and after depth more marks the clash showed.
type ifStep struct {
	i, depth int
	try      int8
	c        clash
}

type step struct {
	I    int
	M    int8 // lamp or dot
	Why  int
	At   int // the cell the reason names: the lantern, the number or the dark cell
	Tier int
	If   ifStep // for whyIfLamp and whyIfDot: the what-if
}

// set is a set of cells; the largest board has 81.
type set [2]uint64

func (s set) has(i int) bool { return s[i>>6]>>(i&63)&1 == 1 }
func (s *set) add(i int)     { s[i>>6] |= 1 << (i & 63) }

// board is what a grid gives the solver: per white cell the white cells it sees, per cell the cells beside it.
type board struct {
	n      int
	grid   []int8
	sight  [][]int // the white cells in a white cell's row and column up to a black cell or the edge
	sees   []set   // the same as a set
	sides  [][]int // the cells beside a cell, any colour
	whites []int
	nums   []int // the black cells with a number
}

func newBoard(n int, grid []int8) *board {
	b := &board{n: n, grid: grid, sight: make([][]int, n*n), sees: make([]set, n*n), sides: make([][]int, n*n)}
	for i, g := range grid {
		r, c := i/n, i%n
		for _, d := range [4][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
			rr, cc := r+d[0], c+d[1]
			if rr >= 0 && rr < n && cc >= 0 && cc < n {
				b.sides[i] = append(b.sides[i], rr*n+cc)
			}
		}
		switch {
		case g == white:
			b.whites = append(b.whites, i)
		case g != plain:
			b.nums = append(b.nums, i)
			continue
		default:
			continue
		}
		for _, d := range [4][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
			for rr, cc := r+d[0], c+d[1]; rr >= 0 && rr < n && cc >= 0 && cc < n && grid[rr*n+cc] == white; rr, cc = rr+d[0], cc+d[1] {
				b.sight[i] = append(b.sight[i], rr*n+cc)
				b.sees[i].add(rr*n + cc)
			}
		}
	}
	return b
}

type solver struct {
	b     *board
	st    []int8
	steps []step
	tier  int
	log   bool
	next  int // where the next what-if starts (round-robin)
	ifs   int // the what-ifs so far
	clash clash
	// maxIfs: the what-ifs a run may use; depth: how many more marks a what-if's clash may take (MaxDepth; a
	// hint goes deeper only where nothing within it is left); limit, marked: a what-if's bound and its marks.
	maxIfs, depth, limit, marked int
}

const noLimit = 1 << 30

func newSolver(b *board, st []int8) *solver {
	return &solver{b: b, st: append([]int8(nil), st...), log: true, maxIfs: numsquare.MaxIfs, depth: numsquare.MaxDepth,
		limit: noLimit}
}

func (s *solver) clone() *solver {
	return &solver{b: s.b, st: append([]int8(nil), s.st...), limit: noLimit}
}

func (s *solver) set(i int, m int8, why, at, tier int) {
	s.setIf(i, m, why, at, tier, ifStep{})
}

func (s *solver) setIf(i int, m int8, why, at, tier int, f ifStep) {
	s.st[i] = m
	s.tier = max(s.tier, tier)
	s.marked++
	if s.log {
		s.steps = append(s.steps, step{I: i, M: m, Why: why, At: at, Tier: tier, If: f})
	}
}

// light: per cell, the lantern that lights it (itself for a lantern), or -1.
func (s *solver) light() []int {
	by := make([]int, len(s.st))
	for i := range by {
		by[i] = -1
	}
	for _, i := range s.b.whites {
		if s.st[i] == lamp {
			by[i] = i
			for _, j := range s.b.sight[i] {
				by[j] = i
			}
		}
	}
	return by
}

// lighters: the open cells that could still light cell x: x itself and the cells it sees, open and unlit.
func (s *solver) lighters(x int, by []int) []int {
	var out []int
	if s.st[x] == open && by[x] < 0 {
		out = append(out, x)
	}
	for _, j := range s.b.sight[x] {
		if s.st[j] == open && by[j] < 0 {
			out = append(out, j)
		}
	}
	return out
}

// around: a number's lanterns and its free sides (open and unlit).
func (s *solver) around(c int, by []int) (lamps int, free []int) {
	for _, j := range s.b.sides[c] {
		if s.b.grid[j] != white {
			continue
		}
		switch {
		case s.st[j] == lamp:
			lamps++
		case s.st[j] == open && by[j] < 0:
			free = append(free, j)
		}
	}
	return lamps, free
}

// tier1 takes one single step.
func (s *solver) tier1() bool {
	b := s.b
	by := s.light()
	for _, i := range b.whites {
		if s.st[i] == open && by[i] >= 0 {
			s.set(i, dot, whyLit, by[i], 1)
			return true
		}
	}
	for _, c := range b.nums {
		lamps, free := s.around(c, by)
		k := int(b.grid[c])
		switch {
		case len(free) == 0:
		case lamps == k:
			s.set(free[0], dot, whyFull, c, 1)
			return true
		case lamps+len(free) == k:
			s.set(free[0], lamp, whyNeed, c, 1)
			return true
		}
	}
	for _, x := range b.whites {
		if by[x] >= 0 {
			continue
		}
		if l := s.lighters(x, by); len(l) == 1 {
			s.set(l[0], lamp, whyOnly, x, 1)
			return true
		}
	}
	return false
}

// tier2 takes one step that looks one lantern ahead.
func (s *solver) tier2() bool {
	b := s.b
	by := s.light()
	// whyDark: a lantern at p lights every cell that could still light the dark cell x, and not x itself.
	for _, x := range b.whites {
		if by[x] >= 0 {
			continue
		}
		l := s.lighters(x, by)
		if len(l) == 0 {
			continue
		}
		for _, p := range b.sight[l[0]] {
			if s.st[p] != open || by[p] >= 0 || p == x || b.sees[x].has(p) {
				continue
			}
			all := true
			for _, q := range l {
				all = all && b.sees[p].has(q)
			}
			if all {
				s.set(p, dot, whyDark, x, 2)
				return true
			}
		}
	}
	// whyStarve: a lantern at p, not beside the number, lights so many of its free sides that too few are left.
	for _, c := range b.nums {
		lamps, free := s.around(c, by)
		need := int(b.grid[c]) - lamps
		if need <= 0 {
			continue
		}
		for _, f := range free {
			for _, p := range b.sight[f] {
				if s.st[p] != open || by[p] >= 0 || isSide(b, c, p) {
					continue
				}
				left := 0
				for _, q := range free {
					if !b.sees[p].has(q) {
						left++
					}
				}
				if left < need {
					s.set(p, dot, whyStarve, c, 2)
					return true
				}
			}
		}
	}
	return false
}

func isSide(b *board, c, p int) bool {
	for _, j := range b.sides[c] {
		if j == p {
			return true
		}
	}
	return false
}

// broken: the marks break a rule: two lanterns light each other, a number has too many lanterns or can no longer
// get them, or a cell can no longer be lit.
func (s *solver) broken() bool {
	b := s.b
	by := s.light()
	for _, i := range b.whites {
		if s.st[i] != lamp {
			continue
		}
		for _, j := range b.sight[i] {
			if s.st[j] == lamp {
				s.clash = clash{clashSee, i, j}
				return true
			}
		}
	}
	for _, c := range b.nums {
		lamps, free := s.around(c, by)
		k := int(b.grid[c])
		if lamps > k {
			s.clash = clash{clashOver, c, c}
			return true
		}
		if lamps+len(free) < k {
			s.clash = clash{clashUnder, c, c}
			return true
		}
	}
	for _, x := range b.whites {
		if by[x] < 0 && len(s.lighters(x, by)) == 0 {
			s.clash = clash{clashDark, x, x}
			return true
		}
	}
	return false
}

// says: a clash in words, as the end of a what-if.
func (c clash) says(b *board) string {
	n := b.n
	switch c.kind {
	case clashSee:
		return "the lanterns in " + numsquare.Where(n, c.at) + " and " + numsquare.Where(n, c.other) + " would light each other"
	case clashOver:
		return "the " + strconv.Itoa(int(b.grid[c.at])) + " in " + numsquare.Where(n, c.at) + " would have too many lanterns"
	case clashUnder:
		return "the " + strconv.Itoa(int(b.grid[c.at])) + " in " + numsquare.Where(n, c.at) + " could no longer get its lanterns"
	}
	return "the cell in " + numsquare.Where(n, c.at) + " could no longer be lit"
}

// reason: the hint's sentence for a step; for a what-if, the tried mark and where its rule breaks. One cell has
// only one other mark to try, so a hint never needs to say that several were tried.
func reason(b *board, st step) string {
	n := b.n
	at := numsquare.Where(n, st.At)
	num := ""
	if st.At >= 0 && b.grid[st.At] != white {
		num = strconv.Itoa(int(b.grid[st.At]))
	}
	switch st.Why {
	case whyLit:
		return "The lantern in " + at + " lights this cell, so no lantern goes here."
	case whyFull:
		return "The " + num + " in " + at + " has all its lanterns, so no lantern goes here."
	case whyNeed:
		return "The " + num + " in " + at + " needs a lantern on each free side, so a lantern goes here."
	case whyOnly:
		if st.At == st.I {
			return "No other cell can still light this one, so a lantern goes here."
		}
		return "Only this cell can still light the cell in " + at + ", so a lantern goes here."
	case whyDark:
		return "A lantern here would leave the cell in " + at + " with no way to be lit. So no lantern goes here."
	case whyStarve:
		return "A lantern here would leave the " + num + " in " + at + " too few free sides. So no lantern goes here."
	}
	f, tried, so := st.If, "If this cell held a lantern", "So no lantern goes here."
	if st.Why == whyIfDot {
		tried, so = "If this cell had no lantern", "So a lantern goes here."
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
	c := s.clone()
	c.st[i] = m
	c.limit = limit
	if c.settle(2) {
		return ifStep{}, false
	}
	return ifStep{i: i, depth: c.marked, try: m, c: c.clash}, true
}

// tier3 takes one what-if step: the first, from where the last one left off, whose rule breaks within MaxDepth
// more marks; at most maxIfs in a run.
func (s *solver) tier3() bool {
	if s.ifs >= s.maxIfs {
		return false
	}
	w := s.b.whites
	for k := range w {
		i := w[(s.next+k)%len(w)]
		if s.st[i] != open {
			continue
		}
		for _, try := range []int8{lamp, dot} {
			if f, ok := s.try(i, try, s.depth); ok {
				s.next = (s.next + k) % len(w)
				s.ifs++
				if try == lamp {
					s.setIf(i, dot, whyIfLamp, i, 3, f)
				} else {
					s.setIf(i, lamp, whyIfDot, i, 3, f)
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
	for _, i := range s.b.whites {
		if s.st[i] == open {
			return false
		}
	}
	return true
}

// solve: the one answer (lamp or dot per white cell), with the steps and the highest tier used; ok false when
// the tiers up to maxTier do not finish it, or it breaks a rule.
func solve(b *board, maxTier int) (sol []int8, steps []step, tier int, ok bool) {
	s := newSolver(b, make([]int8, b.n*b.n))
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
