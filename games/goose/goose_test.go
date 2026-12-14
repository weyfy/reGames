package goose

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"gamespaper/kit/table"
)

func init() { table.Pause = 0 }

// people: options for n people at one tablet with real dice and the finish rule.
func people(n int, finish string) string {
	var ps []string
	for i := range n {
		ps = append(ps, fmt.Sprintf(`{"side":%q,"colour":%d}`, table.Sides[i%4], i))
	}
	return `{"players":[` + strings.Join(ps, ",") + `],"dice":"real","finish":"` + finish + `"}`
}

func newState(t testing.TB, opts string) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), rand.New(rand.NewPCG(1, 2)))
	if err != nil {
		t.Fatalf("%s: %v", opts, err)
	}
	return g.(*state)
}

func throwAct(a, b int) string { return fmt.Sprintf(`{"roll":[%d,%d]}`, a, b) }

// setup: a game of len(pos) people with the geese on pos; held and miss may be nil; places set by place.
type setup struct {
	pos, held, miss, place []int
	turn                   int
	finish                 string
	moves                  int
}

func (s setup) state(t *testing.T) *state {
	t.Helper()
	n := len(s.pos)
	f := s.finish
	if f == "" {
		f = First
	}
	g := newState(t, people(n, f))
	c := &g.Now
	c.Pos = append([]int{}, s.pos...)
	for _, x := range []struct {
		to   *[]int
		from []int
	}{{&c.Held, s.held}, {&c.Miss, s.miss}, {&c.Place, s.place}} {
		if x.from != nil {
			*x.to = append([]int{}, x.from...)
		}
	}
	c.Turn, c.Moves = s.turn, max(s.moves, 10)
	for p, pl := range c.Place {
		if pl == 1 {
			c.Won = p
		}
	}
	if err := g.checkCore(*c); err != nil {
		t.Fatalf("the set position is wrong: %v", err)
	}
	return g
}

