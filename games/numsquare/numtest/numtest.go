// Package numtest holds checks that the tests of Cages, Skyline and Greater than share. The app does not use it.
//
// Its checks are written apart from the solver, the plain way, so that a slip in the solver shows: the notes of
// tier 2 by trying every filling of a clue, the what-ifs against the game's own count of answers.
package numtest

import (
	"encoding/json"
	"fmt"
	"math/bits"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"gamespaper/games/numsquare"
)

// Game is a number square game as the app drives it.
type Game interface {
	Act(raw json.RawMessage) error
}

func act(t *testing.T, g Game, a string) {
	t.Helper()
	if err := g.Act(json.RawMessage(a)); err != nil {
		t.Fatalf("%s: %v", a, err)
	}
}

// Buttons drives the real game with the very messages the page (shell/NumberSquare.qml) sends, each button
// once: a number, a note, Erase on a number, Erase on notes, Undo, Check, and Hint with a selected cell, with
// none and with a wrong number on the board. b is the game's board; c its clues; the puzzle is a fresh one.
func Buttons(t *testing.T, g Game, b *numsquare.Board, c numsquare.Clues) {
	t.Helper()
	n, sol := b.Size, b.Answer()
	view := func() numsquare.View { return b.View(nil, "") }
	i := slices.IndexFunc(b.Givens, func(v int8) bool { return v == 0 })
	other := sol[i]%int8(n) + 1 // a number that is not the answer
	// Notes: the key with Notes on, twice, then Erase clears them (the page sends N 0 to the empty cell).
	act(t, g, fmt.Sprintf(`{"note":{"I":%d,"N":%d}}`, i, other))
	act(t, g, fmt.Sprintf(`{"note":{"I":%d,"N":%d}}`, i, sol[i]))
	if b.Notes[i] != 1<<other|1<<sol[i] {
		t.Fatalf("notes: %b", b.Notes[i])
	}
	act(t, g, fmt.Sprintf(`{"set":{"I":%d,"N":0}}`, i))
	if b.Notes[i] != 0 || b.Cells[i] != 0 {
		t.Fatalf("Erase on notes left notes %b, number %d", b.Notes[i], b.Cells[i])
	}
	if err := g.Act(json.RawMessage(fmt.Sprintf(`{"set":{"I":%d,"N":0}}`, i))); err == nil {
		t.Fatal("Erase on an empty cell without notes is taken")
	}
	// A number, then Erase on it (the page sends N 0, also for a tap on the same key), then Undo.
	act(t, g, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, i, sol[i]))
	if b.Cells[i] != sol[i] || b.Notes[i] != 0 {
		t.Fatalf("a number: %d, notes %b", b.Cells[i], b.Notes[i])
	}
	act(t, g, fmt.Sprintf(`{"set":{"I":%d,"N":0}}`, i))
	if b.Cells[i] != 0 {
		t.Fatalf("Erase on a number left %d", b.Cells[i])
	}
	act(t, g, `{"undo":true}`)
	if b.Cells[i] != sol[i] {
		t.Fatalf("Undo of the erase: %d", b.Cells[i])
	}
	// Check marks a wrong number.
	j := slices.IndexFunc(b.Givens, func(v int8) bool { return v == 0 })
	for k := range b.Cells {
		if b.Givens[k] == 0 && k != i {
			j = k
			break
		}
	}
	act(t, g, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, j, sol[j]%int8(n)+1))
	act(t, g, `{"check":true}`)
	if v := view(); !v.Checked || !slices.Contains(v.Wrong, j) {
		t.Fatalf("Check: %v %v", v.Checked, v.Wrong)
	}
	// Hint with another cell selected: the wrong number goes first.
	act(t, g, fmt.Sprintf(`{"hint":true,"at":%d}`, i))
	if v := view(); v.Hint != j || b.Cells[j] != 0 {
		t.Fatalf("Hint with a wrong number: cell %d, number %d", v.Hint, b.Cells[j])
	}
	// Hint at a selected empty cell that a step fills: the hint speaks of it.
	right := b.Values()
	at := -1
	for k := len(right) - 1; k >= 0; k-- {
		if _, ok := numsquare.StepAt(n, c, right, k); ok && right[k] == 0 {
			at = k
			break
		}
	}
	if at < 0 {
		t.Fatal("no cell a step fills")
	}
	act(t, g, fmt.Sprintf(`{"hint":true,"at":%d}`, at))
	if v := view(); v.Hint != at || b.Cells[at] != sol[at] || v.Why == "" {
		t.Fatalf("Hint at %d: cell %d, number %d, %q", at, v.Hint, b.Cells[at], v.Why)
	}
	// Hint at a given cell, and with no cell: a cell of its own choice, with the answer's number.
	for _, a := range []string{fmt.Sprintf(`{"hint":true,"at":%d}`, slices.IndexFunc(b.Givens, func(v int8) bool { return v != 0 })),
		`{"hint":true,"at":-1}`, `{"hint":true}`} {
		act(t, g, a)
		if v := view(); v.Hint < 0 || b.Cells[v.Hint] != sol[v.Hint] || v.Why == "" {
			t.Fatalf("%s: cell %d, %q", a, v.Hint, v.Why)
		}
	}
	for _, a := range []string{`{"hint":true,"at":-2}`, fmt.Sprintf(`{"hint":true,"at":%d}`, n*n)} {
		if err := g.Act(json.RawMessage(a)); err == nil {
			t.Fatalf("%s is taken", a)
		}
	}
}

