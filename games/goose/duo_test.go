package goose

import (
	"encoding/json"
	"math/rand/v2"
	"strings"
	"testing"

	"gamespaper/kit/duo/duotest"
)

// throwPick: in a linked game the tablet throws; the seat only asks for it.
func throwPick(map[string]json.RawMessage, *rand.Rand) string { return `{"roll":[]}` }

// TestLinked plays linked games of Goose race to the end, as the room does; the tablet checks each view of each
// seat. Options other than the mode are refused.
func TestLinked(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Hostile()
	m.Reload()
	n := m.Auto(throwPick, 1, 5000)
	_, p := m.View(0)
	t.Logf("first game %d throws, seat 0 %s", n, p.Result)
	m.Again()
	m.Reload()
	m.Auto(throwPick, 3, 5000)
	m.Refuse(`{"mode":"linked","dice":"real"}`, `{"mode":"linked","players":[]}`, `{"mode":"linked","finish":"places"}`,
		`{"mode":"here"}`)
}

// Hostile seats: the wrong turn, typed dice while the tablet throws, wrong types, huge numbers and texts, undo
// and actions only the game at one tablet has are refused and change nothing.
func TestHostileSeats(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	mover := m.Mover()
	other := 1 - mover
	save := func() string { b, _ := m.G.(interface{ Save() ([]byte, error) }).Save(); return string(b) }
	ok := `{"roll":[]}`
	before := save()
	for _, c := range []struct {
		seat int
		act  string
	}{
		{other, ok},
		{mover, `{"roll":[6,3]}`},
		{mover, `{"roll":[0,0]}`},
		{mover, `{"roll":"6,3"}`},
		{mover, `{"roll":[` + strings.Repeat("9", 5000) + `]}`},
		{mover, `{"roll":{}}`},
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
	if m.Mover() == mover {
		return // the goose thrown waits and the other one too: the same seat may throw again by the all-wait rule
	}
	if err := m.G.ActFor(mover, json.RawMessage(ok)); err == nil {
		t.Error("a seat threw twice")
	}
}
