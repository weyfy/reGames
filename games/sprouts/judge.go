package sprouts

// The judge: whether a line may stand on the paper. It decides on whole numbers only (geom.go).
//
// A line is a chain of grid points from a dot to a dot. The judge never sees a hand's raw line: shape (thin.go)
// first catches its ends on dots and lays it out again in steps of 12 to 30 units, and the judge decides on
// exactly the chain that is kept. Each pair of steps (segments) of the paper meets one of these tests:
//
//   - two segments that end at the same dot: they leave it at an angle of at least Dists.Ang;
//   - two segments that follow each other on one line: they turn by less than 155° (Fold);
//   - two segments with one segment between them on one line: they do not meet;
//   - two segments near a dot that both their lines end at (all four ends within Near of it): they do not
//     meet; lines that meet at a dot may come close there;
//   - any other two segments: they keep Dists.Line apart (and so do not meet).
//
// A dot keeps Dists.Dot from every segment that does not end at it, except the next two segments of a line
// that ends at the dot: those only must not touch it.

import "math"

// The grid and the judge's distances, in grid units. The paper is Grid × Grid; on the tablet's square pad of
// about 1,500 pixels a unit is about 1.5 pixels, 0.16 mm.
const (
	Grid   = 1000
	Edge   = 4   // a line keeps this far from the paper's edge
	DotIn  = 20  // a new dot keeps this far from the edge
	Catch  = 48  // a line's end is caught by the nearest dot this near (8 mm)
	Unsure = 32  // within this of its dot a hand's line runs straight from the dot (5 mm)
	Step   = 14  // the steps of a kept line: from Step to 2·Step
	MinSeg = 12  // the shortest step the judge takes (Step less rounding)
	MaxSeg = 30  // the longest
	Near   = 32  // the near ring of a dot (MaxSeg < Near: a step that ends at a dot lies in its ring)
	EndGap = 40  // the new dot keeps this far from the line's two ends
	DotR   = 14  // a dot's drawn size: a line this near a dot passes through it
	Fold   = 179 // sin² 25° · 1000: two steps of a line turn by 155° at most
	MaxPts = 301 // the points of a kept line
)

// Dists are the distances of the judge. Normal ones hold until the paper gets tight (regions.go, tight).
type Dists struct {
	Line int64 // between lines
	Dot  int64 // between a line and a dot it does not end at
	Ang  int64 // sin² of the least angle between two lines at a dot, · 1000
}

var (
	Normal = Dists{Line: 10, Dot: 24, Ang: 67} // 1.6 mm, 4 mm, 15°
	Floor  = Dists{Line: 4, Dot: 12, Ang: 11}  // 0.7 mm, 2 mm, 6°
)

// Refusal sentences: the judge's whole vocabulary.
const (
	rStart     = "Start the line on a dot."
	rEnd       = "End the line on a dot."
	rFull      = "That dot has three lines already."
	rLoop      = "A loop needs a dot with two free ends."
	rShort     = "The line is too short."
	rLong      = "The line is too long."
	rPaper     = "Keep the line on the paper."
	rCross     = "The line crosses another line."
	rClose     = "The line comes too close to another line."
	rSelf      = "The line crosses itself."
	rSelfClose = "The line comes too close to itself."
	rFold      = "The line turns back too sharply."
	rDot       = "The line passes through a dot."
	rDotClose  = "The line passes too close to a dot."
	rAngle     = "The line leaves the dot too close to another line."
	rNoSpot    = "The line is too short for a new dot."
	nFits      = "The other player says a line fits."                  // the answer to a call for a draw (sprouts.go)
	nOneCall   = "No second call: draw a line, or tap Show me a line." // after "A line fits" (sprouts.go, Page.qml)
)

// Notes are the sentences a refused line or a refused call for a draw leaves in the save (checked on load).
var Notes = []string{rStart, rEnd, rFull, rLoop, rShort, rLong, rPaper, rCross, rClose, rSelf, rSelfClose, rFold,
	rDot, rDotClose, rAngle, rNoSpot, nFits}

// line is one move: the chain P from dot A to dot B; the new dot C sits at the point K (0 while not set).
type line struct {
	P       []pt
	A, B, C int
	K       int
	bx      box  // P's box
	raw     []pt // the pen's points it was lifted from, when the tablet made it (maker.go, made)
}

// at: the dot at vertex v of the line, or -1.
func (l *line) at(v int) int {
	switch {
	case v == 0:
		return l.A
	case v == len(l.P)-1:
		return l.B
	case l.K > 0 && v == l.K:
		return l.C
	}
	return -1
}

// has: the line ends at dot d or carries it.
func (l *line) has(d int) bool { return d == l.A || d == l.B || l.K > 0 && d == l.C }

func (l *line) box() box {
	b := box{math.MaxInt, math.MaxInt, math.MinInt, math.MinInt}
	for _, p := range l.P {
		b = box{min(b.x0, p.X), min(b.y0, p.Y), max(b.x1, p.X), max(b.y1, p.Y)}
	}
	return b
}

