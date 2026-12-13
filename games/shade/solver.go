package shade

// The solver: it marks cells black or white with named steps, the way a person does, in three tiers.
//
//   - Tier 1, single steps, each about one cell and its row and column: a cell that touches a black cell stays
//     white (whyTouch); a cell whose number stays white elsewhere in its row or column goes black (whySame); a
//     cell whose number has no other copy left that could stay white in its row and column stays white, since a
//     black cell hides a number shown elsewhere (whyAlone); a cell between two equal numbers stays white
//     (whyBetween); a third copy of a number that stands twice side by side in its line goes black (whyPair).
//   - Tier 2, the white cells stay in one piece: a cell whose black would cut the cells not black apart stays white
//     (whyCut).
//   - Tier 3, what-if: black (or white) in a cell, followed by tiers 1 and 2 on a copy, breaks a rule, so the
//     cell takes the other colour (whyIfBlack, whyIfWhite). As in the number squares (numsquare.MaxIfs,
//     MaxDepth), a what-if counts only when its rule breaks within MaxDepth more marks, and a puzzle may need at
//     most MaxIfs of them.
//
// The level of a puzzle is the lowest tier that solves it.

import (
	"strconv"

	"gamespaper/games/numsquare"
)

// The states of a cell: open, black or white. The player's marks use the same numbers (white: a ring).
const (
	open  int8 = 0
	black int8 = 1
	white int8 = 2
)

const (
	whyTouch = iota
	whySame
	whyAlone
	whyBetween
	whyPair
	whyCut
	whyIfBlack
	whyIfWhite
	whyCount
)

// reasons: the hint's sentence for each step.
var reasons = [whyCount]string{
	whyTouch:   "It touches a black cell, so it stays white.",
	whySame:    "The same number stays white in its row or column, so this one goes black.",
	whyAlone:   "Every other copy of its number in its row and column is black or missing, so it stays white.",
	whyBetween: "It sits between two equal numbers. Black here would keep both of them white, since black cells never touch, and then one number would show twice in the line. So it stays white.",
	whyPair:    "Two equal numbers side by side in its line keep one of them white, so this third one goes black.",
	whyCut:     "Black here would cut the white cells apart, so it stays white.",
	whyIfBlack: "Black here breaks a rule within a few marks, so it stays white.",
	whyIfWhite: "White here breaks a rule within a few marks, so it goes black.",
}

// The rules a what-if can break.
const (
	clashTouch  = iota // black cells at and other touch
	clashTwice         // the number of at and other stays white twice in a line
	clashHidden        // black at hides a number that stays white nowhere else in its row or column
	clashApart         // the white cells fall apart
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
	M    int8 // black or white
	Why  int
	Tier int
	If   ifStep // for whyIfBlack and whyIfWhite: the what-if
}

type solver struct {
	n     int
	nums  []int8
	st    []int8
	steps []step
	tier  int
	log   bool
	next  int // where the next what-if starts (round-robin)
	ifs   int // the what-ifs so far
	clash clash
	// maxIfs: the what-ifs a run may use; limit, marked: a what-if's bound and its marks so far.
	maxIfs, limit, marked int
}

const noLimit = 1 << 30

func newSolver(n int, nums, st []int8) *solver {
	return &solver{n: n, nums: nums, st: append([]int8(nil), st...), log: true, maxIfs: numsquare.MaxIfs, limit: noLimit}
}

func (s *solver) clone() *solver {
	return &solver{n: s.n, nums: s.nums, st: append([]int8(nil), s.st...), limit: noLimit}
}

func (s *solver) set(i int, m int8, why, tier int) {
	s.setIf(i, m, why, tier, ifStep{})
}

func (s *solver) setIf(i int, m int8, why, tier int, f ifStep) {
	s.st[i] = m
	s.tier = max(s.tier, tier)
	s.marked++
	if s.log {
		s.steps = append(s.steps, step{I: i, M: m, Why: why, Tier: tier, If: f})
	}
}

// peers: per size, for each cell, the other cells of its row and then of its column.
var peers [maxSize + 1][][]int

// sides: per size, for each cell, the cells beside it.
var sides [maxSize + 1][][]int

func init() {
	for _, n := range sizes {
		for i := 0; i < n*n; i++ {
			var p []int
			for k := 0; k < n; k++ {
				if r := i/n*n + k; r != i {
					p = append(p, r)
				}
			}
			for k := 0; k < n; k++ {
				if c := k*n + i%n; c != i {
					p = append(p, c)
				}
			}
			peers[n] = append(peers[n], p)
			var sd []int
			if i%n > 0 {
				sd = append(sd, i-1)
			}
			if i%n < n-1 {
				sd = append(sd, i+1)
			}
			if i >= n {
				sd = append(sd, i-n)
			}
			if i < n*n-n {
				sd = append(sd, i+n)
			}
			sides[n] = append(sides[n], sd)
		}
	}
}

// tier1 takes one single step: first the steps from the marks, then the patterns of the numbers.
func (s *solver) tier1() bool {
	return s.marks() || s.patterns()
}

// marks: a step from the marks around a cell and in its lines.
func (s *solver) marks() bool {
	n := s.n
	for i, m := range s.st {
		if m != open {
			continue
		}
		for _, j := range sides[n][i] {
			if s.st[j] == black {
				s.set(i, white, whyTouch, 1)
				return true
			}
		}
		alone := true
		for _, j := range peers[n][i] {
			if s.nums[j] != s.nums[i] {
				continue
			}
			if s.st[j] == white {
				s.set(i, black, whySame, 1)
				return true
			}
			if s.st[j] != black {
				alone = false
			}
		}
		if alone {
			s.set(i, white, whyAlone, 1)
			return true
		}
	}
	return false
}

