package sprouts

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// The line maker: a line from a dot to a dot through a chosen region, drawn as a hand would draw it, that the
// judge accepts. The tablet player draws with it, and it decides when the paper is tight (status).
//
//  1. The paper becomes a coarse bitmap of cells (Cell for the distances); a cell is a wall when its middle lies
//     too near a line, a dot or the paper's edge (the judge's distance and a cell more).
//  2. A stub leaves each end dot into the chosen corner, along one of 64 fixed whole-number directions or
//     along the corner's bisector, between the dot's lines and at the judge's angle from them. Near the dot
//     the stub is tested exactly as the judge tests a line (a narrow corner is all walls there): it meets no
//     line of the dot, keeps Dists.Line from other lines and Dists.Dot from other dots; its end is a free cell.
//  3. A path search over the free cells joins the stubs' ends, on the way through a chosen cell if asked
//     (the second leg may not come near the first).
//  4. The path is smoothed by cutting corners where the cut runs as clear of the walls as the path it cuts
//     off; the dot, the stub, the path, the stub and the dot are drawn as a pen draws them (a point every few
//     units) and go the hand's way (thin.go, lift): so every line the maker makes is a line a hand can draw.
//
// Only whole numbers; the search is bounded by the cells of the bitmap.

// dirs: 64 directions, a full turn, in the order of angLess; length 1024.
var dirs = [64]pt{
	{1024, 0}, {1019, -100}, {1004, -200}, {980, -297}, {946, -392}, {903, -483}, {851, -569}, {792, -650},
	{724, -724}, {650, -792}, {569, -851}, {483, -903}, {392, -946}, {297, -980}, {200, -1004}, {100, -1019},
	{0, -1024}, {-100, -1019}, {-200, -1004}, {-297, -980}, {-392, -946}, {-483, -903}, {-569, -851}, {-650, -792},
	{-724, -724}, {-792, -650}, {-851, -569}, {-903, -483}, {-946, -392}, {-980, -297}, {-1004, -200}, {-1019, -100},
	{-1024, 0}, {-1019, 100}, {-1004, 200}, {-980, 297}, {-946, 392}, {-903, 483}, {-851, 569}, {-792, 650},
	{-724, 724}, {-650, 792}, {-569, 851}, {-483, 903}, {-392, 946}, {-297, 980}, {-200, 1004}, {-100, 1019},
	{0, 1024}, {100, 1019}, {200, 1004}, {297, 980}, {392, 946}, {483, 903}, {569, 851}, {650, 792},
	{724, 724}, {792, 650}, {851, 569}, {903, 483}, {946, 392}, {980, 297}, {1004, 200}, {1019, 100},
}

// stubs: the stub lengths tried, the shortest first: just beyond the dot's own wall, then longer; for a maker
// that tries hard (many) a length every 6 units up to 60 more, for narrow corners.
func (m *maker) stubs() []int {
	s := int(m.rd) + m.c + 4
	if !m.many {
		return []int{s, s + 16, s + 40}
	}
	var ls []int
	for l := s; l <= s+60; l += 6 {
		ls = append(ls, l)
	}
	return ls
}

// cellSize: the cell of the bitmap for the distances.
func cellSize(ds Dists) int {
	if ds.Line >= Normal.Line {
		return 8
	}
	return 4
}

// mv is a move by the rule: from dot A at its corner CA to dot B at its corner CB (A == B: a loop).
type mv struct{ A, CA, B, CB int }

type maker struct {
	p    *pos
	t    *topo
	ds   Dists
	c, w int
	wall []bool
	rl   int64 // a wall cell's middle lies this near a line
	rd   int64 // or a dot
	memo map[[3]int][]way
	many bool // stubs of many lengths (the tablet's last tries on its own turn, player.go rescue)
}

func (p *pos) maker(t *topo, ds Dists) *maker { return p.makerCell(t, ds, cellSize(ds)) }

// fineCell: the cell of the last try at Floor distances, for passages of 2 to 3 mm.
const fineCell = 2

func (p *pos) makerCell(t *topo, ds Dists, c int) *maker {
	// A path between neighbouring middles runs within 3/4 of a cell of one of them.
	return p.makerWalls(t, ds, c, int64(c/2)+1, c+2)
}

