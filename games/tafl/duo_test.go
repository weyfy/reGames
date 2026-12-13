package tafl

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/duo/duotest"
)

func pick(v map[string]json.RawMessage, rnd *rand.Rand) string {
	var ms [][2]int
	_ = json.Unmarshal(v["moves"], &ms)
	m := ms[rnd.IntN(len(ms))]
	return move(m[0], m[1])
}

// TestLinked plays linked games of Tafl to the end with random legal moves, as the room does; the tablet checks
// each view of each seat. The board size passes through; a level or a side does not.
func TestLinked(t *testing.T) {
	for _, n := range []int{7, 9} {
		m := duotest.New(t, Def(), `{"mode":"linked","size":`+strconv.Itoa(n)+`}`)
		m.Hostile()
		m.Reload()
		k := m.Auto(pick, 1, 400)
		_, p := m.View(0)
		t.Logf("board %d, first game: %d actions, seat 0 %s", n, k, p.Result)
		m.Again()
		m.Auto(pick, 3, 400)
		m.Refuse(`{"mode":"linked","level":1}`, `{"mode":"linked","size":8}`, `{"mode":"linked","human":2}`)
	}
}

// Hostile seats: the wrong turn, a wrong type, a huge text, a move for the other seat, a move off the board, a
// move of a taken piece, and the actions only the tablet game has: each is refused and changes nothing.
func TestHostileSeats(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	rnd := kit.Rand(5, 5)
	// Play on until a move has taken a piece, so the hostile list holds a move of a taken piece.
	var took []int
	for range 300 {
		raw, _ := m.View(m.Mover())
		var v struct {
			Took []int `json:"took"`
			Over bool  `json:"over"`
		}
		_ = json.Unmarshal(raw, &v)
		if len(v.Took) > 0 || v.Over {
			took = v.Took
			break
		}
		var vv map[string]json.RawMessage
		_ = json.Unmarshal(raw, &vv)
		m.Play(pick(vv, rnd))
	}
	if len(took) == 0 {
		t.Fatal("no piece was taken in 300 random moves")
	}
	mover := m.Mover()
	other := 1 - mover
	raw, _ := m.View(mover)
	var vv map[string]json.RawMessage
	_ = json.Unmarshal(raw, &vv)
	good := pick(vv, rnd)
	before, _ := m.G.(interface{ Save() ([]byte, error) }).Save()
	q := took[0]
	for _, c := range []struct {
		seat int
		act  string
	}{
		{other, good},               // not this seat's turn
		{mover, `{"move":"a"}`},     // wrong type
		{mover, `{"move":[1,"2"]}`}, // wrong type
		{mover, `{"move":true}`},    // wrong type
		{mover, `{"move":[1,2,3]}`}, // wrong length
		{mover, `{"move":[` + strings.Repeat("9", 5000) + `,1]}`}, // huge number
		{mover, `{"say":"` + strings.Repeat("x", 100000) + `"}`},  // huge text
		{mover, move(-1, 3)},  // off the board
		{mover, move(3, 49)},  // off the board
		{mover, move(q, q+1)}, // a taken piece
		{mover, move(q, q-7)}, // a taken piece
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
	// A move of the other seat's piece, for this seat.
	var ms [][2]int
	_ = json.Unmarshal(vv["moves"], &ms)
	var cells []int
	_ = json.Unmarshal(vv["cells"], &cells)
	for q, c := range cells {
		theirs := c != 0 && !own(vv, c)
		if theirs {
			for _, to := range []int{q + 1, q - 1, q + 7, q - 7} {
				if err := m.G.ActFor(mover, json.RawMessage(move(q, to))); err == nil {
					t.Errorf("seat %d moved a piece of the other side: %d to %d", mover, q, to)
				}
			}
			break
		}
	}
	after, _ := m.G.(interface{ Save() ([]byte, error) }).Save()
	if string(before) != string(after) {
		t.Fatal("a refused action changed the match")
	}
}

// own: the piece c belongs to the side to move in the view.
func own(v map[string]json.RawMessage, c int) bool {
	var turn int
	_ = json.Unmarshal(v["turn"], &turn)
	if turn == 1 {
		return int8(c) == att
	}
	return int8(c) == def || int8(c) == king
}

// Secrecy: Tafl hides nothing, so both seats see the same board; neither view holds a hint.
func TestSecrecy(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Auto(pick, 5, 400)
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
// Run it a minute: go test -run '^$' -fuzz FuzzLoad -fuzztime 1m ./games/tafl/
func FuzzLoad(f *testing.F) {
	for _, opts := range []string{`{"mode":"two","size":7}`, `{"mode":"tablet","level":3,"human":1,"size":9}`} {
		gg, _ := newGame(json.RawMessage(opts), kit.Rand(1, 1))
		g := gg.(*state)
		rnd := kit.Rand(2, 2)
		for range 12 {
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
	f.Add([]byte(`{"mode":"two","level":1,"human":1,"size":7,"plies":[[3,0]]}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		gg, err := load(b)
		if err != nil {
			return
		}
		g := gg.(*state)
		v := g.View().(view)
		if len(v.Cells) != g.Size*g.Size {
			t.Fatalf("a view of %d cells on board %d", len(v.Cells), g.Size)
		}
		for _, m := range v.Moves {
			if !g.p.legal(mv{int8(m[0]), int8(m[1])}) {
				t.Fatalf("the view offers %v", m)
			}
		}
		b2, _ := g.Save()
		if _, err := load(b2); err != nil {
			t.Fatalf("a loaded save does not load again: %v", err)
		}
	})
}
