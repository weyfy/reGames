package ghost

import (
	"encoding/json"
	"testing"

	"gamespaper/games/numsquare"
)

// TestQmlViews writes tools/qmltest/views_ghost.js (NUMSQUARE_WRITE_VIEWS=1), the views its page test draws, and
// fails when the file is not the views of this build. The scenes: "fresh" (against the tablet, English, the row
// empty), "play" (the row TAB, you at turn, after rounds lost: you G, the tablet G and H), "doubted" (the tablet
// doubted your row TABQ: you must show a word), "waiting" (you doubted the tablet's row: it must show a word),
// "two" (two people, German, the row HAN), "end" (you win: the tablet completed a word for its fifth letter),
// "loss" (the tablet wins: you completed a word).
func TestQmlViews(t *testing.T) {
	view := func(g *state) string {
		b, err := json.Marshal(g.View())
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	act := func(g *state, side int, a string) {
		if err := g.act(side, json.RawMessage(a)); err != nil {
			t.Fatalf("%s: %v", a, err)
		}
	}
	letters := func(g *state, row string) {
		for _, c := range row {
			act(g, g.turn(), `{"letter":"`+string(c)+`"}`)
		}
	}
	var scenes [][2]string
	g := newOf(t, `{"mode":"tablet","lang":"en","level":2}`, 1)
	scenes = append(scenes, [2]string{"fresh", view(g)})
	act(g, 0, `{"none":true}`) // you lose round 1 and begin round 2
	letters(g, "ca")
	act(g, 0, `{"letter":"t"}`)
	act(g, 1, `{"letter":"s"}`) // the tablet completes CATS: it loses round 2 and begins round 3
	letters(g, "taq")
	act(g, 0, `{"doubt":true}`)
	act(g, 1, `{"none":true}`) // the tablet had no word: it loses round 3 and begins round 4
	letters(g, "tab")
	scenes = append(scenes, [2]string{"play", view(g)})
	letters(g, "q")
	act(g, 1, `{"doubt":true}`)
	scenes = append(scenes, [2]string{"doubted", view(g)})
	act(g, 0, `{"none":true}`)
	letters(g, "ta")
	act(g, 0, `{"doubt":true}`)
	scenes = append(scenes, [2]string{"waiting", view(g)})

	h := newOf(t, `{"mode":"two","lang":"de"}`, 2)
	act(h, 0, `{"none":true}`)
	letters(h, "han")
	scenes = append(scenes, [2]string{"two", view(h)})

	g = newOf(t, `{"mode":"tablet","lang":"en","level":1}`, 3)
	for !g.over() {
		if g.turn() == 0 {
			letters(g, "t")
			continue
		}
		if g.Marks[1] < 4 {
			act(g, 1, `{"none":true}`)
			continue
		}
		g.Row, g.First = "dog", 0
		act(g, 1, `{"letter":"s"}`) // the tablet completes DOGS: its fifth letter
	}
	scenes = append(scenes, [2]string{"end", view(g)})
	g = newOf(t, `{"mode":"tablet","lang":"en","level":3}`, 4)
	for !g.over() {
		if g.turn() == 1 {
			act(g, 1, `{"none":true}`)
			continue
		}
		g.Row, g.First = "cat", 1
		act(g, 0, `{"letter":"s"}`)
	}
	scenes = append(scenes, [2]string{"loss", view(g)})
	if err := numsquare.CheckViews("ghost", scenes); err != nil {
		t.Fatal(err)
	}
}
