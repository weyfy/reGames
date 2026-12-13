package draughts

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"gamespaper/kit"
)

// pc: a piece at row r, column c (row 0 at the top; player 1 moves up). v: 1, 2 men; 3, 4 kings.
type pc struct {
	r, c int
	v    int8
}

// board sets up pieces on an empty board of the rules; the set-up position counts once for repetition.
func board(t *testing.T, rules string, turn int8, pieces ...pc) *state {
	t.Helper()
	g := newState(t, `{"mode":"two","rules":"`+rules+`"}`)
	n := g.p.vt().n
	g.p.b = [100]int8{}
	for _, q := range pieces {
		if !g.p.vt().used(q.r*n + q.c) {
			t.Fatalf("%s: square %d,%d is not used", rules, q.r, q.c)
		}
		g.p.b[q.r*n+q.c] = q.v
	}
	g.p.turn = turn
	g.legal = g.p.moves()
	g.reps = map[string]int{g.p.key(): 1}
	return g
}

// rc writes a path as row-column pairs: "63-45" goes from row 6, column 3 to row 4, column 5.
func rc(n int, path []int8) string {
	var s []string
	for _, q := range path {
		s = append(s, fmt.Sprintf("%d%d", int(q)/n, int(q)%n))
	}
	return strings.Join(s, "-")
}

func legalRC(g *state) []string {
	n := g.p.vt().n
	var out []string
	for _, m := range g.legal {
		out = append(out, rc(n, m.path))
	}
	slices.Sort(out)
	return out
}

// playRC plays a move given as row-column pairs.
func playRC(t *testing.T, g *state, s string) {
	t.Helper()
	n := g.p.vt().n
	var path []int
	for _, f := range strings.Split(s, "-") {
		path = append(path, int(f[0]-'0')*n+int(f[1]-'0'))
	}
	if err := g.play(path); err != nil {
		t.Fatalf("%s: %v; legal %v", s, err, legalRC(g))
	}
}

