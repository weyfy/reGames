package maze

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

func newOf(t testing.TB, opts string, seed uint64) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 3))
	if err != nil {
		t.Fatalf("new %s: %v", opts, err)
	}
	return g.(*state)
}

func act(g *state, a string) error { return g.Act(json.RawMessage(a)) }

func mustAct(t *testing.T, g *state, a string) {
	t.Helper()
	if err := act(g, a); err != nil {
		t.Fatalf("%s: %v", a, err)
	}
}

func save(g *state) string {
	b, err := g.Save()
	if err != nil {
		panic(err)
	}
	return string(b)
}

func viewOf(g *state) view { return g.View().(view) }

func lineAct(cells ...int) string {
	b, _ := json.Marshal(map[string][]int{"line": cells})
	return string(b)
}

// refused: the action fails and changes neither the save nor the view.
func refused(t *testing.T, g *state, a string) {
	t.Helper()
	s, v := save(g), fmt.Sprint(viewOf(g))
	if err := act(g, a); err == nil {
		t.Fatalf("%s was taken", a)
	}
	if save(g) != s || fmt.Sprint(viewOf(g)) != v {
		t.Fatalf("refused %s changed the game", a)
	}
}

// openSide and wallSide: a cell beside i with no wall between, and one with a wall between (inside the maze).
func openSide(m *Maze, i int, not ...int) int {
	for _, s := range sides {
		if j, ok := m.next(i, s); ok && m.Open[i]&s != 0 && !slices.Contains(not, j) {
			return j
		}
	}
	return -1
}

func wallSide(m *Maze, i int) int {
	for _, s := range sides {
		if j, ok := m.next(i, s); ok && m.Open[i]&s == 0 {
			return j
		}
	}
	return -1
}

// A step goes to a side neighbour without a wall between; the way and the steps grow by one; Undo can take it back.
func TestStep(t *testing.T) {
	g := newOf(t, `{"level":"easy"}`, 1)
	v := viewOf(g)
	if !slices.Equal(v.Way, []int{g.m.Start}) || v.Steps != 0 || v.CanUndo || v.Solved {
		t.Fatalf("a new maze: %+v", v)
	}
	j := openSide(g.m, g.m.Start)
	mustAct(t, g, lineAct(g.m.Start, j))
	v = viewOf(g)
	if !slices.Equal(v.Way, []int{g.m.Start, j}) || v.Steps != 1 || !v.CanUndo || v.Status != "Your way: 1 step." {
		t.Fatalf("after a step: %+v", v)
	}
}

// A step into a wall ends the piece: the way keeps the steps before it, the rest of the line is not kept, and the
// sentence says why. A piece that only meets a wall keeps the way and says so.
func TestWallStopsTheLine(t *testing.T) {
	for s := uint64(0); s < 50; s++ {
		g := newOf(t, `{"level":"medium"}`, s)
		m := g.m
		a := openSide(m, m.Start)
		w := wallSide(m, a)
		if w < 0 || w == m.Start {
			continue
		}
		beyond := openSide(m, w, a)
		cells := []int{m.Start, a, w}
		if beyond >= 0 {
			cells = append(cells, beyond)
		}
		mustAct(t, g, lineAct(cells...))
		v := viewOf(g)
		if !slices.Equal(v.Way, []int{m.Start, a}) || v.Say != "A wall stops the line here." {
			t.Fatalf("seed %d: through a wall: way %v, say %q", s, v.Way, v.Say)
		}
		undo := len(g.Undo)
		mustAct(t, g, lineAct(a, w))
		if v := viewOf(g); !slices.Equal(v.Way, []int{m.Start, a}) || v.Say == "" || len(g.Undo) != undo {
			t.Fatalf("seed %d: a piece into a wall only: way %v, say %q, %d changes", s, v.Way, v.Say, len(g.Undo))
		}
		return
	}
	t.Fatal("no maze with a wall beside the first step")
}