// makerTight: a maker of the tablet's last tries on its own turn (player.go, rescue): fine cells at Floor
// distances, walls only extra units beyond the judge's distances and two from the paper's edge, stubs of many
// lengths. Its paths may come nearer than the judge allows; lift (made) refuses those, so every line it makes
// is still a line a hand can draw.
func (p *pos) makerTight(t *topo, extra int64) *maker {
	m := p.makerWalls(t, Floor, fineCell, extra, 2)
	m.many = true
	return m
}

// makerWalls: a maker with cells of c units, its walls extra units beyond the judge's distances to lines and
// dots, and edge units from the paper's edge.
func (p *pos) makerWalls(t *topo, ds Dists, c int, extra int64, edge int) *maker {
	m := &maker{p: p, t: t, ds: ds, c: c, w: Grid / c, memo: map[[3]int][]way{}}
	m.wall = make([]bool, m.w*m.w)
	m.rl = ds.Line + extra
	m.rd = ds.Dot + extra
	rd := m.rd
	lo, hi := Edge+edge, Grid-Edge-edge
	for y := range m.w {
		for x := range m.w {
			q := m.mid(x, y)
			if q.X < lo || q.Y < lo || q.X > hi || q.Y > hi {
				m.wall[y*m.w+x] = true
			}
		}
	}
	for _, d := range p.dots {
		m.block(m.wall, d, d, rd)
	}
	for i := range p.lines {
		P := p.lines[i].P
		for j := 0; j+1 < len(P); j++ {
			m.block(m.wall, P[j], P[j+1], m.rl)
		}
	}
	return m
}

// mid: the middle of cell (x, y).
func (m *maker) mid(x, y int) pt { return pt{x*m.c + m.c/2, y*m.c + m.c/2} }

// cell: the cell of q (clamped to the paper).
func (m *maker) cell(q pt) int {
	x, y := min(max(q.X/m.c, 0), m.w-1), min(max(q.Y/m.c, 0), m.w-1)
	return y*m.w + x
}

// block marks the cells whose middle lies within r of the segment ab.
func (m *maker) block(bm []bool, a, b pt, r int64) {
	ri := int(r)
	x0, x1 := max((min(a.X, b.X)-ri)/m.c, 0), min((max(a.X, b.X)+ri)/m.c, m.w-1)
	y0, y1 := max((min(a.Y, b.Y)-ri)/m.c, 0), min((max(a.Y, b.Y)+ri)/m.c, m.w-1)
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if !bm[y*m.w+x] && !farPS(m.mid(x, y), a, b, r*r) {
				bm[y*m.w+x] = true
			}
		}
	}
}

// moves lists the moves by the rule, region by region.
func (m *maker) moves() []mv {
	var out []mv
	type end struct{ d, c int }
	byRegion := make([][]end, m.t.regions)
	for d, cs := range m.t.corners {
		if m.p.free(d) == 0 {
			continue
		}
		for c, r := range cs {
			byRegion[r] = append(byRegion[r], end{d, c})
		}
	}
	for _, es := range byRegion {
		for i, e := range es {
			for _, f := range es[i:] {
				if e.d == f.d && m.p.free(e.d) < 2 {
					continue
				}
				out = append(out, mv{e.d, e.c, f.d, f.c})
			}
		}
	}
	return out
}

// sector: the directions (length about 1024) that leave dot d into its corner c at the judge's angle, in turn:
// the fixed ones and the corner's bisector; and whether they go all round (a dot without lines).
func (m *maker) sector(d, c int) ([]pt, bool) {
	o := m.t.outs[d]
	if len(o) == 0 {
		return dirs[:], true
	}
	u, w := m.t.hs[o[c]].dir, m.t.hs[o[(c+1)%len(o)]].dir
	wrap := !angLess(u, w)
	var in []pt
	for _, v := range dirs {
		if wrap && (angLess(u, v) || angLess(v, w)) || !wrap && angLess(u, v) && angLess(v, w) {
			if wide(v, u, m.ds.Ang) && wide(v, w, m.ds.Ang) {
				in = append(in, v)
			}
		}
	}
	// In turn from u.
	after := func(a, b pt) bool { // a comes before b, going round from u
		ua, ub := angLess(u, a), angLess(u, b)
		if ua != ub {
			return ua
		}
		return angLess(a, b)
	}
	if wrap {
		k := 0
		for k < len(in) && !angLess(u, in[k]) {
			k++
		}
		in = append(in[k:], in[:k]...)
	}
	b := bisector(u, w, len(o) == 1)
	if wide(b, u, m.ds.Ang) && wide(b, w, m.ds.Ang) {
		k := 0
		for k < len(in) && after(in[k], b) {
			k++
		}
		if k == len(in) || cross(in[k], b) != 0 || dot(in[k], b) < 0 {
			in = slices.Insert(in, k, b)
		}
	}
	return in, false
}

