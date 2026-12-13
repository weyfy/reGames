package beads

// The game's own solver steps, on top of the shared ones (games/linegrid/solver.go). Each looks at one bead.
//
//   - Tier 1, the bead's own cell: a black bead's string runs straight through the next cell (whyBlackOn) and
//     not back the opposite way (whyBlackTurn, empty); a white bead's string runs straight through it
//     (whyWhiteOn: line on one side, line on the other; whyWhiteOff: empty on one side, empty on the other;
//     whyWhiteAcross: line across it, the other two sides empty; whyWhiteCant: it can not run one way across, so
//     it runs the other).
//   - Tier 2, one cell further: a black bead can not send its string a way where the string could not run
//     straight through the next cell: off the board, a piece already empty, or a black bead next (whyBlackNo);
//     a black bead whose string can not go one way goes the opposite way (whyBlackTurn, line); a white bead's
//     string turns in the cell before it or after it, so when it runs straight through one, it turns in the
//     other (whyWhiteTurn); every way the string can pass one bead, with its next cells, has the same mark on a
//     piece (whyWays); and the shared loop step.

import (
	"slices"
	"strconv"
	"sync/atomic"

	"gamespaper/games/linegrid"
)

// The beads; a cell without one is none.
const (
	none  int8 = 0
	black int8 = 1
	white int8 = 2
)

const (
	whyBlackNo = linegrid.WhyGame + iota
	whyBlackTurn
	whyBlackOn
	whyWhiteOn
	whyWhiteOff
	whyWhiteAcross
	whyWhiteCant
	whyWhiteTurn
	whyWays
)

// grids: per size, the grid of cells.
var grids = map[int]*linegrid.Grid{}

func init() {
	for _, n := range sizes {
		grids[n] = linegrid.NewGrid(n, n, "cell", "string", nil)
		allWays[n] = waysOf(grids[n], n)
	}
}

// rules: the beads of one puzzle. gentle: the puzzle is Gentle, so the step "every way of one bead marks this
// piece the same" (agree) is one of tier 1, taken when the single-bead steps find nothing; for Fair and Strong
// it is one of tier 2.
type rules struct {
	n      int
	g      *linegrid.Grid
	beads  []int8
	gentle bool
}

func newRules(n int, beads []int8, gentle bool) *rules {
	return &rules{n: n, g: grids[n], beads: beads, gentle: gentle}
}

// The words of a direction: where the string goes, which side of a cell, which cell next to it.
var (
	dirWord  = [4]string{"up", "right", "down", "left"}
	sideWord = [4]string{"top", "right", "bottom", "left"}
	cellWord = [4]string{"above", "right of", "below", "left of"}
)

// side: the piece from cell p in direction d, or -1 off the board.
func (r *rules) side(p, d int) int { return r.g.Side(p, d) }

// mark: the mark of the piece from p in direction d; off the board counts as empty.
func (r *rules) mark(st []int8, p, d int) int8 {
	if e := r.side(p, d); e >= 0 {
		return st[e]
	}
	return linegrid.Cross
}

// armOK: a black bead at p can still send its string in direction d: the piece and the next one straight on
// are not empty and on the board, and the next cell holds no black bead.
func (r *rules) armOK(st []int8, p, d int) bool {
	q := r.g.Step(p, d)
	return q >= 0 && r.mark(st, p, d) != linegrid.Cross && r.mark(st, q, d) != linegrid.Cross && r.beads[q] != black
}

// stepCalls counts the calls of Step in every solver. Only tests read it: TestGeneratorTime bounds the maker's
// work by it, the same on a busy machine as on an idle one.
var stepCalls atomic.Int64

func (r *rules) Step(s *linegrid.Solver, tier int) bool {
	stepCalls.Add(1)
	if tier == 2 && r.far(s) {
		return true
	}
	if tier == 2 {
		return !r.gentle && r.agree(s, 2)
	}
	if tier != 1 {
		return false
	}
	return r.single(s) || r.gentle && r.agree(s, 1)
}

