package hedge

// The game's own solver steps, on top of the shared ones (games/linegrid/solver.go).
//
//   - Tier 1, single steps, each about one number: a number that has all its sides takes no more (whyHas); a
//     number that needs every side it has left takes them all (whyNeeds).
//   - Tier 2, a number and the dots at its corners: of the ways a number can take its sides, only those in which
//     no corner dot is left with a single piece of hedge can be right; a side that all of them agree on follows
//     (whyCorners). The shared loop step is tier 2 too.

import (
	"strconv"

	"gamespaper/games/linegrid"
)

const (
	whyHas = linegrid.WhyGame + iota
	whyNeeds
	whyCorners
)

// rules: the numbers of one puzzle on its grid of (n+1) by (n+1) dots.
type rules struct {
	n     int
	g     *linegrid.Grid
	clues []int8 // per cell: 0 to 3, or none (-1)
}

const none int8 = -1

// sides: per size, for each cell, its four sides (top, right, bottom, left).
var sides = map[int][][4]int{}

// corners: per size, for each cell, its four corner dots (top left, top right, bottom right, bottom left).
var corners = map[int][][4]int{}

// grids: per size, the grid of dots.
var grids = map[int]*linegrid.Grid{}

func init() {
	for _, n := range sizes {
		g := linegrid.NewGrid(n+1, n+1, "dot", "hedge", nil)
		grids[n] = g
		for r := 0; r < n; r++ {
			for c := 0; c < n; c++ {
				sides[n] = append(sides[n], [4]int{g.Across(r, c), g.Down(r, c+1), g.Across(r+1, c), g.Down(r, c)})
				d := r*(n+1) + c
				corners[n] = append(corners[n], [4]int{d, d + 1, d + n + 2, d + n + 1})
			}
		}
	}
}

func newRules(n int, clues []int8) *rules { return &rules{n: n, g: grids[n], clues: clues} }

func (r *rules) count(st []int8, i int) (lines, opens int) {
	for _, e := range sides[r.n][i] {
		switch st[e] {
		case linegrid.Line:
			lines++
		case linegrid.Open:
			opens++
		}
	}
	return
}

func (r *rules) Step(s *linegrid.Solver, tier int) bool {
	if tier == 1 {
		for i, k := range r.clues {
			if k == none {
				continue
			}
			lines, opens := r.count(s.St, i)
			if opens == 0 {
				continue
			}
			for _, e := range sides[r.n][i] {
				if s.St[e] != linegrid.Open {
					continue
				}
				if lines == int(k) {
					s.Set(e, linegrid.Cross, whyHas, 1, i)
					return true
				}
				if lines+opens == int(k) {
					s.Set(e, linegrid.Line, whyNeeds, 1, i)
					return true
				}
			}
		}
		return false
	}
	for i, k := range r.clues {
		if k == none {
			continue
		}
		if _, opens := r.count(s.St, i); opens == 0 {
			continue
		}
		if e, m, ok := r.corners(s, i); ok {
			s.Set(e, m, whyCorners, 2, i)
			return true
		}
	}
	return false
}

// ways: the ways number i can take its sides (bit k: side k is hedge) that fit the marks and leave no corner dot
// with a single piece of hedge, as far as the marks around the dot show.
func (r *rules) ways(s *linegrid.Solver, i int) []int {
	sd, cn := sides[r.n][i], corners[r.n][i]
	var out []int
	for w := 0; w < 16; w++ {
		if popcount(w) != int(r.clues[i]) {
			continue
		}
		fits := true
		for k, e := range sd {
			on := w>>k&1 == 1
			if s.St[e] == linegrid.Line && !on || s.St[e] == linegrid.Cross && on {
				fits = false
			}
		}
		for k := 0; fits && k < 4; k++ {
			a, b := sd[cornerSides[k][0]], sd[cornerSides[k][1]]
			in := w>>cornerSides[k][0]&1 + w>>cornerSides[k][1]&1
			lines, opens := 0, 0
			for _, e := range s.G.At[cn[k]] {
				if e == a || e == b {
					continue
				}
				switch s.St[e] {
				case linegrid.Line:
					lines++
				case linegrid.Open:
					opens++
				}
			}
			// The dot ends with no piece of hedge or with two.
			if total := in + lines; total > 2 || total == 1 && opens == 0 {
				fits = false
			}
		}
		if fits {
			out = append(out, w)
		}
	}
	return out
}

// cornerSides: for each corner of a cell (top left, top right, bottom right, bottom left), its two sides.
var cornerSides = [4][2]int{{0, 3}, {0, 1}, {1, 2}, {2, 3}}

func popcount(w int) int {
	k := 0
	for ; w != 0; w &= w - 1 {
		k++
	}
	return k
}

// corners: an open side of number i that every way agrees on, and its mark.
func (r *rules) corners(s *linegrid.Solver, i int) (int, int8, bool) {
	ws := r.ways(s, i)
	if len(ws) == 0 {
		return 0, 0, false // a broken number: Broken says so
	}
	for k, e := range sides[r.n][i] {
		if s.St[e] != linegrid.Open {
			continue
		}
		on, off := 0, 0
		for _, w := range ws {
			if w>>k&1 == 1 {
				on++
			} else {
				off++
			}
		}
		if off == 0 {
			return e, linegrid.Line, true
		}
		if on == 0 {
			return e, linegrid.Cross, true
		}
	}
	return 0, 0, false
}

func (r *rules) Broken(s *linegrid.Solver) string {
	for i, k := range r.clues {
		if k == none {
			continue
		}
		lines, opens := r.count(s.St, i)
		if lines > int(k) {
			return r.name(i) + " would have too many sides of hedge"
		}
		if lines+opens < int(k) {
			return r.name(i) + " could no longer get its sides"
		}
	}
	return ""
}

func (r *rules) Short(marks []int8) string {
	for i, k := range r.clues {
		if k == none {
			continue
		}
		if lines, _ := r.count(marks, i); lines != int(k) {
			return r.name(i) + " is not met"
		}
	}
	return ""
}

func (r *rules) Must(int) string { return "" }

// name: "the 2 in row 1, column 3".
func (r *rules) name(i int) string {
	return "the " + strconv.Itoa(int(r.clues[i])) + " in row " + strconv.Itoa(i/r.n+1) + ", column " + strconv.Itoa(i%r.n+1)
}

func (r *rules) Reason(st linegrid.Step) string {
	k := int(r.clues[st.At])
	switch st.Why {
	case whyHas:
		if k == 0 {
			return linegrid.Cap(r.name(st.At)) + " takes no hedge, so this piece stays empty."
		}
		return linegrid.Cap(r.name(st.At)) + " already has " + sidesWord(k) + " of hedge, so this piece stays empty."
	case whyNeeds:
		return linegrid.Cap(r.name(st.At)) + " needs every side it has left, so this piece is hedge."
	}
	so := "has hedge on this piece. So it is hedge."
	if st.M == linegrid.Cross {
		so = "leaves this piece empty. So it stays empty."
	}
	return "Give " + r.name(st.At) + " its sides and leave no dot at a loose end. Every way to do that " + so
}

func sidesWord(k int) string {
	return [...]string{"", "its one side", "its two sides", "its three sides"}[k]
}