// bisector: the direction (length about 1024) in the middle of the corner that turns from u to w; with one line
// at the dot (u = w) straight away from it.
func bisector(u, w pt, one bool) pt {
	unit := func(v pt) pt {
		n := isqrt(len2(v))
		return pt{int(divRound(int64(v.X)*1024, n)), int(divRound(int64(v.Y)*1024, n))}
	}
	un, wn := unit(u), unit(w)
	var b pt
	switch c := cross(u, w); {
	case one:
		b = pt{-un.X, -un.Y}
	case c < 0:
		b = un.add(wn)
	case c > 0:
		b = pt{-un.X - wn.X, -un.Y - wn.Y}
	default: // a straight corner: a quarter turn on from u
		b = pt{un.Y, -un.X}
	}
	if b == (pt{}) {
		b = pt{un.Y, -un.X}
	}
	return unit(b)
}

// stub: the end of a stub from dot d along the direction v (length about 1024) of length l, or false when it
// leaves the paper, ends on a wall, meets a line, or comes too near a line or a dot (see the top of the file).
func (m *maker) stub(d int, v pt, l int) (pt, bool) {
	q := m.p.dots[d]
	s := pt{q.X + int(divRound(int64(v.X)*int64(l), 1024)), q.Y + int(divRound(int64(v.Y)*int64(l), 1024))}
	if s.X < Edge+m.c || s.Y < Edge+m.c || s.X > Grid-Edge-m.c || s.Y > Grid-Edge-m.c || m.wall[m.cell(s)] {
		return s, false
	}
	r2 := m.ds.Line * m.ds.Line
	bx := segBox(q, s, int(m.ds.Line)+1)
	for k := range m.p.lines {
		o := &m.p.lines[k]
		if !o.bx.hits(bx) {
			continue
		}
		mine := o.has(d)
		for j := 0; j+1 < len(o.P); j++ {
			a, b := o.P[j], o.P[j+1]
			if a == q || b == q || !bx.hits(segBox(a, b, 0)) {
				continue
			}
			if mine && dist2(a, q) <= Near*Near && dist2(b, q) <= Near*Near {
				if meets(q, s, a, b) {
					return s, false
				}
			} else if !farSS(q, s, a, b, r2) {
				return s, false
			}
		}
	}
	for e, x := range m.p.dots {
		if e != d && !farPS(x, q, s, m.ds.Dot*m.ds.Dot) {
			return s, false
		}
	}
	return s, true
}

// far: the clearance in cells from which a path costs no more than its length.
const far = 10

// clearance: per cell, its distance in cells (8 ways) to the nearest wall, at most far.
func (m *maker) clearance(bm []bool) []int8 {
	cl := make([]int8, len(bm))
	var queue []int32
	for i, w := range bm {
		if w {
			queue = append(queue, int32(i))
		} else {
			cl[i] = far
		}
	}
	for h := 0; h < len(queue); h++ {
		c := int(queue[h])
		x, y := c%m.w, c/m.w
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				nx, ny := x+dx, y+dy
				if nx < 0 || ny < 0 || nx >= m.w || ny >= m.w {
					continue
				}
				n := ny*m.w + nx
				if cl[n] > cl[c]+1 {
					cl[n] = cl[c] + 1
					queue = append(queue, int32(n))
				}
			}
		}
	}
	return cl
}