// The game refuses a line that starts elsewhere than the way's end, jumps over a cell, leaves the maze, is too
// long or too short, or changes nothing; each refusal changes nothing.
func TestLineRefusals(t *testing.T) {
	g := newOf(t, `{"level":"easy"}`, 2)
	m := g.m
	a := openSide(m, m.Start)
	mustAct(t, g, lineAct(m.Start, a))
	n := m.W * m.H
	refused(t, g, lineAct(m.Start, a))          // starts elsewhere
	refused(t, g, lineAct(a))                   // one cell
	refused(t, g, lineAct(a, a+2))              // a jump
	refused(t, g, lineAct(a, a+m.W+1))          // across a corner
	refused(t, g, lineAct(a, -1))               // off the maze
	refused(t, g, lineAct(a, n))                // off the maze
	refused(t, g, lineAct(a, a))                // no step
	refused(t, g, `{"line":[1,2],"undo":true}`) // two actions
	long := []int{a}
	for len(long) <= maxPiece+1 {
		long = append(long, m.Start, a)
	}
	refused(t, g, lineAct(long...)) // more than 64 steps
	// A row of steps along a side of the maze that would go off it.
	if c := a % m.W; c == 0 {
		refused(t, g, lineAct(a, a-1))
	}
}

// A line drawn back along the way takes it back cell by cell; a tap on a cell of the way cuts back to it; a tap
// beside the way or on its end is refused.
func TestCutBack(t *testing.T) {
	g := newOf(t, `{"level":"medium"}`, 3)
	path := g.shortest(g.m.Start, nil)
	mustAct(t, g, lineAct(path[:7]...))
	mustAct(t, g, lineAct(path[6], path[5], path[4]))
	if v := viewOf(g); !slices.Equal(v.Way, path[:5]) {
		t.Fatalf("drawn back two cells: %v, want %v", v.Way, path[:5])
	}
	// Back and on again in one piece.
	mustAct(t, g, lineAct(path[4], path[3], path[4], path[5]))
	if v := viewOf(g); !slices.Equal(v.Way, path[:6]) {
		t.Fatalf("back and on: %v", v.Way)
	}
	mustAct(t, g, fmt.Sprintf(`{"cut":%d}`, path[2]))
	if v := viewOf(g); !slices.Equal(v.Way, path[:3]) {
		t.Fatalf("a tap on the way: %v", v.Way)
	}
	refused(t, g, fmt.Sprintf(`{"cut":%d}`, path[2]))  // the end
	refused(t, g, fmt.Sprintf(`{"cut":%d}`, path[10])) // not on the way
	refused(t, g, `{"cut":-1}`)
}

// Undo takes back the last piece, a tap or Start again, one at a time, to the first way; then it is refused.
// Start again (after the page's question) clears the way.
func TestUndoAndClear(t *testing.T) {
	g := newOf(t, `{"level":"hard"}`, 4)
	path := g.shortest(g.m.Start, nil)
	ways := [][]int{slices.Clone(g.Way)}
	mustAct(t, g, lineAct(path[:9]...))
	ways = append(ways, slices.Clone(g.Way))
	mustAct(t, g, lineAct(path[8], path[7], path[6]))
	ways = append(ways, slices.Clone(g.Way))
	mustAct(t, g, fmt.Sprintf(`{"cut":%d}`, path[3]))
	ways = append(ways, slices.Clone(g.Way))
	mustAct(t, g, lineAct(path[3:12]...))
	ways = append(ways, slices.Clone(g.Way))
	mustAct(t, g, `{"clear":true}`)
	if !slices.Equal(g.Way, []int{g.m.Start}) {
		t.Fatalf("Start again: %v", g.Way)
	}
	refused(t, g, `{"clear":true}`)
	for k := len(ways) - 1; k >= 0; k-- {
		mustAct(t, g, `{"undo":true}`)
		if !slices.Equal(g.Way, ways[k]) {
			t.Fatalf("undo %d: %v, want %v", len(ways)-k, g.Way, ways[k])
		}
	}
	refused(t, g, `{"undo":true}`)
}