// pos is a drawing: the dots and the lines.
type pos struct {
	dots  []pt
	ends  []int // line ends at each dot (3 at most)
	lines []line
}

// start: the dots of a new game of n dots, around the middle of the paper.
func start(n int) *pos {
	p := &pos{}
	for _, d := range starts[n] {
		p.dots = append(p.dots, d)
		p.ends = append(p.ends, 0)
	}
	return p
}

// starts: the dots of each start, worked out once by hand (a ring of radius 220 for 3..6).
var starts = map[int][]pt{
	2: {{330, 500}, {670, 500}},
	3: {{500, 280}, {691, 610}, {309, 610}},
	4: {{500, 280}, {720, 500}, {500, 720}, {280, 500}},
	5: {{500, 280}, {709, 432}, {629, 678}, {371, 678}, {291, 432}},
	6: {{500, 280}, {691, 390}, {691, 610}, {500, 720}, {309, 610}, {309, 390}},
}

func (p *pos) clone() *pos {
	q := &pos{dots: append([]pt(nil), p.dots...), ends: append([]int(nil), p.ends...),
		lines: append([]line(nil), p.lines...)}
	return q
}

// add puts a judged line with its new dot on the paper.
func (p *pos) add(l line) {
	l.C = len(p.dots)
	l.bx = l.box()
	p.dots = append(p.dots, l.P[l.K])
	p.ends = append(p.ends, 2)
	p.ends[l.A]++
	p.ends[l.B]++
	p.lines = append(p.lines, l)
}

// free: the free ends of dot d.
func (p *pos) free(d int) int { return 3 - p.ends[d] }

// room: the refusal for a line from a to b, or "".
func (p *pos) room(a, b int) string {
	if a == b {
		if p.free(a) == 0 {
			return rFull
		}
		if p.free(a) < 2 {
			return rLoop
		}
		return ""
	}
	if p.free(a) == 0 || p.free(b) == 0 {
		return rFull
	}
	return ""
}

// judge: the refusal for line l on the paper with distances ds, or "". With l.K > 0 the new dot is judged
// too; l.C is then the next dot's number.
func (p *pos) judge(l *line, ds Dists) string {
	n := len(l.P)
	if n < 2 || l.A < 0 || l.B < 0 || l.A >= len(p.dots) || l.B >= len(p.dots) {
		return rShort
	}
	if n > MaxPts {
		return rLong
	}
	if l.P[0] != p.dots[l.A] || l.P[n-1] != p.dots[l.B] {
		return rStart
	}
	if r := p.room(l.A, l.B); r != "" {
		return r
	}
	for i, q := range l.P {
		if q.X < Edge || q.Y < Edge || q.X > Grid-Edge || q.Y > Grid-Edge {
			return rPaper
		}
		if i > 0 {
			d := dist2(q, l.P[i-1])
			if d < MinSeg*MinSeg {
				return rShort
			}
			if d > MaxSeg*MaxSeg {
				return rLong
			}
		}
	}
	if l.K < 0 || l.K >= n-1 {
		return rNoSpot
	}
	l.C = len(p.dots)
	l.bx = l.box()
	// The worst fault wins: a crossing before an angle before a near miss (rank).
	worst := ""
	note := func(r string) bool {
		if rank(r) > rank(worst) {
			worst = r
		}
		return rank(worst) == 3
	}
	// Its own segments.
	for i := 0; i+1 < n; i++ {
		for j := i + 1; j+1 < n; j++ {
			if note(pair(l, i, l, j, ds)) {
				return worst
			}
		}
	}
	// The other lines.
	m := int(ds.Line) + MaxSeg
	for k := range p.lines {
		o := &p.lines[k]
		if !o.bx.hits(box{l.bx.x0 - m, l.bx.y0 - m, l.bx.x1 + m, l.bx.y1 + m}) {
			continue
		}
		for i := 0; i+1 < n; i++ {
			sb := segBox(l.P[i], l.P[i+1], int(ds.Line))
			if !o.bx.hits(sb) {
				continue
			}
			for j := 0; j+1 < len(o.P); j++ {
				if !sb.hits(segBox(o.P[j], o.P[j+1], 0)) {
					continue
				}
				if note(pair(l, i, o, j, ds)) {
					return worst
				}
			}
		}
	}
	// The dots.
	for d, q := range p.dots {
		for i := 0; i+1 < n; i++ {
			if note(dotRule(d, q, l, i, ds)) {
				return worst
			}
		}
	}
	if worst != "" {
		return worst
	}
	if l.K > 0 {
		if !p.spot(l, l.K, ds) {
			return rNoSpot
		}
	}
	return ""
}

// rank orders the faults of a judged chain: 3 it meets a line or a dot, 2 a sharp angle, 1 a near miss.
func rank(r string) int {
	switch r {
	case "":
		return 0
	case rCross, rSelf, rDot:
		return 3
	case rAngle, rFold:
		return 2
	}
	return 1
}

