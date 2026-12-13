package greater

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

// nextTo: the cell beside cell i across sign k (the tests' own walk), or -1 off the board.
func nextTo(n, k int) int {
	i := k / 2
	r, c := i/n, i%n
	if k%2 == 0 {
		c++
	} else {
		r++
	}
	if r >= n || c >= n {
		return -1
	}
	return r*n + c
}

// signMet: sign k has no mark, a cell is empty, or the two numbers meet it.
func signMet(n int, signs []int, board []int8, k int) bool {
	a, b := board[k/2], board[max(nextTo(n, k), 0)]
	switch {
	case signs[k] == 0 || a == 0 || b == 0:
		return true
	case signs[k] == 1:
		return a < b
	default:
		return a > b
	}
}

// count counts the answers by plain search (numsquare.SearchFit): a number fits a cell when every sign
// between the cell and a filled neighbour holds, and when it leaves room for the chains of signs through the
// cell (a cell above a chain of k smaller cells holds at least k + 1); a full board meets every sign. It shares
// no code with the solver or the clues.
func count(n int, signs []int, board []int8, limit int) (int, []int8) {
	// less[i]: the cells beside i that the signs make smaller; more[i]: larger.
	less, more := make([][]int, n*n), make([][]int, n*n)
	for k, s := range signs {
		j := nextTo(n, k)
		if s == 0 || j < 0 {
			continue
		}
		i := k / 2
		if s == 2 {
			i, j = j, i
		}
		less[j], more[i] = append(less[j], i), append(more[i], j)
	}
	chain := func(next [][]int) []int {
		depth, state := make([]int, n*n), make([]int, n*n) // state 1: on the walk, 2: done
		var walk func(i int) int
		walk = func(i int) int {
			switch state[i] {
			case 1:
				return n * n // a ring of signs: no number fits
			case 2:
				return depth[i]
			}
			state[i] = 1
			for _, j := range next[i] {
				depth[i] = max(depth[i], 1+walk(j))
			}
			state[i] = 2
			return depth[i]
		}
		for i := range depth {
			walk(i)
		}
		return depth
	}
	down, up := chain(less), chain(more)
	fits := func(b []int8, i int, v int8) bool {
		if int(v) <= down[i] || int(v) > n-up[i] {
			return false
		}
		b[i] = v
		defer func() { b[i] = 0 }()
		for _, k := range []int{2 * i, 2*i + 1, 2 * (i - 1), 2*(i-n) + 1} {
			if k >= 0 && k < len(signs) && (k/2 == i || nextTo(n, k) == i) && !signMet(n, signs, b, k) {
				return false
			}
		}
		return true
	}
	holds := func(b []int8) bool {
		for k := range signs {
			if !signMet(n, signs, b, k) {
				return false
			}
		}
		return true
	}
	// Givens that break the chains: no answer (SearchFit does not ask fits for filled cells).
	for i, v := range board {
		if v != 0 && (int(v) <= down[i] || int(v) > n-up[i]) {
			return 0, nil
		}
	}
	return numsquare.SearchFit(n, board, fits, holds, limit)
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

// TestEveryPuzzleHasOneAnswer: 200 puzzles a size and level: the plain search finds exactly one answer, the
// solver's; the level's tier is the lowest that solves it; the signs are the answer's.
func TestEveryPuzzleHasOneAnswer(t *testing.T) {
	for _, n := range sizes {
		for _, lv := range levelNames {
			t.Run(fmt.Sprint(n, lv), func(t *testing.T) {
				t.Parallel()
				for seed := uint64(1); seed <= 200; seed++ {
					g := newOf(t, fmt.Sprintf(`{"size":%d,"level":%q}`, n, lv), seed)
					c, first := count(n, g.Signs, g.Givens, 2)
					if c != 1 || !slices.Equal(first, g.Answer()) {
						t.Fatalf("seed %d: %d answers", seed, c)
					}
					if tier := numsquare.Tier(n, &clues{n: n, signs: g.Signs}, g.Givens); tier != numsquare.Levels[lv] {
						t.Fatalf("seed %d: tier %d", seed, tier)
					}
					for k := range g.Signs {
						if g.Signs[k] != 0 && (nextTo(n, k) < 0 || !signMet(n, g.Signs, g.Answer(), k)) {
							t.Fatalf("seed %d: sign %d is not the answer's", seed, k)
						}
					}
				}
			})
		}
	}
}

// TestCountFindsTwo: the plain search sees a second answer, and a sign cuts it.
func TestCountFindsTwo(t *testing.T) {
	sq := []int8{1, 2, 3, 4, 3, 4, 1, 2, 2, 1, 4, 3, 4, 3, 2, 1}
	open := slices.Clone(sq)
	open[0], open[1], open[8], open[9] = 0, 0, 0, 0 // rows 0 and 2 may swap 1 2 and 2 1
	signs := make([]int, 32)
	if c, _ := count(4, signs, open, 5); c != 2 {
		t.Fatalf("no signs: %d answers, want 2", c)
	}
	if numsquare.Solves(4, &clues{n: 4, signs: signs}, open, 3) {
		t.Fatal("the solver filled a puzzle with two answers")
	}
	signs[0] = 1 // cell 0 is less than cell 1
	if c, first := count(4, signs, open, 5); c != 1 || !slices.Equal(first, sq) {
		t.Fatalf("with the sign: %d answers", c)
	}
	if !numsquare.Solves(4, &clues{n: 4, signs: signs}, open, 3) {
		t.Fatal("the solver does not fill it")
	}
	signs[1] = 2 // cell 0 greater than cell 4, which holds 3: neither 1 nor 2 is
	if c, _ := count(4, signs, open, 5); c != 0 {
		t.Fatalf("signs no answer meets: %d answers", c)
	}
	if nextTo(4, 7) != 7 || nextTo(4, 6) != -1 || nextTo(4, 31) != -1 || nextTo(4, 2*14) != 15 {
		t.Fatal("the tests' own walk")
	}
}

// TestGeneratorTime: a guard against a maker that hangs, no more: a puzzle of the largest size at each level in 5 s
// at most. Alone on this machine the slowest took 0.06 s (2026-12-12); a wall clock says little on a busy machine,
// so the bound is wide.
func TestGeneratorTime(t *testing.T) {
	for _, lv := range levelNames {
		var worst time.Duration
		for seed := uint64(1); seed <= 30; seed++ {
			t0 := time.Now()
			if _, err := Generate(kit.Rand(seed, 9), 7, lv); err != nil {
				t.Fatal(err)
			}
			worst = max(worst, time.Since(t0))
		}
		t.Logf("7 x 7 %s: slowest of 30 puzzles %v", lv, worst)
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
	for _, o := range []string{`{"size":8}`, `{"size":3}`, `{"level":"wild"}`, `{"size":"4"}`, `{"colour":1}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("new game %s was taken", o)
		}
	}
}

// TestViewSigns: a sign between two numbers that do not meet it is named, with its two cells and the
// sentence; the answer's numbers name none.
func TestViewSigns(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"hard"}`, 3)
	n := g.Size
	sol := g.Answer()
	k := slices.IndexFunc(g.Signs, func(s int) bool { return s != 0 })
	a, b := k/2, nextTo(n, k)
	if g.Givens[a] != 0 || g.Givens[b] != 0 {
		t.Skip("a given in the way")
	}
	act(t, g, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, a, sol[a]))
	act(t, g, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, b, sol[b]))
	if v := g.View().(view); len(v.Bad) != 0 {
		t.Fatalf("the answer's numbers break %v", v.Bad)
	}
	act(t, g, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, a, sol[b]))
	act(t, g, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, b, sol[a]))
	v := g.View().(view)
	if !slices.Equal(v.Bad, []int{k}) || !slices.Contains(v.Clash, a) || !slices.Contains(v.Clash, b) {
		t.Fatalf("sign %d not named: %v %v", k, v.Bad, v.Clash)
	}
	if !strings.Contains(v.Status, "repeats") && v.Status != "A sign between two numbers is not met." {
		t.Fatalf("status %q", v.Status)
	}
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