// TestRuleTable plays one throw from a set position and checks where every goose stands, who waits, whose
// turn it is and what the sentence says.
func TestRuleTable(t *testing.T) {
	cases := []struct {
		name  string
		at    setup
		a, b  int
		pos   []int  // every goose after the throw
		turn  int    // whose turn then, or -1 when the game is over
		held  []int  // the geese that wait in the well or the prison then
		miss  []int  // the geese that miss a turn at the inn then
		place []int  // the places then, or nil
		says  string // a part of the sentence
	}{
		{"plain", setup{pos: []int{0, 0}}, 2, 1, []int{3, 0}, 1, nil, nil, nil, "{0}: 2 and 1 to field 3. Now {1}."},
		{"plain, any order", setup{pos: []int{10, 0}}, 1, 2, []int{13, 0}, 1, nil, nil, nil, "1 and 2 to field 13"},
		{"first throw 6 and 3", setup{pos: []int{0, 0}}, 6, 3, []int{26, 0}, 1, nil, nil, nil, "6 and 3, a first throw, to field 26."},
		{"first throw 3 and 6", setup{pos: []int{0, 0}}, 3, 6, []int{26, 0}, 1, nil, nil, nil, "a first throw, to field 26"},
		{"first throw 5 and 4", setup{pos: []int{0, 0}}, 5, 4, []int{53, 0}, 1, nil, nil, nil, "5 and 4, a first throw, to field 53."},
		{"first throw 4 and 5", setup{pos: []int{0, 0}}, 4, 5, []int{53, 0}, 1, nil, nil, nil, "a first throw, to field 53"},
		{"first-throw rule again after death", setup{pos: []int{0, 20}, moves: 40}, 6, 3, []int{26, 20}, 1, nil, nil, nil, "first throw"},
		{"9 not from the start", setup{pos: []int{1, 0}}, 6, 3, []int{10, 0}, 1, nil, nil, nil, "to field 10."},
		{"a goose field", setup{pos: []int{0, 0}}, 4, 1, []int{10, 0}, 1, nil, nil, nil, "to field 5, a goose, on to 10."},
		{"a goose sentence", setup{pos: []int{10, 0}}, 2, 2, []int{22, 0}, 1, nil, nil, nil, "{0}: 2 and 2 to field 14, a goose, on to 18, a goose, on to 22."},
		{"a chain of geese", setup{pos: []int{1, 0}}, 2, 2, []int{13, 0}, 1, nil, nil, nil, "to field 5, a goose, on to 9, a goose, on to 13."},
		{"a chain to a plain field", setup{pos: []int{10, 0}}, 4, 4, []int{26, 0}, 1, nil, nil, nil, "to field 18, a goose, on to 26."},
		{"a chain of three", setup{pos: []int{40, 0}}, 1, 4, []int{55, 0}, 1, nil, nil, nil, "45, a goose, on to 50, a goose, on to 55."},
		{"the bridge", setup{pos: []int{0, 0}}, 5, 1, []int{12, 0}, 1, nil, nil, nil, "to field 6, the bridge, on to 12."},
		{"the bridge from 2", setup{pos: []int{2, 0}}, 2, 2, []int{12, 0}, 1, nil, nil, nil, "the bridge"},
		{"the inn", setup{pos: []int{10, 0}}, 6, 3, []int{19, 0}, 1, nil, []int{0}, nil, "to field 19, the inn: misses a turn. Now {1}."},
		{"the inn skips a turn", setup{pos: []int{19, 20}, miss: []int{1, 0}, turn: 1}, 1, 1, []int{19, 22}, 1, nil, nil, nil, "{0} misses a turn at the inn. Now {1}."},
		{"after the inn", setup{pos: []int{19, 22}, turn: 1}, 1, 1, []int{19, 24}, 0, nil, nil, nil, "Now {0}."},
		{"the well", setup{pos: []int{25, 0}}, 3, 3, []int{31, 0}, 1, []int{0}, nil, nil, "to field 31, the well: waits. Now {1}."},
		{"the well freed", setup{pos: []int{25, 31, 3}, held: []int{0, 4, 0}}, 3, 3, []int{31, 31, 3}, 1, []int{0}, nil, nil, "the well: waits. {1} is free. Now {1}."},
		{"the prison", setup{pos: []int{46, 0}}, 3, 3, []int{52, 0}, 1, []int{0}, nil, nil, "to field 52, the prison: waits."},
		{"the prison freed", setup{pos: []int{46, 52, 3}, held: []int{0, 4, 0}}, 4, 2, []int{52, 52, 3}, 1, []int{0}, nil, nil, "{1} is free."},
		{"waiting geese are skipped", setup{pos: []int{1, 31, 4}, held: []int{0, 4, 0}}, 1, 1, []int{3, 31, 4}, 2, []int{1}, nil, nil, "Now {2}."},
		{"the maze", setup{pos: []int{37, 0}}, 3, 2, []int{30, 0}, 1, nil, nil, nil, "to field 42, the maze, back to 30."},
		{"death", setup{pos: []int{53, 0}}, 3, 2, []int{0, 0}, 1, nil, nil, nil, "to field 58, death, back to the start."},
		{"death leaves the start shared", setup{pos: []int{53, 0, 0}}, 4, 1, []int{0, 0, 0}, 1, nil, nil, nil, "death"},
		{"the swap", setup{pos: []int{10, 15}}, 3, 2, []int{15, 10}, 1, nil, nil, nil, "{1} goes back to field 10."},
		{"the swap to the start", setup{pos: []int{0, 7}}, 4, 3, []int{7, 0}, 1, nil, nil, nil, "{1} goes back to the start."},
		{"the swap after the bridge", setup{pos: []int{1, 12}}, 3, 2, []int{12, 1}, 1, nil, nil, nil, "the bridge, on to 12. {1} goes back to field 1."},
		{"the swap after the maze", setup{pos: []int{37, 30}}, 3, 2, []int{30, 37}, 1, nil, nil, nil, "{1} goes back to field 37."},
		{"the swap at the end of a chain", setup{pos: []int{0, 10}}, 4, 1, []int{10, 0}, 1, nil, nil, nil, "on to 10. {1} goes back to the start."},
		{"the swap at the inn", setup{pos: []int{13, 19}, miss: []int{0, 1}}, 3, 3, []int{19, 13}, 1, nil, []int{0}, nil, "the inn: misses a turn. {1} goes back to field 13."},
		{"the swap into the well, free", setup{pos: []int{31, 40, 31}, held: []int{0, 0, 9}}, 4, 5, []int{40, 31, 31}, 1, []int{2}, nil, nil, "{1} goes back to field 31."},
		{"exact to 63", setup{pos: []int{55, 0}}, 4, 4, []int{63, 0}, -1, nil, nil, []int{1, 0}, "to field 63. {0} wins."},
		{"two to 63", setup{pos: []int{61, 0}}, 1, 1, []int{63, 0}, -1, nil, nil, []int{1, 0}, "wins."},
		{"the bounce", setup{pos: []int{60, 0}}, 3, 3, []int{60, 0}, 1, nil, nil, nil, "to 63, 3 too many, back to 60."},
		{"the bounce by one", setup{pos: []int{62, 0}}, 1, 1, []int{62, 0}, 1, nil, nil, nil, "1 too many, back to 62."},
		{"a goose on the way back", setup{pos: []int{57, 0}}, 5, 5, []int{49, 0}, 1, nil, nil, nil, "to 63, 4 too many, back to 59, a goose, back to 49."},
		{"a goose back into the maze", setup{pos: []int{60, 0}}, 6, 6, []int{30, 0}, 1, nil, nil, nil, "back to 54, a goose, back to 42, the maze, back to 30."},
		{"the bounce into death", setup{pos: []int{60, 0}}, 4, 4, []int{0, 0}, 1, nil, nil, nil, "back to 58, death, back to the start."},
		{"a chain past 63", setup{pos: []int{49, 0}}, 6, 4, []int{57, 0}, 1, nil, nil, nil, "to field 59, a goose, on to 63, 6 too many, back to 57."},
		{"from a goose field on the way back", setup{pos: []int{50, 0}}, 5, 4, []int{0, 0}, 1, nil, nil, nil, "on to 63, 5 too many, back to 58, death"},
		{"the bounce and the swap", setup{pos: []int{60, 57}}, 4, 5, []int{57, 60}, 1, nil, nil, nil, "back to 57. {1} goes back to field 60."},
		{"places: the first", setup{pos: []int{55, 3, 4}, finish: Places}, 4, 4, []int{63, 3, 4}, 1, nil, nil, []int{1, 0, 0}, "{0} wins. Now {1}."},
		{"places: the second and the last", setup{pos: []int{3, 60, 63}, place: []int{0, 0, 1}, finish: Places, turn: 1}, 2, 1,
			[]int{3, 63, 63}, -1, nil, nil, []int{3, 2, 1}, "{1} takes place 2. {0} takes the last place."},
		{"places: a finished goose is skipped", setup{pos: []int{3, 63, 4}, place: []int{0, 1, 0}, finish: Places}, 1, 1,
			[]int{5 + 2, 63, 4}, 2, nil, nil, []int{0, 1, 0}, "Now {2}."},
		{"first finish with three", setup{pos: []int{55, 3, 4}}, 4, 4, []int{63, 3, 4}, -1, nil, nil, []int{1, 0, 0}, "{0} wins."},
		{"all wait: the longest waiting is free", setup{pos: []int{46, 31}, held: []int{0, 3}}, 3, 3, []int{52, 31}, 1, []int{0}, nil, nil,
			"the prison: waits. All wait: {1} has waited longest, is free and throws."},
		{"all wait with a finished goose", setup{pos: []int{46, 63, 31}, held: []int{0, 0, 3}, place: []int{0, 1, 0}, finish: Places}, 3, 3,
			[]int{52, 63, 31}, 2, []int{0}, nil, []int{0, 1, 0}, "All wait: {2}"},
		{"the inn and the well", setup{pos: []int{25, 19}, miss: []int{0, 1}}, 3, 3, []int{31, 19}, 1, []int{0}, nil, nil,
			"{1} misses a turn at the inn. Now {1}."},
		{"six geese in turn", setup{pos: []int{1, 2, 3, 4, 7, 8}, turn: 5}, 1, 1, []int{1, 2, 3, 4, 7, 10}, 0, nil, nil, nil, "Now {0}."},
	}
	for _, k := range cases {
		g := k.at.state(t)
		p := g.Now.Turn
		if err := g.Act(json.RawMessage(throwAct(k.a, k.b))); err != nil {
			t.Errorf("%s: %v", k.name, err)
			continue
		}
		c := g.Now
		if !slices.Equal(c.Pos, k.pos) {
			t.Errorf("%s: geese on %v, want %v (%s)", k.name, c.Pos, k.pos, c.Text)
		}
		turn := c.Turn
		if c.Over {
			turn = -1
		}
		if turn != k.turn {
			t.Errorf("%s: turn %d, want %d (%s)", k.name, turn, k.turn, c.Text)
		}
		var held, miss []int
		for q := range c.Pos {
			if c.Held[q] > 0 {
				held = append(held, q)
			}
			if c.Miss[q] > 0 {
				miss = append(miss, q)
			}
		}
		if !slices.Equal(held, k.held) || !slices.Equal(miss, k.miss) {
			t.Errorf("%s: waiting %v and at the inn %v, want %v and %v", k.name, held, miss, k.held, k.miss)
		}
		if k.place != nil && !slices.Equal(c.Place, k.place) {
			t.Errorf("%s: places %v, want %v", k.name, c.Place, k.place)
		}
		if !strings.Contains(c.Text, k.says) {
			t.Errorf("%s: says %q, want %q", k.name, c.Text, k.says)
		}
		if c.Last[0] != p || c.Last[2] != c.Pos[p] {
			t.Errorf("%s: last move %v", k.name, c.Last)
		}
		if err := g.checkCore(c); err != nil {
			t.Errorf("%s: the position after the throw: %v", k.name, err)
		}
	}
	if len(cases) < 40 {
		t.Errorf("%d cases; the brief asks for 40", len(cases))
	}
}

