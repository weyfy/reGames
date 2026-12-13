package sprouts

// The measuring test: games against a line finder that is not the maker. The finder (fd*) works on its own
// bitmap of 2-unit cells with its own distances, leaves each dot by straight stubs every 3°, joins them by a
// breadth-first search, straightens the path and draws it as a hand (a point every 3 units) through lift: so
// each line it finds is a line a hand can draw. Hand-like lines (handLike) wobble, start off the dot, overshoot
// and hook. Distances in the checks are floats of their own (dist*), not the judge's whole-number tests.
//
// Over SPROUTS_MEASURE games of each kind (default a few) of 2 to 5 dots it counts:
//
//	(a) games that end as a draw while the finder's line is accepted: on a person's turn (goal 0) and on the
//	    tablet's turn (goal under 1 % of the games);
//	(b) drawings where a person is to move, no hand line is accepted, and no draw is offered (goal 0);
//	(c) refusals of hand-like lines whose sentence is not true of the judged chain (goal 0);
//
// and, for M2, the hand-like lines that were clear (Line + 2 from every line, Dot + 2 from every dot) and
// refused.

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"gamespaper/kit/latetest"
)

// ---- float distances, for the checks ----

func distPS(q, a, b pt) float64 {
	ax, ay, bx, by, qx, qy := float64(a.X), float64(a.Y), float64(b.X), float64(b.Y), float64(q.X), float64(q.Y)
	vx, vy := bx-ax, by-ay
	l := vx*vx + vy*vy
	t := 0.0
	if l > 0 {
		t = math.Max(0, math.Min(1, ((qx-ax)*vx+(qy-ay)*vy)/l))
	}
	return math.Hypot(qx-ax-t*vx, qy-ay-t*vy)
}

func touch(a, b, c, d pt) bool {
	side := func(p, q, r pt) int {
		v := (float64(q.X)-float64(p.X))*(float64(r.Y)-float64(p.Y)) - (float64(q.Y)-float64(p.Y))*(float64(r.X)-float64(p.X))
		switch {
		case v > 0:
			return 1
		case v < 0:
			return -1
		}
		return 0
	}
	on := func(p, q, r pt) bool {
		return min(p.X, q.X) <= r.X && r.X <= max(p.X, q.X) && min(p.Y, q.Y) <= r.Y && r.Y <= max(p.Y, q.Y)
	}
	s1, s2, s3, s4 := side(a, b, c), side(a, b, d), side(c, d, a), side(c, d, b)
	if s1*s2 < 0 && s3*s4 < 0 {
		return true
	}
	return s1 == 0 && on(a, b, c) || s2 == 0 && on(a, b, d) || s3 == 0 && on(c, d, a) || s4 == 0 && on(c, d, b)
}

func distSS(a, b, c, d pt) float64 {
	if touch(a, b, c, d) {
		return 0
	}
	return math.Min(math.Min(distPS(a, c, d), distPS(b, c, d)), math.Min(distPS(c, a, b), distPS(d, a, b)))
}

func degrees(u, w pt) float64 {
	a := math.Atan2(float64(u.Y), float64(u.X)) - math.Atan2(float64(w.Y), float64(w.X))
	a = math.Abs(math.Mod(a*180/math.Pi, 360))
	if a > 180 {
		a = 360 - a
	}
	return a
}

// ---- the finder ----

const fdC, fdW = 2, Grid / 2

type finder struct {
	p    *pos
	ds   Dists
	wall []bool
	from []int32
	q    []int32
}

func newFinder(p *pos, ds Dists, margin float64) *finder {
	f := &finder{p: p, ds: ds, wall: make([]bool, fdW*fdW), from: make([]int32, fdW*fdW)}
	mid := func(x, y int) pt { return pt{x*fdC + 1, y*fdC + 1} }
	for y := range fdW {
		for x := range fdW {
			q := mid(x, y)
			if q.X < Edge+3 || q.Y < Edge+3 || q.X > Grid-Edge-3 || q.Y > Grid-Edge-3 {
				f.wall[y*fdW+x] = true
			}
		}
	}
	mark := func(a, b pt, r float64) {
		x0, x1 := max(0, int((float64(min(a.X, b.X))-r)/fdC)), min(fdW-1, int((float64(max(a.X, b.X))+r)/fdC))
		y0, y1 := max(0, int((float64(min(a.Y, b.Y))-r)/fdC)), min(fdW-1, int((float64(max(a.Y, b.Y))+r)/fdC))
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				if distPS(mid(x, y), a, b) < r {
					f.wall[y*fdW+x] = true
				}
			}
		}
	}
	for i := range p.lines {
		P := p.lines[i].P
		for j := 0; j+1 < len(P); j++ {
			mark(P[j], P[j+1], float64(ds.Line)+margin)
		}
	}
	for _, q := range p.dots {
		mark(q, q, float64(ds.Dot)+margin)
	}
	return f
}

