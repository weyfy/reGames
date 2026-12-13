package draughts

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/latetest"
)

// Review AC, L-2: on review Z's board (crowded_test.go) one node costs tens of milliseconds, and before the
// deadline the hint took 9.5 s on a desktop with no bound at all. Now the hint and the tablet's turn at every
// level end at turnLimit, a little over at most (the node that runs when the time ends), and give a legal move:
// when the time ends in the first depth, the best of the moves scored so far, or the first move. Alone on this
// machine the slowest search ended a few milliseconds after turnLimit (2026-12-12). How late a search may end is
// bounded by a reference loop beside it, under the same load (kit/latetest): its step is the move list of the same
// board, the bulk of one node, and the search reads the clock at every node. A search 3 s past turnLimit fails on
// a busy machine as on an idle one.
func TestDeadlineCrowded(t *testing.T) {
	var rows []string
	for _, c := range crowded {
		if c.name == "turkish review Z" {
			rows = c.rows
		}
	}
	for _, turn := range []int8{1, 2} {
		p := rowsPos(t, vTurkish, rows)
		p.turn = turn
		ms := p.moves()
		legal := " " + eKeys(&p, ms) + " "
		step := func() { q := p; q.moves() }
		for _, lv := range []int{0, 1, 2, 3, 4} {
			what := map[bool]string{true: "the hint", false: "level " + string(rune('0'+lv))}[lv == 0]
			var m move
			var n int
			latetest.Check(t, fmt.Sprintf("side %d, %s", turn, what), turnLimit, step, func() {
				m, n = search(context.Background(), p, lv, kit.Rand(3, 7))
			})
			t.Logf("side %d, %s: %d nodes, %d moves", turn, what, n, len(ms))
			if k := eKeys(&p, []move{m}); m.path == nil || !strings.Contains(legal, " "+k+" ") {
				t.Errorf("side %d, %s: not a legal move: %s", turn, what, k)
			}
		}
	}
}

// Review AH, low 2: the time ends in the first depth (the player left, or a slow core). The search plays no
// position on: it gives a legal move at once, long before turnLimit. On a desktop the first depth of review Z's
// board ends before turnLimit, so only a time limit that has ended already, or ends in a millisecond, reaches this.
// A time limit that has ended already lets the search score one position, the first move's, and no more: counted
// in positions, the same on a busy machine as on an idle one. The clock guards against a hang (5 s); alone on
// this machine all these searches together took about 1 s (2026-12-12).
func TestDeadlineFirstDepth(t *testing.T) {
	const atOnce = 5 * time.Second
	for _, c := range crowded {
		for _, turn := range []int8{1, 2} {
			p := rowsPos(t, c.v, c.rows)
			p.turn = turn
			ms := p.moves()
			if len(ms) < 2 {
				continue
			}
			legal := " " + eKeys(&p, ms) + " "
			for _, d := range []time.Duration{0, time.Millisecond} {
				for _, lv := range []int{0, 3, 4} { // the levels that never play a random move
					ctx, cancel := context.WithTimeout(context.Background(), d)
					start := time.Now()
					m, n := search(ctx, p, lv, kit.Rand(3, 7))
					took := time.Since(start)
					cancel()
					if d == 0 && n > 1 {
						t.Errorf("%s, side %d, level %d, a time limit ended already: %d positions searched, at most 1", c.name, turn, lv, n)
					}
					if took > d+atOnce {
						t.Errorf("%s, side %d, level %d, time limit %v: %v, at most %v", c.name, turn, lv, d,
							took.Round(time.Millisecond), d+atOnce)
					}
					if k := eKeys(&p, []move{m}); m.path == nil || !strings.Contains(legal, " "+k+" ") {
						t.Errorf("%s, side %d, level %d, time limit %v: not a legal move: %s", c.name, turn, lv, d, k)
					}
				}
			}
		}
	}
}
