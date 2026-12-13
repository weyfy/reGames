package numsquare

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"gamespaper/kit"
)

// noClues: a plain number square with given numbers, no other clue.
type noClues struct{}

func (noClues) Single([]int8, []uint16)     {}
func (noClues) Narrow([]uint16) (bool, int) { return false, Fine }
func (noClues) Explain(int) string          { return "" }
func (noClues) Holds([]int8) bool           { return true }

// plain makes a square of n with givens that single steps solve: numbers go while they still do.
func plain(seed uint64, n int) (givens, sol []int8) {
	rnd := kit.Rand(seed, 5)
	sol = Square(rnd, n)
	givens = slices.Clone(sol)
	for _, i := range rnd.Perm(n * n) {
		v := givens[i]
		givens[i] = 0
		if !Solves(n, noClues{}, givens, 1) {
			givens[i] = v
		}
	}
	return givens, sol
}

func newBoard(t *testing.T, seed uint64, n int) *Board {
	t.Helper()
	givens, sol := plain(seed, n)
	b := &Board{}
	b.Start(n, "easy", "", givens, sol, noClues{}, Words{Clue: "nothing else"})
	return b
}

func do(t *testing.T, b *Board, a string) {
	t.Helper()
	if err := b.Act(json.RawMessage(a)); err != nil {
		t.Fatalf("%s: %v", a, err)
	}
}

func refuse(t *testing.T, b *Board, a string) {
	t.Helper()
	before, _ := json.Marshal(b)
	if err := b.Act(json.RawMessage(a)); err == nil {
		t.Fatalf("%s was taken", a)
	}
	if after, _ := json.Marshal(b); string(after) != string(before) {
		t.Fatalf("%s was refused but changed the board", a)
	}
}

// firstEmpty: the first cell that is not given.
func firstEmpty(b *Board) int {
	for i, g := range b.Givens {
		if g == 0 {
			return i
		}
	}
	return -1
}

// TestSquares: the maker's squares are squares, and differ.
func TestSquares(t *testing.T) {
	seen := map[string]bool{}
	for seed := uint64(0); seed < 200; seed++ {
		for _, n := range []int{4, 5, 6, 7, 8, 10} {
			sq := Square(kit.Rand(seed, uint64(n)), n)
			if !IsSquare(sq, n) {
				t.Fatalf("size %d seed %d: not a square: %v", n, seed, sq)
			}
			seen[Join(sq)] = true
		}
	}
	if len(seen) < 1150 {
		t.Fatalf("only %d different squares of 1200", len(seen))
	}
}

// TestSearchCounts: the plain search finds both answers of a square with four open cells in a rectangle, and
// one when a number closes it; the solver fills neither the first (it never guesses) and fills the second.
func TestSearchCounts(t *testing.T) {
	n := 4
	sq := []int8{1, 2, 3, 4, 3, 4, 1, 2, 2, 1, 4, 3, 4, 3, 2, 1}
	open := slices.Clone(sq)
	// Rows 0 and 2 hold 1 2 and 2 1 in columns 0 and 1: swapping them gives a second square.
	open[0], open[1], open[8], open[9] = 0, 0, 0, 0
	if c, _ := Search(n, open, nil, func([]int8) bool { return true }, 5); c != 2 {
		t.Fatalf("an open rectangle: %d answers, want 2", c)
	}
	if Solves(n, noClues{}, open, 3) {
		t.Fatal("the solver filled a board with two answers")
	}
	open[0] = 1
	if c, first := Search(n, open, nil, func([]int8) bool { return true }, 5); c != 1 || !slices.Equal(first, sq) {
		t.Fatalf("closed: %d answers, %v", c, first)
	}
	sol, steps, tier, ok := Solve(n, noClues{}, open, 3)
	if !ok || !slices.Equal(sol, sq) || len(steps) != 3 || tier != 1 {
		t.Fatalf("solve: %v %v steps %d tier %d", ok, sol, len(steps), tier)
	}
	if c, _ := Search(n, sq, nil, func([]int8) bool { return false }, 5); c != 0 {
		t.Fatal("a board the rules refuse counted")
	}
	// SearchFit counts the same: every 4 by 4 square from an empty board (576), and the two above.
	any := func([]int8, int, int8) bool { return true }
	yes := func([]int8) bool { return true }
	if c, _ := SearchFit(n, make([]int8, 16), any, yes, 1000); c != 576 {
		t.Fatalf("SearchFit: %d squares of 4, want 576", c)
	}
	open[0] = 0
	if c, _ := SearchFit(n, open, any, yes, 5); c != 2 {
		t.Fatalf("SearchFit, an open rectangle: %d answers", c)
	}
	// A fits that refuses 2 in cell 0 leaves one.
	no2 := func(_ []int8, i int, v int8) bool { return i != 0 || v != 2 }
	if c, first := SearchFit(n, open, no2, yes, 5); c != 1 || !slices.Equal(first, sq) {
		t.Fatalf("SearchFit with a rule: %d answers", c)
	}
}

