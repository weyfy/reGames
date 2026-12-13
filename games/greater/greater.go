// Package greater is the greater-than puzzle: a square of n by n cells holds the numbers 1 to n, each once in every
// row and every column. A sign between two neighbouring cells says which of the two holds the larger number.
// Some numbers are given.
//
// Every puzzle has exactly one answer, and logic alone finds it: the generator keeps a puzzle only when the
// shared solver (games/numsquare) fills every cell with named steps. The level is the highest tier it needs.
//
// Rules source: a traditional kind of number puzzle with greater-than signs; own generator and solver.
package greater

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"slices"

	"gamespaper/games/numsquare"
	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "greater", Title: "Greater than", Blurb: "Fill the square; the signs say which is larger.", New: newGame, Load: load}
}

// Sizes the game makes.
var sizes = []int{4, 5, 6, 7}

var words = numsquare.Words{Clue: "the signs beside it"}

// The signs. Signs[2*i] stands between cell i and the cell to its right, Signs[2*i+1] between cell i and the
// cell below it; none: no sign; less: cell i holds the smaller number; more: cell i holds the larger.
const (
	none = iota
	less
	more
)

type state struct {
	numsquare.Board
	Signs []int `json:"signs"`
}

type opts struct {
	Size  int    `json:"size"`
	Level string `json:"level"`
	Today bool   `json:"today"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := opts{Size: 4, Level: "easy"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if !slices.Contains(sizes, o.Size) {
		return nil, kit.Errorf("the size is 4, 5, 6 or 7")
	}
	if _, ok := numsquare.Levels[o.Level]; !ok {
		return nil, kit.Errorf("unknown level")
	}
	day := ""
	if o.Today {
		day, rnd = numsquare.Today("greater", o.Size, o.Level)
	}
	p, err := Generate(rnd, o.Size, o.Level)
	if err != nil {
		return nil, err
	}
	g := &state{Signs: p.signs}
	g.Start(o.Size, o.Level, day, p.givens, p.sol, &clues{n: o.Size, signs: p.signs}, words)
	return g, nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	n := g.Size
	if !slices.Contains(sizes, n) || len(g.Signs) != 2*n*n {
		return nil, kit.Errorf("bad size")
	}
	for k, s := range g.Signs {
		if s < none || s > more {
			return nil, kit.Errorf("bad sign")
		}
		if s != none && other(n, k) < 0 {
			return nil, kit.Errorf("a sign off the edge")
		}
	}
	if err := g.Board.Load(sizes, &clues{n: n, signs: g.Signs}, words); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// Act applies one action of the shared board.
func (g *state) Act(raw json.RawMessage) error { return g.Board.Act(raw) }

// other gives the cell on the far side of sign k, or -1 off the edge.
func other(n, k int) int {
	i := k / 2
	if k%2 == 0 {
		if i%n == n-1 {
			return -1
		}
		return i + 1
	}
	if i/n == n-1 {
		return -1
	}
	return i + n
}

// holds: sign s between the numbers a (cell i) and b (its neighbour) is met.
func holds(s int, a, b int8) bool {
	return s == none || (s == less && a < b) || (s == more && a > b)
}

type view struct {
	numsquare.View
	Signs []int `json:"signs"`
	Bad   []int `json:"bad"` // signs between two numbers that do not meet them
}

func (g *state) View() any {
	n := g.Size
	v := view{Signs: g.Signs, Bad: []int{}}
	var breaks []int
	for k, s := range g.Signs {
		if s == none {
			continue
		}
		i, j := k/2, other(n, k)
		a, b := g.Value(i), g.Value(j)
		if a != 0 && b != 0 && !holds(s, a, b) {
			v.Bad = append(v.Bad, k)
			breaks = append(breaks, i, j)
		}
	}
	v.View = g.Board.View(breaks, "A sign between two numbers is not met.")
	return v
}

// puzzle: the signs and given numbers of a square, and its answer.
type puzzle struct {
	n      int
	signs  []int
	givens []int8
	sol    []int8
}

// maxTries bounds the squares a puzzle maker tries before it gives up (TRIES_MEASURE=1 in greater_test.go
// measures the tries); tests set it lower.
var maxTries = 2_000

// errNoPuzzle: the maker reached maxTries. The page shows it, and New starts a fresh try.
var errNoPuzzle = errors.New("could not make a puzzle, try again")

// Generate makes a puzzle of the level.
func Generate(rnd *rand.Rand, n int, level string) (*puzzle, error) {
	p, _, err := generate(rnd, n, level)
	return p, err
}

// generate: a random square with every sign; numbers are given until the level's tiers solve it; then numbers
// and signs go while they still do. The puzzle is kept when the tiers below the level do not solve it. It also
// says how many squares it tried.
func generate(rnd *rand.Rand, n int, level string) (*puzzle, int, error) {
	want := numsquare.Levels[level]
	for tries := 1; tries <= maxTries; tries++ {
		sol := numsquare.Square(rnd, n)
		p := &puzzle{n: n, signs: make([]int, 2*n*n), givens: make([]int8, n*n), sol: sol}
		var all []int
		for k := range p.signs {
			if j := other(n, k); j >= 0 {
				p.signs[k] = less
				if sol[k/2] > sol[j] {
					p.signs[k] = more
				}
				all = append(all, k)
			}
		}
		c := &clues{n: n, signs: p.signs}
		for _, i := range rnd.Perm(n * n) {
			if numsquare.Solves(n, c, p.givens, want) {
				break
			}
			p.givens[i] = sol[i]
		}
		// The given numbers go first, in random order, while the tiers still solve the puzzle; then the signs.
		for _, i := range rnd.Perm(n * n) {
			if p.givens[i] != 0 {
				p.givens[i] = 0
				if !numsquare.Solves(n, c, p.givens, want) {
					p.givens[i] = sol[i]
				}
			}
		}
		for _, x := range rnd.Perm(len(all)) {
			k := all[x]
			s := p.signs[k]
			p.signs[k] = none
			if !numsquare.Solves(n, c, p.givens, want) {
				p.signs[k] = s
			}
		}
		if want == 1 || !numsquare.Solves(n, c, p.givens, want-1) {
			return p, tries, nil
		}
	}
	return nil, maxTries, errNoPuzzle
}