// Fair: the run of a Strong puzzle that the game made stays within the limits a person can follow: at most
// MaxIfs what-ifs, each with its clash within MaxDepth more numbers, none of them tries the number of the answer,
// sol, which the game's own count found.
func Fair(t *testing.T, n int, c numsquare.Clues, givens, sol []int8) (ifs, deepest int) {
	t.Helper()
	s := numsquare.NewSolver(n, c, givens)
	if !s.Run(3) || s.Tier() != 3 || numsquare.Tier(n, c, givens) != 3 {
		t.Fatalf("not a Strong puzzle: %s", numsquare.Join(givens))
	}
	if !slices.Equal(s.Board(), sol) {
		t.Fatalf("the solver's answer is not the count's: %s", numsquare.Join(givens))
	}
	if len(s.Ifs()) == 0 || len(s.Ifs()) > numsquare.MaxIfs || len(s.Ifs()) != s.Hard() {
		t.Fatalf("%d what-ifs (%d counted): %s", len(s.Ifs()), s.Hard(), numsquare.Join(givens))
	}
	for _, f := range s.Ifs() {
		if f.Depth > numsquare.MaxDepth || f.V == sol[f.I] {
			t.Fatalf("what-if %+v against %d: %s", f, sol[f.I], numsquare.Join(givens))
		}
		deepest = max(deepest, f.Depth)
	}
	return len(s.Ifs()), deepest
}

// Region is one clue as the plain check sees it: its cells, and whether numbers in them (in the same order)
// meet it.
type Region struct {
	Cells []int
	Meets func(vals []int8) bool
}

// Notes: the notes tier 2 keeps, the plain way. Each empty cell starts with the numbers its row and column
// leave. A note goes when no filling of a region that uses it meets the clue (the region's other cells from
// their notes, no number twice in a line), when two cells of a line hold the same two notes and so take them,
// or when a cell of its line is left with that one note. Repeated until no note goes. A filled cell keeps its
// own number.
func Notes(n int, board []int8, regions []Region) []uint16 {
	cand := numsquare.Direct(n, plain{}, board)
	for changed := true; changed; {
		changed = false
		for _, r := range regions {
			if narrowRegion(n, cand, r) {
				changed = true
			}
		}
		if pairs(n, board, cand) || alone(n, board, cand) {
			changed = true
		}
	}
	return cand
}

// alone: an empty cell left with one note holds that number, so the other cells of its lines lose it. The game
// may run pairs while the notes are still wider, and pairs then take what only this closure finds at the end.
func alone(n int, board []int8, cand []uint16) bool {
	changed := false
	for i, m := range cand {
		if board[i] != 0 || bits.OnesCount16(m) != 1 {
			continue
		}
		for _, j := range append(lineOf(n, i/n, false), lineOf(n, i%n, true)...) {
			if j != i && board[j] == 0 && cand[j]&m != 0 {
				cand[j] &^= m
				changed = true
			}
		}
	}
	return changed
}

// plain: no clue at all, for Direct.
type plain struct{}

func (plain) Single([]int8, []uint16)     {}
func (plain) Narrow([]uint16) (bool, int) { return false, numsquare.Fine }
func (plain) Holds([]int8) bool           { return true }
func (plain) Explain(int) string          { return "" }