// single takes one step of tier 1 from one bead's own cell and the string already at it.
func (r *rules) single(s *linegrid.Solver) bool {
	st := s.St
	set := r.setter(s, 1)
	for p, b := range r.beads {
		switch b {
		case black:
			for d := 0; d < 4; d++ {
				if r.mark(st, p, d) == linegrid.Line {
					if set(p, r.g.Step(p, d), d, linegrid.Line, whyBlackOn) || set(p, p, (d+2)%4, linegrid.Cross, whyBlackTurn) {
						return true
					}
				}
			}
		case white:
			for d := 0; d < 4; d++ {
				o := (d + 2) % 4
				switch r.mark(st, p, d) {
				case linegrid.Line:
					if set(p, p, o, linegrid.Line, whyWhiteOn) || set(p, p, (d+1)%4, linegrid.Cross, whyWhiteAcross) ||
						set(p, p, (d+3)%4, linegrid.Cross, whyWhiteAcross) {
						return true
					}
				case linegrid.Cross:
					if set(p, p, o, linegrid.Cross, whyWhiteOff) || set(p, p, (d+1)%4, linegrid.Line, whyWhiteCant) ||
						set(p, p, (d+3)%4, linegrid.Line, whyWhiteCant) {
						return true
					}
				}
			}
		}
	}
	return false
}

// setter: set(p, q, d, m, why) marks the piece from cell q in direction d, for the bead at p; Says is the
// direction from the bead.
func (r *rules) setter(s *linegrid.Solver, tier int) func(p, q, d int, m int8, why int) bool {
	return func(p, q, d int, m int8, why int) bool {
		e := r.side(q, d)
		if e < 0 || s.St[e] != linegrid.Open {
			return false
		}
		s.SetStep(linegrid.Step{E: e, M: m, Why: why, Tier: tier, At: p, Says: dirWord[d]})
		return true
	}
}

// far takes one step of tier 2 that looks past a bead's own cell, into the next one. (As a single step, it
// made Gentle and Fair too alike: hardly a loop needed tier 2.)
func (r *rules) far(s *linegrid.Solver) bool {
	set := r.setter(s, 2)
	for p, b := range r.beads {
		switch b {
		case black:
			for d := 0; d < 4; d++ {
				if r.farBlack(s.St, p, d, set) {
					return true
				}
			}
		case white:
			if r.farWhite(s.St, p, set) {
				return true
			}
		}
	}
	return false
}

// farBlack: the black bead at p can not send its string d (it could not run straight through the next cell),
// or it can not send it the opposite way, so it must go d.
func (r *rules) farBlack(st []int8, p, d int, set func(p, q, d int, m int8, why int) bool) bool {
	return !r.armOK(st, p, d) && set(p, p, d, linegrid.Cross, whyBlackNo) ||
		!r.armOK(st, p, (d+2)%4) && set(p, p, d, linegrid.Line, whyBlackTurn)
}

// farWhite: straight through p along d, and the cell beyond on one side runs straight on, so the other side
// turns.
func (r *rules) farWhite(st []int8, p int, set func(p, q, d int, m int8, why int) bool) bool {
	for d := 0; d < 4; d++ {
		if r.mark(st, p, d) != linegrid.Line || r.mark(st, p, (d+2)%4) != linegrid.Line {
			continue
		}
		q, q2 := r.g.Step(p, d), r.g.Step(p, (d+2)%4)
		if r.mark(st, q, d) == linegrid.Line && set(p, q2, (d+2)%4, linegrid.Cross, whyWhiteTurn) {
			return true
		}
	}
	return false
}

func (r *rules) Broken(s *linegrid.Solver) string {
	for p := range r.beads {
		if why := r.Bad(s.St, p); why != "" {
			return why
		}
	}
	return ""
}