// The rule table of the large board and of Turkish draughts: each case sets up a position and names the legal
// moves (exact), or some that must be there (has) and some that must not (not).
func TestRuleTable(t *testing.T) {
	const L, T = "international", "turkish"
	for _, c := range []struct {
		name, rules string
		turn        int8
		pieces      []pc
		exact       []string
		has, not    []string
	}{
		// The large board.
		{name: "a man steps forward only", rules: L, turn: 1, pieces: []pc{{6, 3, 1}, {0, 1, 2}},
			exact: []string{"63-52", "63-54"}},
		{name: "a black man steps down", rules: L, turn: 2, pieces: []pc{{6, 3, 1}, {0, 1, 2}},
			exact: []string{"01-10", "01-12"}},
		{name: "a man captures backward", rules: L, turn: 1, pieces: []pc{{6, 3, 1}, {7, 4, 2}},
			exact: []string{"63-85"}},
		{name: "a capture is compulsory", rules: L, turn: 1, pieces: []pc{{6, 3, 1}, {5, 4, 2}, {6, 7, 1}},
			exact: []string{"63-45"}},
		{name: "the line that takes the most", rules: L, turn: 1,
			pieces: []pc{{8, 1, 1}, {7, 2, 2}, {6, 7, 1}, {5, 6, 2}, {3, 4, 2}},
			exact:  []string{"67-45-23"}},
		{name: "no king first at an equal count", rules: L, turn: 1,
			pieces: []pc{{9, 0, 3}, {7, 2, 2}, {8, 7, 1}, {7, 6, 2}},
			has:    []string{"90-63", "90-09", "87-65"}},
		{name: "a king flies", rules: L, turn: 1, pieces: []pc{{9, 0, 3}, {0, 1, 2}},
			exact: []string{"90-09", "90-18", "90-27", "90-36", "90-45", "90-54", "90-63", "90-72", "90-81"}},
		{name: "a king captures from afar and lands on any free square", rules: L, turn: 1,
			pieces: []pc{{9, 0, 3}, {6, 3, 2}},
			exact:  []string{"90-09", "90-18", "90-27", "90-36", "90-45", "90-54"}},
		{name: "a king lands where the line goes on", rules: L, turn: 1,
			pieces: []pc{{9, 0, 3}, {6, 3, 2}, {2, 3, 2}},
			exact:  []string{"90-45-01", "90-45-12"}},
		{name: "a taken piece blocks the way back and is not taken twice", rules: L, turn: 1,
			pieces: []pc{{3, 6, 3}, {6, 3, 2}, {1, 8, 2}},
			exact:  []string{"36-09", "36-72", "36-81", "36-90"}},
		{name: "a man passing the far row stays plain", rules: L, turn: 1,
			pieces: []pc{{2, 1, 1}, {1, 2, 2}, {1, 4, 2}},
			exact:  []string{"21-03-25"}},
		// Turkish draughts.
		{name: "a man steps ahead and sideways", rules: T, turn: 1, pieces: []pc{{4, 3, 1}, {0, 0, 2}},
			exact: []string{"43-33", "43-42", "43-44"}},
		{name: "a man captures ahead and sideways, never back or across", rules: T, turn: 1,
			pieces: []pc{{4, 3, 1}, {5, 3, 2}, {3, 4, 2}, {4, 4, 2}},
			exact:  []string{"43-45"}},
		{name: "a king flies along rows and columns", rules: T, turn: 1, pieces: []pc{{7, 0, 3}, {0, 7, 2}},
			exact: []string{"70-00", "70-10", "70-20", "70-30", "70-40", "70-50", "70-60", "70-71", "70-72", "70-73",
				"70-74", "70-75", "70-76", "70-77"}},
		{name: "a king captures from afar and lands on any free square", rules: T, turn: 1,
			pieces: []pc{{7, 0, 3}, {3, 0, 2}, {0, 7, 2}},
			exact:  []string{"70-00", "70-10", "70-20"}},
		{name: "the line that takes the most", rules: T, turn: 1,
			pieces: []pc{{7, 0, 3}, {3, 0, 2}, {1, 2, 2}, {4, 5, 1}, {3, 5, 2}},
			has:    []string{"70-10-13", "70-10-17"}, not: []string{"70-20", "45-25"}},
		{name: "a taken piece leaves at once: the line crosses its square", rules: T, turn: 1,
			pieces: []pc{{6, 3, 3}, {5, 3, 2}, {2, 5, 2}, {4, 6, 2}, {5, 1, 2}},
			has:    []string{"63-23-26-56-50"}},
		{name: "no turn straight back", rules: T, turn: 1, pieces: []pc{{4, 4, 3}, {4, 2, 2}, {4, 6, 2}},
			exact: []string{"44-40", "44-41", "44-47"}},
		{name: "a man on the far row in a capture goes on as a man", rules: T, turn: 1,
			pieces: []pc{{2, 2, 1}, {1, 2, 2}, {0, 3, 2}, {2, 4, 2}},
			exact:  []string{"22-02-04"}},
	} {
		g := board(t, c.rules, c.turn, c.pieces...)
		got := legalRC(g)
		if c.exact != nil {
			want := slices.Clone(c.exact)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("%s (%s): legal %v, want %v", c.name, c.rules, got, want)
			}
		}
		for _, m := range c.has {
			if !slices.Contains(got, m) {
				t.Errorf("%s (%s): %s is missing from %v", c.name, c.rules, m, got)
			}
		}
		for _, m := range c.not {
			if slices.Contains(got, m) {
				t.Errorf("%s (%s): %s is legal: %v", c.name, c.rules, m, got)
			}
		}
	}
}

