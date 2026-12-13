package railway

// The game's own solver steps, on top of the shared ones (games/linegrid/solver.go). The cells are the points of
// the grid; each cell on the edge has one more piece, out of the board, and only the two gates' are track.
//
//   - Tier 1, single steps, each about one row or column: a row that already has its count of cells with track
//     takes no more, so the track enters none of its other cells (whyFull); a row in which only as many cells as
//     its count can still hold track needs them all, so such a cell with two ways left takes both (whyNeeds).
//   - Tier 2, a row line and the gates: the track crosses the line between two rows (or two columns) an even
//     number of times when both gates or none lie on one side of it, else an odd number, so the last open piece
//     across that line follows (whyEven). The shared loop step is tier 2 too.

import (
	"strconv"

	"gamespaper/games/linegrid"
)

const (
	whyFull = linegrid.WhyGame + iota
	whyNeeds
	whyEven
)

// grids: per size, the grid of cells and the 4n pieces out of the board (outs).
var grids = map[int]*linegrid.Grid{}

func init() {
	for _, n := range sizes {
		grids[n] = linegrid.NewGrid(n, n, "cell", "track", outCells(n))
	}
}

// outCells: per side of the board's edge, numbered clockwise from the top left (top: columns 1 to n, then right:
// rows 1 to n, bottom: columns 1 to n, left: rows 1 to n), the cell it belongs to.
func outCells(n int) []int {
	out := make([]int, 4*n)
	for k := 0; k < n; k++ {
		out[k] = k
		out[n+k] = k*n + n - 1
		out[2*n+k] = (n-1)*n + k
		out[3*n+k] = k * n
	}
	return out
}

// outDir: the direction of edge side k from its cell (0 up, 1 right, 2 down, 3 left).
func outDir(n, k int) int { return k / n }

// outPiece: the piece of edge side k.
func outPiece(g *linegrid.Grid, k int) int { return 2*g.R*(g.C-1) + k }

// side: the piece from cell p in direction d, through the edge too.
func side(g *linegrid.Grid, p, d int) int {
	if e := g.Side(p, d); e >= 0 {
		return e
	}
	n := g.R
	r, c := p/n, p%n
	switch d {
	case 0:
		return outPiece(g, c)
	case 1:
		return outPiece(g, n+r)
	case 2:
		return outPiece(g, 2*n+c)
	}
	return outPiece(g, 3*n+r)
}

// rules: the counts of one puzzle, rows then columns.
type rules struct {
	n     int
	g     *linegrid.Grid
	count []int8 // rows 0..n-1, then columns n..2n-1
	gates [2]int // edge sides
}

func newRules(n int, count []int8, gates [2]int) *rules {
	return &rules{n: n, g: grids[n], count: count, gates: gates}
}

// cells: the cells of line l (a row, or a column from n on).
func (r *rules) cells(l int) []int {
	n := r.n
	out := make([]int, n)
	for k := range out {
		if l < n {
			out[k] = l*n + k
		} else {
			out[k] = k*n + l - n
		}
	}
	return out
}

// tally: in line l, the cells with track and the cells that still can hold it (track, or two ways open).
func (r *rules) tally(lines, opens []int, l int) (has, can int) {
	for _, p := range r.cells(l) {
		if lines[p] > 0 {
			has++
		}
		if lines[p] > 0 || opens[p] >= 2 {
			can++
		}
	}
	return
}

func (r *rules) Step(s *linegrid.Solver, tier int) bool {
	if tier == 1 {
		for l, k := range r.count {
			has, can := r.tally(s.Lines, s.Opens, l)
			for _, p := range r.cells(l) {
				if s.Lines[p] > 0 || s.Opens[p] == 0 {
					continue
				}
				if has == int(k) {
					s.Set(r.firstOpen(s, p), linegrid.Cross, whyFull, 1, l*r.n*r.n+p)
					return true
				}
				if can == int(k) && s.Opens[p] == 2 {
					s.Set(r.firstOpen(s, p), linegrid.Line, whyNeeds, 1, l*r.n*r.n+p)
					return true
				}
			}
		}
		return false
	}
	if tier != 2 {
		return false
	}
	for b := 0; b < 2*(r.n-1); b++ {
		across, gates := r.border(b)
		open, lines := -1, 0
		for _, e := range across {
			switch s.St[e] {
			case linegrid.Open:
				if open >= 0 {
					open = -2
				} else if open == -1 {
					open = e
				}
			case linegrid.Line:
				lines++
			}
		}
		if open < 0 {
			continue
		}
		m := linegrid.Cross
		if (lines+gates)%2 == 1 {
			m = linegrid.Line
		}
		s.Set(open, m, whyEven, 2, b)
		return true
	}
	return false
}

