package linegrid

import (
	"math/rand/v2"
	"testing"
	"time"
)

// TestPatchLoopEnds: a patch that can never grow large enough (twice the squares) gives nil after MaxPatches
// patches, so the maker takes its next try instead of hanging (review AF, L5); a patch that can gives a loop.
func TestPatchLoopEnds(t *testing.T) {
	g := NewGrid(5, 5, "", "", nil)
	rnd := rand.New(rand.NewPCG(1, 2))
	if m := PatchLoop(rnd, g, 1.0/3, 3.0/5); m == nil || !g.OneLoop(m) {
		t.Fatalf("no loop: %v", m)
	}
	done := make(chan int, 1)
	go func() {
		m, k := PatchLoopCount(rnd, g, 2, 2)
		if m != nil {
			k = -1
		}
		done <- k
	}()
	select {
	case k := <-done:
		if k != MaxPatches {
			t.Fatalf("an impossible patch: %d patches, want nil after %d", k, MaxPatches)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("PatchLoop hangs on a patch that can never be large enough")
	}
}

// TestPatchLoopBoundIdle: for the makers' own grids MaxPatches never bites, so the bound changes no puzzle
// (review AI, low 2): 3,000 seeded lines a size as Hedge makes them (5, 7 and 9 squares a side, a third to three
// fifths of the squares) all come, each after a few patches.
func TestPatchLoopBoundIdle(t *testing.T) {
	const few = 10
	for _, n := range []int{5, 7, 9} {
		g := NewGrid(n+1, n+1, "", "", nil)
		most := 0
		for seed := range uint64(3000) {
			m, k := PatchLoopCount(rand.New(rand.NewPCG(seed, 77)), g, 1.0/3, 3.0/5)
			if m == nil || !g.OneLoop(m) {
				t.Fatalf("%d squares a side, seed %d: no loop after %d patches", n, seed, k)
			}
			most = max(most, k)
		}
		if most > few {
			t.Errorf("%d squares a side: %d patches for one line, at most %d", n, most, few)
		}
		t.Logf("%d squares a side: at most %d patches for a line", n, most)
	}
}