func (f *finder) cell(q pt) int {
	return min(max(q.Y/fdC, 0), fdW-1)*fdW + min(max(q.X/fdC, 0), fdW-1)
}

func (f *finder) flood(s int) {
	for i := range f.from {
		f.from[i] = -1
	}
	f.from[s] = int32(s)
	f.q = append(f.q[:0], int32(s))
	for h := 0; h < len(f.q); h++ {
		u := int(f.q[h])
		x, y := u%fdW, u/fdW
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				nx, ny := x+dx, y+dy
				if nx < 0 || ny < 0 || nx >= fdW || ny >= fdW {
					continue
				}
				if n := ny*fdW + nx; !f.wall[n] && f.from[n] < 0 {
					f.from[n] = int32(u)
					f.q = append(f.q, int32(n))
				}
			}
		}
	}
}

func (f *finder) free(a, b pt) bool {
	n := int(math.Hypot(float64(b.X-a.X), float64(b.Y-a.Y))) + 1
	for k := 0; k <= n; k++ {
		q := pt{a.X + (b.X-a.X)*k/n, a.Y + (b.Y-a.Y)*k/n}
		if f.wall[f.cell(q)] {
			return false
		}
	}
	return true
}

// lineDirs: the directions in which dot d's lines leave it.
func lineDirs(p *pos, d int) []pt {
	q := p.dots[d]
	var out []pt
	for i := range p.lines {
		P := p.lines[i].P
		for j, v := range P {
			if v != q {
				continue
			}
			if j > 0 {
				out = append(out, P[j-1].sub(q))
			}
			if j+1 < len(P) {
				out = append(out, P[j+1].sub(q))
			}
		}
	}
	return out
}

type fdStub struct {
	d   int
	end pt
}

// stubs: straight stubs of length L from dot d, every 3°, at the judge's angle and 1.5° more from the dot's
// lines, meeting no line but at the dot, ending on a free cell.
func (f *finder) stubs(d int, L float64) []fdStub {
	p, q := f.p, f.p.dots[d]
	least := math.Asin(math.Sqrt(float64(f.ds.Ang)/1000))*180/math.Pi + 1.5
	ld := lineDirs(p, d)
	var out []fdStub
	for a := 0; a < 360; a += 3 {
		phi := float64(a) * math.Pi / 180
		e := pt{q.X + int(math.Round(L*math.Cos(phi))), q.Y + int(math.Round(L*math.Sin(phi)))}
		if e.X < Edge+4 || e.Y < Edge+4 || e.X > Grid-Edge-4 || e.Y > Grid-Edge-4 || f.wall[f.cell(e)] {
			continue
		}
		ok := true
		for _, u := range ld {
			if degrees(u, e.sub(q)) < least {
				ok = false
			}
		}
		for i := 0; ok && i < len(p.lines); i++ {
			P := p.lines[i].P
			for j := 0; j+1 < len(P) && ok; j++ {
				if P[j] != q && P[j+1] != q && touch(q, e, P[j], P[j+1]) {
					ok = false
				}
			}
		}
		if ok {
			out = append(out, fdStub{d, e})
		}
	}
	return out
}

// dense: a point every 3 units along a chain, as a pen sends them.
func dense(ch []pt) []pt {
	out := []pt{ch[0]}
	for i := 0; i+1 < len(ch); i++ {
		a, b := ch[i], ch[i+1]
		n := max(1, int(math.Hypot(float64(b.X-a.X), float64(b.Y-a.Y))/3))
		for k := 1; k <= n; k++ {
			out = append(out, pt{a.X + int(math.Round(float64(b.X-a.X)*float64(k)/float64(n))),
				a.Y + int(math.Round(float64(b.Y-a.Y)*float64(k)/float64(n)))})
		}
	}
	return out
}

