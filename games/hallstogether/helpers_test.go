package hallstogether

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"gamespaper/kit"
)

func act(g *state, seat int, s string) error { return g.ActFor(seat, json.RawMessage(s)) }

func goAct(p pos) string { return fmt.Sprintf(`{"go":[%d,%d]}`, p.X, p.Y) }

func at(x, y int) pos { return pos{X: x, Y: y} }

func mustAct(t testing.TB, g *state, seat int, s string) {
	t.Helper()
	if err := act(g, seat, s); err != nil {
		t.Fatalf("seat %d %s: %v", seat, s, err)
	}
}

func viewOf(g *state, seat int) view { return g.ViewFor(seat).(view) }

func viewJSON(t testing.TB, g *state, seat int) []byte {
	t.Helper()
	b, err := json.Marshal(g.ViewFor(seat))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func mustSave(t testing.TB, g *state) []byte {
	t.Helper()
	b, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// saveLoad saves and loads the game and checks that both views stay the same. Play goes on with the loaded game.
func saveLoad(t testing.TB, g *state) *state {
	t.Helper()
	data := mustSave(t, g)
	if len(data) > kit.MaxSave {
		t.Fatal("save too large")
	}
	h, err := load(data)
	if err != nil {
		t.Fatalf("dungeon %d: a save of real play did not load: %v\n%s", g.Seed, err, data)
	}
	for s := 0; s < 2; s++ {
		if !bytes.Equal(viewJSON(t, g, s), viewJSON(t, h.(*state), s)) {
			t.Fatalf("dungeon %d: the view of seat %d changed by save and load", g.Seed, s)
		}
	}
	return h.(*state)
}

// hand is a hand-made level on two tablets: '@' is hero 0, '&' hero 1; every other letter is a tile.
func hand(t *testing.T, a, b string, rows ...string) *state {
	t.Helper()
	g := fresh("linked", 1, 0, []string{a, b}, []Run{})
	m := []byte(strings.Repeat("#", W*H))
	for y, r := range rows {
		for x := range r {
			c := r[x]
			switch c {
			case '@':
				g.Heroes[0].X, g.Heroes[0].Y = x, y
				c = tFloor
			case '&':
				g.Heroes[1].X, g.Heroes[1].Y = x, y
				c = tFloor
			}
			m[at(x, y).Index()] = c
		}
	}
	g.Map = string(m)
	g.Seen = strings.Repeat("0", W*H)
	g.Items, g.Foes, g.Log, g.Fresh = []Item{}, []Foe{}, []line{}, 0
	g.look()
	return g
}

// foe puts an awake foe of a kind on p, at full health.
func foe(g *state, kind int, p pos) {
	g.Foes = append(g.Foes, Foe{Kind: kind, X: p.X, Y: p.Y, HP: foeMax(kind, g.Diff), Awake: true, FX: -1, FY: -1})
}

// nextDie is the die the next roll of n sides gives, without rolling it.
func nextDie(g *state, n int) int {
	c := g.clone()
	return c.roll(n)
}

// setDie moves the dice on until the next roll of six gives d.
func setDie(t *testing.T, g *state, d int) {
	t.Helper()
	for k := 0; k < 1000; k++ {
		if nextDie(g, 6) == d {
			return
		}
		g.Rolls++
	}
	t.Fatal("no such die")
}

// unchanged checks that a refused action left the game as it was.
func refused(t *testing.T, g *state, seat int, a, why string) {
	t.Helper()
	before := mustSave(t, g)
	if err := act(g, seat, a); err == nil {
		t.Fatalf("%s: %s from seat %d passed", why, a, seat)
	}
	if !bytes.Equal(before, mustSave(t, g)) {
		t.Fatalf("%s: a refused %s changed the game", why, a)
	}
}

// linesAbout lists the log lines about hero w.
func linesAbout(g *state, w int) []string {
	var out []string
	for _, l := range g.Log {
		if l.W == w {
			out = append(out, l.It)
		}
	}
	return out
}
