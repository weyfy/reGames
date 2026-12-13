// Package lanterns is the lanterns puzzle: a grid of white and black cells. Set lanterns on white cells. A
// lantern lights its own cell and the white cells of its row and column up to the next black cell or the edge.
// Every white cell is lit, no lantern stands in another lantern's light, and a number on a black cell says how
// many lanterns stand beside it at its four sides.
//
// Every puzzle has exactly one answer, and logic alone finds it: the generator keeps a puzzle only when the
// solver (solver.go) marks every white cell with named steps. The level is the highest tier it needs.
//
// Rules source: a traditional puzzle kind; own generator and solver.
package lanterns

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
	return kit.Def{ID: "lanterns", Title: "Lanterns", Blurb: "Light every white cell; no lantern shines on another.", New: newGame, Load: load}
}

// Sizes the game makes. 10 would make a cell smaller than sudoku's; 9 is the largest, a cell as large as its.
var sizes = []int{6, 8, 9}

// undo is one change, undone by restoring the mark of cell I.
type undo struct {
	I   int  `json:"i"`
	Was int8 `json:"mark"`
}

type state struct {
	Size     int    `json:"size"`
	Level    string `json:"level"`
	Day      string `json:"day,omitempty"`
	Grid     []int8 `json:"grid"`  // -1 white, 0 to 4 a black cell with its number, 5 a black cell without
	Marks    []int8 `json:"marks"` // per cell: open, a lantern or a dot; black cells stay open
	Undo     []undo `json:"undo"`
	Checked  bool   `json:"checked"`
	Mistakes int    `json:"mistakes"`
	Hints    int    `json:"hints"`
	b        *board
	sol      []int8 // lamp or dot per white cell
	hint     int    // the cell of the last hint plus one, until the next move
	why      string
}

