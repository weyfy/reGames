package wordchain

import (
	"encoding/json"
	"testing"

	"gamespaper/games/numsquare"
)

// TestQmlViews writes tools/qmltest/views_wordchain.js (NUMSQUARE_WRITE_VIEWS=1), the views its page test draws,
// and fails when the file is not the views of this build. Both sides play the everyday words of Fair (Gentle
// gives up early at random). The
// scenes: "play" (against the tablet, English, 15 words: the list pages), "round" (the round after one the tablet
// lost), "two" (two people, German), "end" (you win), "loss" (the tablet wins).
func TestQmlViews(t *testing.T) {
	view := func(g *state) string {
		b, err := json.Marshal(g.View())
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	step := func(g *state) {
		w, _ := g.lists().move(2, g.need(), g.used(), g.rnd(len(g.Chain)))
		a := `{"none":true}`
		if w != "" {
			a = `{"word":"` + w + `"}`
		}
		if err := g.act(g.turn(), json.RawMessage(a)); err != nil {
			t.Fatal(err)
		}
	}
	none := func(g *state, side int) {
		for g.turn() != side {
			step(g)
		}
		if err := g.act(side, json.RawMessage(`{"none":true}`)); err != nil {
			t.Fatal(err)
		}
	}
	var scenes [][2]string
	g := newOf(t, `{"mode":"tablet","lang":"en","level":2}`, 1)
	for len(g.Chain) < 15 || g.turn() != 0 {
		step(g)
	}
	scenes = append(scenes, [2]string{"play", view(g)})
	none(g, 1)
	step(g)
	step(g)
	for g.turn() != 0 {
		step(g)
	}
	scenes = append(scenes, [2]string{"round", view(g)})

	g = newOf(t, `{"mode":"two","lang":"de"}`, 2)
	for len(g.Chain) < 5 || g.turn() != 1 {
		step(g)
	}
	scenes = append(scenes, [2]string{"two", view(g)})

	g = newOf(t, `{"mode":"tablet","lang":"en","level":1}`, 3)
	for !g.over() {
		none(g, 1) // the tablet gives up each round
	}
	scenes = append(scenes, [2]string{"end", view(g)})
	g = newOf(t, `{"mode":"tablet","lang":"en","level":3}`, 4)
	none(g, 0)
	none(g, 1)
	for !g.over() {
		none(g, 0)
	}
	scenes = append(scenes, [2]string{"loss", view(g)})
	if err := numsquare.CheckViews("wordchain", scenes); err != nil {
		t.Fatal(err)
	}
}
