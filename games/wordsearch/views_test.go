package wordsearch

import (
	"encoding/json"
	"testing"

	"gamespaper/games/numsquare"
)

// TestQmlViews writes tools/qmltest/views_wordsearch.js (NUMSQUARE_WRITE_VIEWS=1), the views its page test draws,
// and fails when the file is not the views of this build. The scenes: "gentle" (8 by 8, German, nothing found),
// "play" (12 by 12, English: four words found, one of them backwards, and a hint), "end" (12 by 12 solved with
// two hints).
func TestQmlViews(t *testing.T) {
	view := func(g *state) string {
		b, err := json.Marshal(g.View())
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	find := func(g *state, i int, back bool) {
		cs := g.places[i].cells(g.size())
		a, b := cs[0], cs[len(cs)-1]
		if back {
			a, b = b, a
		}
		if err := act(g, mark(a, b)); err != nil {
			t.Fatal(err)
		}
	}
	var scenes [][2]string
	scenes = append(scenes, [2]string{"gentle", view(newOf(t, `{"lang":"de","level":1}`, 1))})
	g := newOf(t, `{"lang":"en","level":3}`, 2)
	for i := range 4 {
		find(g, i+1, i == 2)
	}
	if err := act(g, `{"hint":true}`); err != nil {
		t.Fatal(err)
	}
	scenes = append(scenes, [2]string{"play", view(g)})
	find(g, 0, false) // the framed word; a second hint counts only at another word
	_ = act(g, `{"hint":true}`)
	for i := range g.Words {
		if !g.Found[i] {
			find(g, i, i%2 == 1)
		}
	}
	scenes = append(scenes, [2]string{"end", view(g)})
	if err := numsquare.CheckViews("wordsearch", scenes); err != nil {
		t.Fatal(err)
	}
}