// Crowning, and the ends of the large and the Turkish board.
func TestBoardsCrownAndEnd(t *testing.T) {
	// The large board: a man passing the far row stays plain; one ending there is crowned.
	g := board(t, "international", 1, pc{2, 1, 1}, pc{1, 2, 2}, pc{1, 4, 2}, pc{0, 9, 2})
	playRC(t, g, "21-03-25")
	if g.p.b[25] != 1 {
		t.Errorf("the man that passed the far row is %d", g.p.b[25])
	}
	g = board(t, "international", 1, pc{2, 1, 1}, pc{1, 2, 2}, pc{0, 9, 2})
	playRC(t, g, "21-03")
	if g.p.b[3] != 3 {
		t.Errorf("the man on the far row is %d, not a king", g.p.b[3])
	}
	// Turkish: a man reaching the far row is crowned, also at the end of a capture along it.
	g = board(t, "turkish", 1, pc{1, 3, 1}, pc{7, 7, 2}, pc{7, 0, 2})
	playRC(t, g, "13-03")
	if g.p.b[3] != 3 {
		t.Errorf("Turkish: the man on the far row is %d", g.p.b[3])
	}
	g = board(t, "turkish", 1, pc{2, 2, 1}, pc{1, 2, 2}, pc{0, 3, 2}, pc{3, 0, 2}, pc{7, 7, 2})
	playRC(t, g, "22-02-04")
	if g.p.b[4] != 3 {
		t.Errorf("Turkish: the man that captured along the far row is %d", g.p.b[4])
	}
	// Turkish: one piece against a king has lost.
	g = board(t, "turkish", 1, pc{7, 7, 3}, pc{3, 7, 2}, pc{0, 0, 2})
	playRC(t, g, "77-27")
	if g.end != "lone" || g.win != 1 {
		t.Errorf("Turkish, one piece against a king: end %q, winner %d", g.end, g.win)
	}
	if !strings.Contains(g.status(), "one piece left against a king") {
		t.Errorf("status: %s", g.status())
	}
	// Turkish: one king against one king is a draw.
	g = board(t, "turkish", 1, pc{7, 7, 3}, pc{3, 7, 2}, pc{0, 0, 4})
	playRC(t, g, "77-27")
	if g.end != "kings" || g.win != 0 {
		t.Errorf("Turkish, king against king: end %q, winner %d", g.end, g.win)
	}
	// One piece against men only plays on.
	g = board(t, "turkish", 1, pc{6, 7, 1}, pc{6, 0, 1}, pc{5, 7, 2}, pc{0, 0, 2})
	playRC(t, g, "67-47")
	if g.over() {
		t.Errorf("Turkish, one man against a man: the game ended (%s)", g.end)
	}
	// The large board: 25 moves each of kings only, no capture, is a draw; a man's move starts the count again.
	g = board(t, "international", 1, pc{9, 0, 3}, pc{0, 1, 4})
	g.quiet = 48
	playRC(t, g, "90-81")
	if g.over() {
		t.Fatal("the large board ended after 49 quiet turns")
	}
	playRC(t, g, "01-10")
	if g.end != "quiet" || !strings.Contains(g.status(), "25 moves each") {
		t.Errorf("the large board after 50 quiet turns: end %q, %s", g.end, g.status())
	}
	g = board(t, "international", 1, pc{9, 0, 3}, pc{0, 1, 4}, pc{6, 3, 1})
	g.quiet = 49
	playRC(t, g, "63-52")
	if g.over() || g.quiet != 0 {
		t.Errorf("a man's move: end %q, quiet %d", g.end, g.quiet)
	}
	// The same position three times with the same side to move is a draw.
	g = board(t, "international", 1, pc{9, 0, 3}, pc{0, 1, 4})
	for i, s := range []string{"90-81", "01-10", "81-90", "10-01", "90-81", "01-10", "81-90", "10-01"} {
		if g.over() {
			t.Fatalf("over after %d turns: %s", i, g.end)
		}
		playRC(t, g, s)
	}
	if g.end != "repeat" {
		t.Errorf("three times the same position: end %q", g.end)
	}
	// Turkish, two pieces each (a king and a man, so no lone piece): the same two draws.
	turk := func() *state {
		return board(t, "turkish", 1, pc{7, 0, 3}, pc{5, 6, 1}, pc{0, 1, 4}, pc{2, 6, 2})
	}
	g = turk()
	g.quiet = 48
	playRC(t, g, "70-60")
	if g.over() {
		t.Fatal("Turkish ended after 49 quiet turns")
	}
	playRC(t, g, "01-11")
	if g.end != "quiet" || !strings.Contains(g.status(), "25 moves each") {
		t.Errorf("Turkish after 50 quiet turns: end %q, %s", g.end, g.status())
	}
	g = turk()
	for i, s := range []string{"70-60", "01-11", "60-70", "11-01", "70-60", "01-11", "60-70", "11-01"} {
		if g.over() {
			t.Fatalf("Turkish over after %d turns: %s", i, g.end)
		}
		playRC(t, g, s)
	}
	if g.end != "repeat" {
		t.Errorf("Turkish, three times the same position: end %q", g.end)
	}
}

// The start positions of the two new boards.
func TestBoardsStart(t *testing.T) {
	for _, c := range []struct {
		rules string
		men   int
	}{{"international", 20}, {"turkish", 16}} {
		g := newState(t, `{"mode":"two","rules":"`+c.rules+`"}`)
		for s := int8(1); s <= 2; s++ {
			if m, k := g.p.count(s); m != c.men || k != 0 {
				t.Errorf("%s side %d: %d men, %d kings", c.rules, s, m, k)
			}
		}
		v := g.View().(view)
		if n := g.p.vt().n; v.Size != n || len(v.Cells) != n*n {
			t.Errorf("%s: view of size %d with %d cells", c.rules, v.Size, len(v.Cells))
		}
	}
	g := newState(t, `{"mode":"two","rules":"turkish"}`)
	for c := 0; c < 8; c++ {
		if g.p.b[8+c] != 2 || g.p.b[16+c] != 2 || g.p.b[40+c] != 1 || g.p.b[48+c] != 1 || g.p.b[c] != 0 || g.p.b[56+c] != 0 {
			t.Fatalf("Turkish start, column %d: %v", c, g.p.b[:64])
		}
	}
}