// Bad: what the marks break at the bead at p, as "the black bead in row 2, column 3 could not turn ...", or "".
func (r *rules) Bad(st []int8, p int) string {
	switch r.beads[p] {
	case black:
		for d := 0; d < 4; d++ {
			if r.mark(st, p, d) == linegrid.Line && (!r.armOK(st, p, d) || r.mark(st, p, (d+2)%4) == linegrid.Line) {
				return r.name(p) + " could not turn with its string straight on both sides"
			}
		}
		if !(r.armOK(st, p, 0) || r.armOK(st, p, 2)) || !(r.armOK(st, p, 1) || r.armOK(st, p, 3)) {
			return r.name(p) + " could not turn with its string straight on both sides"
		}
	case white:
		for d := 0; d < 4; d++ {
			e := (d + 1) % 4
			if r.mark(st, p, d) == linegrid.Line && (r.mark(st, p, (d+2)%4) == linegrid.Cross || r.mark(st, p, e) == linegrid.Line) ||
				r.mark(st, p, d) == linegrid.Cross && r.mark(st, p, e) == linegrid.Cross {
				return r.name(p) + " would not have its string straight through it"
			}
		}
		for d := 0; d < 2; d++ {
			if r.mark(st, p, d) == linegrid.Line && r.mark(st, p, d+2) == linegrid.Line &&
				r.mark(st, r.g.Step(p, d), d) == linegrid.Line && r.mark(st, r.g.Step(p, d+2), d+2) == linegrid.Line {
				return r.name(p) + " would have its string run straight on both sides"
			}
		}
	}
	if b := r.beads[p]; (b == black || b == white) && !slices.ContainsFunc(allWays[r.n][b][p], func(w []pm) bool { return fits(st, w) }) {
		return r.name(p) + " could not have its string pass it as its rule says"
	}
	return ""
}

// pm: a piece and its mark in one way a bead can be passed.
type pm struct {
	e int
	m int8
}

// ways: every way the string can pass the bead at p that fits the marks, with its next cells: a black bead's
// string turns, runs on straight through both next cells, and leaves their other sides empty; a white bead's
// string runs straight and turns in the next cell on one side (the piece straight on beyond it is empty).
func (r *rules) ways(st []int8, p int) [][]pm {
	b := r.beads[p]
	if b != black && b != white {
		return nil
	}
	var out [][]pm
	for _, w := range allWays[r.n][b][p] {
		if fits(st, w) {
			out = append(out, w)
		}
	}
	return out
}

// fits: no piece of the way has the other mark.
func fits(st []int8, w []pm) bool {
	for _, x := range w {
		if x.e >= 0 && st[x.e] != linegrid.Open && st[x.e] != x.m {
			return false
		}
	}
	return true
}

// allWays: per size, bead and cell, every way the string can pass that bead there before any mark is set, worked
// out once (the solver asks for them all the time). A way that needs line off the board is left out. Callers do
// not change them.
var allWays = map[int][3][][][]pm{}

func waysOf(g *linegrid.Grid, n int) [3][][][]pm {
	var out [3][][][]pm
	L, X := linegrid.Line, linegrid.Cross
	add := func(b int8, p int, w []pm) {
		for _, x := range w {
			if x.e < 0 && x.m == L {
				return
			}
		}
		out[b][p] = append(out[b][p], w)
	}
	side := g.Side
	for _, b := range []int8{black, white} {
		out[b] = make([][][]pm, n*n)
	}
	for p := range n * n {
		for _, v := range []int{0, 2} {
			for _, h := range []int{1, 3} {
				qv, qh := g.Step(p, v), g.Step(p, h)
				if qv < 0 || qh < 0 {
					continue
				}
				add(black, p, []pm{{side(p, v), L}, {side(qv, v), L}, {side(p, h), L}, {side(qh, h), L},
					{side(p, (v+2)%4), X}, {side(p, (h+2)%4), X}, {side(qv, 1), X}, {side(qv, 3), X},
					{side(qh, 0), X}, {side(qh, 2), X}})
			}
		}
		for a := 0; a < 2; a++ {
			for _, t := range []int{a, a + 2} {
				q := g.Step(p, t)
				if q < 0 {
					continue
				}
				add(white, p, []pm{{side(p, a), L}, {side(p, a+2), L}, {side(p, a+1), X}, {side(p, (a+3)%4), X},
					{side(q, t), X}})
			}
		}
	}
	return out
}