// find: a hand's line (raw points) that lift takes at ds, or nil. At most budget lines go to lift.
func find(p *pos, ds Dists, budget int) []pt {
	for _, margin := range []float64{5, 2.5} {
		f := newFinder(p, ds, margin)
		for _, L := range []float64{34, 46} {
			var all []fdStub
			for d := range p.dots {
				if p.free(d) > 0 {
					all = append(all, f.stubs(d, L)...)
				}
			}
			for i, sa := range all {
				if budget <= 0 {
					return nil
				}
				f.flood(f.cell(sa.end))
				tries := 0
				for j, sb := range all {
					if j == i || p.room(sa.d, sb.d) != "" || tries >= 6 {
						continue
					}
					if sa.d == sb.d && degrees(sa.end.sub(p.dots[sa.d]), sb.end.sub(p.dots[sa.d])) < 20 {
						continue
					}
					c := f.cell(sb.end)
					if f.from[c] < 0 {
						continue
					}
					tries++
					budget--
					var cells []pt
					for u := c; ; u = int(f.from[u]) {
						cells = append(cells, pt{(u%fdW)*fdC + 1, (u/fdW)*fdC + 1})
						if int(f.from[u]) == u {
							break
						}
					}
					slices.Reverse(cells)
					path := append(append([]pt{sa.end}, cells...), sb.end)
					st := []pt{path[0]}
					for k := 0; k < len(path)-1; {
						m := k + 1
						for m+1 < len(path) && f.free(path[k], path[m+1]) {
							m++
						}
						st = append(st, path[m])
						k = m
					}
					raw := dense(append(append([]pt{p.dots[sa.d]}, st...), p.dots[sb.d]))
					if _, _, r := p.lift(raw, ds); r == "" {
						return raw
					}
				}
			}
		}
	}
	return nil
}

// ---- hand-like lines ----

// handLike: the chain as a hand draws it: a point every 3 units with a smooth wobble (style%4 units at most,
// fading at the dots); style&4 the first and last points up to 18 units off the dot; style&8 an overshoot of 6
// to 24 units past the end dot; style&16 a hook of 6 to 14 units as the pen lifts.
func handLike(P []pt, r *rand.Rand, style int) []pt {
	base := dense(P)
	n := len(base)
	s := make([]float64, n)
	for i := 1; i < n; i++ {
		s[i] = s[i-1] + math.Hypot(float64(base[i].X-base[i-1].X), float64(base[i].Y-base[i-1].Y))
	}
	total := s[n-1]
	amp, lam, ph := float64(style%4), 40+r.Float64()*80, r.Float64()*2*math.Pi
	out := make([]pt, 0, n+16)
	for i, q := range base {
		j0, j1 := max(0, i-1), min(n-1, i+1)
		tx, ty := float64(base[j1].X-base[j0].X), float64(base[j1].Y-base[j0].Y)
		tl := math.Max(1, math.Hypot(tx, ty))
		w := amp * math.Min(1, math.Min(s[i], total-s[i])/20) * math.Sin(2*math.Pi*s[i]/lam+ph)
		out = append(out, pt{int(math.Round(float64(q.X) - ty/tl*w)), int(math.Round(float64(q.Y) + tx/tl*w))})
	}
	off := func(q pt) pt {
		a, d := r.Float64()*2*math.Pi, r.Float64()*18
		return pt{q.X + int(d*math.Cos(a)), q.Y + int(d*math.Sin(a))}
	}
	if style&4 != 0 {
		out[0], out[len(out)-1] = off(out[0]), off(out[len(out)-1])
	}
	if style&8 != 0 {
		a, b := P[len(P)-2], P[len(P)-1]
		L := math.Hypot(float64(b.X-a.X), float64(b.Y-a.Y))
		k := 6 + r.Float64()*18
		for t := 3.0; t <= k; t += 3 {
			out = append(out, pt{b.X + int(float64(b.X-a.X)/L*t), b.Y + int(float64(b.Y-a.Y)/L*t)})
		}
	}
	if style&16 != 0 {
		e, a, k := out[len(out)-1], r.Float64()*2*math.Pi, 6+r.Float64()*8
		for t := 2.0; t <= k; t += 2 {
			out = append(out, pt{e.X + int(math.Cos(a)*t), e.Y + int(math.Sin(a)*t)})
		}
	}
	for i := range out {
		out[i] = pt{min(max(out[i].X, 0), Grid), min(max(out[i].Y, 0), Grid)}
	}
	return out
}

