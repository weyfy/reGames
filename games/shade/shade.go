// Package shade is the shade puzzle: a square of n by n numbers. Black out cells so that no number shows
// twice in a row or a column among the white cells. Two black cells never touch at a side, the white cells hang
// together, and a black cell hides a number that stays white elsewhere in its row or column.
//
// Every puzzle has exactly one answer, and logic alone finds it: the generator keeps a puzzle only when the
// solver (solver.go) marks every cell with named steps. The level is the highest tier it needs.
//
// Rules source: a traditional kind of shading puzzle; own generator and solver.
package shade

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
	return kit.Def{ID: "shade", Title: "Shade", Blurb: "Black out repeats; the white cells stay in one piece.", New: newGame, Load: load}
}

// Sizes the game makes. 10 would make a cell smaller than sudoku's; 8 is the largest.
var sizes = []int{5, 6, 8}

const maxSize = 8

// undo is one change, undone by restoring the mark of cell I.
type undo struct {
	I   int  `json:"i"`
	Was int8 `json:"mark"`
}

type state struct {
	Size     int    `json:"size"`
	Level    string `json:"level"`
	Day      string `json:"day,omitempty"`
	Nums     []int8 `json:"nums"`
	Marks    []int8 `json:"marks"` // open, black or white (a ring)
	Undo     []undo `json:"undo"`
	Checked  bool   `json:"checked"`
	Mistakes int    `json:"mistakes"`
	Hints    int    `json:"hints"`
	sol      []int8 // black or white per cell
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
		return nil, kit.Errorf("the size is 5, 6 or 8")
	}
	if _, ok := numsquare.Levels[o.Level]; !ok {
		return nil, kit.Errorf("unknown level")
	}
	day := ""
	if o.Today {
		day, rnd = numsquare.Today("shade", o.Size, o.Level)
	}
	p, err := Generate(rnd, o.Size, o.Level)
	if err != nil {
		return nil, err
	}
	n := o.Size
	return &state{Size: n, Level: o.Level, Day: day, Nums: p.nums, Marks: make([]int8, n*n), Undo: []undo{}, sol: p.sol}, nil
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
	for i := range g.Nums {
		if g.Nums[i] < 1 || int(g.Nums[i]) > n || g.Marks[i] < open || g.Marks[i] > white {
			return nil, kit.Errorf("bad cell")
		}
	}
	for _, u := range g.Undo {
		if u.I < 0 || u.I >= n*n || u.Was < open || u.Was > white {
			return nil, kit.Errorf("bad step")
		}
	}
	sol, _, got, ok := solve(n, g.Nums, 3)
	if !ok || tierOf(n, g.Nums) != tier || got > tier {
		return nil, kit.Errorf("the puzzle is not one of this level with one answer")
	}
	g.sol = sol
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// Answer: black or white per cell, the one answer.
func (g *state) Answer() []int8 { return g.sol }

// Solved: the black cells are the answer's; the white ones need no ring.
func (g *state) Solved() bool {
	for i, m := range g.Marks {
		if (m == black) != (g.sol[i] == black) {
			return false
		}
	}
	return true
}

type cellMark struct{ I, M int }

// Act applies one action: mark (M: 0 open, 1 black, 2 a white ring), undo, check or hint. A refused action
// changes nothing: the mark of the last hint stays.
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
		if p.I < 0 || p.I >= n*n || p.M < int(open) || p.M > int(white) {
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
				return i, open, "This cell stays white in the answer, so the black goes."
			}
			return i, open, "This cell goes black in the answer, so the ring goes."
		}
		right[i] = m
	}
	s := newSolver(g.Size, g.Nums, right)
	s.maxIfs = noLimit
	s.settle(3)
	for _, st := range s.steps {
		return st.I, st.M, reason(g.Size, g.Nums, st)
	}
	// The solver finds the answer of its level from no marks, and right marks only help it. Not reached, but a
	// hint never fails: the first black cell not yet black.
	for i, m := range right {
		if g.sol[i] == black && m != black {
			return i, black, reasons[whyIfWhite]
		}
	}
	return 0, open, ""
}

