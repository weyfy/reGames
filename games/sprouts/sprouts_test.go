package sprouts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"math/rand/v2"
	"strings"
	"testing"

	"gamespaper/kit"
)

func newState(t testing.TB, opts string) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(1, 2))
	if err != nil {
		t.Fatalf("new %s: %v", opts, err)
	}
	return g.(*state)
}

func act(t testing.TB, g *state, a string) {
	t.Helper()
	if err := g.Act(json.RawMessage(a)); err != nil {
		t.Fatalf("%.80s: %v", a, err)
	}
}

// pieces: a hand's line as the page sends it: pen pieces of at most MaxPiece points.
func pieces(raw []pt) []string {
	var out []string
	for i := 0; i < len(raw); i += MaxPiece {
		b, _ := json.Marshal(map[string][]int{"pen": flat(raw[i:min(len(raw), i+MaxPiece)])})
		out = append(out, string(b))
	}
	return out
}

// hand: a line of the maker as a hand would draw it (trace).
func hand(l line) []pt { return trace(l) }

// draw sends a hand's line and lifts the pen; it gives the note (the refusal) or "".
func draw(t testing.TB, g *state, raw []pt) string {
	t.Helper()
	for _, a := range pieces(raw) {
		act(t, g, a)
	}
	act(t, g, `{"lift":true}`)
	return g.Note
}

// done puts the new dot of the judged line where it is now.
func done(t testing.TB, g *state) {
	t.Helper()
	q := g.pend.P[g.Pend.K]
	act(t, g, fmt.Sprintf(`{"done":[%d,%d]}`, q.X, q.Y))
}

// same: save, load and save again give the same bytes, and the loaded game the same view.
func same(t testing.TB, g *state) {
	t.Helper()
	b, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	h, err := load(b)
	if err != nil {
		t.Fatalf("load: %v\n%s", err, b)
	}
	c, _ := h.Save()
	v1, _ := json.Marshal(g.View())
	v2, _ := json.Marshal(h.View())
	if !bytes.Equal(b, c) || !bytes.Equal(v1, v2) {
		t.Fatalf("save, load, save differ:\n%s\n%s\n%s\n%s", b, c, v1, v2)
	}
}

// TestTwoDots: the game of two dots on the rules page, drawn by hand through the actions: a straight line, a
// refused line, a loop, …, to the end. Each step survives save and load.
func TestTwoDots(t *testing.T) {
	r := rand.New(rand.NewPCG(9, 9))
	g := newState(t, `{"mode":"two","dots":2}`)
	same(t, g)
	steps := []struct {
		via  []pt
		note string
	}{
		{[]pt{{330, 500}, {670, 500}}, ""},                                         // 1: 0 to 1, new dot 2 in the middle
		{[]pt{{330, 500}, {330, 300}, {420, 560}, {670, 300}, {670, 500}}, rCross}, // crosses line 1: refused, the same player again
		{[]pt{{330, 500}, {330, 300}, {670, 300}, {670, 500}}, ""},                 // 2: 0 to 1 over the top: a ring with dot 2 inside it
		{[]pt{{500, 500}, {500, 410}}, rEnd},                                       // ends on no dot
		{[]pt{{330, 500}, {330, 700}, {670, 700}, {670, 500}}, ""},                 // 3: 0 to 1 below (0 and 1 are full now)
		{[]pt{{330, 500}, {420, 620}, {500, 700}}, rFull},                          // dot 0 has three lines
		{nil, ""}, // 4: dot 2 straight up to dot 3 (the top line's new dot), inside the top ring
	}
	for i, s := range steps {
		before := len(g.Lines)
		if s.via == nil {
			s.via = []pt{g.p.dots[2], g.p.dots[3]}
		}
		note := draw(t, g, shaky(r, s.via...))
		if note != s.note {
			t.Fatalf("step %d: note %q, want %q", i, note, s.note)
		}
		same(t, g)
		if note == "" {
			done(t, g)
			if len(g.Lines) != before+1 {
				t.Fatalf("step %d: no line", i)
			}
		}
		same(t, g)
	}
	// Now 0 to 3 are full. Dot 4 (below) and dot 5 (on line 4) have one free end each, and no region holds
	// both: the game is over after four lines, and the second player drew the last one. (Should the dots
	// land otherwise, the game goes on with any lines until no move is left.)
	for n := 0; !g.over(); n++ {
		if n > 20 {
			t.Fatal("the game does not end")
		}
		l, ok := anyLine(g.p, g.ds, r)
		if !ok {
			t.Fatal("no line, yet the game is not over")
		}
		if note := draw(t, g, hand(l)); note != "" {
			continue
		}
		done(t, g)
		same(t, g)
	}
	if len(g.Lines) != 4 { // the game on the rules page
		t.Errorf("%d lines, the rules page tells 4", len(g.Lines))
	}
	if len(g.Lines) > maxLines(2) || g.st != Done {
		t.Fatalf("%d lines, status %d", len(g.Lines), g.st)
	}
	v := g.View().(view)
	if v.Winner != (len(g.Lines)-1)%2 || v.Turn != -1 || !strings.Contains(v.Status, "drew the last line") {
		t.Fatalf("the end: %+v", v)
	}
	if err := g.Act(json.RawMessage(`{"pen":[1,1]}`)); err == nil {
		t.Fatal("a line after the end")
	}
}

