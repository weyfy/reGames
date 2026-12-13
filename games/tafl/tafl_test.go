package tafl

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/points"
)

func newState(t *testing.T, opts string) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(1, 2))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func act(t *testing.T, g *state, a string) {
	t.Helper()
	if err := g.Act(json.RawMessage(a)); err != nil {
		t.Fatalf("%s: %v", a, err)
	}
}

func refuse(t *testing.T, g *state, a string) {
	t.Helper()
	before, _ := g.Save()
	if err := g.Act(json.RawMessage(a)); err == nil {
		t.Fatalf("%s was taken", a)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("%s changed the game", a)
	}
}

func move(f, t int) string { return `{"move":[` + strconv.Itoa(f) + `,` + strconv.Itoa(t) + `]}` }

func runThink(g *state) {
	if job := g.Think(); job != nil {
		if apply := job(context.Background()); apply != nil {
			apply()
		}
	}
}

// The start of both boards: the pieces as the rules say, the attackers to move.
func TestStart(t *testing.T) {
	for _, c := range []struct{ n, a, d int }{{7, 8, 4}, {9, 16, 8}} {
		g := newState(t, `{"mode":"two","size":`+strconv.Itoa(c.n)+`}`)
		v := g.View().(view)
		if v.Att != c.a || v.Def != c.d || v.Turn != 1 || len(v.Cells) != c.n*c.n || v.Cells[c.n*c.n/2] != king {
			t.Fatalf("size %d: %+v", c.n, v)
		}
		// The defenders may not open.
		for q, x := range v.Cells {
			if x == def {
				for _, m := range []int{q - 1, q + 1, q - c.n, q + c.n} {
					if m >= 0 && m < len(v.Cells) && v.Cells[m] == empty {
						refuse(t, g, move(q, m))
					}
				}
			}
		}
		for _, m := range v.Moves {
			if v.Cells[m[0]] != att {
				t.Fatalf("size %d: the defenders may move first: %v", c.n, m)
			}
		}
	}
	if v := newState(t, `{"mode":"two","size":7}`).View().(view); v.Escape != "corner" || len(v.Special) != 5 {
		t.Fatalf("small board: %s %v", v.Escape, v.Special)
	}
	if v := newState(t, `{"mode":"two","size":9}`).View().(view); v.Escape != "edge" || len(v.Special) != 1 {
		t.Fatalf("large board: %s %v", v.Escape, v.Special)
	}
	for _, o := range []string{`{"size":8}`, `{"size":"7"}`, `{"level":4}`, `{"human":3}`, `{"mode":"linked"}`, `{"x":1}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("options %s were taken", o)
		}
	}
}

// Repeats: the same position a third time with the same side to move is a draw.
func TestRepeatDraws(t *testing.T) {
	g := set(t, 7, attackers, ".......", ".......", "A......", ".......", ".......", "....K..", ".....D.")
	for k := 0; k < 2; k++ {
		act(t, g, mvAct(7, 0, 2, 0, 1))
		act(t, g, mvAct(7, 5, 6, 5, 5))
		act(t, g, mvAct(7, 0, 1, 0, 2))
		if k == 1 {
			break
		}
		act(t, g, mvAct(7, 5, 5, 5, 6))
	}
	if g.over() {
		t.Fatal("over too soon")
	}
	act(t, g, mvAct(7, 5, 5, 5, 6))
	if g.draw != "repeat" || g.win != 0 || !strings.Contains(g.status(), "third time") {
		t.Fatalf("draw %q win %d", g.draw, g.win)
	}
	refuse(t, g, mvAct(7, 0, 2, 0, 1))
}

// After 200 moves each the game is a draw.
func TestLongGameDraws(t *testing.T) {
	if maxPlies != 400 {
		t.Fatalf("the long game ends after %d plies; rules.md says 200 moves each (400)", maxPlies)
	}
	g := newState(t, `{"mode":"two","size":9}`)
	rnd := kit.Rand(3, 3)
	for !g.over() {
		ms := g.p.moves(nil)
		m := ms[rnd.IntN(len(ms))]
		if err := g.play(points.Move{int(m.f), int(m.t)}); err != nil {
			t.Fatal(err)
		}
	}
	if len(g.Plies) > maxPlies || (g.draw == "long" && len(g.Plies) != maxPlies) {
		t.Fatalf("%d plies, draw %q", len(g.Plies), g.draw)
	}
	// Forced: a long game of two pieces that go back and forth without a repeat is not possible, so check the count
	// by hand.
	h := newState(t, `{"mode":"two","size":7}`)
	h.Plies = make([]points.Move, maxPlies-1)
	h.p.turn = defenders
	h.seen = map[pos]int{}
	if err := h.play(points.Move{23, 16}); err != nil || h.draw != "long" {
		t.Fatalf("draw %q err %v", h.draw, err)
	}
}

func TestUndoAndTablet(t *testing.T) {
	defer func(p time.Duration) { pause = p }(pause)
	pause = 0
	g := newState(t, `{"mode":"tablet","level":1,"human":2,"size":7}`)
	refuse(t, g, move(24, 25)) // the tablet's turn
	runThink(g)
	if len(g.Plies) != 1 || !g.humanToMove() {
		t.Fatalf("plies %v", g.Plies)
	}
	m := g.View().(view).Moves[0]
	act(t, g, move(m[0], m[1]))
	runThink(g)
	if len(g.Plies) != 3 {
		t.Fatalf("plies %v", g.Plies)
	}
	act(t, g, `{"undo":true}`) // back to the player's turn: two moves
	if len(g.Plies) != 1 || !g.humanToMove() {
		t.Fatalf("after undo: %v", g.Plies)
	}
	act(t, g, `{"undo":true}`) // nothing of the player's left: back to the start, the tablet opens again
	if len(g.Plies) != 0 || g.Think() == nil {
		t.Fatalf("undo to the start: %v", g.Plies)
	}
	refuse(t, g, `{"undo":true}`)
	// Two at one tablet: one move back.
	h := newState(t, `{"mode":"two","size":9}`)
	act(t, h, move(3, 2))
	act(t, h, move(22, 21))
	act(t, h, `{"undo":true}`)
	if len(h.Plies) != 1 || h.p.turn != defenders {
		t.Fatalf("undo at one tablet: %v", h.Plies)
	}
	// The tablet takes a free king's way to his goal.
	e := newState(t, `{"mode":"tablet","level":1,"human":1,"size":9}`)
	e.p = set(t, 9, defenders, ".........", ".........", ".........", ".........", "...K.....", ".........", ".........", ".........", "A........").p
	e.seen = map[pos]int{}
	for k := 0; k < 20; k++ { // level 1 moves at random one time in five, so try often
		f := *e
		f.Plies = []points.Move{}
		f.seen = map[pos]int{}
		f.rnd = kit.Rand(uint64(k), 1)
		f.Level = 3
		runThink(&f)
		if f.win != defenders || f.why != "escaped" {
			t.Fatalf("the strong tablet missed the escape: %v", f.Plies)
		}
	}
}

func TestHint(t *testing.T) {
	g := newState(t, `{"mode":"two","size":7}`)
	act(t, g, `{"hint":true}`)
	v := g.View().(view)
	if len(v.Hint) != 2 {
		t.Fatalf("hint %v", v.Hint)
	}
	act(t, g, move(v.Hint[0], v.Hint[1]))
	if v = g.View().(view); len(v.Hint) != 0 {
		t.Fatal("the hint stays after a move")
	}
	// The hint for the attackers takes the king.
	g = set(t, 7, attackers, ".......", ".A.....", ".K.....", "......A", ".......", ".......", ".....D.")
	act(t, g, `{"hint":true}`)
	if v = g.View().(view); len(v.Hint) != 2 || v.Hint[1] != 3*7+1 {
		t.Fatalf("hint %v", v.Hint)
	}
}

// The last move and what it took stay marked until the next move.
func TestMarks(t *testing.T) {
	g := set(t, 7, attackers, ".......", ".A.....", ".D.....", "......A", "...K...", ".......", ".......")
	act(t, g, mvAct(7, 6, 3, 1, 3))
	v := g.View().(view)
	if len(v.Last) != 2 || v.Last[0] != 3*7+6 || v.Last[1] != 3*7+1 || len(v.Took) != 1 || v.Took[0] != 2*7+1 {
		t.Fatalf("last %v took %v", v.Last, v.Took)
	}
	act(t, g, mvAct(7, 3, 4, 3, 5))
	if v = g.View().(view); len(v.Took) != 0 || v.Last[1] != 5*7+3 {
		t.Fatalf("after the next move: last %v took %v", v.Last, v.Took)
	}
}

func TestSaveAndHostileFiles(t *testing.T) {
	defer func(p time.Duration) { pause = p }(pause)
	pause = 0
	g := newState(t, `{"mode":"tablet","level":2,"human":2,"size":9}`)
	runThink(g)
	m := g.View().(view).Moves[0]
	act(t, g, move(m[0], m[1]))
	runThink(g)
	data, _ := g.Save()
	h, err := load(data)
	if err != nil {
		t.Fatal(err)
	}
	if hs := h.(*state); hs.p != g.p || len(hs.Plies) != 3 {
		t.Fatalf("load: %+v", hs)
	}
	long := `[` + strings.Repeat(`[3,2],[22,21],[2,3],[21,22],`, maxPlies/4+1) + `[3,2]]`
	for k, b := range []string{
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[[24,25]]}`,     // a defender first
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[[3,4],[4,3]]}`, // the attackers twice
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[[3,0]]}`,       // into a corner
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[[3,3]]}`,       // no move
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[[3,99]]}`,      // off the board
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[[3,49]]}`,      // off the small board
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[[-1,-1]]}`,
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[[3]]}`,
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[[3,4,5]]}`,
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[[3.5,4]]}`,
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[["3",4]]}`,
		`{"mode":"two","level":2,"human":1,"size":9,"plies":` + long + `}`,
		`{"mode":"two","level":2,"human":1,"size":7,"plies":null}`,
		`{"mode":"two","level":2,"human":1,"size":7}`,
		`{"mode":"two","level":2,"human":1,"size":8,"plies":[]}`,  // a board of another size
		`{"mode":"two","level":2,"human":1,"size":11,"plies":[]}`, // a board of another size
		`{"mode":"two","level":2,"human":1,"plies":[]}`,           // no size
		`{"mode":"x","level":2,"human":1,"size":7,"plies":[]}`,
		`{"mode":"tablet","level":4,"human":1,"size":7,"plies":[]}`,
		`{"mode":"tablet","level":2,"human":0,"size":7,"plies":[]}`,
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[],"extra":1}`,
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[],"cells":[3,3,3]}`, // a board in the file: two kings
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[]} x`,
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[]`,
		`"` + strings.Repeat("x", 1<<16) + `"`,
	} {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("hostile file %d loaded", k)
		}
	}
	// A move after the end, and a move of a taken piece.
	e := set(t, 7, attackers, ".......", ".A.....", ".K.....", "......A", ".......", ".......", ".....D.")
	act(t, e, mvAct(7, 6, 3, 1, 3))
	if !e.over() || e.play(points.Move{6*7 + 5, 5*7 + 5}) == nil {
		t.Fatal("a move after the end")
	}
	f := set(t, 7, attackers, ".......", ".A.....", ".D.....", "......A", "...K...", ".......", ".......")
	act(t, f, mvAct(7, 6, 3, 1, 3))
	refuse(t, f, mvAct(7, 1, 2, 2, 2)) // the defender taken there
}

