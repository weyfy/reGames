package sprouts

import (
	"math/rand/v2"
	"sync"
	"testing"
)

// A loop from dot 0 around dot 1 of two: two regions, dot 1 inside with the loop's inner corners.
func TestOutsideSign(t *testing.T) {
	p := two()
	put(t, p, rand.New(rand.NewPCG(1, 1)), pt{330, 500}, pt{330, 380}, pt{800, 380}, pt{800, 620},
		pt{330, 620}, pt{330, 500})
	tp := p.topo()
	if tp.regions != 2 {
		t.Fatalf("regions %d, want 2", tp.regions)
	}
	in := tp.corners[1][0]
	if in == tp.regions-1 {
		t.Fatalf("dot 1 lies outside")
	}
	for _, d := range []int{0, 2} {
		n := 0
		for _, r := range tp.corners[d] {
			if r == in {
				n++
			}
		}
		if n != 1 {
			t.Errorf("dot %d: %d corners inside, want 1 (%v)", d, n, tp.corners[d])
		}
	}
	if !p.moves(tp) {
		t.Fatal("no move after one loop")
	}
}

// randomGame plays a game of n dots with random lines of the maker; each drawing goes to look before the next
// line. It gives the drawing and its status at the end.
func randomGame(n int, r *rand.Rand, look func(p *pos, st int)) (*pos, int) {
	p := start(n)
	for {
		st, ds := p.status()
		if look != nil {
			look(p, st)
		}
		if st == Done || st == NoRoom {
			return p, st
		}
		m := p.maker(p.topo(), ds)
		vs := m.moves()
		r.Shuffle(len(vs), func(i, j int) { vs[i], vs[j] = vs[j], vs[i] })
		var ln line
		ok := false
		for _, v := range vs {
			if ln, ok = m.any(v, r, 3); ok {
				break
			}
		}
		if !ok {
			ln, ok = p.someLine(p.topo(), ds)
		}
		if !ok {
			panic("status found room, the maker none")
		}
		p.add(ln)
	}
}

// flood: the parts of the paper by a bitmap of the lines (one cell a grid unit, lines as 8-way chains of
// cells, parts 4-way).
type flood struct {
	lab []int32
}

const fw = Grid + 1

func newFlood(p *pos) *flood {
	wall := make([]bool, fw*fw)
	for _, l := range p.lines {
		for i := 0; i+1 < len(l.P); i++ {
			a, b := l.P[i], l.P[i+1]
			v := b.sub(a)
			n := int64(4*max(abs(v.X), abs(v.Y)) + 1)
			for k := int64(0); k <= n; k++ {
				x, y := a.X+int(divRound(int64(v.X)*k, n)), a.Y+int(divRound(int64(v.Y)*k, n))
				wall[y*fw+x] = true
			}
		}
	}
	f := &flood{lab: make([]int32, fw*fw)}
	queue := make([]int32, 0, 1<<16)
	next := int32(0)
	for s := range wall {
		if wall[s] || f.lab[s] != 0 {
			continue
		}
		next++
		f.lab[s] = next
		queue = append(queue[:0], int32(s))
		for h := 0; h < len(queue); h++ {
			c := int(queue[h])
			x, y := c%fw, c/fw
			for _, n := range [4]int{c - 1, c + 1, c - fw, c + fw} {
				if n < 0 || n >= len(wall) || (n == c-1 && x == 0) || (n == c+1 && x == fw-1) {
					continue
				}
				_ = y
				if wall[n] || f.lab[n] != 0 {
					continue
				}
				f.lab[n] = next
				queue = append(queue, int32(n))
			}
		}
	}
	return f
}

