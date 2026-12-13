// Package numsquare holds what Cages, Skyline and Greater than share: a square of n by n cells in which each row and
// each column holds the numbers 1 to n once. It is not a game and has no line in games.list.
//
// It keeps the solver frame (this file), the player's board with numbers, notes, undo, check and hints
// (board.go), and the puzzle of the day. Each game brings its clues: a cage, the numbers at the edge, the signs.
//
// The solver uses named steps only, in three tiers, and never guesses:
//
//   - Tier 1, single steps, from the numbers on the board alone: a cell where only one number fits ("only
//     number"), and a row or column where a number fits only one cell ("only place"). What fits a cell is what
//     its row and column do not hold yet and what the game's clues at that cell allow (Clues.Single).
//   - Tier 2, notes: the solver keeps the numbers each cell may still hold, and narrows them by the clues as a
//     whole (Clues.Narrow) and by pairs (two cells of a line that may hold only the same two numbers). A cell
//     with one note left, or a number with one place left in a line, is placed.
//   - Tier 3, what if: a number in one cell, then tiers 1 and 2 only, until a rule breaks; then the cell does not
//     hold that number. One cell at a time, one step deep. A person can follow it only when it is short: a
//     what-if counts when its clash shows within MaxDepth more numbers, and a puzzle may need at most MaxIfs of
//     them (a what-if that removes no note does not count). A puzzle that needs more is no puzzle of any level.
//
// Every step only states what holds in every answer. So a puzzle the solver fills completely has exactly one
// answer, and logic alone finds it. The level of a puzzle is the highest tier it needs.
package numsquare

import (
	"math/bits"
	"strconv"
)

// MaxIfs: the most what-ifs a Strong puzzle needs; MaxDepth: the most numbers a what-if places after the tried
// one before its clash shows. Measured in TestStrongIsFair and the G18b report: the generators make Strong
// puzzles within these at every size they offer Strong.
const (
	MaxIfs   = 6
	MaxDepth = 6
)

// noLimit: a what-if or a run without a bound.
const noLimit = 1 << 30

// Clues are a game's own rules on top of the number square.
type Clues interface {
	// Single narrows m, the numbers each empty cell may hold after its row and column, by the clues, from the
	// numbers on the board alone (0 is an empty cell). It must not look at notes: tier 1 is what a person sees on
	// the board. A filled cell's mask is its own number; Single leaves it.
	Single(board []int8, m []uint16)
	// Narrow narrows the notes of every cell by the clues (tier 2): changed when a note went; broken is Fine, or
	// when a clue can no longer be met a code of the game's own that Explain turns into words.
	Narrow(cand []uint16) (changed bool, broken int)
	// Holds: a full board meets every clue.
	Holds(board []int8) bool
	// Explain says what breaks for a code of Narrow, as the end of a what-if: "the cage whose label is in row 2,
	// column 3 could not make its result".
	Explain(code int) string
}

// Fine: Narrow found no broken clue.
const Fine = -1

// Clash kinds: what breaks at the end of a what-if.
const (
	ClashCell = iota // cell At has no number left
	ClashLine        // line At (rows 0 to n-1, then the columns) has no place left for V
	ClashClue        // the clue of code At can no longer be met (Clues.Explain); At -1 when the full board breaks one
)

// Clash is where a rule breaks.
type Clash struct {
	Kind, At int
	V        int8
}

// If is one what-if: cell I held V, and after Depth more numbers the Clash showed.
type If struct {
	I, Depth int
	V        int8
	Clash    Clash
}

// Why a number is placed: the reason a hint says.
const (
	WhyOnly     = iota // tier 1: only one number fits this cell
	WhyRow             // tier 1: the row needs the number, and it fits only this cell
	WhyCol             // tier 1: the column needs the number, and it fits only this cell
	WhyNotes           // tier 2: the notes leave one number here
	WhyNotesRow        // tier 2: the notes leave one place for the number in its row
	WhyNotesCol        // tier 2: the notes leave one place for the number in its column
	WhyIf              // tier 3: any other number here breaks a rule a few steps on
	WhyCount
)