// TestDoneOnTheLine: the new dot sits on a spot of the judged line, nowhere else; Done needs a line.
func TestDoneOnTheLine(t *testing.T) {
	r := rand.New(rand.NewPCG(4, 4))
	g := newState(t, `{"mode":"two","dots":2}`)
	if err := g.Act(json.RawMessage(`{"done":[500,500]}`)); err == nil {
		t.Fatal("Done without a line")
	}
	if err := g.Act(json.RawMessage(`{"lift":true}`)); err == nil {
		t.Fatal("a lift without a line")
	}
	draw(t, g, shaky(r, pt{330, 500}, pt{670, 500}))
	for _, a := range []string{`{"done":[500,560]}`, `{"done":[330,500]}`, `{"done":[-1,500]}`, `{"done":[500]}`,
		`{"done":[500,500,500,500]}`, `{"done":"x"}`, `{"pen":[400,400]}`, `{"done":[1,1],"undo":true}`} {
		before, _ := g.Save()
		if err := g.Act(json.RawMessage(a)); err == nil {
			t.Errorf("%s taken", a)
		}
		if after, _ := g.Save(); !bytes.Equal(before, after) {
			t.Errorf("%s changed the game", a)
		}
	}
	// The last spot is taken: the dot slid along the line.
	k := g.spots[len(g.spots)-1]
	q := g.pend.P[k]
	act(t, g, fmt.Sprintf(`{"done":[%d,%d]}`, q.X, q.Y))
	if g.p.dots[2] != q || g.Lines[0].K != k {
		t.Fatalf("the new dot at %v, want %v", g.p.dots[2], q)
	}
	same(t, g)
}

// TestUndo: undo takes back a judged line without its dot, then the last line; against the tablet back to the
// player's own turn.
func TestUndo(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 5))
	g := newState(t, `{"mode":"two","dots":3}`)
	draw(t, g, shaky(r, pt{500, 280}, pt{691, 610}))
	act(t, g, `{"undo":true}`)
	if g.Pend != nil || len(g.Lines) != 0 {
		t.Fatal("undo of a judged line")
	}
	draw(t, g, shaky(r, pt{500, 280}, pt{691, 610}))
	done(t, g)
	act(t, g, `{"undo":true}`)
	if len(g.Lines) != 0 || len(g.p.dots) != 3 || g.p.free(0) != 3 {
		t.Fatal("undo of a line")
	}
	if err := g.Act(json.RawMessage(`{"undo":true}`)); err == nil {
		t.Fatal("undo of nothing")
	}
	// Against the tablet: the player draws, the tablet answers, undo takes back both.
	g = newState(t, `{"mode":"tablet","dots":3,"human":1}`)
	draw(t, g, shaky(r, pt{500, 280}, pt{691, 610}))
	done(t, g)
	think(t, g)
	if len(g.Lines) != 2 {
		t.Fatal("the tablet did not draw")
	}
	same(t, g)
	act(t, g, `{"undo":true}`)
	if len(g.Lines) != 0 {
		t.Fatalf("%d lines after undo", len(g.Lines))
	}
	if err := g.Act(json.RawMessage(`{"lift":true}`)); err == nil {
		t.Fatal("lift without a line")
	}
}

// think runs the tablet's turn at once.
func think(t testing.TB, g *state) {
	t.Helper()
	f := g.Think()
	if f == nil {
		t.Fatal("the tablet does not think")
	}
	saved := Pause
	Pause = 0
	defer func() { Pause = saved }()
	apply := f(t.Context())
	if apply == nil {
		t.Fatal("the tablet found no line")
	}
	apply()
}

