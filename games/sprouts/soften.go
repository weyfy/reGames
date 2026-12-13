package sprouts

// Softening: the maker's line runs over a bitmap of cells and keeps corners from it. Before the tablet draws a
// line, its chain is cut down to its corners (points that stray less than Bend from the straight way between
// their neighbours go) and the corners are rounded: each round puts two points on every segment, at a quarter and
// at three quarters, and keeps the two end points, so the first and the last step keep their direction at the
// dots. The result goes the hand's way again (maker.go, made): it is a line a hand can draw. It replaces the
// line only when the judge takes it and it parts the paper the same way (the same abstract drawing after it);
// else the line stays as the maker made it.
//
// A loop (a line from a dot back to it) that the maker drew as a narrow point is first tried as a petal: out
// from the dot, round a tip and back, as wide as Petals says, rounded the same way.

const Rounds = 3 // the rounds of corner cutting

// Bends: the tolerances tried for the corners, the coarsest first (a point this near the straight way between
// the kept points around it goes): coarse ones drop the steps of the bitmap, fine ones keep near the maker's way.
var Bends = [3]int64{16, 10, 6}

// Petals: the sizes tried for a loop's petal, the largest first: the length of its sides from the dot.
var Petals = [3]int{100, 70, 45}

// soften: the line l on p with its corners rounded, or l itself (see above). Finer corners and fewer rounds are
// tried when the judge refuses more.
func (p *pos) soften(l line, ds Dists) line {
	if len(l.P) < 3 {
		return l
	}
	if l.A == l.B {
		if s, ok := p.petal(l, ds); ok {
			return s
		}
	}
	for _, b := range Bends {
		if s, ok := p.rounded(l, corners(l.P, b), Rounds, ds); ok {
			return s
		}
	}
	base := corners(l.P, Bends[len(Bends)-1])
	for n := Rounds - 1; n >= 1; n-- {
		if s, ok := p.rounded(l, base, n, ds); ok {
			return s
		}
	}
	return l
}

// rounded: the chain ps with its corners cut n times, as the line for l's move (softer).
func (p *pos) rounded(l line, ps []pt, n int, ds Dists) (line, bool) {
	for range n {
		ps = cutCorners(ps)
	}
	return p.softer(l, ps, ds)
}

// petal: the loop l as a petal: from the dot along the direction l leaves by, round a tip on the way between
// that and the direction l comes back by, and back; at least a fifth of a turn wide.
func (p *pos) petal(l line, ds Dists) (line, bool) {
	q := l.P[0]
	iu, iv := nearDir(l.P[1].sub(q)), nearDir(l.P[len(l.P)-2].sub(q))
	n := len(dirs)
	d := (iv - iu + n) % n
	if d > n/2 {
		d -= n
	}
	sg := 1
	if d < 0 {
		sg = -1
	}
	ib := iu + d/2
	w := max(abs(d)/2, n/10)
	if w > n/4 {
		return line{}, false
	}
	at := func(i, r int) pt {
		v := dirs[((i%n)+n)%n]
		return pt{q.X + int(divRound(int64(v.X)*int64(r), 1024)), q.Y + int(divRound(int64(v.Y)*int64(r), 1024))}
	}
	for _, r := range Petals {
		ps := []pt{q, at(ib-sg*w, r), at(ib, r*8/5), at(ib+sg*w, r), q}
		if s, ok := p.rounded(l, ps, Rounds, ds); ok {
			return s, true
		}
	}
	return line{}, false
}

// nearDir: the index of the direction in dirs nearest to v.
func nearDir(v pt) int {
	best, bd := 0, int64(-1)<<62
	for i, u := range dirs {
		if d := dot(u, v); d > bd {
			best, bd = i, d
		}
	}
	return best
}

// softer: the chain ps drawn the hand's way as the line for l's move (made), when the judge takes it and it
// parts the paper as l does.
func (p *pos) softer(l line, ps []pt, ds Dists) (line, bool) {
	s, ok := p.made(mv{A: l.A, B: l.B}, ps, ds)
	if !ok {
		return line{}, false
	}
	q, r := p.clone(), p.clone()
	q.add(l)
	r.add(s)
	qa, ra := q.abstract(q.topo()), r.abstract(r.topo())
	if qa.keyOf(false) != ra.keyOf(false) {
		return line{}, false
	}
	return s, true
}

// corners: the points of ps that stray at least tol from the straight way between the kept points around them
// (a split at the farthest point, as long as one strays that far); the ends stay.
func corners(ps []pt, tol int64) []pt {
	keep := make([]bool, len(ps))
	keep[0], keep[len(ps)-1] = true, true
	var split func(i, j int)
	split = func(i, j int) {
		far, at := int64(-1), -1
		for k := i + 1; k < j; k++ {
			if d := strayFrom(ps[i], ps[j], ps[k]); d > far {
				far, at = d, k
			}
		}
		if at < 0 || far < tol*tol {
			return
		}
		keep[at] = true
		split(i, at)
		split(at, j)
	}
	split(0, len(ps)-1)
	var out []pt
	for i, q := range ps {
		if keep[i] {
			out = append(out, q)
		}
	}
	return out
}

// strayFrom: the square of the distance of c from the segment ab (whole numbers, rounded down).
func strayFrom(a, b, c pt) int64 {
	v, w := b.sub(a), c.sub(a)
	l := len2(v)
	if l == 0 {
		return len2(w)
	}
	t := int64(v.X)*int64(w.X) + int64(v.Y)*int64(w.Y)
	if t <= 0 {
		return len2(w)
	}
	if t >= l {
		return dist2(b, c)
	}
	x := int64(v.X)*int64(w.Y) - int64(v.Y)*int64(w.X)
	return x * x / l
}

// cutCorners: one round of corner cutting; the end points stay.
func cutCorners(ps []pt) []pt {
	if len(ps) < 3 {
		return ps
	}
	out := []pt{ps[0]}
	for i := 0; i+1 < len(ps); i++ {
		a, b := ps[i], ps[i+1]
		q := pt{int(divRound(int64(3*a.X+b.X), 4)), int(divRound(int64(3*a.Y+b.Y), 4))}
		r := pt{int(divRound(int64(a.X+3*b.X), 4)), int(divRound(int64(a.Y+3*b.Y), 4))}
		if i > 0 {
			out = append(out, q)
		}
		if i+2 < len(ps) {
			out = append(out, r)
		}
	}
	return append(out, ps[len(ps)-1])
}