// Step is one placed number: cell I holds V, for reason Why, found at Tier. Ifs: the what-ifs so far; Last the
// latest of them (for WhyIf, the one at this cell that left V). Tried: for a WhyIf step of StepAt, the numbers
// ruled out at this cell, each by its own what-if (0 in a solver's run, whose what-ifs may lie at other cells).
type Step struct {
	I, Why, Tier int
	V            int8
	Ifs          int
	Last         If
	Tried        int
}

// Solver works on one puzzle.
type Solver struct {
	n     int
	clues Clues
	board []int8
	cand  []uint16 // tier 2's notes; a filled cell has its own number only
	steps []Step
	hard  int // what-if steps that removed a note
	tier  int // the highest tier used
	log   bool
	next  int // the cell where the next what-if starts: the scan goes round, not back to the first cell
	last  If  // the latest what-if
	ifs   []If
	clash Clash
	// maxIfs: the what-ifs a run may use; shallow: each what-if is the one whose clash shows soonest, not the
	// first found (for hints: slower, the same answer); depth: how deep a what-if's clash may lie (MaxDepth; a
	// hint that finds no step within it goes deeper); limit, placed: a what-if's bound and its numbers so far.
	maxIfs, depth int
	shallow       bool
	limit, placed int
	noPairs       bool
}

// Full is the mask of the numbers 1 to n (bit k is number k).
func Full(n int) uint16 { return uint16(1)<<(n+1) - 2 }

// NewSolver starts from a board: givens and the numbers placed so far (0 is empty). It does not check them.
func NewSolver(n int, c Clues, board []int8) *Solver {
	s := &Solver{n: n, clues: c, board: append([]int8(nil), board...), cand: make([]uint16, n*n), log: true,
		maxIfs: MaxIfs, depth: MaxDepth, limit: noLimit}
	for i, v := range s.board {
		if v != 0 {
			s.cand[i] = 1 << v
		} else {
			s.cand[i] = Full(n)
		}
	}
	return s
}

func (s *Solver) clone() *Solver {
	return &Solver{n: s.n, clues: s.clues, board: append([]int8(nil), s.board...), cand: append([]uint16(nil), s.cand...),
		limit: noLimit, noPairs: s.noPairs}
}

func (s *Solver) place(i int, v int8, why, tier int) {
	n := s.n
	s.board[i] = v
	s.cand[i] = 1 << v
	r, c := i/n, i%n
	for k := 0; k < n; k++ {
		if j := r*n + k; j != i {
			s.cand[j] &^= 1 << v
		}
		if j := k*n + c; j != i {
			s.cand[j] &^= 1 << v
		}
	}
	if s.log {
		s.steps = append(s.steps, Step{I: i, V: v, Why: why, Tier: tier, Ifs: s.hard, Last: s.last})
	}
	s.tier = max(s.tier, tier)
	s.placed++
}

// Direct gives what fits each empty cell by the board alone: its row and column, and the clues at the cell
// (tier 1). A filled cell gets its own number.
func Direct(n int, c Clues, board []int8) []uint16 {
	rows, cols := make([]uint16, n), make([]uint16, n)
	for i, v := range board {
		if v != 0 {
			rows[i/n] |= 1 << v
			cols[i%n] |= 1 << v
		}
	}
	out := make([]uint16, n*n)
	for i, v := range board {
		if v != 0 {
			out[i] = 1 << v
			continue
		}
		out[i] = Full(n) &^ rows[i/n] &^ cols[i%n]
	}
	c.Single(board, out)
	return out
}