// TestEntry: a number, a second number, erase, notes, and the notes a number clears; undo restores the cell.
func TestEntry(t *testing.T) {
	b := newBoard(t, 1, 5)
	n := b.Size
	i := firstEmpty(b)
	right := b.Answer()[i]
	wrong := right%int8(n) + 1
	do(t, b, fmt.Sprintf(`{"note":{"I":%d,"N":%d}}`, i, right))
	do(t, b, fmt.Sprintf(`{"note":{"I":%d,"N":%d}}`, i, wrong))
	if b.Notes[i] != 1<<right|1<<wrong {
		t.Fatalf("notes %b", b.Notes[i])
	}
	do(t, b, fmt.Sprintf(`{"note":{"I":%d,"N":%d}}`, i, wrong))
	if b.Notes[i] != 1<<right {
		t.Fatalf("a second note press: notes %b", b.Notes[i])
	}
	// A note of the number in the same row goes when the number is set.
	j := -1
	for k := 0; k < n; k++ {
		if c := i/n*n + k; c != i && b.Givens[c] == 0 {
			j = c
		}
	}
	if j >= 0 {
		do(t, b, fmt.Sprintf(`{"note":{"I":%d,"N":%d}}`, j, right))
	}
	do(t, b, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, i, wrong))
	if b.Cells[i] != wrong || b.Notes[i] != 0 || b.Mistakes != 1 {
		t.Fatalf("a wrong number: cell %d notes %b mistakes %d", b.Cells[i], b.Notes[i], b.Mistakes)
	}
	refuse(t, b, fmt.Sprintf(`{"note":{"I":%d,"N":1}}`, i))
	refuse(t, b, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, i, wrong))
	do(t, b, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, i, right))
	if b.Mistakes != 1 {
		t.Fatalf("the right number counts no mistake: %d", b.Mistakes)
	}
	if j >= 0 && b.Notes[j]&(1<<right) != 0 {
		t.Fatal("the row's note of the number stays")
	}
	do(t, b, `{"undo":true}`)
	do(t, b, `{"undo":true}`)
	if b.Cells[i] != 0 || b.Notes[i] != 1<<right {
		t.Fatalf("two undos: cell %d notes %b", b.Cells[i], b.Notes[i])
	}
	do(t, b, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, i, right))
	do(t, b, fmt.Sprintf(`{"set":{"I":%d,"N":0}}`, i))
	if b.Cells[i] != 0 {
		t.Fatal("erase")
	}
}

