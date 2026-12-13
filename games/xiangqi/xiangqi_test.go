package xiangqi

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

func TestStart(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	v := g.View().(view)
	if v.Turn != red || len(v.Cells) != 90 || len(v.Moves) != 44 || v.Check != -1 || v.Status != "Red to move." {
		t.Fatalf("%+v", v)
	}
	n := 0
	for _, c := range v.Cells {
		if c != 0 {
			n++
		}
	}
	if n != 32 || v.Cells[pt(4, 9)] != general || v.Cells[pt(4, 0)] != general+8 {
		t.Fatalf("%d pieces", n)
	}
	for _, o := range []string{`{"level":4}`, `{"level":0}`, `{"human":3}`, `{"mode":"linked"}`, `{"x":1}`, `{"level":"2"}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("options %s were taken", o)
		}
	}
}

func TestUndoAndTablet(t *testing.T) {
	defer func(p time.Duration) { pause = p }(pause)
	pause = 0
	g := newState(t, `{"mode":"tablet","level":1,"human":2}`)
	refuse(t, g, move(pt(0, 3), pt(0, 4))) // the tablet's turn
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
	act(t, g, `{"undo":true}`)
	if len(g.Plies) != 1 || !g.humanToMove() {
		t.Fatalf("after undo: %v", g.Plies)
	}
	act(t, g, `{"undo":true}`)
	if len(g.Plies) != 0 || g.Think() == nil {
		t.Fatalf("undo to the start: %v", g.Plies)
	}
	refuse(t, g, `{"undo":true}`)
	h := newState(t, `{"mode":"two"}`)
	act(t, h, move(pt(1, 7), pt(4, 7)))
	act(t, h, move(pt(1, 0), pt(2, 2)))
	act(t, h, `{"undo":true}`)
	if len(h.Plies) != 1 || h.p.turn != black {
		t.Fatalf("undo at one tablet: %v", h.Plies)
	}
	// The tablet at every level takes a mate in one.
	for lv := 1; lv <= levels; lv++ {
		for k := 0; k < 10; k++ {
			e := set(t, red, "....g....", "R........", empty9, empty9, empty9, "........R", empty9, empty9, empty9, ".....G...")
			e.Mode, e.Level, e.Human, e.rnd = "tablet", lv, 2, kit.Rand(uint64(k), 3)
			runThink(e)
			if e.win != red || e.why != "mate" {
				t.Fatalf("level %d missed the mate: %v", lv, e.Plies)
			}
		}
	}
}

func TestHintAndMarks(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	act(t, g, `{"hint":true}`)
	v := g.View().(view)
	if len(v.Hint) != 2 {
		t.Fatalf("hint %v", v.Hint)
	}
	act(t, g, move(v.Hint[0], v.Hint[1]))
	if v = g.View().(view); len(v.Hint) != 0 || len(v.Last) != 2 || v.Took != -1 {
		t.Fatalf("after the move: %+v", v)
	}
	// A capture is marked, and gone after the next move.
	g = newState(t, `{"mode":"two"}`)
	act(t, g, move(pt(1, 7), pt(1, 0))) // the cannon takes the horse
	if v = g.View().(view); v.Took != pt(1, 0) || len(v.Lost[black]) != 1 || v.Lost[black][0] != int(horse) {
		t.Fatalf("took %d lost %v", v.Took, v.Lost)
	}
	act(t, g, move(pt(0, 0), pt(1, 0)))
	if v = g.View().(view); v.Took != pt(1, 0) || len(v.Lost[red]) != 1 {
		t.Fatalf("took back: %d %v", v.Took, v.Lost)
	}
	act(t, g, move(pt(7, 7), pt(4, 7)))
	if v = g.View().(view); v.Took != -1 {
		t.Fatalf("the mark stays: %d", v.Took)
	}
	// Check, in the status line and on the general's point.
	g = set(t, red, board(map[int]string{4: "...S.....", 7: "C........"})...)
	act(t, g, mvAct(0, 7, 3, 7))
	v = g.View().(view)
	if v.Check != pt(3, 0) || v.Status != "Check. Black to move." {
		t.Fatalf("check %d status %q\n%s", v.Check, v.Status, g.rowsText())
	}
}

func TestSaveAndHostileFiles(t *testing.T) {
	defer func(p time.Duration) { pause = p }(pause)
	pause = 0
	g := newState(t, `{"mode":"tablet","level":2,"human":2}`)
	runThink(g)
	m := g.View().(view).Moves[0]
	act(t, g, move(m[0], m[1]))
	runThink(g)
	data, _ := g.Save()
	h, err := load(data)
	if err != nil {
		t.Fatal(err)
	}
	if hs := h.(*state); hs.p != g.p || len(hs.Plies) != 3 || len(hs.hist) != 4 {
		t.Fatalf("load: %+v", hs)
	}
	long := `[` + strings.Repeat(`[64,67],[1,20],[67,64],[20,1],`, maxPlies/4+1) + `[64,67]]`
	for k, b := range []string{
		`{"mode":"two","level":2,"human":1,"plies":[[27,36]]}`,         // Black first
		`{"mode":"two","level":2,"human":1,"plies":[[54,45],[45,36]]}`, // Red twice
		`{"mode":"two","level":2,"human":1,"plies":[[85,75]]}`,         // the general slanted
		`{"mode":"two","level":2,"human":1,"plies":[[83,65]]}`,         // the elephant straight
		`{"mode":"two","level":2,"human":1,"plies":[[70,64]]}`,         // the cannon onto its own cannon
		`{"mode":"two","level":2,"human":1,"plies":[[40,41]]}`,         // no piece there
		`{"mode":"two","level":2,"human":1,"plies":[[3,90]]}`,          // off the board
		`{"mode":"two","level":2,"human":1,"plies":[[-1,-1]]}`,
		`{"mode":"two","level":2,"human":1,"plies":[[3]]}`,
		`{"mode":"two","level":2,"human":1,"plies":[[3,4,5]]}`,
		`{"mode":"two","level":2,"human":1,"plies":[[3.5,4]]}`,
		`{"mode":"two","level":2,"human":1,"plies":[["3",4]]}`,
		`{"mode":"two","level":2,"human":1,"plies":` + long + `}`, // longer than any game
		`{"mode":"two","level":2,"human":1,"plies":null}`,
		`{"mode":"two","level":2,"human":1}`,
		`{"mode":"x","level":2,"human":1,"plies":[]}`,
		`{"mode":"tablet","level":4,"human":1,"plies":[]}`,
		`{"mode":"tablet","level":2,"human":0,"plies":[]}`,
		`{"mode":"two","level":2,"human":1,"plies":[],"extra":1}`,
		`{"mode":"two","level":2,"human":1,"plies":[],"cells":[1,1,1]}`, // a board in the file: three generals
		`{"mode":"two","level":2,"human":1,"plies":[],"size":11}`,       // a board of another size
		`{"mode":"two","level":2,"human":1,"plies":[]} x`,
		`{"mode":"two","level":2,"human":1,"plies":[]`,
		`"` + strings.Repeat("x", 1<<16) + `"`,
	} {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("hostile file %d loaded", k)
		}
	}
	// A move after the end, and a move of a taken piece.
	e := set(t, red, "....g....", "R........", empty9, empty9, empty9, "........R", empty9, empty9, empty9, ".....G...")
	act(t, e, mvAct(8, 5, 8, 0))
	if !e.over() {
		t.Fatal("no mate")
	}
	refuse(t, e, mvAct(4, 0, 4, 1))
	f := newState(t, `{"mode":"two"}`)
	act(t, f, move(pt(1, 7), pt(1, 0)))    // the cannon takes the horse
	refuse(t, f, move(pt(1, 0), pt(2, 2))) // Black moves the horse that was taken
}

// randomPos plays n random moves from the start.
func randomPos(n int, seed uint64) pos {
	p := newPos()
	rnd := kit.Rand(seed, 5)
	for i := 0; i < n; i++ {
		ms := p.moves(nil)
		if len(ms) == 0 {
			break
		}
		p.do(ms[rnd.IntN(len(ms))])
	}
	return p
}

// ---- the second rule check, written apart from the game's: by the coordinates of each move ----

func iabs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

// between counts the pieces strictly between two points on one row or one column.
func between(cells []int8, fx, fy, tx, ty int) int {
	n := 0
	dx, dy := 0, 0
	if tx > fx {
		dx = 1
	} else if tx < fx {
		dx = -1
	}
	if ty > fy {
		dy = 1
	} else if ty < fy {
		dy = -1
	}
	for x, y := fx+dx, fy+dy; x != tx || y != ty; x, y = x+dx, y+dy {
		if cells[y*9+x] != 0 {
			n++
		}
	}
	return n
}

// reaches: the piece on f could go to t by its own rule (t empty or a foe), with no regard to check.
func reaches(cells []int8, f, t int) bool {
	c := cells[f]
	if c == 0 || f == t || (cells[t] != 0 && (cells[t] < 8) == (c < 8)) {
		return false
	}
	isRed := c < 8
	fx, fy, tx, ty := f%9, f/9, t%9, t/9
	dx, dy := tx-fx, ty-fy
	inPalace := func(x, y int) bool {
		if x < 3 || x > 5 {
			return false
		}
		if isRed {
			return y >= 7
		}
		return y <= 2
	}
	home := func(y int) bool { // the own side of the river
		if isRed {
			return y >= 5
		}
		return y <= 4
	}
	switch c & 7 {
	case 1:
		return iabs(dx)+iabs(dy) == 1 && inPalace(tx, ty)
	case 2:
		return iabs(dx) == 1 && iabs(dy) == 1 && inPalace(tx, ty)
	case 3:
		return iabs(dx) == 2 && iabs(dy) == 2 && home(ty) && cells[(fy+dy/2)*9+fx+dx/2] == 0
	case 4:
		if iabs(dx) == 1 && iabs(dy) == 2 {
			return cells[(fy+dy/2)*9+fx] == 0
		}
		if iabs(dx) == 2 && iabs(dy) == 1 {
			return cells[fy*9+fx+dx/2] == 0
		}
		return false
	case 5:
		return (dx == 0 || dy == 0) && between(cells, fx, fy, tx, ty) == 0
	case 6:
		if dx != 0 && dy != 0 {
			return false
		}
		if cells[t] == 0 {
			return between(cells, fx, fy, tx, ty) == 0
		}
		return between(cells, fx, fy, tx, ty) == 1
	case 7:
		fwd := -1
		if !isRed {
			fwd = 1
		}
		if dx == 0 && dy == fwd {
			return true
		}
		return dy == 0 && iabs(dx) == 1 && !home(fy)
	}
	return false
}

// simpleLegal: the move is by the piece's rule, and after it the mover's general is not reached by any foe and does
// not face the other general on an open column.
func simpleLegal(cells []int8, turn int8, f, t int) bool {
	if f < 0 || t < 0 || f >= 90 || t >= 90 || cells[f] == 0 || (cells[f] < 8) != (turn == 1) || !reaches(cells, f, t) {
		return false
	}
	b := append([]int8{}, cells...)
	b[t], b[f] = b[f], 0
	own, foe := -1, -1
	for q, c := range b {
		if c&7 == 1 && c != 0 {
			if (c < 8) == (turn == 1) {
				own = q
			} else {
				foe = q
			}
		}
	}
	if own < 0 || foe < 0 {
		return false
	}
	if own%9 == foe%9 && between(b, own%9, own/9, foe%9, foe/9) == 0 {
		return false
	}
	for q, c := range b {
		if c != 0 && (c < 8) != (turn == 1) && reaches(b, q, own) {
			return false
		}
	}
	return true
}

// The tablet never makes an illegal move: 20,000 random positions, each answer checked by the second rule check and
// played through the game's own; and every search stays under its count.
func TestTabletLegalAndCapped(t *testing.T) {
	defer func(n [levels + 1]int) { Nodes = n }(Nodes)
	full := Nodes
	tried := 0
	for k := 0; tried < 20_000 && k < 60_000; k++ {
		p := randomPos(k%150, uint64(k))
		if !p.hasMove() {
			continue
		}
		lv := k % (levels + 1)
		// The full count every 200th position; else a small one, so the test stays short.
		Nodes = full
		if k%200 != 0 {
			Nodes = [levels + 1]int{300, 100, 200, 300}
		}
		m, nodes := search(context.Background(), p, lv, []uint64{p.hash}, nil, 0, kit.Rand(uint64(k), 1))
		if !simpleLegal(p.b[:], p.turn, int(m.f), int(m.t)) {
			t.Fatalf("position %d level %d: illegal %+v", k, lv, m)
		}
		g := &state{Mode: "two", Level: 1, Human: 1}
		g.reset()
		g.p = p
		g.hist = []uint64{p.hash}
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

// The game's own move list against the second rule check, point by point, in random positions.
func TestMovesMatchTheSimpleCheck(t *testing.T) {
	for k := 0; k < 1000; k++ {
		p := randomPos(k%200, uint64(k))
		have := map[[2]int]bool{}
		for _, m := range p.moves(nil) {
			have[[2]int{int(m.f), int(m.t)}] = true
		}
		for f := 0; f < 90; f++ {
			for to := 0; to < 90; to++ {
				if simpleLegal(p.b[:], p.turn, f, to) != have[[2]int{f, to}] {
					g := &state{p: p}
					t.Fatalf("position %d: move %d-%d: the checks differ (%v)\n%s", k, f, to, have[[2]int{f, to}], g.rowsText())
				}
			}
		}
	}
}

// TestSpeed shows the time of each level's move on this machine, and the most positions it looked at.
func TestSpeed(t *testing.T) {
	for lv := 0; lv <= levels; lv++ {
		var worst time.Duration
		most := 0
		for k := 0; k < 12; k++ {
			p := randomPos(2+6*k, uint64(k))
			if !p.hasMove() {
				continue
			}
			start := time.Now()
			_, nodes := search(context.Background(), p, lv, []uint64{p.hash}, nil, 0, kit.Rand(1, 1))
			worst = max(worst, time.Since(start))
			most = max(most, nodes)
		}
		t.Logf("level %d (0 is the hint): at most %d positions (cap %d), slowest move %v", lv, most, Nodes[lv],
			worst.Round(time.Millisecond))
	}
}
