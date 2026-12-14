package starjumps

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

func init() { table.Pause = 0 }

// people: n people round the table, as the page sends them.
func people(n int) string {
	var ps []string
	for i := 0; i < n; i++ {
		ps = append(ps, fmt.Sprintf(`{"side":%q,"colour":%d}`, table.Sides[i%4], i))
	}
	return "[" + strings.Join(ps, ",") + "]"
}

func newState(t testing.TB, opts string) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(1, 2))
	if err != nil {
		t.Fatalf("%s: %v", opts, err)
	}
	return g.(*state)
}

func mv(from, to int) string { return fmt.Sprintf(`{"move":[%d,%d]}`, from, to) }

// S is the star's hole at q (right) and r (down) from the middle; Q the square's at column c and row r (0 top).
func S(q, r int) int {
	for i, pl := range starBoard.place {
		if pl[1]-8 == r && (pl[0]-12-r)/2 == q {
			return i
		}
	}
	panic(fmt.Sprint("no star hole ", q, r))
}

func Q(c, r int) int { return r*16 + c }

// TestBoards: the hole counts, the points and camps, and the neighbour tables, against the oracle's own build.
func TestBoards(t *testing.T) {
	type want struct {
		b            *board
		holes, edges int
		zones        map[int8]int
		shape        string
		sides        int
	}
	for _, w := range []want{
		{starBoard, 121, 312, map[int8]int{-1: 61, 0: 10, 1: 10, 2: 10, 3: 10, 4: 10, 5: 10}, Star, 2},
		{sq19, 256, 930, map[int8]int{-1: 180, 0: 19, 1: 19, 2: 19, 3: 19}, Square, 2},
		{sq13, 256, 930, map[int8]int{-1: 204, 0: 13, 1: 13, 2: 13, 3: 13}, Square, 4},
	} {
		b := w.b
		if b.n != w.holes || len(b.place) != w.holes {
			t.Fatalf("%s: %d holes", w.shape, b.n)
		}
		edges := 0
		zones := map[int8]int{}
		o := newOracle(w.shape, w.sides)
		if len(o.holes) != w.holes {
			t.Fatalf("%s: the oracle has %d holes", w.shape, len(o.holes))
		}
		for h := 0; h < b.n; h++ {
			edges += len(b.near[h])
			zones[b.zone[h]]++
			c := o.order[h]
			if !o.holes[c] {
				t.Fatalf("%s: hole %d at %v is not a hole", w.shape, h, c)
			}
			if int(b.zone[h]) != o.zone(c) {
				t.Errorf("%s: hole %d at %v: zone %d, oracle %d", w.shape, h, c, b.zone[h], o.zone(c))
			}
			var near []int
			for _, d := range o.dirs {
				if n := (xy{c.a + d.a, c.b + d.b}); o.holes[n] {
					near = append(near, o.index[n])
				}
			}
			got := slices.Clone(b.near[h])
			slices.Sort(got)
			slices.Sort(near)
			if !slices.Equal(got, near) {
				t.Errorf("%s: hole %d at %v: neighbours %v, oracle %v", w.shape, h, c, got, near)
			}
		}
		if edges/2 != w.edges {
			t.Errorf("%s: %d lines between neighbours, want %d", w.shape, edges/2, w.edges)
		}
		if fmt.Sprint(zones) != fmt.Sprint(w.zones) {
			t.Errorf("%s: zones %v, want %v", w.shape, zones, w.zones)
		}
		for z, tip := range b.tips {
			if int(b.zone[tip]) != z || b.dist[z][tip] != 0 {
				t.Errorf("%s: tip of zone %d", w.shape, z)
			}
			// The camp is the holes nearest the tip.
			for _, h := range b.camps[z] {
				for j := 0; j < b.n; j++ {
					if int(b.zone[j]) != z && b.dist[z][j] < b.dist[z][h] {
						t.Errorf("%s: hole %d outside camp %d is nearer the tip than %d", w.shape, j, z, h)
					}
				}
			}
		}
	}
	// Star: the six neighbours run along the three lines through the hole.
	if got := starBoard.near[S(0, 0)]; len(got) != 6 {
		t.Errorf("the middle hole has %d neighbours", len(got))
	}
	if got := sq19.near[Q(0, 0)]; len(got) != 3 {
		t.Errorf("a square corner has %d neighbours", len(got))
	}
}

// A rule case: a position, a move, and whether the rules allow it.
type peg struct{ side, hole int }

type rcase struct {
	name     string
	shape    string
	n        int
	turn     int
	pegs     []peg
	from, to int
	legal    bool
}

func ps(side int, holes ...int) []peg {
	var out []peg
	for _, h := range holes {
		out = append(out, peg{side, h})
	}
	return out
}

func cat(lists ...[]peg) []peg {
	var out []peg
	for _, l := range lists {
		out = append(out, l...)
	}
	return out
}

// place: a game of n people with only the given pegs on the board and side turn to move.
func place(t *testing.T, shape string, n, turn int, pegs []peg) *state {
	t.Helper()
	g := newState(t, fmt.Sprintf(`{"players":%s,"board":%q,"finish":"places"}`, people(n), shape))
	for i := range g.p.at {
		g.p.at[i] = -1
	}
	for _, p := range pegs {
		g.p.at[p.hole] = int8(p.side)
	}
	g.turn = turn
	return g
}