// randomPos plays n random moves from the start of a board.
func randomPos(size, n int, seed uint64) pos {
	p := newPos(size)
	rnd := kit.Rand(seed, 5)
	for i := 0; i < n && p.done() == 0; i++ {
		ms := p.moves(nil)
		p.do(ms[rnd.IntN(len(ms))])
	}
	return p
}

// simpleLegal is the second rule check, written apart from the game's: a piece of the side to move goes along a
// row or a column over empty squares to an empty square; only the king stops on the middle square, and on the
// small board in a corner.
func simpleLegal(cells []int8, n int, turn int8, f, t int) bool {
	if f < 0 || t < 0 || f >= n*n || t >= n*n || f == t {
		return false
	}
	c := cells[f]
	mine := (turn == 1 && c == 1) || (turn == 2 && (c == 2 || c == 3))
	if !mine || cells[t] != 0 {
		return false
	}
	tx, ty := t%n, t/n
	corner := (tx == 0 || tx == n-1) && (ty == 0 || ty == n-1)
	if c != 3 && (t == n*n/2 || (n == 7 && corner)) {
		return false
	}
	fx, fy := f%n, f/n
	if fx != tx && fy != ty {
		return false
	}
	dx, dy := sign(tx-fx), sign(ty-fy)
	for x, y := fx+dx, fy+dy; x != tx || y != ty; x, y = x+dx, y+dy {
		if cells[y*n+x] != 0 {
			return false
		}
	}
	return true
}