// Every throw from every field ends on the board, and only the start, the goose fields reached on the way
// back and plain fields are ends: never the bridge, the maze or death, and never a goose field going on.
func TestPathsStayOnTheBoard(t *testing.T) {
	for from := 0; from <= End; from++ {
		for a := 1; a <= 6; a++ {
			for b := 1; b <= 6; b++ {
				to, way := Path(from, a, b)
				if to < 0 || to > End {
					t.Fatalf("from %d with %d and %d: %d", from, a, b, to)
				}
				if to == Bridge || to == Maze || to == Death {
					t.Errorf("from %d with %d and %d: ends on %s", from, a, b, Kinds[to])
				}
				back := slices.ContainsFunc(way, func(s Step) bool { return s.Kind == "goose back" })
				if IsGoose(to) && !back {
					t.Errorf("from %d with %d and %d: stops on goose field %d", from, a, b, to)
				}
			}
		}
	}
}

// play: a whole random game; every goose stays on 0..63 and every position passes the load check. With reload
// the game is saved and loaded after each throw. It gives the count of throws.
func play(t *testing.T, rnd *rand.Rand, n int, finish string, tablets, reload bool) int {
	opts := people(n, finish)
	if tablets {
		opts = strings.Replace(opts, `"dice":"real"`, `"dice":"tablet"`, 1)
	}
	g, err := newGame(json.RawMessage(opts), rnd)
	if err != nil {
		t.Fatal(err)
	}
	s := g.(*state)
	for k := 1; ; k++ {
		if k > 20000 {
			t.Fatalf("%s: no end after 20000 throws", opts)
		}
		a := throwAct(1+rnd.IntN(6), 1+rnd.IntN(6))
		if tablets {
			a = `{"roll":[]}`
		}
		if err := s.Act(json.RawMessage(a)); err != nil {
			t.Fatalf("%s: %v", a, err)
		}
		for _, x := range s.Now.Pos {
			if x < 0 || x > End {
				t.Fatalf("a goose on %d", x)
			}
		}
		if err := s.checkCore(s.Now); err != nil {
			t.Fatalf("throw %d: %v: %+v", k, err, s.Now)
		}
		if reload {
			b, err := s.Save()
			if err != nil {
				t.Fatal(err)
			}
			if _, err := load(b); err != nil {
				t.Fatalf("throw %d: the save does not load: %v: %s", k, err, b)
			}
		}
		if s.Now.Over {
			return k
		}
	}
}

