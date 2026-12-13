package logicgrid

import (
	"fmt"
	"strconv"
	"strings"
)

// The board: n groups of k items each, taken from one world. Position 0 is always the world's first group (the
// key: the animals, the toys); each key item has exactly one item of every other group. A cell joins an item of
// one group with an item of another: a tick says they belong together, a cross that they do not.

// The marks of a cell, the solver's and the player's.
const (
	open  int8 = 0
	cross int8 = 1
	tick  int8 = 2
)

// el is one item: its group (a position on the board) and its place in that group.
type el struct {
	G int `json:"g"`
	I int `json:"i"`
}

// The sentence patterns. It holds the items a sentence names, in this order:
//
//	is, not      X, Y      "The owl eats plums." / "The owl does not eat plums."
//	either       X, Y1, Y2 "The owl eats either plums or nuts."
//	pair         X1, X2, A, B (X1, X2 key items) "Of the owl and the fox, one eats plums and the other is 3 years old."
//	less, more   X, Y      "The owl is younger than the fox." (the order group never appears as X or Y)
//	exact        X, Y; D = order(X) - order(Y) "The owl is exactly two years older than the fox."
//	next         X, Y      "The owl is one year older or younger than the fox."
const (
	kIs = iota
	kNot
	kEither
	kPair
	kLess
	kMore
	kExact
	kNext
	kindCount
)

// kindNames name the patterns in tests and in the report.
var kindNames = []string{"is", "is not", "either", "of two", "before", "after", "exactly", "next to"}

// clue is one sentence.
type clue struct {
	Kind int  `json:"kind"`
	It   []el `json:"it"`
	D    int  `json:"d,omitempty"`
}

// line: a row or column of one block, the cells of one item with the items of another group.
type line struct {
	e     el  // the item the line belongs to
	other int // the other group
	cells []int
	row   bool // a row on the screen (else a column)
}

type board struct {
	w      *world
	n, k   int
	groups []int   // the world's group at each position
	words  [][]int // per position: the world's words, in their order
	order  int     // the position of the order group
	clues  []clue
	has    [][]int // has[g][x]: the item of group g that key item x has; has[0][x] is x
	ncell  int
	base   [4][4]int // the first cell of the block of groups g < h
	cg, ci []int8    // per cell: the item of the lower group
	ch, cj []int8    // and of the higher group
	lines  []line
}

// newBoard: has may be nil while the answer is not known (the plain counter makes its own).
func newBoard(w int, groups []int, wordsOf [][]int, has [][]int, clues []clue) *board {
	n, k := len(groups), len(wordsOf[0])
	b := &board{w: &worlds[w], n: n, k: k, groups: groups, words: wordsOf, has: has, clues: clues, order: -1}
	for g, wg := range groups {
		if b.w.Groups[wg].Order {
			b.order = g
		}
	}
	for g := 0; g < n; g++ {
		for h := g + 1; h < n; h++ {
			b.base[g][h] = b.ncell
			for i := 0; i < k; i++ {
				for j := 0; j < k; j++ {
					b.cg, b.ci = append(b.cg, int8(g)), append(b.ci, int8(i))
					b.ch, b.cj = append(b.ch, int8(h)), append(b.cj, int8(j))
				}
			}
			b.ncell += k * k
		}
	}
	for g := 0; g < n; g++ {
		for h := g + 1; h < n; h++ {
			for i := 0; i < k; i++ { // the line of (g, i) across group h
				ln := line{e: el{g, i}, other: h, row: g == 0}
				for j := 0; j < k; j++ {
					ln.cells = append(ln.cells, b.cell(el{g, i}, el{h, j}))
				}
				b.lines = append(b.lines, ln)
			}
			for j := 0; j < k; j++ { // the line of (h, j) across group g
				ln := line{e: el{h, j}, other: g, row: g != 0}
				for i := 0; i < k; i++ {
					ln.cells = append(ln.cells, b.cell(el{g, i}, el{h, j}))
				}
				b.lines = append(b.lines, ln)
			}
		}
	}
	return b
}

// cell: the cell of two items of different groups.
func (b *board) cell(x, y el) int {
	if x.G > y.G {
		x, y = y, x
	}
	return b.base[x.G][y.G] + x.I*b.k + y.I
}

