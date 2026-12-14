package starjumps

import (
	"math/rand/v2"
	"slices"
)

// The oracle is a second, plain reading of the rules for the tests. It shares no code with the game: it knows a
// hole only by its coordinates, finds neighbours, points and camps from its own formulas, and searches the jumps
// by recursion. Only the hole numbers are read from the game's drawing places, to compare the two.

type xy struct{ a, b int } // star: q (right) and r (down); square: column and row

type oracle struct {
	star  bool
	holes map[xy]bool
	order []xy // the game's hole numbers → coordinates
	index map[xy]int
	dirs  []xy
	n     int // sides
}

// The star in cube coordinates: the hexagon of radius 4 and six points of 10, each the bottom point turned.
func starHoles() map[xy]bool {
	hs := map[xy]bool{}
	for q := -4; q <= 4; q++ {
		for r := -4; r <= 4; r++ {
			if s := -q - r; s >= -4 && s <= 4 {
				hs[xy{q, r}] = true
			}
		}
	}
	for r := 5; r <= 8; r++ {
		for q := -4; q <= 4-r; q++ {
			c := xy{q, r}
			for k := 0; k < 6; k++ {
				hs[c] = true
				c = turn(c)
			}
		}
	}
	return hs
}

// turn turns a hole a sixth of a circle clockwise on the screen: (q, r, s) → (−r, −s, −q).
func turn(c xy) xy { q, r := c.a, c.b; s := -q - r; return xy{-r, -s} }

// starZone: the point of a hole, 0 bottom and on clockwise, or -1 in the hexagon.
func starZone(c xy) int {
	for z := 0; z < 6; z++ {
		if c.b > 4 {
			return z
		}
		// Turn back one sixth: (q, r, s) → (−s, −q, −r).
		q, r := c.a, c.b
		s := -q - r
		c = xy{-s, -q}
	}
	return -1
}

// squareZone: the corner camp of a hole on the 16 by 16 board with camps of 19 or 13, or -1.
func squareZone(c xy, camp int) int {
	corners := []xy{{0, 15}, {0, 0}, {15, 0}, {15, 15}}
	l := 4
	if camp == 13 {
		l = 3
	}
	for z, k := range corners {
		dr, dc := c.b-k.b, c.a-k.a
		if dr < 0 {
			dr = -dr
		}
		if dc < 0 {
			dc = -dc
		}
		if dr+dc <= l || dr+dc == l+1 && dr >= 1 && dc >= 1 {
			return z
		}
	}
	return -1
}

func newOracle(shape string, n int) *oracle {
	o := &oracle{star: shape == Star, holes: map[xy]bool{}, index: map[xy]int{}, n: n}
	b := boardFor(shape, n)
	if o.star {
		o.holes = starHoles()
		o.dirs = []xy{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, -1}, {-1, 1}}
		for _, pl := range b.place {
			r := pl[1] - 8
			q := (pl[0] - 12 - r) / 2
			o.order = append(o.order, xy{q, r})
		}
	} else {
		for c := 0; c < 16; c++ {
			for r := 0; r < 16; r++ {
				o.holes[xy{c, r}] = true
			}
		}
		o.dirs = []xy{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, -1}, {1, -1}, {-1, 1}}
		for _, pl := range b.place {
			o.order = append(o.order, xy{pl[0] / 2, pl[1]})
		}
	}
	for i, c := range o.order {
		o.index[c] = i
	}
	return o
}

func (o *oracle) zone(c xy) int {
	if o.star {
		return starZone(c)
	}
	if o.n == 2 {
		return squareZone(c, 19)
	}
	return squareZone(c, 13)
}

// starts: the start zone of each side, as the rules give them.
func (o *oracle) start(side int) int {
	if o.star {
		return map[int][]int{2: {0, 3}, 3: {0, 2, 4}, 4: {0, 1, 3, 4}, 6: {0, 1, 2, 3, 4, 5}}[o.n][side]
	}
	return map[int][]int{2: {0, 2}, 4: {0, 1, 2, 3}}[o.n][side]
}

func (o *oracle) goal(side int) int {
	if o.star {
		return (o.start(side) + 3) % 6
	}
	return (o.start(side) + 2) % 4
}

// ends: every hole the peg on hole h (side s) may end on, given the pegs per hole number (-1 empty).
func (o *oracle) ends(at []int8, h int) []int {
	s := int(at[h])
	from := o.order[h]
	taken := func(c xy) bool { return c != from && o.holes[c] && at[o.index[c]] >= 0 }
	free := func(c xy) bool { return o.holes[c] && !taken(c) }
	cands := map[xy]bool{}
	for _, d := range o.dirs {
		if c := (xy{from.a + d.a, from.b + d.b}); free(c) {
			cands[c] = true
		}
	}
	landed := map[xy]bool{from: true}
	var hop func(c xy)
	hop = func(c xy) {
		for _, d := range o.dirs {
			over := xy{c.a + d.a, c.b + d.b}
			to := xy{c.a + 2*d.a, c.b + 2*d.b}
			if taken(over) && free(to) && !landed[to] {
				landed[to] = true
				cands[to] = true
				hop(to)
			}
		}
	}
	hop(from)
	var out []int
	for c := range cands {
		if c == from {
			continue
		}
		z := o.zone(c)
		if o.zone(from) == o.goal(s) && z != o.goal(s) {
			continue
		}
		if o.star && z >= 0 && z != o.start(s) && z != o.goal(s) {
			continue
		}
		out = append(out, o.index[c])
	}
	slices.Sort(out)
	return out
}

// legal: the oracle's word on a move.
func (o *oracle) legal(at []int8, side, from, to int) bool {
	if from < 0 || from >= len(at) || to < 0 || to >= len(at) || int(at[from]) != side {
		return false
	}
	return slices.Contains(o.ends(at, from), to)
}

// randomPos: each side's pegs on random holes anywhere on the board.
func randomPos(rnd *rand.Rand, shape string, n int) pos {
	b := boardFor(shape, n)
	p := newPos(b, zonesFor(shape, n))
	count := len(b.camps[p.start[0]])
	for i := range p.at {
		p.at[i] = -1
	}
	k := 1 + rnd.IntN(count) // fewer pegs too, so long chains and empty boards come up
	for s := 0; s < n; s++ {
		for placed := 0; placed < k; {
			h := rnd.IntN(b.n)
			if p.at[h] < 0 {
				p.at[h] = int8(s)
				placed++
			}
		}
	}
	return p
}