// TestRandomGames plays 20,000 random games of 2 to 6 geese to the end; the first 200 save and load each turn.
func TestRandomGames(t *testing.T) {
	rnd := rand.New(rand.NewPCG(7, 9))
	games := 20000
	if testing.Short() {
		games = 2000
	}
	most, all := 0, 0
	for i := range games {
		n := 2 + i%5
		finish := First
		if i%2 == 1 {
			finish = Places
		}
		k := play(t, rnd, n, finish, i%3 == 0, i < 200)
		most = max(most, k)
		all += k
	}
	t.Logf("%d games, %d throws on average, the longest %d", games, all/games, most)
}

// The load check refuses positions that break the rules, so the random games above check something.
func TestCheckCoreFinds(t *testing.T) {
	g := newState(t, people(3, Places))
	good := copyCore(g.Now)
	good.Moves = 5
	bad := map[string]func(c *core){
		"off the board":            func(c *core) { c.Pos[1] = 64 },
		"below the start":          func(c *core) { c.Pos[1] = -1 },
		"waits on a plain field":   func(c *core) { c.Pos[1], c.Held[1] = 20, 2 },
		"waits since a later move": func(c *core) { c.Pos[1], c.Held[1] = 31, 6 },
		"inn elsewhere":            func(c *core) { c.Miss[1] = 1 },
		"misses two":               func(c *core) { c.Pos[1], c.Miss[1] = 19, 2 },
		"on 63, no place":          func(c *core) { c.Pos[1] = 63 },
		"place, not on 63":         func(c *core) { c.Place[1], c.Won = 1, 1 },
		"two winners":              func(c *core) { c.Pos[1], c.Pos[2], c.Place[1], c.Place[2], c.Won = 63, 63, 1, 1, 1 },
		"place 2 first":            func(c *core) { c.Pos[1], c.Place[1] = 63, 2 },
		"over too early":           func(c *core) { c.Over = true },
		"turn of a waiting goose":  func(c *core) { c.Pos[0], c.Held[0] = 31, 2 },
		"bad turn":                 func(c *core) { c.Turn = 3 },
		"a die of 7":               func(c *core) { c.Dice = []int{7, 1} },
		"three dice":               func(c *core) { c.Dice = []int{1, 1, 1} },
		"last move off the board":  func(c *core) { c.Last = []int{0, 0, 70} },
		"sent goose unknown":       func(c *core) { c.Sent = []int{5, 0} },
		"huge text":                func(c *core) { c.Text = strings.Repeat("x", 700) },
		"short list":               func(c *core) { c.Held = []int{0} },
	}
	if err := g.checkCore(good); err != nil {
		t.Fatal(err)
	}
	for name, f := range bad {
		c := copyCore(good)
		f(&c)
		if g.checkCore(c) == nil {
			t.Errorf("%s: passed", name)
		}
	}
}

