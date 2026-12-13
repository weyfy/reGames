package skyline

import (
	"strconv"
	"sync"

	"gamespaper/games/numsquare"
)

// The edge numbers as the shared solver's clues (numsquare.Clues).

type clues struct {
	n     int
	edges []int // shared with the puzzle: the maker takes numbers away while it tries
}

// Single, the plain sight rules on one line from the board alone: with k towers seen from an edge, the tower d
// cells in stands at most n-k+1+d high (k-1 towers before the tallest must rise in front of it); a 1 at the edge
// sees the tallest tower first.
func (c *clues) Single(board []int8, m []uint16) {
	n := c.n
	for e, k := range c.edges {
		if k == 0 {
			continue
		}
		for d, i := range line(n, e) {
			if board[i] != 0 {
				continue
			}
			top := n - k + 1 + d
			if top < n {
				m[i] &= uint16(1)<<(top+1) - 2
			}
			if k == 1 && d == 0 {
				m[i] &= 1 << n
			}
		}
	}
}

// Narrow: every order of a line that the notes allow and that meets both its edge numbers; a note that no
// such order uses goes.
func (c *clues) Narrow(cand []uint16) (changed bool, broken int) {
	n := c.n
	for e := 0; e < 4*n; e++ {
		if e%(2*n) >= n { // the far edge of a line is checked with the near one
			continue
		}
		near, far := c.edges[e], c.edges[e+n]
		if near == 0 && far == 0 {
			continue
		}
		cells := line(n, e)
		var got [maxSize]uint16
		var vals [maxSize]int8
		found := false
		var walk func(t *trie, d int)
		walk = func(t *trie, d int) {
			if d == n {
				found = true
				for x := range n {
					got[x] |= 1 << vals[x]
				}
				return
			}
			m := cand[cells[d]]
			for v, sub := range t.next {
				if sub != nil && m&(1<<v) != 0 {
					vals[d] = int8(v)
					walk(sub, d+1)
				}
			}
		}
		walk(orders(n, near, far), 0)
		if !found {
			return changed, e
		}
		for x, i := range cells {
			if cand[i]&^got[x] != 0 {
				cand[i] &= got[x]
				changed = true
			}
		}
	}
	return changed, numsquare.Fine
}

// Explain: the line of near edge e (top: a column; left: a row) can no longer meet its edge numbers.
func (c *clues) Explain(e int) string {
	n := c.n
	what := "column " + strconv.Itoa(e%n+1)
	if e >= 2*n {
		what = "row " + strconv.Itoa(e%n+1)
	}
	if c.edges[e] == 0 || c.edges[e+n] == 0 {
		return what + " could not meet its edge number"
	}
	return what + " could not meet its edge numbers"
}

// trie: the orders of a line that meet a pair of edge numbers, as a tree: next[v] holds the orders that go on
// with v.
type trie struct {
	next [maxSize + 1]*trie
}

// orderCache: per size and pair of edge numbers, the tree of every order of a line that meets them (0: no number).
var (
	orderMu    sync.Mutex
	orderCache = map[[3]int]*trie{}
)

// orders: the tree of every order of 1 to n that meets near from the start and far from the end (0: any).
func orders(n, near, far int) *trie {
	orderMu.Lock()
	defer orderMu.Unlock()
	key := [3]int{n, near, far}
	if o, ok := orderCache[key]; ok {
		return o
	}
	root := &trie{}
	vals := make([]int8, n)
	var walk func(d int, used uint16)
	walk = func(d int, used uint16) {
		if d == n {
			if (near == 0 || seen(vals) == near) && (far == 0 || seenBack(vals) == far) {
				t := root
				for _, v := range vals {
					if t.next[v] == nil {
						t.next[v] = &trie{}
					}
					t = t.next[v]
				}
			}
			return
		}
		for v := int8(1); int(v) <= n; v++ {
			if used&(1<<v) == 0 {
				vals[d] = v
				walk(d+1, used|1<<v)
			}
		}
	}
	walk(0, 0)
	orderCache[key] = root
	return root
}

// seenBack counts the towers seen from the end of vals.
func seenBack(vals []int8) int {
	top, k := int8(0), 0
	for x := len(vals) - 1; x >= 0; x-- {
		if vals[x] > top {
			top, k = vals[x], k+1
		}
	}
	return k
}

// Holds: every edge number is met.
func (c *clues) Holds(board []int8) bool {
	n := c.n
	vals := make([]int8, n)
	for e, k := range c.edges {
		if k == 0 {
			continue
		}
		for d, i := range line(n, e) {
			vals[d] = board[i]
		}
		if seen(vals) != k {
			return false
		}
	}
	return true
}