func campOf(b *board, z int) []int { return b.camps[z] }

// TestRuleTable: the moves of the rules, one case each.
func TestRuleTable(t *testing.T) {
	cases := []rcase{
		{"step", Star, 2, 0, ps(0, S(0, 0)), S(0, 0), S(1, 0), true},
		{"step slanting up", Star, 2, 0, ps(0, S(0, 0)), S(0, 0), S(1, -1), true},
		{"no step off the lines", Star, 2, 0, ps(0, S(0, 0)), S(0, 0), S(1, 1), false},
		{"step onto a peg", Star, 2, 0, cat(ps(0, S(0, 0)), ps(1, S(1, 0))), S(0, 0), S(1, 0), false},
		{"two holes with no peg between", Star, 2, 0, ps(0, S(0, 0)), S(0, 0), S(2, 0), false},
		{"jump over an own peg", Star, 2, 0, ps(0, S(0, 0), S(1, 0)), S(0, 0), S(2, 0), true},
		{"jump over a foreign peg", Star, 2, 0, cat(ps(0, S(0, 0)), ps(1, S(0, -1))), S(0, 0), S(0, -2), true},
		{"jump onto a peg", Star, 2, 0, cat(ps(0, S(0, 0)), ps(1, S(1, 0), S(2, 0))), S(0, 0), S(2, 0), false},
		{"no jump over two pegs", Star, 2, 0, cat(ps(0, S(0, 0)), ps(1, S(1, 0), S(2, 0))), S(0, 0), S(3, 0), false},
		{"no long jump over a gap", Star, 2, 0, cat(ps(0, S(0, 0)), ps(1, S(2, 0))), S(0, 0), S(4, 0), false},
		{"a chain of two jumps", Star, 2, 0, cat(ps(0, S(0, 0)), ps(1, S(1, 0), S(3, 0))), S(0, 0), S(4, 0), true},
		{"a chain may stop half way", Star, 2, 0, cat(ps(0, S(0, 0)), ps(1, S(1, 0), S(3, 0))), S(0, 0), S(2, 0), true},
		{"a chain turns", Star, 2, 0, cat(ps(0, S(0, 0)), ps(1, S(1, 0), S(2, -1))), S(0, 0), S(2, -2), true},
		{"a chain of three round a triangle", Star, 2, 0, cat(ps(0, S(0, 0)), ps(1, S(1, 0), S(1, 1), S(0, 1))), S(0, 0), S(0, 2), true},
		{"a chain back to the start is no move", Star, 2, 0, cat(ps(0, S(0, 0)), ps(1, S(1, 0), S(1, 1), S(0, 1))), S(0, 0), S(0, 0), false},
		{"no step then jump", Star, 2, 0, cat(ps(0, S(0, 0)), ps(1, S(2, 0))), S(0, 0), S(3, 0), false},
		{"no jump then step", Star, 2, 0, cat(ps(0, S(0, 0)), ps(1, S(1, 0))), S(0, 0), S(3, 0), false},
		{"no step into a foreign point", Star, 2, 0, ps(0, S(-4, 4)), S(-4, 4), S(-5, 4), false},
		{"no jump into a foreign point", Star, 2, 0, cat(ps(0, S(-3, 4)), ps(1, S(-4, 4))), S(-3, 4), S(-5, 4), false},
		{"through a foreign point and out", Star, 2, 0, cat(ps(0, S(-3, 4)), ps(1, S(-4, 4), S(-4, 3))), S(-3, 4), S(-3, 2), true},
		{"into the own start point", Star, 2, 0, ps(0, S(0, 4)), S(0, 4), S(-1, 5), true},
		{"into the goal", Star, 2, 0, ps(0, S(4, -4)), S(4, -4), S(4, -5), true},
		{"on inside the goal", Star, 2, 0, ps(0, S(4, -5)), S(4, -5), S(4, -6), true},
		{"no step out of the goal", Star, 2, 0, ps(0, S(4, -5)), S(4, -5), S(4, -4), false},
		{"out of the goal and back in one chain", Star, 2, 0, cat(ps(0, S(3, -5)), ps(1, S(2, -4), S(1, -4))), S(3, -5), S(1, -5), true},
		{"a chain from the goal may not end outside", Star, 2, 0, cat(ps(0, S(3, -5)), ps(1, S(2, -4), S(1, -4))), S(3, -5), S(1, -3), false},
		{"a peg of the other side", Star, 2, 0, cat(ps(0, S(0, 0)), ps(1, S(2, 0))), S(2, 0), S(3, 0), false},
		{"from an empty hole", Star, 2, 0, ps(0, S(0, 0)), S(1, 1), S(1, 2), false},
		{"off the board", Star, 2, 0, ps(0, S(0, 0)), S(0, 0), 121, false},
		{"from off the board", Star, 2, 0, ps(0, S(0, 0)), -1, S(0, 0), false},
		{"three sides: no step into another side's start", Star, 3, 0, ps(0, S(-4, 0)), S(-4, 0), S(-4, -1), false},
		{"three sides: on inside the own start", Star, 3, 1, ps(1, S(-4, -1)), S(-4, -1), S(-4, -2), true},
		{"three sides: into the own goal", Star, 3, 0, ps(0, S(1, -4)), S(1, -4), S(1, -5), true},
		{"three sides: no end in the third side's start", Star, 3, 0, ps(0, S(4, 0)), S(4, 0), S(5, -1), false},
		{"six sides: no end in a neighbour's start", Star, 6, 0, ps(0, S(-4, 4)), S(-4, 4), S(-5, 4), false},
		{"square: slanting step", Square, 2, 0, ps(0, Q(5, 5)), Q(5, 5), Q(6, 6), true},
		{"square: slanting jump", Square, 2, 0, cat(ps(0, Q(5, 5)), ps(1, Q(6, 4))), Q(5, 5), Q(7, 3), true},
		{"square: no jump off the edge", Square, 2, 0, ps(0, Q(1, 7), Q(0, 7)), Q(1, 7), Q(-1, 7) + 16, false},
		{"square: straight and slanting in one chain", Square, 2, 0, cat(ps(0, Q(5, 5)), ps(1, Q(6, 5), Q(8, 6))), Q(5, 5), Q(9, 7), true},
		{"square: no knight's step", Square, 2, 0, ps(0, Q(5, 5)), Q(5, 5), Q(6, 7), false},
		{"square: another side's camp is open", Square, 4, 0, ps(0, Q(4, 4)), Q(4, 4), Q(3, 3), true},
		{"square: no step out of the goal", Square, 2, 0, ps(0, Q(13, 2)), Q(13, 2), Q(12, 3), false},
		{"square: on inside the goal", Square, 2, 0, ps(0, Q(13, 2)), Q(13, 2), Q(14, 1), true},
	}
	if len(cases) < 40 {
		t.Fatalf("only %d cases", len(cases))
	}
	for _, c := range cases {
		g := place(t, c.shape, c.n, c.turn, c.pegs)
		before := slices.Clone(g.p.at)
		err := g.Act(json.RawMessage(mv(c.from, c.to)))
		if (err == nil) != c.legal {
			t.Errorf("%s: %d→%d legal %v, error %v", c.name, c.from, c.to, c.legal, err)
			continue
		}
		o := newOracle(c.shape, c.n)
		if ok := o.legal(before, c.turn, c.from, c.to); ok != c.legal {
			t.Errorf("%s: the oracle says %v", c.name, ok)
		}
		if err == nil {
			// Nothing is taken: the board holds the same pegs, one moved.
			moved := slices.Clone(before)
			moved[c.from], moved[c.to] = -1, int8(c.turn)
			if !slices.Equal(moved, g.p.at) {
				t.Errorf("%s: the board after the move is wrong", c.name)
			}
		} else if !slices.Equal(before, g.p.at) {
			t.Errorf("%s: a refused move changed the board", c.name)
		}
	}
}