func sign(a int) int {
	switch {
	case a < 0:
		return -1
	case a > 0:
		return 1
	}
	return 0
}

// The tablet never makes an illegal move: 20,000 random positions on both boards, each answer checked by the
// second rule check and played through the game's own; and every search stays under its count.
func TestTabletLegalAndCapped(t *testing.T) {
	defer func(n [levels + 1]int) { Nodes = n }(Nodes)
	full := Nodes
	tried := 0
	for k := 0; tried < 20_000 && k < 60_000; k++ {
		size := 7 + 2*(k%2)
		p := randomPos(size, k%90, uint64(k))
		if p.done() != 0 {
			continue
		}
		lv := k % (levels + 1)
		// The full count every 100th position; else a small one, so the test stays short (the answer is still one
		// of the moves the search weighed).
		Nodes = full
		if k%100 != 0 {
			Nodes = [levels + 1]int{300, 100, 200, 300}
		}
		m, nodes := search(context.Background(), p, lv, nil, kit.Rand(uint64(k), 1))
		cells := p.b[:p.size()]
		if !simpleLegal(cells, size, p.turn, int(m.f), int(m.t)) {
			t.Fatalf("position %d level %d: illegal %+v", k, lv, m)
		}
		g := &state{Mode: "two", Level: 1, Human: 1, Size: size}
		g.reset()
		g.p = p
		g.seen = map[pos]int{}
		if err := g.play(points.Move{int(m.f), int(m.t)}); err != nil {
			t.Fatalf("position %d: the game refused %+v: %v", k, m, err)
		}
		if nodes > Nodes[lv] {
			t.Fatalf("position %d level %d: %d positions, cap %d", k, lv, nodes, Nodes[lv])
		}
		tried++
	}
	if tried < 20_000 {
		t.Fatalf("only %d positions", tried)
	}
}

