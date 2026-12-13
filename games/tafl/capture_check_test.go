package tafl

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

// A second capture rule, written from rules.md by the pack's reviewer and apart from do(): it sees a piece taken
// by its own side's move, a wrong throne or corner, a wrong king rule. Compared with do() on played games.
type tb struct {
	n     int
	c     []int8
	armed bool
}

func (b *tb) at(x, y int) int8 {
	if x < 0 || y < 0 || x >= b.n || y >= b.n {
		return -1
	}
	return b.c[y*b.n+x]
}
func (b *tb) isMid(x, y int) bool    { return x == b.n/2 && y == b.n/2 }
func (b *tb) isCorner(x, y int) bool { return (x == 0 || x == b.n-1) && (y == 0 || y == b.n-1) }

// hostile: square (x,y) acts as a foe of a piece of side s (1 att, 2 def).
func (b *tb) hostile(x, y int, s int8) bool {
	c := b.at(x, y)
	switch c {
	case -1:
		return false
	case 0:
		return b.isMid(x, y) || (b.n == 7 && b.isCorner(x, y))
	case 1:
		return s == 2
	case 2:
		return s == 1
	case 3:
		return s == 1 && b.armed
	}
	return false
}

// after: the board after piece at f moves to t, with the captures.
func (b *tb) after(fx, fy, tx, ty int) []int8 {
	out := append([]int8{}, b.c...)
	nb := &tb{n: b.n, c: out, armed: b.armed}
	p := out[fy*b.n+fx]
	out[fy*b.n+fx] = 0
	out[ty*b.n+tx] = p
	var s int8 = 1
	if p != 1 {
		s = 2
	}
	if p == 3 && !b.armed {
		return out
	}
	var gone [][2]int
	for _, d := range [][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
		ax, ay := tx+d[0], ty+d[1]
		c := nb.at(ax, ay)
		if c <= 0 {
			continue
		}
		cs := int8(1)
		if c != 1 {
			cs = 2
		}
		if cs == s {
			continue
		}
		if c == 3 {
			// the king; only attackers get here.
			if b.n == 9 && (nb.isMid(ax, ay) || nb.isMid(ax+1, ay) || nb.isMid(ax-1, ay) || nb.isMid(ax, ay+1) || nb.isMid(ax, ay-1)) {
				all := true
				for _, e := range [][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
					qx, qy := ax+e[0], ay+e[1]
					if !(nb.at(qx, qy) == 1 || nb.isMid(qx, qy)) {
						all = false
					}
				}
				if all {
					gone = append(gone, [2]int{ax, ay})
				}
				continue
			}
			if nb.hostile(ax+d[0], ay+d[1], 2) {
				gone = append(gone, [2]int{ax, ay})
			}
			continue
		}
		if nb.hostile(ax+d[0], ay+d[1], cs) {
			gone = append(gone, [2]int{ax, ay})
		}
	}
	for _, g := range gone {
		out[g[1]*b.n+g[0]] = 0
	}
	return out
}

func TestCapturesMatchTheSecondRule(t *testing.T) {
	stats := map[string]int{}
	for _, size := range []int{7, 9} {
		for game := 0; game < 1000; game++ {
			rnd := rand.New(rand.NewPCG(uint64(game), uint64(size)))
			p := newPos(size)
			for ply := 0; ply < 300 && p.done() == 0; ply++ {
				ms := p.moves(nil)
				// bias: moves next to a foe, so captures happen often
				var near []mv
				for _, m := range ms {
					for d := 0; d < 4; d++ {
						a := p.step(int(m.t), d)
						if a >= 0 && p.b[a] != 0 && sideOf(p.b[a]) != p.turn {
							near = append(near, m)
							break
						}
					}
				}
				m := ms[rnd.IntN(len(ms))]
				if len(near) > 0 && rnd.IntN(2) == 0 {
					m = near[rnd.IntN(len(near))]
				}
				b := &tb{n: size, c: append([]int8{}, p.b[:p.size()]...), armed: boards[size].armed}
				want := b.after(int(m.f)%size, int(m.f)/size, int(m.t)%size, int(m.t)/size)
				_, nt := p.do(m)
				if nt > 0 {
					stats[fmt.Sprintf("%d caps", size)] += nt
				}
				if fmt.Sprint(want) != fmt.Sprint(p.b[:p.size()]) {
					t.Fatalf("board %d game %d ply %d move %v:\ngame %v\nmine %v", size, game, ply, m, p.b[:p.size()], want)
				}
			}
			stats[fmt.Sprintf("%d end %d", size, p.done())]++
		}
	}
	t.Logf("all agree: %v", stats)
}