// probe: a point beside half-edge h on its face's side (the right of its way), clear of every other segment,
// or false.
func probe(p *pos, tp *topo, h int) (pt, bool) {
	ps := p.points(tp.hs[h])
	n := len(ps) - 1
	for k := 0; k < n; k++ {
		i := n/2 + (k+1)/2*(1-2*(k%2)) // the middle first, then outward
		if i < 0 || i >= n {
			continue
		}
		a, b := ps[i], ps[i+1]
		m := pt{int(divRound(int64(a.X+b.X), 2)), int(divRound(int64(a.Y+b.Y), 2))}
		v := b.sub(a)
		right := pt{-v.Y, v.X}
		l := isqrt(len2(right))
		q := pt{m.X + int(divRound(int64(right.X)*2, l)), m.Y + int(divRound(int64(right.Y)*2, l))}
		// q lies within 2.8 of m: a segment 3.6 from m does not pass between them; and q keeps 1.4 from every
		// segment, so its cell is no cell of a line.
		if !farPS(q, a, b, 2) {
			continue
		}
		ok := true
		for li := range p.lines {
			P := p.lines[li].P
			for j := 0; ok && j+1 < len(P); j++ {
				c, d := P[j], P[j+1]
				if c == a && d == b || c == b && d == a {
					continue
				}
				if !farPS(m, c, d, 13) || !farPS(q, c, d, 2) {
					ok = false
				}
			}
		}
		if ok {
			return q, true
		}
	}
	return pt{}, false
}

// crossCheck compares the regions of the face walk with the parts of the bitmap: probes beside each half-edge
// and at each dot without lines. It gives the probes compared, those left out, and the first difference.
func crossCheck(p *pos) (n, skipped int, diff string) {
	tp := p.topo()
	f := newFlood(p)
	toLab := map[int]int32{}
	toReg := map[int32]int{}
	see := func(q pt, r int) string {
		lb := f.lab[q.Y*fw+q.X]
		if lb == 0 {
			return "probe on a wall"
		}
		n++
		if g, ok := toLab[r]; ok && g != lb {
			return "one region, two parts of the bitmap"
		}
		if g, ok := toReg[lb]; ok && g != r {
			return "two regions, one part of the bitmap"
		}
		toLab[r], toReg[lb] = lb, r
		return ""
	}
	for h := range tp.hs {
		q, ok := probe(p, tp, h)
		if !ok {
			skipped++
			continue
		}
		if d := see(q, tp.region[tp.face[h]]); d != "" {
			return n, skipped, d
		}
	}
	for d := range p.dots {
		if len(tp.outs[d]) == 0 {
			if s := see(p.dots[d], tp.corners[d][0]); s != "" {
				return n, skipped, s
			}
		}
	}
	return n, skipped, ""
}

// The regions of the face walk against a bitmap flood fill, in every drawing of 2,000 random games of 2 to 6
// dots. The games end by the count of the rule and exactly when the rule leaves no move.
func TestRegionsFlood(t *testing.T) {
	games := 2000
	if testing.Short() {
		games = 200
	}
	type tally struct{ games, drawings, probes, skipped, tight, noRoom, tightGames int }
	var mu sync.Mutex
	var all tally
	var wg sync.WaitGroup
	const workers = 4
	for w := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var tl tally
			for g := w; g < games; g += workers {
				n := 2 + g%5
				r := rand.New(rand.NewPCG(uint64(g), 25))
				sawTight := false
				p, st := randomGame(n, r, func(p *pos, st int) {
					tl.drawings++
					pr, sk, d := crossCheck(p)
					tl.probes += pr
					tl.skipped += sk
					if d != "" {
						t.Errorf("game %d after %d lines: %s", g, len(p.lines), d)
					}
					if st == Tight {
						tl.tight++
						sawTight = true
					}
				})
				tl.games++
				if sawTight {
					tl.tightGames++
				}
				if len(p.lines) > 3*n-1 {
					t.Errorf("game %d: %d lines from %d dots", g, len(p.lines), n)
				}
				switch st {
				case Done:
					if p.moves(p.topo()) {
						t.Errorf("game %d: over with a move left", g)
					}
				case NoRoom:
					tl.noRoom++
				}
			}
			mu.Lock()
			all.games += tl.games
			all.drawings += tl.drawings
			all.probes += tl.probes
			all.skipped += tl.skipped
			all.tight += tl.tight
			all.tightGames += tl.tightGames
			all.noRoom += tl.noRoom
			mu.Unlock()
		}()
	}
	wg.Wait()
	t.Logf("%d games, %d drawings, %d probes compared, %d half-edges without a clear probe", all.games,
		all.drawings, all.probes, all.skipped)
	t.Logf("tight drawings %d (in %d games), games ended without room %d", all.tight, all.tightGames, all.noRoom)
	if all.skipped*20 > all.probes {
		t.Errorf("too many probes left out: %d of %d", all.skipped, all.probes+all.skipped)
	}
}