// The game's own move list against the second rule check, square by square, in random positions.
func TestMovesMatchTheSimpleCheck(t *testing.T) {
	for k := 0; k < 400; k++ {
		size := 7 + 2*(k%2)
		p := randomPos(size, k%80, uint64(k))
		if p.done() != 0 {
			continue
		}
		have := map[[2]int]bool{}
		for _, m := range p.moves(nil) {
			have[[2]int{int(m.f), int(m.t)}] = true
		}
		for f := 0; f < p.size(); f++ {
			for to := 0; to < p.size(); to++ {
				if simpleLegal(p.b[:p.size()], size, p.turn, f, to) != have[[2]int{f, to}] {
					t.Fatalf("position %d: move %d-%d: the checks differ", k, f, to)
				}
			}
		}
	}
}

// TestSpeed shows the time of each level's move on this machine, and the most positions it looked at.
func TestSpeed(t *testing.T) {
	for _, size := range []int{7, 9} {
		for lv := 0; lv <= levels; lv++ {
			var worst time.Duration
			most := 0
			for k := 0; k < 12; k++ {
				p := randomPos(size, 2+4*k, uint64(k))
				if p.done() != 0 {
					continue
				}
				start := time.Now()
				_, nodes := search(context.Background(), p, lv, nil, kit.Rand(1, 1))
				worst = max(worst, time.Since(start))
				most = max(most, nodes)
			}
			t.Logf("board %d level %d (0 is the hint): at most %d positions (cap %d), slowest move %v", size, lv, most,
				Nodes[lv], worst.Round(time.Millisecond))
		}
	}
}
