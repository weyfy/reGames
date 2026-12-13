package sprouts

import "math/rand/v2"

// Hand: a legal line for the drawing of a view, as a hand would draw it (the raw points x, y, a point every
// few units), for the random players of the helper's tests. dots, pts and lines are the view's fields. The
// same view and seed give the same line. nil when the view does not rebuild, or no line of handTries passes
// the judge as the hand draws it.
func Hand(dots int, pts []int, lines [][]int, seed uint64) []int {
	if dots < MinDots || dots > MaxDots || len(lines) > maxLines(dots) || len(pts) != 3*(dots+len(lines)) {
		return nil
	}
	p := start(dots)
	for i, c := range lines {
		d := dots + i
		k := -1
		for j := 1; j+1 < len(c)/2; j++ {
			if c[2*j] == pts[3*d] && c[2*j+1] == pts[3*d+1] {
				k = j
			}
		}
		l, ok := p.chain(kept{P: c, K: k})
		if !ok || k < 0 {
			return nil
		}
		p.add(l)
	}
	st, ds := p.statusMemo()
	if st == Done || st == NoRoom {
		return nil
	}
	// Each line of the maker went the hand's way from its pen's points (maker.go, made): those points are the
	// hand's line; then its chain with a point every few units, and its corners only.
	for try := range handTries {
		l, ok := anyLine(p, ds, rand.New(rand.NewPCG(seed, uint64(try))))
		if !ok {
			return nil
		}
		raw := l.raw // the pen's points the maker drew it with
		if raw == nil {
			raw = trace(l)
		}
		if _, _, r := p.lift(raw, ds); r == "" {
			return flat(raw)
		}
		if _, _, r := p.lift(l.P, ds); r == "" {
			return flat(l.P)
		}
	}
	return nil
}

// handTries: the lines of the maker Hand tries for one view.
const handTries = 20

// trace: a line as a hand draws it: its chain with a point every few units.
func trace(l line) []pt {
	out := []pt{l.P[0]}
	for i := 1; i < len(l.P); i++ {
		a, b := l.P[i-1], l.P[i]
		n := max(1, int(isqrt(dist2(a, b))/4))
		for k := 1; k <= n; k++ {
			out = append(out, pt{a.X + (b.X-a.X)*k/n, a.Y + (b.Y-a.Y)*k/n})
		}
	}
	return out
}