// pair: the test of segment i of line x against segment j of line y (see the top of the file).
func pair(x *line, i int, y *line, j int, ds Dists) string {
	a, b, c, d := x.P[i], x.P[i+1], y.P[j], y.P[j+1]
	same := x == y
	cr, cl := rCross, rClose
	if same {
		cr, cl = rSelf, rSelfClose
	}
	// Ends at the same dot.
	for _, u := range [2]int{i, i + 1} {
		du := x.at(u)
		if du < 0 {
			continue
		}
		for _, v := range [2]int{j, j + 1} {
			if y.at(v) != du {
				continue
			}
			// The shared point is the dot; the other ends give the directions.
			uo, vo := x.P[2*i+1-u], y.P[2*j+1-v]
			dp := x.P[u]
			if !wide(uo.sub(dp), vo.sub(dp), ds.Ang) {
				return rAngle
			}
			return ""
		}
	}
	if same && (j-i == 1 || i-j == 1) {
		v := max(i, j)
		u, w := x.P[v-1], x.P[v+1]
		if !wide(u.sub(x.P[v]), w.sub(x.P[v]), Fold) {
			return rFold
		}
		return ""
	}
	if same && (j-i == 2 || i-j == 2) {
		if meets(a, b, c, d) {
			return cr
		}
		return ""
	}
	// Near a dot both lines end at.
	for _, dd := range [3]int{x.A, x.B, x.C} {
		if dd < 0 || dd == x.C && x.K == 0 || !y.has(dd) {
			continue
		}
		q := dotPoint(x, dd)
		const n2 = Near * Near
		if dist2(a, q) <= n2 && dist2(b, q) <= n2 && dist2(c, q) <= n2 && dist2(d, q) <= n2 {
			if meets(a, b, c, d) {
				return cr
			}
			return ""
		}
	}
	if meets(a, b, c, d) {
		return cr
	}
	if !farSS(a, b, c, d, ds.Line*ds.Line) {
		return cl
	}
	return ""
}

// dotPoint: where dot dd of line x lies.
func dotPoint(x *line, dd int) pt {
	switch dd {
	case x.A:
		return x.P[0]
	case x.B:
		return x.P[len(x.P)-1]
	}
	return x.P[x.K]
}

// dotRule: dot d at q against segment i of line x.
func dotRule(d int, q pt, x *line, i int, ds Dists) string {
	if x.at(i) == d || x.at(i+1) == d {
		return ""
	}
	a, b := x.P[i], x.P[i+1]
	if x.has(d) {
		for _, v := range [3]int{0, len(x.P) - 1, x.K} {
			if x.at(v) != d { // K = 0 repeats vertex 0: harmless
				continue
			}
			if i == v-3 || i == v-2 || i == v+1 || i == v+2 {
				if !farPS(q, a, b, 1) {
					return rDot
				}
				return ""
			}
		}
	}
	if !farPS(q, a, b, min(DotR*DotR, ds.Dot*ds.Dot)) {
		return rDot
	}
	if !farPS(q, a, b, ds.Dot*ds.Dot) {
		return rDotClose
	}
	return ""
}

// spot: the new dot may sit at vertex k of the judged line l: inside the paper, EndGap from the ends, Dists.Dot
// from every other dot and from every segment but its own next ones.
func (p *pos) spot(l *line, k int, ds Dists) bool {
	n := len(l.P)
	if k < 1 || k >= n-1 {
		return false
	}
	q := l.P[k]
	if q.X < DotIn || q.Y < DotIn || q.X > Grid-DotIn || q.Y > Grid-DotIn {
		return false
	}
	if dist2(q, l.P[0]) < EndGap*EndGap || dist2(q, l.P[n-1]) < EndGap*EndGap {
		return false
	}
	r2 := ds.Dot * ds.Dot
	for _, d := range p.dots {
		if dist2(q, d) < r2 {
			return false
		}
	}
	for j := 0; j+1 < n; j++ {
		if j >= k-3 && j <= k+2 {
			continue
		}
		if !farPS(q, l.P[j], l.P[j+1], r2) {
			return false
		}
	}
	qb := box{q.X - int(ds.Dot), q.Y - int(ds.Dot), q.X + int(ds.Dot), q.Y + int(ds.Dot)}
	for t := range p.lines {
		o := &p.lines[t]
		if !o.bx.hits(qb) {
			continue
		}
		for j := 0; j+1 < len(o.P); j++ {
			if !farPS(q, o.P[j], o.P[j+1], r2) {
				return false
			}
		}
	}
	return true
}

// spots: the vertices where the new dot may sit.
func (p *pos) spots(l *line, ds Dists) []int {
	var out []int
	for k := 1; k+1 < len(l.P); k++ {
		if p.spot(l, k, ds) {
			out = append(out, k)
		}
	}
	return out
}

// middle: the spot nearest the middle of the line, by its points.
func middle(spots []int, n int) int {
	best := -1
	for _, k := range spots {
		if best < 0 || abs(2*k-(n-1)) < abs(2*best-(n-1)) {
			best = k
		}
	}
	return best
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