// single tries one placement of the masks m (only number, then only place); the result: placed, broken. A clash
// anywhere counts before any placement, so a what-if's clash shows as soon as the masks hold it, however many
// cells wait elsewhere with one number left.
func (s *Solver) single(m []uint16, whyOnly, whyRow, whyCol, tier int) (bool, bool) {
	n := s.n
	for i, v := range s.board {
		if v == 0 && m[i] == 0 {
			s.clash = Clash{Kind: ClashCell, At: i}
			return false, true
		}
	}
	// once: per line, numbers some empty cell may hold; twice: numbers two may hold; need: numbers not yet in it.
	ls := lines(n)
	var once, twice, need [32]uint16
	for k, line := range ls {
		var have uint16
		for _, i := range line {
			if v := s.board[i]; v != 0 {
				have |= 1 << v
			} else {
				twice[k] |= once[k] & m[i]
				once[k] |= m[i]
			}
		}
		need[k] = Full(n) &^ have
		if miss := need[k] &^ once[k]; miss != 0 {
			s.clash = Clash{Kind: ClashLine, At: k, V: int8(bits.TrailingZeros16(miss))}
			return false, true
		}
	}
	for i, v := range s.board {
		if v == 0 && bits.OnesCount16(m[i]) == 1 {
			s.place(i, int8(bits.TrailingZeros16(m[i])), whyOnly, tier)
			return true, false
		}
	}
	for k, line := range ls {
		if one := need[k] & once[k] &^ twice[k]; one != 0 {
			v := int8(bits.TrailingZeros16(one))
			for _, i := range line {
				if s.board[i] == 0 && m[i]&(1<<v) != 0 {
					why := whyRow
					if k >= n {
						why = whyCol
					}
					s.place(i, v, why, tier)
					return true, false
				}
			}
		}
	}
	return false, false
}

// lineCache: per size, the rows and then the columns, each a list of its cells.
var lineCache [17][][]int

func init() {
	for n := 1; n < len(lineCache); n++ {
		for _, col := range []bool{false, true} {
			for k := 0; k < n; k++ {
				l := make([]int, n)
				for x := range l {
					l[x] = cell(n, k, x, col)
				}
				lineCache[n] = append(lineCache[n], l)
			}
		}
	}
}

// lines: the rows, then the columns, of a square of n.
func lines(n int) [][]int { return lineCache[n] }

// cell is the x-th cell of row k, or of column k.
func cell(n, k, x int, col bool) int {
	if col {
		return x*n + k
	}
	return k*n + x
}

// tier1 places one number by single steps; broken when a cell or a line has no room.
func (s *Solver) tier1() (placed, broken bool) {
	return s.single(Direct(s.n, s.clues, s.board), WhyOnly, WhyRow, WhyCol, 1)
}

// tier2 narrows the notes until one number can be placed; broken when the notes leave no room.
func (s *Solver) tier2() (placed, broken bool) {
	d := Direct(s.n, s.clues, s.board)
	for i := range s.cand {
		s.cand[i] &= d[i]
	}
	for {
		if p, b := s.single(s.cand, WhyNotes, WhyNotesRow, WhyNotesCol, 2); p || b {
			return p, b
		}
		changed, broken := s.clues.Narrow(s.cand)
		if broken != Fine {
			s.clash = Clash{Kind: ClashClue, At: broken}
			return false, true
		}
		if !s.noPairs && s.pairs() {
			changed = true
		}
		if !changed {
			return false, false
		}
	}
}

// pairs: two empty cells of a line that may hold only the same two numbers take them both; the other cells of
// the line lose those notes.
func (s *Solver) pairs() bool {
	n, changed := s.n, false
	for _, col := range []bool{false, true} {
		for k := 0; k < n; k++ {
			for x := 0; x < n; x++ {
				a := cell(n, k, x, col)
				if s.board[a] != 0 || bits.OnesCount16(s.cand[a]) != 2 {
					continue
				}
				for y := x + 1; y < n; y++ {
					b := cell(n, k, y, col)
					if s.board[b] != 0 || s.cand[b] != s.cand[a] {
						continue
					}
					for z := 0; z < n; z++ {
						if j := cell(n, k, z, col); z != x && z != y && s.board[j] == 0 && s.cand[j]&s.cand[a] != 0 {
							s.cand[j] &^= s.cand[a]
							changed = true
						}
					}
				}
			}
		}
	}
	return changed
}