// The way that reaches the goal ends the maze: the line beyond the goal is not kept, the view says done with the
// steps of the way and of the shortest way, and every action is refused.
func TestEnd(t *testing.T) {
	for _, lv := range allLevels {
		g := newOf(t, `{"level":"`+lv+`"}`, 5)
		path := g.shortest(g.m.Start, nil)
		for k := 0; k+1 < len(path); k += 32 {
			cells := path[k:min(len(path), k+33)]
			if k+33 >= len(path) {
				cells = append(slices.Clone(cells), openSide(g.m, g.m.Goal, path[len(path)-2])) // on past the goal
				if cells[len(cells)-1] < 0 {
					cells = cells[:len(cells)-1]
				}
			}
			mustAct(t, g, lineAct(cells...))
		}
		v := viewOf(g)
		if !v.Solved || v.Way[len(v.Way)-1] != g.m.Goal || v.Steps != len(path)-1 || v.Shortest != v.Steps || v.Over != 0 ||
			v.Status != fmt.Sprintf("Done in %d steps.", v.Steps) || v.CanUndo {
			t.Fatalf("%s: the end: %+v", lv, v)
		}
		if (v.Record == "hard") != (lv == "hard") {
			t.Fatalf("%s: record %q", lv, v.Record)
		}
		for _, a := range []string{`{"undo":true}`, `{"hint":true}`, `{"clear":true}`, fmt.Sprintf(`{"cut":%d}`, g.m.Start),
			lineAct(g.m.Goal, path[len(path)-2])} {
			refused(t, g, a)
		}
	}
}

// On Strong a way round a loop is longer than the shortest: the end says so in "over" (the record of Strong).
func TestStrongOver(t *testing.T) {
	for s := uint64(0); s < 100; s++ {
		g := newOf(t, `{"level":"hard"}`, s)
		path := g.shortest(g.m.Start, nil)
		// A way to the goal that avoids one step of the shortest way: there is one when that step lies on a loop.
		for k := 1; k+1 < len(path); k++ {
			avoid := make([]bool, len(g.m.Open))
			avoid[path[k]] = true
			if d := g.m.distancesAvoiding(g.m.Start, avoid)[g.m.Goal]; d <= len(path)-1 {
				continue // no other way, or another shortest one
			}
			other := wayAvoiding(g.m, path[k])
			for i := 0; i+1 < len(other); i += maxPiece {
				mustAct(t, g, lineAct(other[i:min(len(other), i+maxPiece+1)]...))
			}
			v := viewOf(g)
			if !v.Solved || v.Over != len(other)-len(path) || v.Over <= 0 {
				t.Fatalf("seed %d: a way of %d steps, the shortest %d: over %d", s, len(other)-1, len(path)-1, v.Over)
			}
			return
		}
	}
	t.Fatal("no loop on the shortest way in 100 mazes of Strong")
}

// wayAvoiding: a shortest way from the start to the goal that does not pass cell x.
func wayAvoiding(m *Maze, x int) []int {
	avoid := make([]bool, len(m.Open))
	avoid[x] = true
	d := m.distancesAvoiding(m.Goal, avoid)
	way := []int{m.Start}
	for cur := m.Start; cur != m.Goal; {
		for _, s := range sides {
			if j, ok := m.next(cur, s); ok && m.Open[cur]&s != 0 && !avoid[j] && d[j] == d[cur]-1 {
				cur = j
				break
			}
		}
		way = append(way, cur)
	}
	return way
}

// Today's maze is the same for a date and a level, from the date alone, and another on the next day.
func TestToday(t *testing.T) {
	defer func(f func() time.Time) { now = f }(now)
	now = func() time.Time { return time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC) }
	for _, lv := range allLevels {
		a, b := newOf(t, `{"level":"`+lv+`","today":true}`, 1), newOf(t, `{"level":"`+lv+`","today":true}`, 2)
		if a.Maze != b.Maze || a.Day != "2026-12-11" {
			t.Fatalf("%s: two mazes on one day", lv)
		}
		now = func() time.Time { return time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC) }
		if c := newOf(t, `{"level":"`+lv+`","today":true}`, 1); c.Maze == a.Maze {
			t.Fatalf("%s: the same maze the next day", lv)
		}
		now = func() time.Time { return time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC) }
	}
}

func TestNewRefusals(t *testing.T) {
	for _, o := range []string{`{"level":"x"}`, `{"level":1}`, `{"size":5}`, `{"level":"easy"} {}`, `[]`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 2)); err == nil {
			t.Fatalf("new %s was taken", o)
		}
	}
}