// clearRaw: the raw line, outside Unsure of its end dots a and b, keeps Line + 2 from every line and from its
// own far parts, Dot + 2 from every other dot, and stays on the paper: a line a person calls clear.
func clearRaw(p *pos, raw []pt, a, b int, ds Dists) bool {
	A, B := p.dots[a], p.dots[b]
	near := func(q pt) bool { return dist2(q, A) < Unsure*Unsure || dist2(q, B) < Unsure*Unsure }
	gap, dgap := float64(ds.Line)+2, float64(ds.Dot)+2
	s := make([]float64, len(raw))
	for i := 1; i < len(raw); i++ {
		s[i] = s[i-1] + math.Hypot(float64(raw[i].X-raw[i-1].X), float64(raw[i].Y-raw[i-1].Y))
	}
	for i := 0; i+1 < len(raw); i++ {
		u, v := raw[i], raw[i+1]
		if u.X < Edge || u.Y < Edge || u.X > Grid-Edge || u.Y > Grid-Edge {
			return false
		}
		if u == v || near(u) && near(v) {
			continue
		}
		for k := range p.lines {
			P := p.lines[k].P
			for j := 0; j+1 < len(P); j++ {
				if distSS(u, v, P[j], P[j+1]) < gap {
					return false
				}
			}
		}
		for d, q := range p.dots {
			if d != a && d != b && distPS(q, u, v) < dgap {
				return false
			}
		}
		for j := i + 2; j+1 < len(raw); j++ {
			if raw[j] == raw[j+1] || near(raw[j]) && near(raw[j+1]) {
				continue
			}
			if touch(u, v, raw[j], raw[j+1]) || s[j]-s[i+1] > 3*gap && distSS(u, v, raw[j], raw[j+1]) < gap {
				return false
			}
		}
	}
	return true
}

// untrue: why the refusal r is not true of the judged chain l, or "" (the sentences about the chain's shape).
func untrue(p *pos, l line, r string, ds Dists) string {
	n := len(l.P)
	if n < 2 {
		return ""
	}
	isDot := func(q pt) bool { return slices.Contains(p.dots, q) }
	var cross, close, self, selfClose, through, near, angle, fold bool
	for i := 0; i+1 < n; i++ {
		a, b := l.P[i], l.P[i+1]
		for k := range p.lines {
			P := p.lines[k].P
			for j := 0; j+1 < len(P); j++ {
				c, d := P[j], P[j+1]
				shared := (a == c || a == d) && isDot(a) || (b == c || b == d) && isDot(b)
				if shared {
					var q, u, w pt
					if a == c || a == d {
						q, u = a, b
					} else {
						q, u = b, a
					}
					if c == q {
						w = d
					} else {
						w = c
					}
					if degrees(u.sub(q), w.sub(q)) < math.Asin(math.Sqrt(float64(ds.Ang)/1000))*180/math.Pi+0.01 {
						angle = true
					}
					continue
				}
				if touch(a, b, c, d) {
					cross = true
				} else if distSS(a, b, c, d) < float64(ds.Line) {
					close = true
				}
			}
		}
		if i > 0 {
			// The judge's bound is Fold (sin² · 1000, an integer): 25.03°, not a round 25°.
			if degrees(l.P[i-1].sub(a), b.sub(a)) < math.Asin(math.Sqrt(Fold/1000.0))*180/math.Pi+0.01 {
				fold = true
			}
		}
		for j := i + 2; j+1 < n; j++ {
			if l.A == l.B && i == 0 && j == n-2 {
				if degrees(b.sub(a), l.P[j].sub(a)) < math.Asin(math.Sqrt(float64(ds.Ang)/1000))*180/math.Pi+0.01 {
					angle = true
				}
				continue
			}
			if touch(a, b, l.P[j], l.P[j+1]) {
				self = true
			} else if distSS(a, b, l.P[j], l.P[j+1]) < float64(ds.Line) {
				selfClose = true
			}
		}
		for d, q := range p.dots {
			if d == l.A && i == 0 || d == l.B && i == n-2 {
				continue
			}
			e := distPS(q, a, b)
			if e < math.Min(DotR, float64(ds.Dot)) {
				through = true
			} else if e < float64(ds.Dot) {
				near = true
			}
		}
	}
	want := map[string]bool{rCross: cross, rClose: cross || close, rSelf: self, rSelfClose: self || selfClose,
		rDot: through, rDotClose: through || near, rAngle: angle, rFold: fold}
	if ok, known := want[r]; known && !ok {
		return "not so by the check's own geometry"
	}
	return ""
}