// settle runs tiers 1 and 2 to their end, or until it placed more than limit numbers; true when a rule broke.
func (s *Solver) settle(maxTier int) bool {
	for {
		p, b := s.tier1()
		if s.placed > s.limit {
			return false // a clash past the bound does not count
		}
		if b {
			return true
		}
		if p {
			continue
		}
		if maxTier < 2 {
			return false
		}
		if p, b = s.tier2(); b {
			return true
		}
		if !p {
			if s.full() && !s.clues.Holds(s.board) {
				s.clash = Clash{Kind: ClashClue, At: -1}
				return true
			}
			return false
		}
		if s.placed > s.limit {
			return false
		}
	}
}

func (s *Solver) full() bool {
	for _, v := range s.board {
		if v == 0 {
			return false
		}
	}
	return true
}

// try is the what-if "cell i holds v": its clash within limit more numbers, or false.
func (s *Solver) try(i int, v int8, limit int) (If, bool) {
	t := s.clone()
	t.place(i, v, 0, 0)
	t.placed, t.limit = 0, limit
	if !t.settle(2) {
		return If{}, false
	}
	return If{I: i, V: v, Depth: t.placed, Clash: t.clash}, true
}

// tier3 removes one note by a what-if on the notes of each empty cell in turn, from where the last one left off
// (or, shallow, the what-if whose clash shows soonest); true when a note went. Only what-ifs whose clash shows
// within MaxDepth more numbers count, and a run uses at most maxIfs; so the order in which the cells are tried
// counts, and every caller grades with the same order.
func (s *Solver) tier3() bool {
	if s.hard >= s.maxIfs {
		return false
	}
	var got If
	found, limit := false, s.depth
scan:
	for k := range s.board {
		i := (s.next + k) % len(s.board)
		if s.board[i] != 0 {
			continue
		}
		for x := 1; x <= s.n; x++ {
			if s.cand[i]&(1<<x) == 0 {
				continue
			}
			if f, ok := s.try(i, int8(x), limit); ok {
				got, found = f, true
				if !s.shallow || f.Depth == 0 {
					break scan
				}
				limit = f.Depth - 1
			}
		}
	}
	if !found {
		return false
	}
	i := got.I
	s.cand[i] &^= 1 << got.V
	s.hard++
	s.tier = 3
	s.last = got
	if s.log {
		s.ifs = append(s.ifs, got)
	}
	if bits.OnesCount16(s.cand[i]) == 1 {
		s.place(i, int8(bits.TrailingZeros16(s.cand[i])), WhyIf, 3)
	}
	s.next = i
	return true
}

// StepAt is a step that fills cell i of the board directly, at the lowest tier that does: a single step, the
// notes narrowed without placing a number elsewhere, or what-ifs on cell i alone (each other note clashes within
// MaxDepth). For tier 3 the step's Last is the what-if with the soonest clash, and Ifs the count of them. False
// when none does.
func StepAt(n int, c Clues, board []int8, i int) (Step, bool) {
	if board[i] != 0 {
		return Step{}, false
	}
	s := NewSolver(n, c, board)
	s.log = false
	d := Direct(n, c, board)
	if st, ok := s.directAt(d, i, WhyOnly, WhyRow, WhyCol, 1); ok {
		return st, true
	}
	for k := range s.cand {
		s.cand[k] &= d[k]
	}
	for {
		changed, broken := c.Narrow(s.cand)
		if broken != Fine {
			return Step{}, false
		}
		if s.pairs() {
			changed = true
		}
		if !changed {
			break
		}
	}
	if st, ok := s.directAt(s.cand, i, WhyNotes, WhyNotesRow, WhyNotesCol, 2); ok {
		return st, true
	}
	var best If
	left, ifs := s.cand[i], 0
	for x := 1; x <= n; x++ {
		if s.cand[i]&(1<<x) == 0 {
			continue
		}
		f, ok := s.try(i, int8(x), MaxDepth)
		if !ok {
			continue
		}
		left &^= 1 << x
		if ifs == 0 || f.Depth < best.Depth {
			best = f
		}
		ifs++
	}
	if bits.OnesCount16(left) != 1 {
		return Step{}, false
	}
	return Step{I: i, V: int8(bits.TrailingZeros16(left)), Why: WhyIf, Tier: 3, Ifs: ifs, Last: best, Tried: ifs}, true
}

