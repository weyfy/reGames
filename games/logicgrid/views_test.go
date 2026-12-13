package logicgrid

import (
	"encoding/json"
	"slices"
	"testing"

	"gamespaper/games/numsquare"
)

// TestQmlViews writes tools/qmltest/views_logicgrid.js (NUMSQUARE_WRITE_VIEWS=1), the views its page test draws,
// and fails when the file is not the views of this build. The scenes: "fresh" (3 by 3, Gentle), "medium" (3 by 4,
// Fair), "play" (4 by 4, Strong: the ticks of two key items, one wrong cross, a sentence struck, then Check),
// "hint" (the same and a hint), "end" (4 by 4 solved), "small" (3 by 3 solved).
func TestQmlViews(t *testing.T) {
	view := func(g *state) string {
		b, err := json.Marshal(g.View())
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	var scenes [][2]string
	scenes = append(scenes, [2]string{"fresh", view(mk(t, "easy", 1))})
	scenes = append(scenes, [2]string{"medium", view(mk(t, "medium", 5))})

	g := mk(t, "hard", 2)
	b := g.b
	for i, m := range g.sol {
		x, _ := b.ends(i)
		if m == tick && x.G == 0 && x.I < 2 {
			markAct(t, g, i, tick)
		}
	}
	wrong := slices.IndexFunc(g.Marks, func(m int8) bool { return m == open })
	for g.sol[wrong] != tick || g.Marks[wrong] != open {
		wrong++
	}
	markAct(t, g, wrong, cross)
	act(t, g, `{"use":0}`)
	act(t, g, `{"check":true}`)
	scenes = append(scenes, [2]string{"play", view(g)})
	act(t, g, `{"undo":true}`)
	act(t, g, `{"hint":true}`)
	scenes = append(scenes, [2]string{"hint", view(g)})

	for _, s := range []struct {
		name, level string
		seed        uint64
	}{{"end", "hard", 3}, {"small", "easy", 4}} {
		g = mk(t, s.level, s.seed)
		for i, m := range g.sol {
			if m == tick {
				markAct(t, g, i, tick)
			}
		}
		if !g.Solved() {
			t.Fatal("the end scene is not solved")
		}
		scenes = append(scenes, [2]string{s.name, view(g)})
	}
	if err := numsquare.CheckViews("logicgrid", scenes); err != nil {
		t.Fatal(err)
	}
}
