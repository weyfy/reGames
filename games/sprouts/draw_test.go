package sprouts

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/duo/duotest"
)

// petal: two dots; a loop from dot 0 whose two legs leave it deg° apart (straight for 120 units, round a far
// arc), with its new dot on the arc; and the move that joins dot 0 inside that corner to the new dot.
func petal(t *testing.T, deg int) (*pos, mv) {
	t.Helper()
	p := start(2)
	A := p.dots[0]
	phi := float64(deg) * math.Pi / 180
	ch := []pt{A, {A.X + 120, A.Y}}
	for k := 0; k <= 20; k++ {
		a := -phi * float64(k) / 20
		ch = append(ch, pt{A.X + int(160*math.Cos(a)), A.Y + int(160*math.Sin(a))})
	}
	ch = append(ch, pt{A.X + int(120*math.Cos(phi)), A.Y - int(120*math.Sin(phi))}, A)
	l, sp, r := p.lift(dense(ch), Normal)
	if r != "" {
		t.Fatalf("%d°: the petal: %s", deg, r)
	}
	l.K = middle(sp, len(l.P))
	p.add(l)
	tp := p.topo()
	out := tp.corners[1][0]
	for _, v := range p.maker(tp, Normal).moves() {
		if v.A != v.B && tp.corners[v.A][v.CA] != out && tp.corners[v.B][v.CB] != out {
			return p, v
		}
	}
	t.Fatalf("%d°: no move inside the petal", deg)
	return nil, mv{}
}

// TestCornerEntry (C1): the maker enters a corner of 36° and more at a dot at the tight distances (its stub
// along the corner's bisector), and from 70° at the normal ones; the line it makes goes the hand's way.
func TestCornerEntry(t *testing.T) {
	for _, deg := range []int{36, 40, 44, 50, 56, 60, 70, 80, 90} {
		p, v := petal(t, deg)
		tp := p.topo()
		for _, c := range []struct {
			ds   Dists
			want bool
		}{{Floor, true}, {Normal, deg >= 70}} {
			l, ok := p.maker(tp, c.ds).plain(v)
			if c.want && !ok {
				t.Errorf("%d° at %v: the maker does not enter the corner", deg, c.ds)
			}
			if ok {
				if _, _, r := p.lift(penOf(l), c.ds); r != "" {
					t.Errorf("%d° at %v: a hand drawing the maker's line: %s", deg, c.ds, r)
				}
			}
		}
	}
}

// hairpin: the drawing of testdata/hairpin-save.json (5 dots, 12 lines), from a model run of the review: its
// tablet lines left dot 10 by a hairpin within the trim, and the only move left (dot 10 to dot 11) was one no
// hand could draw. Its lines are drawn as they are: the improved maker calls the paper before some of its
// tight-marked lines open now, so the save itself no longer loads.
func hairpin(t *testing.T) *pos {
	b, err := os.ReadFile("testdata/hairpin-save.json")
	if err != nil {
		t.Fatal(err)
	}
	var s state
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	p := start(s.Dots)
	for _, k := range s.Lines {
		l, ok := p.chain(k)
		if !ok {
			t.Fatal("hairpin: a bad line")
		}
		p.add(l)
	}
	return p
}

// tightGame: a game of two people, five dots, played with the tablet's lines up to the first tight drawing.
func tightGame(t *testing.T) *state {
	t.Helper()
	for seed := uint64(1); seed < 100; seed++ {
		g := newState(t, `{"mode":"two","dots":5}`)
		for !g.over() && g.st != NoRoom {
			if g.st == Tight {
				return g
			}
			l, ok := play(t.Context(), g.p.clone(), g.ds, 1, kit.Rand(seed, uint64(len(g.Lines))))
			if !ok {
				break
			}
			g.put(l, kept{P: flat(l.P), K: l.K, T: g.ds == Floor})
		}
	}
	t.Fatal("no tight drawing in 99 games")
	return nil
}

// penOf: the pen's points of a line of the maker, as Hand gives them to the page.
func penOf(l line) []pt {
	if l.raw != nil {
		return l.raw
	}
	return trace(l)
}