// ---- the games ----

type tally struct {
	games, ends           [2]int // by kind; ends: games played to the end
	drawTablet, drawHuman int    // (a): games that end as a draw on that turn while the finder's line is accepted
	offerFits             int    // drawings with the draw offered to a person while the finder's line is accepted
	offers, offersCalled  int    // drawings with the draw offered to a person; games where the person called it
	tabletNoRoom          int    // games that end as no room on the tablet's turn
	drawsPerson           int    // games the game ends as no room on a person's turn
	stuck                 int    // (b)
	untrue                int    // (c)
	tight, noRoom         int    // drawings
	hand, handOK          int    // hand-like lines tried, taken
	clear, clearRefused   int    // M2
	refused               map[string]int
	clearWhy              map[string]int
	notes                 []string
	slowest               time.Duration
	finderRuns            int
	rescues, rescued      int                         // the tablet's turns at no room; those where its last tries found a line
	badRescue             int                         // rescue lines no hand can draw (goal 0)
	slowestRescue         time.Duration               // the slowest such turn
	lateRescues           int                         // such turns later past thinkTime than latetest.Bound
	at                    func(p *pos, ds Dists) bool // if set: called at the tablet's turn at no room; true stops the game
}

func (t *tally) note(f string, a ...any) {
	if len(t.notes) < 40 {
		t.notes = append(t.notes, fmt.Sprintf(f, a...))
	}
}

