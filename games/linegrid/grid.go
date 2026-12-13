// Package linegrid is the shared part of the line puzzles (hedge, beads, railway): one line drawn on a grid. It
// holds the grid of points and the pieces of line between them, the player's board (a tap, a drag that draws, a
// drag that takes away, undo, check, hint), the check "one closed loop", and the solver's engine with the steps
// every line puzzle shares. Each game adds its own clues and steps. It is no game of its own: games.list has no
// line for it.
package linegrid

import "strconv"

// The marks of a piece of line: open, line, or a cross (no line here).
const (
	Open  int8 = 0
	Line  int8 = 1
	Cross int8 = 2
)

// Grid is a grid of R by C points and the pieces between neighbours, plus an outside point when Outside is set
// (railway: the two gates lead to it, so the track and the gates make one loop).
//
// Pieces: first the across pieces, R*(C-1), the one right of point (r, c) at r*(C-1)+c; then the down pieces,
// (R-1)*C, the one below point (r, c) at R*(C-1)+r*C+c; then the extra pieces (to the outside point).
type Grid struct {
	R, C    int
	Points  int      // R*C, and one more for the outside point
	Ends    [][2]int // per piece, its two points (lower index first)
	At      [][]int  // per point, its pieces
	Outside int      // the outside point, or -1
	// Noun: what a point is called in a hint, "dot" or "cell"; Word: what the line is called, "hedge", "string",
	// "track".
	Noun, Word string
	// next, side: per point of the board and direction, the point next to it and the piece between, or -1; the
	// solvers ask for them all the time, so they are worked out once.
	next, side [][4]int
}

// NewGrid makes a grid of r by c points. extra: pieces from a point of the grid to the outside point.
func NewGrid(r, c int, noun, word string, extra []int) *Grid {
	g := &Grid{R: r, C: c, Points: r * c, Outside: -1, Noun: noun, Word: word}
	if len(extra) > 0 {
		g.Outside = r * c
		g.Points++
	}
	for y := 0; y < r; y++ {
		for x := 0; x+1 < c; x++ {
			g.Ends = append(g.Ends, [2]int{y*c + x, y*c + x + 1})
		}
	}
	for y := 0; y+1 < r; y++ {
		for x := 0; x < c; x++ {
			g.Ends = append(g.Ends, [2]int{y*c + x, (y+1)*c + x})
		}
	}
	for _, p := range extra {
		g.Ends = append(g.Ends, [2]int{p, g.Outside})
	}
	g.At = make([][]int, g.Points)
	for e, pq := range g.Ends {
		g.At[pq[0]] = append(g.At[pq[0]], e)
		g.At[pq[1]] = append(g.At[pq[1]], e)
	}
	g.next, g.side = make([][4]int, r*c), make([][4]int, r*c)
	for p := range r * c {
		for d := range 4 {
			q := g.step(p, d)
			g.next[p][d], g.side[p][d] = q, -1
			if q >= 0 {
				g.side[p][d] = g.Between(p, q)
			}
		}
	}
	return g
}

// Pieces: the number of pieces.
func (g *Grid) Pieces() int { return len(g.Ends) }

// Across: the piece right of point (r, c).
func (g *Grid) Across(r, c int) int { return r*(g.C-1) + c }

// Down: the piece below point (r, c).
func (g *Grid) Down(r, c int) int { return g.R*(g.C-1) + r*g.C + c }

// IsAcross: the piece runs left to right (else top to bottom, or to the outside).
func (g *Grid) IsAcross(e int) bool { return e < g.R*(g.C-1) }

// IsExtra: the piece leads to the outside point.
func (g *Grid) IsExtra(e int) bool { return e >= g.R*(g.C-1)+(g.R-1)*g.C }

// Other: the other end of piece e from point p.
func (g *Grid) Other(e, p int) int {
	if g.Ends[e][0] == p {
		return g.Ends[e][1]
	}
	return g.Ends[e][0]
}

// Between: the piece between points p and q, or -1.
func (g *Grid) Between(p, q int) int {
	for _, e := range g.At[p] {
		if g.Other(e, p) == q {
			return e
		}
	}
	return -1
}

// Step: the point next to p in direction d (0 up, 1 right, 2 down, 3 left), or -1 off the grid.
func (g *Grid) Step(p, d int) int {
	if p < 0 || p >= g.R*g.C {
		return -1
	}
	return g.next[p][dir(d)]
}

// dir: a direction 0 to 3; any other counts as left, as in step.
func dir(d int) int {
	if d < 0 || d > 2 {
		return 3
	}
	return d
}

// step: Step worked out, for the table.
func (g *Grid) step(p, d int) int {
	r, c := p/g.C, p%g.C
	switch d {
	case 0:
		r--
	case 1:
		c++
	case 2:
		r++
	default:
		c--
	}
	if r < 0 || c < 0 || r >= g.R || c >= g.C {
		return -1
	}
	return r*g.C + c
}

// Side: the piece from point p in direction d (0 up, 1 right, 2 down, 3 left), or -1.
func (g *Grid) Side(p, d int) int {
	if p < 0 || p >= g.R*g.C {
		return -1
	}
	return g.side[p][dir(d)]
}

// EndWord: which end of piece e point p is, "left", "right", "top" or "bottom".
func (g *Grid) EndWord(e, p int) string {
	first := g.Ends[e][0] == p
	switch {
	case g.IsAcross(e) && first:
		return "left"
	case g.IsAcross(e):
		return "right"
	case first:
		return "top"
	}
	return "bottom"
}

