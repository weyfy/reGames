package cages

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"gamespaper/games/numsquare"
	"gamespaper/games/numsquare/numtest"
	"gamespaper/kit"
)

var levelNames = []string{"easy", "medium", "hard"}

// makes: what numbers make by a sign, the plain way, for the tests alone.
func makes(op string, vals []int8) int {
	switch op {
	case "":
		return int(vals[0])
	case "+":
		s := 0
		for _, v := range vals {
			s += int(v)
		}
		return s
	case "*":
		s := 1
		for _, v := range vals {
			s *= int(v)
		}
		return s
	}
	a, b := int(vals[0]), int(vals[1])
	if a < b {
		a, b = b, a
	}
	if op == "-" {
		return a - b
	}
	if a%b != 0 {
		return -1
	}
	return a / b
}

// cageMade: cage k makes its result on the board.
func cageMade(k cage, board []int8) bool {
	vals := make([]int8, len(k.Cells))
	for x, i := range k.Cells {
		vals[x] = board[i]
	}
	return makes(k.Op, vals) == k.Res
}

// count counts the answers by plain search (numsquare.Search): a cage is checked when the search fills its last
// cell, and every cage on the full board; it shares no code with the solver or the clues.
func count(n int, cs []cage, board []int8, limit int) (int, []int8) {
	last := make([]int, n*n)
	for k := range last {
		last[k] = -1
	}
	for k, c := range cs {
		last[c.Cells[len(c.Cells)-1]] = k
	}
	prune := func(b []int8, i int) bool { return last[i] < 0 || cageMade(cs[last[i]], b) }
	holds := func(b []int8) bool {
		for _, k := range cs {
			if !cageMade(k, b) {
				return false
			}
		}
		return true
	}
	return numsquare.Search(n, board, prune, holds, limit)
}

func newOf(t *testing.T, opts string, seed uint64) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 11))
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
		t.Fatalf("%s was refused but changed the game", a)
	}
}

// TestEveryPuzzleHasOneAnswer: 200 puzzles a size and level: the cages cover the board and pass their checks;
// the plain search finds exactly one answer, the solver's; the level's tier is the lowest that solves it.
func TestEveryPuzzleHasOneAnswer(t *testing.T) {
	for _, n := range sizes {
		for _, lv := range levelNames {
			t.Run(fmt.Sprint(n, lv), func(t *testing.T) {
				t.Parallel()
				for seed := uint64(1); seed <= 200; seed++ {
					g := newOf(t, fmt.Sprintf(`{"size":%d,"level":%q}`, n, lv), seed)
					p := &puzzle{n: n, cages: g.Cages}
					if err := p.check(); err != nil {
						t.Fatalf("seed %d: %v", seed, err)
					}
					c, first := count(n, g.Cages, g.Givens, 2)
					if c != 1 || !slices.Equal(first, g.Answer()) {
						t.Fatalf("seed %d: %d answers", seed, c)
					}
					if tier := numsquare.Tier(n, p.clues(), g.Givens); tier != numsquare.Levels[lv] {
						t.Fatalf("seed %d: tier %d", seed, tier)
					}
					for _, k := range g.Cages {
						if len(k.Cells) == 1 && g.Givens[k.Cells[0]] != int8(k.Res) {
							t.Fatalf("seed %d: a cage of one does not show its number", seed)
						}
						if (k.Op == "-" || k.Op == "/") && len(k.Cells) != 2 {
							t.Fatalf("seed %d: %s over %d cells", seed, k.Op, len(k.Cells))
						}
					}
				}
			})
		}
	}
}