// wander draws a way at random from the start: steps to open cells, into dead ends too, now and then back.
// It never reaches the goal.
func wander(g *state, r interface{ IntN(int) int }, steps int) {
	for k := 0; k < steps; k++ {
		end := g.end()
		var cand []int
		for _, s := range sides {
			if j, ok := g.m.next(end, s); ok && g.m.Open[end]&s != 0 && j != g.m.Goal {
				cand = append(cand, j)
			}
		}
		if len(cand) == 0 {
			return
		}
		_ = act(g, lineAct(end, cand[r.IntN(len(cand))]))
	}
}

// Show me over 200 mazes of each level, after a random way: the marked cells are the next cells of a shortest way
// from the way's end (each one step nearer the goal, beside the one before it, no wall between; five, or up to
// the goal); or, when a shortest way first goes back over the way, the cell it leaves the way at is marked, and
// the sentence says how many cells the way loses there. "A dead end" is said only when no way leads on from the
// end without a cell of the way. On Gentle and Fair (one way between two cells) the cell to go back to comes
// exactly at a dead end.
func TestShowMe(t *testing.T) {
	for _, lv := range allLevels {
		ahead, back := 0, 0
		for s := uint64(0); s < 200; s++ {
			g := newOf(t, `{"level":"`+lv+`"}`, s)
			r := kit.Rand(s, 77)
			wander(g, r, r.IntN(60))
			if err := act(g, `{"hint":true}`); err != nil {
				t.Fatalf("%s %d: %v", lv, s, err)
			}
			v := viewOf(g)
			end := g.end()
			dead := g.deadEnd()
			if len(v.Hint) > 0 {
				ahead++
				if v.Back != -1 {
					t.Fatalf("%s %d: both marks", lv, s)
				}
				want := min(hintCells, g.toGoal[end])
				if len(v.Hint) != want {
					t.Fatalf("%s %d: %d cells marked, want %d", lv, s, len(v.Hint), want)
				}
				prev := end
				for _, c := range v.Hint {
					if !g.m.passes(prev, c) || g.toGoal[c] != g.toGoal[prev]-1 {
						t.Fatalf("%s %d: marked cell %d is not the next of a shortest way", lv, s, c)
					}
					prev = c
				}
				if slices.Contains(g.Way, v.Hint[0]) {
					t.Fatalf("%s %d: the first marked cell lies on the way", lv, s)
				}
				if strings.Contains(v.Say, "dead end") || lv != "hard" && dead {
					t.Fatalf("%s %d: marks ahead at a dead end (%v): %q", lv, s, dead, v.Say)
				}
				if (v.Hint[len(v.Hint)-1] == g.m.Goal) != (v.Say == "The marked cells lead to the goal.") {
					t.Fatalf("%s %d: %q", lv, s, v.Say)
				}
				continue
			}
			back++
			b := v.Back
			at := slices.Index(g.Way, b)
			if at < 0 || at == len(g.Way)-1 {
				t.Fatalf("%s %d: the cell to go back to, %d, is not on the way before its end", lv, s, b)
			}
			// b lies on a shortest way from the end, and from b a shortest way leaves the way.
			fromEnd := g.m.distances(end)
			if fromEnd[b]+g.toGoal[b] != g.toGoal[end] {
				t.Fatalf("%s %d: the marked cell is off every shortest way", lv, s)
			}
			leaves := false
			for _, sd := range sides {
				if j, ok := g.m.next(b, sd); ok && g.m.Open[b]&sd != 0 && g.toGoal[j] == g.toGoal[b]-1 && !slices.Contains(g.Way, j) {
					leaves = true
				}
			}
			if !leaves {
				t.Fatalf("%s %d: no shortest way leaves the way at the marked cell", lv, s)
			}
			n := len(g.Way) - 1 - at
			steps := fmt.Sprintf("%d steps", n)
			if n == 1 {
				steps = "1 step"
			}
			want := "A shorter way starts " + steps + " back, at the marked cell."
			if dead {
				want = "Your way runs into a dead end: go back " + steps + " to the marked cell."
			}
			if v.Say != want {
				t.Fatalf("%s %d: %q, want %q", lv, s, v.Say, want)
			}
			if lv != "hard" && !dead {
				t.Fatalf("%s %d: back without a dead end in a maze of one way", lv, s)
			}
		}
		t.Logf("%s: %d hints ahead, %d back", lv, ahead, back)
		if ahead == 0 || back == 0 {
			t.Fatalf("%s: %d ahead, %d back: both kinds must come", lv, ahead, back)
		}
	}
}

