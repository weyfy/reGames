package shade

import (
	"encoding/json"
	"fmt"
	"testing"

	"gamespaper/games/numsquare"
)

// TestQmlViews writes tools/qmltest/views_shade.js (NUMSQUARE_WRITE_VIEWS=1), the views its page test draws,
// and fails when the file is not the views of this build. The scenes: "fresh" (5 by 5, Gentle), "play" (8 by 8,
// Strong: half the black cells, rings on four white cells, one wrong black cell, then Check), "hint" (the same
// and a hint), "end" (8 by 8 solved).
func TestQmlViews(t *testing.T) {
	view := func(g *state) string {
		b, err := json.Marshal(g.View())
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	mark := func(g *state, i int, m int8) { act(t, g, fmt.Sprintf(`{"mark":{"I":%d,"M":%d}}`, i, m)) }
	var scenes [][2]string
	scenes = append(scenes, [2]string{"fresh", view(newOf(t, `{"size":5,"level":"easy"}`, 1))})

	g := newOf(t, `{"size":8,"level":"hard"}`, 2)
	var blacks, whites []int
	for i, s := range g.sol {
		if s == black {
			blacks = append(blacks, i)
		} else {
			whites = append(whites, i)
		}
	}
	for _, i := range blacks[:len(blacks)/2] {
		mark(g, i, black)
	}
	for _, i := range whites[:4] {
		mark(g, i, white)
	}
	mark(g, whites[len(whites)-1], black)
	act(t, g, `{"check":true}`)
	scenes = append(scenes, [2]string{"play", view(g)})
	act(t, g, `{"hint":true}`)
	scenes = append(scenes, [2]string{"hint", view(g)})

	g = newOf(t, `{"size":8,"level":"easy"}`, 3)
	for i, s := range g.sol {
		if s == black {
			mark(g, i, black)
		}
	}
	if !g.Solved() {
		t.Fatal("the end scene is not solved")
	}
	scenes = append(scenes, [2]string{"end", view(g)})
	if err := numsquare.CheckViews("shade", scenes); err != nil {
		t.Fatal(err)
	}
}
