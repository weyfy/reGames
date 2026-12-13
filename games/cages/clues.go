package cages

import "gamespaper/games/numsquare"

// The cages as the shared solver's clues (numsquare.Clues). The one rule of a cage: its numbers make the result
// by the sign. Two cells of a cage in one line never hold the same number; a cage that bends may repeat one.

type clues struct {
	n     int
	cages []cage
}

// fits fills the cage's cells from their masks in every way that makes the result and keeps lines free of
// repeats; out gets, per cell of the cage, the numbers some way uses. False: no way at all.
func (c *clues) fits(k cage, mask func(i int) uint16, out []uint16) bool {
	cells := k.Cells
	vals := make([]int8, len(cells))
	for x := range out[:len(cells)] {
		out[x] = 0
	}
	found := false
	var walk func(x int)
	walk = func(x int) {
		if x == len(cells) {
			if r, ok := result(k.Op, vals); ok && r == k.Res {
				found = true
				for y, v := range vals {
					out[y] |= 1 << v
				}
			}
			return
		}
		m := mask(cells[x])
		for v := int8(1); int(v) <= c.n; v++ {
			if m&(1<<v) == 0 {
				continue
			}
			clash := false
			for y := 0; y < x; y++ {
				a, b := cells[y], cells[x]
				if vals[y] == v && (a/c.n == b/c.n || a%c.n == b%c.n) {
					clash = true
					break
				}
			}
			if clash {
				continue
			}
			vals[x] = v
			walk(x + 1)
		}
	}
	walk(0)
	return found
}

// Single: a cage with an empty cell; the cage's numbers on the board stay, each empty cell takes what its row and
// column leave; what makes the result in no way goes.
func (c *clues) Single(board []int8, m []uint16) {
	out := make([]uint16, maxCage)
	for _, k := range c.cages {
		empty := false
		for _, i := range k.Cells {
			empty = empty || board[i] == 0
		}
		if !empty {
			continue
		}
		if !c.fits(k, func(i int) uint16 { return m[i] }, out) {
			for _, i := range k.Cells {
				if board[i] == 0 {
					m[i] = 0
				}
			}
			continue
		}
		for x, i := range k.Cells {
			if board[i] == 0 {
				m[i] &= out[x]
			}
		}
	}
}

// Narrow: the same on the notes of every cage.
func (c *clues) Narrow(cand []uint16) (changed bool, broken int) {
	out := make([]uint16, maxCage)
	for x, k := range c.cages {
		if !c.fits(k, func(i int) uint16 { return cand[i] }, out) {
			return changed, x
		}
		for x, i := range k.Cells {
			if cand[i]&^out[x] != 0 {
				cand[i] &= out[x]
				changed = true
			}
		}
	}
	return changed, numsquare.Fine
}

// Explain: cage x can no longer make its result.
func (c *clues) Explain(x int) string {
	return "the cage whose label is in " + numsquare.Where(c.n, c.cages[x].Cells[0]) + " could not make its result"
}

// Holds: every cage makes its result.
func (c *clues) Holds(board []int8) bool {
	vals := make([]int8, maxCage)
	for _, k := range c.cages {
		for x, i := range k.Cells {
			vals[x] = board[i]
		}
		if r, ok := result(k.Op, vals[:len(k.Cells)]); !ok || r != k.Res {
			return false
		}
	}
	return true
}
