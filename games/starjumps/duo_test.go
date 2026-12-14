package starjumps

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"

	"gamespaper/kit/duo/duotest"
)

// pick: a move from the view's reach, mostly forward so a linked game ends in time.
func pick(v map[string]json.RawMessage, rnd *rand.Rand) string {
	var reach map[string][]int
	_ = json.Unmarshal(v["reach"], &reach)
	var keys []string
	for k := range reach {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	k := keys[rnd.IntN(len(keys))]
	ends := reach[k]
	return `{"move":[` + k + `,` + strconv.Itoa(ends[rnd.IntN(len(ends))]) + `]}`
}

// TestLinked plays linked games of Star jumps to the end with random legal moves, as the room does; the tablet
// checks each view of each seat. The board passes through; other options are refused.
func TestLinked(t *testing.T) {
	for _, board := range []string{"star", "square"} {
		m := duotest.New(t, Def(), `{"mode":"linked","board":"`+board+`"}`)
		m.Hostile()
		m.Reload()
		n := m.Auto(pick, 1, 2*PerSide+5)
		_, p := m.View(0)
		t.Logf("%s: first game %d moves, seat 0 %s", board, n, p.Result)
		m.Again()
		m.Reload()
		m.Auto(pick, 3, 2*PerSide+5)
	}
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Refuse(`{"mode":"linked","board":"ring"}`, `{"mode":"linked","players":[]}`, `{"mode":"linked","finish":"places"}`,
		`{"mode":"linked","level":2}`)
}

// Hostile seats: the wrong turn, a wrong type, a huge text, a move for the other seat, a move off the board, a
// move of the other side's peg, and actions only the game at one tablet has are refused and change nothing.
func TestHostileSeats(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	mover := m.Mover()
	other := 1 - mover
	save := func() string { b, _ := m.G.(interface{ Save() ([]byte, error) }).Save(); return string(b) }
	b, _ := m.View(mover)
	var v map[string]json.RawMessage
	_ = json.Unmarshal(b, &v)
	ok := pick(v, rand.New(rand.NewPCG(1, 1)))
	var pegs []int
	_ = json.Unmarshal(v["pegs"], &pegs)
	foreign := slices.Index(pegs, 1) // a peg of side 1; side 0 moves first
	free := slices.Index(pegs, -1)
	before := save()
	for _, c := range []struct {
		seat int
		act  string
	}{
		{other, ok},
		{mover, `{"move":"1,2"}`},
		{mover, `{"move":[1]}`},
		{mover, `{"move":[1,2,3]}`},
		{mover, `{"move":{"from":1}}`},
		{mover, `{"move":[0,121]}`},
		{mover, `{"move":[-1,3]}`},
		{mover, `{"move":[` + strconv.Itoa(foreign) + `,` + strconv.Itoa(free) + `]}`},
		{mover, `{"move":[` + strings.Repeat("9", 5000) + `,1]}`},
		{mover, `{"say":"` + strings.Repeat("x", 100000) + `"}`},
		{mover, `{"undo":true}`},
		{mover, `{"again":true}`},
		{-1, ok},
		{2, ok},
	} {
		if err := m.G.ActFor(c.seat, json.RawMessage(c.act)); err == nil {
			t.Errorf("seat %d: %.60s was taken", c.seat, c.act)
		}
		m.Check()
	}
	if save() != before {
		t.Fatal("a refused action changed the match")
	}
	m.Play(ok)
	if err := m.G.ActFor(mover, json.RawMessage(ok)); err == nil {
		t.Error("a seat moved twice")
	}
}