// search: the cheapest path of cells from a to b over free cells (8 ways), where a step costs its length
// times more the nearer it runs to a wall: the path keeps to the middle of a passage and leaves room on both
// sides. It gives the cells' middles from a to b (a and b themselves at the ends), nil when there is none,
// and the clearance it used.
func (m *maker) search(bm []bool, a, b pt) ([]pt, []int8) {
	s, t := m.cell(a), m.cell(b)
	if bm[s] || bm[t] {
		return nil, nil
	}
	cl := m.clearance(bm)
	const unseen = int32(1 << 30)
	cost := make([]int32, len(bm))
	from := make([]int32, len(bm))
	for i := range cost {
		cost[i], from[i] = unseen, -1
	}
	cost[s] = 0
	h := &cellHeap{{0, int32(s)}}
	for h.Len() > 0 {
		top := h.pop()
		c := int(top.c)
		if top.k > cost[c] {
			continue
		}
		if c == t {
			break
		}
		x, y := c%m.w, c/m.w
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				nx, ny := x+dx, y+dy
				if nx < 0 || ny < 0 || nx >= m.w || ny >= m.w || dx == 0 && dy == 0 {
					continue
				}
				n := ny*m.w + nx
				if bm[n] {
					continue
				}
				step := int32(10)
				if dx != 0 && dy != 0 {
					step = 14
				}
				k := cost[c] + step*int32(1+far-cl[n])
				if k < cost[n] {
					cost[n], from[n] = k, int32(c)
					h.push(cellCost{k, int32(n)})
				}
			}
		}
	}
	if cost[t] == unseen {
		return nil, nil
	}
	var cells []int
	for c := t; c != s; c = int(from[c]) {
		cells = append(cells, c)
	}
	path := []pt{a}
	for i := len(cells) - 1; i >= 1; i-- {
		path = append(path, m.mid(cells[i]%m.w, cells[i]/m.w))
	}
	return append(path, b), cl
}

type cellCost struct{ k, c int32 }

// cellHeap is a binary heap of cells by cost.
type cellHeap []cellCost

func (h *cellHeap) Len() int { return len(*h) }

func (h *cellHeap) push(x cellCost) {
	*h = append(*h, x)
	a := *h
	for i := len(a) - 1; i > 0; {
		p := (i - 1) / 2
		if a[p].k <= a[i].k {
			break
		}
		a[p], a[i] = a[i], a[p]
		i = p
	}
}

func (h *cellHeap) pop() cellCost {
	a := *h
	top := a[0]
	n := len(a) - 1
	a[0] = a[n]
	a = a[:n]
	for i := 0; ; {
		l, r, k := 2*i+1, 2*i+2, i
		if l < n && a[l].k < a[k].k {
			k = l
		}
		if r < n && a[r].k < a[k].k {
			k = r
		}
		if k == i {
			break
		}
		a[i], a[k] = a[k], a[i]
		i = k
	}
	*h = a
	return top
}

// smooth cuts the path's corners where the cut runs over cells as clear of the walls as the cells it cuts off.
func (m *maker) smooth(cl []int8, path []pt) []pt {
	out := []pt{path[0]}
	for i := 0; i < len(path)-1; {
		j := i + 1
		need := min(cl[m.cell(path[i])], cl[m.cell(path[j])])
		for j+1 < len(path) {
			nd := min(need, cl[m.cell(path[j+1])])
			if !m.cut(cl, path[i], path[j+1], max(nd, 1)) {
				break
			}
			need = nd
			j++
		}
		out = append(out, path[j])
		i = j
	}
	return out
}

// cut: the segment ab runs over cells of clearance at least need (looked at every half cell).
func (m *maker) cut(cl []int8, a, b pt, need int8) bool {
	v := b.sub(a)
	n := int64(2*max(abs(v.X), abs(v.Y))/m.c + 1)
	for i := int64(0); i <= n; i++ {
		q := pt{a.X + int(divRound(int64(v.X)*i, n)), a.Y + int(divRound(int64(v.Y)*i, n))}
		if cl[m.cell(q)] < need {
			return false
		}
	}
	return true
}

