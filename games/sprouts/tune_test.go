package sprouts

import (
	"context"
	"math/rand/v2"
	"os"
	"strconv"
	"testing"
	"time"
)

// duel: a game of n dots between level a (it starts) and level b; 0 when a draws the last line, 1 when b does,
// -1 when the side to move finds no line, its last tries included (a draw).
func duel(n, a, b int, seed uint64) int {
	p := start(n)
	r := rand.New(rand.NewPCG(seed, uint64(n)))
	lv := [2]int{a, b}
	for k := 0; ; k++ {
		st, ds := p.status()
		if st == Done {
			return (k + 1) % 2
		}
		// As on the tablet: at no room its last tries (player.go, rescue); a draw when they find nothing.
		l, ok := move(context.Background(), p, st, ds, lv[k%2], r, time.Now())
		if !ok {
			return -1
		}
		p.add(l)
	}
}

// TestTune plays each pair of levels on 2 to 5 dots, each level starting half the games, and gives the shares
// (SPROUTS_TUNE=games a pair).
func TestTune(t *testing.T) {
	games, _ := strconv.Atoi(os.Getenv("SPROUTS_TUNE"))
	if games == 0 {
		t.Skip("tuning runs only when asked")
	}
	for _, pair := range [][2]int{{1, 2}, {2, 3}, {1, 3}} {
		won, draws := [2]int{}, 0
		byDots := map[int][2]int{}
		for g := range games {
			n := 2 + g/2%4
			first := g % 2 // which level of the pair starts
			lv := [2]int{pair[first], pair[1-first]}
			w := duel(n, lv[0], lv[1], uint64(g))
			if w < 0 {
				draws++
				continue
			}
			who := w ^ first // 0: the pair's first level won
			won[who]++
			x := byDots[n]
			x[who]++
			byDots[n] = x
		}
		t.Logf("level %d against level %d: %d to %d, %d drawn; by dots (wins of each) %v", pair[0], pair[1],
			won[0], won[1], draws, byDots)
	}
}

// TestTimes plays games of each level against itself on 2 to 5 dots and gives the mean and the slowest answer
// (SPROUTS_TIMES=games a level and size); the times go in the design notes, for this machine and the arm64 emulator.
func TestTimes(t *testing.T) {
	games, _ := strconv.Atoi(os.Getenv("SPROUTS_TIMES"))
	if games == 0 {
		t.Skip("timing runs only when asked")
	}
	var slowest time.Duration
	for n := 2; n <= MaxDots; n++ {
		for lv := 1; lv <= Levels; lv++ {
			var sum, worst time.Duration
			lines := 0
			for g := range games {
				p := start(n)
				r := rand.New(rand.NewPCG(uint64(g), uint64(10*n+lv)))
				for {
					st, ds := p.status()
					if st == Done || st == NoRoom {
						break
					}
					t0 := time.Now()
					l, ok := play(context.Background(), p, ds, lv, r)
					d := time.Since(t0)
					if !ok {
						t.Fatalf("%d dots, level %d: no line in an open position", n, lv)
					}
					sum += d
					worst = max(worst, d)
					lines++
					p.add(l)
				}
			}
			slowest = max(slowest, worst)
			t.Logf("%d dots, level %d: %d lines, mean %v, slowest %v", n, lv, lines,
				(sum / time.Duration(lines)).Round(time.Millisecond/10), worst.Round(time.Millisecond/10))
		}
	}
	t.Logf("slowest answer of all: %v", slowest)
}

// TestLoadTime: on two tablets each piece of a line that comes from the room costs a full load of the save (the
// duel kit's check of the view): the time of one load of a whole game of MaxDots dots (SPROUTS_TIMES=games).
func TestLoadTime(t *testing.T) {
	games, _ := strconv.Atoi(os.Getenv("SPROUTS_TIMES"))
	if games == 0 {
		t.Skip("timing runs only when asked")
	}
	var sum, worst time.Duration
	loads := 0
	for g := range games {
		s := &state{Mode: "two", Level: 1, Human: 1, Dots: MaxDots, Lines: []kept{}, Draft: []int{}}
		p := start(MaxDots)
		r := rand.New(rand.NewPCG(uint64(g), 99))
		for {
			st, ds := p.status()
			if st == Done || st == NoRoom {
				break
			}
			l, ok := play(context.Background(), p, ds, 1, r)
			if !ok {
				break
			}
			p.add(l)
			s.Lines = append(s.Lines, kept{P: flat(l.P), K: l.K, T: st == Tight})
		}
		raw, err := s.Save()
		if err != nil {
			t.Fatal(err)
		}
		t0 := time.Now()
		if _, err := load(raw); err != nil {
			t.Fatalf("game %d: %v", g, err)
		}
		d := time.Since(t0)
		sum += d
		worst = max(worst, d)
		loads++
	}
	t.Logf("load of a whole game of %d dots: mean %v, slowest %v (%d games)", MaxDots,
		(sum / time.Duration(loads)).Round(time.Millisecond/10), worst.Round(time.Millisecond/10), loads)
}
