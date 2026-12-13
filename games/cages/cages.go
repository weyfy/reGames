// Package cages is the cages puzzle: a square of n by n cells; each row and each column holds the numbers 1 to n
// once. Thick lines cut the square into cages. Each cage shows a result and a sign: its numbers give the result
// by that sign. A cage with − or ÷ has two cells, in either order. A cage of one cell shows its number.
//
// Every puzzle has exactly one answer, and logic alone finds it: the generator keeps a puzzle only when the
// shared solver (games/numsquare) fills every cell with named steps. The level is the highest tier it needs.
//
// Rules source: a traditional kind of number puzzle with cages and sums; own generator and solver.
package cages

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"slices"
	"strconv"

	"gamespaper/games/numsquare"
	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "cages", Title: "Cages", Blurb: "Fill the square so each cage makes its result.", New: newGame, Load: load}
}

// Sizes the game makes.
var sizes = []int{4, 5, 6}

var words = numsquare.Words{Clue: "its cage"}

// The signs as a save keeps them; "" is a cage of one cell.
const (
	opAdd = "+"
	opSub = "-"
	opMul = "*"
	opDiv = "/"
	opOne = ""
)

// maxCage: the most cells in one cage; maxResult: the largest result a cage shows (three digits fit the corner).
const (
	maxCage   = 4
	maxResult = 999
)

type cage struct {
	Cells []int  `json:"cells"` // in order; the first is the cage's top left, where the label goes
	Op    string `json:"op"`
	Res   int    `json:"res"`
}

type state struct {
	numsquare.Board
	Cages []cage `json:"cages"`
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
		day, rnd = numsquare.Today("cages", o.Size, o.Level)
	}
	p, err := Generate(rnd, o.Size, o.Level)
	if err != nil {
		return nil, err
	}
	g := &state{Cages: p.cages}
	g.Start(o.Size, o.Level, day, p.givens(), p.sol, p.clues(), words)
	return g, nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	n := g.Size
	if !slices.Contains(sizes, n) || len(g.Givens) != n*n || len(g.Cages) > n*n {
		return nil, kit.Errorf("bad size")
	}
	p := &puzzle{n: n, cages: g.Cages}
	if err := p.check(); err != nil {
		return nil, err
	}
	if !slices.Equal(p.givens(), g.Givens) {
		return nil, kit.Errorf("the given numbers are not the puzzle's")
	}
	if err := g.Board.Load(sizes, p.clues(), words); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// puzzle: the cages of a square, and its answer when the generator made it.
type puzzle struct {
	n     int
	cages []cage
	sol   []int8
}

// check: every cage lies on the board, holds 1 to 4 cells in order that hang together, and every cell is in one
// cage; the sign fits the cage's size and the result can be made.
func (p *puzzle) check() error {
	n := p.n
	seen := make([]bool, n*n)
	for _, c := range p.cages {
		k := len(c.Cells)
		if k < 1 || k > maxCage || c.Res < 1 || c.Res > maxResult {
			return kit.Errorf("bad cage")
		}
		for x, i := range c.Cells {
			if i < 0 || i >= n*n {
				return kit.Errorf("a cage over the edge")
			}
			if x > 0 && i <= c.Cells[x-1] {
				return kit.Errorf("cage cells out of order") // a cage lists its cells from the top left, each once
			}
			if seen[i] {
				return kit.Errorf("two cages share a cell")
			}
			seen[i] = true
		}
		switch {
		case k == 1 && (c.Op != opOne || c.Res > n):
			return kit.Errorf("bad cage of one")
		case k == 2 && c.Op != opAdd && c.Op != opSub && c.Op != opMul && c.Op != opDiv:
			return kit.Errorf("bad sign")
		case k > 2 && c.Op != opAdd && c.Op != opMul:
			return kit.Errorf("bad sign")
		}
		if !joined(n, c.Cells) {
			return kit.Errorf("a cage falls apart")
		}
	}
	for _, s := range seen {
		if !s {
			return kit.Errorf("a cell is in no cage")
		}
	}
	return nil
}

// joined: the cells hang together by their sides.
func joined(n int, cells []int) bool {
	in := map[int]bool{}
	for _, i := range cells {
		in[i] = true
	}
	reach := map[int]bool{cells[0]: true}
	todo := []int{cells[0]}
	for len(todo) > 0 {
		i := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		for _, j := range sides(n, i) {
			if in[j] && !reach[j] {
				reach[j] = true
				todo = append(todo, j)
			}
		}
	}
	return len(reach) == len(cells)
}

// sides: the cells beside i, across and down.
func sides(n, i int) []int {
	r, c := i/n, i%n
	var out []int
	if r > 0 {
		out = append(out, i-n)
	}
	if r < n-1 {
		out = append(out, i+n)
	}
	if c > 0 {
		out = append(out, i-1)
	}
	if c < n-1 {
		out = append(out, i+1)
	}
	return out
}

// givens: the cages of one cell give their number.
func (p *puzzle) givens() []int8 {
	g := make([]int8, p.n*p.n)
	for _, c := range p.cages {
		if len(c.Cells) == 1 {
			g[c.Cells[0]] = int8(c.Res)
		}
	}
	return g
}

func (p *puzzle) clues() *clues {
	c := &clues{n: p.n, cages: p.cages}
	return c
}

// result: what the numbers vals make by the sign, or false when they make nothing (− and ÷ on two numbers only).
func result(op string, vals []int8) (int, bool) {
	switch op {
	case opOne:
		return int(vals[0]), len(vals) == 1
	case opAdd:
		s := 0
		for _, v := range vals {
			s += int(v)
		}
		return s, true
	case opMul:
		s := 1
		for _, v := range vals {
			s *= int(v)
		}
		return s, true
	}
	if len(vals) != 2 {
		return 0, false
	}
	a, b := int(max(vals[0], vals[1])), int(min(vals[0], vals[1]))
	if op == opSub {
		return a - b, true
	}
	if b == 0 || a%b != 0 {
		return 0, false
	}
	return a / b, true
}