// fitsHere: w in cell i meets every sign beside it, with the board's numbers in its neighbours; an empty
// neighbour needs a number it may still take (not in its row or column) on the sign's side of w. The plain form
// of a single step: what a person sees from the board, the two lines and the signs beside the cell.
func fitsHere(n int, signs []int, board []int8, i int, w int8) bool {
	b := slices.Clone(board)
	b[i] = w
	for k := range signs {
		j := nextTo(n, k)
		if signs[k] == 0 || (k/2 != i && j != i) {
			continue
		}
		o := j
		if j == i {
			o = k / 2
		}
		if b[o] != 0 {
			if !signMet(n, signs, b, k) {
				return false
			}
			continue
		}
		ok := false
		for x := int8(1); int(x) <= n && !ok; x++ {
			if x == w && (o/n == i/n || o%n == i%n) || inLines(n, b, o, x) {
				continue
			}
			b[o] = x
			ok = signMet(n, signs, b, k)
			b[o] = 0
		}
		if !ok {
			return false
		}
	}
	return true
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
// from the reason it gives: a single step by the board and the two lines alone; any other step leaves no answer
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
					checkReason(t, n, g.Signs, before, i, val, v.Why)
				}
				if v := g.View().(view); v.Mistakes != g.Hints {
					t.Fatalf("seed %d: mistakes %d, hints %d", seed, v.Mistakes, g.Hints)
				}
			}
		})
	}
}

func checkReason(t *testing.T, n int, cs []int, board []int8, i int, v int8, why string) {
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
		numtest.CheckReason(t, n, board, regions(n, cs), words, i, v, why, func(b []int8) int {
			c, _ := count(n, cs, b, 1)
			return c
		})
	}
}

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
				k, sol := count(n, g.Signs, g.Givens, 2)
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