// A refused action keeps the marks of Show me; a change of the way clears them.
func TestShowMeStays(t *testing.T) {
	g := newOf(t, `{"level":"easy"}`, 9)
	mustAct(t, g, `{"hint":true}`)
	h := viewOf(g).Hint
	refused(t, g, lineAct(g.m.Goal, g.m.Start))
	if !slices.Equal(viewOf(g).Hint, h) || len(h) == 0 {
		t.Fatal("a refused action took the marks away")
	}
	mustAct(t, g, lineAct(g.m.Start, h[0]))
	if v := viewOf(g); len(v.Hint) != 0 || v.Say != "" || g.Hints != 1 {
		t.Fatalf("after a step: %+v", v)
	}
}

// A save loads to the same game, also in the middle of play with changes to undo.
func TestSaveLoad(t *testing.T) {
	for _, lv := range allLevels {
		g := newOf(t, `{"level":"`+lv+`"}`, 6)
		wander(g, kit.Rand(6, 6), 40)
		_ = act(g, `{"undo":true}`)
		s := save(g)
		h, err := load([]byte(s))
		if err != nil {
			t.Fatalf("%s: %v", lv, err)
		}
		if save(h.(*state)) != s || fmt.Sprint(viewOf(h.(*state))) != fmt.Sprint(viewOf(g)) {
			t.Fatalf("%s: load gives another game", lv)
		}
	}
}

// Hostile saves: each wrong number, length or way is refused.
func TestHostileSaves(t *testing.T) {
	g := newOf(t, `{"level":"easy"}`, 7)
	path := g.shortest(g.m.Start, nil)
	mustAct(t, g, lineAct(path[:6]...))
	mustAct(t, g, fmt.Sprintf(`{"cut":%d}`, path[3]))
	good := save(g)
	n := g.m.W * g.m.H
	edit := func(f func(m map[string]any)) string {
		var m map[string]any
		d := json.NewDecoder(strings.NewReader(good))
		d.UseNumber()
		if err := d.Decode(&m); err != nil {
			t.Fatal(err)
		}
		f(m)
		b, _ := json.Marshal(m)
		return string(b)
	}
	wall := wallSide(g.m, path[3])
	other := encode(mazeFor(12345, "easy").Open)
	cases := map[string]string{
		"level":         edit(func(m map[string]any) { m["level"] = "huge" }),
		"no level":      edit(func(m map[string]any) { delete(m, "level") }),
		"other level":   edit(func(m map[string]any) { m["level"] = "medium" }),
		"seed":          edit(func(m map[string]any) { m["seed"] = json.Number(fmt.Sprint(g.Seed + 1)) }),
		"seed text":     edit(func(m map[string]any) { m["seed"] = "1" }),
		"negative seed": edit(func(m map[string]any) { m["seed"] = -1 }),
		"maze":          edit(func(m map[string]any) { m["maze"] = other }),
		"maze short":    edit(func(m map[string]any) { m["maze"] = g.Maze[1:] }),
		"maze long":     edit(func(m map[string]any) { m["maze"] = g.Maze + "0" }),
		"day":           edit(func(m map[string]any) { m["day"] = "2026-12-11" }),
		"bad day":       edit(func(m map[string]any) { m["day"] = "2026-13-40" }),
		"way elsewhere": edit(func(m map[string]any) { m["way"] = []int{path[1], path[2]} }),
		"way empty":     edit(func(m map[string]any) { m["way"] = []int{} }),
		"way jump":      edit(func(m map[string]any) { m["way"] = []int{path[0], path[2]} }),
		"way wall":      edit(func(m map[string]any) { m["way"] = append(slices.Clone(path[:4]), wall) }),
		"way off":       edit(func(m map[string]any) { m["way"] = []int{path[0], -1} }),
		"way off end":   edit(func(m map[string]any) { m["way"] = []int{path[0], n} }),
		"way twice":     edit(func(m map[string]any) { m["way"] = []int{path[0], path[1], path[0]} }),
		"way past goal": edit(func(m map[string]any) { m["way"] = append(slices.Clone(path), path[len(path)-2]) }),
		"way long":      edit(func(m map[string]any) { m["way"] = longWay(path, 4*n+1) }),
		"undo k 0":      edit(func(m map[string]any) { m["undo"] = []map[string]any{{"k": 0, "gone": []int{}}} }),
		"undo k long":   edit(func(m map[string]any) { m["undo"] = []map[string]any{{"k": 9, "gone": []int{}}} }),
		"undo nothing":  edit(func(m map[string]any) { m["undo"] = []map[string]any{{"k": 4, "gone": []int{}}} }),
		"undo jump":     edit(func(m map[string]any) { m["undo"] = []map[string]any{{"k": 4, "gone": []int{path[6]}}} }),
		"undo wall":     edit(func(m map[string]any) { m["undo"] = []map[string]any{{"k": 4, "gone": []int{wall}}} }),
		"undo goal":     edit(func(m map[string]any) { m["undo"] = []map[string]any{{"k": 1, "gone": path[1:]}} }),
		"undo many":     edit(func(m map[string]any) { m["undo"] = manyUndo(maxUndo+1, path[4]) }),
		"undo cells":    edit(func(m map[string]any) { m["undo"] = bigUndo(path, undoCells*n/3+1) }),
		"hints":         edit(func(m map[string]any) { m["hints"] = -1 }),
		"hints high":    edit(func(m map[string]any) { m["hints"] = maxCount + 1 }),
		"unknown field": edit(func(m map[string]any) { m["side"] = true }),
		"trailing":      good + "{}",
		"not json":      good[:len(good)/2],
	}
	if _, err := load([]byte(good)); err != nil {
		t.Fatalf("the good save: %v", err)
	}
	for name, s := range cases {
		if _, err := load([]byte(s)); err == nil {
			t.Errorf("%s: loaded %.200s", name, s)
		}
	}
	// Today's maze with its right seed loads.
	defer func(f func() time.Time) { now = f }(now)
	now = func() time.Time { return time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC) }
	if _, err := load([]byte(save(newOf(t, `{"level":"easy","today":true}`, 1)))); err != nil {
		t.Fatalf("today's maze: %v", err)
	}
}

