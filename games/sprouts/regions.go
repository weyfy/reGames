package sprouts

import (
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Regions: the parts of the paper the lines cut it into, found by walking the faces of the drawing.
//
// The drawing is a plane graph: the dots, and two edges for each line (from its first dot to its new dot, and
// on to its last dot). Each edge has two sides (half-edges). At each dot the half-edges that leave it are
// sorted by the angle of their first step. Walking a face: arrive at a dot along a half-edge, leave along the
// half-edge that comes next after the way back in that order. Every face of a connected part of the drawing is
// one such walk. One face of each part is its outside (its area, by the shoelace sum, has the other sign);
// a part lies in the smallest inner face of another part that holds one of its dots (a count of crossings
// on a ray), or in the paper's outside. A region is an inner face with the outsides of the parts that lie in
// it, or the paper's outside with the parts that lie in no inner face.
//
// A dot touches a region with each corner between two of its lines (a dot without lines: one corner). Two
// free ends can be joined when their corners lie in the same region; a loop needs two free ends at a corner's
// dot. All on whole numbers.

type hedge struct {
	line, part int // the line, and 0: from its first dot to its new dot, 1: on to its last dot
	rev        bool
	from, to   int
	dir        pt // the first step from the dot it leaves
}

// points: the chain of a half-edge, in its own direction.
func (p *pos) points(h hedge) []pt {
	l := &p.lines[h.line]
	var ps []pt
	if h.part == 0 {
		ps = l.P[:l.K+1]
	} else {
		ps = l.P[l.K:]
	}
	if !h.rev {
		return ps
	}
	out := make([]pt, len(ps))
	for i := range ps {
		out[i] = ps[len(ps)-1-i]
	}
	return out
}

// topo is the region structure of a drawing.
type topo struct {
	hs      []hedge
	outs    [][]int // per dot: the half-edges that leave it, by angle
	face    []int   // per half-edge: its face
	region  []int   // per face: its region
	corners [][]int // per dot: the region of each corner (corner i lies after outs[i]); a dot without lines: one
	regions int
}

func (p *pos) topo() *topo {
	t := &topo{outs: make([][]int, len(p.dots))}
	for li := range p.lines {
		l := &p.lines[li]
		for part := range 2 {
			a, b := l.A, l.C
			ps := l.P[:l.K+1]
			if part == 1 {
				a, b, ps = l.C, l.B, l.P[l.K:]
			}
			n := len(ps)
			t.hs = append(t.hs, hedge{li, part, false, a, b, ps[1].sub(ps[0])},
				hedge{li, part, true, b, a, ps[n-2].sub(ps[n-1])})
		}
	}
	for i, h := range t.hs {
		t.outs[h.from] = append(t.outs[h.from], i)
	}
	for d := range t.outs {
		o := t.outs[d]
		sort.Slice(o, func(i, j int) bool { return angLess(t.hs[o[i]].dir, t.hs[o[j]].dir) })
	}
	// The place of each half-edge in the list of its dot.
	at := make([]int, len(t.hs))
	for d := range t.outs {
		for k, h := range t.outs[d] {
			at[h] = k
		}
	}
	next := func(h int) int {
		tw := h ^ 1 // the way back leaves the dot h arrives at
		o := t.outs[t.hs[tw].from]
		return o[(at[tw]+1)%len(o)]
	}
	// The faces.
	t.face = make([]int, len(t.hs))
	for i := range t.face {
		t.face[i] = -1
	}
	var area []int64
	var walks [][]int
	for h := range t.hs {
		if t.face[h] >= 0 {
			continue
		}
		f := len(area)
		var a int64
		var walk []int
		for e := h; t.face[e] < 0; e = next(e) {
			t.face[e] = f
			walk = append(walk, e)
			ps := p.points(t.hs[e])
			for i := 0; i+1 < len(ps); i++ {
				a += cross(ps[i], ps[i+1])
			}
		}
		area = append(area, a)
		walks = append(walks, walk)
	}
	// The connected parts (by the dots), and each part's outside: the face of the least area (see outsideSign).
	part := make([]int, len(p.dots))
	for i := range part {
		part[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		for part[x] != x {
			part[x] = part[part[x]]
			x = part[x]
		}
		return x
	}
	for _, h := range t.hs {
		part[find(h.from)] = find(h.to)
	}
	outside := map[int]int{} // part root → its outside face
	for f, w := range walks {
		r := find(t.hs[w[0]].from)
		g, ok := outside[r]
		if !ok || outsideSign*area[f] > outsideSign*area[g] || area[f] == area[g] && f < g {
			outside[r] = f
		}
	}
	isOut := make([]bool, len(area))
	for _, f := range outside {
		isOut[f] = true
	}
	// Regions: one per inner face, and the paper's outside (the last).
	t.region = make([]int, len(area))
	n := 0
	for f := range area {
		if !isOut[f] {
			t.region[f] = n
			n++
		}
	}
	paper := n
	t.regions = n + 1
	// The region each part lies in: the inner face of least area, of another part, that holds its first dot.
	in := map[int]int{}
	roots := []int{}
	for d := range p.dots {
		if r := find(d); r == d {
			roots = append(roots, r)
		}
	}
	for _, r := range roots {
		q := p.dots[firstDot(find, r, len(p.dots))]
		best, ba := paper, int64(0)
		for f, w := range walks {
			if isOut[f] || find(t.hs[w[0]].from) == r {
				continue
			}
			a := area[f]
			if a < 0 {
				a = -a
			}
			if (best == paper || a < ba) && p.inside(q, w, t) {
				best, ba = t.region[f], a
			}
		}
		in[r] = best
	}
	for f, w := range walks {
		if isOut[f] {
			t.region[f] = in[find(t.hs[w[0]].from)]
		}
	}
	// Corners.
	t.corners = make([][]int, len(p.dots))
	for d := range p.dots {
		o := t.outs[d]
		if len(o) == 0 {
			t.corners[d] = []int{in[find(d)]}
			continue
		}
		c := make([]int, len(o))
		for k := range o {
			// The corner after outs[k] (by angle) is walked by the half-edge that arrives along outs[k+1]...
			// arriving along the way back of outs[k+1], the walk leaves along outs[k+1]'s successor: so the
			// corner between outs[k] and outs[k+1] belongs to the face of the half-edge arriving along outs[k].
			c[k] = t.region[t.face[o[k]^1]]
		}
		t.corners[d] = c
	}
	return t
}

// outsideSign: +1 when a part's outside face has the largest shoelace sum of its faces, -1 the least
// (TestOutsideSign: a loop's two faces).
const outsideSign = -1

func firstDot(find func(int) int, r, n int) int {
	for d := 0; d < n; d++ {
		if find(d) == r {
			return d
		}
	}
	return r
}

// inside: q lies within the closed walk w (a face's boundary; q is on none of its lines). A horizontal ray
// from q to the right crosses the walk an odd number of times; a line walked twice counts twice.
func (p *pos) inside(q pt, w []int, t *topo) bool {
	odd := false
	for _, e := range w {
		ps := p.points(t.hs[e])
		for i := 0; i+1 < len(ps); i++ {
			a, b := ps[i], ps[i+1]
			if (a.Y > q.Y) == (b.Y > q.Y) {
				continue
			}
			// The crossing lies right of q: the sign of the cross product, by the direction in y.
			o := orient(a, b, q)
			if b.Y > a.Y && o > 0 || b.Y < a.Y && o < 0 {
				odd = !odd
			}
		}
	}
	return odd
}

// regionDots: per region, the dots with a free end that touch it (each once, in order).
func (p *pos) regionDots(t *topo) [][]int {
	out := make([][]int, t.regions)
	for d, cs := range t.corners {
		if p.free(d) == 0 {
			continue
		}
		for _, r := range cs {
			if !slices.Contains(out[r], d) {
				out[r] = append(out[r], d)
			}
		}
	}
	return out
}

// moves: a line can be drawn somewhere, by the rule (narrow places aside).
func (p *pos) moves(t *topo) bool {
	for _, ds := range p.regionDots(t) {
		if len(ds) >= 2 {
			return true
		}
		if len(ds) == 1 && p.free(ds[0]) >= 2 {
			return true
		}
	}
	return false
}

// key: who can join whom: per region the dots with free ends and their free ends, the regions sorted.
func (p *pos) key(t *topo) string {
	var rs []string
	for _, ds := range p.regionDots(t) {
		if len(ds) == 0 {
			continue
		}
		var b strings.Builder
		for _, d := range ds {
			b.WriteString(strconv.Itoa(d))
			b.WriteByte(':')
			b.WriteString(strconv.Itoa(p.free(d)))
			b.WriteByte(' ')
		}
		rs = append(rs, b.String())
	}
	sort.Strings(rs)
	return strings.Join(rs, "|")
}
