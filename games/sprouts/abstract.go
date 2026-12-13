package sprouts

import (
	"slices"
	"strconv"
	"strings"
)

// The drawing without its shapes: what a line can still do. Each region is a list of borders; a border is the
// walk around one connected part of the drawing (or a lone dot), the dots in the order the walk meets them. A dot
// meets a walk once for each of its corners there. Only the dots with free ends count: a full dot is left out of
// the walks, a border without such dots and a region without a move are left out too.
//
// A line inside a region joins two places on its borders and puts a new dot with one free end on it:
//   - two places on two borders: the borders become one walk;
//   - two places on one border (or a loop from one place): the region splits in two, the border splits in two
//     walks, and the other borders of the region go to either side, as the line runs.
//
// Who wins from such a position is found by a search with a cap on the positions it looks at (the tablet player,
// player.go). The same position reached twice is looked up (abstract keys: the lives and the order of the dots,
// the names of the dots that meet more than one walk).

// sketch: a position without shapes.
type sketch struct {
	lives []int8    // per dot: its free ends
	regs  [][][]int // per region, per border: the dots, in order
}

// abstract: the position of a drawing.
func (p *pos) abstract(t *topo) sketch {
	a := sketch{lives: make([]int8, len(p.dots)), regs: make([][][]int, t.regions)}
	for d := range p.dots {
		a.lives[d] = int8(p.free(d))
	}
	seen := make([]bool, len(t.hs))
	for h := range t.hs {
		if seen[h] {
			continue
		}
		f := t.face[h]
		var w []int
		for e := h; !seen[e]; {
			seen[e] = true
			w = append(w, t.hs[e].from)
			// next, as topo walks: leave along the half-edge after the way back.
			tw := e ^ 1
			o := t.outs[t.hs[tw].from]
			k := slices.Index(o, tw)
			e = o[(k+1)%len(o)]
		}
		r := t.region[f]
		a.regs[r] = append(a.regs[r], w)
	}
	for d := range p.dots {
		if len(t.outs[d]) == 0 {
			r := t.corners[d][0]
			a.regs[r] = append(a.regs[r], []int{d})
		}
	}
	a.trim()
	return a
}

// trim leaves out the full dots, the same dot twice in a row on a walk (one free end: the two corners do the
// same), the empty borders and the regions without a move.
// The walks are new slices: the borders a position shares with the one before it stay as they were.
func (a *sketch) trim() {
	out := make([][][]int, 0, len(a.regs))
	for _, bs := range a.regs {
		nb := make([][]int, 0, len(bs))
		for _, b := range bs {
			w := make([]int, 0, len(b))
			for _, d := range b {
				if a.lives[d] > 0 && (len(w) == 0 || w[len(w)-1] != d) {
					w = append(w, d)
				}
			}
			for len(w) > 1 && w[0] == w[len(w)-1] {
				w = w[:len(w)-1]
			}
			if len(w) > 0 {
				nb = append(nb, w)
			}
		}
		if a.live(nb) {
			out = append(out, nb)
		}
	}
	a.regs = out
}

// live: a region with a move: two dots with free ends, or one with two.
func (a *sketch) live(bs [][]int) bool {
	first := -1
	for _, b := range bs {
		for _, d := range b {
			if a.lives[d] >= 2 {
				return true
			}
			if first < 0 {
				first = d
			} else if d != first {
				return true
			}
		}
	}
	return false
}

// over: no move is left.
func (a *sketch) over() bool { return len(a.regs) == 0 }

// key: the position as text, the same for the same position written another way (as far as cheap).
func (a *sketch) key() string { return a.keyOf(true) }

// keyOf: key; without names (named false) the dots on more than one walk are written by their lives only, so
// two positions that differ only in which of those dots is which give one text (a test reads that).
func (a *sketch) keyOf(named bool) string {
	count := map[int]int{}
	for _, bs := range a.regs {
		for _, b := range bs {
			for _, d := range b {
				count[d]++
			}
		}
	}
	name := map[int]int{}
	tok := func(d int) string {
		if count[d] == 1 {
			return strconv.Itoa(int(a.lives[d]))
		}
		n, ok := name[d]
		if !ok {
			return "m" + strconv.Itoa(int(a.lives[d]))
		}
		return "n" + strconv.Itoa(n) + "." + strconv.Itoa(int(a.lives[d]))
	}
	write := func() string {
		rs := make([]string, 0, len(a.regs))
		for _, bs := range a.regs {
			ws := make([]string, 0, len(bs))
			for _, b := range bs {
				ws = append(ws, leastTurn(b, tok))
			}
			slices.Sort(ws)
			rs = append(rs, strings.Join(ws, ","))
		}
		slices.Sort(rs)
		return strings.Join(rs, "|")
	}
	if !named {
		return write()
	}
	// The dots on more than one walk get names in the order the text without names meets them. The text holds
	// the whole position, so two positions with one text are the same up to the names.
	for i, d := range orderOf(a, tok, count) {
		name[d] = i
	}
	return write()
}

