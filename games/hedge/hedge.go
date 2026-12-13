// Package hedge is the hedge puzzle: a square of n by n cells with dots at their corners. Draw one closed hedge
// along the sides of the cells, from dot to dot, that never crosses or branches. A number in a cell says how
// many of its four sides are hedge.
//
// Every puzzle has exactly one answer, and logic alone finds it: the generator keeps a puzzle only when the
// solver (rules.go and games/linegrid) marks every piece with named steps. The level is the highest tier it
// needs.
//
// Rules source: a traditional puzzle kind, own generator and solver.
package hedge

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
	return kit.Def{ID: "hedge", Title: "Hedge", Blurb: "One closed hedge; each number counts its sides.", New: newGame, Load: load}
}

// Sizes the game makes. 10 would make a cell smaller than sudoku's; 9 is the largest.
var sizes = []int{5, 7, 9}

type state struct {
	linegrid.Board
	Clues []int8 `json:"clues"` // per cell: 0 to 3, or -1 for none
	rules *rules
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
		return nil, kit.Errorf("the size is 5, 7 or 9")
	}
	if _, ok := numsquare.Levels[o.Level]; !ok {
		return nil, kit.Errorf("unknown level")
	}
	day := ""
	if o.Today {
		day, rnd = numsquare.Today("hedge", o.Size, o.Level)
	}
	p, err := Generate(rnd, o.Size, o.Level)
	for k := 1; o.Today && err == errNoPuzzle && k < todayMakes; k++ {
		p, err = Generate(rnd, o.Size, o.Level) // on from the same stream, so every tablet gets the same
	}
	if err != nil {
		return nil, err
	}
	g := &state{Clues: p.clues, rules: newRules(o.Size, p.clues)}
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
	if len(g.Clues) != n*n {
		return nil, kit.Errorf("bad file")
	}
	for _, k := range g.Clues {
		if k < none || k > 3 {
			return nil, kit.Errorf("bad number")
		}
	}
	g.rules = newRules(n, g.Clues)
	if err := g.Board.Load(sizes, grids[n], g.rules, make([]int8, grids[n].Pieces())); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

type view struct {
	linegrid.View
	Clues []int8 `json:"clues"`
	Met   []int  `json:"met"` // numbers with exactly their count of sides; a 0 only once all four are crossed
	Bad   []int  `json:"bad"` // numbers with too many sides, or too few left to reach their count
}

func (g *state) View() any {
	v := view{Clues: g.Clues, Met: []int{}, Bad: []int{}}
	unmet := 0
	solved := g.Board.Solved()
	for i, k := range g.Clues {
		if k == none {
			continue
		}
		lines, opens := g.rules.count(g.Marks, i)
		switch {
		case lines > int(k) || lines+opens < int(k):
			v.Bad = append(v.Bad, i)
			unmet++
		case lines == int(k):
			// A 0 has its count from the start: it shows met only once its sides are all crossed,
			// or the puzzle is solved, so it does not read as done too early.
			if k > 0 || opens == 0 || solved {
				v.Met = append(v.Met, i)
			}
		default:
			unmet++
		}
	}
	left := "Close the hedge into one loop."
	if unmet > 0 {
		left = linegrid.Plural(unmet, "number", "numbers") + " not met yet."
	}
	v.View = g.Board.View(left, "The hedge is closed, but it is not the answer yet.")
	return v
}

// puzzle: the numbers, and the answer's mark per piece.
type puzzle struct {
	n     int
	clues []int8
	sol   []int8
}

// maxTries bounds the puzzles a maker tries before it gives up; tests set it lower.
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

// generate draws loops until one gives a puzzle that needs exactly the level's tier, and says how many it drew.
// Per loop: every cell's number; then, in random order, a number goes when the level's tier still solves the
// puzzle without it (first with the tier below, which is quicker, then with the level's tier).
func generate(rnd *rand.Rand, n int, level string) (*puzzle, int, error) {
	want := numsquare.Levels[level]
	g := grids[n]
	for tries := 1; tries <= maxTries; tries++ {
		sol := loop(rnd, n)
		if sol == nil {
			continue // PatchLoop gave up
		}
		clues := make([]int8, n*n)
		for i := range clues {
			lines, _ := (&rules{n: n, g: g}).count(sol, i)
			clues[i] = int8(lines)
		}
		order := rnd.Perm(n * n)
		for t := max(1, want-1); t <= want; t++ {
			for _, i := range order {
				k := clues[i]
				if k == none {
					continue
				}
				clues[i] = none
				if _, _, _, ok := linegrid.Solve(g, newRules(n, clues), make([]int8, g.Pieces()), t); !ok {
					clues[i] = k
				}
			}
		}
		r := newRules(n, clues)
		start := make([]int8, g.Pieces())
		if linegrid.TierOf(g, r, start) != want {
			continue
		}
		if got, _, _, _ := linegrid.Solve(g, r, start, want); !slices.Equal(got, sol) {
			continue // the solver is sound, so not reached; the tests count the answers
		}
		return &puzzle{n: n, clues: clues, sol: sol}, tries, nil
	}
	return nil, maxTries, errNoPuzzle
}

// loop: a random closed hedge, the edge of a random patch of a third to three fifths of the cells
// (linegrid.PatchLoop).
func loop(rnd *rand.Rand, n int) []int8 { return linegrid.PatchLoop(rnd, grids[n], 1.0/3, 3.0/5) }