// measureGame: a game of n dots; kind 0 the person draws the tablet's lines by hand (traced), kind 1 hand-like
// lines. The person is side h (0 draws first); the other side is the tablet (Gentle). The person, offered a
// draw, first looks with the finder; a line found is drawn, else the draw is called.
func measureGame(n, kind, h int, seed uint64, t *tally) {
	r := rand.New(rand.NewPCG(seed, uint64(10*kind+h)))
	p := start(n)
	t.games[kind]++
	for k := 0; ; k++ {
		begin := time.Now()
		st, ds := p.status()
		if el := time.Since(begin); el > t.slowest {
			t.slowest = el
		}
		if st == Done {
			t.ends[kind]++
			return
		}
		if st == Tight {
			t.tight++
		}
		person := k%2 == h
		if st == NoRoom {
			t.noRoom++
			if !person && t.at != nil && t.at(p, ds) {
				return
			}
			if !person {
				// The tablet's turn: it tries harder (rescue) before it calls its own turn a draw.
				t.rescues++
				begin := time.Now()
				l, ok := move(context.Background(), p, st, ds, 1, r, begin)
				el := time.Since(begin)
				if el > t.slowestRescue {
					t.slowestRescue = el
				}
				// How late past thinkTime it may end: a reference loop right after it, under the same load
				// (kit/latetest).
				if ref := latetest.Ref(latetest.Spin); el-thinkTime > latetest.Bound(ref) {
					t.lateRescues++
					t.note("a rescue %s past the think time (the reference loop %s late): kind %d, %d dots, seed %d",
						(el - thinkTime).Round(time.Millisecond), ref.Round(time.Millisecond), kind, n, seed)
				}
				if ok {
					t.rescued++
					if _, _, why := p.lift(penOf(l), ds); why != "" {
						t.badRescue++
						t.note("a rescue line no hand can draw: kind %d, %d dots, seed %d: %s", kind, n, seed, why)
					}
					p.add(l)
					continue
				}
			}
			t.finderRuns++
			raw := find(p, ds, 400)
			if !person {
				t.tabletNoRoom++
				if raw != nil {
					t.drawTablet++
					t.note("(a) tablet's turn: kind %d, %d dots, seed %d, after %d lines: the finder's line is taken", kind, n, seed, len(p.lines))
				}
				t.ends[kind]++
				return
			}
			t.offers++
			if raw == nil {
				t.offersCalled++
				t.ends[kind]++
				return
			}
			t.offerFits++
			l, sp, _ := p.lift(raw, ds)
			l.K = sp[r.IntN(len(sp))]
			p.add(l)
			continue
		}
		var l line
		if !person {
			var ok bool
			if l, ok = move(context.Background(), p, st, ds, 1, r, time.Now()); !ok {
				t.note("the tablet finds no line at status %d: kind %d, %d dots, seed %d", st, kind, n, seed)
				t.ends[kind]++
				return
			}
			p.add(l)
			continue
		}
		// A person: the tablet's line drawn by hand, or hand-like lines; then any hand's line the game knows,
		// then the finder.
		tl, ok := anyLine(p, ds, r)
		var sp []int
		taken := false
		if ok && kind == 0 {
			var why string
			if l, sp, why = p.lift(trace(tl), ds); why == "" {
				taken = true
			}
		}
		for try := 0; ok && kind == 1 && !taken && try < 8; try++ {
			if try > 0 {
				if tl, ok = anyLine(p, ds, r); !ok {
					break
				}
			}
			style := r.IntN(32)
			raw := handLike(tl.P, r, style)
			t.hand++
			clear := clearRaw(p, raw, tl.A, tl.B, ds)
			if clear {
				t.clear++
			}
			var why string
			if l, sp, why = p.lift(raw, ds); why == "" {
				t.handOK++
				taken = true
				break
			}
			t.refused[why]++
			if clear {
				t.clearRefused++
				t.clearWhy[why]++
			}
			if x := untrue(p, l, why, ds); x != "" {
				t.untrue++
				t.note("(c) %q %s: kind %d, %d dots, seed %d, after %d lines, style %d", why, x, kind, n, seed, len(p.lines), style)
			}
		}
		if !taken {
			for s := uint64(0); s < 4 && !taken; s++ {
				var pts []int
				var ls [][]int
				for d := range p.dots {
					pts = append(pts, p.dots[d].X, p.dots[d].Y, p.free(d))
				}
				for i := range p.lines {
					ls = append(ls, flat(p.lines[i].P))
				}
				if raw := Hand(n, pts, ls, seed+s); raw != nil {
					q, _ := points(raw, MaxRaw)
					var why string
					l, sp, why = p.lift(q, ds)
					taken = why == ""
				}
			}
		}
		if !taken {
			t.finderRuns++
			if raw := find(p, ds, 400); raw != nil {
				l, sp, _ = p.lift(raw, ds)
				taken = true
				t.note("a person's line only by the finder: kind %d, %d dots, seed %d, after %d lines, status %d", kind, n, seed, len(p.lines), st)
			}
		}
		if !taken {
			t.stuck++
			t.note("(b) no hand line and no draw offered: kind %d, %d dots, seed %d, after %d lines, status %d", kind, n, seed, len(p.lines), st)
			return
		}
		l.K = sp[r.IntN(len(sp))]
		p.add(l)
	}
}

func measureEnv(k string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(k)); err == nil {
		return v
	}
	return def
}