// Label is what the cage shows: "12+", "2÷", "1−", "60×"; a cage of one cell shows its number in the cell.
func (c cage) Label() string {
	switch c.Op {
	case opOne:
		return ""
	case opAdd:
		return strconv.Itoa(c.Res) + "+"
	case opSub:
		return strconv.Itoa(c.Res) + "−"
	case opMul:
		return strconv.Itoa(c.Res) + "×"
	}
	return strconv.Itoa(c.Res) + "÷"
}

// The view adds the cages: per cell its thick lines (1 on the right, 2 below) and the label of the cage whose
// top left it is.
type view struct {
	numsquare.View
	Wall  []int    `json:"wall"`
	Label []string `json:"label"`
}

func (g *state) View() any {
	n := g.Size
	of := make([]int, n*n)
	for k, c := range g.Cages {
		for _, i := range c.Cells {
			of[i] = k
		}
	}
	v := view{Wall: make([]int, n*n), Label: make([]string, n*n)}
	for i := range of {
		if i%n < n-1 && of[i+1] != of[i] {
			v.Wall[i] |= 1
		}
		if i/n < n-1 && of[i+n] != of[i] {
			v.Wall[i] |= 2
		}
	}
	var breaks []int
	vals := make([]int8, maxCage)
	for _, c := range g.Cages {
		v.Label[c.Cells[0]] = c.Label()
		full := true
		for x, i := range c.Cells {
			vals[x] = g.Value(i)
			full = full && vals[x] != 0
		}
		if r, ok := result(c.Op, vals[:len(c.Cells)]); full && (!ok || r != c.Res) {
			breaks = append(breaks, c.Cells...)
		}
	}
	v.View = g.Board.View(breaks, "A full cage does not make its result.")
	return v
}

// Act applies one action of the shared board.
func (g *state) Act(raw json.RawMessage) error { return g.Board.Act(raw) }

// maxTries bounds the drafts a puzzle maker tries before it gives up (TRIES_MEASURE=1 in tries_test.go
// measures the tries); tests set it lower.
var maxTries = 20_000

// errNoPuzzle: the maker reached maxTries. The page shows it, and New starts a fresh try.
var errNoPuzzle = errors.New("could not make a puzzle, try again")

// Generate makes a puzzle of the level: a random square cut into cages; it keeps the first whose highest tier
// is the level's.
func Generate(rnd *rand.Rand, n int, level string) (*puzzle, error) {
	p, _, err := generate(rnd, n, level)
	return p, err
}

// cageSizes: per level, the chance of each cage size 1 to 4 (out of 20). Gentle has more cages of one, Strong
// larger cages.
var cageSizes = map[string][maxCage]int{"easy": {4, 10, 5, 1}, "medium": {2, 9, 6, 3}, "hard": {1, 8, 7, 4}}

// generate also says how many drafts it tried.
func generate(rnd *rand.Rand, n int, level string) (*puzzle, int, error) {
	want := numsquare.Levels[level]
	for tries := 1; tries <= maxTries; tries++ {
		p := draft(rnd, n, cageSizes[level])
		if numsquare.Tier(n, p.clues(), p.givens()) == want {
			return p, tries, nil
		}
	}
	return nil, maxTries, errNoPuzzle
}

// draft: a random square, cut into random cages, each with a random sign its numbers allow.
func draft(rnd *rand.Rand, n int, chance [maxCage]int) *puzzle {
	sol := numsquare.Square(rnd, n)
	of := make([]int, n*n)
	for i := range of {
		of[i] = -1
	}
	var cages []cage
	for _, start := range rnd.Perm(n * n) {
		if of[start] >= 0 {
			continue
		}
		size, roll := 1, rnd.IntN(20)
		for k := 0; k < maxCage; k++ {
			if roll < chance[k] {
				size = k + 1
				break
			}
			roll -= chance[k]
		}
		k := len(cages)
		cells := []int{start}
		of[start] = k
		for len(cells) < size {
			var free []int
			for _, i := range cells {
				for _, j := range sides(n, i) {
					if of[j] < 0 && !slices.Contains(free, j) {
						free = append(free, j)
					}
				}
			}
			if len(free) == 0 {
				break
			}
			j := free[rnd.IntN(len(free))]
			of[j] = k
			cells = append(cells, j)
		}
		slices.Sort(cells)
		cages = append(cages, sign(rnd, cells, sol))
	}
	return &puzzle{n: n, cages: cages, sol: sol}
}

// sign picks the cage's sign: ÷ where the two numbers divide (often), else − or + or × for two, + or × for more;
// × only while the result keeps three digits.
func sign(rnd *rand.Rand, cells []int, sol []int8) cage {
	vals := make([]int8, len(cells))
	for x, i := range cells {
		vals[x] = sol[i]
	}
	var ops []string
	switch len(cells) {
	case 1:
		ops = []string{opOne}
	case 2:
		ops = []string{opAdd, opSub, opMul, opSub}
		if d, ok := result(opDiv, vals); ok && d > 1 {
			ops = []string{opDiv, opDiv, opSub, opAdd, opMul}
		}
	default:
		ops = []string{opAdd, opAdd, opMul}
	}
	op := ops[rnd.IntN(len(ops))]
	if r, _ := result(op, vals); r > maxResult {
		op = opAdd
	}
	r, _ := result(op, vals)
	return cage{Cells: cells, Op: op, Res: r}
}
