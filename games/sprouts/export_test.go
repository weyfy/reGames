package sprouts

import (
	"encoding/json"
	"fmt"
	"testing"
)

// TestHand: games of two people played to the end with Hand's lines, drawn through the actions as the page sends
// them, read from the view only. The judge takes each line Hand gives; almost every game ends (Hand tries
// handTries lines of the maker, then gives up). Where the tablet finds no line, the player calls a draw.
func TestHand(t *testing.T) {
	games := 200
	if testing.Short() {
		games = 40
	}
	refused, lines, none, ended, calls := 0, 0, 0, 0, 0
	for n := range games {
		dots := MinDots + n%(MaxDots-MinDots+1)
		g := newState(t, fmt.Sprintf(`{"mode":"two","dots":%d}`, dots))
		for !g.over() {
			var v view
			b, _ := json.Marshal(g.View())
			if err := json.Unmarshal(b, &v); err != nil {
				t.Fatal(err)
			}
			raw := Hand(v.Dots, v.Pts, v.Lines, uint64(n))
			if raw == nil && v.CanCall {
				if err := g.Act(json.RawMessage(`{"draw":true}`)); err != nil {
					t.Fatal(err)
				}
				calls++
				break
			}
			if raw == nil {
				none++
				break
			}
			q, _ := points(raw, MaxRaw)
			if note := draw(t, g, q); note != "" {
				refused++
				t.Errorf("game %d after %d lines: the judge refused Hand's line: %s", n, len(g.Lines), note)
				break
			}
			done(t, g)
			lines++
		}
		if g.over() {
			ended++
		}
		if g.over() {
			var v view
			b, _ := json.Marshal(g.View())
			if err := json.Unmarshal(b, &v); err != nil {
				t.Fatal(err)
			}
			if Hand(v.Dots, v.Pts, v.Lines, 1) != nil {
				t.Errorf("game %d: a line after the end", n)
			}
		}
	}
	t.Logf("%d games, %d ended (%d by a call for a draw), %d lines, %d refused, %d views without a line", games, ended,
		calls, lines, refused, none)
	if none > games/20 {
		t.Errorf("%d of %d games stopped without a line before the end", none, games)
	}
	if Hand(1, nil, nil, 1) != nil || Hand(2, []int{1, 2}, nil, 1) != nil || Hand(2, make([]int, 9), [][]int{{0, 0, 5, 5}}, 1) != nil {
		t.Error("Hand drew on a view that does not rebuild")
	}
}