// TestMeasure: SPROUTS_MEASURE games of each kind (default 8), from game SPROUTS_FROM; dots 2 to 5 in turn, the
// person's side in turn.
func TestMeasure(t *testing.T) {
	games, from := measureEnv("SPROUTS_MEASURE", 8), measureEnv("SPROUTS_FROM", 0)
	ty := &tally{refused: map[string]int{}, clearWhy: map[string]int{}}
	begin := time.Now()
	for g := from; g < from+games; g++ {
		for kind := range 2 {
			measureGame(2+g%4, kind, (g/4)%2, uint64(g)+5000, ty)
		}
	}
	keys := func(m map[string]int) string {
		var s []string
		for k, v := range m {
			s = append(s, fmt.Sprintf("%q %d", k, v))
		}
		slices.Sort(s)
		return strings.Join(s, "; ")
	}
	t.Logf("MEASURE games %d+%d (tablet lines + hand-like), from %d, in %s; finder runs %d; slowest status %s",
		ty.games[0], ty.games[1], from, time.Since(begin).Round(time.Second), ty.finderRuns, ty.slowest.Round(time.Millisecond))
	t.Logf("MEASURE (a) draws while the finder's line is taken: person's turn %d, tablet's turn %d (games the game ends as no room: person's turn %d, tablet's turn %d)",
		ty.drawHuman, ty.drawTablet, ty.drawsPerson, ty.tabletNoRoom)
	t.Logf("MEASURE the tablet's turn at no room %d times: its last tries found a line %d times (a hand can not draw %d); slowest such turn %s",
		ty.rescues, ty.rescued, ty.badRescue, ty.slowestRescue.Round(time.Millisecond))
	t.Logf("MEASURE draw offered to a person %d times: the finder had a line %d, the draw was called %d", ty.offers, ty.offerFits, ty.offersCalled)
	t.Logf("MEASURE (b) %d; (c) %d; tight drawings %d, no-room drawings %d", ty.stuck, ty.untrue, ty.tight, ty.noRoom)
	t.Logf("MEASURE M2 hand-like lines %d, taken %d; clear %d, clear and refused %d (%.1f %%)", ty.hand, ty.handOK, ty.clear,
		ty.clearRefused, 100*float64(ty.clearRefused)/math.Max(1, float64(ty.clear)))
	t.Logf("MEASURE refusals: %s", keys(ty.refused))
	t.Logf("MEASURE clear and refused: %s", keys(ty.clearWhy))
	for _, s := range ty.notes {
		t.Log(s)
	}
	all := ty.games[0] + ty.games[1]
	if ty.drawHuman > 0 || ty.stuck > 0 || ty.untrue > 0 || ty.badRescue > 0 || ty.lateRescues > 0 || ty.drawTablet*100 >= max(all, 1) && ty.drawTablet > 0 {
		t.Errorf("goals missed: (a) %d on a person's turn, %d of %d games on the tablet's turn; (b) %d; (c) %d; rescues no hand can draw %d, late %d",
			ty.drawHuman, ty.drawTablet, all, ty.stuck, ty.untrue, ty.badRescue, ty.lateRescues)
	}
}

// TestClearShare (M2): hand-like lines that keep clear of every line and dot (clearRaw) are refused rarely: the
// lift keeps the hand's own points near the end dots when they are clear, and cuts straight only when not.
// Before the fix (one straight cut at Unsure at both ends) 687 of 4117 clear lines were refused (16.7 %) in
// TestMeasure; the goal here is under 10 %, over whole games, at the distances of each drawing.
func TestClearShare(t *testing.T) {
	r := rand.New(rand.NewPCG(77, 1))
	games := 30
	if testing.Short() {
		games = 12
	}
	clear, refused := 0, map[string]int{}
	n := 0
	for g := range games {
		p := start(2 + g%4)
		for {
			st, ds := p.statusMemo()
			if st == Done || st == NoRoom {
				break
			}
			for range 8 {
				tl, ok := anyLine(p, ds, r)
				if !ok {
					break
				}
				raw := handLike(tl.P, r, r.IntN(32))
				if !clearRaw(p, raw, tl.A, tl.B, ds) {
					continue
				}
				clear++
				if _, _, why := p.lift(raw, ds); why != "" {
					refused[why]++
					n++
				}
			}
			l, ok := play(t.Context(), p, ds, 1, r)
			if !ok {
				break
			}
			p.add(l)
		}
	}
	share := float64(n) / float64(max(clear, 1))
	t.Logf("clear hand-like lines %d, refused %d (%.1f %%): %v", clear, n, 100*share, refused)
	if clear < 100 {
		t.Fatalf("only %d clear lines", clear)
	}
	if share >= 0.10 {
		t.Errorf("%.1f %% of the clear lines refused; want under 10 %%", 100*share)
	}
}

// nearGap: the smallest gap between line l and another line inside the near ring of a dot both end at, over
// the steps that do not touch the dot (those meet there and the angle rule holds them apart); and how many
// such pairs of steps there were.
func nearGap(p *pos, l *line) (float64, int) {
	best, pairs := math.Inf(1), 0
	for _, d := range []int{l.A, l.B} {
		q := p.dots[d]
		in := func(v pt) bool { return dist2(v, q) <= Near*Near }
		for t := range p.lines {
			y := &p.lines[t]
			if y.A != d && y.B != d && y.C != d {
				continue
			}
			for i := 0; i+1 < len(l.P); i++ {
				if l.at(i) == d || l.at(i+1) == d || !in(l.P[i]) || !in(l.P[i+1]) {
					continue
				}
				for j := 0; j+1 < len(y.P); j++ {
					if y.at(j) == d || y.at(j+1) == d || !in(y.P[j]) || !in(y.P[j+1]) {
						continue
					}
					pairs++
					best = min(best, distSS(l.P[i], l.P[i+1], y.P[j], y.P[j+1]))
				}
			}
		}
	}
	return best, pairs
}