func (r *rules) firstOpen(s *linegrid.Solver, p int) int {
	for _, e := range r.g.At[p] {
		if s.St[e] == linegrid.Open {
			return e
		}
	}
	return -1
}

// border: line b between rows b and b+1 (or from n-1 on, between columns b-n+1 and b-n+2): the pieces across
// it, and the gates whose cells lie above it (or left of it). Each cell has two pieces of track or none, so the
// pieces across it and those gates are even together.
func (r *rules) border(b int) (across []int, gates int) {
	n := r.n
	for k := 0; k < n; k++ {
		if b < n-1 {
			across = append(across, r.g.Down(b, k))
		} else {
			across = append(across, r.g.Across(k, b-(n-1)))
		}
	}
	for _, k := range r.gates {
		p := outCells(n)[k]
		if b < n-1 && p/n <= b || b >= n-1 && p%n <= b-(n-1) {
			gates++
		}
	}
	return
}

func (r *rules) Broken(s *linegrid.Solver) string {
	for l, k := range r.count {
		has, can := r.tally(s.Lines, s.Opens, l)
		if has > int(k) {
			return r.lineName(l) + " would have more than " + cellsWord(int(k)) + " with track"
		}
		if can < int(k) {
			return r.lineName(l) + " could no longer get " + cellsWord(int(k)) + " with track"
		}
	}
	return ""
}

// Short: a row or column whose count the track does not meet.
func (r *rules) Short(marks []int8) string {
	lines, opens := r.points(marks)
	for l, k := range r.count {
		if has, _ := r.tally(lines, opens, l); has != int(k) {
			return r.lineName(l) + " has " + cellsWord(has) + " with track, not " + strconv.Itoa(int(k))
		}
	}
	return ""
}

// points: per cell, its line pieces and its open pieces.
func (r *rules) points(marks []int8) (lines, opens []int) {
	lines, opens = make([]int, r.g.Points), make([]int, r.g.Points)
	for e, m := range marks {
		for _, p := range r.g.Ends[e] {
			switch m {
			case linegrid.Line:
				lines[p]++
			case linegrid.Open:
				opens[p]++
			}
		}
	}
	return
}

// Must: no cell has to be passed for itself; the counts say it (whyNeeds).
func (r *rules) Must(p int) string { return "" }

// lineName: "row 3", "column 2" (from 1).
func (r *rules) lineName(l int) string {
	if l < r.n {
		return "row " + strconv.Itoa(l+1)
	}
	return "column " + strconv.Itoa(l-r.n+1)
}

func cellsWord(k int) string { return linegrid.Plural(k, "cell", "cells") }

func (r *rules) Reason(st linegrid.Step) string {
	switch st.Why {
	case whyFull, whyNeeds:
		n2 := r.n * r.n
		l, p := st.At/n2, st.At%n2
		cell := "the cell in " + r.g.Where(p)
		k := int(r.count[l])
		if st.Why == whyFull && k == 0 {
			return linegrid.Cap(r.lineName(l)) + " has the number 0. The track does not enter " + cell + ". So this piece stays empty."
		}
		if st.Why == whyFull {
			return linegrid.Cap(r.lineName(l)) + " already has its " + cellsWord(k) + " with track. The track does not enter " +
				cell + ". So this piece stays empty."
		}
		return linegrid.Cap(r.lineName(l)) + " needs " + cellsWord(k) + " with track, and only " + strconv.Itoa(k) +
			" can still hold it. So the track passes " + cell + ". Only two ways are left there, so this piece is track."
	case whyEven:
		b := st.At
		_, gates := r.border(b)
		what := "rows " + strconv.Itoa(b+1) + " and " + strconv.Itoa(b+2)
		if b >= r.n-1 {
			what = "columns " + strconv.Itoa(b-r.n+2) + " and " + strconv.Itoa(b-r.n+3)
		}
		times, why := "an even", "Both gates lie on one side"
		if gates == 1 {
			times, why = "an odd", "The gates lie on the two sides"
		}
		so := "stays empty"
		if st.M == linegrid.Line {
			so = "is track"
		}
		return why + " of the border between " + what + ". So the track crosses that border " + times +
			" number of times. This is the last open piece there, so it " + so + "."
	}
	return ""
}
