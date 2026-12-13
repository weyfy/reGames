package numsquare

import (
	"encoding/json"
	"hash/fnv"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"time"

	"gamespaper/kit"
)

// Levels: the three levels and the tier each needs (solver.go). Gentle needs single steps only, Fair notes,
// Strong a what-if.
var Levels = map[string]int{"easy": 1, "medium": 2, "hard": 3}

// MaxUndo bounds the undo list; MaxCount the hints and mistakes a save may hold (the counters stop there, so the
// own save always loads).
const (
	MaxUndo  = 2000
	MaxCount = 1_000_000
)

// Now is the clock of the puzzle of the day; tests set it.
var Now = time.Now

// Undo is one change, undone by restoring cell I. Like sudoku: the notes a number cleared elsewhere stay cleared.
type Undo struct {
	I    int    `json:"i"`
	Val  int8   `json:"val"`
	Note uint16 `json:"note"`
}

// Words: what a game's clues are called in a hint, "the cage", "the edge numbers", "the signs".
type Words struct {
	Clue string
}

// Board is the player's square, the shared part of each game's state and save.
type Board struct {
	Size     int      `json:"size"`
	Level    string   `json:"level"`
	Day      string   `json:"day,omitempty"` // today's puzzle: its date
	Givens   []int8   `json:"givens"`        // 0: not given
	Cells    []int8   `json:"cells"`         // the player's numbers; 0 empty
	Notes    []uint16 `json:"notes"`         // bit k = note k
	Undo     []Undo   `json:"undo"`
	Checked  bool     `json:"checked"` // show wrong numbers until the next change
	Mistakes int      `json:"mistakes"`
	Hints    int      `json:"hints"`
	sol      []int8
	clues    Clues
	words    Words
	hint     int // the cell of the last hint plus one, until the next move
	why      string
}

// Today: the date of the puzzle of the day, and a source of chance from the date alone, the same on every tablet.
func Today(game string, size int, level string) (string, *rand.Rand) {
	day := Now().Format("2006-01-02")
	h := fnv.New64a()
	h.Write([]byte(game + " " + day + " " + strconv.Itoa(size) + " " + level))
	a := h.Sum64()
	h.Write([]byte("again"))
	return day, kit.Rand(a, h.Sum64())
}

// Start makes the board of a new puzzle: its givens and its answer.
func (b *Board) Start(n int, level, day string, givens, sol []int8, c Clues, w Words) {
	*b = Board{Size: n, Level: level, Day: day, Givens: givens, Cells: make([]int8, n*n), Notes: make([]uint16, n*n),
		Undo: []Undo{}, sol: sol, clues: c, words: w}
}

// Load checks a saved board against its game's sizes and clues: every number and length, and that the puzzle
// has one answer at its level. The game checks its own clues first.
func (b *Board) Load(sizes []int, c Clues, w Words) error {
	n := b.Size
	tier, ok := Levels[b.Level]
	if !slices.Contains(sizes, n) || !ok {
		return kit.Errorf("bad size or level")
	}
	if b.Day != "" {
		if _, err := time.Parse("2006-01-02", b.Day); err != nil {
			return kit.Errorf("bad day")
		}
	}
	if len(b.Givens) != n*n || len(b.Cells) != n*n || len(b.Notes) != n*n || len(b.Undo) > MaxUndo ||
		b.Mistakes < 0 || b.Mistakes > MaxCount || b.Hints < 0 || b.Hints > MaxCount {
		return kit.Errorf("bad file")
	}
	for i := range b.Cells {
		if b.Givens[i] < 0 || int(b.Givens[i]) > n || b.Cells[i] < 0 || int(b.Cells[i]) > n || b.Notes[i]&^Full(n) != 0 {
			return kit.Errorf("bad cell")
		}
		if b.Givens[i] != 0 && (b.Cells[i] != 0 || b.Notes[i] != 0) {
			return kit.Errorf("a given cell holds a number")
		}
	}
	for _, s := range b.Undo {
		if s.I < 0 || s.I >= n*n || s.Val < 0 || int(s.Val) > n || s.Note&^Full(n) != 0 || b.Givens[s.I] != 0 {
			return kit.Errorf("bad step")
		}
	}
	sol, _, got, ok := Solve(n, c, b.Givens, 3)
	if !ok || Tier(n, c, b.Givens) != tier || got > tier {
		return kit.Errorf("the puzzle is not one of this level with one answer")
	}
	b.sol, b.clues, b.words = sol, c, w
	return nil
}