// TestTabletWaits: the player can not draw for the tablet; the tablet does not think on the player's turn.
func TestTabletWaits(t *testing.T) {
	g := newState(t, `{"mode":"tablet","dots":2,"human":2}`)
	if err := g.Act(json.RawMessage(`{"pen":[330,500]}`)); err == nil {
		t.Fatal("the player drew on the tablet's turn")
	}
	think(t, g)
	if g.Think() != nil {
		t.Fatal("the tablet thinks on the player's turn")
	}
	same(t, g)
}

// TestOptions: bad options are refused.
func TestOptions(t *testing.T) {
	for _, o := range []string{`{"dots":1}`, `{"dots":6}`, `{"dots":"3"}`, `{"mode":"linked2"}`, `{"level":4}`,
		`{"level":0}`, `{"human":3}`, `{"x":1}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("%s taken", o)
		}
	}
	for n := MinDots; n <= MaxDots; n++ {
		g := newState(t, fmt.Sprintf(`{"mode":"two","dots":%d}`, n))
		if len(g.p.dots) != n || g.over() {
			t.Fatalf("%d dots", n)
		}
	}
}

// TestPieceBounds: a piece holds at most MaxPiece points on the paper; a line at most MaxPieces pieces and
// MaxRaw points.
func TestPieceBounds(t *testing.T) {
	g := newState(t, `{"mode":"two","dots":2}`)
	big := make([]int, 2*(MaxPiece+1))
	for _, a := range []string{`{"pen":[]}`, `{"pen":[1]}`, `{"pen":[1,1001]}`, `{"pen":[-1,1]}`, `{"pen":[1.5,1]}`,
		`{"pen":` + strings.ReplaceAll(fmt.Sprint(big), " ", ",") + `}`, `{"pen":null}`, `{"lift":false}`, `{}`} {
		if err := g.Act(json.RawMessage(a)); err == nil {
			t.Errorf("%.40s taken", a)
		}
	}
	for i := 0; i < MaxPieces; i++ {
		act(t, g, `{"pen":[330,500]}`)
	}
	if err := g.Act(json.RawMessage(`{"pen":[330,500]}`)); err == nil {
		t.Fatal("a line in more than MaxPieces pieces")
	}
	act(t, g, `{"undo":true}`)
	full := make([]pt, MaxPiece)
	for i := 0; len(g.Draft)/2+MaxPiece <= MaxRaw; i++ {
		act(t, g, pieces(full)[0])
	}
	if err := g.Act(json.RawMessage(pieces(full)[0])); err == nil {
		t.Fatal("a line of more than MaxRaw points")
	}
	same(t, g)
	act(t, g, `{"lift":true}`)
	if g.Note == "" || len(g.Draft) != 0 {
		t.Fatalf("a scribble at a corner: note %q", g.Note)
	}
}

// hostile: a save of a game in play (three lines, a judged line waiting) and its parts.
func hostileBase(t testing.TB) (*state, map[string]json.RawMessage) {
	r := rand.New(rand.NewPCG(8, 1))
	g := newState(t, `{"mode":"two","dots":2}`)
	for _, via := range [][]pt{{{330, 500}, {670, 500}}, {{330, 500}, {330, 300}, {670, 300}, {670, 500}}} {
		draw(t, g, shaky(r, via...))
		done(t, g)
	}
	draw(t, g, shaky(r, pt{330, 500}, pt{330, 700}, pt{670, 700}, pt{670, 500}))
	b, _ := g.Save()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return g, m
}

// TestHostileSave: a save with one thing wrong is refused: every number and length is checked, every line is
// judged again from the first.
func TestHostileSave(t *testing.T) {
	g, m := hostileBase(t)
	enc := func(v any) json.RawMessage { b, _ := json.Marshal(v); return b }
	lines := g.Lines
	cross := append([]kept(nil), lines...)
	cross[1] = kept{P: flat([]pt{{330, 500}, {340, 520}, {360, 520}, {380, 480}, {400, 480}}), K: 2} // ends on no dot
	moved := append([]kept(nil), lines...)
	moved[0] = kept{P: append([]int(nil), lines[0].P...), K: lines[0].K}
	moved[0].P[5] += 40 // a point of line 1 off its steps
	twice := []kept{lines[0], lines[0]}
	off := append([]kept(nil), lines...)
	off[0] = kept{P: lines[0].P, K: 0}
	tight := append([]kept(nil), lines...)
	tight[0] = kept{P: lines[0].P, K: lines[0].K, T: true}
	edge := append([]kept(nil), lines...)
	edge[0] = kept{P: lines[0].P, K: len(lines[0].P) / 2}
	long := make([]int, 2*(MaxPts+1))
	pend := *g.Pend
	badK := pend
	badK.K = 1
	pendT := pend
	pendT.T = true
	cases := map[string][2]any{
		"mode":         {"mode", "linked"},
		"level":        {"level", 9},
		"human":        {"human", 0},
		"dots 6":       {"dots", 6},
		"dots 1":       {"dots", 1},
		"dots -":       {"dots", -2},
		"lines null":   {"lines", nil},
		"draft null":   {"draft", nil},
		"a crossing":   {"lines", cross},
		"off its step": {"lines", moved},
		"twice":        {"lines", twice},
		"no dot":       {"lines", off},
		"tight":        {"lines", tight},
		"dot on line":  {"lines", edge},
		"long line":    {"lines", []kept{{P: long, K: 3}}},
		"odd line":     {"lines", []kept{{P: []int{330, 500, 670}, K: 1}}},
		"far line":     {"lines", []kept{{P: []int{330, 500, 1670, 500}, K: 1}}},
		"many lines":   {"lines", append(append(append([]kept(nil), lines...), lines...), lines...)},
		"draft odd":    {"draft", []int{1, 2, 3}},
		"draft far":    {"draft", []int{1, 2000}},
		"draft long":   {"draft", make([]int, 2*MaxRaw+2)},
		"pieces":       {"pieces", 1},
		"pieces -":     {"pieces", -1},
		"pend K":       {"pend", badK},
		"pend tight":   {"pend", pendT},
		"pend crosses": {"pend", kept{P: lines[1].P, K: lines[1].K}},
		"note":         {"note", "The line is lovely."},
		"key":          {"more", 1},
	}
	for name, c := range cases {
		w := map[string]json.RawMessage{}
		for k, v := range m {
			w[k] = v
		}
		w[c[0].(string)] = enc(c[1])
		b, _ := json.Marshal(w)
		if _, err := load(b); err == nil {
			t.Errorf("%s: taken", name)
		}
	}
	// Too many lines: refused by their count, before any line is judged again (the bound of a save's work).
	w := map[string]json.RawMessage{}
	for k, v := range m {
		w[k] = v
	}
	w["lines"] = enc(cases["many lines"][1])
	if b, _ := json.Marshal(w); true {
		if _, err := load(b); err == nil || !strings.Contains(err.Error(), "too many lines") {
			t.Errorf("many lines: %v, want the count refused", err)
		}
	}
	// A draft and a judged line at once; a game over with a line on its way.
	w = map[string]json.RawMessage{}
	for k, v := range m {
		w[k] = v
	}
	w["draft"], w["pieces"] = enc([]int{330, 500}), enc(1)
	if b, _ := json.Marshal(w); true {
		if _, err := load(b); err == nil {
			t.Error("draft and judged line: taken")
		}
	}
	b, _ := json.Marshal(m)
	if _, err := load(b); err != nil {
		t.Fatalf("the save itself: %v", err)
	}
	for _, bad := range []string{``, `null`, `[]`, `{"mode":"two"`, strings.Repeat(" ", kit.MaxSave+1)} {
		if _, err := load([]byte(bad)); err == nil {
			t.Errorf("%.20q taken", bad)
		}
	}
}

// FuzzLoad: a save the fuzzer bends is refused or loads into a game that saves itself again the same way.
func FuzzLoad(f *testing.F) {
	g, _ := hostileBase(f)
	b, _ := g.Save()
	f.Add(b)
	h := newState(f, `{"mode":"tablet","dots":4,"level":3,"human":2}`)
	c, _ := h.Save()
	f.Add(c)
	// Without room: one call a turn on two tablets (fits, show), and the tablet's turn found stuck.
	r := roomless(f)
	n := len(r.Lines)
	for _, extra := range []string{`"linked":true,"fits":true`, `"linked":true,"fits":true,"show":true`,
		fmt.Sprintf(`"mode":"tablet","level":1,"human":%d,"stuck":true`, 2-n%2)} {
		d, _ := r.Save()
		var o map[string]json.RawMessage
		_ = json.Unmarshal(d, &o)
		var x map[string]json.RawMessage
		_ = json.Unmarshal([]byte("{"+extra+"}"), &x)
		maps.Copy(o, x)
		d, _ = json.Marshal(o)
		if _, err := load(d); err != nil {
			f.Fatalf("seed %s: %v", extra, err)
		}
		f.Add(d)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		g, err := load(data)
		if err != nil {
			return
		}
		s, err := g.Save()
		if err != nil {
			t.Fatal(err)
		}
		h, err := load(s)
		if err != nil {
			t.Fatalf("a loaded game's save is refused: %v", err)
		}
		s2, _ := h.Save()
		if !bytes.Equal(s, s2) {
			t.Fatal("save, load, save differ")
		}
		_ = g.View()
	})
}
