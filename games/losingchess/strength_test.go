package losingchess

import (
	"context"
	"os"
	"strconv"
	"sync"
	"testing"

	"gamespaper/kit"
)

// playOut plays one game between two levels from the start: two random moves first, so that the games differ,
// then each level's search. It gives the result for white: 1 win, 0 draw, -1 loss, and the plies.
func playOut(white, black int, seed uint64) (int, int) {
	rnd := kit.Rand(seed, 11)
	g := &game{saved: saved{Mode: "two", Level: 1}, rnd: rnd}
	_ = g.replay()
	for i := 0; g.Result == "" && i < maxPlies; i++ {
		p := *g.cur()
		var m move
		if i < 2 {
			ms := p.legal()
			m = ms[rnd.IntN(len(ms))]
		} else {
			lv := white
			if !p.white {
				lv = black
			}
			m, _ = search(context.Background(), p, lv, rnd)
		}
		if err := g.push(m.uci()); err != nil {
			panic(err)
		}
	}
	switch g.Result {
	case "1-0":
		return 1, len(g.Moves)
	case "0-1":
		return -1, len(g.Moves)
	}
	return 0, len(g.Moves)
}

// TestStrength: each level against the next lower one, GAMES games with each colour (STRENGTH=1 runs it;
// GAMES defaults to 100). The higher level must score more than half of the points.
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
		win, draw, loss, plies := 0, 0, 0, 0
		var wg sync.WaitGroup
		jobs := make(chan int)
		for range 4 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range jobs {
					var r, n int
					if i%2 == 0 {
						r, n = playOut(hi, lo, uint64(i))
					} else {
						r, n = playOut(lo, hi, uint64(i))
						r = -r
					}
					mu.Lock()
					plies += n
					switch r {
					case 1:
						win++
					case 0:
						draw++
					default:
						loss++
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
		score := float64(win) + float64(draw)/2
		t.Logf("level %d against %d: %d games (%d each way): %d won, %d drawn, %d lost, %.1f %%, %d plies a game",
			hi, lo, 2*n, n, win, draw, loss, 100*score/float64(2*n), plies/(2*n))
		if score <= float64(n) {
			t.Errorf("level %d does not beat level %d", hi, lo)
		}
	}
}

// Level 1 is for a child. A beginner who knows only the aim, and gives a piece away whenever a move does that
// (else any move), wins more than half of 200 games against it; level 1 in turn still wins more than half
// against a player who moves at random.
func TestLevelOneForAChild(t *testing.T) {
	rnd := kit.Rand(77, 3)
	random := func(p pos) move { ms := p.legal(); return ms[rnd.IntN(len(ms))] }
	giver := func(p pos) move {
		ms := p.legal()
		var give []move
		for _, m := range ms {
			if q := p.play(m); q.mustTake() {
				give = append(give, m)
			}
		}
		if len(give) > 0 {
			return give[rnd.IntN(len(give))]
		}
		return ms[rnd.IntN(len(ms))]
	}
	one := func(p pos) move { m, _ := search(context.Background(), p, 1, rnd); return m }
	play := func(white, black func(pos) move) string {
		g := &game{saved: saved{Mode: "two", Level: 1}, rnd: rnd}
		_ = g.replay()
		for g.Result == "" {
			p := *g.cur()
			f := white
			if !p.white {
				f = black
			}
			if err := g.push(f(p).uci()); err != nil {
				t.Fatal(err)
			}
		}
		return g.Result
	}
	score := func(other func(pos) move) (won, lost int) { // level 1's games, each colour in turn
		for i := range 200 {
			r, w := play(one, other), "1-0"
			if i%2 == 1 {
				r, w = play(other, one), "0-1"
			}
			switch {
			case r == w:
				won++
			case r != "1/2-1/2":
				lost++
			}
		}
		return
	}
	won, lost := score(giver)
	t.Logf("level 1 against the beginner who gives pieces away: %d won, %d lost of 200", won, lost)
	if lost <= 100 {
		t.Errorf("the beginner wins %d of 200 against level 1, want more than half", lost)
	}
	won, lost = score(random)
	t.Logf("level 1 against random moves: %d won, %d lost of 200", won, lost)
	if won <= 100 {
		t.Errorf("level 1 wins %d of 200 against random moves, want more than half", won)
	}
}
