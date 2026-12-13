package sprouts

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"testing"

	"gamespaper/games/numsquare"
)

// TestQmlViews writes tools/qmltest/views_sprouts.js (NUMSQUARE_WRITE_VIEWS=1), the views its page test draws
// (tools/qmltest/tst_sprouts.qml), and fails when the file is not the views of this build. The scenes:
// "fresh" (against the tablet, three dots), "play" (two people, two dots, two lines: a ring), "drawing" (a piece
// of the next line has arrived), "refused" (that line crossed a line: its sentence), "pend" (a good line waits
// for its new dot), "two" (two people, the end: player 2 drew the last line), "end" (against the tablet, you
// drew the last line), "loss" (the tablet drew it), "noroom" (the tablet finds no line: draw one or call a
// draw), "draw" (after the call), and on two tablets "caller" (the seat that called waits), "called" (the
// other seat: Agree or A line fits), "fits" (the caller after "A line fits": draw a line, or Show me a line),
// "fitsOther" (the seat that answered), "show" (the other seat after Show me a line: draw it, or Agree),
// "showCaller" (the caller waits), and after the other seat's line for the caller was refused, "showRefused"
// (that seat) and "askedRefused" (the caller).
func TestQmlViews(t *testing.T) {
	view := func(g *state) string {
		b, err := json.Marshal(g.View())
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	var scenes [][2]string
	g := newState(t, `{"mode":"tablet","dots":3,"level":2,"human":1}`)
	scenes = append(scenes, [2]string{"fresh", view(g)})

	r := rand.New(rand.NewPCG(9, 9))
	g = newState(t, `{"mode":"two","dots":2}`)
	for _, via := range [][]pt{{{330, 500}, {670, 500}}, {{330, 500}, {330, 300}, {670, 300}, {670, 500}}} {
		if note := draw(t, g, shaky(r, via...)); note != "" {
			t.Fatal(note)
		}
		done(t, g)
	}
	scenes = append(scenes, [2]string{"play", view(g)})
	cross := pieces(shaky(r, pt{330, 500}, pt{330, 700}, pt{420, 440}, pt{670, 700}, pt{670, 500}))
	act(t, g, cross[0])
	scenes = append(scenes, [2]string{"drawing", view(g)})
	for _, a := range cross[1:] {
		act(t, g, a)
	}
	act(t, g, `{"lift":true}`)
	if g.Note != rCross {
		t.Fatalf("the crossing line: %q", g.Note)
	}
	scenes = append(scenes, [2]string{"refused", view(g)})
	if note := draw(t, g, shaky(r, pt{330, 500}, pt{330, 700}, pt{670, 700}, pt{670, 500})); note != "" {
		t.Fatal(note)
	}
	scenes = append(scenes, [2]string{"pend", view(g)})
	done(t, g)
	if note := draw(t, g, shaky(r, g.p.dots[2], g.p.dots[3])); note != "" {
		t.Fatal(note)
	}
	done(t, g)
	if !g.over() || g.winner() != 1 {
		t.Fatalf("the game of the rules page: over %v, winner %d", g.over(), g.winner())
	}
	scenes = append(scenes, [2]string{"two", view(g)})
	// The same game against the tablet: you drew second (the last line), or first.
	g.Mode, g.Human = "tablet", 2
	scenes = append(scenes, [2]string{"end", view(g)})
	g.Human = 1
	scenes = append(scenes, [2]string{"loss", view(g)})

	// No room: the first game of three dots with wild lines that ends so.
	for seed := uint64(1); ; seed++ {
		if seed > 300 {
			t.Fatal("no game of three dots ends with no room")
		}
		if g = noRoomGame(t, seed); g != nil {
			break
		}
	}
	scenes = append(scenes, [2]string{"noroom", view(g)})
	b, _ := g.Save()
	act(t, g, `{"draw":true}`)
	scenes = append(scenes, [2]string{"draw", view(g)})

	// Two tablets: the same drawing; the caller's seat waits, the other seat sees the offer.
	m := matchAt(t, b, g.Dots)
	a := m.Mover()
	if err := m.G.ActFor(a, json.RawMessage(`{"draw":true}`)); err != nil {
		t.Fatal(err)
	}
	for _, sc := range []struct {
		name string
		seat int
	}{{"caller", a}, {"called", 1 - a}} {
		v, _ := m.View(sc.seat)
		scenes = append(scenes, [2]string{sc.name, string(v)})
	}
	for _, sc := range []struct {
		name, act string
		seat      int
	}{{"fits", `{"fits":true}`, a}, {"show", `{"show":true}`, 1 - a}} {
		if err := m.G.ActFor(m.Mover(), json.RawMessage(sc.act)); err != nil {
			t.Fatal(sc.name, err)
		}
		v, _ := m.View(sc.seat)
		scenes = append(scenes, [2]string{sc.name, string(v)})
		// The other seat's own view: the answerer after "A line fits", the caller after Show me a line.
		v, _ = m.View(1 - sc.seat)
		scenes = append(scenes, [2]string{map[string]string{"fits": "fitsOther", "show": "showCaller"}[sc.name], string(v)})
	}
	// The other seat's line for the caller is refused: both seats' views.
	for _, x := range []string{`{"pen":[100,100,140,140,180,180],"start":true}`, `{"lift":true}`} {
		if err := m.G.ActFor(1-a, json.RawMessage(x)); err != nil {
			t.Fatal(x, err)
		}
	}
	for _, sc := range []struct {
		name string
		seat int
	}{{"showRefused", 1 - a}, {"askedRefused", a}} {
		v, _ := m.View(sc.seat)
		var w struct {
			Note string `json:"note"`
			Show bool   `json:"show"`
		}
		if err := json.Unmarshal(v, &w); err != nil || w.Note == "" || !w.Show {
			t.Fatalf("%s: the refused line: note %q, show %v (%v)", sc.name, w.Note, w.Show, err)
		}
		scenes = append(scenes, [2]string{sc.name, string(v)})
	}
	if err := numsquare.CheckViews("sprouts", scenes); err != nil {
		t.Fatal(err)
	}
}

// noRoomGame plays three dots with wild lines of the maker, drawn by hand, as two people; it gives the game when
// the tablet finds no line any more (a person may call a draw), else nil.
func noRoomGame(t testing.TB, seed uint64) *state { return noRoomOf(t, seed, 3) }

// noRoomOf: as noRoomGame, from n dots.
func noRoomOf(t testing.TB, seed uint64, n int) *state {
	r := rand.New(rand.NewPCG(seed, 5))
	g := newState(t, fmt.Sprintf(`{"mode":"two","dots":%d}`, n))
	for tries := 0; !g.over() && g.st != NoRoom; tries++ {
		if tries > 100 {
			t.Fatalf("seed %d: the game does not end", seed)
		}
		m := g.p.maker(g.p.topo(), g.ds)
		vs := m.moves()
		r.Shuffle(len(vs), func(i, j int) { vs[i], vs[j] = vs[j], vs[i] })
		var l line
		ok := false
		for _, v := range vs {
			if l, ok = m.any(v, r, 3); ok {
				break
			}
		}
		if !ok {
			if l, ok = g.p.someLine(g.p.topo(), g.ds); !ok {
				t.Fatalf("seed %d: status found room, the maker none", seed)
			}
		}
		if draw(t, g, hand(l)) != "" {
			continue
		}
		done(t, g)
	}
	if g.st != NoRoom {
		return nil
	}
	return g
}