// patterns: a step from the numbers alone: between two equal numbers, or a third copy beside a pair.
func (s *solver) patterns() bool {
	n := s.n
	for i, m := range s.st {
		if m != open {
			continue
		}
		for _, col := range []bool{false, true} {
			line := lineCells(n, i, col)
			at := i % n
			if col {
				at = i / n
			}
			if at > 0 && at < n-1 && s.nums[line[at-1]] == s.nums[line[at+1]] {
				s.set(i, white, whyBetween, 1)
				return true
			}
			for k := 0; k+1 < n; k++ {
				a, b := line[k], line[k+1]
				if a != i && b != i && s.nums[a] == s.nums[i] && s.nums[b] == s.nums[i] {
					s.set(i, black, whyPair, 1)
					return true
				}
			}
		}
	}
	return false
}

// lineCells: the cells of the row (col false) or column of cell i, in order.
func lineCells(n, i int, col bool) []int {
	out := make([]int, n)
	for k := range out {
		if col {
			out[k] = k*n + i%n
		} else {
			out[k] = i/n*n + k
		}
	}
	return out
}

// tier2 takes one step that keeps the white cells joined.
func (s *solver) tier2() bool {
	for i, m := range s.st {
		if m == open && s.cuts(i) {
			s.set(i, white, whyCut, 2)
			return true
		}
	}
	return false
}

// cuts: the cells not black, without cell i, fall apart.
func (s *solver) cuts(i int) bool {
	n := s.n
	start, total := -1, 0
	for j, m := range s.st {
		if m != black && j != i {
			total++
			if start < 0 {
				start = j
			}
		}
	}
	if start < 0 {
		return false
	}
	seen := make([]bool, n*n)
	seen[start] = true
	stack := []int{start}
	reached := 1
	for len(stack) > 0 {
		j := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, k := range sides[n][j] {
			if !seen[k] && k != i && s.st[k] != black {
				seen[k] = true
				reached++
				stack = append(stack, k)
			}
		}
	}
	return reached < total
}

// broken: the marks break a rule: two black cells touch, a number stays white twice in a line, a black cell's
// number can no longer stay white anywhere in its row or column, or the cells not black fall apart.
func (s *solver) broken() bool {
	n := s.n
	for i, m := range s.st {
		switch m {
		case black:
			for _, j := range sides[n][i] {
				if s.st[j] == black {
					s.clash = clash{clashTouch, i, j}
					return true
				}
			}
			twin := false
			for _, j := range peers[n][i] {
				if s.nums[j] == s.nums[i] && s.st[j] != black {
					twin = true
				}
			}
			if !twin {
				s.clash = clash{clashHidden, i, i}
				return true
			}
		case white:
			for _, j := range peers[n][i] {
				if s.st[j] == white && s.nums[j] == s.nums[i] {
					s.clash = clash{clashTwice, i, j}
					return true
				}
			}
		}
	}
	if s.cuts(-1) {
		s.clash = clash{clashApart, -1, -1}
		return true
	}
	return false
}

// says: a clash in words, as the end of a what-if.
func (c clash) says(n int, nums []int8) string {
	switch c.kind {
	case clashTouch:
		return "the black cells in " + numsquare.Where(n, c.at) + " and " + numsquare.Where(n, c.other) + " would touch"
	case clashTwice:
		return "the " + strconv.Itoa(int(nums[c.at])) + " in " + numsquare.Where(n, c.at) + " and the one in " +
			numsquare.Where(n, c.other) + " would both stay white in one line"
	case clashHidden:
		d := strconv.Itoa(int(nums[c.at]))
		return "the " + d + " in " + numsquare.Where(n, c.at) + " would be black with no white " + d +
			" left in its row or column"
	}
	return "the white cells would fall apart"
}

// reason: the hint's sentence for a step; for a what-if, the tried mark and where its rule breaks.
func reason(n int, nums []int8, st step) string {
	if st.Why != whyIfBlack && st.Why != whyIfWhite {
		return reasons[st.Why]
	}
	f, tried, so := st.If, "black", "So it stays white."
	if st.Why == whyIfWhite {
		tried, so = "white", "So it goes black."
	}
	after := "after " + strconv.Itoa(f.depth) + " more marks"
	switch f.depth {
	case 0:
		after = "at once"
	case 1:
		after = "after 1 more mark"
	}
	return "If this cell were " + tried + ", " + after + " " + f.c.says(n, nums) + ". " + so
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
	n2 := len(s.st)
	for k := range s.st {
		i := (s.next + k) % n2
		if s.st[i] != open {
			continue
		}
		for _, try := range []int8{black, white} {
			if f, ok := s.try(i, try, numsquare.MaxDepth); ok {
				s.next = i
				s.ifs++
				if try == black {
					s.setIf(i, white, whyIfBlack, 3, f)
				} else {
					s.setIf(i, black, whyIfWhite, 3, f)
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

// solve: the black cells of the one answer, with the steps and the highest tier used; ok false when the tiers up
// to maxTier do not finish it, or it breaks a rule.
func solve(n int, nums []int8, maxTier int) (sol []int8, steps []step, tier int, ok bool) {
	s := newSolver(n, nums, make([]int8, n*n))
	if !s.settle(maxTier) || !s.full() {
		return nil, nil, 0, false
	}
	return s.st, s.steps, s.tier, true
}

// tierOf: the lowest tier that solves the puzzle, 0 for none.
func tierOf(n int, nums []int8) int {
	for t := 1; t <= 3; t++ {
		if _, _, _, ok := solve(n, nums, t); ok {
			return t
		}
	}
	return 0
}