// TestRefused: a given cell, a cell or number off the board, a note on a number, an unknown action, undo of
// nothing, a solved board.
func TestRefused(t *testing.T) {
	b := newBoard(t, 2, 4)
	refuse(t, b, `{"undo":true}`)
	g := slices.IndexFunc(b.Givens, func(v int8) bool { return v != 0 })
	refuse(t, b, fmt.Sprintf(`{"set":{"I":%d,"N":1}}`, g))
	refuse(t, b, fmt.Sprintf(`{"note":{"I":%d,"N":1}}`, g))
	i := firstEmpty(b)
	refuse(t, b, fmt.Sprintf(`{"set":{"I":%d,"N":5}}`, i))
	refuse(t, b, fmt.Sprintf(`{"set":{"I":%d,"N":-1}}`, i))
	refuse(t, b, fmt.Sprintf(`{"note":{"I":%d,"N":0}}`, i))
	refuse(t, b, `{"set":{"I":16,"N":1}}`)
	refuse(t, b, `{"set":{"I":-1,"N":1}}`)
	refuse(t, b, `{"set":{"I":0}`)
	refuse(t, b, `{"jump":1}`)
	refuse(t, b, `{}`)
	for k, v := range b.Answer() {
		if b.Givens[k] == 0 {
			do(t, b, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, k, v))
		}
	}
	if !b.Solved() || b.View(nil, "").Status != "Solved." {
		t.Fatal("the answer is on the board, not solved")
	}
	refuse(t, b, fmt.Sprintf(`{"set":{"I":%d,"N":0}}`, i))
	refuse(t, b, `{"hint":true}`)
	do(t, b, `{"undo":true}`)
	if b.Solved() {
		t.Fatal("undo of the last number: still solved")
	}
}

// TestViewMarks: a number twice in a line is a clash at once; a wrong number shows in off at once and in wrong
// only after Check, until the next change; the clue's breaks show as clashes with their sentence.
func TestViewMarks(t *testing.T) {
	b := newBoard(t, 3, 5)
	n := b.Size
	i := firstEmpty(b)
	// A number that its row already holds.
	var twice int8
	for k := 0; k < n; k++ {
		if v := b.Givens[i/n*n+k]; v != 0 {
			twice = v
		}
	}
	if twice == 0 {
		t.Skip("the row holds no given")
	}
	do(t, b, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, i, twice))
	v := b.View(nil, "")
	if !slices.Contains(v.Clash, i) || v.Status != "A number repeats in a line." || !slices.Equal(v.Off, []int{i}) || len(v.Wrong) != 0 {
		t.Fatalf("a repeat: %+v", v)
	}
	do(t, b, `{"check":true}`)
	if v = b.View(nil, ""); !slices.Equal(v.Wrong, []int{i}) {
		t.Fatalf("after check: wrong %v", v.Wrong)
	}
	do(t, b, fmt.Sprintf(`{"set":{"I":%d,"N":0}}`, i))
	if v = b.View(nil, ""); len(v.Wrong)+len(v.Off)+len(v.Clash) != 0 || v.Checked {
		t.Fatalf("after erase: %+v", v)
	}
	if v = b.View([]int{i}, "A clue is not met."); !slices.Equal(v.Clash, []int{}) || v.Status != "A clue is not met." {
		t.Fatalf("a break on an empty cell: clash %v status %q", v.Clash, v.Status)
	}
	do(t, b, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, i, b.Answer()[i]))
	if v = b.View([]int{i}, "A clue is not met."); !slices.Equal(v.Clash, []int{i}) || v.Status != "A clue is not met." {
		t.Fatalf("a break: clash %v status %q", v.Clash, v.Status)
	}
	if v.Record != "5easy" || v.Mistakes != 1 {
		t.Fatalf("record %q mistakes %d", v.Record, v.Mistakes)
	}
}

