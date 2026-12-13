// Package neighbours is the neighbours puzzle: a square of cells, some with a number from 0 to 9. Colour cells
// black so that each number counts the black cells among the nine around it, the cell itself included (fewer at
// the edge). A cell with a number may be black too.
//
// Every puzzle has exactly one answer, and logic alone finds it: the generator keeps a puzzle only when the
// solver (solver.go) colours every cell with named steps. The level is the highest tier it needs.
//
// Rules source: a traditional puzzle kind; own generator and solver.
package neighbours

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"slices"
	"strconv"
	"time"

	"gamespaper/games/numsquare"
	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "neighbours", Title: "Neighbours", Blurb: "Each number counts the black cells around it, itself too.", New: newGame, Load: load}
}

// Sizes the game makes: 5 for a first try, 9 the largest, a cell as large as sudoku's (10 would make it smaller).
var sizes = []int{5, 8, 9}

// undo is one change, undone by restoring the mark of cell I.
type undo struct {
	I   int  `json:"i"`
	Was int8 `json:"mark"`
}

type state struct {
	Size     int    `json:"size"`
	Level    string `json:"level"`
	Day      string `json:"day,omitempty"`
	Nums     []int8 `json:"nums"`  // per cell: -1 none, else the number 0 to 9
	Marks    []int8 `json:"marks"` // per cell: open, black or a ring (white)
	Undo     []undo `json:"undo"`
	Checked  bool   `json:"checked"`
	Mistakes int    `json:"mistakes"`
	Hints    int    `json:"hints"`
	b        *board
	sol      []int8 // black or ring per cell
	hint     int    // the cell of the last hint plus one, until the next move
	why      string
}