// TestWitnessDrawable (H1): whenever the status calls the paper open or tight, the line it found passes the
// hand's way (lift of its pen's points), and so does every line the tablet plays. With the saved drawing of a
// hairpin (a maker line that bent within the trim at its dot): no paper is called open while no hand line fits.
func TestWitnessDrawable(t *testing.T) {
	checkWitness(t, hairpin(t), "the hairpin drawing")
	games := 40
	if testing.Short() {
		games = 10
	}
	bad := 0
	for n := range games {
		dots := MinDots + n%(MaxDots-MinDots+1)
		p := start(dots)
		for lv := 1; ; lv = 3 - lv { // levels 1 and 2: level 3 makes its lines the same way, and searches longer
			st, ds := p.status()
			if st == Done || st == NoRoom {
				break
			}
			if !checkWitness(t, p, fmt.Sprintf("game %d, %d lines", n, len(p.lines))) {
				bad++
			}
			l, ok := play(t.Context(), p.clone(), ds, lv, kit.Rand(uint64(n), uint64(len(p.lines))))
			if !ok {
				t.Fatalf("game %d: the tablet finds no line on paper called %d", n, st)
			}
			if _, _, r := p.lift(penOf(l), ds); r != "" {
				t.Errorf("game %d, %d lines: a hand drawing the tablet's line: %s", n, len(p.lines), r)
				bad++
			}
			p.add(l)
		}
	}
	if bad > 0 {
		t.Errorf("%d drawings where the status or the tablet had a line no hand can draw", bad)
	}
}

func checkWitness(t *testing.T, p *pos, what string) bool {
	t.Helper()
	st, ds := p.status()
	if st != Open && st != Tight {
		return true
	}
	tp := p.topo()
	l, ok := p.maker(tp, ds).first()
	if !ok {
		l, ok = p.someLine(tp, ds)
	}
	if !ok {
		t.Errorf("%s: status %d without a line", what, st)
		return false
	}
	if _, _, r := p.lift(penOf(l), ds); r != "" {
		t.Errorf("%s: status %d on a line a hand can not draw: %s", what, st, r)
		return false
	}
	return true
}

// roomless: a game of two people, three dots, where the tablet finds no line (noRoomGame), person to move.
func roomless(t testing.TB) *state {
	t.Helper()
	for seed := uint64(1); seed <= 300; seed++ {
		if g := noRoomGame(t, seed); g != nil {
			return g
		}
	}
	t.Fatal("no game of three dots without room")
	return nil
}

func viewOf(g *state) view { return g.View().(view) }