// TestCountFindsTwo: the plain search sees a second answer: a 4 by 4 square in cages of two with + only,
// where two rows can swap.
func TestCountFindsTwo(t *testing.T) {
	sq := []int8{1, 2, 3, 4, 3, 4, 1, 2, 2, 1, 4, 3, 4, 3, 2, 1}
	var cs []cage
	for r := 0; r < 4; r++ {
		for c := 0; c < 4; c += 2 {
			i := r*4 + c
			cs = append(cs, cage{Cells: []int{i, i + 1}, Op: "+", Res: int(sq[i] + sq[i+1])})
		}
	}
	if c, _ := count(4, cs, make([]int8, 16), 5); c < 2 {
		t.Fatalf("cages of two sums: %d answers, want more than one", c)
	}
	if numsquare.Solves(4, (&puzzle{n: 4, cages: cs}).clues(), make([]int8, 16), 3) {
		t.Fatal("the solver filled a puzzle with more than one answer")
	}
	cs[0] = cage{Cells: []int{0, 1}, Op: "-", Res: 1}
	full := make([]int8, 16)
	copy(full, sq)
	if c, _ := count(4, cs, full, 5); c != 1 {
		t.Fatalf("the answer itself: %d", c)
	}
	cs[0].Res = 2
	if c, _ := count(4, cs, full, 5); c != 0 {
		t.Fatalf("a wrong result: %d", c)
	}
}

// TestGeneratorTime: a guard against a maker that hangs, no more: a puzzle of the largest size at each level in 5 s
// at most. Alone on this machine the slowest took 0.09 s (2026-12-12); a wall clock says little on a busy machine,
// so the bound is wide.
func TestGeneratorTime(t *testing.T) {
	for _, lv := range levelNames {
		var worst time.Duration
		for seed := uint64(1); seed <= 30; seed++ {
			t0 := time.Now()
			if _, err := Generate(kit.Rand(seed, 9), 6, lv); err != nil {
				t.Fatal(err)
			}
			worst = max(worst, time.Since(t0))
		}
		t.Logf("6 x 6 %s: slowest of 30 puzzles %v", lv, worst)
		if worst > 5*time.Second {
			t.Fatalf("a puzzle took %v", worst)
		}
	}
}

// TestPlayToTheEnd: the answer's numbers solve the puzzle, with one mistake on the way; then a number is
// refused, Undo still works.
func TestPlayToTheEnd(t *testing.T) {
	g := newOf(t, `{"size":5,"level":"medium"}`, 4)
	sol := g.Answer()
	first := slices.Index(g.Givens, 0)
	act(t, g, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, first, sol[first]%5+1))
	for i, v := range sol {
		if g.Givens[i] != 0 {
			continue
		}
		if g.Solved() {
			t.Fatal("solved before the last number")
		}
		act(t, g, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, i, v))
	}
	v := g.View().(view)
	if !v.Solved || v.Status != "Solved." || v.Mistakes != 1 || v.Record != "5medium" {
		t.Fatalf("view at the end: %+v", v.View)
	}
	refuse(t, g, fmt.Sprintf(`{"set":{"I":%d,"N":0}}`, first))
	refuse(t, g, `{"hint":true}`)
	act(t, g, `{"undo":true}`)
	if g.Solved() {
		t.Fatal("undo of the last number: still solved")
	}
}

// TestIllegal: a given cell, a number over the size, an unknown action, bad options.
func TestIllegal(t *testing.T) {
	g := newOf(t, `{}`, 2)
	refuse(t, g, `{"undo":true}`)
	if gi := slices.IndexFunc(g.Givens, func(v int8) bool { return v != 0 }); gi >= 0 {
		refuse(t, g, fmt.Sprintf(`{"set":{"I":%d,"N":1}}`, gi))
	}
	refuse(t, g, `{"set":{"I":0,"N":5}}`)
	refuse(t, g, `{"set":{"I":16,"N":1}}`)
	refuse(t, g, `{"jump":1}`)
	for _, o := range []string{`{"size":7}`, `{"size":3}`, `{"level":"wild"}`, `{"size":"4"}`, `{"colour":1}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("new game %s was taken", o)
		}
	}
}

// TestViewCages: the walls match the cages, each label sits in its cage's first cell, and a full cage that
// misses its result is a rule break.
func TestViewCages(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"hard"}`, 3)
	n := g.Size
	v := g.View().(view)
	of := map[int]int{}
	for k, c := range g.Cages {
		for _, i := range c.Cells {
			of[i] = k
		}
	}
	labels := 0
	for i := 0; i < n*n; i++ {
		if right := i%n < n-1 && of[i+1] != of[i]; right != (v.Wall[i]&1 != 0) {
			t.Fatalf("cell %d: wall on the right %v", i, right)
		}
		if below := i/n < n-1 && of[i+n] != of[i]; below != (v.Wall[i]&2 != 0) {
			t.Fatalf("cell %d: wall below %v", i, below)
		}
		if v.Label[i] != "" {
			labels++
			if g.Cages[of[i]].Cells[0] != i {
				t.Fatalf("a label in cell %d, not its cage's first", i)
			}
		}
	}
	// A cage of more than one cell, filled with a wrong but legal-looking set: its cells break the rule.
	for _, c := range g.Cages {
		if len(c.Cells) < 2 {
			continue
		}
		labels--
		sol := g.Answer()
		vals := make([]int8, len(c.Cells))
		for x, i := range c.Cells {
			vals[x] = sol[i]
		}
		vals[0] = vals[0]%int8(n) + 1
		if makes(c.Op, vals) == c.Res {
			continue
		}
		for x, i := range c.Cells {
			if g.Givens[i] == 0 {
				act(t, g, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, i, vals[x]))
			}
		}
		w := g.View().(view)
		for _, i := range c.Cells {
			if !slices.Contains(w.Clash, i) {
				t.Fatalf("cage %v: cell %d not marked", c, i)
			}
		}
		return
	}
	t.Fatal("no cage to break")
}

