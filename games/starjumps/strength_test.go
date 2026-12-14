package starjumps

import (
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"
)

// duel plays one game of two sides on the star: level a for side 0 (it moves first), level b for side 1; level 0
// is a random mover. It returns the winner (the leader when the moves run out) and the slowest turn per level.
func duel(shape string, a, b int, seed uint64) (int, [4]time.Duration) {
	g := &state{Players: defaults(2), Board: shape, Finish: First, Moves: [][]int{}}
	g.reset()
	rnd := rand.New(rand.NewPCG(seed, 77))
	var slow [4]time.Duration
	seen := newSeen(g.p.b.n)
	for !g.over {
		lv := []int{a, b}[g.turn]
		var m [2]int
		if lv == 0 {
			ms := g.p.moves(g.turn, seen)
			x := ms[rnd.IntN(len(ms))]
			m = [2]int{x.from, x.to}
		} else {
			start := time.Now()
			m, _ = bestMove(context.Background(), &g.p, g.turn, lv, rnd)
			slow[lv] = max(slow[lv], time.Since(start))
		}
		if err := g.play(m[0], m[1]); err != nil {
			panic(err)
		}
	}
	return g.won(), slow
}

// match plays games each way: the stronger level as side 0, then as side 1. It returns its wins each way.
func match(shape string, strong, weak, games int) ([2]int, [4]time.Duration) {
	var mu sync.Mutex
	var wins [2]int
	var slow [4]time.Duration
	var wg sync.WaitGroup
	jobs := make(chan [2]int)
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				way, k := j[0], j[1]
				lv := [2]int{strong, weak}
				if way == 1 {
					lv = [2]int{weak, strong}
				}
				won, s := duel(shape, lv[0], lv[1], uint64(1000*way+k))
				mu.Lock()
				if won == way {
					wins[way]++
				}
				for i := range slow {
					slow[i] = max(slow[i], s[i])
				}
				mu.Unlock()
			}
		}()
	}
	for way := 0; way < 2; way++ {
		for k := 0; k < games; k++ {
			jobs <- [2]int{way, k}
		}
	}
	close(jobs)
	wg.Wait()
	return wins, slow
}

// TestStrength: each level beats the next lower in at least 65 of 100 games each way, and the lowest beats a
// random mover in at least 90 of 100, on the star with two sides. STARJUMPS_GAMES=100 runs the full count; the
// suite plays a few games of the lowest pair only.
func TestStrength(t *testing.T) {
	games, _ := strconv.Atoi(os.Getenv("STARJUMPS_GAMES"))
	shape := Star
	if s := os.Getenv("STARJUMPS_BOARD"); s != "" {
		shape = s
	}
	pairs := [][2]int{{3, 2}, {2, 1}, {1, 0}}
	if games == 0 {
		games, pairs = 3, [][2]int{{1, 0}}
	}
	for _, pr := range pairs {
		start := time.Now()
		wins, slow := match(shape, pr[0], pr[1], games)
		need := games * 65 / 100
		if pr[1] == 0 {
			need = games * 90 / 100
		}
		t.Logf("%s: level %d against %s: wins %d of %d moving first, %d of %d moving second; slowest turn %v (%v)",
			shape, pr[0], name(pr[1]), wins[0], games, wins[1], games, slow[pr[0]], time.Since(start).Round(time.Second))
		if wins[0] < need || wins[1] < need {
			t.Errorf("level %d against %s: %v of %d each way, need %d", pr[0], name(pr[1]), wins, games, need)
		}
	}
}

func name(lv int) string {
	if lv == 0 {
		return "a random mover"
	}
	return fmt.Sprint("level ", lv)
}