func longWay(path []int, n int) []int {
	out := slices.Clone(path)
	for len(out) < n {
		out = append(out, path[1], path[0])
	}
	return out
}

func manyUndo(k, cell int) []map[string]any {
	out := make([]map[string]any, k)
	for i := range out {
		out[i] = map[string]any{"k": 4, "gone": []int{cell}}
	}
	return out
}

// bigUndo: k changes, each a way path[:4] that kept its first cell and lost three: each one fine alone, more
// cells than four per cell of the maze in all.
func bigUndo(path []int, k int) []map[string]any {
	out := make([]map[string]any, k)
	for i := range out {
		out[i] = map[string]any{"k": 1, "gone": slices.Clone(path[1:4])}
	}
	return out
}

// The play of one maze keeps the changes Undo can take back within their bounds, however long it goes.
func TestUndoBounded(t *testing.T) {
	g := newOf(t, `{"level":"easy"}`, 8)
	r := kit.Rand(8, 8)
	for k := 0; k < 3000; k++ {
		wander(g, r, 1)
		if k%7 == 0 {
			_ = act(g, fmt.Sprintf(`{"cut":%d}`, g.m.Start))
		}
	}
	cells := 0
	for _, c := range g.Undo {
		cells += len(c.Gone)
	}
	if len(g.Undo) > maxUndo || cells > undoCells*g.m.W*g.m.H {
		t.Fatalf("%d changes, %d cells", len(g.Undo), cells)
	}
	if len(g.Undo) != maxUndo && cells <= (undoCells-1)*g.m.W*g.m.H {
		t.Fatalf("the bounds did not bite: %d changes, %d cells", len(g.Undo), cells)
	}
	if _, err := load([]byte(save(g))); err != nil {
		t.Fatalf("a long game does not load: %v", err)
	}
}