// whyOf: the kind of step a hint's sentence names.
func whyOf(why string, v int8) int {
	for k := 0; k < numsquare.WhyCount; k++ {
		if numsquare.Reason(k, v, words) == why {
			return k
		}
	}
	return -1
}

// fitsHere: with the board's numbers, cell i's cage can make its result with w in i, its other empty cells
// taking numbers their row and column leave (no repeat in a line inside the cage). The plain form of a single
// step: what a person sees from the board and one cage.
func fitsHere(n int, cs []cage, board []int8, i int, w int8) bool {
	var k cage
	for _, c := range cs {
		if slices.Contains(c.Cells, i) {
			k = c
		}
	}
	vals := make([]int8, len(k.Cells))
	var rec func(x int) bool
	rec = func(x int) bool {
		if x == len(k.Cells) {
			return makes(k.Op, vals) == k.Res
		}
		at := k.Cells[x]
		for v := int8(1); int(v) <= n; v++ {
			switch {
			case at == i && v != w:
				continue
			case at != i && board[at] != 0 && board[at] != v:
				continue
			case at != i && board[at] == 0 && inLines(n, board, at, v):
				continue
			}
			ok := true
			for y := 0; y < x; y++ {
				if vals[y] == v && (k.Cells[y]/n == at/n || k.Cells[y]%n == at%n) {
					ok = false
				}
			}
			if !ok {
				continue
			}
			vals[x] = v
			if rec(x + 1) {
				return true
			}
		}
		return false
	}
	return rec(0)
}

// inLines: cell i's row or column holds v on the board (cell i itself aside).
func inLines(n int, board []int8, i int, v int8) bool {
	for k := 0; k < n; k++ {
		if r := i/n*n + k; r != i && board[r] == v {
			return true
		}
		if c := k*n + i%n; c != i && board[c] == v {
			return true
		}
	}
	return false
}

// TestHintsFollow: hints alone solve 200 puzzles of every size and level, and the cell each hint names follows
// from the reason it gives: a single step by the board and the cage alone; any other step leaves no answer
// with another number in that cell.
func TestHintsFollow(t *testing.T) {
	for _, n := range sizes {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			for seed := uint64(1); seed <= 200; seed++ {
				g := newOf(t, fmt.Sprintf(`{"size":%d,"level":%q}`, n, levelNames[seed%3]), 1000+seed)
				for k := 0; !g.Solved(); k++ {
					if k > n*n {
						t.Fatalf("seed %d: no end after %d hints", seed, k)
					}
					before := g.Values()
					act(t, g, `{"hint":true}`)
					v := g.View().(view)
					i := v.Hint
					val := g.Value(i)
					if val != g.Answer()[i] || before[i] != 0 {
						t.Fatalf("seed %d: hint at %d gave %d over %d", seed, i, val, before[i])
					}
					checkReason(t, n, g.Cages, before, i, val, v.Why)
				}
				if v := g.View().(view); v.Mistakes != g.Hints {
					t.Fatalf("seed %d: mistakes %d, hints %d", seed, v.Mistakes, g.Hints)
				}
			}
		})
	}
}