// TestCallDraw (C1): where the tablet finds no line the game goes on at the tight distances; the person to move
// may call a draw. At one tablet and against the tablet the call ends the game; Undo takes it back with the last
// line. On the tablet's own turn it tries harder (rescue): a line found is its move, else its turn is a draw
// (stuck, saved). On two tablets the other side answers; one call a turn (N5): after "A line fits" no second
// call, but "Show me a line"; then the other side draws the line or agrees.
func TestCallDraw(t *testing.T) {
	g := roomless(t)
	v := viewOf(g)
	if v.Over || !v.CanCall || !v.NoRoom || v.Draw || g.ds != Floor {
		t.Fatalf("no room, a person to move: %+v", v)
	}
	if want := fmt.Sprintf("Player %d: the tablet finds no line; draw one if you see it, or call a draw.", g.turn()+1); v.Status != want {
		t.Fatalf("status %q, want %q", v.Status, want)
	}
	same(t, g)
	saved, _ := g.Save()
	act(t, g, `{"draw":true}`)
	v = viewOf(g)
	if !v.Over || !v.Draw || v.Winner != -1 || v.CanCall || v.Turn != -1 {
		t.Fatalf("after the call: %+v", v)
	}
	if want := fmt.Sprintf("Player %d called a draw. The game is a draw.", g.turn()+1); v.Status != want {
		t.Fatalf("status %q, want %q", v.Status, want)
	}
	same(t, g)
	for _, a := range []string{`{"draw":true}`, `{"pen":[500,500]}`, `{"agree":true}`, `{"fits":true}`} {
		if g.Act(json.RawMessage(a)) == nil {
			t.Errorf("after the end: %s taken", a)
		}
	}
	n := len(g.Lines)
	act(t, g, `{"undo":true}`)
	if g.over() || g.Agreed || len(g.Lines) != n-1 {
		t.Fatalf("undo after a call: over %v, agreed %v, lines %d", g.over(), g.Agreed, len(g.Lines))
	}

	// Against the tablet: the person's turn, then the tablet's.
	for _, side := range []int{0, 1} {
		h, err := load(saved)
		if err != nil {
			t.Fatal(err)
		}
		g := h.(*state)
		g.Mode, g.Human = "tablet", (g.turn()+side)%2+1
		b, _ := g.Save()
		h, err = load(b)
		if err != nil {
			t.Fatal(err)
		}
		g = h.(*state)
		if side == 1 {
			// A drawing the maker finds no line for, on the tablet's turn (a save from before M1 too): not over;
			// the tablet thinks, and its move is a line or the draw (stuck).
			v := viewOf(g)
			if v.Over || v.Draw || v.CanCall || v.Status != "The tablet draws." {
				t.Fatalf("the tablet's turn without room: %+v", v)
			}
			f := g.Think()
			if f == nil {
				t.Fatal("the tablet does not think at no room")
			}
			n := len(g.Lines)
			f(context.Background())()
			if !g.Stuck && len(g.Lines) != n+1 {
				t.Fatalf("the tablet's turn at no room: neither a line nor a draw (%d lines, %d before)", len(g.Lines), n)
			}
			same(t, g)
			continue
		}
		v := viewOf(g)
		if v.Over || !v.CanCall || v.Status != "The tablet finds no line: draw one if you see it, or call a draw." {
			t.Fatalf("your turn without room: %+v", v)
		}
		act(t, g, `{"draw":true}`)
		if v := viewOf(g); !v.Over || !v.Draw || v.Status != "You called a draw. The game is a draw." {
			t.Fatalf("your call: %+v", v)
		}
		same(t, g)
	}

	// Two tablets, at the level of the game: the call waits; "A line fits" gives the turn back, with a note,
	// and no second call on that turn; "Show me a line", then "Agree", ends it.
	h, _ := load(saved)
	g = h.(*state)
	g.Linked = true
	act(t, g, `{"draw":true}`)
	if v := viewOf(g); v.Over || !v.Called || v.CanCall || !strings.Contains(v.Status, "calls a draw") {
		t.Fatalf("a call on two tablets: %+v", v)
	}
	same(t, g)
	for _, a := range []string{`{"draw":true}`, `{"pen":[500,500]}`, `{"lift":true}`, `{"pen":[500,500],"start":true}`} {
		if g.Act(json.RawMessage(a)) == nil {
			t.Errorf("while a call waits: %s taken", a)
		}
	}
	act(t, g, `{"fits":true}`)
	if v := viewOf(g); v.Over || v.Called || v.CanCall || !v.Fits || v.Show || v.Note != nFits {
		t.Fatalf("after a line fits: %+v", v)
	}
	same(t, g)
	before, _ := g.Save()
	if err := g.Act(json.RawMessage(`{"draw":true}`)); err == nil || err.Error() != nOneCall {
		t.Fatalf("a second call: %v, want %q", err, nOneCall)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatal("a refused second call changed the game")
	}
	act(t, g, `{"show":true}`)
	if v := viewOf(g); v.Over || !v.Fits || !v.Show || v.CanCall || v.Note != "" || !strings.Contains(v.Status, "asks to see the line") {
		t.Fatalf("after show me a line: %+v", v)
	}
	same(t, g)
	for _, a := range []string{`{"show":true}`, `{"draw":true}`, `{"fits":true}`} {
		if g.Act(json.RawMessage(a)) == nil {
			t.Errorf("while the line is asked for: %s taken", a)
		}
	}
	act(t, g, `{"agree":true}`)
	if v := viewOf(g); !v.Over || !v.Draw || v.Called || !strings.HasSuffix(v.Status, " agreed: a draw.") {
		t.Fatalf("after agree: %+v", v)
	}
	same(t, g)
}

// matchAt: a match on two tablets whose game is the save b of a game of two (made linked).
func matchAt(t *testing.T, b []byte, dots int) *duotest.Match {
	t.Helper()
	var o map[string]any
	if err := json.Unmarshal(b, &o); err != nil {
		t.Fatal(err)
	}
	o["linked"] = true
	game, _ := json.Marshal(o)
	s := fmt.Sprintf(`{"duo":{"opts":{"dots":%d,"linked":true,"mode":"two"},"swap":false,"wins":[0,0],"draws":0,"again":[false,false]},"game":%s}`, dots, game)
	def := Def()
	g, err := def.Load([]byte(s))
	if err != nil {
		t.Fatalf("load the match: %v", err)
	}
	m := &duotest.Match{T: t, Def: def, G: g.(kit.Seated)}
	m.Check()
	return m
}