// agree: a step of the given tier: a piece that every way of one bead marks the same.
func (r *rules) agree(s *linegrid.Solver, tier int) bool {
	for p, b := range r.beads {
		if b == none {
			continue
		}
		ws := r.ways(s.St, p)
		if len(ws) == 0 {
			continue
		}
		for _, x := range ws[0] {
			if x.e < 0 || s.St[x.e] != linegrid.Open {
				continue
			}
			all := true
			for _, w := range ws[1:] {
				all = all && slices.Contains(w, x)
			}
			if all {
				s.SetStep(linegrid.Step{E: x.e, M: x.m, Why: whyWays, Tier: tier, At: p})
				return true
			}
		}
	}
	return false
}

// Short: with every piece marked, each bead lies on the string and keeps its rule.
func (r *rules) Short(marks []int8) string {
	for p, b := range r.beads {
		if b == none {
			continue
		}
		if !r.Holds(marks, p) {
			return r.name(p) + " does not keep its rule"
		}
	}
	return ""
}

// Holds: the bead at p keeps its rule: the string passes it, turns or runs straight as it should, and runs
// straight on (black) or turns next to it (white). Open pieces count as empty; a turn next to a white bead must
// be drawn, so the page shows a bead as kept only when it is.
func (r *rules) Holds(marks []int8, p int) bool {
	var on [4]bool
	k := 0
	for d := 0; d < 4; d++ {
		on[d] = r.mark(marks, p, d) == linegrid.Line
		if on[d] {
			k++
		}
	}
	if k != 2 {
		return false
	}
	straight := on[0] && on[2] || on[1] && on[3]
	if r.beads[p] == black {
		if straight {
			return false
		}
		for d := 0; d < 4; d++ {
			if on[d] && r.mark(marks, r.g.Step(p, d), d) != linegrid.Line {
				return false
			}
		}
		return true
	}
	if !straight {
		return false
	}
	for d := 0; d < 4; d++ {
		if q := r.g.Step(p, d); on[d] && (r.mark(marks, q, (d+1)%4) == linegrid.Line || r.mark(marks, q, (d+3)%4) == linegrid.Line) {
			return true // the string turns in the next cell
		}
	}
	return false
}

func (r *rules) Must(p int) string {
	if p >= len(r.beads) || r.beads[p] == none {
		return ""
	}
	return r.name(p)
}

// name: "the black bead in row 2, column 3".
func (r *rules) name(p int) string {
	c := "black"
	if r.beads[p] == white {
		c = "white"
	}
	return "the " + c + " bead in row " + strconv.Itoa(p/r.n+1) + ", column " + strconv.Itoa(p%r.n+1)
}

func (r *rules) Reason(st linegrid.Step) string {
	b := linegrid.Cap(r.name(st.At))
	d := slices.Index(dirWord[:], st.Says)
	o := dirWord[(d+2)%4]
	switch st.Why {
	case whyBlackNo:
		return b + " can not send its string " + st.Says + ". The string could not run straight through the next cell. So this piece stays empty."
	case whyBlackTurn:
		if st.M == linegrid.Line {
			return b + " can not send its string " + o + ". It must go " + st.Says + " or " + o + ", so this piece is string."
		}
		return b + " already sends its string " + o + ", and it turns. So this piece stays empty."
	case whyBlackOn:
		return b + " sends its string " + st.Says + ", and it runs straight through the next cell. So this piece is string."
	case whyWhiteOn:
		return "The string enters " + r.name(st.At) + " at its " + sideWord[(d+2)%4] + " side and runs straight through. So this piece is string."
	case whyWhiteOff:
		return "The string can not leave " + r.name(st.At) + " at its " + sideWord[(d+2)%4] + " side. So it does not run straight through that way, and this piece stays empty."
	case whyWhiteAcross:
		return "The string runs straight through " + r.name(st.At) + " the other way. So this piece stays empty."
	case whyWhiteCant:
		return "The string can not run straight through " + r.name(st.At) + " the other way. So this piece is string."
	case whyWays:
		if st.M == linegrid.Line {
			return "Every way the string can pass " + r.name(st.At) + " has string on this piece. So it is string."
		}
		return "Every way the string can pass " + r.name(st.At) + " leaves this piece empty. So it stays empty."
	}
	return "The string runs straight through " + r.name(st.At) + " and through the cell " + cellWord[(d+2)%4] + " it. So it turns in the cell " + cellWord[d] + " it, and this piece stays empty."
}