func checkReason(t *testing.T, n int, cs []cage, board []int8, i int, v int8, why string) {
	t.Helper()
	switch whyOf(why, v) {
	case numsquare.WhyOnly:
		for w := int8(1); int(w) <= n; w++ {
			if w != v && !inLines(n, board, i, w) && fitsHere(n, cs, board, i, w) {
				t.Fatalf("cell %d: %q, but %d fits too", i, why, w)
			}
		}
	case numsquare.WhyRow, numsquare.WhyCol:
		col := whyOf(why, v) == numsquare.WhyCol
		for x := 0; x < n; x++ {
			j := i/n*n + x
			if col {
				j = x*n + i%n
			}
			if j != i && board[j] == 0 && !inLines(n, board, j, v) && fitsHere(n, cs, board, j, v) {
				t.Fatalf("cell %d: %q, but %d fits in cell %d too", i, why, v, j)
			}
		}
	default:
		numtest.CheckReason(t, n, board, regions(cs), words, i, v, why, func(b []int8) int {
			c, _ := count(n, cs, b, 1)
			return c
		})
	}
}

// The plain notes try every filling of each cage, so they are as narrow as the game's: CheckReason compares the
// place a clash names at once with them.
func init() { numtest.NotesAsNarrow = true }

// regions: each cage as the plain notes check sees it.
func regions(cs []cage) []numtest.Region {
	out := make([]numtest.Region, len(cs))
	for k, c := range cs {
		out[k] = numtest.Region{Cells: c.Cells, Meets: func(vals []int8) bool { return makes(c.Op, vals) == c.Res }}
	}
	return out
}

func cluesOf(g *state) numsquare.Clues { return (&puzzle{n: g.Size, cages: g.Cages}).clues() }

// TestButtons: the real game takes the page's message of every button (H1 of review AA: Erase on notes).
func TestButtons(t *testing.T) {
	g := newOf(t, `{"size":4,"level":"easy"}`, 3)
	numtest.Buttons(t, g, &g.Board, cluesOf(g))
}

// TestStrongIsFair: 200 Strong puzzles of every size need at most MaxIfs what-ifs, each with its clash within
// MaxDepth more numbers, and none tries the answer's number (the count's answer).
func TestStrongIsFair(t *testing.T) {
	for _, n := range sizes {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			most, deepest := 0, 0
			for seed := uint64(1); seed <= 200; seed++ {
				g := newOf(t, fmt.Sprintf(`{"size":%d,"level":"hard"}`, n), 5000+seed)
				k, sol := count(n, g.Cages, g.Givens, 2)
				if k != 1 {
					t.Fatalf("seed %d: %d answers", seed, k)
				}
				ifs, d := numtest.Fair(t, n, cluesOf(g), g.Givens, sol)
				most, deepest = max(most, ifs), max(deepest, d)
			}
			t.Logf("%d x %d Strong, 200 puzzles: at most %d what-ifs, the deepest %d more numbers", n, n, most, deepest)
		})
	}
}

// TestPairsCount: some Fair puzzles need the pairs step: without it, notes alone do not solve them.
func TestPairsCount(t *testing.T) {
	need := 0
	for _, n := range sizes {
		for seed := uint64(1); seed <= 60; seed++ {
			g := newOf(t, fmt.Sprintf(`{"size":%d,"level":"medium"}`, n), 7000+seed)
			s := numsquare.NewSolver(n, cluesOf(g), g.Givens)
			s.NoPairs()
			if !s.Run(2) {
				need++
			}
		}
	}
	t.Logf("%d of %d Fair puzzles need pairs", need, 60*len(sizes))
	if need == 0 {
		t.Fatal("no Fair puzzle needs pairs")
	}
}