// TestHints: a wrong number goes first; then each hint fills a cell with the answer's number and one sentence;
// hints alone end the puzzle, and each counts as a mistake.
func TestHints(t *testing.T) {
	b := newBoard(t, 4, 6)
	i := firstEmpty(b)
	wrong := b.Answer()[i]%6 + 1
	do(t, b, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, i, wrong))
	do(t, b, `{"hint":true}`)
	v := b.View(nil, "")
	if v.Hint != i || b.Cells[i] != 0 || !strings.Contains(v.Why, "does not fit") {
		t.Fatalf("first hint: cell %d why %q", v.Hint, v.Why)
	}
	for k := 0; !b.Solved(); k++ {
		if k > 36 {
			t.Fatal("no end")
		}
		do(t, b, `{"hint":true}`)
		v := b.View(nil, "")
		if v.Hint < 0 || b.Cells[v.Hint] != b.Answer()[v.Hint] || strings.Count(v.Why, ".") != 1 {
			t.Fatalf("hint %d: cell %d why %q", k, v.Hint, v.Why)
		}
	}
	v = b.View(nil, "")
	if v.Mistakes != 1+b.Hints || b.hint == 0 {
		t.Fatalf("mistakes %d hints %d", v.Mistakes, b.Hints)
	}
	do(t, b, `{"undo":true}`)
	if v = b.View(nil, ""); v.Hint != -1 || v.Why != "" {
		t.Fatal("the hint mark stays after a move")
	}
}

// TestCountersStopAtTheBound: hints and mistakes stop at MaxCount, so the own save loads.
func TestCountersStopAtTheBound(t *testing.T) {
	b := newBoard(t, 5, 4)
	b.Hints, b.Mistakes = MaxCount, MaxCount
	i := firstEmpty(b)
	do(t, b, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, i, b.Answer()[i]%4+1))
	do(t, b, `{"hint":true}`)
	if b.Hints != MaxCount || b.Mistakes != MaxCount || b.View(nil, "").Mistakes != MaxCount {
		t.Fatalf("hints %d mistakes %d", b.Hints, b.Mistakes)
	}
	raw, _ := json.Marshal(b)
	c := &Board{}
	if err := kit.Decode(raw, c); err != nil {
		t.Fatal(err)
	}
	if err := c.Load([]int{4}, noClues{}, Words{}); err != nil {
		t.Fatal(err)
	}
}

// TestUndoBound: the undo list keeps the last MaxUndo steps.
func TestUndoBound(t *testing.T) {
	b := newBoard(t, 6, 4)
	i := firstEmpty(b)
	for k := 0; k < MaxUndo+10; k++ {
		do(t, b, fmt.Sprintf(`{"note":{"I":%d,"N":1}}`, i))
	}
	if len(b.Undo) != MaxUndo {
		t.Fatalf("undo %d", len(b.Undo))
	}
}

// TestPairs: two cells of a line that may hold only the same two numbers take them; the line's other cells lose
// them, the other lines keep theirs.
func TestPairs(t *testing.T) {
	n := 4
	s := NewSolver(n, noClues{}, make([]int8, n*n))
	s.cand[0], s.cand[1], s.cand[2], s.cand[3] = 1<<1|1<<2, 1<<1|1<<2, 1<<1|1<<2|1<<3, Full(n)
	s.cand[4] = 1<<1 | 1<<2
	if !s.pairs() {
		t.Fatal("pairs saw nothing")
	}
	if s.cand[2] != 1<<3 || s.cand[3] != 1<<3|1<<4 || s.cand[0] != 1<<1|1<<2 {
		t.Fatalf("row 1 after pairs: %b %b %b %b", s.cand[0], s.cand[1], s.cand[2], s.cand[3])
	}
	// Column 1 holds the pair in cells 0 and 4: cells 8 and 12 lose 1 and 2.
	if s.cand[8] != 1<<3|1<<4 || s.cand[12] != 1<<3|1<<4 || s.cand[5] != Full(n) {
		t.Fatalf("column 1 after pairs: %b %b, cell 5 %b", s.cand[8], s.cand[12], s.cand[5])
	}
}