// draw tries one line for move v: the stubs wa, wb, through
// the cell of via when via.X ≥ 0. With fence.X ≥ 0 too, the way back from via may not pass between the point
// fence and the way out (a wall from fence to the nearest point of the way out). It gives the line the judge
// accepts, its new dot in the middle.
func (m *maker) draw(v mv, wa, wb way, via, fence pt) (line, bool) {
	la, lb := wa.l, wb.l
	sa, ok := m.stub(v.A, wa.v, la)
	if !ok {
		return line{}, false
	}
	sb, ok := m.stub(v.B, wb.v, lb)
	if !ok {
		return line{}, false
	}
	bm := slices.Clone(m.wall)
	// The stubs are walls near their dots: the path may not come back along them.
	for _, s := range [2]struct {
		d, l int
		e    pt
	}{{v.A, la, sa}, {v.B, lb, sb}} {
		q := m.p.dots[s.d]
		k := int64(s.l) - m.rl - int64(m.c) - 2
		if k > 0 {
			e := s.e.sub(q)
			m.block(bm, q, pt{q.X + int(divRound(int64(e.X)*k, int64(s.l))), q.Y + int(divRound(int64(e.Y)*k, int64(s.l)))}, m.rl)
		}
	}
	if bm[m.cell(sa)] || bm[m.cell(sb)] {
		return line{}, false
	}
	var mids []pt
	if via.X < 0 {
		p, cl := m.search(bm, sa, sb)
		if p == nil {
			return line{}, false
		}
		mids = m.smooth(cl, p)
	} else {
		p1, cl := m.search(bm, sa, via)
		if p1 == nil {
			return line{}, false
		}
		p1 = m.smooth(cl, p1)
		bm2 := slices.Clone(bm)
		r := m.rl + int64(m.c)
		for i := 0; i+1 < len(p1); i++ {
			m.block(bm2, p1[i], p1[i+1], m.rl)
		}
		// Free again near the turning cell, so that the second leg can leave it.
		vx, vy := m.cell(via)%m.w, m.cell(via)/m.w
		ri := int(r)/m.c + 1
		for y := max(vy-ri, 0); y <= min(vy+ri, m.w-1); y++ {
			for x := max(vx-ri, 0); x <= min(vx+ri, m.w-1); x++ {
				if !m.wall[y*m.w+x] && dist2(m.mid(x, y), via) <= r*r {
					bm2[y*m.w+x] = false
				}
			}
		}
		if fence.X >= 0 {
			m.block(bm2, fence, nearest(p1, fence), m.rl)
		}
		p2, cl2 := m.search(bm2, via, sb)
		if p2 == nil {
			return line{}, false
		}
		p2 = m.smooth(cl2, p2)
		mids = append(p1, p2[1:]...)
	}
	raw := make([]pt, 0, len(mids)+2)
	raw = append(raw, m.p.dots[v.A])
	raw = append(raw, mids...)
	raw = append(raw, m.p.dots[v.B])
	return m.p.made(v, raw, m.ds)
}

// made: the maker's chain drawn as a pen draws it, the hand's way (lift), with its new dot in the middle. The
// line keeps the pen's points (raw): a hand that draws them gets this line.
func (p *pos) made(v mv, chain []pt, ds Dists) (line, bool) {
	raw := trace(line{P: chain})
	if len(raw) > MaxRaw {
		return line{}, false
	}
	ln, sp, r := p.lift(raw, ds)
	if r != "" || ln.A != v.A || ln.B != v.B {
		return line{}, false
	}
	ln.K = middle(sp, len(ln.P))
	ln.raw = raw
	return ln, true
}

// way is a stub: a direction (length about 1024), its place k in the corner's sector, a length; and the size
// of the sector when it goes all round (else 0).
type way struct {
	v       pt
	k, l, n int
}

// ways: the stubs that leave dot d into its corner c and reach free cells, in turn; the shortest length that
// reaches, from the length stubs()[from] on.
func (m *maker) ways(d, c, from int) []way {
	key := [3]int{d, c, from}
	if ws, ok := m.memo[key]; ok {
		return ws
	}
	var out []way
	ls := m.stubs()
	sec, all := m.sector(d, c)
	n := 0
	if all {
		n = len(sec)
	}
	for k, v := range sec {
		for _, l := range ls[from:] {
			if _, ok := m.stub(d, v, l); ok {
				out = append(out, way{v, k, l, n})
				break
			}
		}
	}
	m.memo[key] = out
	return out
}

// next: w follows u in their sector.
func (u way) next(w way) bool {
	if u.n > 0 {
		return w.k == (u.k+1)%u.n
	}
	return w.k == u.k+1
}

// run: the middle of the longest run of neighbouring directions in ws (in turn), and the run's length.
func run(ws []way) (int, int) {
	best, bl := 0, 0
	for i := 0; i < len(ws); {
		j := i + 1
		for j < len(ws) && ws[j-1].next(ws[j]) {
			j++
		}
		if j-i > bl {
			best, bl = i, j-i
		}
		i = j
	}
	return best + bl/2, bl
}

