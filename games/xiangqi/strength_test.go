package xiangqi

import (
	"context"
	"os"
	"strconv"
	"sync"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/points"
)

// A player: the move for the game g. lv 0 is a random mover.
func pick(g *state, lv int, seed uint64) mv {
	if lv == 0 {
		ms := g.p.moves(nil)
		return ms[kit.Rand(seed, 7).IntN(len(ms))]
	}
	return bestMove(context.Background(), g.p, lv, g.hist, g.check, g.calm, kit.Rand(seed, 1))
}

// duel plays games between level a and level b (0 random), a playing Red in the even games, and returns a's wins,
// b's wins and the draws.
func duel(t *testing.T, a, b, games int) (wa, wb, draws int) {
	var mu sync.Mutex
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := range jobs {
				g := &state{Mode: "two", Level: 1, Human: 1, Plies: []points.Move{}}
				g.reset()
				aSide := red
				if k%2 == 1 {
					aSide = black
				}
				for i := 0; !g.over(); i++ {
					lv := b
					if g.p.turn == aSide {
						lv = a
					}
					m := pick(g, lv, uint64(k*10_000+i))
					if err := g.play(points.Move{int(m.f), int(m.t)}); err != nil {
						t.Errorf("game %d: %v", k, err)
						return
					}
				}
				mu.Lock()
				switch g.win {
				case 0:
					draws++
				case aSide:
					wa++
				default:
					wb++
				}
				mu.Unlock()
			}
		}()
	}
	for k := 0; k < games; k++ {
		jobs <- k
	}
	close(jobs)
	wg.Wait()
	return
}

// games: the count of games of each strength test; the suite plays a small set, GAMES_XIANGQI_STRENGTH=100 the
// full one. The rule holds per 100 games: top level beats the lowest at least 90 times, the lowest beats a random
// mover at least 95 times.
func strengthGames() int {
	if n, err := strconv.Atoi(os.Getenv("GAMES_XIANGQI_STRENGTH")); err == nil && n > 0 {
		return n
	}
	return 10
}

func TestTopBeatsLowest(t *testing.T) {
	n := strengthGames()
	wa, wb, d := duel(t, levels, 1, n)
	t.Logf("level %d against level 1, %d games: %d wins, %d losses, %d draws", levels, n, wa, wb, d)
	if wa*100 < 90*n {
		t.Fatalf("the top level won %d of %d", wa, n)
	}
}

func TestLowestBeatsRandom(t *testing.T) {
	n := strengthGames()
	wa, wb, d := duel(t, 1, 0, n)
	t.Logf("level 1 against a random mover, %d games: %d wins, %d losses, %d draws", n, wa, wb, d)
	if wa*100 < 95*n {
		t.Fatalf("the lowest level won %d of %d", wa, n)
	}
}