type view struct {
	Size     int    `json:"size"`
	Level    string `json:"level"`
	Day      string `json:"day"`
	Nums     []int8 `json:"nums"`
	Marks    []int8 `json:"marks"`
	Clash    []int  `json:"clash"` // cells that break a rule: black cells that touch, a number twice in white rings
	Wrong    []int  `json:"wrong"` // after Check: marks that differ from the answer
	Off      []int  `json:"off"`   // the same, always (the setting "mark wrong numbers at once")
	Repeats  int    `json:"repeats"`
	Split    bool   `json:"split"` // the black cells cut the other cells apart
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
	v := view{Size: n, Level: g.Level, Day: g.Day, Nums: g.Nums, Marks: g.Marks, Clash: []int{}, Wrong: []int{},
		Off: []int{}, Solved: g.Solved(), CanUndo: len(g.Undo) > 0, Checked: g.Checked,
		Mistakes: min(g.Mistakes+g.Hints, numsquare.MaxCount), Hints: g.Hints, Hint: g.hint - 1, Why: g.why,
		Record: strconv.Itoa(n) + g.Level}
	touch, twice := false, false
	for i, m := range g.Marks {
		clash := false
		switch m {
		case black:
			for _, j := range sides[n][i] {
				if g.Marks[j] == black {
					clash, touch = true, true
				}
			}
		case white:
			for _, j := range peers[n][i] {
				if g.Marks[j] == white && g.Nums[j] == g.Nums[i] {
					clash, twice = true, true
				}
			}
		}
		if clash {
			v.Clash = append(v.Clash, i)
		}
		if m != open && m != g.sol[i] {
			v.Off = append(v.Off, i)
			if g.Checked {
				v.Wrong = append(v.Wrong, i)
			}
		}
	}
	// Repeats: numbers that still show twice in a line among the cells not black.
	for k := 0; k < n; k++ {
		for _, col := range []bool{false, true} {
			var seen uint16
			var twiceHere uint16
			for _, i := range lineCells(n, k*(n+1), col) {
				if g.Marks[i] != black {
					b := uint16(1) << g.Nums[i]
					twiceHere |= seen & b
					seen |= b
				}
			}
			for ; twiceHere != 0; twiceHere &= twiceHere - 1 {
				v.Repeats++
			}
		}
	}
	s := &solver{n: n, nums: g.Nums, st: g.Marks}
	v.Split = s.cuts(-1)
	switch {
	case v.Solved:
		v.Status = "Solved."
	case touch:
		v.Status = "Two black cells touch."
	case twice:
		v.Status = "A number shows twice in white rings."
	case v.Split:
		v.Status = "The black cells cut the white cells apart."
	case g.Checked && len(v.Wrong) > 0:
		v.Status = plural(len(v.Wrong), "mark is", "marks are") + " wrong."
	case g.Checked:
		v.Status = "No wrong marks so far."
	default:
		v.Status = plural(v.Repeats, "repeat", "repeats") + " left in the lines."
	}
	return v
}

func plural(k int, one, more string) string {
	if k == 1 {
		return "1 " + one
	}
	return strconv.Itoa(k) + " " + more
}

// puzzle: the numbers, and the answer's colour per cell.
type puzzle struct {
	n    int
	nums []int8
	sol  []int8
}

// maxTries bounds the puzzles a maker tries before it gives up (TRIES_MEASURE=1 in shade_test.go measures
// the tries); tests set it lower.
var maxTries = 2_000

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
		nums, sol := gen1(rnd, n)
		if tierOf(n, nums) == want {
			if got, _, _, _ := solve(n, nums, want); !slices.Equal(got, sol) {
				continue // the solver is sound, so not reached; the tests count the answers
			}
			return &puzzle{n: n, nums: nums, sol: sol}, tries, nil
		}
	}
	return nil, maxTries, errNoPuzzle
}

// gen1: one random puzzle and its answer, of no set level. A random square of numbers; in random order, every
// cell goes black that touches no black cell and leaves the other cells joined; then each black cell's number
// becomes a copy of a white number in its row or column. (Fewer black cells give fewer puzzles at every level
// and none at all of size 8 in 300 draws: the probe of 2026-12-10.)
func gen1(rnd *rand.Rand, n int) (nums, sol []int8) {
	nums = numsquare.Square(rnd, n)
	sol = make([]int8, n*n)
	for i := range sol {
		sol[i] = white
	}
	s := &solver{n: n, nums: nums, st: sol}
	for _, i := range rnd.Perm(n * n) {
		if slices.ContainsFunc(sides[n][i], func(j int) bool { return sol[j] == black }) {
			continue
		}
		if !s.cuts(i) {
			sol[i] = black
		}
	}
	for i, m := range sol {
		if m != black {
			continue
		}
		var from []int8
		for _, j := range peers[n][i] {
			if sol[j] == white {
				from = append(from, nums[j])
			}
		}
		nums[i] = from[rnd.IntN(len(from))]
	}
	return nums, sol
}