// plain: the first line for move v the maker finds without chance: stubs in the middle of their widest free
// way, the shortest way between them.
func (m *maker) plain(v mv) (line, bool) {
	// Short stubs first; long ones when the line was too short for a new dot or the short ones found no way.
	for _, from := range [2]int{0, 2} {
		if ln, ok := m.plainFrom(v, from); ok {
			return ln, true
		}
	}
	return line{}, false
}

func (m *maker) plainFrom(v mv, from int) (line, bool) {
	return m.plainVia(v, from, pt{-1, -1}, pt{-1, -1})
}

// round: a line for move v round the dot q: through a point beyond q, seen from the move's dots, and back on
// the other side of q (a fence from q to the way out), so that q and its part of the drawing end up within the
// line when it closes a loop.
func (m *maker) round(v mv, q pt) (line, bool) {
	a, b := m.p.dots[v.A], m.p.dots[v.B]
	c := pt{(a.X + b.X) / 2, (a.Y + b.Y) / 2}
	e := q.sub(c)
	n := isqrt(int64(e.X)*int64(e.X) + int64(e.Y)*int64(e.Y))
	if n == 0 {
		return line{}, false
	}
	for _, beyond := range [2]int64{80, 160} {
		via := pt{q.X + int(int64(e.X)*beyond/n), q.Y + int(int64(e.Y)*beyond/n)}
		if via.X < Edge+m.c || via.Y < Edge+m.c || via.X > Grid-Edge-m.c || via.Y > Grid-Edge-m.c || m.wall[m.cell(via)] {
			continue
		}
		for _, from := range [2]int{0, 2} {
			if ln, ok := m.plainVia(v, from, via, q); ok {
				return ln, true
			}
		}
	}
	return line{}, false
}

func (m *maker) plainVia(v mv, from int, via, fence pt) (line, bool) {
	wa, wb := m.ways(v.A, v.CA, from), m.ways(v.B, v.CB, from)
	if len(wa) == 0 || len(wb) == 0 {
		return line{}, false
	}
	ka, la := run(wa)
	kb, _ := run(wb)
	a, b := wa[ka], wb[kb]
	if v.A == v.B && v.CA == v.CB {
		// A loop in one corner leaves and comes back a third of the run apart, or along two ways far apart.
		if la >= 3 {
			s := ka - la/2
			a, b = wa[s+la/3], wa[s+2*la/3]
		} else {
			if len(wa) < 2 {
				return line{}, false
			}
			a, b = wa[0], wa[len(wa)-1]
		}
	}
	return m.draw(v, a, b, via, fence)
}

// any: a line for move v with chance: stubs anywhere their way is free, through a free cell sometimes.
func (m *maker) any(v mv, r *rand.Rand, tries int) (line, bool) { return m.anyStop(v, r, tries, nil) }

// anyStop: any, but it gives up between two tries once stop says so (the tablet's last tries run against the
// clock, and one try is slow on a tablet). The chance is drawn as in any, so a run that is not stopped gives
// the same line.
func (m *maker) anyStop(v mv, r *rand.Rand, tries int, stop func() bool) (line, bool) {
	from := r.IntN(len(m.stubs()))
	wa, wb := m.ways(v.A, v.CA, from), m.ways(v.B, v.CB, from)
	if len(wa) == 0 || len(wb) == 0 {
		return line{}, false
	}
	loop := v.A == v.B && v.CA == v.CB
	if loop && len(wa) < 2 {
		return line{}, false
	}
	for try := range tries {
		if try > 0 && stop != nil && stop() {
			return line{}, false
		}
		a, b := wa[r.IntN(len(wa))], wb[r.IntN(len(wb))]
		if loop {
			i, j := r.IntN(len(wa)), r.IntN(len(wa)-1)
			if j >= i {
				j++
			}
			// The loop leaves along the earlier way (in turn) and comes back along the later one.
			a, b = wa[min(i, j)], wa[max(i, j)]
		}
		via := pt{-1, -1}
		if r.IntN(3) > 0 {
			via = pt{Edge + m.c + r.IntN(Grid-2*Edge-2*m.c), Edge + m.c + r.IntN(Grid-2*Edge-2*m.c)}
			if m.wall[m.cell(via)] {
				via = pt{-1, -1}
			}
		}
		if ln, ok := m.draw(v, a, b, via, pt{-1, -1}); ok {
			return ln, true
		}
	}
	return line{}, false
}

