// Package railway is the railway puzzle: a square of n by n cells with two gates, A and B, at its edge. Lay one
// track from gate A to gate B, cell by cell, straight or curving, that never crosses or branches. The numbers at
// the edge count the cells with track in each row and column; some pieces of track are given.
//
// Every puzzle has exactly one answer, and logic alone finds it: the generator keeps a puzzle only when the
// solver (rules.go and games/linegrid) marks every piece with named steps. The level is the highest tier it
// needs.
//
// Rules source: a traditional puzzle kind, own generator and solver.
package railway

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
	return kit.Def{ID: "railway", Title: "Railway", Blurb: "One track from A to B; numbers count the cells.", New: newGame, Load: load}
}

// Sizes the game makes; at 8 the cell and the numbers at the edge still fit a sudoku cell's size.
var sizes = []int{6, 7, 8}

// The shapes of a given cell: its two pieces, as directions (0 up, 1 right, 2 down, 3 left).
var shapes = [7][2]int{{}, {1, 3}, {0, 2}, {0, 1}, {1, 2}, {2, 3}, {3, 0}}

type state struct {
	linegrid.Board
	Count []int8 `json:"count"` // cells with track: per row, then per column
	Gates [2]int `json:"gates"` // the edge sides of gate A and gate B (see outCells)
	Shown []int8 `json:"shown"` // per cell: the shape of a given piece of track (1 to 6), or 0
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
		return nil, kit.Errorf("the size is 6, 7 or 8")
	}
	if _, ok := numsquare.Levels[o.Level]; !ok {
		return nil, kit.Errorf("unknown level")
	}
	day := ""
	if o.Today {
		day, rnd = numsquare.Today("railway", o.Size, o.Level)
	}
	p, err := Generate(rnd, o.Size, o.Level)
	for k := 1; o.Today && err == errNoPuzzle && k < todayMakes; k++ {
		p, err = Generate(rnd, o.Size, o.Level) // on from the same stream, so every tablet gets the same
	}
	if err != nil {
		return nil, err
	}
	g := &state{Count: p.count, Gates: p.gates, Shown: p.shown, rules: newRules(o.Size, p.count, p.gates)}
	given, _ := givens(o.Size, p.gates, p.shown)
	g.Start(o.Size, o.Level, day, grids[o.Size], g.rules, given, p.sol)
	return g, nil
}