// Two geese may share the start, the well, the prison and 63; the load check takes those positions.
func TestCheckCoreShared(t *testing.T) {
	g := newState(t, people(3, Places))
	for _, x := range []int{0, Well, Prison, End} {
		c := copyCore(g.Now)
		c.Moves, c.Turn = 5, 2
		c.Pos[0], c.Pos[1] = x, x
		if x == End {
			c.Place[0], c.Place[1], c.Place[2], c.Won, c.Over = 1, 2, 3, 0, true
		}
		if err := g.checkCore(c); err != nil {
			t.Errorf("two geese on %d: %v", x, err)
		}
	}
}

func TestSetup(t *testing.T) {
	g := newState(t, `{}`)
	if len(g.Players) != 2 || g.Dice != table.DiceReal || g.Finish != First {
		t.Fatalf("defaults: %+v", g)
	}
	for _, o := range []string{`{"finish":"never"}`, `{"dice":"loaded"}`, `{"players":[{"side":"near","colour":0}]}`,
		`{"x":1}`, `{"players":[{"side":"near","colour":0,"tablet":true,"level":0},{"side":"far","colour":1}]}`} {
		if _, err := newGame(json.RawMessage(o), rand.New(rand.NewPCG(1, 1))); err == nil {
			t.Errorf("%s: accepted", o)
		}
	}
}