// TestNearGap (L1, a measurement): inside the near ring of a shared dot the judge asks no gap. Over the lines
// the tablet plays and hand-like lines the judge takes, how near do two lines come there, and how many taken
// lines a smallest gap of 2, 3 or 4 units would refuse. A gap rule is worth it only if it refuses no fair line.
func TestNearGap(t *testing.T) {
	r := rand.New(rand.NewPCG(78, 2))
	games := measureEnv("SPROUTS_L1", 12)
	var taken, near int
	under := map[int]int{}
	smallest := math.Inf(1)
	for g := range games {
		p := start(2 + g%4)
		for k := 0; k < 3*(2+g%4); k++ {
			st, ds := p.statusMemo()
			if st == Done || st == NoRoom {
				break
			}
			var ls []line
			if tl, ok := anyLine(p, ds, r); ok {
				ls = append(ls, tl)
				for range 4 {
					if l, sp, why := p.lift(handLike(tl.P, r, r.IntN(32)), ds); why == "" {
						l.K = sp[r.IntN(len(sp))]
						ls = append(ls, l)
					}
				}
			}
			for i := range ls {
				taken++
				gap, pairs := nearGap(p, &ls[i])
				if pairs == 0 {
					continue
				}
				near++
				smallest = min(smallest, gap)
				for _, gmin := range []int{2, 3, 4} {
					if gap < float64(gmin) {
						under[gmin]++
					}
				}
			}
			l, ok := play(t.Context(), p, ds, 1, r)
			if !ok {
				break
			}
			p.add(l)
		}
	}
	t.Logf("L1: %d lines taken, %d with steps of another line in a shared near ring; smallest gap %.2f; a gap of 2 would refuse %d, of 3 %d, of 4 %d",
		taken, near, smallest, under[2], under[3], under[4])
}

// TestRescue (M1): the positions of the measure where the tablet called its own turn a draw while the finder
// still drew a line (games 183, 287, 387, 405 and 570 from seed 5000). Now its last tries find a line there, and
// a hand can draw it. Game 191 stays a draw: rescue gives up there within the think time.
func TestRescue(t *testing.T) {
	type spot struct {
		p  *pos
		ds Dists
	}
	at := func(g int) []spot {
		var out []spot
		for kind := range 2 {
			ty := &tally{refused: map[string]int{}, clearWhy: map[string]int{}}
			ty.at = func(p *pos, ds Dists) bool {
				if find(p, ds, 400) != nil {
					out = append(out, spot{p, ds})
				}
				return true
			}
			measureGame(2+g%4, kind, (g/4)%2, uint64(g)+5000, ty)
		}
		return out
	}
	for _, g := range []int{183, 287, 387, 405, 570} {
		ss := at(g)
		if len(ss) == 0 {
			t.Fatalf("game %d: no tablet's turn at no room where the finder draws a line", g)
		}
		for _, s := range ss {
			// As the tablet's think does (move), with more time: the search, not the clock, is what this checks.
			r := rand.New(rand.NewPCG(uint64(g), 1))
			l, ok := move(context.Background(), s.p, NoRoom, s.ds, 1, r, time.Now().Add(time.Minute)) // a guard
			if !ok {
				t.Errorf("game %d: rescue finds no line", g)
				continue
			}
			if _, _, why := s.p.lift(penOf(l), s.ds); why != "" {
				t.Errorf("game %d: no hand draws the rescue line: %s", g, why)
			}
		}
	}
	for _, g := range []int{191} {
		for _, s := range at(g) {
			// Rescue stops at its deadline (thinkTime less rescueSlack, for the try it is in): alone it ends at
			// 1.7 s. How late past thinkTime it may end is bounded by a reference loop beside it, under the same
			// load (kit/latetest): a rescue seconds past the think time fails on a busy machine as on an idle one.
			var ok bool
			latetest.Check(t, fmt.Sprintf("game %d", g), thinkTime, latetest.Spin, func() {
				_, ok = move(context.Background(), s.p, NoRoom, s.ds, 1, rand.New(rand.NewPCG(uint64(g), 1)), time.Now())
			})
			t.Logf("game %d: found %v", g, ok)
		}
	}
}
