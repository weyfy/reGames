package draughts

import (
	"encoding/json"
	"math/rand/v2"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/duo/duotest"
)

func pick(v map[string]json.RawMessage, rnd *rand.Rand) string {
	var moves [][]int
	_ = json.Unmarshal(v["moves"], &moves)
	b, _ := json.Marshal(map[string][]int{"move": moves[rnd.IntN(len(moves))]})
	return string(b)
}

// TestLinked plays linked games of Draughts to the end with random legal turns on every board and rule set; the
// tablet checks each view of each seat.
func TestLinked(t *testing.T) {
	for i, rules := range []string{"german", "english", "international", "turkish"} {
		m := duotest.New(t, Def(), `{"mode":"linked","rules":"`+rules+`"}`)
		m.Hostile()
		n := m.Auto(pick, uint64(i+1), 2000)
		_, p := m.View(0)
		t.Logf("%s: %d turns, seat 0 %s", rules, n, p.Result)
		m.Reload()
		m.Again()
		if m.Mover() != 1 {
			t.Fatal("the other seat moves first in the second game")
		}
		m.Auto(pick, uint64(i+7), 2000)
	}
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Refuse(`{"mode":"linked","rules":"french"}`, `{"mode":"linked","rules":"Turkish"}`, `{"mode":"linked","rules":10}`,
		`{"mode":"linked","level":1}`, `{"mode":"linked","human":2}`)
}

// Hostile seats on each board: the wrong turn, a wrong type, a huge text, a move for the other seat, a move off
// the board, a move of a taken piece, and the actions only the tablet game has: each is refused and changes nothing.
func TestHostileSeats(t *testing.T) {
	for i, rules := range []string{"german", "english", "international", "turkish"} {
		m := duotest.New(t, Def(), `{"mode":"linked","rules":"`+rules+`"}`)
		rnd := kit.Rand(uint64(i), 5)
		var v struct {
			Cells  []int   `json:"cells"`
			Size   int     `json:"size"`
			Turn   int     `json:"turn"`
			Moves  [][]int `json:"moves"`
			Caught []int   `json:"caught"`
			Over   bool    `json:"over"`
		}
		// Play on until a turn has taken a piece, so the hostile list holds a move of a taken piece.
		for range 400 {
			raw, _ := m.View(m.Mover())
			_ = json.Unmarshal(raw, &v)
			if len(v.Caught) > 0 || v.Over {
				break
			}
			var vv map[string]json.RawMessage
			_ = json.Unmarshal(raw, &vv)
			m.Play(pick(vv, rnd))
		}
		if len(v.Caught) == 0 || v.Over {
			t.Fatalf("%s: no piece was taken in 400 random turns", rules)
		}
		mover := m.Mover()
		raw, _ := m.View(mover)
		_ = json.Unmarshal(raw, &v)
		good, _ := json.Marshal(map[string][]int{"move": v.Moves[0]})
		mv := func(path ...int) string { b, _ := json.Marshal(map[string][]int{"move": path}); return string(b) }
		q, n := v.Caught[0], v.Size
		hostile := []struct {
			seat int
			act  string
		}{
			{1 - mover, string(good)},                                        // not this seat's turn
			{mover, `{"move":"a"}`},                                          // wrong type
			{mover, `{"move":[1,"2"]}`},                                      // wrong type
			{mover, `{"move":true}`},                                         // wrong type
			{mover, `{"move":[5]}`},                                          // too short
			{mover, `{"move":[` + strings.Repeat("9", 5000) + `,1]}`},        // a huge number
			{mover, `{"say":"` + strings.Repeat("x", 100000) + `"}`},         // a huge text
			{mover, mv(append([]int{v.Moves[0][0]}, make([]int, 40)...)...)}, // a long path
			{mover, mv(-1, n)},                                               // off the board
			{mover, mv(n*n-1, n*n)},                                          // off the board
			{mover, mv(n*n+n, n*n+2*n)},                                      // off the board
			{mover, mv(q, q-n-1)},                                            // a taken piece
			{mover, mv(q, q-n+1)},                                            // a taken piece
			{mover, mv(q, q+n)},                                              // a taken piece
			{mover, `{"undo":true}`},
			{mover, `{"hint":true}`},
			{mover, `{"again":true}`}, // the game is still on
			{2, string(good)},
			{-1, string(good)},
		}
		// A move of a piece of the other side, for this seat: each of its steps.
		for sq, c := range v.Cells {
			if c != 0 && (c-1)%2+1 != v.Turn {
				for _, d := range []int{-n - 1, -n + 1, n - 1, n + 1, -n, n, -1, 1} {
					hostile = append(hostile, struct {
						seat int
						act  string
					}{mover, mv(sq, sq+d)})
				}
				break
			}
		}
		before, _ := m.G.(interface{ Save() ([]byte, error) }).Save()
		for _, c := range hostile {
			if err := m.G.ActFor(c.seat, json.RawMessage(c.act)); err == nil {
				t.Errorf("%s: seat %d: %.60s was taken", rules, c.seat, c.act)
			}
			m.Check()
		}
		after, _ := m.G.(interface{ Save() ([]byte, error) }).Save()
		if string(before) != string(after) {
			t.Fatalf("%s: a refused action changed the match", rules)
		}
	}
}

// FuzzLoad: any file either loads to a game whose view and moves are sound, or is refused; never a panic.
// Run it a minute: go test -run '^$' -fuzz FuzzLoad -fuzztime 1m ./games/draughts/
func FuzzLoad(f *testing.F) {
	for i, rules := range []string{"german", "english", "international", "turkish"} {
		g := newStateF(f, `{"mode":"tablet","level":3,"human":2,"rules":"`+rules+`"}`)
		rnd := kit.Rand(uint64(i), 2)
		for range 30 {
			if g.over() {
				break
			}
			_ = g.play(ints(g.legal[rnd.IntN(len(g.legal))].path))
		}
		b, _ := g.Save()
		f.Add(b)
	}
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"mode":"two","level":1,"human":1,"rules":"turkish","plies":[[40,32]]}`))
	f.Add([]byte(`{"mode":"two","level":1,"human":1,"rules":"international","plies":[[61,50],[99,100]]}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		gg, err := load(b)
		if err != nil {
			return
		}
		g := gg.(*state)
		n := g.p.vt().n
		v := g.View().(view)
		if v.Size != n || len(v.Cells) != n*n {
			t.Fatalf("a view of %d cells on board %d", len(v.Cells), v.Size)
		}
		for _, c := range v.Cells {
			if c < 0 || c > 4 {
				t.Fatalf("a cell holds %d", c)
			}
		}
		for _, m := range v.Moves {
			for _, q := range m {
				if q < 0 || q >= n*n || !g.p.vt().used(q) {
					t.Fatalf("the view offers %v", m)
				}
			}
		}
		if v.Over != (len(v.Moves) == 0) {
			t.Fatalf("over %v with %d moves", v.Over, len(v.Moves))
		}
		b2, _ := g.Save()
		if _, err := load(b2); err != nil {
			t.Fatalf("a loaded save does not load again: %v", err)
		}
	})
}

func newStateF(f *testing.F, opts string) *state {
	g, err := newGame(json.RawMessage(opts), kit.Rand(1, 2))
	if err != nil {
		f.Fatal(err)
	}
	return g.(*state)
}