// TestSaveRefusals: three saves the other checks would also refuse for another reason: each is refused for
// its own (L1, L3, L4 of review AA).
func TestSaveRefusals(t *testing.T) {
	g := newOf(t, `{"size":5,"level":"easy"}`, 7)
	b, _ := g.Save()
	// Two cages of two cells or more whose last cells, swapped, leave a cage that falls apart.
	apart := func(m map[string]any) {
		cs := m["cages"].([]any)
		for x, a := range g.Cages {
			for y, c := range g.Cages {
				if x >= y || len(a.Cells) < 2 || len(c.Cells) < 2 {
					continue
				}
				na := slices.Clone(a.Cells)
				nc := slices.Clone(c.Cells)
				na[len(na)-1], nc[len(nc)-1] = nc[len(nc)-1], na[len(na)-1]
				slices.Sort(na)
				slices.Sort(nc)
				if !joined(g.Size, na) || !joined(g.Size, nc) {
					cs[x].(map[string]any)["cells"], cs[y].(map[string]any)["cells"] = na, nc
					return
				}
			}
		}
		t.Fatal("no two cages to swap")
	}
	cases := []struct {
		name, want string
		f          func(m map[string]any)
	}{
		{"easy as hard", "the puzzle is not one of this level with one answer", func(m map[string]any) { m["level"] = "hard" }},
		{"cage shared", "two cages share a cell", func(m map[string]any) {
			m["cages"] = append(m["cages"].([]any), m["cages"].([]any)[0])
		}},
		{"cage apart", "a cage falls apart", apart},
		// A cage's cells backwards, and a cell past the last (review AD, N7: both were "a cage over the edge").
		{"cells out of order", "cage cells out of order", func(m map[string]any) {
			for x, c := range g.Cages {
				if len(c.Cells) > 1 {
					cells := slices.Clone(c.Cells)
					slices.Reverse(cells)
					m["cages"].([]any)[x].(map[string]any)["cells"] = cells
					return
				}
			}
			t.Fatal("no cage of two cells")
		}},
		{"cell over the edge", "a cage over the edge", func(m map[string]any) {
			last := m["cages"].([]any)[len(g.Cages)-1].(map[string]any)
			cells := slices.Clone(g.Cages[len(g.Cages)-1].Cells)
			cells[len(cells)-1] = g.Size * g.Size
			last["cells"] = cells
		}},
	}
	for _, c := range cases {
		var m map[string]any
		json.Unmarshal(b, &m)
		c.f(m)
		bad, _ := json.Marshal(m)
		if _, err := load(bad); err == nil || err.Error() != c.want {
			t.Errorf("%s: %v, want %q", c.name, err, c.want)
		}
	}
}

// TestTodayIsTheSameEverywhere: today's puzzle comes from the date: two tablets get the same, another day another.
func TestTodayIsTheSameEverywhere(t *testing.T) {
	defer func(f func() time.Time) { numsquare.Now = f }(numsquare.Now)
	numsquare.Now = func() time.Time { return time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC) }
	a := newOf(t, `{"size":5,"level":"medium","today":true}`, 1)
	b := newOf(t, `{"size":5,"level":"medium","today":true}`, 99)
	sa, _ := a.Save()
	sb, _ := b.Save()
	if a.Day != "2026-12-08" || string(sa) != string(sb) {
		t.Fatalf("today on two tablets: %s\n%s\n%s", a.Day, sa, sb)
	}
	numsquare.Now = func() time.Time { return time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC) }
	c := newOf(t, `{"size":5,"level":"medium","today":true}`, 1)
	if fmt.Sprint(a.Cages) == fmt.Sprint(c.Cages) {
		t.Fatal("the next day gives the same puzzle")
	}
	if v := c.View().(view); v.Day != "2026-12-09" {
		t.Fatalf("the view's day %q", v.Day)
	}
}