func narrowRegion(n int, cand []uint16, r Region) bool {
	vals := make([]int8, len(r.Cells))
	used := make([]uint16, len(r.Cells))
	var walk func(x int)
	walk = func(x int) {
		if x == len(r.Cells) {
			if r.Meets(vals) {
				for y, v := range vals {
					used[y] |= 1 << v
				}
			}
			return
		}
		at := r.Cells[x]
		for v := int8(1); int(v) <= n; v++ {
			if cand[at]&(1<<v) == 0 {
				continue
			}
			clash := false
			for y := range x {
				if vals[y] == v && (r.Cells[y]/n == at/n || r.Cells[y]%n == at%n) {
					clash = true
				}
			}
			if !clash {
				vals[x] = v
				walk(x + 1)
			}
		}
	}
	walk(0)
	changed := false
	for x, i := range r.Cells {
		if cand[i]&^used[x] != 0 {
			cand[i] &= used[x]
			changed = true
		}
	}
	return changed
}

func pairs(n int, board []int8, cand []uint16) bool {
	changed := false
	for k := range n {
		for _, line := range [][]int{lineOf(n, k, false), lineOf(n, k, true)} {
			for _, a := range line {
				for _, b := range line {
					if a >= b || board[a] != 0 || board[b] != 0 || cand[a] != cand[b] || bits.OnesCount16(cand[a]) != 2 {
						continue
					}
					for _, j := range line {
						if j != a && j != b && board[j] == 0 && cand[j]&cand[a] != 0 {
							cand[j] &^= cand[a]
							changed = true
						}
					}
				}
			}
		}
	}
	return changed
}

func lineOf(n, k int, col bool) []int {
	out := make([]int, n)
	for x := range out {
		if col {
			out[x] = x*n + k
		} else {
			out[x] = k*n + x
		}
	}
	return out
}

var (
	ifSays = regexp.MustCompile(`^If this cell held (\d+), (at once|after 1 more number|after (\d+) more numbers) (.+)\. So it is not (\d+), and only (\d+) is left for it\.$`)
	// More than one number was tried: at this cell (each other number fails, the soonest is named) or, in a
	// solver's run, also at other cells (the last is named).
	ifsSay    = regexp.MustCompile(`^(Each other number that still fits this cell fails when tried\. The soonest|Several numbers were tried first\. The last): if this cell held (\d+), (at once|after 1 more number|after (\d+) more numbers) (.+)\. So only (\d+) is left for it\.$`)
	firstSays = regexp.MustCompile(`^First (a what-if|what-ifs; the last): if the cell in row (\d+), column (\d+) held (\d+), (at once|after 1 more number|after (\d+) more numbers) (.+), so it does not hold (\d+)\. Then: (.+)$`)
	placeSays = regexp.MustCompile(`row \d+|column \d+|the full square`)
)

// NotesAsNarrow: the game's notes are no narrower than the plain ones (Notes), so a clash the game sees at once
// the plain notes see at the same place, and CheckReason compares them. Cages sets it: the plain notes try every
// filling of each cage. Greater than's own notes can be narrower than the plain ones, so it does not.
var NotesAsNarrow bool

// The places a clash names (numsquare.Clash.Says and each game's Explain).
var (
	cellEmpty = regexp.MustCompile(`^the cell in row (\d+), column (\d+) would have no number left$`)
	lineFull  = regexp.MustCompile(`^(row|column) (\d+) would have no place left for a (\d+)$`)
	cageSays  = regexp.MustCompile(`^the cage whose label is in row (\d+), column (\d+) could not make its result$`)
	signsSay  = regexp.MustCompile(`^the signs would leave no number for the cell in row (\d+), column (\d+)$`)
	edgesSay  = regexp.MustCompile(`^(row|column) (\d+) could not meet its edge numbers?$`)
)