// Answer is the puzzle's one answer.
func (b *Board) Answer() []int8 { return b.sol }

// Value is the number in cell i, given or the player's.
func (b *Board) Value(i int) int8 {
	if b.Givens[i] != 0 {
		return b.Givens[i]
	}
	return b.Cells[i]
}

// Values is the whole board, given and the player's numbers.
func (b *Board) Values() []int8 {
	out := make([]int8, len(b.Cells))
	for i := range out {
		out[i] = b.Value(i)
	}
	return out
}

// Solved: every cell holds the answer's number.
func (b *Board) Solved() bool {
	for i := range b.Cells {
		if b.Value(i) != b.sol[i] {
			return false
		}
	}
	return true
}

type cellNum struct{ I, N int }

// Act applies one action: set (N 0 erases the number, or the notes of an empty cell), note (toggles note N),
// undo, check or hint (at: the selected cell, or -1). A refused action changes nothing: the mark of the last
// hint stays.
func (b *Board) Act(raw json.RawMessage) error {
	hint, why := b.hint, b.why
	err := b.act(raw)
	if err != nil {
		b.hint, b.why = hint, why
	}
	return err
}

func (b *Board) act(raw json.RawMessage) error {
	var a struct {
		Set   *cellNum `json:"set"`
		Note  *cellNum `json:"note"`
		Undo  bool     `json:"undo"`
		Check bool     `json:"check"`
		Hint  bool     `json:"hint"`
		At    *int     `json:"at"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	n := b.Size
	b.hint, b.why = 0, ""
	switch {
	case a.Hint:
		if b.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		at := -1
		if a.At != nil {
			at = *a.At
		}
		if at < -1 || at >= n*n {
			return kit.Errorf("no such cell")
		}
		i, v, why := b.nextHint(at)
		b.push(i)
		b.Cells[i] = v
		if v != 0 {
			b.clearNotes(i, v)
		}
		b.Hints = min(b.Hints+1, MaxCount)
		b.hint, b.why = i+1, why
		b.Checked = false
	case a.Undo:
		if len(b.Undo) == 0 {
			return kit.Errorf("nothing to undo")
		}
		s := b.Undo[len(b.Undo)-1]
		b.Undo = b.Undo[:len(b.Undo)-1]
		b.Cells[s.I], b.Notes[s.I] = s.Val, s.Note
		b.Checked = false
	case a.Check:
		b.Checked = true
	case a.Set != nil || a.Note != nil:
		p := a.Set
		if p == nil {
			p = a.Note
		}
		if p.I < 0 || p.I >= n*n || p.N < 0 || p.N > n {
			return kit.Errorf("no such cell or number")
		}
		if b.Givens[p.I] != 0 {
			return kit.Errorf("that number is given")
		}
		if b.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		if a.Note != nil && (p.N == 0 || b.Cells[p.I] != 0) {
			return kit.Errorf("notes go in empty cells")
		}
		if a.Set != nil && int(b.Cells[p.I]) == p.N && (p.N != 0 || b.Notes[p.I] == 0) {
			return kit.Errorf("the cell holds that already")
		}
		b.push(p.I)
		if a.Set != nil {
			b.Cells[p.I] = int8(p.N)
			if p.N != 0 {
				b.clearNotes(p.I, int8(p.N))
				if int8(p.N) != b.sol[p.I] {
					b.Mistakes = min(b.Mistakes+1, MaxCount)
				}
			} else {
				b.Notes[p.I] = 0
			}
		} else {
			b.Notes[p.I] ^= 1 << p.N
		}
		b.Checked = false
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

func (b *Board) push(i int) {
	b.Undo = append(b.Undo, Undo{I: i, Val: b.Cells[i], Note: b.Notes[i]})
	if len(b.Undo) > MaxUndo {
		b.Undo = b.Undo[1:]
	}
}

// clearNotes: cell i now holds v, so it keeps no notes, and its row and column lose note v.
func (b *Board) clearNotes(i int, v int8) {
	n := b.Size
	b.Notes[i] = 0
	for k := 0; k < n; k++ {
		b.Notes[i/n*n+k] &^= 1 << v
		b.Notes[k*n+i%n] &^= 1 << v
	}
}

// nextHint: a wrong number first (it goes; the selected one if it is wrong); else a step that fills the selected
// cell, at; else a cell of the hint's own choice.
func (b *Board) nextHint(at int) (int, int8, string) {
	n := b.Size
	right := make([]int8, n*n)
	wrong := -1
	for i := range right {
		v := b.Value(i)
		if v != 0 && v != b.sol[i] {
			if wrong < 0 || i == at {
				wrong = i
			}
			continue
		}
		right[i] = v
	}
	if wrong >= 0 {
		return wrong, 0, "This number does not fit the answer, so it goes."
	}
	if at >= 0 && right[at] == 0 {
		if st, ok := StepAt(n, b.clues, right, at); ok {
			return st.I, st.V, b.Reason(st)
		}
	}
	return b.ownHint(right)
}

// ownHint: the solver's first step when no what-if comes before it; else a cell that what-ifs on it alone fill,
// the solver's own first; else the solver's first step, after the what-if that opened it. The solver takes the
// what-if whose clash shows soonest; what-ifs do not only help (a note less can place more numbers before the
// clash shows, past MaxDepth), so that order can stall where the grading order does not, and then the grading
// order speaks. Where both stall (a board the hints and entries reached, not the givens: about one hint in
// 20,000 in the tests), the what-ifs may go deeper, and the hint says how deep.
func (b *Board) ownHint(right []int8) (int, int8, string) {
	n := b.Size
	var steps []Step
	for _, way := range []struct {
		shallow bool
		depth   int
	}{{true, MaxDepth}, {false, MaxDepth}, {true, noLimit}} {
		s := NewSolver(n, b.clues, right)
		s.maxIfs, s.shallow, s.depth = noLimit, way.shallow, way.depth
		s.Run(3)
		if steps = s.Steps(); len(steps) > 0 {
			break
		}
	}
	if len(steps) > 0 && steps[0].Ifs == 0 {
		return steps[0].I, steps[0].V, b.Reason(steps[0])
	}
	if len(steps) > 0 {
		if st, ok := StepAt(n, b.clues, right, steps[0].I); ok {
			return st.I, st.V, b.Reason(st)
		}
	}
	for i, v := range right {
		if v != 0 {
			continue
		}
		if st, ok := StepAt(n, b.clues, right, i); ok {
			return st.I, st.V, b.Reason(st)
		}
	}
	if len(steps) > 0 {
		return steps[0].I, steps[0].V, b.Reason(steps[0])
	}
	// The grading order finds every answer of its level from the givens, and the numbers a hint or a right
	// entry adds are the answer's. Not reached; if it were, the hint says plainly that it shows the answer.
	for i, v := range right {
		if v == 0 {
			return i, b.sol[i], "No short step shows this cell from here; the answer has " +
				strconv.Itoa(int(b.sol[i])) + " in it."
		}
	}
	return 0, 0, ""
}

// Reason is the hint's sentence for a step: for a what-if, the tried number and where its clash shows. When more
// than one number was tried and ruled out at the cell, the sentence says so and names the one whose clash shows
// soonest; when a solver's run needed other what-ifs before this one, it says that. It never says "it is not X,
// and only V is left" where more than X had to be ruled out (review AD, H1).
func (b *Board) Reason(st Step) string {
	d := strconv.Itoa(int(st.V))
	if st.Why == WhyIf {
		f := st.Last
		tried := "If this cell held " + strconv.Itoa(int(f.V)) + ", " + after(f.Depth) + " " + f.Clash.Says(b.Size, b.clues)
		switch {
		case st.Tried > 1:
			return "Each other number that still fits this cell fails when tried. The soonest: " +
				strings.ToLower(tried[:1]) + tried[1:] + ". So only " + d + " is left for it."
		case st.Tried == 0 && st.Ifs > 1:
			return "Several numbers were tried first. The last: " +
				strings.ToLower(tried[:1]) + tried[1:] + ". So only " + d + " is left for it."
		}
		return tried + ". So it is not " + strconv.Itoa(int(f.V)) + ", and only " + d + " is left for it."
	}
	r := Reason(st.Why, st.V, b.words)
	if st.Ifs == 0 {
		return r
	}
	f, first := st.Last, "First what-ifs; the last: if the cell in "
	if st.Ifs == 1 {
		first = "First a what-if: if the cell in "
	}
	return first + Where(b.Size, f.I) + " held " + strconv.Itoa(int(f.V)) + ", " +
		after(f.Depth) + " " + f.Clash.Says(b.Size, b.clues) + ", so it does not hold " + strconv.Itoa(int(f.V)) + ". Then: " + r
}

// after: how soon a what-if's clash shows.
func after(depth int) string {
	switch depth {
	case 0:
		return "at once"
	case 1:
		return "after 1 more number"
	}
	return "after " + strconv.Itoa(depth) + " more numbers"
}

// Reason is the one sentence a hint says for a step of kind why that places v.
func Reason(why int, v int8, w Words) string {
	d := strconv.Itoa(int(v))
	switch why {
	case WhyOnly:
		return "Only " + d + " fits here: its row, its column and " + w.Clue + " rule out every other number."
	case WhyRow:
		return "The row still needs a " + d + ", and this is the only cell of the row where it fits."
	case WhyCol:
		return "The column still needs a " + d + ", and this is the only cell of the column where it fits."
	case WhyNotes:
		return "Notes in every cell, narrowed by " + w.Clue + " and by pairs, leave only " + d + " here."
	case WhyNotesRow:
		return "Notes in every cell, narrowed by " + w.Clue + " and by pairs, leave only this place for a " + d + " in its row."
	case WhyNotesCol:
		return "Notes in every cell, narrowed by " + w.Clue + " and by pairs, leave only this place for a " + d + " in its column."
	}
	return "Each other number here breaks a rule within a few numbers, so it is " + d + "."
}

// View is what every number square shows; a game's view adds its clues.
type View struct {
	Size     int      `json:"size"`
	Level    string   `json:"level"`
	Day      string   `json:"day"`
	Givens   []int8   `json:"givens"`
	Cells    []int8   `json:"cells"`
	Notes    []uint16 `json:"notes"`
	Clash    []int    `json:"clash"`    // cells that break a rule: a number twice in a line, or a clue not met
	Wrong    []int    `json:"wrong"`    // after Check: the player's numbers that differ from the answer
	Off      []int    `json:"off"`      // the same, always (the setting "mark wrong numbers at once")
	Complete []int    `json:"complete"` // numbers placed in every line
	Left     int      `json:"left"`
	Solved   bool     `json:"solved"`
	CanUndo  bool     `json:"canUndo"`
	Checked  bool     `json:"checked"`
	Mistakes int      `json:"mistakes"` // wrong numbers set and hints: the record counts them
	Hints    int      `json:"hints"`
	Hint     int      `json:"hint"` // the cell of the last hint, or -1
	Why      string   `json:"why"`  // the reason of the last hint
	Status   string   `json:"status"`
	Record   string   `json:"record"` // the kind of the record: size and level, "4easy"
}

// View builds the shared view; breaks are the cells whose clue is not met (the game knows them), broken a short
// sentence that says which clue.
func (b *Board) View(breaks []int, broken string) View {
	n := b.Size
	v := View{Size: n, Level: b.Level, Day: b.Day, Givens: b.Givens, Cells: b.Cells, Notes: b.Notes, Clash: []int{},
		Wrong: []int{}, Off: []int{}, Complete: []int{}, Solved: b.Solved(), CanUndo: len(b.Undo) > 0,
		Checked: b.Checked, Mistakes: min(b.Mistakes+b.Hints, MaxCount), Hints: b.Hints, Hint: b.hint - 1, Why: b.why,
		Record: strconv.Itoa(n) + b.Level}
	count := make([]int, n+1)
	repeat := false
	for i := range b.Cells {
		x := b.Value(i)
		count[x]++
		if x == 0 {
			v.Left++
			continue
		}
		clash := slices.Contains(breaks, i)
		for k := 0; k < n; k++ {
			r, c := i/n*n+k, k*n+i%n
			if (r != i && b.Value(r) == x) || (c != i && b.Value(c) == x) {
				clash, repeat = true, true
			}
		}
		if clash {
			v.Clash = append(v.Clash, i)
		}
		if b.Givens[i] == 0 && x != b.sol[i] {
			v.Off = append(v.Off, i)
			if b.Checked {
				v.Wrong = append(v.Wrong, i)
			}
		}
	}
	for k := 1; k <= n; k++ {
		if count[k] >= n {
			v.Complete = append(v.Complete, k)
		}
	}
	switch {
	case v.Solved:
		v.Status = "Solved."
	case repeat:
		v.Status = "A number repeats in a line."
	case len(breaks) > 0:
		v.Status = broken
	case b.Checked && len(v.Wrong) > 0:
		v.Status = plural(len(v.Wrong), "number is", "numbers are") + " wrong."
	case b.Checked:
		v.Status = "No wrong numbers so far."
	default:
		v.Status = plural(v.Left, "cell", "cells") + " left."
	}
	return v
}

func plural(k int, one, more string) string {
	if k == 1 {
		return "1 " + one
	}
	return strconv.Itoa(k) + " " + more
}

// Square makes a random number square: each row and column holds 1 to n once. It fills cell by cell in random
// order of numbers and steps back where a cell has none left; for n up to 10 that takes well under a millisecond.
func Square(rnd *rand.Rand, n int) []int8 {
	sq := make([]int8, n*n)
	rows, cols := make([]uint16, n), make([]uint16, n)
	var fill func(i int) bool
	fill = func(i int) bool {
		if i == n*n {
			return true
		}
		r, c := i/n, i%n
		for _, k := range rnd.Perm(n) {
			v := int8(k + 1)
			if (rows[r]|cols[c])&(1<<v) != 0 {
				continue
			}
			sq[i] = v
			rows[r] |= 1 << v
			cols[c] |= 1 << v
			if fill(i + 1) {
				return true
			}
			rows[r] &^= 1 << v
			cols[c] &^= 1 << v
		}
		sq[i] = 0
		return false
	}
	fill(0)
	return sq
}

// IsSquare: each row and column of sq holds 1 to n once.
func IsSquare(sq []int8, n int) bool {
	if len(sq) != n*n {
		return false
	}
	for k := 0; k < n; k++ {
		var r, c uint16
		for x := 0; x < n; x++ {
			r |= 1 << sq[k*n+x]
			c |= 1 << sq[x*n+k]
		}
		if r != Full(n) || c != Full(n) {
			return false
		}
	}
	return true
}

// Join writes numbers as one short string, for test files.
func Join(sq []int8) string {
	var b strings.Builder
	for _, v := range sq {
		b.WriteByte(byte('0' + v))
	}
	return b.String()
}