type opts struct {
	Size  int    `json:"size"`
	Level string `json:"level"`
	Today bool   `json:"today"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := opts{Size: 6, Level: "easy"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if !slices.Contains(sizes, o.Size) {
		return nil, kit.Errorf("the size is 6, 8 or 9")
	}
	if _, ok := numsquare.Levels[o.Level]; !ok {
		return nil, kit.Errorf("unknown level")
	}
	day := ""
	if o.Today {
		day, rnd = numsquare.Today("lanterns", o.Size, o.Level)
	}
	p, err := Generate(rnd, o.Size, o.Level)
	for k := 1; o.Today && err == errNoPuzzle && k < todayMakes; k++ {
		p, err = Generate(rnd, o.Size, o.Level) // on from the same stream, so every tablet gets the same
	}
	if err != nil {
		return nil, err
	}
	n := o.Size
	return &state{Size: n, Level: o.Level, Day: day, Grid: p.b.grid, Marks: make([]int8, n*n), Undo: []undo{},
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
	if len(g.Grid) != n*n || len(g.Marks) != n*n || len(g.Undo) > numsquare.MaxUndo ||
		g.Mistakes < 0 || g.Mistakes > numsquare.MaxCount || g.Hints < 0 || g.Hints > numsquare.MaxCount {
		return nil, kit.Errorf("bad file")
	}
	for i, x := range g.Grid {
		if x < white || x > plain || g.Marks[i] < open || g.Marks[i] > dot || x != white && g.Marks[i] != open {
			return nil, kit.Errorf("bad cell")
		}
	}
	for _, u := range g.Undo {
		if u.I < 0 || u.I >= n*n || g.Grid[u.I] != white || u.Was < open || u.Was > dot {
			return nil, kit.Errorf("bad step")
		}
	}
	g.b = newBoard(n, g.Grid)
	if len(g.b.whites) == 0 {
		return nil, kit.Errorf("no white cell")
	}
	sol, _, got, ok := solve(g.b, 3)
	if !ok || tierOf(g.b) != tier || got > tier {
		return nil, kit.Errorf("the puzzle is not one of this level with one answer")
	}
	g.sol = sol
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// Answer: lamp or dot per white cell, the one answer.
func (g *state) Answer() []int8 { return g.sol }

// Solved: the lanterns are the answer's; the other cells need no dot.
func (g *state) Solved() bool {
	for _, i := range g.b.whites {
		if (g.Marks[i] == lamp) != (g.sol[i] == lamp) {
			return false
		}
	}
	return true
}

type cellMark struct{ I, M int }

// Act applies one action: mark (M: 0 open, 1 a lantern, 2 a dot), undo, check or hint. A refused action changes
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
		if p.I < 0 || p.I >= n*n || p.M < int(open) || p.M > int(dot) {
			return kit.Errorf("no such cell or mark")
		}
		if g.Grid[p.I] != white {
			return kit.Errorf("a black cell takes no mark")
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
	for _, i := range g.b.whites {
		m := g.Marks[i]
		if m != open && m != g.sol[i] {
			if m == lamp {
				return i, open, "No lantern stands here in the answer, so the lantern goes."
			}
			return i, open, "A lantern stands here in the answer, so the dot goes."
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
	for _, i := range g.b.whites {
		if g.sol[i] == lamp && right[i] != lamp {
			return i, lamp, "No short step shows this cell from here; the answer has a lantern in it."
		}
	}
	return 0, open, ""
}

type view struct {
	Size     int    `json:"size"`
	Level    string `json:"level"`
	Day      string `json:"day"`
	Grid     []int8 `json:"grid"` // -1 white, 0 to 4 a number, 5 black
	Marks    []int8 `json:"marks"`
	Lit      []int8 `json:"lit"`    // per cell: 1 lit along its row, 2 along its column, 3 both, 4 a lantern; 0 dark
	Met      []int  `json:"met"`    // numbers with all their lanterns
	Broken   []int  `json:"broken"` // numbers with too many lanterns or no room left for them; lanterns in another's light
	Wrong    []int  `json:"wrong"`  // after Check: marks that differ from the answer
	Off      []int  `json:"off"`    // the same, always (the setting "show wrong entries")
	Dark     int    `json:"dark"`   // white cells still dark
	Solved   bool   `json:"solved"`
	CanUndo  bool   `json:"canUndo"`
	Checked  bool   `json:"checked"`
	Mistakes int    `json:"mistakes"` // wrong marks and hints: the record counts them
	Hints    int    `json:"hints"`
	Hint     int    `json:"hint"` // the cell of the last hint, or -1
	Why      string `json:"why"`
	Status   string `json:"status"`
	Record   string `json:"record"` // the kind of the record: size and level, "6easy"
}

func (g *state) View() any {
	n := g.Size
	b := g.b
	v := view{Size: n, Level: g.Level, Day: g.Day, Grid: g.Grid, Marks: g.Marks, Lit: make([]int8, n*n),
		Met: []int{}, Broken: []int{}, Wrong: []int{}, Off: []int{}, Solved: g.Solved(), CanUndo: len(g.Undo) > 0,
		Checked: g.Checked, Mistakes: min(g.Mistakes+g.Hints, numsquare.MaxCount), Hints: g.Hints,
		Hint: g.hint - 1, Why: g.why, Record: strconv.Itoa(n) + g.Level}
	see := false
	for _, i := range b.whites {
		if g.Marks[i] != lamp {
			continue
		}
		v.Lit[i] = 4
		for _, j := range b.sight[i] {
			if j/n == i/n {
				v.Lit[j] |= 1
			} else {
				v.Lit[j] |= 2
			}
			if g.Marks[j] == lamp && !slices.Contains(v.Broken, i) {
				v.Broken = append(v.Broken, i)
				see = true
			}
		}
	}
	s := &solver{b: b, st: g.Marks}
	by := s.light()
	over := false
	for _, c := range b.nums {
		lamps, free := s.around(c, by)
		k := int(b.grid[c])
		switch {
		case lamps > k:
			v.Broken = append(v.Broken, c)
			over = true
		case lamps+len(free) < k:
			v.Broken = append(v.Broken, c)
		case lamps == k:
			v.Met = append(v.Met, c)
		}
	}
	slices.Sort(v.Broken)
	for _, i := range b.whites {
		if v.Lit[i] == 0 {
			v.Dark++
		}
		if m := g.Marks[i]; m != open && m != g.sol[i] {
			v.Off = append(v.Off, i)
			if g.Checked {
				v.Wrong = append(v.Wrong, i)
			}
		}
	}
	switch {
	case v.Solved:
		v.Status = "Solved."
	case see:
		v.Status = "Two lanterns light each other."
	case over:
		v.Status = "A number has too many lanterns."
	case g.Checked && len(v.Wrong) > 0:
		v.Status = plural(len(v.Wrong), "mark is", "marks are") + " wrong."
	case g.Checked:
		v.Status = "No wrong marks so far."
	default:
		v.Status = plural(v.Dark, "cell", "cells") + " still dark."
	}
	return v
}

func plural(k int, one, more string) string {
	if k == 1 {
		return "1 " + one
	}
	return strconv.Itoa(k) + " " + more
}

// puzzle: the board, and the answer's mark per white cell.
type puzzle struct {
	b   *board
	sol []int8
}

// maxTries bounds the puzzles a maker tries before it gives up (TRIES_MEASURE=1 in lanterns_test.go measures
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
		grid, lamps := gen1(rnd, n)
		b := newBoard(n, grid)
		if !thin(b, rnd, want) || tierOf(b) != want {
			continue
		}
		sol, _, _, _ := solve(b, want)
		if !sameLamps(b, sol, lamps) {
			continue // the solver is sound, so not reached; the tests count the answers
		}
		return &puzzle{b: b, sol: sol}, tries, nil
	}
	return nil, maxTries, errNoPuzzle
}

func sameLamps(b *board, sol []int8, lamps []bool) bool {
	for _, i := range b.whites {
		if (sol[i] == lamp) != lamps[i] {
			return false
		}
	}
	return true
}

// gen1: one random grid with every number, and its lanterns. Black cells in pairs that mirror through the
// centre, about one cell in five; then, in random order, a lantern on every white cell still dark; then each
// black cell gets the count of the lanterns beside it.
func gen1(rnd *rand.Rand, n int) (grid []int8, lamps []bool) {
	grid = make([]int8, n*n)
	for i := range grid {
		grid[i] = white
	}
	for k := n * n / 5; k > 0; {
		i := rnd.IntN(n * n)
		if grid[i] == white {
			grid[i], grid[n*n-1-i] = plain, plain
			k -= 2
		}
	}
	b := newBoard(n, grid)
	lamps = make([]bool, n*n)
	lit := make([]bool, n*n)
	for _, i := range rnd.Perm(n * n) {
		if grid[i] != white || lit[i] {
			continue
		}
		lamps[i], lit[i] = true, true
		for _, j := range b.sight[i] {
			lit[j] = true
		}
	}
	for i, x := range grid {
		if x == white {
			continue
		}
		k := int8(0)
		for _, j := range b.sides[i] {
			if lamps[j] {
				k++
			}
		}
		grid[i] = k
	}
	return grid, lamps
}

// thin takes away numbers, in random order, while the level's tier still solves the puzzle; false when the
// puzzle with every number is not solved at that tier.
func thin(b *board, rnd *rand.Rand, want int) bool {
	if _, _, _, ok := solve(b, want); !ok {
		return false
	}
	nums := slices.Clone(b.nums)
	rnd.Shuffle(len(nums), func(i, j int) { nums[i], nums[j] = nums[j], nums[i] })
	for _, c := range nums {
		k := b.grid[c]
		b.setNum(c, plain)
		if _, _, _, ok := solve(b, want); !ok {
			b.setNum(c, k)
		}
	}
	return true
}

// setNum gives a black cell a number (or plain) and keeps the list of numbered cells in order.
func (b *board) setNum(c int, k int8) {
	b.grid[c] = k
	b.nums = b.nums[:0]
	for i, x := range b.grid {
		if x != white && x != plain {
			b.nums = append(b.nums, i)
		}
	}
}
