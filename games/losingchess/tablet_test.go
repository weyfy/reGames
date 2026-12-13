package losingchess

import (
	"context"
	"os"
	"slices"
	"testing"
	"time"

	"gamespaper/kit"
)

// The tablet never makes an illegal move: 20,000 random positions, the tablet's move at each level in turn, each
// checked by the second generator (simple_test.go). On each position the two generators also agree on the whole
// list of moves and on whether the side to move has won. Level 4 searches its full cap at every 50th of its
// positions and 5,000 positions else, so the test ends in minutes.
func TestTabletLegal(t *testing.T) {
	n := 20_000
	if testing.Short() {
		n = 2_000
	}
	rnd := kit.Rand(17, 1)
	moves := 0
	for i := range n {
		p := randomPos(rnd)
		simple := sFrom(p)
		want := simple.all()
		if got := engineList(p); !slices.Equal(got, want) {
			t.Fatalf("position %d: engine %v, second generator %v", i, got, want)
		}
		if p.over() != simple.won() {
			t.Fatalf("position %d: the end differs", i)
		}
		lv := i%levels + 1
		cap := Nodes[lv]
		if lv == 4 && i%200 != 3 {
			cap = 5_000
		}
		m, nodes := searchCap(context.Background(), p, lv, cap, rnd)
		if nodes > cap {
			t.Fatalf("position %d level %d: %d nodes, cap %d", i, lv, nodes, cap)
		}
		if !slices.Contains(want, m.uci()) {
			t.Fatalf("position %d level %d: the tablet plays %s, legal %v", i, lv, m.uci(), want)
		}
		moves++
	}
	t.Logf("%d positions, %d tablet moves checked", n, moves)
}

// The cap holds for the whole turn at each level; the test logs the most nodes and the longest turn per level.
// TIMES=1 gives the times of 300 positions per level. Alone on this machine the longest turn took 0.12 s
// (2026-12-12). A wall clock says little on a busy machine: the bound is a guard against a hang, no more. A turn
// fails past 5 s.
func TestNodeCap(t *testing.T) {
	count := 60
	if os.Getenv("TIMES") != "" {
		count = 300
	}
	for lv := 1; lv <= levels; lv++ {
		rnd := kit.Rand(uint64(lv), 8)
		most, slowest := 0, time.Duration(0)
		var total time.Duration
		for range count {
			p := randomPos(rnd)
			start := time.Now()
			_, nodes := search(context.Background(), p, lv, rnd)
			d := time.Since(start)
			total += d
			most, slowest = max(most, nodes), max(slowest, d)
			if nodes > Nodes[lv] {
				t.Fatalf("level %d: %d nodes, cap %d", lv, nodes, Nodes[lv])
			}
		}
		t.Logf("level %d: cap %d, most %d nodes, longest %v, mean %v", lv, Nodes[lv], most, slowest.Round(time.Millisecond), (total / time.Duration(count)).Round(time.Millisecond))
		if slowest > 5*time.Second {
			t.Errorf("level %d: a turn of %v on this machine", lv, slowest)
		}
	}
}
