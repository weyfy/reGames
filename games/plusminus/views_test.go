package plusminus

import (
	"encoding/json"
	"testing"

	"gamespaper/games/numsquare"
)

// TestQmlViews writes tools/qmltest/views_plusminus.js (NUMSQUARE_WRITE_VIEWS=1), the views its page test draws,
// and fails when the file is not the views of this build. The scenes: "fresh" (6 by 5, Gentle), "play" (8 by 7,
// Strong: half the magnets, crosses on three empty pieces, a wrong magnet on the last empty one, then Check),
// "hint" (the same and a hint), "end" (8 by 7 solved).
func TestQmlViews(t *testing.T) {
	view := func(g *state) string {
		b, err := json.Marshal(g.View())
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	var scenes [][2]string
	scenes = append(scenes, [2]string{"fresh", view(newOf(t, `{"size":6,"level":"easy"}`, 1))})

	g := newOf(t, `{"size":8,"level":"hard"}`, 2)
	var magnets, empties []int
	for p, m := range g.sol {
		if m == empty {
			empties = append(empties, p)
		} else {
			magnets = append(magnets, p)
		}
	}
	for _, p := range magnets[:len(magnets)/2] {
		mark(t, g, p, g.sol[p])
	}
	for _, p := range empties[:3] {
		mark(t, g, p, empty)
	}
	mark(t, g, empties[len(empties)-1], pm)
	act(t, g, `{"check":true}`)
	scenes = append(scenes, [2]string{"play", view(g)})
	act(t, g, `{"hint":true}`)
	scenes = append(scenes, [2]string{"hint", view(g)})

	g = newOf(t, `{"size":8,"level":"easy"}`, 3)
	for p, m := range g.sol {
		if m != empty {
			mark(t, g, p, m)
		}
	}
	if !g.Solved() {
		t.Fatal("the end scene is not solved")
	}
	scenes = append(scenes, [2]string{"end", view(g)})
	if err := numsquare.CheckViews("plusminus", scenes); err != nil {
		t.Fatal(err)
	}
}