// givens: the given marks of a puzzle: the gates' pieces track, the rest of the edge empty, and each shown
// cell's four pieces. ok false when they do not fit together (a shown piece leaves the board where no gate is,
// or two cells disagree on the piece between them).
func givens(n int, gates [2]int, shown []int8) ([]int8, bool) {
	g := grids[n]
	m := make([]int8, g.Pieces())
	for k := 0; k < 4*n; k++ {
		m[outPiece(g, k)] = linegrid.Cross
	}
	for _, k := range gates {
		m[outPiece(g, k)] = linegrid.Line
	}
	for p, sh := range shown {
		if sh == 0 {
			continue
		}
		for d := 0; d < 4; d++ {
			want := linegrid.Cross
			if shapes[sh][0] == d || shapes[sh][1] == d {
				want = linegrid.Line
			}
			e := side(g, p, d)
			if g.IsExtra(e) {
				if m[e] != want {
					return nil, false
				}
				continue
			}
			if m[e] != linegrid.Open && m[e] != want {
				return nil, false
			}
			m[e] = want
		}
	}
	return m, true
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
	if len(g.Count) != 2*n || len(g.Shown) != n*n {
		return nil, kit.Errorf("bad file")
	}
	for _, k := range g.Count {
		if k < 0 || int(k) > n {
			return nil, kit.Errorf("bad number")
		}
	}
	for _, k := range g.Gates {
		if k < 0 || k >= 4*n {
			return nil, kit.Errorf("a gate is not at the edge")
		}
	}
	if outCells(n)[g.Gates[0]] == outCells(n)[g.Gates[1]] {
		return nil, kit.Errorf("the gates share a cell")
	}
	for _, sh := range g.Shown {
		if sh < 0 || int(sh) >= len(shapes) {
			return nil, kit.Errorf("bad piece")
		}
	}
	given, ok := givens(n, g.Gates, g.Shown)
	if !ok {
		return nil, kit.Errorf("the given pieces do not fit")
	}
	g.rules = newRules(n, g.Count, g.Gates)
	if err := g.Board.Load(sizes, grids[n], g.rules, given); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

type view struct {
	linegrid.View
	Count []int8 `json:"count"`
	Gates [2]int `json:"gates"`
	Met   []int  `json:"met"` // rows and columns (from n on) with exactly their count of cells with track
	Bad   []int  `json:"bad"` // rows and columns with too many, or too few cells left that can hold track
}

func (g *state) View() any {
	v := view{Count: g.Count, Gates: g.Gates, Met: []int{}, Bad: []int{}}
	lines, opens := g.rules.points(g.Marks)
	unmet := 0
	for l, k := range g.Count {
		has, can := g.rules.tally(lines, opens, l)
		switch {
		case has > int(k) || can < int(k):
			v.Bad = append(v.Bad, l)
			unmet++
		case has == int(k):
			v.Met = append(v.Met, l)
		default:
			unmet++
		}
	}
	left := "Lay one track from gate A to gate B."
	if unmet > 0 {
		left = linegrid.Plural(unmet, "number", "numbers") + " not met yet."
	}
	v.View = g.Board.View(left, "The track connects the gates, but it is not the answer yet.")
	return v
}

// puzzle: the counts, the gates, the shown cells, and the answer's mark per piece.
type puzzle struct {
	n     int
	count []int8
	gates [2]int
	shown []int8
	sol   []int8
}

// maxTries bounds the tracks a maker tries before it gives up; tests set it lower.
var maxTries = 200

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

// generate draws tracks until one gives a puzzle that needs exactly the level's tier, and says how many it drew.
// Per track: the counts; given cells of the track, one at a time in random order, until the level's tier solves
// the puzzle; then, in random order, a given cell goes when the level's tier still solves it without (first
// with the tier below, which is quicker). At least one given cell stays.
func generate(rnd *rand.Rand, n int, level string) (*puzzle, int, error) {
	want := numsquare.Levels[level]
	g := grids[n]
	for tries := 1; tries <= maxTries; tries++ {
		sol, gates := track(rnd, n)
		if sol == nil {
			continue
		}
		r := newRules(n, counts(n, sol), gates)
		shape := shapesOf(n, sol)
		shown := make([]int8, n*n)
		solves := func(t int) bool {
			given, _ := givens(n, gates, shown)
			_, _, _, ok := linegrid.Solve(g, r, given, t)
			return ok
		}
		order := rnd.Perm(n * n)
		for _, p := range order {
			if solves(want) {
				break
			}
			shown[p] = shape[p]
		}
		if !solves(want) {
			continue
		}
		for t := max(1, want-1); t <= want; t++ {
			for _, p := range order {
				if sh := shown[p]; sh != 0 {
					shown[p] = 0
					if !solves(t) {
						shown[p] = sh
					}
				}
			}
		}
		if !slices.ContainsFunc(shown, func(sh int8) bool { return sh != 0 }) {
			// Some piece is always given: a cell of the track that is no gate's.
			for _, p := range order {
				if shape[p] != 0 && p != outCells(n)[gates[0]] && p != outCells(n)[gates[1]] {
					shown[p] = shape[p]
					break
				}
			}
		}
		given, _ := givens(n, gates, shown)
		if linegrid.TierOf(g, r, given) != want {
			continue
		}
		if got, _, _, _ := linegrid.Solve(g, r, given, want); !slices.Equal(got, sol) {
			continue // the solver is sound, so not reached; the tests count the answers
		}
		return &puzzle{n: n, count: r.count, gates: gates, shown: shown, sol: sol}, tries, nil
	}
	return nil, maxTries, errNoPuzzle
}

// counts: per row, then per column, the cells of marks with track.
func counts(n int, marks []int8) []int8 {
	r := &rules{n: n, g: grids[n]}
	lines, opens := r.points(marks)
	out := make([]int8, 2*n)
	for l := range out {
		has, _ := r.tally(lines, opens, l)
		out[l] = int8(has)
	}
	return out
}

// shapesOf: per cell, the shape of the track in marks, or 0.
func shapesOf(n int, marks []int8) []int8 {
	g := grids[n]
	out := make([]int8, n*n)
	for p := range out {
		var ds []int
		for d := 0; d < 4; d++ {
			if marks[side(g, p, d)] == linegrid.Line {
				ds = append(ds, d)
			}
		}
		if len(ds) != 2 {
			continue
		}
		for k, sh := range shapes {
			if k > 0 && (sh == [2]int{ds[0], ds[1]} || sh == [2]int{ds[1], ds[0]}) {
				out[p] = int8(k)
			}
		}
	}
	return out
}

// track: a random track from one edge side to another through between two fifths and two thirds of the cells,
// as marks, and its gates. It walks from a random edge cell to a random free neighbour (straight on more
// often than not), never back onto itself, and stops at an edge cell once long enough; a walk that gets stuck
// starts again. After maxWalks walks that get stuck it gives nil, and the maker takes its next try.
func track(rnd *rand.Rand, n int) ([]int8, [2]int) {
	m, gates, _ := walk(rnd, n, 2*n*n/5, 2*n*n/3)
	return m, gates
}

// maxWalks bounds the walks track makes for one track. Over 100,000 tracks of each size it made 61 at most
// (8 x 8; 2.5 to 5.1 on average), so the bound never bites in practice and the maker makes the same puzzles as
// without it.
const maxWalks = 1000

// walk is track with the least and most cells of the track; it also says how many walks it made.
func walk(rnd *rand.Rand, n, least, most int) ([]int8, [2]int, int) {
	g := grids[n]
	for k := 1; k <= maxWalks; k++ {
		a := rnd.IntN(4 * n)
		p := outCells(n)[a]
		path := []int{p}
		used := make([]bool, n*n)
		used[p] = true
		d := (outDir(n, a) + 2) % 4 // in from the gate
		goal := least + rnd.IntN(most-least+1)
		for len(path) < most {
			if len(path) >= goal {
				if b := edgeSide(rnd, n, p, a); b >= 0 {
					return marksOf(g, path, a, b), [2]int{a, b}, k
				}
			}
			var next []int
			for _, nd := range []int{d, d, (d + 1) % 4, (d + 3) % 4} {
				if q := g.Step(p, nd); q >= 0 && !used[q] {
					next = append(next, nd)
				}
			}
			if len(next) == 0 {
				break
			}
			d = next[rnd.IntN(len(next))]
			p = g.Step(p, d)
			used[p] = true
			path = append(path, p)
		}
	}
	return nil, [2]int{}, maxWalks
}

// edgeSide: an edge side of cell p (not gate a's cell), or -1.
func edgeSide(rnd *rand.Rand, n, p, a int) int {
	if p == outCells(n)[a] {
		return -1
	}
	var ks []int
	for k, q := range outCells(n) {
		if q == p {
			ks = append(ks, k)
		}
	}
	if len(ks) == 0 {
		return -1
	}
	return ks[rnd.IntN(len(ks))]
}

// marksOf: the marks of a track through the cells of path, from edge side a to edge side b.
func marksOf(g *linegrid.Grid, path []int, a, b int) []int8 {
	m := make([]int8, g.Pieces())
	for e := range m {
		m[e] = linegrid.Cross
	}
	m[outPiece(g, a)], m[outPiece(g, b)] = linegrid.Line, linegrid.Line
	for k := 1; k < len(path); k++ {
		m[g.Between(path[k-1], path[k])] = linegrid.Line
	}
	return m
}
