package draughts

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// climbSteps: the steps of each hill climb in TestLineWorkClimb. DRAUGHTS_CLIMB sets it (the report's long run:
// 2,000, as long as review Z's climb); else 40, and 8 under -short.
func climbSteps() int {
	if n, err := strconv.Atoi(os.Getenv("DRAUGHTS_CLIMB")); err == nil && n > 0 {
		return n
	}
	if testing.Short() {
		return 8
	}
	return 40
}

// pieceLimit: the most pieces a side has, as at the start.
func pieceLimit(v int8) int {
	if v == vTurkish {
		return 16
	}
	return 20
}

func sideCount(p *pos, s int8) int {
	m, k := p.count(s)
	return m + k
}

// climbStep: one random change of a board within the piece limits: a piece moved, crowned or uncrowned, added,
// taken off or given to the other side. A man on its own far row becomes a king.
func climbStep(p pos, r *rand.Rand) pos {
	vt := p.vt()
	size := vt.n * vt.n
	free := func() int {
		for {
			if sq := r.IntN(size); vt.used(sq) {
				return sq
			}
		}
	}
	var on []int
	for sq := 0; sq < size; sq++ {
		if p.b[sq] != 0 {
			on = append(on, sq)
		}
	}
	pick := func() int { return on[r.IntN(len(on))] }
	switch k := r.IntN(6); {
	case len(on) == 0 || k == 0:
		sq, x := free(), int8(1+r.IntN(4))
		if p.b[sq] == 0 && sideCount(&p, side(x)) < pieceLimit(p.v) {
			p.b[sq] = x
		}
	case k <= 2:
		from, to := pick(), free()
		if p.b[to] == 0 {
			p.b[to], p.b[from] = p.b[from], 0
		}
	case k == 3:
		sq := pick()
		if isKing(p.b[sq]) {
			p.b[sq] -= 2
		} else {
			p.b[sq] += 2
		}
	case k == 4 && len(on) > 4:
		p.b[pick()] = 0
	default:
		sq := pick()
		x := p.b[sq]
		y := x + 1
		if side(x) == 2 {
			y = x - 1
		}
		if sideCount(&p, side(y)) < pieceLimit(p.v) {
			p.b[sq] = y
		}
	}
	for sq := 0; sq < size; sq++ {
		if x := p.b[sq]; x == 1 && sq/vt.n == 0 || x == 2 && sq/vt.n == vt.n-1 {
			p.b[sq] += 2
		}
	}
	return p
}

// denseBoard: many pieces of both sides, half of them kings.
func denseBoard(v int8, r *rand.Rand) pos {
	p := pos{turn: 1 + int8(r.IntN(2)), v: v}
	vt := p.vt()
	for _, s := range []int8{1, 2} {
		want := pieceLimit(v)/2 + r.IntN(pieceLimit(v)/2+1)
		for tries := 0; tries < 1000 && sideCount(&p, s) < want; tries++ {
			sq := r.IntN(vt.n * vt.n)
			if !vt.used(sq) || p.b[sq] != 0 {
				continue
			}
			x := s
			if r.IntN(2) == 0 || s == 1 && sq/vt.n == 0 || s == 2 && sq/vt.n == vt.n-1 {
				x += 2
			}
			p.b[sq] = x
		}
	}
	return p
}

func boardRows(p pos) string {
	vt := p.vt()
	var rows []string
	for r := 0; r < vt.n; r++ {
		var b strings.Builder
		for c := 0; c < vt.n; c++ {
			b.WriteByte(".wbWB"[p.b[r*vt.n+c]])
		}
		rows = append(rows, `"`+b.String()+`"`)
	}
	return fmt.Sprintf("%s turn %d {%s}", vt.id, p.turn, strings.Join(rows, ","))
}

// TestLineWorkClimb climbs for the most work of one move list, from the crowded boards (both sides to move) and
// two dense random boards per rule set: each step keeps a change that costs as much or more. No list passes
// maxLineWork; a capped list holds checkFallback, an uncapped one equals the plain way's when that ends within
// 50,000 stops. It reports the most work and the slowest list.
func TestLineWorkClimb(t *testing.T) {
	steps := climbSteps()
	for _, v := range []int8{vTurkish, vLarge} {
		var starts []pos
		for _, c := range crowded {
			if c.v == v {
				p := rowsPos(t, c.v, c.rows)
				starts = append(starts, p)
				p.turn = 2
				starts = append(starts, p)
			}
		}
		r := rand.New(rand.NewPCG(19, uint64(v)))
		starts = append(starts, denseBoard(v, r), denseBoard(v, r))
		most, cut, lists := 0, 0, 0
		var slow time.Duration
		var mostBoard string
		check := func(p pos) int {
			start := time.Now()
			got, work := p.farCaptures()
			took := time.Since(start)
			lists++
			if work > maxLineWork {
				t.Fatalf("work %d, at most %d: %s", work, maxLineWork, boardRows(p))
			}
			if work > most {
				most, mostBoard = work, boardRows(p)
			}
			slow = max(slow, took)
			if capped(work) {
				cut++
				checkFallback(t, p, got, boardRows(p))
				return work
			}
			budget := 50_000
			var all []move
			for sq := 0; sq < p.vt().n*p.vt().n && budget >= 0; sq++ {
				if x := p.b[sq]; x != 0 && side(x) == p.turn {
					all = p.captures(sq, all, &budget)
				}
			}
			if budget >= 0 {
				var want []move
				if len(all) > 0 {
					want = same1(p.most(all))
				}
				if g, w := linesText(got), linesText(want); g != w {
					t.Fatalf("%s:\nmoves %s\nplain %s", boardRows(p), g, w)
				}
			}
			return work
		}
		for _, p := range starts {
			cur := check(p)
			for range steps {
				q := climbStep(p, r)
				if r.IntN(16) == 0 {
					q = climbStep(q, r)
				}
				if w := check(q); w >= cur {
					p, cur = q, w
				}
			}
		}
		t.Logf("%s: %d starts, %d steps each, %d lists, %d capped; most work %d (bound %d), slowest list %v; most on %s",
			variants[v].id, len(starts), steps, lists, cut, most, maxLineWork, slow, mostBoard)
	}
}