// A save of the old format (made with the game before the large boards came, 41 turns each) loads to the same
// position: German and English rules.
func TestOldSaveLoads(t *testing.T) {
	for _, c := range []struct {
		save  string
		board [64]int8
		turn  int8
		quiet int
	}{
		{`{"mode":"tablet","level":3,"human":1,"rules":"german","plies":[[46,39],[23,30],[44,37],[30,44],[53,35],[21,30],[39,21],[14,28],[35,21],[12,30],[42,35],[17,26],[35,17],[10,24],[40,33],[24,42],[49,35],[3,10],[56,49],[8,17],[51,42],[30,37],[55,46],[37,55],[49,40],[17,24],[40,33],[10,17],[58,49],[5,12],[49,40],[19,26],[33,19,5],[1,8],[5,19],[7,14],[40,33],[14,23],[19,26],[23,30],[35,28]]}`,
			[64]int8{0, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 2, 0, 3, 0, 1, 0, 2, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 1, 0, 1, 0},
			2, 0},
		{`{"mode":"tablet","level":3,"human":1,"rules":"english","plies":[[46,39],[23,30],[44,37],[30,44],[53,35],[21,30],[39,21],[14,28],[35,21],[12,30],[42,35],[17,26],[35,17],[10,24],[40,33],[24,42],[49,35],[3,10],[56,49],[8,17],[51,42],[30,37],[55,46],[37,55],[49,40],[17,24],[40,33],[10,17],[58,49],[5,12],[49,40],[19,26],[33,19,5],[1,8],[5,12],[7,14],[60,51],[24,33],[40,26],[14,23],[12,19]]}`,
			[64]int8{0, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 2, 0, 3, 0, 0, 0, 2, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 1, 0},
			2, 1},
	} {
		gg, err := load([]byte(c.save))
		if err != nil {
			t.Fatal(err)
		}
		g := gg.(*state)
		if [64]int8(g.p.b[:64]) != c.board || g.p.turn != c.turn || g.quiet != c.quiet || g.over() {
			t.Fatalf("%s: board %v turn %d quiet %d", g.Rules, g.p.b[:64], g.p.turn, g.quiet)
		}
		if v := g.View().(view); v.Size != 8 || len(v.Cells) != 64 {
			t.Fatalf("%s: view size %d, %d cells", g.Rules, v.Size, len(v.Cells))
		}
		again, _ := g.Save()
		var a, b map[string]any
		_ = json.Unmarshal(again, &a)
		_ = json.Unmarshal([]byte(c.save), &b)
		if fmt.Sprint(a) != fmt.Sprint(b) {
			t.Fatalf("%s: the save changed on the way:\n%s", g.Rules, again)
		}
	}
}

// The tablet never makes an illegal move on the large and the Turkish board: in 20,000 positions each from
// random games, at every level and for the hint, its move is among the slow generator's moves (slow_test.go).
func TestTabletLegal(t *testing.T) {
	old := Nodes
	defer func() { Nodes = old }()
	Nodes = [levels + 1]int{400, 100, 200, 300, 400}
	for _, v := range []int8{vLarge, vTurkish} {
		rnd := kit.Rand(11, uint64(v))
		positions := 0
		for positions < 20_000 {
			p := newPos(v)
			for ply := 0; ply < 400 && positions < 20_000; ply++ {
				ms := p.moves()
				if len(ms) == 0 || v == vTurkish && lone(&p) != 0 {
					break
				}
				lv := positions % (levels + 1)
				m, _ := search(context.Background(), p, lv, rnd)
				legal := sKeys(sFrom(&p))
				if k := eKeys(&p, []move{m}); m.path == nil || !strings.Contains(" "+legal+" ", " "+k+" ") {
					t.Fatalf("%s: the tablet (level %d) played %s; legal: %s", variants[v].id, lv, k, legal)
				}
				positions++
				if rnd.IntN(3) == 0 {
					p.do(m)
				} else {
					p.do(ms[rnd.IntN(len(ms))])
				}
			}
		}
		t.Logf("%s: %d positions", variants[v].id, positions)
	}
}