func TestActions(t *testing.T) {
	g := newState(t, people(2, First))
	for _, a := range []string{`{"roll":[]}`, `{"roll":[0,1]}`, `{"roll":[7,1]}`, `{"roll":[1]}`, `{"roll":[1,2,3]}`,
		`{"roll":3}`, `{}`, `{"undo":true}`, `{"move":1}`} {
		if err := g.Act(json.RawMessage(a)); err == nil {
			t.Errorf("%s: taken", a)
		}
	}
	tab := newState(t, strings.Replace(people(2, First), `"dice":"real"`, `"dice":"tablet"`, 1))
	if err := tab.Act(json.RawMessage(throwAct(1, 2))); err == nil {
		t.Error("typed dice taken while the tablet throws")
	}
	if err := tab.Act(json.RawMessage(`{"roll":[]}`)); err != nil || len(tab.Now.Dice) != 2 {
		t.Errorf("the tablet's throw: %v %v", err, tab.Now.Dice)
	}
}

// A tablet seat throws for itself with the tablet's dice; with real dice a person types its throw.
func TestThink(t *testing.T) {
	opts := `{"players":[{"side":"near","colour":0},{"side":"far","colour":1,"tablet":true,"level":1}],"dice":"tablet"}`
	g := newState(t, opts)
	if g.Think() != nil {
		t.Fatal("the tablet thinks on a person's turn")
	}
	if err := g.Act(json.RawMessage(`{"roll":[]}`)); err != nil {
		t.Fatal(err)
	}
	if g.Now.Turn == 1 {
		if err := g.Act(json.RawMessage(`{"roll":[]}`)); err == nil {
			t.Fatal("a person threw for the tablet")
		}
		f := g.Think()
		if f == nil {
			t.Fatal("no thought on the tablet's turn")
		}
		f(context.Background())()
		if g.Now.Moves != 2 {
			t.Fatalf("the tablet did not throw: %d", g.Now.Moves)
		}
	}
	real := newState(t, strings.Replace(opts, `"dice":"tablet"`, `"dice":"real"`, 1))
	real.Now.Turn = 1
	if real.Think() != nil {
		t.Fatal("the tablet throws real dice")
	}
	if err := real.Act(json.RawMessage(throwAct(2, 2))); err != nil {
		t.Fatal(err)
	}
}

// Undo goes back to the last throw of a person; the tablet's throws after it go too.
func TestUndo(t *testing.T) {
	opts := `{"players":[{"side":"near","colour":0},{"side":"far","colour":1,"tablet":true,"level":1}],"dice":"tablet"}`
	g := newState(t, opts)
	if g.canUndo() {
		t.Fatal("undo at the start")
	}
	_ = g.Act(json.RawMessage(`{"roll":[]}`))
	for g.Think() != nil {
		g.Think()(context.Background())()
	}
	if !g.canUndo() {
		t.Fatal("no undo after a throw")
	}
	if err := g.Act(json.RawMessage(`{"undo":true}`)); err != nil {
		t.Fatal(err)
	}
	if g.Now.Moves != 0 || g.Now.Pos[0] != 0 || g.canUndo() {
		t.Fatalf("after undo: %+v", g.Now)
	}
}

func TestSaveLoad(t *testing.T) {
	rnd := rand.New(rand.NewPCG(3, 3))
	g := newState(t, people(4, Places))
	for range 60 {
		if g.Now.Over {
			break
		}
		_ = g.Act(json.RawMessage(throwAct(1+rnd.IntN(6), 1+rnd.IntN(6))))
	}
	b, _ := g.Save()
	h, err := load(b)
	if err != nil {
		t.Fatal(err)
	}
	b2, _ := h.Save()
	if string(b) != string(b2) {
		t.Fatal("a reload changed the save")
	}
	v1, _ := json.Marshal(g.View())
	v2, _ := json.Marshal(h.View())
	if string(v1) != string(v2) {
		t.Fatal("a reload changed the view")
	}
}

