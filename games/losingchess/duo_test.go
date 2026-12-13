package losingchess

import (
	"encoding/json"
	"math/rand/v2"
	"sort"
	"strings"
	"testing"

	"gamespaper/kit/duo/duotest"
)

// pick is a random legal move from the view; a promotion takes a random piece, the king too.
func pick(v map[string]json.RawMessage, rnd *rand.Rand) string {
	var legal map[string][]string
	_ = json.Unmarshal(v["legal"], &legal)
	var from []string
	for f := range legal {
		from = append(from, f)
	}
	sort.Strings(from)
	f := from[rnd.IntN(len(from))]
	u := f + legal[f][rnd.IntN(len(legal[f]))]
	var promo []string
	_ = json.Unmarshal(v["promo"], &promo)
	for _, p := range promo {
		if p == u {
			u += string("qrbnk"[rnd.IntN(5)])
		}
	}
	return `{"move":"` + u + `"}`
}

// TestLinked: a short game to its end by the rules, a resign, then random games to their end; the tablet checks
// each view of each seat. Draw offers and undo are refused on two devices.
func TestLinked(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Play(`{"move":"e2e3"}`, `{"move":"b7b5"}`, `{"move":"f1b5"}`)
	m.Hostile()
	for s := 0; s < 2; s++ {
		for _, a := range []string{`{"draw":true}`, `{"undo":true}`} {
			if err := m.G.ActFor(s, json.RawMessage(a)); err == nil {
				t.Fatalf("seat %d may %s", s, a)
			}
		}
	}
	m.Reload()
	m.Play(`{"move":"c8a6"}`, `{"move":"b5a6"}`, `{"resign":true}`)
	if _, p := m.View(0); p.Result != "win" {
		t.Fatalf("black resigned, white wins: %+v", p)
	}
	m.Again()
	if m.Mover() != 1 {
		t.Fatal("seat 1 plays white in the second game")
	}
	for i := 0; i < 4; i++ {
		n := m.Auto(pick, uint64(i+1), 1300)
		_, p := m.View(0)
		t.Logf("random game %d: %d moves, seat 0 %q", i, n, p.Result)
		m.Again()
	}
	m.Refuse(`{"mode":"linked","side":"w"}`, `{"mode":"linked","level":2}`, `{"mode":"linked","clock":5}`)
}

// Hostile seats: the wrong turn, a wrong type, a huge text, a move for the other seat, a move off the board, a
// move of a taken piece, and the actions only one tablet has: each is refused and changes nothing.
func TestHostileSeats(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Play(`{"move":"e2e4"}`, `{"move":"d7d5"}`, `{"move":"e4d5"}`) // black's pawn on d5 is taken
	mover := m.Mover()
	hostile := []struct {
		seat int
		act  string
	}{
		{1 - mover, `{"move":"e7e6"}`},                              // not this seat's turn
		{mover, `{"move":5}`},                                       // wrong type
		{mover, `{"move":["e7e6"]}`},                                // wrong type
		{mover, `{"move":true}`},                                    // wrong type
		{mover, `{"move":"` + strings.Repeat("e7e6", 30000) + `"}`}, // a huge text
		{mover, `{"say":"` + strings.Repeat("x", 100000) + `"}`},    // a huge text
		{mover, `{"move":"d5d4"}`},                                  // a taken piece (a white pawn stands there now)
		{mover, `{"move":"d7d6"}`},                                  // the taken piece's old square, empty
		{mover, `{"move":"a2a3"}`},                                  // the other seat's piece
		{mover, `{"move":"i7i5"}`},                                  // off the board
		{mover, `{"move":"e9e8"}`},                                  // off the board
		{mover, `{"move":"e0e1"}`},                                  // off the board
		{mover, `{"move":"e7e6"}`},                                  // a quiet move past the compulsory capture
		{mover, `{"move":"d8d5x"}`},                                 // a promotion letter on a queen move
		{mover, `{"undo":true}`},
		{mover, `{"draw":true}`},
		{mover, `{"again":true}`}, // the game is still on
		{2, `{"move":"d8d5"}`},
		{-1, `{"move":"d8d5"}`},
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
	m.Play(`{"move":"d8d5"}`) // the queen takes back: the capture was legal all along
}
