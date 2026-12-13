package draughts

import (
	"testing"

	"gamespaper/kit"
)

func enginePerft(p *pos, d int) int {
	if d == 0 {
		return 1
	}
	n := 0
	for _, m := range p.moves() {
		q := *p
		q.do(m)
		n += enginePerft(&q, d-1)
	}
	return n
}

// The count of move lines from the start, by the engine and by the slow generator (slow_test.go). The large board's
// counts are the published ones for international draughts.
func TestPerft(t *testing.T) {
	for _, c := range []struct {
		v    int8
		want []int // nil: not published, the two generators must agree
		d    int
	}{
		{vLarge, []int{9, 81, 658, 4265, 27117, 167140}, 6},
		{vTurkish, nil, 5},
	} {
		p := newPos(c.v)
		b := sStart(c.v == vTurkish)
		for d := 1; d <= c.d; d++ {
			e, s := enginePerft(&p, d), b.perft(d)
			t.Logf("%s depth %d: engine %d, slow %d", variants[c.v].id, d, e, s)
			if e != s || c.want != nil && e != c.want[d-1] {
				t.Fatalf("%s depth %d: engine %d, slow %d, want %v", variants[c.v].id, d, e, s, c.want)
			}
		}
	}
}

// Along a few lines of random play, both generators give the same moves in every position, also deep in the game
// where kings fly.
func TestSameMovesAsSlow(t *testing.T) {
	for _, v := range []int8{vLarge, vTurkish} {
		rnd := kit.Rand(5, uint64(v))
		checked := 0
		for game := 0; game < 60; game++ {
			p := newPos(v)
			for ply := 0; ply < 300; ply++ {
				ms := p.moves()
				if e, s := eKeys(&p, ms), sKeys(sFrom(&p)); e != s {
					t.Fatalf("%s game %d ply %d:\nengine %s\nslow   %s", variants[v].id, game, ply, e, s)
				}
				checked++
				if len(ms) == 0 || v == vTurkish && lone(&p) != 0 {
					break
				}
				p.do(ms[rnd.IntN(len(ms))])
			}
		}
		t.Logf("%s: %d positions", variants[v].id, checked)
	}
}