// FuzzLoad: no save makes load, View, an action or Save fail hard, and what loads saves as it loaded.
func FuzzLoad(f *testing.F) {
	for i, lv := range allLevels {
		g := newOf(f, `{"level":"`+lv+`"}`, uint64(i))
		f.Add([]byte(save(g)))
		wander(g, kit.Rand(uint64(i), 1), 30)
		_ = act(g, `{"undo":true}`)
		_ = act(g, `{"hint":true}`)
		f.Add([]byte(save(g)))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		x, err := load(b)
		if err != nil {
			return
		}
		g := x.(*state)
		s1 := save(g)
		y, err := load([]byte(s1))
		if err != nil || save(y.(*state)) != s1 {
			t.Fatalf("a loaded save does not load again: %v", err)
		}
		_, _ = json.Marshal(g.View())
		_ = act(g, `{"hint":true}`)
		_ = act(g, `{"undo":true}`)
		_ = act(g, lineAct(g.end(), g.end()+1))
		_ = act(g, fmt.Sprintf(`{"cut":%d}`, g.m.Start))
		_, _ = json.Marshal(g.View())
		if _, err := load([]byte(save(g))); err != nil {
			t.Fatalf("after actions the save does not load: %v", err)
		}
	})
}

// TestNoFuzzFinds: a find of the fuzzer is fixed and its file removed, not kept.
func TestNoFuzzFinds(t *testing.T) {
	if es, err := os.ReadDir("testdata/fuzz/FuzzLoad"); err == nil && len(es) > 0 {
		t.Fatalf("%d fuzz finds kept", len(es))
	}
}

func moreAct(cells ...int) string {
	b, _ := json.Marshal(map[string]any{"line": cells, "more": true})
	return string(b)
}

// One line of the pen is one Undo, however many pieces the page cut it into: the pieces after the first say
// "more" and join the first one's change.
func TestOneLineOneUndo(t *testing.T) {
	g := newOf(t, `{"level":"hard"}`, 4)
	path := g.shortest(g.m.Start, nil)
	if len(path) < 60 {
		t.Fatalf("the way is short: %d", len(path))
	}
	mustAct(t, g, lineAct(path[:6]...)) // an earlier line: its own Undo
	mustAct(t, g, lineAct(path[5:17]...))
	mustAct(t, g, moreAct(path[16:33]...))
	mustAct(t, g, moreAct(path[32:46]...))
	if len(g.Undo) != 2 || !slices.Equal(g.Way, path[:46]) {
		t.Fatalf("a line of three pieces: %d changes, way %v", len(g.Undo), g.Way)
	}
	mustAct(t, g, `{"undo":true}`)
	if !slices.Equal(g.Way, path[:6]) {
		t.Fatalf("Undo of the line: %v, want %v", g.Way, path[:6])
	}
	mustAct(t, g, `{"undo":true}`)
	if !slices.Equal(g.Way, path[:1]) || viewOf(g).CanUndo {
		t.Fatalf("Undo of the first line: %v", g.Way)
	}
	// "more" belongs to a piece of line only.
	for _, a := range []string{`{"more":true}`, `{"undo":true,"more":true}`, `{"hint":true,"more":true}`, `{"clear":true,"more":true}`} {
		refused(t, g, a)
	}
}

// A line that comes back to where it began leaves no change, and the pieces after it do not take an older
// change with them.
func TestLineBackToItsStart(t *testing.T) {
	g := newOf(t, `{"level":"hard"}`, 4)
	path := g.shortest(g.m.Start, nil)
	mustAct(t, g, lineAct(path[:6]...))
	mustAct(t, g, lineAct(path[5:10]...))
	back := slices.Clone(path[5:10])
	slices.Reverse(back)
	mustAct(t, g, moreAct(back...))
	if len(g.Undo) != 1 || !slices.Equal(g.Way, path[:6]) {
		t.Fatalf("back at the line's start: %d changes, way %v", len(g.Undo), g.Way)
	}
	mustAct(t, g, moreAct(path[5:9]...))
	if len(g.Undo) != 2 {
		t.Fatalf("the line goes on: %d changes", len(g.Undo))
	}
	mustAct(t, g, `{"undo":true}`)
	if !slices.Equal(g.Way, path[:6]) {
		t.Fatalf("Undo of the line: %v", g.Way)
	}
	mustAct(t, g, `{"undo":true}`)
	if !slices.Equal(g.Way, path[:1]) {
		t.Fatalf("Undo of the line before it: %v", g.Way)
	}
}

