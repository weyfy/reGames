package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"sort"
	"testing"
	"time"
)

// Two helpers play Sea battle through a real room on the loopback address for about 60 s, with the real
// numbers (the room's 90 s hold, the link's pacing): no test hook. Each player shoots 300 to 1200 ms after
// its turn shows. It measures how long after a shot leaves one tablet the other screen shows its turn.
// It runs only with GP_LIVELY=1 (60 s):
//
//	tools/go.sh sh -c 'GP_LIVELY=1 go test -count=1 -timeout 10m -run TestLivelyTwoHelpers -v ./helper'
func TestLivelyTwoHelpers(t *testing.T) {
	if os.Getenv("GP_LIVELY") == "" {
		t.Skip("set GP_LIVELY=1: runs 60 s")
	}
	addr := startRoom(t)
	a, b := newTablet(t, addr), newTablet(t, addr)
	code := hostOn(a)
	b.s.handle(inNew, `{"game":"seabattle","opts":{"link":"join","code":"`+code+`"}}`)
	b.wait("the table", func(v seaView) bool { return v.Link.State == "play" && v.Phase == "place" })
	tbs := []*tablet{a, b}
	for _, tb := range tbs {
		tb.act(`{"random":true}`)
		tb.act(`{"ready":true}`)
	}
	for _, tb := range tbs {
		tb.wait("play", func(v seaView) bool { return v.Phase == "play" })
	}
	rnd := rand.New(rand.NewPCG(3, 4))
	cells := [][]int{rnd.Perm(100), rnd.Perm(100)}
	next := []int{0, 0}
	var late, own []time.Duration // own: until the room has the shot (the shooter's screen no longer waits)
	last, taken := -1, time.Now() // who shot last, and when the shot left the tablet
	start := time.Now()
	for time.Since(start) < 60*time.Second {
		turn := -1
		deadline := time.Now().Add(40 * time.Second)
		for turn < 0 && time.Now().Before(deadline) {
			for i, tb := range tbs {
				v := tb.view()
				if v.Phase == "over" {
					turn = 2
					break
				}
				if v.MyTurn && !v.Link.Pending && v.Link.State == "play" {
					turn = i
				}
			}
			if turn < 0 {
				time.Sleep(2 * time.Millisecond)
			}
		}
		if turn < 0 {
			t.Fatalf("nobody's turn for 40 s: %+v %+v", a.view(), b.view())
		}
		if turn == 2 {
			t.Logf("the game ended after %v", time.Since(start).Round(time.Second))
			break
		}
		if last >= 0 && last != turn {
			late = append(late, time.Since(taken))
		}
		time.Sleep(time.Duration(300+rnd.IntN(901)) * time.Millisecond)
		taken = time.Now() // the shot leaves the tablet; the other screen shows it when its turn shows
		tbs[turn].s.handle(inAct, `{"game":"seabattle","act":`+fmt.Sprintf(`{"shot":%d}`, cells[turn][next[turn]])+`}`)
		next[turn]++
		last = turn
		for end := time.Now().Add(40 * time.Second); tbs[turn].view().Link.Pending && time.Now().Before(end); {
			time.Sleep(time.Millisecond)
		}
		own = append(own, time.Since(taken))
	}
	if len(late) == 0 {
		t.Fatal("no turn changed hands")
	}
	sorted := append([]time.Duration(nil), late...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	n := len(sorted)
	t.Logf("%d shots in %v; the other's shot showed after: middle %v, 90th %v, worst %v",
		next[0]+next[1], time.Since(start).Round(time.Second), sorted[n/2].Round(time.Millisecond),
		sorted[n*9/10].Round(time.Millisecond), sorted[n-1].Round(time.Millisecond))
	t.Logf("in order (ms): %v", ms(late))
	// The other screen waits for the room to have the shot, then for its held request to wake. A machine that
	// is busy makes both slow; a screen that waits for the next look or the pacing is slow on its own. So the
	// bound is 1.5 s beyond twice the slowest trip of a shot to the room, measured in the same run.
	slowestOwn := slices.Max(own)
	if bound := 1500*time.Millisecond + 2*slowestOwn; sorted[n-1] > bound {
		t.Errorf("a shot showed %v late on the other screen (bound %v; the slowest shot reached the room after %v)",
			sorted[n-1], bound, slowestOwn)
	}
}

func ms(ds []time.Duration) []int64 {
	out := make([]int64, len(ds))
	for i, d := range ds {
		out[i] = d.Milliseconds()
	}
	return out
}