// TestSaveLoad: a game in play loads back the same; the hint mark is not kept.
func TestSaveLoad(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"hard"}`, 5)
	act(t, g, `{"hint":true}`)
	i := slices.Index(g.Values(), 0)
	act(t, g, fmt.Sprintf(`{"note":{"I":%d,"N":2}}`, i))
	act(t, g, `{"check":true}`)
	b, _ := g.Save()
	h, err := load(b)
	if err != nil {
		t.Fatal(err)
	}
	b2, _ := h.Save()
	if string(b) != string(b2) {
		t.Fatal("save after load differs")
	}
	g.Act(json.RawMessage(`{"check":true}`)) // clears the hint mark, as a load does
	vj, _ := json.Marshal(g.View())
	hj, _ := json.Marshal(h.View())
	if string(vj) != string(hj) {
		t.Fatalf("view after load differs:\n%s\n%s", vj, hj)
	}
}

// TestHostileSave: a save that lies is refused, never a crash.
func TestHostileSave(t *testing.T) {
	g := newOf(t, `{"size":5,"level":"medium"}`, 7)
	b, _ := g.Save()
	big := -1
	for k, c := range g.Cages {
		if len(c.Cells) >= 2 {
			big = k
		}
	}
	cg := func(m map[string]any, k int) map[string]any { return m["cages"].([]any)[k].(map[string]any) }
	cases := map[string]func(m map[string]any){
		"size":          func(m map[string]any) { m["size"] = 6 },
		"big size":      func(m map[string]any) { m["size"] = 1e9 },
		"level":         func(m map[string]any) { m["level"] = "wild" },
		"other level":   func(m map[string]any) { m["level"] = "easy" },
		"day":           func(m map[string]any) { m["day"] = "yesterday" },
		"givens":        func(m map[string]any) { m["givens"] = []int{1} },
		"given value":   func(m map[string]any) { m["givens"].([]any)[0] = 9 },
		"given added":   func(m map[string]any) { gv := m["givens"].([]any); gv[slices.Index(g.Givens, 0)] = 1 },
		"cells":         func(m map[string]any) { m["cells"] = []int{} },
		"cell value":    func(m map[string]any) { m["cells"].([]any)[1] = 6 },
		"cell negative": func(m map[string]any) { m["cells"].([]any)[1] = -1 },
		"notes":         func(m map[string]any) { m["notes"].([]any)[1] = 1 << 9 },
		"note zero bit": func(m map[string]any) { m["notes"].([]any)[1] = 1 },
		"no cages":      func(m map[string]any) { m["cages"] = []any{} },
		"cage off":      func(m map[string]any) { cg(m, big)["cells"].([]any)[0] = 25 },
		"cage under":    func(m map[string]any) { cg(m, big)["cells"].([]any)[0] = -1 },
		"cage twice":    func(m map[string]any) { cg(m, big)["cells"] = cg(m, (big+1)%len(g.Cages))["cells"] },
		"cage empty":    func(m map[string]any) { cg(m, big)["cells"] = []int{} },
		"cage of five":  func(m map[string]any) { cg(m, big)["cells"] = []int{0, 1, 2, 3, 4} },
		"cage apart": func(m map[string]any) {
			m["cages"] = append(m["cages"].([]any), map[string]any{"cells": []int{0, 24}, "op": "+", "res": 3})
		},
		"cage sign":   func(m map[string]any) { cg(m, big)["op"] = "%" },
		"cage result": func(m map[string]any) { cg(m, big)["res"] = 0 },
		"cage huge":   func(m map[string]any) { cg(m, big)["res"] = 1e12 },
		"cage float":  func(m map[string]any) { cg(m, big)["res"] = 2.5 },
		"cage extra":  func(m map[string]any) { cg(m, big)["colour"] = 1 },
		"undo":        func(m map[string]any) { m["undo"] = []map[string]int{{"i": 99, "val": 0, "note": 0}} },
		"undo value":  func(m map[string]any) { m["undo"] = []map[string]int{{"i": 1, "val": 9, "note": 0}} },
		"undo long":   func(m map[string]any) { m["undo"] = make([]map[string]int, numsquare.MaxUndo+1) },
		"mistakes":    func(m map[string]any) { m["mistakes"] = -3 },
		"hints":       func(m map[string]any) { m["hints"] = 1e12 },
		"extra":       func(m map[string]any) { m["sol"] = []int{1} },
	}
	for name, f := range cases {
		var c map[string]any
		json.Unmarshal(b, &c)
		f(c)
		bad, _ := json.Marshal(c)
		if _, err := load(bad); err == nil {
			t.Errorf("%s: the hostile save loaded", name)
		}
	}
	// A cage given a sign and result that its numbers also make may still be a puzzle with one answer: then it
	// must load and solve; never a crash.
	for _, op := range []string{"+", "-", "*", "/"} {
		var c map[string]any
		json.Unmarshal(b, &c)
		cg(c, big)["op"] = op
		bad, _ := json.Marshal(c)
		if h, err := load(bad); err == nil && h.(*state).Answer() == nil {
			t.Errorf("%s: loaded without an answer", op)
		}
	}
	for _, s := range []string{``, `null`, `[]`, `{"size":5`, strings.Repeat(`[`, 3000), `{"size":5,"cages":[` + strings.Repeat(`{},`, 20000) + `{}]}`} {
		if _, err := load([]byte(s)); err == nil {
			t.Errorf("%.30q loaded", s)
		}
	}
}

// TestCountersStopAtTheBound: a save at the bound of hints and mistakes, one more of each, and the own save loads.
func TestCountersStopAtTheBound(t *testing.T) {
	g := newOf(t, `{}`, 3)
	g.Hints, g.Mistakes = numsquare.MaxCount, numsquare.MaxCount
	b, _ := g.Save()
	h, err := load(b)
	if err != nil {
		t.Fatal(err)
	}
	s := h.(*state)
	i := slices.Index(s.Values(), 0)
	act(t, s, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, i, s.Answer()[i]%4+1))
	act(t, s, `{"hint":true}`)
	b, _ = s.Save()
	if _, err := load(b); err != nil || s.Hints != numsquare.MaxCount || s.Mistakes != numsquare.MaxCount {
		t.Fatalf("at the bound: %v, hints %d mistakes %d", err, s.Hints, s.Mistakes)
	}
}

// With a bound of 0 or 1 try, New gives the error and does not hang; a bound of 1 refuses some seeds of a
// level that needs notes.
func TestBoundOnTries(t *testing.T) {
	defer func(m int) { maxTries = m }(maxTries)
	for _, bound := range []int{0, 1} {
		maxTries = bound
		refused := 0
		for seed := range uint64(20) {
			done := make(chan error, 1)
			go func() {
				_, err := newGame(json.RawMessage(`{"size":6,"level":"medium"}`), kit.Rand(seed, 5))
				done <- err
			}()
			select {
			case err := <-done:
				if errors.Is(err, errNoPuzzle) {
					refused++
				} else if err != nil || bound == 0 {
					t.Fatalf("bound %d seed %d: %v", bound, seed, err)
				}
			case <-time.After(10 * time.Second):
				t.Fatalf("bound %d seed %d: New hangs", bound, seed)
			}
		}
		if refused == 0 {
			t.Errorf("bound %d: no seed of 20 refused", bound)
		}
	}
	if errNoPuzzle.Error() != "could not make a puzzle, try again" {
		t.Errorf("the message: %q", errNoPuzzle)
	}
}

// TRIES_MEASURE=1: the most tries and the slowest puzzle over 1,000 seeds per size and level (the bound stays
// far above it; the numbers are in the report).
func TestTriesMeasure(t *testing.T) {
	if os.Getenv("TRIES_MEASURE") == "" {
		t.Skip("set TRIES_MEASURE=1")
	}
	for _, n := range sizes {
		for _, lv := range levelNames {
			var mu sync.Mutex
			worst, sum := 0, 0
			var slow time.Duration
			seeds := make(chan uint64)
			var wg sync.WaitGroup
			for range 4 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for seed := range seeds {
						t0 := time.Now()
						_, k, err := generate(rand.New(rand.NewPCG(seed, 91)), n, lv)
						d := time.Since(t0)
						if err != nil {
							t.Error(err)
						}
						mu.Lock()
						worst, sum, slow = max(worst, k), sum+k, max(slow, d)
						mu.Unlock()
					}
				}()
			}
			for seed := range uint64(1000) {
				seeds <- seed
			}
			close(seeds)
			wg.Wait()
			t.Logf("%d %s: most tries %d, mean %.1f, slowest %v", n, lv, worst, float64(sum)/1000, slow)
		}
	}
}
