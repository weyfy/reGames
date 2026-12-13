package sprouts

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// shaky: a hand's line through the points: steps of about 3 units, each point off by up to 1 unit, as the pad
// sends them.
func shaky(r *rand.Rand, via ...pt) []pt {
	var out []pt
	for i := 0; i+1 < len(via); i++ {
		a, b := via[i], via[i+1]
		l := isqrt(dist2(a, b))
		n := max(1, int(l/3))
		for k := 0; k < n; k++ {
			x := a.X + (b.X-a.X)*k/n + r.IntN(3) - 1
			y := a.Y + (b.Y-a.Y)*k/n + r.IntN(3) - 1
			out = append(out, pt{x, y})
		}
	}
	return append(out, via[len(via)-1])
}

// two: the start of two dots, (330, 500) and (670, 500).
func two() *pos { return start(2) }

// put: a judged line through via (a hand's line), placed with its middle spot; fails the test when refused.
func put(t *testing.T, p *pos, r *rand.Rand, via ...pt) {
	t.Helper()
	l, sp, why := p.lift(shaky(r, via...), Normal)
	if why != "" {
		t.Fatalf("line through %v refused: %s", via, why)
	}
	l.K = middle(sp, len(l.P))
	if why := p.judge(&l, Normal); why != "" {
		t.Fatalf("line with its new dot refused: %s", why)
	}
	p.add(l)
}

// TestJudgeYes: lines a shaky hand draws that the judge takes: a straight line, a curve, a loop, a loop
// around a dot, a line ending on a new dot, a third line at a dot between two others.
func TestJudgeYes(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for seed := range 50 {
		r = rand.New(rand.NewPCG(uint64(seed), 7))
		p := two()
		put(t, p, r, pt{332, 501}, pt{668, 499})                             // straight, ends a little off the dots
		put(t, p, r, pt{330, 505}, pt{250, 700}, pt{420, 700}, pt{334, 506}) // a loop under the left dot
		put(t, p, r, pt{668, 495}, pt{600, 300}, pt{500, 300}, pt{502, 495}) // a curve to the new dot 2
		if p.free(0) != 0 || p.free(1) != 1 || p.free(2) != 0 || p.free(3) != 1 || p.free(4) != 1 {
			t.Fatalf("free ends %v", p.ends)
		}
		// From the loop's new dot around under everything to the right dot.
		c := p.dots[3]
		put(t, p, r, c, pt{c.X, 850}, pt{690, 850}, pt{672, 503})
		// A loop from the curve's new dot (4) can not be: one free end. A line from it to dot 5, outside.
		d, e := p.dots[4], p.dots[5]
		put(t, p, r, d, pt{d.X, 150}, pt{900, 150}, pt{900, 920}, pt{e.X, 920}, e)
	}
}

// refused: the judge's sentence for a hand's line through via on p.
func refused(p *pos, r *rand.Rand, via ...pt) string {
	_, _, why := p.lift(shaky(r, via...), Normal)
	return why
}