// Where: point p in words: a cell "row 2, column 3"; a dot by the cell it touches, "the top left corner of row 2,
// column 3" (the cells count from 1).
func (g *Grid) Where(p int) string {
	if p == g.Outside {
		return "outside"
	}
	r, c := p/g.C, p%g.C
	if g.Noun != "dot" {
		return "row " + strconv.Itoa(r+1) + ", column " + strconv.Itoa(c+1)
	}
	tb, lr := "top", "left"
	if r == g.R-1 {
		r, tb = r-1, "bottom"
	}
	if c == g.C-1 {
		c, lr = c-1, "right"
	}
	return "the " + tb + " " + lr + " corner of row " + strconv.Itoa(r+1) + ", column " + strconv.Itoa(c+1)
}

// Shape is what the line pieces of a board make.
type Shape struct {
	Lines  []int // per point, its line pieces
	Count  int   // all line pieces
	Branch []int // points with three or four line pieces
	Loops  int   // closed loops
	Loop   []int // the pieces of the first closed loop
}

// ShapeOf: the shape of the line pieces in marks.
func (g *Grid) ShapeOf(marks []int8) Shape {
	s := Shape{Lines: make([]int, g.Points), Branch: []int{}}
	for e, m := range marks {
		if m == Line {
			s.Count++
			s.Lines[g.Ends[e][0]]++
			s.Lines[g.Ends[e][1]]++
		}
	}
	for p, k := range s.Lines {
		if k > 2 {
			s.Branch = append(s.Branch, p)
		}
	}
	// A closed loop is a set of joined pieces in which every point has exactly two of them.
	root := make([]int, g.Points)
	for p := range root {
		root[p] = p
	}
	find := func(p int) int {
		for root[p] != p {
			root[p] = root[root[p]]
			p = root[p]
		}
		return p
	}
	for e, m := range marks {
		if m == Line {
			root[find(g.Ends[e][0])] = find(g.Ends[e][1])
		}
	}
	open := make([]bool, g.Points) // the group of this root has a point without exactly two pieces
	for p, k := range s.Lines {
		if k != 0 && k != 2 {
			open[find(p)] = true
		}
	}
	counted := make([]bool, g.Points)
	first := -1
	for e, m := range marks {
		if m != Line {
			continue
		}
		r := find(g.Ends[e][0])
		if open[r] {
			continue
		}
		if !counted[r] {
			counted[r] = true
			s.Loops++
			if first < 0 {
				first = r
			}
		}
		if r == first {
			s.Loop = append(s.Loop, e)
		}
	}
	return s
}

// OneLoop: the line pieces make one closed loop and nothing else.
func (g *Grid) OneLoop(marks []int8) bool {
	s := g.ShapeOf(marks)
	return len(s.Branch) == 0 && s.Loops == 1 && len(s.Loop) == s.Count
}

// PatchLoop: a random closed line on grid g, the edge of a random patch of the squares between its points: a
// patch that hangs together, has no hole and no two squares that touch only at a corner (else the line would
// touch itself at a point). It grows one square at a time from a random square, to between lo and hi of all
// squares (fractions). After MaxPatches patches that stay too small it gives nil, and the maker takes its next
// try.
func PatchLoop(rnd interface{ IntN(int) int }, g *Grid, lo, hi float64) []int8 {
	m, _ := PatchLoopCount(rnd, g, lo, hi)
	return m
}

// MaxPatches bounds the patches PatchLoop grows for one line. Over 100,000 lines of each size it grew 5 at most
// (Hedge 9 x 9; Beads' coarser grids 2), so the bound never bites in practice and the makers make the same
// puzzles as without it.
const MaxPatches = 100

// PatchLoopCount is PatchLoop; it also says how many patches it grew (the tests measure it).
func PatchLoopCount(rnd interface{ IntN(int) int }, g *Grid, lo, hi float64) ([]int8, int) {
	h, w := g.R-1, g.C-1
	all := h * w
	least, most := max(1, int(lo*float64(all))), max(1, int(hi*float64(all)))
	for k := 1; k <= MaxPatches; k++ {
		in := make([]bool, all)
		in[rnd.IntN(all)] = true
		size, goal := 1, least+rnd.IntN(most-least+1)
		for fails := 0; size < goal && fails < 4*all; {
			i := rnd.IntN(all)
			if in[i] || !touches(h, w, in, i) {
				fails++
				continue
			}
			in[i] = true
			if !g.OneLoop(g.edge(in)) {
				in[i] = false
				fails++
				continue
			}
			size++
		}
		if size >= least {
			return g.edge(in), k
		}
	}
	return nil, MaxPatches
}

// touches: square i of an h by w patch grid is beside a square of the patch.
func touches(h, w int, in []bool, i int) bool {
	r, c := i/w, i%w
	return r > 0 && in[i-w] || r < h-1 && in[i+w] || c > 0 && in[i-1] || c < w-1 && in[i+1]
}

// edge: the marks of the patch's edge: the pieces between a square of the patch and one outside it are line.
func (g *Grid) edge(in []bool) []int8 {
	h, w := g.R-1, g.C-1
	m := make([]int8, g.Pieces())
	for e := range m {
		m[e] = Cross
	}
	at := func(r, c int) bool { return r >= 0 && c >= 0 && r < h && c < w && in[r*w+c] }
	for r := 0; r <= h; r++ {
		for c := 0; c < w; c++ {
			if at(r-1, c) != at(r, c) {
				m[g.Across(r, c)] = Line
			}
		}
	}
	for r := 0; r < h; r++ {
		for c := 0; c <= w; c++ {
			if at(r, c-1) != at(r, c) {
				m[g.Down(r, c)] = Line
			}
		}
	}
	return m
}
