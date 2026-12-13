// Package skyline is the skyline puzzle: a square of n by n cells holds towers of the heights 1 to n, each height
// once in every row and every column. A number at the edge says how many towers you see from there, looking
// along the line: a taller tower hides every lower one behind it. Some edges show no number; some towers are
// given.
//
// Every puzzle has exactly one answer, and logic alone finds it: the generator keeps a puzzle only when the
// shared solver (games/numsquare) fills every cell with named steps. The level is the highest tier it needs.
//
// Rules source: a traditional kind of number puzzle with sight lines; own generator and solver.
package skyline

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
	return kit.Def{ID: "skyline", Title: "Skyline", Blurb: "Build towers; the edge says how many you see.", New: newGame, Load: load}
}

// Sizes the game makes.
var sizes = []int{4, 5, 6}

var words = numsquare.Words{Clue: "the edge numbers"}

type state struct {
	numsquare.Board
	// Edges: the numbers at the edge, 0 for none: the top from left to right, then the bottom, the left from top
	// to bottom, then the right.
	Edges []int `json:"edges"`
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
		return nil, kit.Errorf("the size is 4, 5 or 6")
	}
	if _, ok := numsquare.Levels[o.Level]; !ok {
		return nil, kit.Errorf("unknown level")
	}
	day := ""
	if o.Today {
		day, rnd = numsquare.Today("skyline", o.Size, o.Level)
	}
	p, err := Generate(rnd, o.Size, o.Level)
	if err != nil {
		return nil, err
	}
	g := &state{Edges: p.edges}
	g.Start(o.Size, o.Level, day, p.givens, p.sol, &clues{n: o.Size, edges: p.edges}, words)
	return g, nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	n := g.Size
	if !slices.Contains(sizes, n) || len(g.Edges) != 4*n {
		return nil, kit.Errorf("bad size")
	}
	for _, e := range g.Edges {
		if e < 0 || e > n {
			return nil, kit.Errorf("bad edge number")
		}
	}
	if err := g.Board.Load(sizes, &clues{n: n, edges: g.Edges}, words); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// Act applies one action of the shared board.
func (g *state) Act(raw json.RawMessage) error { return g.Board.Act(raw) }

// maxSize: the largest size.
const maxSize = 6

// lineCache: per size, the cells of each edge's line.
var lineCache [maxSize + 1][][]int

func init() {
	for _, n := range sizes {
		for e := 0; e < 4*n; e++ {
			lineCache[n] = append(lineCache[n], makeLine(n, e))
		}
	}
}

// line gives the cells of edge number e, from that edge inward.
func line(n, e int) []int { return lineCache[n][e] }

func makeLine(n, e int) []int {
	out := make([]int, n)
	k := e % n
	for d := range out {
		switch e / n {
		case 0: // top: column k, downward
			out[d] = d*n + k
		case 1: // bottom: column k, upward
			out[d] = (n-1-d)*n + k
		case 2: // left: row k, rightward
			out[d] = k*n + d
		default: // right: row k, leftward
			out[d] = k*n + n - 1 - d
		}
	}
	return out
}

// seen counts the towers seen along vals, from its start.
func seen(vals []int8) int {
	top, c := int8(0), 0
	for _, v := range vals {
		if v > top {
			top, c = v, c+1
		}
	}
	return c
}

type view struct {
	numsquare.View
	Edges []int `json:"edges"`
	Bad   []int `json:"bad"` // edge numbers that a full line does not meet
}

func (g *state) View() any {
	n := g.Size
	v := view{Edges: g.Edges, Bad: []int{}}
	vals := make([]int8, n)
	for e, want := range g.Edges {
		full := true
		for d, i := range line(n, e) {
			vals[d] = g.Value(i)
			full = full && vals[d] != 0
		}
		if want != 0 && full && seen(vals) != want {
			v.Bad = append(v.Bad, e)
		}
	}
	v.View = g.Board.View(nil, "")
	if len(v.Bad) > 0 && !v.Solved && v.Status != "A number repeats in a line." {
		v.Status = "An edge number is not met."
	}
	return v
}

// puzzle: the edge numbers and given towers of a square, and its answer.
type puzzle struct {
	n      int
	edges  []int
	givens []int8
	sol    []int8
}

// maxTries bounds the squares a puzzle maker tries before it gives up (TRIES_MEASURE=1 in skyline_test.go
// measures the tries); tests set it lower.
var maxTries = 2_000

// errNoPuzzle: the maker reached maxTries. The page shows it, and New starts a fresh try.
var errNoPuzzle = errors.New("could not make a puzzle, try again")

// Generate makes a puzzle of the level.
func Generate(rnd *rand.Rand, n int, level string) (*puzzle, error) {
	p, _, err := generate(rnd, n, level)
	return p, err
}

// generate: a random square with every edge number; towers are given until the level's tiers solve it; then
// towers and edge numbers go while they still do. The puzzle is kept when the tiers below the
// level do not solve it. It also says how many squares it tried.
func generate(rnd *rand.Rand, n int, level string) (*puzzle, int, error) {
	want := numsquare.Levels[level]
	for tries := 1; tries <= maxTries; tries++ {
		sol := numsquare.Square(rnd, n)
		p := &puzzle{n: n, edges: make([]int, 4*n), givens: make([]int8, n*n), sol: sol}
		vals := make([]int8, n)
		for e := range p.edges {
			for d, i := range line(n, e) {
				vals[d] = sol[i]
			}
			p.edges[e] = seen(vals)
		}
		c := &clues{n: n, edges: p.edges}
		for _, i := range rnd.Perm(n * n) {
			if numsquare.Solves(n, c, p.givens, want) {
				break
			}
			p.givens[i] = sol[i]
		}
		// The given towers go first, in random order, while the tiers still solve the puzzle; then the edge
		// numbers. So the edge numbers carry the puzzle, and the towers that stay are the ones it needs.
		for _, i := range rnd.Perm(n * n) {
			if p.givens[i] != 0 {
				p.givens[i] = 0
				if !numsquare.Solves(n, c, p.givens, want) {
					p.givens[i] = sol[i]
				}
			}
		}
		for _, e := range rnd.Perm(4 * n) {
			k := p.edges[e]
			p.edges[e] = 0
			if !numsquare.Solves(n, c, p.givens, want) {
				p.edges[e] = k
			}
		}
		if !slices.ContainsFunc(p.edges, func(k int) bool { return k != 0 }) {
			continue
		}
		if want == 1 || !numsquare.Solves(n, c, p.givens, want-1) {
			return p, tries, nil
		}
	}
	return nil, maxTries, errNoPuzzle
}