// orderOf: the dots that meet more than one walk, in the order the sorted text without names meets them.
func orderOf(a *sketch, tok func(int) string, count map[int]int) []int {
	type w struct {
		s string
		b []int
	}
	type r struct {
		s  string
		ws []w
	}
	rs := make([]r, 0, len(a.regs))
	for _, bs := range a.regs {
		ws := make([]w, 0, len(bs))
		for _, b := range bs {
			s, k := leastTurnAt(b, tok)
			ws = append(ws, w{s, append(append([]int{}, b[k:]...), b[:k]...)})
		}
		slices.SortFunc(ws, func(x, y w) int { return strings.Compare(x.s, y.s) })
		var parts []string
		for _, x := range ws {
			parts = append(parts, x.s)
		}
		rs = append(rs, r{strings.Join(parts, ","), ws})
	}
	slices.SortFunc(rs, func(x, y r) int { return strings.Compare(x.s, y.s) })
	var out []int
	got := map[int]bool{}
	for _, x := range rs {
		for _, y := range x.ws {
			for _, d := range y.b {
				if count[d] > 1 && !got[d] {
					got[d] = true
					out = append(out, d)
				}
			}
		}
	}
	return out
}

func leastTurn(b []int, tok func(int) string) string {
	s, _ := leastTurnAt(b, tok)
	return s
}

// leastTurnAt: the walk as text from the start that gives the least text, and that start.
func leastTurnAt(b []int, tok func(int) string) (string, int) {
	ts := make([]string, len(b))
	for i, d := range b {
		ts[i] = tok(d)
	}
	best, at := "", 0
	for k := range b {
		s := strings.Join(ts[k:], " ")
		if k > 0 {
			s += " " + strings.Join(ts[:k], " ")
		}
		if k == 0 || s < best {
			best, at = s, k
		}
	}
	return best, at
}

// next: the positions after each line in the position, each once (by key), with their keys.
func (a *sketch) next() ([]sketch, []string) {
	var out []sketch
	var keys []string
	seen := map[string]bool{}
	put := func(c sketch) {
		c.trim()
		k := c.key()
		if !seen[k] {
			seen[k] = true
			out = append(out, c)
			keys = append(keys, k)
		}
	}
	for ri, bs := range a.regs {
		for bi, b := range bs {
			for i, u := range b {
				// Two places on one border, or a loop from one place.
				for j := i; j < len(b); j++ {
					v := b[j]
					if u == v && a.lives[u] < 2 || u != v && (a.lives[u] < 1 || a.lives[v] < 1) {
						continue
					}
					a.split(ri, bi, i, j, put)
				}
				// Two places on two borders.
				for bj := bi + 1; bj < len(bs); bj++ {
					for j, v := range bs[bj] {
						if u == v {
							continue
						}
						a.join(ri, bi, i, bj, j, put)
					}
				}
			}
		}
	}
	return out, keys
}

// with: a copy with the lives of u and v less one each and a new dot of one free end, and its number.
func (a *sketch) with(u, v int) (sketch, int) {
	c := sketch{lives: append(append([]int8{}, a.lives...), 1)}
	c.lives[u]--
	c.lives[v]--
	return c, len(a.lives)
}

// turn: walk b from its place k, all the way round.
func turn(b []int, k int) []int {
	return append(append([]int{}, b[k:]...), b[:k]...)
}

// join: a line from place i of border bi to place j of border bj in region ri.
func (a *sketch) join(ri, bi, i, bj, j int, put func(sketch)) {
	b1, b2 := a.regs[ri][bi], a.regs[ri][bj]
	u, v := b1[i], b2[j]
	c, w := a.with(u, v)
	s1 := turn(b1, i)
	if len(b1) > 1 {
		s1 = append(s1, u)
	}
	s2 := turn(b2, j)
	if len(b2) > 1 {
		s2 = append(s2, v)
	}
	m := append(append(append(s1, w), s2...), w)
	c.regs = make([][][]int, 0, len(a.regs))
	for r, bs := range a.regs {
		if r != ri {
			c.regs = append(c.regs, bs)
			continue
		}
		nb := [][]int{m}
		for k, x := range bs {
			if k != bi && k != bj {
				nb = append(nb, x)
			}
		}
		c.regs = append(c.regs, nb)
	}
	put(c)
}

// splitCap: the most borders whose sides a split tries one by one; beyond it the other borders all go to one
// side or all to the other (TestSplitCap).
const splitCap = 6

// split: a line from place i to place j of border bi in region ri (i == j: a loop from one place); the region
// splits, and the other borders go to either side.
func (a *sketch) split(ri, bi, i, j int, put func(sketch)) {
	b := turn(a.regs[ri][bi], i)
	j -= i
	u, v := b[0], b[j]
	c, w := a.with(u, v)
	var one, two []int
	if j == 0 {
		one = []int{u, w}
		two = append(append([]int{}, b...), u, w)
		if len(b) == 1 {
			two = []int{u, w}
		}
	} else {
		one = append(append([]int{}, b[:j+1]...), w)
		two = append(append(append([]int{}, b[j:]...), u), w)
	}
	var others [][]int
	for k, x := range a.regs[ri] {
		if k != bi {
			others = append(others, x)
		}
	}
	rest := make([][][]int, 0, len(a.regs)+1)
	for r, bs := range a.regs {
		if r != ri {
			rest = append(rest, bs)
		}
	}
	n := len(others)
	var sets []int
	if n <= splitCap {
		for s := range 1 << n {
			sets = append(sets, s)
		}
	} else {
		sets = []int{0, 1<<n - 1}
	}
	for _, s := range sets {
		r1, r2 := [][]int{one}, [][]int{two}
		for k, x := range others {
			if s>>k&1 == 1 {
				r1 = append(r1, x)
			} else {
				r2 = append(r2, x)
			}
		}
		d := c
		d.lives = c.lives
		d.regs = append(append(append([][][]int{}, rest...), r1), r2)
		put(d)
	}
}
