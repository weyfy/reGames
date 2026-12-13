package plusminus

// The solver: it settles pieces with named steps, the way a person does, in three tiers. A piece is open, or takes
// one of three ways: plus on its first cell (the left or top one) and minus on the other (pm), the other way round
// (mp), or empty.
//
//   - Tier 1, single steps: two of the three ways each break a rule at once, so the piece takes the third
//     (whyAtOnce). The rules: two equal signs never touch at a side; a row or column never gets more signs than its
//     number, and keeps room for the signs it still needs (each open piece can give it one plus and one minus).
//   - Tier 2, one line: of all the ways a row's or a column's open pieces can still meet its numbers, with no two
//     equal signs touching, every one gives a piece the same way (whyLine); when there is none, the marks break a
//     rule (clashLine).
//   - Tier 3, what-if: each of two ways, followed by tiers 1 and 2 on a copy, breaks a rule, so the piece takes
//     the third (whyIf). As in the number squares (numsquare.MaxIfs, MaxDepth), a what-if counts only when each
//     rule breaks within MaxDepth more marks, and a puzzle may need it on at most MaxIfs pieces.
//
// The level of a puzzle is the lowest tier that solves it.

import (
	"strconv"
	"strings"

	"gamespaper/games/numsquare"
)

// hidden: a line number left out; 0 and up are numbers.
const hidden int8 = -1

// The ways of a piece, the solver's and the player's marks: open, plus on the first cell, minus on the first
// cell, or empty (a cross).
const (
	open  int8 = 0
	pm    int8 = 1
	mp    int8 = 2
	empty int8 = 3
)

// The signs of a cell.
const (
	plus  = 0
	minus = 1
	blank = 2
)

const (
	whyAtOnce = iota
	whyLine
	whyIf
	whyCount
)

// The rules a way can break: a line with too many signs, a line that can no longer get them, two equal signs
// side by side, a line whose open pieces have no way left to meet its numbers (found by tier 2).
const (
	clashOver = iota
	clashUnder
	clashTouch
	clashLine
)

// clash: the rule, the line and sign (over, under) or the two cells (touch).
type clash struct{ kind, line, sign, a, b int }

// trial is one way tried on a piece: after depth more marks the clash showed (0: at once).
type trial struct {
	way   int8
	depth int
	c     clash
}

type step struct {
	P     int  // the piece
	M     int8 // its way
	Why   int
	Line  int      // for whyLine: the line
	Tried [2]trial // for whyAtOnce and whyIf: the two other ways, in the order pm, mp, empty
	Tier  int
}

// board: the pieces, the lines and the numbers.
type board struct {
	w, h    int
	pieces  [][2]int // the two cells of each piece, the first left of or above the second
	pieceOf []int
	counts  []int8  // per line and sign (line*2 + sign): the number, or hidden; lines are the rows, then the columns
	lines   [][]int // the cells of each line
	touch   [][]int // per line: the pieces with a cell in it
	sides   [][]int // per cell: the cells beside it, of other pieces
}

func newBoard(w, h int, pieces [][2]int, counts []int8) *board {
	b := &board{w: w, h: h, pieces: pieces, pieceOf: make([]int, w*h), counts: counts,
		lines: make([][]int, h+w), touch: make([][]int, h+w), sides: make([][]int, w*h)}
	for p, pc := range pieces {
		b.pieceOf[pc[0]], b.pieceOf[pc[1]] = p, p
	}
	for i := range w * h {
		r, c := i/w, i%w
		b.lines[r] = append(b.lines[r], i)
		b.lines[h+c] = append(b.lines[h+c], i)
		for _, j := range []int{i - w, i - 1, i + 1, i + w} {
			if j < 0 || j >= w*h || (j == i-1 || j == i+1) && j/w != r || b.pieceOf[j] == b.pieceOf[i] {
				continue
			}
			b.sides[i] = append(b.sides[i], j)
		}
	}
	for l, cells := range b.lines {
		for _, i := range cells {
			if p := b.pieceOf[i]; len(b.touch[l]) == 0 || b.touch[l][len(b.touch[l])-1] != p {
				if !contains(b.touch[l], p) {
					b.touch[l] = append(b.touch[l], p)
				}
			}
		}
	}
	return b
}

