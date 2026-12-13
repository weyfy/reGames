package plakoto

import (
	"encoding/json"
	"math/rand/v2"
	"strings"
	"testing"

	"gamespaper/kit/duo/duotest"
)

// pick is the roll when the view offers it, else a random offered step.
func pick(v map[string]json.RawMessage, rnd *rand.Rand) string {
	if string(v["roll"]) == "true" {
		return `{"roll":true}`
	}
	var moves [][2]int
	_ = json.Unmarshal(v["moves"], &moves)
	m := moves[rnd.IntN(len(moves))]
	b, _ := json.Marshal(map[string]any{"move": m})
	return string(b)
}

// TestLinked: white rolls and moves on the first tablet, the room's views are checked by both, a reload plays
// on, a resign ends the game, the sides swap, then random games to their end. Undo is refused on two devices.
func TestLinked(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	if m.Mover() != 0 {
		t.Fatal("seat 0 plays white and begins")
	}
	m.Play(`{"roll":true}`)
	b, _ := m.View(0)
	var v map[string]json.RawMessage
	_ = json.Unmarshal(b, &v)
	m.Play(pick(v, rand.New(rand.NewPCG(1, 1))))
	m.Hostile()
	for s := 0; s < 2; s++ {
		if err := m.G.ActFor(s, json.RawMessage(`{"undo":true}`)); err == nil {
			t.Fatalf("seat %d may undo", s)
		}
	}
	m.Reload()
	for m.Mover() == 0 {
		b, _ := m.View(0)
		_ = json.Unmarshal(b, &v)
		m.Play(pick(v, rand.New(rand.NewPCG(2, 2))))
	}
	m.Play(`{"roll":true}`, `{"resign":true}`)
	if _, p := m.View(0); p.Result != "win" {
		t.Fatalf("black resigned, white wins: %+v", p)
	}
	m.Again()
	if m.Mover() != 1 {
		t.Fatal("seat 1 plays white in the second game")
	}
	for i := 0; i < 4; i++ {
		n := m.Auto(pick, uint64(i+1), 3000)
		_, p := m.View(0)
		t.Logf("random game %d: %d actions, seat 0 %q", i, n, p.Result)
		m.Again()
	}
	m.Refuse(`{"mode":"linked","side":"w"}`, `{"mode":"linked","level":2}`, `{"mode":"linked","cube":true}`)
}

// Hostile seats: the wrong turn, wrong types, huge texts, a roll twice, a step of the other side, a step off
// the board, a step onto a closed point, and undo: each is refused and changes nothing.
func TestHostileSeats(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Play(`{"roll":true}`)
	mover := m.Mover()
	hostile := []struct {
		seat int
		act  string
	}{
		{1 - mover, `{"roll":true}`},   // not this seat's turn
		{1 - mover, `{"move":[1,2]}`},  // not this seat's turn
		{mover, `{"roll":true}`},       // rolled already
		{mover, `{"move":5}`},          // wrong type
		{mover, `{"move":"24/18"}`},    // wrong type
		{mover, `{"move":[24]}`},       // too short
		{mover, `{"move":[24,23,22]}`}, // too long
		{mover, `{"move":[24.5,20]}`},  // not a whole number
		{mover, `{"move":[1,3]}`},      // the other side's man
		{mover, `{"move":[24,25]}`},    // off the board
		{mover, `{"move":[0,20]}`},     // from off the board
		{mover, `{"move":[24,0]}`},     // bearing off from the start
		{mover, `{"move":[24,1]}`},     // onto the other side's closed first point
		{mover, `{"move":[24,24]}`},    // no move at all
		{mover, `{"move":[` + strings.Repeat("24,", 30000) + `23]}`},
		{mover, `{"say":"` + strings.Repeat("x", 100000) + `"}`},
		{mover, `{"undo":true}`},
		{mover, `{"again":true}`}, // the game is still on
		{2, `{"roll":true}`},
		{-1, `{"roll":true}`},
	}
	before, _ := m.G.(interface{ Save() ([]byte, error) }).Save()
	for _, c := range hostile {
		if err := m.G.ActFor(c.seat, json.RawMessage(c.act)); err == nil {
			t.Errorf("seat %d: %.60s was taken", c.seat, c.act)
		}
		m.Check()
	}
	after, _ := m.G.(interface{ Save() ([]byte, error) }).Save()
	if string(before) != string(after) {
		t.Fatal("a refused action changed the match")
	}
	b, _ := m.View(mover)
	var v map[string]json.RawMessage
	_ = json.Unmarshal(b, &v)
	m.Play(pick(v, rand.New(rand.NewPCG(3, 3)))) // a step the view offers is taken
}