// TestHome: when a side is home.
func TestHome(t *testing.T) {
	goal := campOf(starBoard, 3)
	g := place(t, Star, 2, 0, ps(0, goal...))
	if !g.p.home(0) || g.p.home(1) {
		t.Error("a goal full of own pegs")
	}
	g = place(t, Star, 2, 0, cat(ps(0, goal[1:]...), ps(1, goal[0])))
	if !g.p.home(0) {
		t.Error("a goal with one foreign peg left in it counts as full")
	}
	g = place(t, Star, 2, 0, ps(1, goal...))
	if g.p.home(0) {
		t.Error("a goal full of foreign pegs only")
	}
	g = place(t, Star, 2, 0, ps(0, goal[1:]...))
	if g.p.home(0) {
		t.Error("a goal with an empty hole")
	}
	sq := campOf(sq19, 2)
	g = place(t, Square, 2, 0, ps(0, sq...))
	if len(sq) != 19 || !g.p.home(0) {
		t.Error("the square's goal of 19")
	}
	// The last step home ends the game of two at once.
	g = place(t, Star, 2, 0, cat(ps(0, goal[:9]...), ps(1, S(0, 4))))
	for _, h := range starBoard.near[goal[9]] {
		if starBoard.zone[h] < 0 {
			g.p.at[h] = 0
			if err := g.Act(json.RawMessage(mv(h, goal[9]))); err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	if v := g.View().(view); !v.Over || v.Won != 0 || v.Rank[0] != 0 || v.Players[0].Place != 1 {
		t.Errorf("the side home did not win: %+v", v.Text)
	}
}

// TestMadeHome: a side whose goal another side fills (it is that side's own start) is home at once and gets its
// place: with two sides the game is over, with four playing for places it is passed by from then on.
func TestMadeHome(t *testing.T) {
	for _, n := range []int{2, 4} {
		// Side 0 starts in zone 0: the goal of the side opposite. That side fills all of it but one hole, and side 0
		// steps into that hole from the middle.
		other := 1
		if n == 4 {
			other = 2
		}
		gap, in := -1, -1
		for _, h := range starBoard.camps[0] {
			for _, j := range starBoard.near[h] {
				if starBoard.zone[j] < 0 && gap < 0 {
					gap, in = h, j
				}
			}
		}
		pegs := ps(0, in)
		for _, h := range starBoard.camps[0] {
			if h != gap {
				pegs = append(pegs, peg{other, h})
			}
		}
		for s := 1; s < n; s++ {
			if s != other {
				pegs = append(pegs, ps(s, starBoard.camps[zonesFor(Star, n)[s]]...)...)
			}
		}
		g := place(t, Star, n, 0, pegs)
		if g.p.goal[other] != 0 || g.p.home(other) {
			t.Fatalf("%d sides: the set position is wrong", n)
		}
		if err := g.Act(json.RawMessage(mv(in, gap))); err != nil {
			t.Fatalf("%d sides: %v", n, err)
		}
		v := g.View().(view)
		if !slices.Equal(g.done, []int{other}) || !v.Players[other].Home || v.Players[0].Home {
			t.Errorf("%d sides: home %v after the move", n, g.done)
		}
		if want := fmt.Sprintf("{%d} is home. ", other); !strings.Contains(v.Text, want) {
			t.Errorf("%d sides: says %q, want %q", n, v.Text, want)
		}
		if n == 2 {
			if !v.Over || v.Won != other || v.Players[other].Place != 1 || v.Players[0].Place != 2 {
				t.Errorf("2 sides: over %v, won %d, %q", v.Over, v.Won, v.Text)
			}
			continue
		}
		if v.Over || g.turn != 1 {
			t.Fatalf("4 sides: over %v, turn %d", v.Over, g.turn)
		}
		for k := 0; k < 8; k++ {
			if g.turn == other {
				t.Fatal("4 sides: a side home moves")
			}
			ms := g.p.moves(g.turn, newSeen(starBoard.n))
			if err := g.play(ms[0].from, ms[0].to); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(g.text(), "is home") {
				t.Fatalf("4 sides: home said again: %q", g.text())
			}
		}
	}
}

// TestPassAndPlaces: a side with no move passes; three sides play on for places or end at the first.
func TestPassAndPlaces(t *testing.T) {
	// Side 1 has one peg on the tip of its goal, walled in by side 0's pegs.
	tip := starBoard.tips[0]
	g := place(t, Star, 2, 0, cat(ps(1, tip), ps(0, S(-4, 7), S(-3, 7), S(-4, 6), S(-2, 6), S(0, 0))))
	if g.p.canMove(1) {
		t.Fatal("side 1 can move")
	}
	if err := g.Act(json.RawMessage(mv(S(0, 0), S(1, 0)))); err != nil {
		t.Fatal(err)
	}
	if g.turn != 0 || !strings.Contains(g.text(), "{1} cannot move and passes") {
		t.Errorf("no pass: turn %d, %q", g.turn, g.text())
	}
	// Three sides, places: the first side home is passed by after; first: the game ends.
	for _, finish := range []string{Places, First} {
		g := newState(t, fmt.Sprintf(`{"players":%s,"finish":%q}`, people(3), finish))
		goal := campOf(starBoard, g.p.goal[0])
		for i := range g.p.at {
			if g.p.at[i] == 0 {
				g.p.at[i] = -1
			}
		}
		// The goal full but one hole next to the hexagon; a peg in the hexagon steps in.
		gap, in := -1, -1
		for _, h := range goal {
			g.p.at[h] = 0
			for _, j := range starBoard.near[h] {
				if starBoard.zone[j] < 0 && gap < 0 {
					gap, in = h, j
				}
			}
		}
		g.p.at[gap], g.p.at[in] = -1, 0
		if err := g.Act(json.RawMessage(mv(in, gap))); err != nil {
			t.Fatalf("%s: %v", finish, err)
		}
		if finish == First && (!g.over || g.won() != 0) {
			t.Errorf("first: the game goes on")
		}
		if finish == Places && (g.over || g.turn != 1 || len(g.done) != 1) {
			t.Errorf("places: over %v turn %d", g.over, g.turn)
		}
		if finish == Places {
			// Sides 1 and 2 move; side 0 is never asked again.
			for k := 0; k < 6; k++ {
				if g.turn == 0 {
					t.Fatal("a side home moves again")
				}
				ms := g.p.moves(g.turn, newSeen(starBoard.n))
				if err := g.play(ms[0].from, ms[0].to); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

// TestPlacesLastSide: three sides play for places; when two are home the game is over, the third takes the last.
func TestPlacesLastSide(t *testing.T) {
	g := newState(t, `{"players":`+people(3)+`,"finish":"places"}`)
	// Sides 0 and 1: the goal full but one hole next to the hexagon, the last peg beside it.
	var last [2][2]int
	for s := range last {
		for i := range g.p.at {
			if int(g.p.at[i]) == s {
				g.p.at[i] = -1
			}
		}
		gap, in := -1, -1
		for _, h := range campOf(starBoard, g.p.goal[s]) {
			g.p.at[h] = int8(s)
			for _, j := range starBoard.near[h] {
				if starBoard.zone[j] < 0 && gap < 0 {
					gap, in = h, j
				}
			}
		}
		g.p.at[gap], g.p.at[in] = -1, int8(s)
		last[s] = [2]int{in, gap}
	}
	for s, m := range last {
		if g.over {
			t.Fatalf("over before side %d is home", s)
		}
		if err := g.Act(json.RawMessage(mv(m[0], m[1]))); err != nil {
			t.Fatalf("side %d: %v", s, err)
		}
	}
	v := g.View().(view)
	if !v.Over || v.Cap || !slices.Equal(v.Rank, []int{0, 1, 2}) || v.Players[2].Place != 3 {
		t.Errorf("two sides home: over %v, rank %v, %q", v.Over, v.Rank, v.Text)
	}
}

// TestCap: after PerSide moves a side the game ends; the sides are placed by what they still have to go.
func TestCap(t *testing.T) {
	g := newState(t, `{"players":`+people(2)+`}`)
	rnd := rand.New(rand.NewPCG(5, 5))
	seen := newSeen(starBoard.n)
	for !g.over {
		ms := g.p.moves(g.turn, seen)
		m := ms[rnd.IntN(len(ms))]
		if err := g.play(m.from, m.to); err != nil {
			t.Fatal(err)
		}
	}
	v := g.View().(view)
	if len(g.Moves) != 2*PerSide || !v.Cap || !strings.Contains(v.Text, fmt.Sprintf("%d moves each", PerSide)) {
		t.Fatalf("%d moves, cap %v, %q", len(g.Moves), v.Cap, v.Text)
	}
	a, b := g.p.cost(v.Rank[0]), g.p.cost(v.Rank[1])
	if a > b || v.Won != v.Rank[0] {
		t.Errorf("rank %v by cost %d, %d", v.Rank, a, b)
	}
	if err := g.Act(json.RawMessage(mv(0, 1))); err == nil {
		t.Error("a move after the end")
	}
}

// TestReachAgainstOracle: over 20,000 random positions on every board and side count, the game's reach (and the
// tablet's faster ends) equal the oracle's search.
func TestReachAgainstOracle(t *testing.T) {
	rnd := rand.New(rand.NewPCG(11, 12))
	type setup struct {
		shape string
		n     int
	}
	setups := []setup{{Star, 2}, {Star, 3}, {Star, 4}, {Star, 6}, {Square, 2}, {Square, 4}}
	oracles := map[setup]*oracle{}
	for _, s := range setups {
		oracles[s] = newOracle(s.shape, s.n)
	}
	chains := 0
	for k := 0; k < 20000; k++ {
		su := setups[k%len(setups)]
		p := randomPos(rnd, su.shape, su.n)
		side := rnd.IntN(su.n)
		pegs := p.pegs(side)
		h := pegs[rnd.IntN(len(pegs))]
		got, ways := p.reach(h)
		got = slices.Clone(got)
		slices.Sort(got)
		want := oracles[su].ends(p.at, h)
		if !slices.Equal(got, want) {
			t.Fatalf("%v, side %d, hole %d: reach %v, oracle %v", su, side, h, got, want)
		}
		fast := p.ends(h, newSeen(p.b.n), nil)
		slices.Sort(fast)
		if !slices.Equal(fast, want) {
			t.Fatalf("%v, side %d, hole %d: ends %v, oracle %v", su, side, h, fast, want)
		}
		// Each way is a real chain: one step, or jumps over pegs into free holes.
		for _, w := range ways {
			if len(w) > 2 {
				chains++
			}
			if !wayOK(p, w) {
				t.Fatalf("%v: a bad way %v", su, w)
			}
		}
	}
	if chains < 1000 {
		t.Errorf("only %d chains of two jumps or more were tried", chains)
	}
}

// wayOK checks a way hole by hole with the board's places: a step to a neighbour, or jumps of two over a peg.
func wayOK(p pos, w []int) bool {
	at := func(h int) (int, int) { return p.b.place[h][0], p.b.place[h][1] }
	if len(w) == 2 && slices.Contains(p.b.near[w[0]], w[1]) {
		return p.at[w[1]] < 0
	}
	for i := 1; i < len(w); i++ {
		ax, ay := at(w[i-1])
		bx, by := at(w[i])
		mid := -1
		for h := range p.b.place {
			if x, y := at(h); 2*x == ax+bx && 2*y == ay+by {
				mid = h
			}
		}
		if mid < 0 || mid == w[0] || p.at[mid] < 0 || (p.at[w[i]] >= 0 && w[i] != w[0]) {
			return false
		}
		if !slices.Contains(p.b.near[mid], w[i]) || !slices.Contains(p.b.near[mid], w[i-1]) {
			return false
		}
	}
	return true
}

// TestTabletLegal: over 20,000 positions, from random boards and from games, every tablet move is legal by the
// oracle; and the count of positions of a turn never passes the level's cap.
func TestTabletLegal(t *testing.T) {
	n := 20000
	if testing.Short() {
		n = 2000
	}
	rnd := rand.New(rand.NewPCG(21, 22))
	type setup struct {
		shape string
		n     int
	}
	setups := []setup{{Star, 2}, {Star, 3}, {Star, 4}, {Star, 6}, {Square, 2}, {Square, 4}}
	oracles := map[setup]*oracle{}
	for _, s := range setups {
		oracles[s] = newOracle(s.shape, s.n)
	}
	most := [4]int{}
	for k := 0; k < n; k++ {
		su := setups[k%len(setups)]
		var p pos
		if k%2 == 0 {
			p = randomPos(rnd, su.shape, su.n)
		} else {
			// A position of a game: a few random moves from the start.
			b := boardFor(su.shape, su.n)
			p = newPos(b, zonesFor(su.shape, su.n))
			seen := newSeen(b.n)
			for i := rnd.IntN(60 * su.n); i > 0; i-- {
				ms := p.moves(i%su.n, seen)
				if len(ms) > 0 {
					m := ms[rnd.IntN(len(ms))]
					p.at[m.to], p.at[m.from] = p.at[m.from], -1
				}
			}
		}
		side := rnd.IntN(su.n)
		lv := 1 + rnd.IntN(2)
		if k%10 == 0 {
			lv = 3
		}
		before := slices.Clone(p.at)
		m, nodes := bestMove(context.Background(), &p, side, lv, rnd)
		if !slices.Equal(before, p.at) {
			t.Fatal("the search changed the board")
		}
		most[lv] = max(most[lv], nodes)
		if nodes > Nodes[lv] {
			t.Fatalf("level %d looked at %d positions, cap %d", lv, nodes, Nodes[lv])
		}
		if m[0] < 0 {
			if len(p.moves(side, newSeen(p.b.n))) > 0 {
				t.Fatal("no move though there is one")
			}
			continue
		}
		if !oracles[su].legal(p.at, side, m[0], m[1]) {
			t.Fatalf("%v side %d level %d: illegal move %v", su, side, lv, m)
		}
	}
	t.Logf("most positions per turn: level 1 %d, 2 %d, 3 %d", most[1], most[2], most[3])
	if most[3] < Nodes[3]/2 {
		t.Errorf("level 3 never used its count: %d", most[3])
	}
}

// TestCutAnswers: level 3 with two sides, the count of positions running out inside the other side's answers to a
// move: that move was not looked at, so it is not picked. The first move is looked at whole; the cap then falls
// after one answer to the second. With the cap inside the first move's answers, so no move is looked at, the
// tablet still moves.
func TestCutAnswers(t *testing.T) {
	was := Nodes[3]
	defer func() { Nodes[3] = was }()
	g := newState(t, `{"players":`+people(2)+`}`)
	// The turn's first steps as bestMove takes them, with the same chance, to find the two first moves and the count.
	p := g.p.clone()
	sr := &searcher{ctx: context.Background(), p: &p, seen: newSeen(p.b.n), cap: was}
	for k := range 2 {
		sr.pegs = append(sr.pegs, p.pegs(k))
	}
	own := sr.pegs[0]
	kit.Rand(4, 4).Shuffle(len(own), func(i, j int) { own[i], own[j] = own[j], own[i] })
	first := sr.all(0)
	move0 := [2]int{own[first[0].i], first[0].to}
	move1 := [2]int{own[first[1].i], first[1].to}
	from := sr.do(0, first[0].i, first[0].to)
	sr.duel(0, 1)
	sr.undo(0, first[0].i, from)

	Nodes[3] = sr.nodes + 1
	m, nodes := bestMove(context.Background(), &p, 0, 3, kit.Rand(4, 4))
	if nodes != Nodes[3] {
		t.Fatalf("%d positions, the cap %d did not cut", nodes, Nodes[3])
	}
	if m == move1 {
		t.Errorf("the move %v was picked though no answer to it was looked at", m)
	} else if m != move0 {
		t.Errorf("picked %v, want the one move looked at, %v", m, move0)
	}

	Nodes[3] = len(first) + 1
	m, _ = bestMove(context.Background(), &p, 0, 3, kit.Rand(4, 4))
	if !newOracle(Star, 2).legal(p.at, 0, m[0], m[1]) {
		t.Errorf("every move cut: the tablet's move %v is not legal", m)
	}
}

// TestTabletFinishes: a tablet seat brings a won race home without wandering: alone on the board (the other side's
// pegs gone), each level gets all its pegs home in a bounded count of moves.
func TestTabletFinishes(t *testing.T) {
	for _, shape := range []string{Star, Square} {
		for lv := 1; lv <= 3; lv++ {
			g := newState(t, fmt.Sprintf(`{"players":[{"side":"near","colour":0,"tablet":true,"level":%d},{"side":"far","colour":1}],"board":%q}`, lv, shape))
			for i, x := range g.p.at {
				if x == 1 {
					g.p.at[i] = -1
				}
			}
			g.p.at[g.p.b.tips[g.p.start[1]]] = 1 // side 1 keeps one peg at the far end of its start
			rnd := rand.New(rand.NewPCG(uint64(lv), 3))
			moves := 0
			for !g.p.home(0) {
				m, _ := bestMove(context.Background(), &g.p, 0, lv, rnd)
				if m[0] < 0 {
					t.Fatalf("%s level %d: stuck", shape, lv)
				}
				g.p.at[m[1]], g.p.at[m[0]] = 0, -1
				moves++
				if moves > 150 {
					t.Fatalf("%s level %d: not home after %d moves (still %d to go)", shape, lv, moves, g.p.cost(0))
				}
			}
			t.Logf("%s level %d: home alone in %d moves", shape, lv, moves)
		}
	}
}

// TestThink: a tablet seat moves through Think, and only while its position stands.
func TestThink(t *testing.T) {
	g := newState(t, `{"players":[{"side":"near","colour":0},{"side":"far","colour":1,"tablet":true,"level":3}]}`)
	if g.Think() != nil {
		t.Fatal("the tablet thinks on a person's turn")
	}
	ms := g.p.moves(0, newSeen(starBoard.n))
	if err := g.Act(json.RawMessage(mv(ms[0].from, ms[0].to))); err != nil {
		t.Fatal(err)
	}
	if err := g.Act(json.RawMessage(mv(ms[0].to, ms[0].from))); err == nil {
		t.Fatal("a person moved for the tablet")
	}
	job := g.Think()
	start := time.Now()
	apply := job(context.Background())
	t.Logf("level 3 at the start: %v", time.Since(start))
	apply()
	if len(g.Moves) != 2 || g.turn != 0 {
		t.Fatalf("the tablet did not move: %v", g.Moves)
	}
	// An answer that comes after a take back is dropped.
	ms = g.p.moves(0, newSeen(starBoard.n))
	g.Act(json.RawMessage(mv(ms[0].from, ms[0].to)))
	apply = g.Think()(context.Background())
	if err := g.Act(json.RawMessage(`{"undo":true}`)); err != nil {
		t.Fatal(err)
	}
	apply()
	if len(g.Moves) != 2 {
		t.Fatalf("a stale answer was played: %d moves", len(g.Moves))
	}
	// A cancelled search gives nothing.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if g.Act(json.RawMessage(mv(ms[0].from, ms[0].to))) == nil && g.Think()(ctx) != nil {
		t.Error("a cancelled search answered")
	}
}

// TestUndo: take back as in chess against the tablet: back to the person's last turn; at one tablet one move.
func TestUndo(t *testing.T) {
	g := newState(t, `{"players":[{"side":"near","colour":0},{"side":"left","colour":1,"tablet":true,"level":1},{"side":"far","colour":2,"tablet":true,"level":1}]}`)
	if g.canUndo() || g.Act(json.RawMessage(`{"undo":true}`)) == nil {
		t.Fatal("undo at the start")
	}
	start := slices.Clone(g.p.at)
	ms := g.p.moves(0, newSeen(starBoard.n))
	g.Act(json.RawMessage(mv(ms[3].from, ms[3].to)))
	for g.turn != 0 {
		g.Think()(context.Background())()
	}
	if len(g.Moves) != 3 || !g.canUndo() {
		t.Fatalf("%d moves", len(g.Moves))
	}
	if err := g.Act(json.RawMessage(`{"undo":true}`)); err != nil {
		t.Fatal(err)
	}
	if len(g.Moves) != 0 || !slices.Equal(start, g.p.at) || g.turn != 0 {
		t.Fatalf("undo left %d moves", len(g.Moves))
	}
	h := newState(t, `{"players":`+people(2)+`}`)
	ms = h.p.moves(0, newSeen(starBoard.n))
	h.Act(json.RawMessage(mv(ms[0].from, ms[0].to)))
	ms = h.p.moves(1, newSeen(starBoard.n))
	h.Act(json.RawMessage(mv(ms[0].from, ms[0].to)))
	h.Act(json.RawMessage(`{"undo":true}`))
	if len(h.Moves) != 1 || h.turn != 1 {
		t.Fatalf("two people: undo took %d", 2-len(h.Moves))
	}
}

// TestSetup: the boards take their side counts; the rest is refused.
func TestSetup(t *testing.T) {
	for _, ok := range []string{`{}`, `{"players":` + people(3) + `}`, `{"players":` + people(4) + `}`,
		`{"players":` + people(6) + `}`, `{"players":` + people(2) + `,"board":"square"}`,
		`{"players":` + people(4) + `,"board":"square","finish":"places"}`} {
		g := newState(t, ok)
		if v := g.View().(view); v.Over || len(v.Reach) == 0 || v.Turn != 0 {
			t.Errorf("%s: %+v", ok, v.Text)
		}
	}
	for _, bad := range []string{`{"players":` + people(5) + `}`, `{"players":` + people(3) + `,"board":"square"}`,
		`{"players":` + people(6) + `,"board":"square"}`, `{"board":"round"}`, `{"finish":"last"}`, `{"players":[]}`,
		`{"players":` + people(1) + `}`, `{"level":2}`, `{"players":[{"side":"near","colour":0},{"side":"far","colour":0}]}`,
		`{"players":[{"side":"near","colour":0},{"side":"far","colour":1,"tablet":true,"level":4}]}`,
		`{"players":[{"side":"near","colour":0},{"side":"up","colour":1}]}`} {
		if _, err := newGame(json.RawMessage(bad), kit.Rand(1, 1)); err == nil {
			t.Errorf("new took %s", bad)
		}
	}
}

// TestSaveLoad: a game saves and loads to the same position; every move is checked again on load.
func TestSaveLoad(t *testing.T) {
	g := newState(t, `{"players":`+people(4)+`,"board":"square","finish":"places"}`)
	rnd := rand.New(rand.NewPCG(1, 9))
	for i := 0; i < 90; i++ {
		ms := g.p.moves(g.turn, newSeen(g.p.b.n))
		m := ms[rnd.IntN(len(ms))]
		g.play(m.from, m.to)
	}
	b, _ := g.Save()
	h, err := load(b)
	if err != nil {
		t.Fatal(err)
	}
	b2, _ := h.Save()
	v1, _ := json.Marshal(g.View())
	v2, _ := json.Marshal(h.View())
	if string(b) != string(b2) || string(v1) != string(v2) {
		t.Fatal("the loaded game differs")
	}
}

// TestHostileSave: broken and crafted saves are refused.
func TestHostileSave(t *testing.T) {
	good := `{"players":` + people(2) + `,"board":"star","finish":"first","moves":[[%s]]}`
	g := newState(t, `{"players":`+people(2)+`}`)
	ms := g.p.moves(0, newSeen(starBoard.n))
	first := fmt.Sprintf("%d,%d", ms[0].from, ms[0].to)
	if _, err := load([]byte(fmt.Sprintf(good, first))); err != nil {
		t.Fatalf("a good save: %v", err)
	}
	long := strings.Repeat("["+first+"],", 2*PerSide+1)
	for name, bad := range map[string]string{
		"not json":         `{"players":`,
		"a list":           `[]`,
		"unknown key":      `{"players":` + people(2) + `,"board":"star","finish":"first","moves":[],"x":1}`,
		"no moves":         `{"players":` + people(2) + `,"board":"star","finish":"first"}`,
		"bad board":        `{"players":` + people(2) + `,"board":"ring","finish":"first","moves":[]}`,
		"five sides":       `{"players":` + people(5) + `,"board":"star","finish":"first","moves":[]}`,
		"bad finish":       `{"players":` + people(2) + `,"board":"star","finish":"","moves":[]}`,
		"a move off":       fmt.Sprintf(good, "0,999"),
		"a negative hole":  fmt.Sprintf(good, "-1,3"),
		"a huge number":    fmt.Sprintf(good, "1,"+strings.Repeat("9", 40)),
		"an illegal move":  fmt.Sprintf(good, "0,60"),
		"the wrong side":   `{"players":` + people(2) + `,"board":"star","finish":"first","moves":[[0,60]]}`,
		"three numbers":    fmt.Sprintf(good, first+",4"),
		"a text":           fmt.Sprintf(good, `"a","b"`),
		"too many moves":   `{"players":` + people(2) + `,"board":"star","finish":"first","moves":[` + long + `[1,2]]}`,
		"a bad level":      `{"players":[{"side":"near","colour":0},{"side":"far","colour":1,"tablet":true,"level":9}],"board":"star","finish":"first","moves":[]}`,
		"a person's level": `{"players":[{"side":"near","colour":0,"level":2},{"side":"far","colour":1}],"board":"star","finish":"first","moves":[]}`,
		"no players":       `{"players":[],"board":"star","finish":"first","moves":[]}`,
		"null players":     `{"players":null,"board":"star","finish":"first","moves":[]}`,
	} {
		if _, err := load([]byte(bad)); err == nil {
			t.Errorf("%s: loaded", name)
		}
	}
}

// TestViewReach: the view gives the reach of every movable peg of the person to move, and the last ways.
func TestViewReach(t *testing.T) {
	g := newState(t, `{"players":`+people(2)+`}`)
	v := g.View().(view)
	if len(v.Places) != 121 || len(v.Pegs) != 121 || len(v.Zones) != 121 || len(v.Reach) == 0 || !v.Mine {
		t.Fatalf("%+v", v.Text)
	}
	for k, ends := range v.Reach {
		var h int
		fmt.Sscan(k, &h)
		if v.Pegs[h] != 0 || len(ends) == 0 {
			t.Fatalf("reach of %s", k)
		}
	}
	// A jump: the last way holds every hole of the chain.
	ms := g.p.moves(0, newSeen(starBoard.n))
	var jump move
	for _, m := range ms {
		if !slices.Contains(starBoard.near[m.from], m.to) {
			jump = m
		}
	}
	g.Act(json.RawMessage(mv(jump.from, jump.to)))
	v = g.View().(view)
	if w := v.Last[0]; len(w) < 2 || w[0] != jump.from || w[len(w)-1] != jump.to || v.LastBy != 0 {
		t.Fatalf("last way %v", v.Last)
	}
	// The tablet's turn shows no reach.
	g = newState(t, `{"players":[{"side":"near","colour":0,"tablet":true,"level":1},{"side":"far","colour":1}]}`)
	if v := g.View().(view); len(v.Reach) != 0 || v.Mine {
		t.Fatal("reach on the tablet's turn")
	}
}