type opts struct {
	Size  int    `json:"size"`
	Level string `json:"level"`
	Today bool   `json:"today"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := opts{Size: 5, Level: "easy"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if !slices.Contains(sizes, o.Size) {
		return nil, kit.Errorf("the size is 5, 8 or 9")
	}
	if _, ok := numsquare.Levels[o.Level]; !ok {
		return nil, kit.Errorf("unknown level")
	}
	day := ""
	if o.Today {
		day, rnd = numsquare.Today("neighbours", o.Size, o.Level)
	}
	p, err := Generate(rnd, o.Size, o.Level)
	for k := 1; o.Today && err == errNoPuzzle && k < todayMakes; k++ {
		p, err = Generate(rnd, o.Size, o.Level) // on from the same stream, so every tablet gets the same
	}
	if err != nil {
		return nil, err
	}
	n := o.Size
	return &state{Size: n, Level: o.Level, Day: day, Nums: p.b.nums, Marks: make([]int8, n*n), Undo: []undo{},
		b: p.b, sol: p.sol}, nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	n := g.Size
	tier, ok := numsquare.Levels[g.Level]
	if !slices.Contains(sizes, n) || !ok {
		return nil, kit.Errorf("bad size or level")
	}
	if g.Day != "" {
		if _, err := time.Parse("2006-01-02", g.Day); err != nil {
			return nil, kit.Errorf("bad day")
		}
	}
	if len(g.Nums) != n*n || len(g.Marks) != n*n || len(g.Undo) > numsquare.MaxUndo ||
		g.Mistakes < 0 || g.Mistakes > numsquare.MaxCount || g.Hints < 0 || g.Hints > numsquare.MaxCount {
		return nil, kit.Errorf("bad file")
	}
	for i, x := range g.Nums {
		if x < none || x > 9 || g.Marks[i] < open || g.Marks[i] > ring {
			return nil, kit.Errorf("bad cell")
		}
	}
	for _, u := range g.Undo {
		if u.I < 0 || u.I >= n*n || u.Was < open || u.Was > ring {
			return nil, kit.Errorf("bad step")
		}
	}
	g.b = newBoard(n, g.Nums)
	sol, _, got, ok := solve(g.b, 3)
	if !ok || tierOf(g.b) != tier || got > tier {
		return nil, kit.Errorf("the puzzle is not one of this level with one answer")
	}
	g.sol = sol
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// Answer: black or ring per cell, the one answer.
func (g *state) Answer() []int8 { return g.sol }

// Solved: the black cells are the answer's; white cells need no ring.
func (g *state) Solved() bool {
	for i, m := range g.Marks {
		if (m == black) != (g.sol[i] == black) {
			return false
		}
	}
	return true
}

type cellMark struct{ I, M int }

// Act applies one action: mark (M: 0 open, 1 black, 2 a ring), undo, check or hint. A refused action changes
// nothing: the mark of the last hint stays.
func (g *state) Act(raw json.RawMessage) error {
	hint, why := g.hint, g.why
	err := g.act(raw)
	if err != nil {
		g.hint, g.why = hint, why
	}
	return err
}

func (g *state) act(raw json.RawMessage) error {
	var a struct {
		Set   *cellMark `json:"mark"`
		Undo  bool      `json:"undo"`
		Check bool      `json:"check"`
		Hint  bool      `json:"hint"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	n := g.Size
	g.hint, g.why = 0, ""
	switch {
	case a.Hint:
		if g.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		i, m, why := g.nextHint()
		g.push(i)
		g.Marks[i] = m
		g.Hints = min(g.Hints+1, numsquare.MaxCount)
		g.hint, g.why = i+1, why
		g.Checked = false
	case a.Undo:
		if len(g.Undo) == 0 {
			return kit.Errorf("nothing to undo")
		}
		u := g.Undo[len(g.Undo)-1]
		g.Undo = g.Undo[:len(g.Undo)-1]
		g.Marks[u.I] = u.Was
		g.Checked = false
	case a.Check:
		g.Checked = true
	case a.Set != nil:
		p := a.Set
		if p.I < 0 || p.I >= n*n || p.M < int(open) || p.M > int(ring) {
			return kit.Errorf("no such cell or mark")
		}
		if g.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		if int(g.Marks[p.I]) == p.M {
			return kit.Errorf("the cell holds that already")
		}
		g.push(p.I)
		g.Marks[p.I] = int8(p.M)
		if p.M != int(open) && int8(p.M) != g.sol[p.I] {
			g.Mistakes = min(g.Mistakes+1, numsquare.MaxCount)
		}
		g.Checked = false
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

func (g *state) push(i int) {
	g.Undo = append(g.Undo, undo{I: i, Was: g.Marks[i]})
	if len(g.Undo) > numsquare.MaxUndo {
		g.Undo = g.Undo[1:]
	}
}

// nextHint: a wrong mark first (it goes); else the solver's first step from the right marks.
func (g *state) nextHint() (int, int8, string) {
	right := make([]int8, len(g.Marks))
	for i, m := range g.Marks {
		if m != open && m != g.sol[i] {
			if m == black {
				return i, open, "This cell is white in the answer, so the black goes."
			}
			return i, open, "This cell is black in the answer, so the ring goes."
		}
		right[i] = m
	}
	// The what-ifs of a hint start at the first cell, not where the grading run's left off, so they can reach a
	// board where none within MaxDepth is left; then one may go deeper, and its sentence says how deep.
	for _, depth := range []int{numsquare.MaxDepth, noLimit} {
		s := newSolver(g.b, right)
		s.maxIfs, s.depth = noLimit, depth
		s.settle(3)
		for _, st := range s.steps {
			return st.I, st.M, reason(g.b, st)
		}
	}
	// Not reached in the tests; if it were, the hint says plainly that it shows the answer.
	for i, m := range g.sol {
		if right[i] != m {
			return i, m, "No short step shows this cell from here; this is its colour in the answer."
		}
	}
	return 0, open, ""
}

type view struct {
	Size     int    `json:"size"`
	Level    string `json:"level"`
	Day      string `json:"day"`
	Nums     []int8 `json:"nums"` // -1 none, else the number
	Marks    []int8 `json:"marks"`
	Met      []int  `json:"met"`    // numbers with all their black cells
	Broken   []int  `json:"broken"` // numbers with too many black cells, or too few cells left for them
	Wrong    []int  `json:"wrong"`  // after Check: marks that differ from the answer
	Off      []int  `json:"off"`    // the same, always (the setting "show wrong entries")
	Left     int    `json:"left"`   // numbers not met yet
	Solved   bool   `json:"solved"`
	CanUndo  bool   `json:"canUndo"`
	Checked  bool   `json:"checked"`
	Mistakes int    `json:"mistakes"` // wrong marks and hints: the record counts them
	Hints    int    `json:"hints"`
	Hint     int    `json:"hint"` // the cell of the last hint, or -1
	Why      string `json:"why"`
	Status   string `json:"status"`
	Record   string `json:"record"` // the kind of the record: size and level, "5easy"
}

func (g *state) View() any {
	n := g.Size
	b := g.b
	v := view{Size: n, Level: g.Level, Day: g.Day, Nums: g.Nums, Marks: g.Marks,
		Met: []int{}, Broken: []int{}, Wrong: []int{}, Off: []int{}, Solved: g.Solved(), CanUndo: len(g.Undo) > 0,
		Checked: g.Checked, Mistakes: min(g.Mistakes+g.Hints, numsquare.MaxCount), Hints: g.Hints,
		Hint: g.hint - 1, Why: g.why, Record: strconv.Itoa(n) + g.Level}
	s := &solver{b: b, st: g.Marks}
	over := false
	var buf [9]int
	for _, c := range b.clues {
		blacks, opens := s.around(c, &buf)
		k := int(b.nums[c])
		switch {
		case blacks > k:
			v.Broken = append(v.Broken, c)
			over = true
		case blacks+len(opens) < k:
			v.Broken = append(v.Broken, c)
		case blacks == k:
			v.Met = append(v.Met, c)
		}
	}
	v.Left = len(b.clues) - len(v.Met)
	for i, m := range g.Marks {
		if m != open && m != g.sol[i] {
			v.Off = append(v.Off, i)
			if g.Checked {
				v.Wrong = append(v.Wrong, i)
			}
		}
	}
	switch {
	case v.Solved:
		v.Status = "Solved."
	case over:
		v.Status = "A number has too many black cells."
	case g.Checked && len(v.Wrong) > 0:
		v.Status = plural(len(v.Wrong), "mark is", "marks are") + " wrong."
	case g.Checked:
		v.Status = "No wrong marks so far."
	default:
		v.Status = plural(v.Left, "number", "numbers") + " still to meet."
	}
	return v
}

func plural(k int, one, more string) string {
	if k == 1 {
		return "1 " + one
	}
	return strconv.Itoa(k) + " " + more
}

// puzzle: the board, and the answer's mark per cell.
type puzzle struct {
	b   *board
	sol []int8
}

// maxTries bounds the puzzles a maker tries before it gives up (TRIES_MEASURE=1 in neighbours_test.go measures
// the tries); tests set it lower.
var maxTries = 2_000

// todayMakes: today's puzzle comes from the date alone, so a fresh try on New would give up again; instead the
// maker goes on from the same random stream up to this many times. Every tablet goes the same way.
const todayMakes = 3

// errNoPuzzle: the maker reached maxTries. The page shows it, and New starts a fresh try.
var errNoPuzzle = errors.New("could not make a puzzle, try again")

// Generate makes a puzzle of the level.
func Generate(rnd *rand.Rand, n int, level string) (*puzzle, error) {
	p, _, err := generate(rnd, n, level)
	return p, err
}

// generate draws puzzles (gen1) until one needs exactly the level's tier: the level's tier solves it and the
// tier below does not. It also says how many puzzles it drew.
func generate(rnd *rand.Rand, n int, level string) (*puzzle, int, error) {
	want := numsquare.Levels[level]
	for tries := 1; tries <= maxTries; tries++ {
		nums, blacks := gen1(rnd, n)
		b := newBoard(n, nums)
		if !thin(b, rnd, want) || tierOf(b) != want {
			continue
		}
		sol, _, _, _ := solve(b, want)
		if !sameBlacks(sol, blacks) {
			continue // the solver is sound, so not reached; the tests count the answers
		}
		return &puzzle{b: b, sol: sol}, tries, nil
	}
	return nil, maxTries, errNoPuzzle
}

func sameBlacks(sol []int8, blacks []bool) bool {
	for i, m := range sol {
		if (m == black) != blacks[i] {
			return false
		}
	}
	return true
}

// gen1: random black cells, between a third and a half of them, and every cell's number.
func gen1(rnd *rand.Rand, n int) (nums []int8, blacks []bool) {
	blacks = make([]bool, n*n)
	share := 0.33 + 0.17*rnd.Float64()
	for i := range blacks {
		blacks[i] = rnd.Float64() < share
	}
	nums = make([]int8, n*n)
	b := newBoard(n, nums)
	for i := range nums {
		for _, j := range b.square[i] {
			if blacks[j] {
				nums[i]++
			}
		}
	}
	return nums, blacks
}

// thin takes away numbers, in random order, while the tiers still solve the puzzle: first while the lowest tier
// does, then the next, up to the level's (the low tiers are quick, so the slow what-ifs only judge the last
// numbers); false when the puzzle with every number is not solved at the level's tier.
// A budget of what-if solves a try was measured and left out (2026-12-11, 24 solves): the slowest make of 9 at
// Strong stayed at 2.5 s, and 15 of 60 Strong puzzles of the day changed. Instead the solver keeps running counts
// (solver.go) and thin's solves keep no steps: a try at 9 went from about 55 to 7 ms with the same puzzles, and over
// 2,000 seeds the slowest Strong make of 9 from 2.8 s to 0.35 s (2026-12-12, one worker).
func thin(b *board, rnd *rand.Rand, want int) bool {
	var s solver
	if !s.solves(b, want) {
		return false
	}
	for t := 1; t <= want; t++ {
		if !s.solves(b, t) {
			continue
		}
		for _, c := range rnd.Perm(len(b.nums)) {
			k := b.nums[c]
			if k == none {
				continue
			}
			b.nums[c] = none
			b.index()
			if !s.solves(b, t) {
				b.nums[c] = k
				b.index()
			}
		}
	}
	return true
}