// ends: the two items of a cell, the lower group first.
func (b *board) ends(c int) (el, el) {
	return el{int(b.cg[c]), int(b.ci[c])}, el{int(b.ch[c]), int(b.cj[c])}
}

// val: the place of an order item in the world's order (its word), so gaps count real units.
func (b *board) val(p int) int { return b.words[b.order][p] }

// answer: per cell, tick or cross by the answer.
func (b *board) answer() []int8 {
	sol := make([]int8, b.ncell)
	for c := range sol {
		x, y := b.ends(c)
		sol[c] = cross
		if b.keyOf(b.has, x) == b.keyOf(b.has, y) {
			sol[c] = tick
		}
	}
	return sol
}

// keyOf: the key item an item belongs to under has.
func (b *board) keyOf(has [][]int, e el) int {
	if e.G == 0 {
		return e.I
	}
	for x, i := range has[e.G] {
		if i == e.I {
			return x
		}
	}
	return -1
}

// holds: the sentence is true under has, with who[g][i] the key item of item i of group g.
func (b *board) holds(c clue, has, who [][]int) bool {
	key := func(e el) int { return who[e.G][e.I] }
	value := func(x int) int { return b.val(has[b.order][x]) }
	switch c.Kind {
	case kIs:
		return key(c.It[0]) == key(c.It[1])
	case kNot:
		return key(c.It[0]) != key(c.It[1])
	case kEither:
		x := key(c.It[0])
		return x == key(c.It[1]) || x == key(c.It[2])
	case kPair:
		x1, x2, a, bb := c.It[0].I, c.It[1].I, key(c.It[2]), key(c.It[3])
		return a == x1 && bb == x2 || a == x2 && bb == x1
	}
	return relates(c, value(key(c.It[0])), value(key(c.It[1])))
}

// relates: an order sentence holds for the order places vx of X and vy of Y.
func relates(c clue, vx, vy int) bool {
	switch c.Kind {
	case kLess:
		return vx < vy
	case kMore:
		return vx > vy
	case kExact:
		return vx-vy == c.D
	case kNext:
		return vx-vy == 1 || vy-vx == 1
	}
	return false
}

// valid: the sentence names items that exist, in the shape of its pattern.
func (b *board) valid(c clue) bool {
	if c.Kind < 0 || c.Kind >= kindCount || len(c.It) != []int{2, 2, 3, 4, 2, 2, 2, 2}[c.Kind] {
		return false
	}
	for _, e := range c.It {
		if e.G < 0 || e.G >= b.n || e.I < 0 || e.I >= b.k {
			return false
		}
	}
	it := c.It
	if c.Kind != kExact && c.D != 0 {
		return false
	}
	switch c.Kind {
	case kIs, kNot:
		return it[0].G != it[1].G
	case kEither:
		return it[0].G != it[1].G && it[1].G == it[2].G && it[1].I != it[2].I
	case kPair:
		return it[0].G == 0 && it[1].G == 0 && it[0].I != it[1].I && it[2].G != 0 && it[3].G != 0 && it[2] != it[3]
	}
	ok := it[0] != it[1] && it[0].G != b.order && it[1].G != b.order
	if c.Kind == kExact {
		ok = ok && c.D != 0 && c.D > -b.k && c.D < b.k
	}
	return ok
}

// groupsOf: the highest group a sentence needs (the order's for an order sentence); the plain counter checks it
// once that group has its items.
func (b *board) groupsOf(c clue) int {
	top := 0
	for _, e := range c.It {
		top = max(top, e.G)
	}
	if c.Kind >= kLess {
		top = max(top, b.order)
	}
	return top
}