// TestClashWords: each clash says where a rule breaks, rows and columns counted from 1.
func TestClashWords(t *testing.T) {
	for c, want := range map[Clash]string{
		{Kind: ClashCell, At: 5}:       "the cell in row 2, column 2 would have no number left",
		{Kind: ClashLine, At: 2, V: 3}: "row 3 would have no place left for a 3",
		{Kind: ClashLine, At: 5, V: 4}: "column 2 would have no place left for a 4",
		{Kind: ClashClue, At: -1}:      "the full square would break a rule",
	} {
		if got := c.Says(4, noClues{}); got != want {
			t.Errorf("%+v: %q", c, got)
		}
	}
}

// TestWhatIfSentence: after one tried number the hint says which number is out and which is left; after more than
// one it says that each other number fails and names the soonest, and never "only one is left" after one number
// alone (review AD, H1).
func TestWhatIfSentence(t *testing.T) {
	b := newBoard(t, 1, 4)
	last := If{I: 0, V: 4, Depth: 0, Clash: Clash{Kind: ClashCell, At: 5}}
	for ifs, want := range map[int]string{
		1: "If this cell held 4, at once the cell in row 2, column 2 would have no number left. So it is not 4, and only 3 is left for it.",
		2: "Each other number that still fits this cell fails when tried. The soonest: if this cell held 4, at once the cell in row 2, column 2 would have no number left. So only 3 is left for it.",
		3: "Each other number that still fits this cell fails when tried. The soonest: if this cell held 4, at once the cell in row 2, column 2 would have no number left. So only 3 is left for it.",
	} {
		if got := b.Reason(Step{I: 0, V: 3, Why: WhyIf, Tier: 3, Ifs: ifs, Last: last, Tried: ifs}); got != want {
			t.Errorf("%d tried: %q", ifs, got)
		}
	}
	// A solver's run: the what-ifs before this one may lie at other cells.
	want := "Several numbers were tried first. The last: if this cell held 4, at once the cell in row 2, column 2 would have no number left. So only 3 is left for it."
	if got := b.Reason(Step{I: 0, V: 3, Why: WhyIf, Tier: 3, Ifs: 3, Last: last}); got != want {
		t.Errorf("a run's third what-if: %q", got)
	}
}

// TestWhatIfLimits: the answer's number never clashes; any other does without a bound, and within a bound only
// when its clash shows within it; a run uses at most maxIfs what-ifs.
func TestWhatIfLimits(t *testing.T) {
	n := 4
	for seed := uint64(1); seed <= 20; seed++ {
		givens, sol := plain(seed, n)
		s := NewSolver(n, noClues{}, givens)
		for i, g := range givens {
			if g != 0 {
				continue
			}
			for x := int8(1); int(x) <= n; x++ {
				_, free := s.try(i, x, noLimit)
				f, ok := s.try(i, x, 2)
				if free != (x != sol[i]) || ok && (!free || f.I != i || f.V != x || f.Depth > 2) {
					t.Fatalf("seed %d: %d at %d: %+v %v %v (answer %d)", seed, x, i, f, ok, free, sol[i])
				}
			}
		}
		s.maxIfs = 0
		if s.tier3() {
			t.Fatal("a what-if past maxIfs")
		}
	}
}

// TestEraseNotes: Erase on an empty cell with notes clears them (H1 of review AA); on an empty cell without
// notes it is refused; Undo brings the notes back.
func TestEraseNotes(t *testing.T) {
	b := newBoard(t, 1, 4)
	i := firstEmpty(b)
	do(t, b, fmt.Sprintf(`{"note":{"I":%d,"N":2}}`, i))
	do(t, b, fmt.Sprintf(`{"set":{"I":%d,"N":0}}`, i))
	if b.Notes[i] != 0 {
		t.Fatalf("notes left: %b", b.Notes[i])
	}
	refuse(t, b, fmt.Sprintf(`{"set":{"I":%d,"N":0}}`, i))
	do(t, b, `{"undo":true}`)
	if b.Notes[i] != 1<<2 {
		t.Fatalf("undo: %b", b.Notes[i])
	}
}