// TestDrawSeats: hostile seats around a call for a draw on two tablets: a call by the wrong seat, in the
// wrong state, twice; an answer without a call, by the caller; each refused and changing nothing. Then the
// right seats: the call, "A line fits", no second call, "Show me a line" (only by the caller, once), "Agree" by
// the other seat: a draw for both seats.
func TestDrawSeats(t *testing.T) {
	try := func(m *duotest.Match, seat int, a string, ok bool) {
		t.Helper()
		before, _ := m.G.(kit.Game).Save()
		err := m.G.ActFor(seat, json.RawMessage(a))
		m.Check()
		after, _ := m.G.(kit.Game).Save()
		switch {
		case ok && err != nil:
			t.Fatalf("seat %d %s: %v", seat, a, err)
		case !ok && err == nil:
			t.Fatalf("seat %d %s was taken", seat, a)
		case !ok && string(before) != string(after):
			t.Fatalf("seat %d %s: refused, but the match changed", seat, a)
		}
	}
	// On open paper: no call, no answer.
	m := duotest.New(t, Def(), `{"mode":"linked","dots":3}`)
	a := m.Mover()
	for _, x := range []string{`{"draw":true}`, `{"agree":true}`, `{"fits":true}`, `{"draw":true,"agree":true}`, `{"draw":false}`, `{"start":true}`} {
		try(m, a, x, false)
		try(m, 1-a, x, false)
	}
	// Without room.
	g := roomless(t)
	b, _ := g.Save()
	m = matchAt(t, b, g.Dots)
	a = m.Mover()
	try(m, 1-a, `{"draw":true}`, false) // the wrong seat
	try(m, a, `{"agree":true}`, false)  // an answer without a call
	try(m, 1-a, `{"agree":true}`, false)
	try(m, 1-a, `{"fits":true}`, false)
	try(m, a, `{"draw":true}`, true)
	if m.Mover() != 1-a {
		t.Fatal("the call does not wait for the other seat")
	}
	try(m, a, `{"draw":true}`, false) // twice
	try(m, a, `{"agree":true}`, false)
	try(m, a, `{"fits":true}`, false) // the caller answers itself
	try(m, a, `{"pen":[500,500]}`, false)
	try(m, 1-a, `{"draw":true}`, false)
	try(m, 1-a, `{"pen":[500,500]}`, false)
	try(m, 1-a, `{"undo":true}`, false)
	m.Reload()
	try(m, 1-a, `{"fits":true}`, true)
	if m.Mover() != a {
		t.Fatal("after a line fits the caller does not move")
	}
	try(m, 1-a, `{"agree":true}`, false)
	try(m, a, `{"draw":true}`, false) // one call a turn
	try(m, a, `{"agree":true}`, false)
	try(m, 1-a, `{"show":true}`, false) // the wrong seat
	try(m, 1-a, `{"pen":[500,500]}`, false)
	m.Reload()
	try(m, a, `{"show":true}`, true)
	if m.Mover() != 1-a {
		t.Fatal("after show me a line the other seat does not move")
	}
	try(m, a, `{"show":true}`, false) // twice, and by the wrong seat
	try(m, 1-a, `{"show":true}`, false)
	try(m, a, `{"agree":true}`, false)
	try(m, a, `{"pen":[500,500]}`, false)
	try(m, 1-a, `{"draw":true}`, false)
	try(m, 1-a, `{"fits":true}`, false)
	try(m, 1-a, `{"undo":true}`, false)
	m.Reload()
	try(m, 1-a, `{"agree":true}`, true)
	for s := range 2 {
		if _, p := m.View(s); !p.Over || p.Result != "draw" {
			t.Fatalf("seat %d after agree: %+v", s, p)
		}
	}
	try(m, a, `{"draw":true}`, false)
	try(m, 1-a, `{"agree":true}`, false)
	m.Reload()
}

