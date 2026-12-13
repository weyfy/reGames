// Package beads is the bead puzzle: a square of n by n cells, some holding a black or a white bead. Draw one
// closed string from cell middle to cell middle that never crosses or branches and passes every bead. It need
// not pass every cell. The string turns in a black bead's cell and runs straight through the next cell on both
// sides; it runs straight through a white bead's cell and turns in the cell before it or after it, or both.
//
// Every puzzle has exactly one answer, and logic alone finds it: the generator keeps a puzzle only when the
// solver (rules.go and games/linegrid) marks every piece with named steps. The level is the highest tier it
// needs.
//
// Rules source: a traditional puzzle kind, own generator and solver.
package beads

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"slices"

	"gamespaper/games/linegrid"
	"gamespaper/games/numsquare"
	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "beads", Title: "Beads", Blurb: "One closed string: turn at black, straight at white.", New: newGame, Load: load}
}

// Sizes the game makes. 10 would make a cell smaller than sudoku's; 9 is the largest.
var sizes = []int{6, 8, 9}

type state struct {
	linegrid.Board
	Beads []int8 `json:"beads"` // per cell: 0 none, 1 black, 2 white
	rules *rules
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
		day, rnd = numsquare.Today("beads", o.Size, o.Level)
	}
	p, err := Generate(rnd, o.Size, o.Level)
	for k := 1; o.Today && err == errNoPuzzle && k < todayMakes; k++ {
		p, err = Generate(rnd, o.Size, o.Level) // on from the same stream, so every tablet gets the same
	}
	if err != nil {
		return nil, err
	}
	g := &state{Beads: p.beads, rules: newRules(o.Size, p.beads, o.Level == "easy")}
	g.Start(o.Size, o.Level, day, grids[o.Size], g.rules, make([]int8, grids[o.Size].Pieces()), p.sol)
	return g, nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	n := g.Size
	if !slices.Contains(sizes, n) {
		return nil, kit.Errorf("bad size")
	}
	if len(g.Beads) != n*n {
		return nil, kit.Errorf("bad file")
	}
	for _, b := range g.Beads {
		if b < none || b > white {
			return nil, kit.Errorf("bad bead")
		}
	}
	g.rules = newRules(n, g.Beads, g.Level == "easy")
	if err := g.Board.Load(sizes, grids[n], g.rules, make([]int8, grids[n].Pieces())); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

type view struct {
	linegrid.View
	Beads []int8 `json:"beads"`
	Met   []int  `json:"met"` // beads the string passes as their rule says
	Bad   []int  `json:"bad"` // beads whose rule the marks already break
}

func (g *state) View() any {
	v := view{Beads: g.Beads, Met: []int{}, Bad: []int{}}
	unmet := 0
	for p, b := range g.Beads {
		if b == none {
			continue
		}
		switch {
		case g.rules.Bad(g.Marks, p) != "":
			v.Bad = append(v.Bad, p)
			unmet++
		case g.rules.Holds(g.Marks, p):
			v.Met = append(v.Met, p)
		default:
			unmet++
		}
	}
	left := "Close the string into one loop."
	if unmet > 0 {
		left = linegrid.Plural(unmet, "bead", "beads") + " not kept yet."
	}
	v.View = g.Board.View(left, "The string is closed, but it is not the answer yet.")
	return v
}

// puzzle: the beads, and the answer's mark per piece.
type puzzle struct {
	n     int
	beads []int8
	sol   []int8
}

// first: per tier, the tier of the first round of taking beads away. A round with the tier below is quicker for
// Fair; for Strong a single round with what-ifs takes more beads away, so more loops need them (9 by 9: 27 loops
// a puzzle on average against 39, the slowest of 40 seeds 1.3 s against 2.1 s).
var first = map[int]int{1: 1, 2: 1, 3: 3}

// maxTries bounds the loops a maker tries before it gives up; tests set it lower. Fair on 9 x 9 needs 71 loops
// on average and gave up once in 200 at 400.
var maxTries = 1000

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

// generate draws loops until one gives a puzzle that needs exactly the level's tier, and says how many it drew.
// Per loop: a bead on every cell of the string that can hold one; the loop is dropped when the level's tier can
// not solve that. Then, in random order, a bead goes when the puzzle stays solvable without it (for Fair first
// with the tier below, which is quicker, then with the level's tier; see first).
func generate(rnd *rand.Rand, n int, level string) (*puzzle, int, error) {
	want := numsquare.Levels[level]
	gentle := want == 1
	g := grids[n]
	for tries := 1; tries <= maxTries; tries++ {
		sol := loop(rnd, n, loopShape)
		if sol == nil {
			continue
		}
		beads := allBeads(n, sol)
		start := make([]int8, g.Pieces())
		solves := func(t int) bool {
			_, steps, _, ok := linegrid.Solve(g, newRules(n, beads, gentle), start, t)
			return ok && (!gentle || waySteps(steps) <= gentleWays)
		}
		if !solves(want) {
			continue
		}
		order := rnd.Perm(n * n)
		for t := first[want]; t <= want; t++ {
			for _, i := range order {
				b := beads[i]
				if b == none {
					continue
				}
				beads[i] = none
				if !solves(t) {
					beads[i] = b
				}
			}
		}
		r := newRules(n, beads, gentle)
		if linegrid.TierOf(g, r, start) != want {
			continue
		}
		if got, _, _, _ := linegrid.Solve(g, r, start, want); !slices.Equal(got, sol) {
			continue // the solver is sound, so not reached; the tests count the answers
		}
		return &puzzle{n: n, beads: beads, sol: sol}, tries, nil
	}
	return nil, maxTries, errNoPuzzle
}