// PlaceErr compares the place a what-if's clash names with the board b, which holds the tried number: the place
// can still break there (an empty cell, a line without the number, a clue not yet met). Notes, when not nil, are
// the plain notes of b; then the clash showed at once, and the notes must show it broken at the place it names
// (NotesAsNarrow).
func PlaceErr(n int, b []int8, regions []Region, notes []uint16, says string) error {
	cell := func(r, c string) (int, error) {
		y, _ := strconv.Atoi(r)
		x, _ := strconv.Atoi(c)
		if y < 1 || y > n || x < 1 || x > n {
			return 0, fmt.Errorf("no cell in row %s, column %s", r, c)
		}
		return (y-1)*n + x - 1, nil
	}
	line := func(kind, k string) ([]int, error) {
		y, _ := strconv.Atoi(k)
		if y < 1 || y > n {
			return nil, fmt.Errorf("no %s %s", kind, k)
		}
		return lineOf(n, y-1, kind == "column"), nil
	}
	empty := func(a int) error {
		if b[a] != 0 {
			return fmt.Errorf("the cell %d it names holds %d", a, b[a])
		}
		if notes != nil && notes[a] != 0 {
			return fmt.Errorf("at once, but the plain notes keep %b in the cell %d it names", notes[a], a)
		}
		return nil
	}
	// broken: the plain notes leave a cell of the region empty, so no filling of it meets its clue.
	broken := func(r Region) bool {
		return slices.ContainsFunc(r.Cells, func(a int) bool { return notes[a] == 0 })
	}
	// met: every cell of the region holds a number, and they meet its clue; then it can not break.
	met := func(r Region) bool {
		vals := make([]int8, len(r.Cells))
		for x, a := range r.Cells {
			if vals[x] = b[a]; vals[x] == 0 {
				return false
			}
		}
		return r.Meets(vals)
	}
	if m := cellEmpty.FindStringSubmatch(says); m != nil {
		a, err := cell(m[1], m[2])
		if err != nil {
			return err
		}
		return empty(a)
	}
	if m := signsSay.FindStringSubmatch(says); m != nil {
		a, err := cell(m[1], m[2])
		if err != nil {
			return err
		}
		return empty(a)
	}
	if m := lineFull.FindStringSubmatch(says); m != nil {
		cells, err := line(m[1], m[2])
		if err != nil {
			return err
		}
		v, _ := strconv.Atoi(m[3])
		for _, a := range cells {
			if b[a] == int8(v) {
				return fmt.Errorf("the %s it names holds a %d", m[1], v)
			}
			if notes != nil && b[a] == 0 && notes[a]&(1<<v) != 0 {
				return fmt.Errorf("at once, but the plain notes keep %d in the cell %d of the %s it names", v, a, m[1])
			}
		}
		return nil
	}
	if m := cageSays.FindStringSubmatch(says); m != nil {
		a, err := cell(m[1], m[2])
		if err != nil {
			return err
		}
		k := slices.IndexFunc(regions, func(r Region) bool { return r.Cells[0] == a })
		switch {
		case k < 0:
			return fmt.Errorf("no cage has its label in the cell %d", a)
		case met(regions[k]):
			return fmt.Errorf("the cage with its label in the cell %d is full and makes its result", a)
		case notes != nil && !broken(regions[k]):
			return fmt.Errorf("at once, but the plain notes still fill the cage with its label in the cell %d", a)
		}
		return nil
	}
	if m := edgesSay.FindStringSubmatch(says); m != nil {
		cells, err := line(m[1], m[2])
		if err != nil {
			return err
		}
		same := func(r Region) bool {
			return len(r.Cells) == len(cells) && !slices.ContainsFunc(r.Cells, func(a int) bool { return !slices.Contains(cells, a) })
		}
		k := slices.IndexFunc(regions, same)
		switch {
		case k < 0:
			return fmt.Errorf("the %s it names has no edge number", m[1])
		case met(regions[k]):
			return fmt.Errorf("the %s it names is full and meets its edge numbers", m[1])
		case notes != nil && !broken(regions[k]):
			return fmt.Errorf("at once, but the plain notes still fill the %s it names", m[1])
		}
		return nil
	}
	if says == "the full square would break a rule" {
		return nil
	}
	return fmt.Errorf("it names no place: %q", says)
}

// Deep counts the hints whose what-if went deeper than MaxDepth (see CheckReason).
var Deep atomic.Int64