// first: the first line the maker finds for some move by the rule (its plain lines, then a few with a fixed
// chance: the answer is the same every time for a drawing).
func (m *maker) first() (line, bool) {
	vs := m.moves()
	for _, v := range vs {
		if ln, ok := m.plain(v); ok {
			return ln, true
		}
	}
	r := rand.New(rand.NewPCG(uint64(len(m.p.lines)), uint64(len(m.p.dots))))
	for _, v := range vs {
		if ln, ok := m.any(v, r, roomTries); ok {
			return ln, true
		}
	}
	return line{}, false
}

func (m *maker) room() bool {
	_, ok := m.first()
	return ok
}

// roomTries: the lines with chance room tries for each move before it calls the paper full.
const roomTries = 6

// Status of a drawing.
const (
	Open   = iota // Normal distances
	Tight         // no line fits at Normal distances: the judge takes Floor distances
	NoRoom        // the maker finds no line at all: a person may still draw one, or call a draw
	Done          // no move by the rule: the last line won
)

// statusMemo: status, memoised by the drawing (its lines and new dots). A save on two tablets comes again with
// each pen piece (kit/duo checks it with load); only its draft differs, so the search runs once per drawing.
func (p *pos) statusMemo() (int, Dists) {
	key := p.memoKey()
	statuses.Lock()
	r, ok := statuses.m[key]
	statuses.Unlock()
	if ok {
		return r.st, r.ds
	}
	st, ds := p.status()
	statuses.Lock()
	if len(statuses.m) >= 256 {
		clear(statuses.m)
	}
	statuses.m[key] = known{st, ds}
	statuses.searches++
	statuses.Unlock()
	return st, ds
}

// memoKey: the drawing as statusMemo knows it: the count of start dots, then each line's new dot (K picks its
// place on the line, so another K is another drawing) and its points.
func (p *pos) memoKey() string {
	var b strings.Builder
	b.WriteString(strconv.Itoa(len(p.dots) - len(p.lines)))
	for _, l := range p.lines {
		b.WriteByte('|')
		b.WriteString(strconv.Itoa(l.K))
		for _, q := range l.P {
			b.WriteByte(' ')
			b.WriteString(strconv.Itoa(q.X))
			b.WriteByte(',')
			b.WriteString(strconv.Itoa(q.Y))
		}
	}
	return b.String()
}

type known struct {
	st int
	ds Dists
}

// statuses: the memo of statusMemo, and the searches it ran (for the tests).
var statuses = struct {
	sync.Mutex
	m        map[string]known
	searches int
}{m: map[string]known{}}

// status: the state of the drawing, and the distances that hold for the next line.
func (p *pos) status() (int, Dists) {
	t := p.topo()
	if !p.moves(t) {
		return Done, Normal
	}
	if p.maker(t, Normal).room() {
		return Open, Normal
	}
	if _, ok := p.someLine(t, Floor); ok {
		return Tight, Floor
	}
	return NoRoom, Floor
}

// someLine: the first line the maker finds with the distances ds; at Floor distances on the fine cells too.
func (p *pos) someLine(t *topo, ds Dists) (line, bool) {
	if ln, ok := p.maker(t, ds).first(); ok {
		return ln, true
	}
	if ds != Floor {
		return line{}, false
	}
	return p.makerCell(t, ds, fineCell).first()
}

// nearest: the point of the path ps nearest to q.
func nearest(ps []pt, q pt) pt {
	best, bd := ps[0], dist2(ps[0], q)
	for i := 0; i+1 < len(ps); i++ {
		a, b := ps[i], ps[i+1]
		e := b.sub(a)
		n := len2(e)
		c := b
		if n > 0 {
			t := min(max(dot(q.sub(a), e), 0), n)
			c = pt{a.X + int(divRound(int64(e.X)*t, n)), a.Y + int(divRound(int64(e.Y)*t, n))}
		}
		if d := dist2(c, q); d < bd {
			best, bd = c, d
		}
	}
	return best
}