// TestDrawSaves: hostile saves of the new fields: a call off two tablets, on paper with room, with a line on
// its way or with an agreed draw; an agreed draw on paper with room, or on the tablet's turn; linked off the
// mode of two; "fits" and "show" (N5) off two tablets, on paper with room, with a call or a draw, show without
// fits; "stuck" (M1) off the tablet's turn at no room. Each is refused. An old save without them loads.
func TestDrawSaves(t *testing.T) {
	g := roomless(t)
	b, _ := g.Save()
	fresh, _ := newState(t, `{"mode":"two","dots":3}`).Save()
	edit := func(src []byte, f func(o map[string]any)) []byte {
		var o map[string]any
		_ = json.Unmarshal(src, &o)
		f(o)
		out, _ := json.Marshal(o)
		return out
	}
	good := []func(o map[string]any){
		func(o map[string]any) { o["linked"], o["call"] = true, true },
		func(o map[string]any) { o["agreed"] = true },
		func(o map[string]any) { o["linked"], o["agreed"] = true, true },
		func(o map[string]any) { o["mode"], o["human"], o["agreed"] = "tablet", len(g.Lines)%2+1, true },
		func(o map[string]any) { o["linked"], o["fits"] = true, true },
		func(o map[string]any) { o["linked"], o["fits"], o["show"] = true, true, true },
		func(o map[string]any) {
			o["linked"], o["fits"], o["draft"], o["pieces"] = true, true, []int{500, 500}, 1
		},
		func(o map[string]any) { o["mode"], o["human"], o["stuck"] = "tablet", 2-len(g.Lines)%2, true },
	}
	for i, f := range good {
		if _, err := load(edit(b, f)); err != nil {
			t.Errorf("good save %d refused: %v", i, err)
		}
	}
	// A save from before the one call a turn (no "fits") loads as not yet called; a stuck tablet's turn loads
	// as the end, a draw.
	h, err := load(edit(b, func(o map[string]any) { o["linked"] = true }))
	if err != nil {
		t.Fatal(err)
	}
	if v := viewOf(h.(*state)); !v.CanCall || v.Fits || v.Show || v.Over {
		t.Fatalf("an old save on two tablets: %+v", v)
	}
	h, err = load(edit(b, func(o map[string]any) { o["mode"], o["human"], o["stuck"] = "tablet", 2-len(g.Lines)%2, true }))
	if err != nil {
		t.Fatal(err)
	}
	s := h.(*state)
	if v := viewOf(s); !v.Over || !v.Draw || v.CanCall || s.Think() != nil || v.Status != "The tablet finds no line for its turn: a draw." {
		t.Fatalf("a stuck tablet's turn: %+v", v)
	}
	if s.Act(json.RawMessage(`{"draw":true}`)) == nil || s.Act(json.RawMessage(`{"pen":[500,500]}`)) == nil {
		t.Fatal("an act after the stuck end")
	}
	act(t, s, `{"undo":true}`)
	if s.over() || s.Stuck {
		t.Fatal("undo does not take back the stuck end")
	}
	// The game of the rules page, played out, as a game against the tablet with the tablet to move.
	ended, _ := rulesGame(t).Save()
	atEnd := func(o map[string]any) { o["mode"], o["human"], o["level"] = "tablet", 2, 1 }
	if _, err := load(edit(ended, atEnd)); err != nil {
		t.Fatalf("a finished game against the tablet: %v", err)
	}
	bad := map[string][]byte{
		"stuck after the last line":  edit(ended, func(o map[string]any) { atEnd(o); o["stuck"] = true }),
		"a fits note nobody gave":    edit(b, func(o map[string]any) { o["note"] = nFits }),
		"a fits note on two tablets": edit(b, func(o map[string]any) { o["linked"], o["note"] = true, nFits }),
		"a call at one tablet":       edit(b, func(o map[string]any) { o["call"] = true }),
		"a call on open paper":       edit(fresh, func(o map[string]any) { o["linked"], o["call"] = true, true }),
		"a call and agreed":          edit(b, func(o map[string]any) { o["linked"], o["call"], o["agreed"] = true, true, true }),
		"a call with a draft": edit(b, func(o map[string]any) {
			o["linked"], o["call"], o["draft"], o["pieces"] = true, true, []int{500, 500}, 1
		}),
		"agreed on open paper":        edit(fresh, func(o map[string]any) { o["agreed"] = true }),
		"agreed with a draft":         edit(b, func(o map[string]any) { o["agreed"], o["draft"], o["pieces"] = true, []int{500, 500}, 1 }),
		"agreed on the tablet's turn": edit(b, func(o map[string]any) { o["mode"], o["human"], o["agreed"] = "tablet", 2-len(g.Lines)%2, true }),
		"linked against the tablet":   edit(fresh, func(o map[string]any) { o["mode"], o["linked"] = "tablet", true }),
		"a call against the tablet":   edit(b, func(o map[string]any) { o["mode"], o["human"], o["call"] = "tablet", len(g.Lines)%2+1, true }),
		"call not a bool":             edit(b, func(o map[string]any) { o["linked"], o["call"] = true, 1 }),
		"a note of no line":           edit(b, func(o map[string]any) { o["note"] = "Agree." }),
		"fits at one tablet":          edit(b, func(o map[string]any) { o["fits"] = true }),
		"fits on open paper":          edit(fresh, func(o map[string]any) { o["linked"], o["fits"] = true, true }),
		"fits and a call":             edit(b, func(o map[string]any) { o["linked"], o["fits"], o["call"] = true, true, true }),
		"fits and agreed":             edit(b, func(o map[string]any) { o["linked"], o["fits"], o["agreed"] = true, true, true }),
		"show without fits":           edit(b, func(o map[string]any) { o["linked"], o["show"] = true, true }),
		"show at one tablet":          edit(b, func(o map[string]any) { o["fits"], o["show"] = true, true }),
		"fits not a bool":             edit(b, func(o map[string]any) { o["linked"], o["fits"] = true, 1 }),
		"show not a bool":             edit(b, func(o map[string]any) { o["linked"], o["fits"], o["show"] = true, true, "yes" }),
		"stuck on a person's turn":    edit(b, func(o map[string]any) { o["mode"], o["human"], o["stuck"] = "tablet", len(g.Lines)%2+1, true }),
		"stuck at one tablet":         edit(b, func(o map[string]any) { o["stuck"] = true }),
		"stuck on open paper":         edit(fresh, func(o map[string]any) { o["mode"], o["human"], o["level"], o["stuck"] = "tablet", 2, 1, true }),
		"stuck and agreed": edit(b, func(o map[string]any) {
			o["mode"], o["human"], o["stuck"], o["agreed"] = "tablet", 2-len(g.Lines)%2, true, true
		}),
		"stuck with a draft": edit(b, func(o map[string]any) {
			o["mode"], o["human"], o["stuck"], o["draft"], o["pieces"] = "tablet", 2-len(g.Lines)%2, true, []int{500, 500}, 1
		}),
		"stuck not a bool": edit(b, func(o map[string]any) { o["mode"], o["human"], o["stuck"] = "tablet", 2-len(g.Lines)%2, 1 }),
	}
	for name, s := range bad {
		if _, err := load(s); err == nil {
			t.Errorf("%s: taken\n%s", name, s)
		}
	}
	if _, err := newGame(json.RawMessage(`{"mode":"tablet","linked":true}`), kit.Rand(1, 2)); err == nil {
		t.Error("new: linked against the tablet taken")
	}
}

