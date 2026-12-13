package tafl

import (
	"context"
	"os"
	"strconv"
	"sync"
	"testing"

	"gamespaper/kit"
)

// selfPlay plays one game of the given level against itself from the start of a board; the first two moves of
// each side are random, so the games differ. It returns the winner (0 a draw) and the moves played.
func selfPlay(size, lv int, seed uint64) (int8, int) {
	g := &state{Mode: "two", Level: 1, Human: 1, Size: size}
	g.reset()
	rnd := kit.Rand(seed, 7)
	for !g.over() {
		var m mv
		if len(g.Plies) < 4 {
			ms := g.p.moves(nil)
			m = ms[rnd.IntN(len(ms))]
		} else {
			m = bestMove(context.Background(), g.p, lv, g.seen, rnd)
		}
		g.play([2]int{int(m.f), int(m.t)})
	}
	return g.win, len(g.Plies)
}

// TestBalance: the top level against itself, GAMES_TAFL_BALANCE games on each board (the report's numbers came from
// 400). Each side must win at most 65 of 100. Off unless the count is set: it takes long.
func TestBalance(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("GAMES_TAFL_BALANCE"))
	if n == 0 {
		t.Skip("set GAMES_TAFL_BALANCE to a count of games")
	}
	sizes := []int{7, 9}
	// GAMES_TAFL_ARMED9=1: the large board with the king helping to take, the rule before the balance runs.
	if os.Getenv("GAMES_TAFL_ARMED9") == "1" {
		defer func(a bool) { boards[9].armed = a }(boards[9].armed)
		boards[9].armed = true
		sizes = []int{9}
	}
	for _, size := range sizes {
		var mu sync.Mutex
		res := [3]int{}
		plies := 0
		var wg sync.WaitGroup
		jobs := make(chan int)
		for w := 0; w < 4; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for k := range jobs {
					win, np := selfPlay(size, levels, uint64(k))
					mu.Lock()
					res[win]++
					plies += np
					mu.Unlock()
				}
			}()
		}
		for k := 0; k < n; k++ {
			jobs <- k
		}
		close(jobs)
		wg.Wait()
		t.Logf("board %d, %d games of level %d against itself: attackers %d, defenders %d, draws %d; %d moves a game",
			size, n, levels, res[1], res[2], res[0], plies/n)
		for s := 1; s <= 2; s++ {
			if res[s]*100 > 65*n {
				t.Errorf("board %d: side %d wins %d of %d", size, s, res[s], n)
			}
		}
	}
}
