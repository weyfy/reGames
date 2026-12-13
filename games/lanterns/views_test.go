package lanterns

import (
	"encoding/json"
	"testing"

	"gamespaper/games/numsquare"
)

// TestQmlViews writes tools/qmltest/views_lanterns.js (NUMSQUARE_WRITE_VIEWS=1), the views its page test draws,
// and fails when the file is not the views of this build. The scenes: "fresh" (6 by 6, Gentle), "play" (9 by 9,
// Strong: half the lanterns, dots on four cells, one wrong lantern, then Check), "hint" (the same and a hint),
// "end" (9 by 9 solved).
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

	g := newOf(t, `{"size":9,"level":"hard"}`, 2)
	var lamps, dots []int
	for _, i := range g.b.whites {
		if g.sol[i] == lamp {
			lamps = append(lamps, i)
		} else {
			dots = append(dots, i)
		}
	}
	for _, i := range lamps[:len(lamps)/2] {
		mark(t, g, i, lamp)
	}
	for _, i := range dots[:4] {
		mark(t, g, i, dot)
	}
	mark(t, g, dots[len(dots)-1], lamp)
	act(t, g, `{"check":true}`)
	scenes = append(scenes, [2]string{"play", view(g)})
	act(t, g, `{"hint":true}`)
	scenes = append(scenes, [2]string{"hint", view(g)})

	g = newOf(t, `{"size":9,"level":"easy"}`, 3)
	for _, i := range g.b.whites {
		if g.sol[i] == lamp {
			mark(t, g, i, lamp)
		}
	}
	if !g.Solved() {
		t.Fatal("the end scene is not solved")
	}
	scenes = append(scenes, [2]string{"end", view(g)})
	if err := numsquare.CheckViews("lanterns", scenes); err != nil {
		t.Fatal(err)
	}
}