// TestShowLine (N5): after "Show me a line" the other seat draws the turn's line; it counts as the caller's, the
// turn passes on as after any line, and a call is open again on a turn where the tablet still finds no line.
func TestShowLine(t *testing.T) {
	shown, next, again := 0, 0, 0
	// The drawings without room where the tablet's tight makers find a line the status does not (player.go,
	// rescue): seeds 11, 25 and 79 of seeds 1 to 300 (79 with a call again). Rescue has no step budget, only a
	// deadline, and a seed without a line costs it whole; so the test takes the seeds with a line, and the
	// deadline is a guard: alone on this machine the slowest find took 0.5 s (2026-12-12).
	for _, seed := range []uint64{11, 25, 79} {
		g := noRoomOf(t, seed, 3+int(seed%3))
		if g == nil {
			t.Fatalf("seed %d: no drawing without room", seed)
		}
		l, ok := rescue(context.Background(), g.p, 1, rand.New(rand.NewPCG(seed, 9)), time.Now().Add(time.Minute))
		if !ok {
			t.Fatalf("seed %d: rescue found no line", seed)
		}
		shown++
		switch showLine(t, g, penOf(l)) {
		case "next":
			next++
		case "again":
			next++
			again++
		}
	}
	t.Logf("%d shown lines, %d games went on, %d with a call again", shown, next, again)
	if shown < 3 || again == 0 {
		t.Fatalf("too few cases: %d shown lines, %d games went on, %d with a call again", shown, next, again)
	}
}

// showLine plays a call, "A line fits", "Show me a line" and the other seat's raw line on two tablets, and checks
// the result; it says "over", "next" (the game goes on) or "again" (it goes on, and a call is open again).
func showLine(t *testing.T, g *state, raw []pt) string {
	t.Helper()
	b, _ := g.Save()
	m := matchAt(t, b, g.Dots)
	seen := func(seat int) view {
		vb, _ := m.View(seat)
		var w view
		if err := json.Unmarshal(vb, &w); err != nil {
			t.Fatal(err)
		}
		return w
	}
	a, n := m.Mover(), len(g.Lines)
	side := seen(a).Turn
	acts := []string{`{"draw":true}`, `{"fits":true}`, `{"show":true}`}
	acts = append(append(acts, pieces(raw)...), `{"lift":true}`)
	for i, x := range acts {
		seat := 1 - a
		if i == 0 || i == 2 {
			seat = a
		}
		if err := m.G.ActFor(seat, json.RawMessage(x)); err != nil {
			t.Fatalf("seat %d %s: %v", seat, x, err)
		}
		m.Check()
	}
	w := seen(1 - a)
	if len(w.Pend) == 0 || w.Note != "" {
		t.Fatalf("the shown line is not judged good: note %q", w.Note)
	}
	k := w.Spots[0]
	if err := m.G.ActFor(1-a, json.RawMessage(fmt.Sprintf(`{"done":[%d,%d]}`, w.Pend[2*k], w.Pend[2*k+1]))); err != nil {
		t.Fatal(err)
	}
	m.Check()
	m.Reload()
	w = seen(a)
	if len(w.Lines) != n+1 || w.Fits || w.Show || w.Called {
		t.Fatalf("after the shown line: %d lines (%d before), fits %v, show %v, called %v", len(w.Lines), n, w.Fits, w.Show, w.Called)
	}
	if w.Over {
		if w.Winner != side {
			t.Fatalf("the shown line ended the game: winner %d, the caller's side %d", w.Winner, side)
		}
		return "over"
	}
	if m.Mover() != 1-a || w.Turn == side {
		t.Fatalf("after the shown line: mover %d, turn %d (the caller was seat %d, side %d)", m.Mover(), w.Turn, a, side)
	}
	if !w.NoRoom {
		return "next"
	}
	if !w.CanCall {
		t.Fatal("no call on the next turn without room")
	}
	if err := m.G.ActFor(1-a, json.RawMessage(`{"draw":true}`)); err != nil {
		t.Fatalf("the next turn's call: %v", err)
	}
	return "again"
}