// CheckReason checks a hint that is no single step: cell i of board gets v for the reason why. Answers counts
// the answers of a board, up to two (the game's own count). The notes steps must hold in the plain notes; a
// what-if must try a number the plain notes keep, one that leaves no answer, with its clash within MaxDepth more
// numbers, at a named place.
func CheckReason(t *testing.T, n int, board []int8, regions []Region, w numsquare.Words, i int, v int8, why string,
	answers func([]int8) int) {
	t.Helper()
	notes := Notes(n, board, regions)
	tried := func(at int, x int8) {
		t.Helper()
		b := slices.Clone(board)
		b[at] = x
		if answers(b) != 0 {
			t.Fatalf("cell %d: %q, but %d there leaves an answer", i, why, x)
		}
	}
	depth := func(once, more string) {
		t.Helper()
		// The grading holds MaxDepth (Fair); a hint goes deeper only where no step within it is left on the
		// board the hints reached, and its sentence says so. It is counted and logged.
		if d, _ := strconv.Atoi(more); once != "at once" && once != "after 1 more number" && d > numsquare.MaxDepth {
			Deep.Add(1)
			t.Logf("cell %d: %q goes deeper than %d", i, why, numsquare.MaxDepth)
		}
	}
	place := func(at int, x int8, once, says string, plain bool) {
		t.Helper()
		b := slices.Clone(board)
		b[at] = x
		var notes []uint16
		if once == "at once" && plain && NotesAsNarrow {
			notes = Notes(n, b, regions)
		}
		if err := PlaceErr(n, b, regions, notes, says); err != nil {
			t.Fatalf("cell %d gets %d: %q: %v", i, v, why, err)
		}
	}
	if m := ifSays.FindStringSubmatch(why); m != nil {
		x, _ := strconv.Atoi(m[1])
		if m[5] != m[1] || m[6] != strconv.Itoa(int(v)) || int8(x) == v || !placeSays.MatchString(m[4]) {
			t.Fatalf("cell %d gets %d: %q", i, v, why)
		}
		if notes[i]&(1<<x) == 0 || bits.OnesCount16(notes[i]) < 2 {
			t.Fatalf("cell %d: %q, but the notes %b need no what-if there", i, why, notes[i])
		}
		depth(m[2], m[3])
		tried(i, int8(x))
		place(i, int8(x), m[2], m[4], true)
		return
	}
	if m := ifsSay.FindStringSubmatch(why); m != nil {
		x, _ := strconv.Atoi(m[2])
		if m[6] != strconv.Itoa(int(v)) || int8(x) == v || !placeSays.MatchString(m[5]) {
			t.Fatalf("cell %d gets %d: %q", i, v, why)
		}
		if notes[i]&(1<<x) == 0 || bits.OnesCount16(notes[i]) < 2 {
			t.Fatalf("cell %d: %q, but the notes %b need no what-if there", i, why, notes[i])
		}
		depth(m[3], m[4])
		tried(i, int8(x))
		// After other what-ifs in a solver's run the notes were narrower than the plain ones: only the board check.
		place(i, int8(x), m[3], m[5], strings.HasPrefix(m[1], "Each"))
		if strings.HasPrefix(m[1], "Each") { // "each other number": every one the plain notes keep leaves no answer
			for y := int8(1); int(y) <= n; y++ {
				if y != v && notes[i]&(1<<y) != 0 {
					tried(i, y)
				}
			}
		}
		return
	}
	if m := firstSays.FindStringSubmatch(why); m != nil {
		r, _ := strconv.Atoi(m[2])
		c, _ := strconv.Atoi(m[3])
		x, _ := strconv.Atoi(m[4])
		at := (r-1)*n + c - 1
		if r < 1 || r > n || c < 1 || c > n || board[at] != 0 || m[8] != m[4] || !placeSays.MatchString(m[7]) {
			t.Fatalf("cell %d: %q", i, why)
		}
		depth(m[5], m[6])
		tried(at, int8(x))
		place(at, int8(x), m[5], m[7], m[1] == "a what-if")
		why = m[9]
	} else if k := Kind(why, v, w); k < numsquare.WhyNotes || k > numsquare.WhyNotesCol {
		t.Fatalf("cell %d gets %d: a reason of no kind: %q", i, v, why)
	} else {
		switch k {
		case numsquare.WhyNotes:
			if notes[i] != 1<<v {
				t.Fatalf("cell %d: %q, but the plain notes keep %b", i, why, notes[i])
			}
		default:
			line := lineOf(n, i/n, false)
			if k == numsquare.WhyNotesCol {
				line = lineOf(n, i%n, true)
			}
			for _, j := range line {
				if j != i && board[j] == 0 && notes[j]&(1<<v) != 0 {
					t.Fatalf("cell %d: %q, but the plain notes keep %d in cell %d too", i, why, v, j)
				}
			}
		}
	}
	// What the sentence states must hold in every answer: no other number fits here.
	if Kind(why, v, w) < 0 {
		t.Fatalf("cell %d gets %d: a reason of no kind: %q", i, v, why)
	}
	for x := int8(1); int(x) <= n; x++ {
		if x != v && notes[i]&(1<<x) != 0 {
			tried(i, x)
		}
	}
}

// Kind is the step a fixed sentence names (numsquare.Reason), or -1.
func Kind(why string, v int8, w numsquare.Words) int {
	for k := 0; k < numsquare.WhyCount; k++ {
		if numsquare.Reason(k, v, w) == why {
			return k
		}
	}
	return -1
}