// gentleWays: a Gentle puzzle needs at most this many steps "every way of one bead marks this piece the same";
// the maker keeps a bead whose loss would need more. Without the bound Gentle took as many beads away as Fair.
var gentleWays = 3

// waySteps: how many steps "every way of one bead" a solve took.
func waySteps(steps []linegrid.Step) int {
	k := 0
	for _, st := range steps {
		if st.Why == whyWays {
			k++
		}
	}
	return k
}

// allBeads: on every cell of the loop, the bead it can hold: black where it turns and runs straight on through
// both next cells, white where it runs straight and turns in a next cell.
func allBeads(n int, sol []int8) []int8 {
	beads := make([]int8, n*n)
	for p := range beads {
		for _, b := range []int8{black, white} {
			beads[p] = b
			if (&rules{n: n, g: grids[n], beads: beads}).Holds(sol, p) {
				break
			}
			beads[p] = none
		}
	}
	return beads
}

// loop: a random closed string whose straight runs are two to four pieces long, so that a bead fits on every
// cell of it but the middle of a four-piece run: a string that turns in two cells in a row leaves those cells
// without a bead, and other strings fit the same beads. It is the edge of a random patch on a coarser grid whose
// lines lie two or three cells apart, and it passes at least the shape's share of the cells. After maxLoops
// strings that do not fit it gives nil, and the maker takes its next try.
func loop(rnd *rand.Rand, n int, sh shape) []int8 {
	for range maxLoops {
		if sol := coarseLoop(rnd, n, sh); sol != nil && longest(n, sol) <= maxRun && cover(n, sol) >= sh.cover {
			return sol
		}
	}
	return nil
}

// maxLoops bounds the strings loop draws for one try. Over 100000 loops on 9 x 9 it drew 31 on average and 370 at
// most, so the bound never bites in practice and the levels make the same puzzles as without it.
const maxLoops = 2000

// shape: how the loop is drawn. near: in eighths, how often two lines of the coarser grid lie next to each other
// (the string then turns in two cells in a row, where no bead fits). lo, hi: the share of the coarse cells the
// patch takes. cover: the least share of the cells the loop passes, so on 8 x 8 and 9 x 9 it does not shrink to a
// corner of the board.
type shape struct {
	near          int
	lo, hi, cover float64
}

// loopShape: every level draws its loops alike. (Gentle once kept a smaller patch, as its single-bead steps
// alone solve hardly a loop but a rectangle; with the step "every way of one bead" its loops are as free as
// Fair's.)
var loopShape = shape{near: 2, lo: 0.5, hi: 0.8, cover: 0.25}

// cover: the share of the cells the loop passes.
func cover(n int, sol []int8) float64 {
	cells := map[int]bool{}
	for e, m := range sol {
		if m == linegrid.Line {
			cells[grids[n].Ends[e][0]] = true
			cells[grids[n].Ends[e][1]] = true
		}
	}
	return float64(len(cells)) / float64(n*n)
}

// maxRun: the longest straight run of a loop, in pieces. A longer run has two cells in a row with no bead (a
// white bead needs a turn next to it), and the string could jog aside there.
const maxRun = 4

// longest: the longest straight run of the line, in pieces.
func longest(n int, sol []int8) int {
	g, most := grids[n], 0
	for p := 0; p < n*n; p++ {
		for d := 1; d <= 2; d++ {
			k := 0
			for q := p; q >= 0 && g.Side(q, d) >= 0 && sol[g.Side(q, d)] == linegrid.Line; q = g.Step(q, d) {
				k++
			}
			most = max(most, k)
		}
	}
	return most
}

// coarseLoop: one try of loop, or nil.
func coarseLoop(rnd *rand.Rand, n int, sh shape) []int8 {
	ys, xs := spread(rnd, n, sh.near), spread(rnd, n, sh.near)
	cg := linegrid.NewGrid(len(ys), len(xs), "", "", nil)
	coarse := linegrid.PatchLoop(rnd, cg, sh.lo, sh.hi)
	if coarse == nil {
		return nil // PatchLoop gave up
	}
	g := grids[n]
	sol := make([]int8, g.Pieces())
	for e := range sol {
		sol[e] = linegrid.Cross
	}
	for e, m := range coarse {
		if m != linegrid.Line {
			continue
		}
		a, b := cg.Ends[e][0], cg.Ends[e][1]
		r0, c0, r1, c1 := ys[a/cg.C], xs[a%cg.C], ys[b/cg.C], xs[b%cg.C]
		for r := r0; r < r1; r++ {
			sol[g.Down(r, c0)] = linegrid.Line
		}
		for c := c0; c < c1; c++ {
			sol[g.Across(r0, c)] = linegrid.Line
		}
	}
	return sol
}

// spread: the rows (or columns) of the coarser grid: from 0 or 1, two or three apart, inside the board. It ends
// by itself: v grows by one to three each round until the next one would leave the board.
func spread(rnd *rand.Rand, n, near int) []int {
	v := rnd.IntN(2)
	out := []int{v}
	for {
		s := 2 + rnd.IntN(2)
		if rnd.IntN(8) < near {
			s = 1
		}
		if v+s >= n {
			return out
		}
		v += s
		out = append(out, v)
	}
}