// Hostile saves: every number out of range or out of step with the others is refused.
func TestHostileSave(t *testing.T) {
	g := newState(t, people(3, Places))
	_ = g.Act(json.RawMessage(throwAct(2, 1)))
	_ = g.Act(json.RawMessage(throwAct(6, 4)))
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatalf("good save: %v", err)
	}
	bad := map[string][2]string{
		"off the board":   {`"pos":[3,10,0]`, `"pos":[3,64,0]`},
		"below the board": {`"pos":[3,10,0]`, `"pos":[-3,10,0]`},
		"long list":       {`"pos":[3,10,0]`, `"pos":[3,10,0,0]`},
		"held off a well": {`"held":[0,0,0]`, `"held":[1,0,0]`},
		"on the bridge":   {`"pos":[3,10,0]`, `"pos":[3,6,0]`},
		"in the maze":     {`"pos":[3,10,0]`, `"pos":[3,42,0]`},
		"on death":        {`"pos":[3,10,0]`, `"pos":[3,58,0]`},
		"two on a field":  {`"pos":[3,10,0]`, `"pos":[10,10,0]`},
		"miss off an inn": {`"miss":[0,0,0]`, `"miss":[0,1,0]`},
		"place":           {`"place":[0,0,0]`, `"place":[0,0,9]`},
		"won":             {`"won":-1`, `"won":7`},
		"over":            {`"over":false`, `"over":true`},
		"turn":            {`"turn":2`, `"turn":3`},
		"dice":            {`"dice":[6,4]`, `"dice":[6,40]`},
		"last":            {`"last":[1,0,10]`, `"last":[1,0,99]`},
		"sent":            {`"sent":[]`, `"sent":[9,0]`},
		"moves":           {`"moves":2`, `"moves":-2`},
		"finish":          {`"finish":"places"`, `"finish":"never"`},
		"dice rule":       {`"dice":"real"`, `"dice":"loaded"`},
		"colour":          {`"colour":2`, `"colour":0`},
		"unknown field":   {`"finish":"places"`, `"finish":"places","x":1`},
		"a big number":    {`"moves":2`, `"moves":` + strings.Repeat("9", 40)},
		"a string":        {`"turn":2`, `"turn":"2"`},
	}
	for name, r := range bad {
		s := strings.Replace(string(good), r[0], r[1], 1)
		if s == string(good) {
			t.Errorf("%s: pattern not found in %s", name, good)
			continue
		}
		if _, err := load([]byte(s)); err == nil {
			t.Errorf("%s: loaded", name)
		}
	}
	many := strings.Replace(string(good), `"undo":[`, `"undo":[`+strings.Repeat(`{"pos":[0,0,0],"held":[0,0,0],"miss":[0,0,0],"place":[0,0,0],"turn":0,"dice":[],"last":[],"sent":[],"text":"","won":-1,"over":false,"moves":0},`, 90), 1)
	if _, err := load([]byte(many)); err == nil {
		t.Error("90 undo steps loaded")
	}
}

// The view: fields and players as the page reads them.
func TestView(t *testing.T) {
	g := newState(t, people(2, First))
	_ = g.Act(json.RawMessage(throwAct(5, 4)))
	b, _ := json.Marshal(g.View())
	var v struct {
		Fields  []string
		Players []struct{ At int }
		Thrown  []int
		Roll    bool
		Text    string
	}
	_ = json.Unmarshal(b, &v)
	if len(v.Fields) != 64 || v.Fields[6] != KBridge || v.Fields[58] != KDeath || v.Players[0].At != 53 ||
		!slices.Equal(v.Thrown, []int{5, 4}) || !v.Roll {
		t.Fatalf("view: %s", b)
	}
	if n := strings.Count(strings.Join(v.Fields, ","), KGoose); n != 13 {
		t.Fatalf("%d goose fields", n)
	}
}
