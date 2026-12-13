package greater

import (
	"math/bits"

	"gamespaper/games/numsquare"
)

// The signs as the shared solver's clues (numsquare.Clues).

type clues struct {
	n     int
	signs []int // shared with the puzzle: the maker takes signs away while it tries
}

// below: the numbers under v; above: the numbers over v (as masks, bit v for the number v).
func below(v int) uint16 { return uint16(1)<<v - 2 }
func above(v, n int) uint16 {
	return (uint16(1)<<(n+1) - 2) &^ (uint16(1)<<(v+1) - 1)
}

// Single, each sign alone with its two cells: the smaller of the two is not n, the larger is not 1, and next to
// a filled cell the other cell lies on the sign's side of its number.
func (c *clues) Single(board []int8, m []uint16) {
	n := c.n
	for k, s := range c.signs {
		if s == none {
			continue
		}
		lo, hi := k/2, other(n, k)
		if s == more {
			lo, hi = hi, lo
		}
		if board[lo] == 0 {
			m[lo] &= below(n)
			if board[hi] != 0 {
				m[lo] &= below(int(board[hi]))
			}
		}
		if board[hi] == 0 {
			m[hi] &= above(1, n)
			if board[lo] != 0 {
				m[hi] &= above(int(board[lo]), n)
			}
		}
	}
}

// Narrow: over every sign, the smaller cell's notes stay under the larger cell's highest note, and the larger
// cell's notes stay over the smaller cell's lowest; repeated, this carries along a chain of signs.
func (c *clues) Narrow(cand []uint16) (changed bool, broken int) {
	n := c.n
	for k, s := range c.signs {
		if s == none {
			continue
		}
		lo, hi := k/2, other(n, k)
		if s == more {
			lo, hi = hi, lo
		}
		if cand[lo] == 0 {
			return changed, lo
		}
		if cand[hi] == 0 {
			return changed, hi
		}
		top := bits.Len16(cand[hi]) - 1       // the highest note of the larger cell
		bot := bits.TrailingZeros16(cand[lo]) // the lowest note of the smaller cell
		if m := cand[lo] & below(top); m != cand[lo] {
			cand[lo], changed = m, true
		}
		if m := cand[hi] & above(bot, n); m != cand[hi] {
			cand[hi], changed = m, true
		}
		if cand[lo] == 0 {
			return changed, lo
		}
		if cand[hi] == 0 {
			return changed, hi
		}
	}
	return changed, numsquare.Fine
}

// Explain: by the signs, cell i has no number left.
func (c *clues) Explain(i int) string {
	return "the signs would leave no number for the cell in " + numsquare.Where(c.n, i)
}

// Holds: every sign is met.
func (c *clues) Holds(board []int8) bool {
	for k, s := range c.signs {
		if s != none && !holds(s, board[k/2], board[other(c.n, k)]) {
			return false
		}
	}
	return true
}
