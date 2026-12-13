package torchdeck

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"testing"
)

// TestPageView keeps testdata/views.js, the views the page test (testdata/tst_page.qml) draws, equal to what the
// rules make: a new dungeon with the whole torch, then a torch in each of its four sizes with a blade, a flask and a
// card taken, the end, and a room whose card costs 1 mark (a count of 1 meets its noun). After a change of the view:
// GAMES_WRITE_VIEW=1 writes the file again.
//
//	tools/go.sh env GAMES_WRITE_VIEW=1 go test -count=1 -timeout 5m -run TestPageView ./games/torchdeck/
func TestPageView(t *testing.T) {
	var buf bytes.Buffer
	buf.WriteString("// The views of games/torchdeck/pageview_test.go (TestPageView): do not edit; GAMES_WRITE_VIEW=1 writes them again.\n")
	add := func(name string, g *state) {
		raw, err := json.Marshal(g.View())
		if err != nil {
			t.Fatal(err)
		}
		buf.WriteString("var " + name + " = ")
		buf.Write(raw)
		buf.WriteString("\n")
	}
	add("open", fresh(11, []Run{}))
	// A torch of 17, 13, 8 and 3 marks: one in each size of the light. A blade in hand, oil in the flask, the
	// middle card of the room taken.
	for k, torch := range []int{17, 13, 8, 3} {
		g := fresh(20+k, []Run{})
		g.Torch = torch
		for i, c := range g.Deck {
			if suit(c) == Diamonds && g.Blade == noCard {
				g.Blade, g.Edge = c, Value(c)
				g.Deck = append(g.Deck[:i:i], g.Deck[i+1:]...)
				break
			}
		}
		for i, c := range g.Deck {
			if suit(c) == Hearts {
				g.Flask = c
				g.Deck = append(g.Deck[:i:i], g.Deck[i+1:]...)
				break
			}
		}
		g.Gone = append(g.Gone, g.Room[1])
		g.Room[1], g.Prev, g.Faced, g.Turns = noCard, 1, true, 9
		if err := g.check(); err != nil {
			t.Fatal(err)
		}
		add([]string{"torch17", "torch13", "torch8", "torch3"}[k], g)
	}
	e := fresh(5, []Run{})
	for n := 0; e.Over == "" && n < 500; n++ {
		i, w := firstWay(e)
		if err := e.Act(json.RawMessage(fmt.Sprintf(`{"card":%d,"way":%q}`, i, w))); err != nil {
			t.Fatal(err)
		}
	}
	if e.Over == "" {
		t.Fatal("the run did not end")
	}
	add("end", e)
	// A count of one meets its noun (review AT, N5): in dungeon 6 a card of the first room costs 1 mark. "1 marks"
	// coming back changes the views.
	add("oneMark", fresh(6, []Run{}))
	if !regexp.MustCompile(`\b1 mark\b`).Match(buf.Bytes()) {
		t.Error(`no view says "1 mark"`)
	}
	if os.Getenv("GAMES_WRITE_VIEW") == "1" {
		if err := os.WriteFile("testdata/views.js", buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	old, err := os.ReadFile("testdata/views.js")
	if err != nil || !bytes.Equal(old, buf.Bytes()) {
		t.Fatal("testdata/views.js is not what the rules make now; GAMES_WRITE_VIEW=1 writes it again")
	}
}

// firstWay is the first way of the first card left in the room.
func firstWay(g *state) (int, string) {
	for i := range g.Room {
		if w := g.Ways(i); len(w) > 0 {
			return i, w[0]
		}
	}
	return 0, "leave"
}