// TestStartPiece (M3): a piece with start drops a line left unfinished (a seat that went away mid-line on two
// tablets), so the next lift judges only the new stroke.
func TestStartPiece(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked","dots":3}`)
	a := m.Mover()
	for _, x := range []string{`{"pen":[100,100,120,120]}`, `{"pen":[140,140]}`} {
		if err := m.G.ActFor(a, json.RawMessage(x)); err != nil {
			t.Fatal(err)
		}
	}
	m.Reload() // the seat comes back
	acts := startLine()
	acts[0] = strings.Replace(acts[0], `{"pen":`, `{"start":true,"pen":`, 1)
	for _, x := range acts {
		if err := m.G.ActFor(a, json.RawMessage(x)); err != nil {
			t.Fatal(err)
		}
	}
	var w view
	v, _ := m.View(a)
	_ = json.Unmarshal(v, &w)
	if len(w.Pend) == 0 || w.Note != "" {
		t.Fatalf("the new stroke after an unfinished one: %s", v)
	}
	if err := m.G.ActFor(a, json.RawMessage(`{"start":true,"lift":true}`)); err == nil {
		t.Fatal("start without a piece taken")
	}
}

// TestStatusMemo (M4): a pen piece on two tablets loads the save again on each tablet; the search for the
// status runs once per drawing, not once per piece. Times of a load: the first, then with one more piece.
func TestStatusMemo(t *testing.T) {
	g := tightGame(t)
	b, _ := g.Save()
	var o map[string]any
	_ = json.Unmarshal(b, &o)
	statuses.Lock()
	clear(statuses.m)
	before := statuses.searches
	statuses.Unlock()
	var first, rest time.Duration
	for i := range 20 {
		o["draft"], o["pieces"] = []int{500, 500 + i}, 1
		s, _ := json.Marshal(o)
		begin := time.Now()
		if _, err := load(s); err != nil {
			t.Fatal(err)
		}
		if d := time.Since(begin); i == 0 {
			first = d
		} else {
			rest = max(rest, d)
		}
	}
	statuses.Lock()
	n := statuses.searches - before
	statuses.Unlock()
	t.Logf("a load of a tight drawing of %d lines: first %v, with another draft at most %v; %d searches",
		len(g.Lines), first, rest, n)
	lines, _ := o["lines"].([]any)
	if n > len(lines)+1 {
		t.Fatalf("%d searches for 20 loads of one drawing", n)
	}
}

// TestMemoKey (review AM, L2): two drawings that differ only in where one new dot sits on its line, or in one
// point of a line, are two drawings to the status memo.
func TestMemoKey(t *testing.T) {
	p := tightGame(t).p.clone()
	key := p.memoKey()
	last := len(p.lines) - 1
	p.lines[last].K++
	if p.memoKey() == key {
		t.Fatal("another place of the new dot, the same key")
	}
	p.lines[last].K--
	pts := append([]pt(nil), p.lines[last].P...)
	pts[len(pts)/2].X++
	p.lines[last].P = pts
	if p.memoKey() == key {
		t.Fatal("another point of a line, the same key")
	}
}

// TestCatchFree (M1): a line started between a full dot and a free one is caught by the free one.
func TestCatchFree(t *testing.T) {
	p := &pos{dots: []pt{{500, 500}, {534, 500}, {534, 800}}, ends: []int{3, 0, 0}}
	for _, q := range []pt{{510, 500}, {515, 505}, {500, 520}} {
		if d := p.catch(q); d != 1 {
			t.Errorf("%v: caught by dot %d, want the free dot 1", q, d)
		}
	}
	if d := p.catch(pt{500, 470}); d != 1 {
		t.Errorf("the free dot within Catch, a full one nearer: dot %d", d)
	}
	r := rand.New(rand.NewPCG(1, 1))
	if _, _, why := p.lift(shaky(r, pt{512, 500}, pt{534, 650}, pt{534, 800}), Normal); why == rFull {
		t.Errorf("the line from beside the full dot: %s", why)
	}
	p.ends[1] = 3
	if d := p.catch(pt{510, 500}); d != 0 {
		t.Errorf("two full dots: caught by %d, want the nearest 0", d)
	}
}

