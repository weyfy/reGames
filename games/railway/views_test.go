package railway

import (
	"encoding/json"
	"fmt"
	"testing"

	"gamespaper/games/linegrid"
	"gamespaper/games/numsquare"
)

// TestQmlViews writes tools/qmltest/views_railway.js (NUMSQUARE_WRITE_VIEWS=1), the views its page test draws,
// and fails when the file is not the views of this build. The scenes: "fresh" (the smallest size, Gentle),
// "play" (the largest size, Strong: half the answer's line, crosses on six pieces, one wrong piece of line, then
// Check), "hint" (the same and a hint), "end" (the largest size, Gentle, solved).
func TestQmlViews(t *testing.T) {
	view := func(g *state) string {
		b, err := json.Marshal(g.View())
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	small, large := sizes[0], sizes[len(sizes)-1]
	var scenes [][2]string
	scenes = append(scenes, [2]string{"fresh", view(newOf(t, fmt.Sprintf(`{"size":%d,"level":"easy"}`, small), 1))})

	g := newOf(t, fmt.Sprintf(`{"size":%d,"level":"hard"}`, large), 2)
	var lines, crosses []int
	for e, m := range g.Answer() {
		if g.Given()[e] != linegrid.Open {
			continue
		}
		if m == linegrid.Line {
			lines = append(lines, e)
		} else {
			crosses = append(crosses, e)
		}
	}
	for _, e := range lines[:len(lines)/2] {
		act(t, g, fmt.Sprintf(`{"tap":%d}`, e))
	}
	for _, e := range crosses[:6] {
		act(t, g, fmt.Sprintf(`{"tap":%d}`, e))
		act(t, g, fmt.Sprintf(`{"tap":%d}`, e))
	}
	act(t, g, fmt.Sprintf(`{"tap":%d}`, crosses[len(crosses)-1]))
	act(t, g, `{"check":true}`)
	scenes = append(scenes, [2]string{"play", view(g)})
	act(t, g, `{"hint":true}`)
	scenes = append(scenes, [2]string{"hint", view(g)})

	g = newOf(t, fmt.Sprintf(`{"size":%d,"level":"easy"}`, large), 3)
	for e, m := range g.Answer() {
		if m == linegrid.Line && g.Given()[e] == linegrid.Open {
			act(t, g, fmt.Sprintf(`{"tap":%d}`, e))
		}
	}
	if !g.Solved() {
		t.Fatal("the end scene is not solved")
	}
	scenes = append(scenes, [2]string{"end", view(g)})
	if err := numsquare.CheckViews("railway", scenes); err != nil {
		t.Fatal(err)
	}
}
