package xiangqi

import (
	"encoding/json"
	"math/rand/v2"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/duo/duotest"
)

func pickDuo(v map[string]json.RawMessage, rnd *rand.Rand) string {
	var ms [][2]int
	_ = json.Unmarshal(v["moves"], &ms)
	m := ms[rnd.IntN(len(ms))]
	return move(m[0], m[1])
}

// TestLinked plays linked games of Xiangqi to the end with random legal moves, as the room does; the tablet
// checks each view of each seat. A level or a side does not pass: the lobby's "Who starts" plays Red.
func TestLinked(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Play(move(pt(1, 9), pt(2, 7))) // Red's horse out
	m.Hostile()
	m.Reload()
	n := m.Auto(pickDuo, 1, 600)
	_, p := m.View(0)
	t.Logf("first game: %d more actions, seat 0 %s", n, p.Result)
	m.Again()
	m.Auto(pickDuo, 3, 600)
	m.Refuse(`{"mode":"linked","level":1}`, `{"mode":"linked","human":2}`, `{"mode":"linked","size":9}`)
}

// Hostile seats: the wrong turn, a wrong type, a huge text, a move for the other seat, a move off the board, a
// move of a taken piece, and the actions only the tablet game has: each is refused and changes nothing.
func TestHostileSeats(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	// Red's cannon takes Black's horse: the horse is gone, Red's cannon stands on its point.
	m.Play(move(pt(1, 7), pt(1, 0)))
	mover := m.Mover()
	other := 1 - mover
	good := move(pt(0, 0), pt(0, 1)) // Black's chariot, a legal move
	before, _ := m.G.(interface{ Save() ([]byte, error) }).Save()
	for _, c := range []struct {
		seat int
		act  string
	}{
		{other, good},                                             // not this seat's turn
		{other, move(pt(1, 0), pt(1, 1))},                         // and not with its own cannon either
		{mover, `{"move":"a"}`},                                   // wrong type
		{mover, `{"move":[1,"2"]}`},                               // wrong type
		{mover, `{"move":true}`},                                  // wrong type
		{mover, `{"move":[1,2,3]}`},                               // wrong length
		{mover, `{"move":{"from":0}}`},                            // wrong type
		{mover, `{"move":[` + strings.Repeat("9", 5000) + `,1]}`}, // huge number
		{mover, `{"say":"` + strings.Repeat("x", 100000) + `"}`},  // huge text
		{mover, move(-1, 0)},                                      // off the board
		{mover, move(pt(0, 0), 90)},                               // off the board
		{mover, move(pt(1, 0), pt(2, 2))},                         // the taken horse's jump: the cannon is there now
		{mover, move(pt(1, 9), pt(2, 7))},                         // a piece of the other side (Red's horse)
		{mover, `{"undo":true}`},
		{mover, `{"hint":true}`},
		{mover, `{"again":true}`}, // the game is still on
		{2, good},
		{-1, good},
	} {
		if err := m.G.ActFor(c.seat, json.RawMessage(c.act)); err == nil {
			t.Errorf("seat %d: %.60s was taken", c.seat, c.act)
		}
		m.Check()
	}
	after, _ := m.G.(interface{ Save() ([]byte, error) }).Save()
	if string(before) != string(after) {
		t.Fatal("a refused action changed the match")
	}
	m.Play(good)
}

// Secrecy: Xiangqi hides nothing, so both seats see the same board; neither view holds a hint.
func TestSecrecy(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Auto(pickDuo, 5, 600)
	a, _ := m.View(0)
	b, _ := m.View(1)
	var va, vb map[string]json.RawMessage
	_ = json.Unmarshal(a, &va)
	_ = json.Unmarshal(b, &vb)
	for k := range va {
		if k != "duo" && string(va[k]) != string(vb[k]) {
			t.Errorf("the seats see %s differently", k)
		}
	}
	if string(va["hint"]) != "[]" {
		t.Errorf("a linked view holds a hint: %s", va["hint"])
	}
}

// FuzzLoad: any file either loads to a game whose view and moves are sound, or is refused; never a panic.
// Run it a minute: go test -run '^$' -fuzz FuzzLoad -fuzztime 1m ./games/xiangqi/
func FuzzLoad(f *testing.F) {
	for _, opts := range []string{`{"mode":"two"}`, `{"mode":"tablet","level":3,"human":2}`} {
		gg, _ := newGame(json.RawMessage(opts), kit.Rand(1, 1))
		g := gg.(*state)
		rnd := kit.Rand(2, 2)
		for range 16 {
			ms := g.p.moves(nil)
			if len(ms) == 0 || g.over() {
				break
			}
			m := ms[rnd.IntN(len(ms))]
			_ = g.Act(json.RawMessage(move(int(m.f), int(m.t))))
		}
		b, _ := g.Save()
		f.Add(b)
	}
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"mode":"two","level":1,"human":1,"plies":[[64,46],[1,20]]}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		gg, err := load(b)
		if err != nil {
			return
		}
		g := gg.(*state)
		v := g.View().(view)
		if len(v.Cells) != nPoints {
			t.Fatalf("a view of %d points", len(v.Cells))
		}
		for _, m := range v.Moves {
			if !g.p.legal(mv{int8(m[0]), int8(m[1])}) || !simpleLegal(v.Cells, v.Turn, m[0], m[1]) {
				t.Fatalf("the view offers %v", m)
			}
		}
		b2, _ := g.Save()
		if _, err := load(b2); err != nil {
			t.Fatalf("a loaded save does not load again: %v", err)
		}
	})
}