// TestPairsCount: how many Fair puzzles need the pairs step (without it, notes alone do not solve them).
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

// TestEasyAsHard: an easy puzzle saved as Strong is refused (L4 of review AA: the level check on load).
func TestEasyAsHard(t *testing.T) {
	g := newOf(t, `{"size":5,"level":"easy"}`, 7)
	b, _ := g.Save()
	var m map[string]any
	json.Unmarshal(b, &m)
	m["level"] = "hard"
	bad, _ := json.Marshal(m)
	if _, err := load(bad); err == nil || err.Error() != "the puzzle is not one of this level with one answer" {
		t.Fatalf("easy as hard: %v", err)
	}
}

func cluesOf(g *state) numsquare.Clues { return &clues{n: g.Size, signs: g.Signs} }

// regions: each sign, as the plain notes check sees it.
func regions(n int, signs []int) []numtest.Region {
	var out []numtest.Region
	for k, s := range signs {
		j := nextTo(n, k)
		if s == 0 || j < 0 {
			continue
		}
		out = append(out, numtest.Region{Cells: []int{k / 2, j}, Meets: func(vals []int8) bool {
			if s == 1 {
				return vals[0] < vals[1]
			}
			return vals[0] > vals[1]
		}})
	}
	return out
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
	if fmt.Sprint(a.Signs, a.Givens) == fmt.Sprint(c.Signs, c.Givens) {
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
	cases := map[string]func(m map[string]any){
		"size":           func(m map[string]any) { m["size"] = 6 },
		"big size":       func(m map[string]any) { m["size"] = 1e9 },
		"level":          func(m map[string]any) { m["level"] = "wild" },
		"other level":    func(m map[string]any) { m["level"] = "easy" },
		"day":            func(m map[string]any) { m["day"] = "yesterday" },
		"givens":         func(m map[string]any) { m["givens"] = []int{1} },
		"given value":    func(m map[string]any) { m["givens"].([]any)[0] = 9 },
		"cells":          func(m map[string]any) { m["cells"] = []int{} },
		"cell value":     func(m map[string]any) { m["cells"].([]any)[1] = 6 },
		"cell negative":  func(m map[string]any) { m["cells"].([]any)[1] = -1 },
		"notes":          func(m map[string]any) { m["notes"].([]any)[1] = 1 << 9 },
		"note zero bit":  func(m map[string]any) { m["notes"].([]any)[1] = 1 },
		"no signs":       func(m map[string]any) { m["signs"] = []any{} },
		"signs short":    func(m map[string]any) { m["signs"] = m["signs"].([]any)[1:] },
		"sign over":      func(m map[string]any) { m["signs"].([]any)[0] = 3 },
		"sign under":     func(m map[string]any) { m["signs"].([]any)[0] = -1 },
		"sign float":     func(m map[string]any) { m["signs"].([]any)[0] = 1.5 },
		"sign off right": func(m map[string]any) { m["signs"].([]any)[2*4] = 1 },
		"sign off below": func(m map[string]any) { m["signs"].([]any)[2*24+1] = 2 },
		"signs cleared":  func(m map[string]any) { m["signs"] = make([]int, 50) },
		"undo":           func(m map[string]any) { m["undo"] = []map[string]int{{"i": 99, "val": 0, "note": 0}} },
		"undo value":     func(m map[string]any) { m["undo"] = []map[string]int{{"i": 1, "val": 9, "note": 0}} },
		"undo long":      func(m map[string]any) { m["undo"] = make([]map[string]int, numsquare.MaxUndo+1) },
		"mistakes":       func(m map[string]any) { m["mistakes"] = -3 },
		"hints":          func(m map[string]any) { m["hints"] = 1e12 },
		"extra":          func(m map[string]any) { m["sol"] = []int{1} },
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
	// Any one sign changed: refused, or still a puzzle of its level with one answer that then solves.
	for k := 0; k < 50; k++ {
		for x := 0; x <= 2; x++ {
			var c map[string]any
			json.Unmarshal(b, &c)
			c["signs"].([]any)[k] = x
			bad, _ := json.Marshal(c)
			if h, err := load(bad); err == nil && h.(*state).Answer() == nil {
				t.Errorf("sign %d = %d: loaded without an answer", k, x)
			}
		}
	}
	for _, s := range []string{``, `null`, `[]`, `{"size":5`, strings.Repeat(`[`, 3000), `{"size":5,"signs":[` + strings.Repeat(`1,`, 200000) + `1]}`} {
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

// With a bound of 0 or 1 try, New gives the error and does not hang; a bound of 1 refuses some seeds of the
// level that needs a what-if.
func TestBoundOnTries(t *testing.T) {
	defer func(m int) { maxTries = m }(maxTries)
	for _, bound := range []int{0, 1} {
		maxTries = bound
		refused := 0
		for seed := range uint64(20) {
			done := make(chan error, 1)
			go func() {
				_, err := newGame(json.RawMessage(`{"size":4,"level":"hard"}`), kit.Rand(seed, 5))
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