// "more" joins only a piece of line the game took just before: after a tap back, Undo, Show me, a refused
// action, a wall or a load the piece is a line of its own.
func TestMoreJoinsOnlyALine(t *testing.T) {
	for name, between := range map[string]func(*testing.T, *state, []int) (*state, int){
		"cut": func(t *testing.T, g *state, path []int) (*state, int) {
			mustAct(t, g, fmt.Sprintf(`{"cut":%d}`, path[4]))
			return g, 4
		},
		"hint": func(t *testing.T, g *state, path []int) (*state, int) {
			mustAct(t, g, `{"hint":true}`)
			return g, 8
		},
		"refused": func(t *testing.T, g *state, path []int) (*state, int) {
			refused(t, g, lineAct(path[2], path[3]))
			return g, 8
		},
		"load": func(t *testing.T, g *state, path []int) (*state, int) {
			h, err := load(json.RawMessage(save(g)))
			if err != nil {
				t.Fatal(err)
			}
			return h.(*state), 8
		},
	} {
		g := newOf(t, `{"level":"hard"}`, 4)
		path := g.shortest(g.m.Start, nil)
		mustAct(t, g, lineAct(path[:9]...))
		g, at := between(t, g, path)
		n := len(g.Undo)
		mustAct(t, g, moreAct(path[at:at+4]...))
		if len(g.Undo) != n+1 {
			t.Errorf("%s: %d changes before the piece, %d after", name, n, len(g.Undo))
		}
	}
	// Undo, then a piece with "more": the piece is a line of its own.
	g := newOf(t, `{"level":"hard"}`, 4)
	path := g.shortest(g.m.Start, nil)
	mustAct(t, g, lineAct(path[:5]...))
	mustAct(t, g, lineAct(path[4:9]...))
	mustAct(t, g, `{"undo":true}`)
	mustAct(t, g, moreAct(path[4:7]...))
	if len(g.Undo) != 2 {
		t.Fatalf("after Undo: %d changes", len(g.Undo))
	}
	// A wall ends the line: the piece after it is a line of its own.
	g = newOf(t, `{"level":"easy"}`, 4)
	path = g.shortest(g.m.Start, nil)
	k := 1
	for wallSide(g.m, path[k]) < 0 {
		k++
	}
	mustAct(t, g, lineAct(append(slices.Clone(path[:k+1]), wallSide(g.m, path[k]))...))
	if viewOf(g).Say == "" || len(g.Undo) != 1 {
		t.Fatalf("the wall: %q, %d changes", viewOf(g).Say, len(g.Undo))
	}
	mustAct(t, g, moreAct(path[k:k+3]...))
	if len(g.Undo) != 2 {
		t.Fatalf("after the wall: %d changes", len(g.Undo))
	}
}

// Show me on Strong, where two ways can be equally short: when a cell beside the way's end that is not on the way
// lies one step nearer the goal, the marks lead on through it. The cell to go back to is marked only when every
// nearer cell is on the way (review AJ: before, the first nearer side won, and the sentence said "a shorter
// way" where the way was as short as any).
func TestShowMeOnATie(t *testing.T) {
	ties := 0
	for s := uint64(0); s < 1500; s++ {
		g := newOf(t, `{"level":"hard"}`, s)
		r := kit.Rand(s, 78)
		wander(g, r, 20+r.IntN(200))
		end := g.end()
		on, off := false, false
		for _, d := range sides {
			if j, ok := g.m.next(end, d); ok && g.m.Open[end]&d != 0 && g.toGoal[j] == g.toGoal[end]-1 {
				if slices.Contains(g.Way, j) {
					on = true
				} else {
					off = true
				}
			}
		}
		mustAct(t, g, `{"hint":true}`)
		v := viewOf(g)
		if off && len(v.Hint) == 0 {
			t.Fatalf("seed %d: a nearer cell lies off the way, Show me says %q", s, v.Say)
		}
		if !off && len(v.Hint) > 0 {
			t.Fatalf("seed %d: no nearer cell off the way, Show me marks %v", s, v.Hint)
		}
		if on && off {
			ties++
		}
	}
	if ties < 3 {
		t.Fatalf("only %d ways ended at a tie: the test does not look at it", ties)
	}
	t.Logf("%d ways ended where a cell of the way and a cell off it are equally near", ties)
}