// TestJudgeRefusals: each sentence, for a line a shaky hand draws.
func TestJudgeRefusals(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	base := func() *pos {
		p := two()
		put(t, p, r, pt{330, 500}, pt{670, 500}) // a straight line; its new dot 2 near (500, 500)
		return p
	}
	full := func() *pos {
		p := base()
		put(t, p, r, pt{330, 500}, pt{330, 300}, pt{670, 300}, pt{670, 500})
		return p // dots 0 and 1: one free end each
	}
	cases := []struct {
		name, want string
		p          *pos
		via        []pt
	}{
		{"start", rStart, base(), []pt{{100, 100}, {330, 500}}},
		{"end", rEnd, base(), []pt{{330, 500}, {330, 800}, {100, 800}}},
		{"full", rFull, func() *pos {
			p := full()
			put(t, p, r, pt{330, 500}, pt{330, 700}, pt{670, 700}, pt{670, 500})
			return p
		}(), []pt{{330, 500}, {200, 800}, {670, 500}}},
		{"loop", rLoop, full(), []pt{{330, 500}, {200, 700}, {100, 600}, {330, 500}}},
		{"short", rShort, base(), []pt{{330, 500}, {350, 520}, {330, 500}}},
		{"long", rLong, base(), zigzag()},
		{"paper", rPaper, base(), []pt{{330, 500}, {330, 2}, {670, 2}, {670, 500}}},
		{"cross", rCross, base(), []pt{{330, 500}, {450, 650}, {520, 350}, {670, 500}}},
		{"close", rClose, base(), []pt{{330, 500}, {360, 560}, {400, 507}, {450, 507}, {470, 560}, {670, 560}, {670, 500}}},
		{"self", rSelf, base(), []pt{{330, 500}, {330, 800}, {450, 700}, {250, 650}, {150, 800}, {330, 500}}},
		{"selfclose", rSelfClose, base(), []pt{{330, 500}, {330, 700}, {500, 750}, {500, 650}, {337, 640}, {400, 600}, {670, 500}}},
		{"dot", rDot, three(), []pt{{300, 500}, {700, 500}}},
		{"dotclose", rDotClose, three(), []pt{{300, 500}, {500, 515}, {700, 500}}},
		{"angle", rAngle, base(), []pt{{330, 500}, {380, 494}, {500, 400}, {670, 500}}},
		{"nospot", rNoSpot, crowded(), []pt{{400, 500}, {410, 452}, {470, 452}, {480, 500}}},
	}
	for _, c := range cases {
		if got := refused(c.p, r, c.via...); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// crowded: dots at (400, 500) and (480, 500) under a line from (300, 440) to (600, 440): a line between them
// that bulges up runs too near that line everywhere a new dot could sit.
func crowded() *pos {
	p := &pos{dots: []pt{{400, 500}, {480, 500}, {300, 440}, {600, 440}}, ends: []int{0, 0, 0, 0}}
	var ps []pt
	for x := 300; x <= 600; x += 20 {
		ps = append(ps, pt{x, 440})
	}
	p.add(line{P: ps, A: 2, B: 3, K: 2})
	return p
}

// three: three dots on a row, 200 apart: a straight line from the first to the last passes the middle one.
func three() *pos { return &pos{dots: []pt{{300, 500}, {500, 500}, {700, 500}}, ends: []int{0, 0, 0}} }

// zigzag: a line from the left dot back and forth over the paper, longer than MaxPts steps.
func zigzag() []pt {
	v := []pt{{330, 500}, {330, 700}}
	for y := 720; y < 990; y += 30 {
		v = append(v, pt{20, y}, pt{980, y})
	}
	return v
}

// TestJudgeExact: chains made by hand, not by a hand: the tests that shape can not reach.
func TestJudgeExact(t *testing.T) {
	p := &pos{dots: []pt{{300, 500}, {700, 500}}, ends: []int{0, 0}}
	line := func(k int, ps ...pt) *line { return &line{P: ps, A: p.catch(ps[0]), B: p.catch(ps[len(ps)-1]), K: k} }
	straight := func() []pt {
		var ps []pt
		for x := 300; x <= 700; x += 20 {
			ps = append(ps, pt{x, 500})
		}
		return ps
	}
	if r := p.judge(line(10, straight()...), Normal); r != "" {
		t.Fatalf("straight: %s", r)
	}
	// A fold: forward, back at 20°.
	f := []pt{{300, 500}, {320, 500}, {340, 500}, {360, 500}, {341, 507}, {360, 520}, {380, 520}}
	for x := 400; x <= 700; x += 20 {
		f = append(f, pt{x, 500 + 20*(700-x)/300})
	}
	if r := p.judge(line(0, f...), Normal); r != rFold {
		t.Errorf("fold: %q", r)
	}
	// Steps too short, too long, a new dot at the end, a new dot too near an end.
	if r := p.judge(line(0, pt{300, 500}, pt{305, 500}, pt{700, 500}), Normal); r != rShort {
		t.Errorf("short step: %q", r)
	}
	if r := p.judge(line(0, pt{300, 500}, pt{700, 500}), Normal); r != rLong {
		t.Errorf("long step: %q", r)
	}
	s := straight()
	if r := p.judge(line(len(s)-1, s...), Normal); r != rNoSpot {
		t.Errorf("dot at the end: %q", r)
	}
	if r := p.judge(line(1, s...), Normal); r != rNoSpot {
		t.Errorf("dot near the start: %q", r)
	}
}

// TestThinBounds: every kept step of a shaky line is MinSeg to MaxSeg long, the chain starts and ends on its
// dots, and the judge decides on exactly the chain (the same chain judged twice: the same answer).
func TestThinBounds(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	p := two()
	for i := range 3000 {
		var via []pt
		via = append(via, pt{330 + r.IntN(40) - 20, 500 + r.IntN(40) - 20})
		for range 1 + r.IntN(4) {
			via = append(via, pt{20 + r.IntN(960), 20 + r.IntN(960)})
		}
		via = append(via, pt{670 + r.IntN(40) - 20, 500 + r.IntN(40) - 20})
		raw := shaky(r, via...)
		if i%3 == 0 { // a fast hand: far apart points
			var sparse []pt
			for k := 0; k < len(raw); k += 1 + r.IntN(40) {
				sparse = append(sparse, raw[k])
			}
			raw = append(sparse, raw[len(raw)-1])
		}
		tr := trims(Normal)[i%4]
		l, why := p.shape(raw, tr[0], tr[1])
		if why != "" {
			continue
		}
		if l.P[0] != p.dots[l.A] || l.P[len(l.P)-1] != p.dots[l.B] {
			t.Fatalf("ends not on the dots")
		}
		for k := 1; k < len(l.P); k++ {
			d := dist2(l.P[k], l.P[k-1])
			if d < MinSeg*MinSeg || d > MaxSeg*MaxSeg {
				t.Fatalf("step %d of %d is %d² long", k, len(l.P), isqrt(d))
			}
		}
		a, b := p.judge(&l, Normal), p.judge(&l, Normal)
		if a != b {
			t.Fatalf("two answers")
		}
	}
}

// TestGeom: the whole-number tests on a few cases with known answers.
func TestGeom(t *testing.T) {
	if !meets(pt{0, 0}, pt{10, 10}, pt{0, 10}, pt{10, 0}) || meets(pt{0, 0}, pt{10, 0}, pt{0, 1}, pt{10, 1}) {
		t.Error("meets: a cross, two rows")
	}
	if !meets(pt{0, 0}, pt{10, 0}, pt{10, 0}, pt{10, 5}) || !meets(pt{0, 0}, pt{10, 0}, pt{5, 0}, pt{20, 0}) {
		t.Error("meets: a touch at the end, an overlap")
	}
	if meets(pt{0, 0}, pt{10, 0}, pt{11, 0}, pt{20, 0}) {
		t.Error("meets: two pieces of a row")
	}
	if !farPS(pt{5, 10}, pt{0, 0}, pt{10, 0}, 100) || farPS(pt{5, 9}, pt{0, 0}, pt{10, 0}, 100) {
		t.Error("farPS")
	}
	if !wide(pt{100, 0}, pt{100, 27}, 67) || wide(pt{100, 0}, pt{100, 26}, 67) { // tan 15° = 0.268
		t.Error("wide at 15°")
	}
	for _, n := range []int64{0, 1, 2, 3, 4, 99, 100, 101, 1 << 40, 1<<62 - 1} {
		s := isqrt(n)
		if s*s > n || (s+1)*(s+1) <= n {
			t.Errorf("isqrt(%d) = %d", n, s)
		}
	}
}

// steps: a chain through the points, each leg cut into equal steps of at most 20 units.
func steps(via ...pt) []pt {
	out := []pt{via[0]}
	for i := 0; i+1 < len(via); i++ {
		a, b := via[i], via[i+1]
		n := max(1, int((isqrt(dist2(a, b))+19)/20))
		for k := 1; k <= n; k++ {
			out = append(out, pt{a.X + (b.X-a.X)*k/n, a.Y + (b.Y-a.Y)*k/n})
		}
	}
	return out
}

// TestNearRingCross: inside the near ring of a dot two lines share, a crossing is still a crossing (review AL,
// M1). Line y leaves dot 0 to the east, then turns up and over to dot 1; line x leaves dot 0 up to the right and
// cuts y's second step 18 units from the dot, then runs east to dot 1. Every point of the two crossing steps lies
// within Near of dot 0. The same line x passing under y's step instead is taken: the crossing is the reason.
func TestNearRingCross(t *testing.T) {
	p := &pos{dots: []pt{{300, 500}, {700, 500}}, ends: []int{0, 0}}
	y := line{P: append([]pt{{300, 500}, {313, 500}, {322, 491}}, steps(pt{322, 491}, pt{350, 440}, pt{500, 400}, pt{650, 440}, pt{700, 500})[1:]...), A: 0, B: 1}
	y.K = slices.Index(y.P, pt{500, 400})
	if y.K < 0 {
		t.Fatal("y has no vertex at the top")
	}
	p.add(y)
	q := p.dots[0]
	for _, v := range y.P[1:3] {
		if dist2(v, q) > Near*Near {
			t.Fatalf("y's step leaves the near ring at %v", v)
		}
	}
	east := steps(pt{325, 497}, pt{345, 500}, pt{700, 500})
	x := line{P: append([]pt{{300, 500}, {309, 491}}, east...), A: 0, B: 1}
	for _, v := range x.P[1:3] {
		if dist2(v, q) > Near*Near {
			t.Fatalf("x's step leaves the near ring at %v", v)
		}
	}
	if !meets(x.P[1], x.P[2], y.P[1], y.P[2]) {
		t.Fatal("the steps do not cross")
	}
	if r := p.judge(&x, Floor); r != rCross {
		t.Errorf("a crossing inside the near ring: got %q, want %q", r, rCross)
	}
	// The control: x's first step goes under y's (east, then on), and the line is taken.
	ok := line{P: append([]pt{{300, 500}, {311, 506}}, east...), A: 0, B: 1}
	if meets(ok.P[1], ok.P[2], y.P[1], y.P[2]) {
		t.Fatal("the control crosses")
	}
	if r := p.judge(&ok, Floor); r != "" {
		t.Errorf("the same line without the crossing: %q", r)
	}
}

// TestSpotOnDot: the new dot never sits within Dots.Dot of another dot (review AL, M5). A chain from dot 0 to
// dot 2 bends over dot 1 and has a vertex 18 units above it: that vertex is no spot at Normal (Dot 24), and is
// one at Floor (Dot 12); a vertex far from every dot on the same chain is a spot. The chain is not judged: the
// dot rule refuses such a line anyway, so only this test guards the spot's own check.
func TestSpotOnDot(t *testing.T) {
	p := three()
	l := line{P: steps(pt{300, 500}, pt{400, 482}, pt{500, 482}, pt{600, 482}, pt{700, 500}), A: 0, B: 2}
	k := slices.Index(l.P, pt{500, 482})
	if k < 0 {
		t.Fatal("no vertex above dot 1")
	}
	if p.spot(&l, k, Normal) {
		t.Errorf("a new dot 18 units from dot 1 at Normal (Dot %d)", Normal.Dot)
	}
	if !p.spot(&l, k, Floor) {
		t.Errorf("18 units from dot 1 at Floor (Dot %d) is a spot", Floor.Dot)
	}
	far := slices.Index(l.P, pt{400, 482})
	if far < 0 || !p.spot(&l, far, Normal) {
		t.Errorf("a vertex far from every dot is a spot")
	}
}

// TestTrimKeepsHand (M2): a hand's loop whose two legs leave the dot 36° to 60° apart is taken. Its legs run
// within Unsure of the dot side by side: the straight cut at Unsure brought the two cut ends together; the first
// trim (DotR + Line) keeps the hand's own points there.
func TestTrimKeepsHand(t *testing.T) {
	for _, deg := range []int{36, 40, 44, 50, 60} {
		petal(t, deg) // fails the test when lift refuses the hand's loop
	}
}