// count: the number of answers, up to limit; the plain search, every way to join the items, with no steps.
func (b *board) count(limit int) int {
	n, k := b.n, b.k
	at := make([][]int, n) // the sentences checked once group g has its items
	for ci, c := range b.clues {
		g := b.groupsOf(c)
		at[g] = append(at[g], ci)
	}
	has, who := make([][]int, n), make([][]int, n)
	for g := range has {
		has[g], who[g] = make([]int, k), make([]int, k)
	}
	for x := 0; x < k; x++ {
		has[0][x], who[0][x] = x, x
	}
	for _, ci := range at[0] {
		if !b.holds(b.clues[ci], has, who) {
			return 0
		}
	}
	found := 0
	used := make([][]bool, n)
	for g := range used {
		used[g] = make([]bool, k)
	}
	var place func(g, x int)
	place = func(g, x int) {
		if found >= limit {
			return
		}
		if x == k {
			for _, ci := range at[g] {
				if !b.holds(b.clues[ci], has, who) {
					return
				}
			}
			if g == n-1 {
				found++
				return
			}
			place(g+1, 0)
			return
		}
		for i := 0; i < k; i++ {
			if used[g][i] {
				continue
			}
			used[g][i] = true
			has[g][x], who[g][i] = i, x
			place(g, x+1)
			used[g][i] = false
		}
	}
	if n > 1 {
		place(1, 0)
	}
	return found
}

// The words of the sentences.

func (b *board) grp(g int) *group { return &b.w.Groups[b.groups[g]] }
func (b *board) word(e el) word   { return b.grp(e.G).Words[b.words[e.G][e.I]] }

// Label: the item's word in the grid.
func (b *board) label(e el) string { return b.word(e).Label }

// np: the item as the subject or object of a sentence: "the owl", "the animal in the red hut".
func (b *board) np(e el) string {
	if e.G == 0 {
		return b.word(e).Phrase
	}
	return "the " + b.w.Key + " " + fmt.Sprintf(b.grp(e.G).Rel, b.word(e).Phrase)
}

// says: what the key item of X does with Y: "lives in the red hut".
func (b *board) says(y el, yes bool) string {
	g := b.grp(y.G)
	if yes {
		return fmt.Sprintf(g.Is, b.word(y).Phrase)
	}
	return fmt.Sprintf(g.Not, b.word(y).Phrase)
}

// short: the item in the answer's line: "red hut".
func (b *board) short(e el) string { return fmt.Sprintf(b.grp(e.G).Short, b.word(e).Label) }

// claim: what a mark of a cell says: "the owl lives in the red hut", "the animal in the red hut does not eat plums".
func (b *board) claim(c int, m int8) string {
	x, y := b.ends(c)
	return b.np(x) + " " + b.says(y, m == tick)
}

// sentence: the sentence in words, from its own pattern.
func (b *board) sentence(c clue) string {
	it := c.It
	var s string
	switch c.Kind {
	case kIs, kNot:
		s = b.np(it[0]) + " " + b.says(it[1], c.Kind == kIs)
	case kEither:
		s = b.np(it[0]) + " " + fmt.Sprintf(b.grp(it[1].G).Either, b.word(it[1]).Phrase, b.word(it[2]).Phrase)
	case kPair:
		s = "of " + b.np(it[0]) + " and " + b.np(it[1]) + ", one " + b.says(it[2], true) + " and the other " +
			b.says(it[3], true)
	default:
		o := b.grp(b.order)
		other := b.np(it[1])
		switch c.Kind {
		case kLess:
			s = fmt.Sprintf(o.Less, other)
		case kMore:
			s = fmt.Sprintf(o.More, other)
		case kExact:
			d, by := c.D, o.MoreBy
			if d < 0 {
				d, by = -d, o.LessBy
			}
			gap := counts[d] + " " + o.Units
			if d == 1 {
				gap = counts[1] + " " + o.Unit
			}
			s = fmt.Sprintf(by, "exactly "+gap, other)
		case kNext:
			s = fmt.Sprintf(o.Next, other)
		}
		s = b.np(it[0]) + " " + s
	}
	return capital(s) + "."
}

func capital(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// answerLines: the answer as short lines, one per key item: "Owl: red hut, plums, 3 years".
func (b *board) answerLines() []string {
	lines := make([]string, b.k)
	for x := range lines {
		parts := make([]string, 0, b.n-1)
		for g := 1; g < b.n; g++ {
			parts = append(parts, b.short(el{g, b.has[g][x]}))
		}
		lines[x] = capital(b.label(el{0, x})) + ": " + strings.Join(parts, ", ")
	}
	return lines
}

func plural(k int, one, more string) string {
	if k == 1 {
		return "1 " + one
	}
	return strconv.Itoa(k) + " " + more
}