// TestAnyStop (review AN, L1): the tablet's last tries look at the clock between two tries of one step. A
// stopped step makes its first try and no more, and asks the clock once.
func TestAnyStop(t *testing.T) {
	g := roomless(t)
	m := g.p.maker(g.p.topo(), g.ds)
	asked := 0
	for seed := uint64(1); seed <= 10; seed++ {
		for _, v := range m.moves() {
			before := asked
			one, ok1 := m.any(v, rand.New(rand.NewPCG(seed, 9)), 1)
			got, ok := m.anyStop(v, rand.New(rand.NewPCG(seed, 9)), 3, func() bool { asked++; return true })
			if ok != ok1 || fmt.Sprint(one.P) != fmt.Sprint(got.P) {
				t.Fatalf("seed %d: a stopped step of three tries is not its first try", seed)
			}
			if asked-before > 1 {
				t.Fatalf("seed %d: a stopped step asked the clock %d times", seed, asked-before)
			}
		}
	}
	if asked == 0 {
		t.Fatal("no step came to a second try: the stop was never asked")
	}
}

// TestShowPend (review AN, L3): while a judged line waits for its new dot, "Show me a line" is refused; and an
// agree in show clears the line of the side that was drawing it, on its way or waiting for its dot.
func TestShowPend(t *testing.T) {
	var b []byte
	var raw []pt
	dots := 0
	// Seed 11: the first drawing without room where rescue finds a line (0.4 s alone, 2026-12-12); a seed without
	// a line would cost the whole deadline, which is a guard.
	for _, seed := range []uint64{11} {
		g := noRoomOf(t, seed, 3+int(seed%3))
		if g == nil || g.over() {
			continue
		}
		r := rand.New(rand.NewPCG(seed, 3))
		if l, ok := rescue(context.Background(), g.p, 1, r, time.Now().Add(time.Minute)); ok {
			raw, dots = penOf(l), g.Dots
			b, _ = g.Save()
		}
	}
	if raw == nil {
		t.Fatal("no drawing without room that still takes a line")
	}
	saved := func(m *duotest.Match) map[string]any {
		t.Helper()
		sb, _ := m.G.(kit.Game).Save()
		var o struct {
			Game map[string]any `json:"game"`
		}
		if err := json.Unmarshal(sb, &o); err != nil || o.Game == nil {
			t.Fatalf("the match's save: %v", err)
		}
		return o.Game
	}
	act := func(m *duotest.Match, seat int, a string, ok bool) {
		t.Helper()
		err := m.G.ActFor(seat, json.RawMessage(a))
		m.Check()
		if ok != (err == nil) {
			t.Fatalf("seat %d %s: taken %v, want %v (%v)", seat, a, err == nil, ok, err)
		}
	}
	stroke := func(m *duotest.Match, seat int, lift bool) {
		t.Helper()
		ps := pieces(raw)
		ps[0] = strings.Replace(ps[0], "{", `{"start":true,`, 1)
		if lift {
			ps = append(ps, `{"lift":true}`)
		}
		for _, p := range ps {
			act(m, seat, p, true)
		}
	}
	// The caller's own line waits for its dot: no "Show me a line" now.
	m := matchAt(t, b, dots)
	a := m.Mover()
	act(m, a, `{"draw":true}`, true)
	act(m, 1-a, `{"fits":true}`, true)
	stroke(m, a, true)
	if saved(m)["pend"] == nil {
		t.Fatalf("the caller's line was not taken: %v", saved(m)["note"])
	}
	act(m, a, `{"show":true}`, false)
	if o := saved(m); o["pend"] == nil || o["show"] == true {
		t.Fatalf("a refused show changed the game: pend %v show %v", o["pend"], o["show"])
	}
	// In show, the other side agrees with its line on the way, or waiting for its dot: the line goes.
	for _, lift := range []bool{false, true} {
		m = matchAt(t, b, dots)
		a = m.Mover()
		act(m, a, `{"draw":true}`, true)
		act(m, 1-a, `{"fits":true}`, true)
		act(m, a, `{"show":true}`, true)
		stroke(m, 1-a, lift)
		o := saved(m)
		if d, _ := o["draft"].([]any); lift && o["pend"] == nil || !lift && len(d) == 0 {
			t.Fatalf("lift %v: the shown line is not there: pend %v draft %v", lift, o["pend"], o["draft"])
		}
		act(m, 1-a, `{"agree":true}`, true)
		o = saved(m)
		if d, _ := o["draft"].([]any); o["pend"] != nil || len(d) != 0 {
			t.Fatalf("lift %v: after the agree a line is left: pend %v draft %v", lift, o["pend"], o["draft"])
		}
		for s := range 2 {
			if _, p := m.View(s); !p.Over || p.Result != "draw" {
				t.Fatalf("lift %v, seat %d after agree: %+v", lift, s, p)
			}
		}
		m.Reload()
	}
}
