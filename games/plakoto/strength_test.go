package plakoto

import (
	"context"
	"os"
	"strconv"
	"sync"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

// playOut plays one game between two levels with random dice. It gives the points for white (+1 or +2 a win,
// -1 or -2 a loss, 0 a draw) and the number of actions.
func playOut(white, black int, seed uint64) (int, int) {
	rnd := kit.Rand(seed, 13)
	g := &game{saved: saved{Mode: "two", Level: 1}, rnd: rnd}
	_ = g.replay()
	for !g.over() {
		if len(g.dice) == 0 {
			if err := g.do([3]int{logRoll, table.Roll(rnd), table.Roll(rnd)}); err != nil {
				panic(err)
			}
			continue
		}
		lv, turn := white, g.turn
		if turn == 1 {
			lv = black
		}
		play := Choose(context.Background(), g.mover(), g.left, lv, rnd)
		for _, s := range play.Steps {
			if err := g.do([3]int{logStep, spot(turn, int(s.From)), spot(turn, int(s.To))}); err != nil {
				panic(err)
			}
		}
	}
	switch g.Won {
	case 0:
		return g.Count, len(g.Log)
	case 1:
		return -g.Count, len(g.Log)
	}
	return 0, len(g.Log)
}

// TestStrength: each level against the next lower one, GAMES games with each side (STRENGTH=1 runs it; GAMES
// defaults to 100). The higher level must win more games and more points than it loses.
func TestStrength(t *testing.T) {
	if os.Getenv("STRENGTH") == "" {
		t.Skip("STRENGTH=1 runs it")
	}
	n := 100
	if s, err := strconv.Atoi(os.Getenv("GAMES")); err == nil && s > 0 {
		n = s
	}
	for hi := 2; hi <= levels; hi++ {
		lo := hi - 1
		var mu sync.Mutex
		win, loss, draw, points, doubles, actions := 0, 0, 0, 0, 0, 0
		var wg sync.WaitGroup
		jobs := make(chan int)
		for range 4 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range jobs {
					var r, k int
					if i%2 == 0 {
						r, k = playOut(hi, lo, uint64(i))
					} else {
						r, k = playOut(lo, hi, uint64(i))
						r = -r
					}
					mu.Lock()
					actions += k
					points += r
					switch {
					case r > 0:
						win++
					case r < 0:
						loss++
					default:
						draw++
					}
					if r == 2 || r == -2 {
						doubles++
					}
					mu.Unlock()
				}
			}()
		}
		for i := range 2 * n {
			jobs <- i
		}
		close(jobs)
		wg.Wait()
		t.Logf("level %d against %d: %d games (%d each way): %d won, %d lost, %d drawn, %.1f %% won, %+d points, %d double games, %d actions a game",
			hi, lo, 2*n, n, win, loss, draw, 100*float64(win)/float64(2*n), points, doubles, actions/(2*n))
		if win <= loss || points <= 0 {
			t.Errorf("level %d does not beat level %d", hi, lo)
		}
	}
}
