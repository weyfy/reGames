package draughts

import (
	"context"
	"os"
	"testing"
	"time"

	"gamespaper/kit"
)

// midGame plays n random turns from the start of variant v, the same every run.
func midGame(v int8, n int, seed uint64) pos {
	p := newPos(v)
	rnd := kit.Rand(seed, 9)
	for i := 0; i < n; i++ {
		ms := p.moves()
		if len(ms) == 0 {
			break
		}
		p.do(ms[rnd.IntN(len(ms))])
	}
	return p
}

// On the large and the Turkish board the tablet stops at its node cap, per level and for the hint: at most one
// node more for each move of the turn (the first depth scores every move). The crowded boards: crowded_test.go.
func TestNodeCapHeld(t *testing.T) {
	for _, v := range []int8{vLarge, vTurkish} {
		for seed := uint64(0); seed < 6; seed++ {
			p := midGame(v, 10+int(seed)*6, seed)
			moves := len(p.moves())
			for lv := 0; lv <= levels; lv++ {
				_, n := searchWith(context.Background(), p, lv, 0, Nodes[lv], kit.Rand(seed, 0))
				if n > Nodes[lv]+moves {
					t.Fatalf("%s level %d: %d nodes, cap %d + %d moves", variants[v].id, lv, n, Nodes[lv], moves)
				}
			}
		}
	}
}

// TestSpeedBoards logs the time and the nodes of one tablet turn per level on the large and the Turkish board,
// from the start and from three middle games. Times on this machine; a slow tablet core is several times slower.
func TestSpeedBoards(t *testing.T) {
	for _, v := range []int8{vLarge, vTurkish} {
		var worst [levels + 1]time.Duration
		var nodes [levels + 1]int
		for i, plies := range []int{0, 12, 24, 40} {
			p := midGame(v, plies, uint64(i))
			for lv := 0; lv <= levels; lv++ {
				start := time.Now()
				_, n := search(context.Background(), p, lv, kit.Rand(1, 1))
				if d := time.Since(start); d > worst[lv] {
					worst[lv], nodes[lv] = d, n
				}
			}
		}
		for lv := 0; lv <= levels; lv++ {
			t.Logf("%s level %d: slowest %v (%d nodes, cap %d)", variants[v].id, lv, worst[lv].Round(time.Millisecond),
				nodes[lv], Nodes[lv])
		}
	}
}

// playOut plays one game between two levels on variant v; top plays side topSide. It returns the winner (0: draw)
// and the end. caps, if set, replace the node caps for the run.
func playOut(t *testing.T, v int8, low, high int, topSide int8, seed uint64) (int8, string) {
	t.Helper()
	g := newState(t, `{"mode":"two","rules":"`+variants[v].id+`"}`)
	rnd := kit.Rand(seed, 3)
	for !g.over() {
		lv := low
		if g.p.turn == topSide {
			lv = high
		}
		m, _ := search(context.Background(), g.p, lv, rnd)
		if err := g.play(ints(m.path)); err != nil {
			t.Fatal(err)
		}
	}
	return g.win, g.end
}

// The strongest level beats the lowest on the large and the Turkish board. The test runs with smaller caps to
// stay short; STRENGTH=1 runs it at the real caps with more games (the report's numbers).
func TestTopBeatsLowestBoards(t *testing.T) {
	games := 6
	if os.Getenv("STRENGTH") == "" {
		old := Nodes
		defer func() { Nodes = old }()
		Nodes = [levels + 1]int{4_000, 2_000, 4_000, 8_000, 16_000}
	} else {
		games = 20
	}
	for _, v := range []int8{vLarge, vTurkish} {
		wins, draws := 0, 0
		for i := 0; i < games; i++ {
			top := int8(1 + i%2)
			win, _ := playOut(t, v, 1, 4, top, uint64(i))
			switch win {
			case top:
				wins++
			case 0:
				draws++
			}
		}
		t.Logf("%s: level 4 won %d, drew %d of %d against level 1", variants[v].id, wins, draws, games)
		if wins*4 < games*3 {
			t.Fatalf("%s: level 4 won only %d of %d", variants[v].id, wins, games)
		}
	}
}