func contains(xs []int, x int) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

// across: the piece lies along a row.
func (b *board) across(p int) bool { return b.pieces[p][1] == b.pieces[p][0]+1 }

// signOf: the sign a way gives cell i of its piece.
func (b *board) signOf(i int, way int8) int {
	first := b.pieces[b.pieceOf[i]][0] == i
	switch {
	case way == pm && first || way == mp && !first:
		return plus
	case way == pm || way == mp:
		return minus
	}
	return blank
}

type solver struct {
	b     *board
	st    []int8 // per piece
	steps []step
	tier  int
	log   bool
	next  int // where the next what-if starts (round-robin)
	ifs   int // the what-ifs so far
	clash clash
	dead  bool // tier 2 found a line with no way left (clash says which)
	// maxIfs: the pieces a run may settle by what-ifs; depth: how many more marks a what-if's clash may take
	// (MaxDepth; a hint goes deeper only where nothing within it is left); limit, marked: a what-if's bound and its
	// marks.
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

func (s *solver) set(p int, m int8, st step) {
	s.st[p] = m
	s.tier = max(s.tier, st.Tier)
	s.marked++
	if s.log {
		st.P, st.M = p, m
		s.steps = append(s.steps, st)
	}
}

// sign: the sign cell i holds now.
func (s *solver) sign(i int) int {
	return s.b.signOf(i, s.st[s.b.pieceOf[i]])
}

// tally: the signs of a line, and its open pieces (each can still give it one plus and one minus).
func (s *solver) tally(l int) (have [2]int, room int) {
	for _, i := range s.b.lines[l] {
		if g := s.sign(i); g != blank {
			have[g]++
		}
	}
	for _, p := range s.b.touch[l] {
		if s.st[p] == open {
			room++
		}
	}
	return have, room
}

// lineClash: the rule line l breaks, if any.
func (s *solver) lineClash(l int) (clash, bool) {
	have, room := s.tally(l)
	for g := range 2 {
		k := int(s.b.counts[2*l+g])
		switch {
		case k < 0:
		case have[g] > k:
			return clash{kind: clashOver, line: l, sign: g}, true
		case have[g]+room < k:
			return clash{kind: clashUnder, line: l, sign: g}, true
		}
	}
	return clash{}, false
}

// touchClash: two equal signs side by side at cell i, if any.
func (s *solver) touchClash(i int) (clash, bool) {
	g := s.sign(i)
	if g == blank {
		return clash{}, false
	}
	for _, j := range s.b.sides[i] {
		if s.sign(j) == g {
			return clash{kind: clashTouch, sign: g, a: min(i, j), b: max(i, j)}, true
		}
	}
	return clash{}, false
}

// broken: a line has too many signs or can no longer get them, or two equal signs touch.
func (s *solver) broken() bool {
	if s.dead {
		return true
	}
	for l := range s.b.lines {
		if c, ok := s.lineClash(l); ok {
			s.clash = c
			return true
		}
	}
	for i := range s.b.sides {
		if c, ok := s.touchClash(i); ok {
			s.clash = c
			return true
		}
	}
	return false
}

// clashAt: the rule that piece p's way breaks at once, on a board that broke none before: its cells' lines and
// sides are all it can change.
func (s *solver) clashAt(p int) (clash, bool) {
	b := s.b
	pc := b.pieces[p]
	for _, i := range pc {
		if c, ok := s.lineClash(i / b.w); ok {
			return c, true
		}
		if c, ok := s.lineClash(b.h + i%b.w); ok {
			return c, true
		}
	}
	// The lines that lost an open piece are the lines above; the touches are p's own.
	for _, i := range pc {
		if c, ok := s.touchClash(i); ok {
			return c, true
		}
	}
	return clash{}, false
}

var ways = [3]int8{pm, mp, empty}

// tier1 takes one single step.
func (s *solver) tier1() bool {
	for p, m := range s.st {
		if m != open {
			continue
		}
		var out [3]bool
		var tried [3]trial
		n := 0
		for k, w := range ways {
			s.st[p] = w
			if c, ok := s.clashAt(p); ok {
				out[k], tried[k] = true, trial{way: w, c: c}
				n++
			}
		}
		s.st[p] = open
		if n != 2 {
			continue
		}
		st := step{Why: whyAtOnce, Line: -1, Tier: 1}
		var way int8
		j := 0
		for k, w := range ways {
			if out[k] {
				st.Tried[j] = tried[k]
				j++
			} else {
				way = w
			}
		}
		s.set(p, way, st)
		return true
	}
	return false
}

// lineWays: the ways each open piece of line l takes in the fillings that meet the line's numbers with no two equal
// signs touching (bit k for ways[k]); false when no filling does. The board's other lines do not count.
func (s *solver) lineWays(l int) ([]int, []int, bool) {
	b := s.b
	var ps []int
	for _, p := range b.touch[l] {
		if s.st[p] == open {
			ps = append(ps, p)
		}
	}
	seen := make([]int, len(ps))
	have, _ := s.tally(l)
	k := [2]int{int(b.counts[2*l]), int(b.counts[2*l+1])}
	inLine := func(i int) bool {
		if l < b.h {
			return i/b.w == l
		}
		return i%b.w == l-b.h
	}
	any := false
	var rec func(x int, have [2]int) bool // true: stop, every piece has two ways or more
	rec = func(x int, have [2]int) bool {
		for g := range 2 {
			if k[g] >= 0 && (have[g] > k[g] || have[g]+len(ps)-x < k[g]) {
				return false
			}
		}
		if x == len(ps) {
			any = true
			for y, p := range ps {
				for j, w := range ways {
					if s.st[p] == w {
						seen[y] |= 1 << j
					}
				}
			}
			for _, m := range seen {
				if m&(m-1) == 0 {
					return false
				}
			}
			return true
		}
		p := ps[x]
		for _, w := range ways {
			s.st[p] = w
			ok := true
			next := have
			for _, i := range b.pieces[p] {
				if _, bad := s.touchClash(i); bad {
					ok = false
				}
				if g := s.sign(i); g != blank && inLine(i) {
					next[g]++
				}
			}
			if ok && rec(x+1, next) {
				s.st[p] = open
				return true
			}
		}
		s.st[p] = open
		return false
	}
	rec(0, have)
	return ps, seen, any
}

// tier2 takes one step from one line.
func (s *solver) tier2() bool {
	b := s.b
	for l := range b.lines {
		if b.counts[2*l] < 0 && b.counts[2*l+1] < 0 {
			continue
		}
		ps, seen, ok := s.lineWays(l)
		if !ok {
			s.clash, s.dead = clash{kind: clashLine, line: l}, true
			return true // broken() says so next
		}
		for y, m := range seen {
			if m != 0 && m&(m-1) == 0 {
				for j, w := range ways {
					if m == 1<<j {
						s.set(ps[y], w, step{Why: whyLine, Line: l, Tier: 2})
						return true
					}
				}
			}
		}
	}
	return false
}

// try is the what-if "piece p takes way w": its clash within limit more marks, or false.
func (s *solver) try(p int, w int8, limit int) (trial, bool) {
	c := s.clone()
	c.st[p] = w
	c.limit = limit
	if c.settle(2) {
		return trial{}, false
	}
	return trial{way: w, depth: c.marked, c: c.clash}, true
}

// tier3 takes one what-if step: the first piece, from where the last one left off, whose two ways each break a
// rule within the depth; at most maxIfs in a run.
func (s *solver) tier3() bool {
	if s.ifs >= s.maxIfs {
		return false
	}
	all := len(s.st)
	for k := range all {
		p := (s.next + k) % all
		if s.st[p] != open {
			continue
		}
		var tried [3]trial
		var out [3]bool
		n := 0
		for j, w := range ways {
			if t, ok := s.try(p, w, s.depth); ok {
				tried[j], out[j] = t, true
				n++
			}
		}
		if n != 2 {
			continue
		}
		st := step{Why: whyIf, Line: -1, Tier: 3}
		var way int8
		x := 0
		for j, w := range ways {
			if out[j] {
				st.Tried[x] = tried[j]
				x++
			} else {
				way = w
			}
		}
		s.next = p
		s.ifs++
		s.set(p, way, st)
		return true
	}
	return false
}

// settle takes steps up to maxTier until none is left, or until it marked more than limit pieces; false when the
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

// solve: the one answer (a way per piece), with the steps and the highest tier used; ok false when the tiers up
// to maxTier do not finish it, or it breaks a rule.
func solve(b *board, maxTier int) (sol []int8, steps []step, tier int, ok bool) {
	s := newSolver(b, make([]int8, len(b.pieces)))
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

// The words of the reasons.

var signWords = [2][2]string{{"plus", "pluses"}, {"minus", "minuses"}}

func (b *board) lineName(l int) string {
	if l < b.h {
		return "row " + strconv.Itoa(l+1)
	}
	return "column " + strconv.Itoa(l-b.h+1)
}

// wayName: a way of piece p, as in "plus on the left", "empty".
func (b *board) wayName(p int, w int8) string {
	first, second := "on top", "below"
	if b.across(p) {
		first, second = "on the left", "on the right"
	}
	switch w {
	case pm:
		return "plus " + first
	case mp:
		return "plus " + second
	}
	return "empty"
}

// says: a clash in words, as the end of a what-if.
func (c clash) says(b *board) string {
	switch c.kind {
	case clashOver:
		return b.lineName(c.line) + " would have too many " + signWords[c.sign][1]
	case clashUnder:
		return b.lineName(c.line) + " could no longer get its " + signWords[c.sign][1]
	case clashLine:
		return b.lineName(c.line) + " could no longer fit its numbers"
	}
	lo, hi := min(c.a, c.b), max(c.a, c.b)
	row, col := strconv.Itoa(lo/b.w+1), strconv.Itoa(lo%b.w+1)
	if hi == lo+1 {
		return "two " + signWords[c.sign][1] + " would touch in row " + row + ", columns " + col + " and " + strconv.Itoa(hi%b.w+1)
	}
	return "two " + signWords[c.sign][1] + " would touch in column " + col + ", rows " + row + " and " + strconv.Itoa(hi/b.w+1)
}

// after: how soon a what-if's rule breaks; nothing when it breaks at once.
func after(depth int) string {
	switch depth {
	case 0:
		return ""
	case 1:
		return "after 1 more mark "
	}
	return "after " + strconv.Itoa(depth) + " more marks "
}

// tryWords: the start of a what-if, "With plus on the left", "If this piece stayed empty".
func (b *board) tryWords(p int, w int8) string {
	if w == empty {
		return "If this piece stayed empty"
	}
	return "With " + b.wayName(p, w)
}

// countWords: "2 pluses and 1 minus", the line's numbers that are shown.
func (b *board) countWords(l int) string {
	var parts []string
	for g := range 2 {
		if k := b.counts[2*l+g]; k >= 0 {
			word := signWords[g][1]
			if k == 1 {
				word = signWords[g][0]
			}
			parts = append(parts, strconv.Itoa(int(k))+" "+word)
		}
	}
	if len(parts) == 2 {
		return parts[0] + " and " + parts[1]
	}
	return parts[0]
}

// reason: the hint's short sentences for a step, about "this piece": a what-if says one sentence for each way
// tried and one for what follows.
func reason(b *board, st step) string {
	so := "So this piece takes " + b.wayName(st.P, st.M) + "."
	if st.M == empty {
		so = "So this piece stays empty."
	}
	switch st.Why {
	case whyLine:
		gives := "gives this piece " + b.wayName(st.P, st.M)
		if st.M == empty {
			gives = "leaves this piece empty"
		}
		name := b.lineName(st.Line)
		return strings.ToUpper(name[:1]) + name[1:] + " wants " + b.countWords(st.Line) + ". Every way left to fill it " + gives + "."
	}
	t0, t1 := st.Tried[0], st.Tried[1]
	return b.tryWords(st.P, t0.way) + ", " + after(t0.depth) + t0.c.says(b) + ". " +
		b.tryWords(st.P, t1.way) + ", " + after(t1.depth) + t1.c.says(b) + ". " + so
}