// directAt: masks m leave one number in cell i, or cell i as the one place of a number its row or column needs.
func (s *Solver) directAt(m []uint16, i, whyOnly, whyRow, whyCol, tier int) (Step, bool) {
	n := s.n
	if bits.OnesCount16(m[i]) == 1 {
		return Step{I: i, V: int8(bits.TrailingZeros16(m[i])), Why: whyOnly, Tier: tier}, true
	}
	for _, col := range []bool{false, true} {
		k := i / n
		if col {
			k = i % n
		}
		var have, other uint16
		for x := 0; x < n; x++ {
			j := cell(n, k, x, col)
			if v := s.board[j]; v != 0 {
				have |= 1 << v
			} else if j != i {
				other |= m[j]
			}
		}
		if one := m[i] &^ have &^ other; one != 0 && bits.OnesCount16(one) == 1 {
			why := whyRow
			if col {
				why = whyCol
			}
			return Step{I: i, V: int8(bits.TrailingZeros16(one)), Why: why, Tier: tier}, true
		}
	}
	return Step{}, false
}

// Where names cell i as a person reads it: "row 2, column 3", counted from the top and from the left.
func Where(n, i int) string {
	return "row " + strconv.Itoa(i/n+1) + ", column " + strconv.Itoa(i%n+1)
}

// Says is a clash in words, as the end of a what-if: "the cell in row 4, column 1 would have no number left".
func (c Clash) Says(n int, cl Clues) string {
	switch c.Kind {
	case ClashCell:
		return "the cell in " + Where(n, c.At) + " would have no number left"
	case ClashLine:
		v := strconv.Itoa(int(c.V))
		if c.At < n {
			return "row " + strconv.Itoa(c.At+1) + " would have no place left for a " + v
		}
		return "column " + strconv.Itoa(c.At-n+1) + " would have no place left for a " + v
	}
	if c.At < 0 {
		return "the full square would break a rule"
	}
	return cl.Explain(c.At)
}

// Run solves with the tiers up to maxTier; true when every cell is filled and the board meets every clue.
func (s *Solver) Run(maxTier int) bool {
	for {
		if s.settle(maxTier) {
			return false
		}
		if s.full() {
			return s.clues.Holds(s.board)
		}
		if maxTier < 3 || !s.tier3() {
			return false
		}
	}
}

// Board is the solver's board now; Steps its placements in order; Hard the what-if steps (Ifs: each of them, in a
// logged run); Tier the highest tier.
func (s *Solver) Board() []int8 { return s.board }
func (s *Solver) Steps() []Step { return s.steps }
func (s *Solver) Hard() int     { return s.hard }
func (s *Solver) Ifs() []If     { return s.ifs }
func (s *Solver) Tier() int     { return s.tier }

// NoPairs turns the pairs step off, for the tests that show a game needs it.
func (s *Solver) NoPairs() { s.noPairs = true }

// Solve solves a puzzle from its givens with every tier: the answer, the steps, the highest tier, and ok.
func Solve(n int, c Clues, givens []int8, maxTier int) (sol []int8, steps []Step, tier int, ok bool) {
	s := NewSolver(n, c, givens)
	ok = s.Run(maxTier)
	return s.board, s.steps, s.tier, ok
}

// Tier is the lowest tier that solves the puzzle, or 0 when even tier 3 does not.
func Tier(n int, c Clues, givens []int8) int {
	for t := 1; t <= 3; t++ {
		s := NewSolver(n, c, givens)
		s.log = false
		if s.Run(t) {
			return t
		}
	}
	return 0
}

// Solves: tier maxTier fills the puzzle.
func Solves(n int, c Clues, givens []int8, maxTier int) bool {
	s := NewSolver(n, c, givens)
	s.log = false
	return s.Run(maxTier)
}
