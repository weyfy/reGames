package shade

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"gamespaper/games/numsquare"
	"gamespaper/kit"
)

var levelNames = []string{"easy", "medium", "hard"}

// joined: the cells not black hang together by their sides (the tests' own walk).
func joined(n int, black []bool) bool {
	start, total := -1, 0
	for i, b := range black {
		if !b {
			total++
			if start < 0 {
				start = i
			}
		}
	}
	if start < 0 {
		return true
	}
	seen := map[int]bool{start: true}
	todo := []int{start}
	for len(todo) > 0 {
		i := todo[0]
		todo = todo[1:]
		r, c := i/n, i%n
		for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			rr, cc := r+d[0], c+d[1]
			j := rr*n + cc
			if rr >= 0 && rr < n && cc >= 0 && cc < n && !black[j] && !seen[j] {
				seen[j] = true
				todo = append(todo, j)
			}
		}
	}
	return len(seen) == total
}

// sameLine: the cells i and j share a row or a column.
func sameLine(n, i, j int) bool { return i != j && (i/n == j/n || i%n == j%n) }

// count counts the answers by plain search, cell by cell in order, black or white: a black cell may not touch a
// black one above or to its left, and its number must show elsewhere in its row or column; a white cell may not
// repeat a white number above or to its left. The full board needs the cells not black joined and every black
// cell's number white in its row or column. fixed: 1 black, 2 white, 0 open. It shares no code with the solver.
func count(n int, nums, fixed []int8, limit int) (int, []bool) {
	black := make([]bool, n*n)
	twin := make([]bool, n*n)
	for i := range nums {
		for j := range nums {
			if sameLine(n, i, j) && nums[i] == nums[j] {
				twin[i] = true
			}
		}
	}
	found := 0
	var first []bool
	var rec func(i int)
	rec = func(i int) {
		if found >= limit {
			return
		}
		if i == n*n {
			if !joined(n, black) {
				return
			}
			for k, b := range black {
				if !b {
					continue
				}
				ok := false
				for j := range nums {
					if sameLine(n, k, j) && nums[j] == nums[k] && !black[j] {
						ok = true
					}
				}
				if !ok {
					return
				}
			}
			if found == 0 {
				first = slices.Clone(black)
			}
			found++
			return
		}
		r, c := i/n, i%n
		if fixed[i] != 2 && twin[i] && (c == 0 || !black[i-1]) && (r == 0 || !black[i-n]) {
			black[i] = true
			rec(i + 1)
			black[i] = false
		}
		if fixed[i] != 1 {
			for j := 0; j < i; j++ {
				if !black[j] && sameLine(n, i, j) && nums[j] == nums[i] {
					return
				}
			}
			rec(i + 1)
		}
	}
	rec(0)
	return found, first
}

func blacks(sol []int8) []bool {
	out := make([]bool, len(sol))
	for i, m := range sol {
		out[i] = m == black
	}
	return out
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
// solver's; the level's tier is the lowest that solves it.
func TestEveryPuzzleHasOneAnswer(t *testing.T) {
	for _, n := range sizes {
		for _, lv := range levelNames {
			t.Run(fmt.Sprint(n, lv), func(t *testing.T) {
				t.Parallel()
				for seed := uint64(1); seed <= 200; seed++ {
					g := newOf(t, fmt.Sprintf(`{"size":%d,"level":%q}`, n, lv), seed)
					c, first := count(n, g.Nums, make([]int8, n*n), 2)
					if c != 1 || !slices.Equal(first, blacks(g.Answer())) {
						t.Fatalf("seed %d: %d answers", seed, c)
					}
					if tier := tierOf(n, g.Nums); tier != numsquare.Levels[lv] {
						t.Fatalf("seed %d: tier %d", seed, tier)
					}
				}
			})
		}
	}
}

// TestCountFindsTwo: the plain search sees every answer of a small board, and the rules cut the false ones.
func TestCountFindsTwo(t *testing.T) {
	nums := []int8{
		1, 2, 3, 4, 5,
		2, 3, 4, 5, 1,
		3, 4, 5, 1, 2,
		4, 5, 1, 2, 3,
		5, 1, 2, 3, 4,
	}
	if c, first := count(5, nums, make([]int8, 25), 5); c != 1 || slices.Contains(first, true) {
		t.Fatalf("a square without repeats: %d answers, want the one with no black", c)
	}
	// The top row 1 2 3 4 1, the last column 1 1 2 3 4: black in cell 4, or black in cells 0 and 9.
	nums[4] = 1
	c, _ := count(5, nums, make([]int8, 25), 5)
	if c != 2 {
		t.Fatalf("a pair at both ends of a row and a pair in a column: %d answers, want 2", c)
	}
	if _, _, _, ok := solve(5, nums, 3); ok {
		t.Fatal("the solver finished a board with two answers")
	}
	// Fix cell 0 white: one answer, cell 4 black.
	fixed := make([]int8, 25)
	fixed[0] = white
	if c, first := count(5, nums, fixed, 5); c != 1 || !first[4] {
		t.Fatalf("with cell 0 white: %d answers", c)
	}
	if !joined(3, []bool{false, true, false, false, false, false, false, true, false}) ||
		joined(3, []bool{false, true, false, true, false, false, false, false, false}) {
		t.Fatal("the tests' own walk")
	}
}

// TestGeneratorTime: a guard against a maker that hangs, no more: a puzzle of the largest size at each level in 5 s
// at most. Alone on this machine the slowest took 0.01 s (2026-12-12); a wall clock says little on a busy machine,
// so the bound is wide.
func TestGeneratorTime(t *testing.T) {
	for _, lv := range levelNames {
		var worst time.Duration
		for seed := uint64(1); seed <= 30; seed++ {
			t0 := time.Now()
			if _, err := Generate(kit.Rand(seed, 9), 8, lv); err != nil {
				t.Fatal(err)
			}
			worst = max(worst, time.Since(t0))
		}
		t.Logf("8 x 8 %s: slowest of 30 puzzles %v", lv, worst)
		if worst > 5*time.Second {
			t.Fatalf("a puzzle took %v", worst)
		}
	}
}

// TestPlayToTheEnd: the answer's black cells solve the puzzle, with one mistake on the way; rings need not be
// set; then a mark is refused, Undo still works.
func TestPlayToTheEnd(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"medium"}`, 4)
	sol := g.Answer()
	w := slices.Index(sol, white)
	act(t, g, fmt.Sprintf(`{"mark":{"I":%d,"M":1}}`, w)) // black on a white cell: a mistake
	act(t, g, fmt.Sprintf(`{"mark":{"I":%d,"M":2}}`, w))
	last := -1
	for i, m := range sol {
		if m != black {
			continue
		}
		if g.Solved() {
			t.Fatal("solved before the last black cell")
		}
		act(t, g, fmt.Sprintf(`{"mark":{"I":%d,"M":1}}`, i))
		last = i
	}
	v := g.View().(view)
	if !v.Solved || v.Status != "Solved." || v.Mistakes != 1 || v.Record != "6medium" || v.Repeats != 0 || v.Split {
		t.Fatalf("view at the end: %+v", v)
	}
	refuse(t, g, fmt.Sprintf(`{"mark":{"I":%d,"M":0}}`, last))
	refuse(t, g, `{"hint":true}`)
	act(t, g, `{"undo":true}`)
	if g.Solved() {
		t.Fatal("undo of the last black: still solved")
	}
}

// TestIllegal: a mark out of range, the same mark again, an unknown action, bad options.
func TestIllegal(t *testing.T) {
	g := newOf(t, `{}`, 2)
	refuse(t, g, `{"undo":true}`)
	refuse(t, g, `{"mark":{"I":0,"M":3}}`)
	refuse(t, g, `{"mark":{"I":0,"M":-1}}`)
	refuse(t, g, `{"mark":{"I":25,"M":1}}`)
	refuse(t, g, `{"mark":{"I":0,"M":0}}`)
	refuse(t, g, `{"set":{"I":0,"N":1}}`)
	refuse(t, g, `{"jump":1}`)
	for _, o := range []string{`{"size":10}`, `{"size":4}`, `{"size":7}`, `{"level":"wild"}`, `{"size":"5"}`, `{"colour":1}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("new game %s was taken", o)
		}
	}
}

// TestViewRules: black cells that touch, a number twice in white rings and black cells that cut the white ones
// apart are named, each with its sentence; repeats count down.
func TestViewRules(t *testing.T) {
	g := newOf(t, `{"size":5,"level":"easy"}`, 3)
	n := g.Size
	start := g.View().(view)
	if start.Repeats == 0 || start.Status != fmt.Sprintf("%d repeats left in the lines.", start.Repeats) {
		t.Fatalf("at the start: %d repeats, %q", start.Repeats, start.Status)
	}
	act(t, g, `{"mark":{"I":0,"M":1}}`)
	act(t, g, `{"mark":{"I":1,"M":1}}`)
	v := g.View().(view)
	if !slices.Equal(v.Clash, []int{0, 1}) || v.Status != "Two black cells touch." {
		t.Fatalf("touch: %v %q", v.Clash, v.Status)
	}
	act(t, g, `{"undo":true}`)
	act(t, g, `{"undo":true}`)
	// Two equal numbers in a row, both ringed.
	a, b := -1, -1
	for i := 0; i < n*n && a < 0; i++ {
		for j := i + 1; j < i/n*n+n; j++ {
			if g.Nums[i] == g.Nums[j] {
				a, b = i, j
				break
			}
		}
	}
	if a < 0 {
		t.Fatal("no repeat in a row")
	}
	act(t, g, fmt.Sprintf(`{"mark":{"I":%d,"M":2}}`, a))
	act(t, g, fmt.Sprintf(`{"mark":{"I":%d,"M":2}}`, b))
	v = g.View().(view)
	if !slices.Equal(v.Clash, []int{a, b}) || v.Status != "A number shows twice in white rings." {
		t.Fatalf("twice: %v %q", v.Clash, v.Status)
	}
	act(t, g, `{"undo":true}`)
	act(t, g, `{"undo":true}`)
	// The corner cut off: black right of it and below it.
	act(t, g, `{"mark":{"I":1,"M":1}}`)
	act(t, g, fmt.Sprintf(`{"mark":{"I":%d,"M":1}}`, n))
	v = g.View().(view)
	if !v.Split || len(v.Clash) != 0 || v.Status != "The black cells cut the white cells apart." {
		t.Fatalf("split: %v %v %q", v.Split, v.Clash, v.Status)
	}
}

// TestCheckAndOff: a wrong mark is in off at once and in wrong after Check only; a right one in neither.
func TestCheckAndOff(t *testing.T) {
	g := newOf(t, `{"size":5,"level":"easy"}`, 6)
	sol := g.Answer()
	w, b := slices.Index(sol, white), slices.Index(sol, black)
	act(t, g, fmt.Sprintf(`{"mark":{"I":%d,"M":1}}`, w))
	act(t, g, fmt.Sprintf(`{"mark":{"I":%d,"M":1}}`, b))
	v := g.View().(view)
	if !slices.Equal(v.Off, []int{w}) || len(v.Wrong) != 0 {
		t.Fatalf("before Check: off %v wrong %v", v.Off, v.Wrong)
	}
	act(t, g, `{"check":true}`)
	v = g.View().(view)
	if !slices.Equal(v.Wrong, []int{w}) || !v.Checked {
		t.Fatalf("after Check: wrong %v", v.Wrong)
	}
	if !strings.Contains(v.Status, "wrong") && !strings.Contains(v.Status, "touch") && !strings.Contains(v.Status, "apart") {
		t.Fatalf("status %q", v.Status)
	}
}

// TestHintsFollow: hints alone solve 200 puzzles of every size and level, and the cell each hint names follows
// from the reason it gives: a single step or a pattern by the board as it stands; a what-if leaves no answer with
// the other colour in that cell.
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
					before := slices.Clone(g.Marks)
					act(t, g, `{"hint":true}`)
					v := g.View().(view)
					i := v.Hint
					m := g.Marks[i]
					if m != g.Answer()[i] || before[i] != open {
						t.Fatalf("seed %d: hint at %d gave %d over %d", seed, i, m, before[i])
					}
					checkReason(t, n, g.Nums, before, i, m, v.Why)
				}
				if v := g.View().(view); v.Mistakes != g.Hints {
					t.Fatalf("seed %d: mistakes %d, hints %d", seed, v.Mistakes, g.Hints)
				}
			}
		})
	}
}

func whyOf(why string) int {
	return slices.Index(reasons[:], why)
}

func checkReason(t *testing.T, n int, nums, marks []int8, i int, m int8, why string) {
	t.Helper()
	fail := func() { t.Fatalf("cell %d (%d) %d: %q does not follow, marks %v", i, nums[i], m, why, marks) }
	inLine := func(j int) bool { return sameLine(n, i, j) }
	k := whyOf(why)
	switch k {
	case whyTouch:
		if m != white || !slices.ContainsFunc([]int{i - 1, i + 1, i - n, i + n}, func(j int) bool {
			return j >= 0 && j < n*n && (j/n == i/n || j%n == i%n) && marks[j] == black
		}) {
			fail()
		}
	case whySame:
		ok := false
		for j := range nums {
			ok = ok || inLine(j) && nums[j] == nums[i] && marks[j] == white
		}
		if m != black || !ok {
			fail()
		}
	case whyAlone:
		for j := range nums {
			if inLine(j) && nums[j] == nums[i] && marks[j] != black {
				fail()
			}
		}
		if m != white {
			fail()
		}
	case whyBetween:
		r, c := i/n, i%n
		row := c > 0 && c < n-1 && nums[i-1] == nums[i+1]
		col := r > 0 && r < n-1 && nums[i-n] == nums[i+n]
		if m != white || !row && !col {
			fail()
		}
	case whyPair:
		ok := false
		for j := range nums {
			for _, d := range []int{1, n} {
				e := j + d
				if e >= n*n || d == 1 && e/n != j/n || j == i || e == i {
					continue
				}
				if nums[j] == nums[i] && nums[e] == nums[i] && inLine(j) && inLine(e) {
					ok = true
				}
			}
		}
		if m != black || !ok {
			fail()
		}
	case whyCut:
		b := make([]bool, n*n)
		for j, x := range marks {
			b[j] = x == black
		}
		b[i] = true
		if m != white || joined(n, b) {
			fail()
		}
	default:
		// A what-if: the other colour, its rule broken within MaxDepth more marks at a named place, and the
		// other colour leaves no answer.
		w := ifSays.FindStringSubmatch(why)
		if w == nil {
			t.Fatalf("cell %d: a reason of no kind: %q", i, why)
		}
		other, so := black, "stays white"
		if m == black {
			other, so = white, "goes black"
		}
		d, _ := strconv.Atoi(w[3])
		if w[1] != map[int8]string{black: "black", white: "white"}[other] || w[5] != so || d > numsquare.MaxDepth ||
			!strings.Contains(w[4], "row ") && w[4] != "the white cells would fall apart" {
			fail()
		}
		fixed := slices.Clone(marks)
		fixed[i] = other
		if c, _ := count(n, nums, fixed, 1); c != 0 {
			fail()
		}
	}
}

var ifSays = regexp.MustCompile(`^If this cell were (black|white), (at once|after 1 more mark|after (\d+) more marks) (.+)\. So it (stays white|goes black)\.$`)

// TestButtons: the real game takes the page's message of every button: a tap (black, ring, clear), Undo, Check,
// Hint.
func TestButtons(t *testing.T) {
	g := newOf(t, `{"size":5,"level":"easy"}`, 3)
	sol := g.Answer()
	i := slices.Index(sol, white)
	for _, m := range []int8{black, white, open} {
		act(t, g, fmt.Sprintf(`{"mark":{"I":%d,"M":%d}}`, i, m))
		if g.Marks[i] != m {
			t.Fatalf("mark %d: %d", m, g.Marks[i])
		}
	}
	act(t, g, `{"undo":true}`)
	if g.Marks[i] != white {
		t.Fatalf("undo: %d", g.Marks[i])
	}
	act(t, g, fmt.Sprintf(`{"mark":{"I":%d,"M":%d}}`, i, black))
	act(t, g, `{"check":true}`)
	if v := g.View().(view); !v.Checked || !slices.Contains(v.Wrong, i) {
		t.Fatalf("check: %v %v", v.Checked, v.Wrong)
	}
	act(t, g, `{"hint":true}`)
	if v := g.View().(view); v.Hint != i || g.Marks[i] != open {
		t.Fatalf("hint with a wrong mark: %d %d", v.Hint, g.Marks[i])
	}
	act(t, g, `{"hint":true}`)
	if v := g.View().(view); v.Hint < 0 || g.Marks[v.Hint] != sol[v.Hint] || v.Why == "" {
		t.Fatalf("hint: %d %q", v.Hint, v.Why)
	}
}

// TestStrongIsFair: 200 Strong puzzles of every size need at most MaxIfs what-ifs, each with its rule broken
// within MaxDepth more marks, and each gives the answer's colour (the count's answer).
func TestStrongIsFair(t *testing.T) {
	for _, n := range sizes {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			most, deepest := 0, 0
			for seed := uint64(1); seed <= 200; seed++ {
				g := newOf(t, fmt.Sprintf(`{"size":%d,"level":"hard"}`, n), 5000+seed)
				c, first := count(n, g.Nums, make([]int8, n*n), 2)
				if c != 1 || tierOf(n, g.Nums) != 3 {
					t.Fatalf("seed %d: %d answers", seed, c)
				}
				_, steps, _, ok := solve(n, g.Nums, 3)
				ifs := 0
				for _, st := range steps {
					if st.Why != whyIfBlack && st.Why != whyIfWhite {
						continue
					}
					ifs++
					if st.If.depth > numsquare.MaxDepth || st.If.i != st.I || st.If.try == st.M || first[st.I] != (st.M == black) {
						t.Fatalf("seed %d: what-if %+v", seed, st)
					}
					deepest = max(deepest, st.If.depth)
				}
				if !ok || ifs == 0 || ifs > numsquare.MaxIfs {
					t.Fatalf("seed %d: %d what-ifs", seed, ifs)
				}
				most = max(most, ifs)
			}
			t.Logf("%d x %d Strong, 200 puzzles: at most %d what-ifs, the deepest %d more marks", n, n, most, deepest)
		})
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

// TestTodayIsTheSameEverywhere: today's puzzle comes from the date: two tablets get the same, another day another.
func TestTodayIsTheSameEverywhere(t *testing.T) {
	defer func(f func() time.Time) { numsquare.Now = f }(numsquare.Now)
	numsquare.Now = func() time.Time { return time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC) }
	a := newOf(t, `{"size":6,"level":"medium","today":true}`, 1)
	b := newOf(t, `{"size":6,"level":"medium","today":true}`, 99)
	sa, _ := a.Save()
	sb, _ := b.Save()
	if a.Day != "2026-12-08" || string(sa) != string(sb) {
		t.Fatalf("today on two tablets: %s\n%s\n%s", a.Day, sa, sb)
	}
	numsquare.Now = func() time.Time { return time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC) }
	c := newOf(t, `{"size":6,"level":"medium","today":true}`, 1)
	if slices.Equal(a.Nums, c.Nums) {
		t.Fatal("the next day gives the same puzzle")
	}
	if v := c.View().(view); v.Day != "2026-12-09" {
		t.Fatalf("the view's day %q", v.Day)
	}
}

// TestSaveLoad: a game in play loads back the same; the hint mark is not kept.
func TestSaveLoad(t *testing.T) {
	g := newOf(t, `{"size":8,"level":"hard"}`, 5)
	act(t, g, `{"hint":true}`)
	i := slices.Index(g.Marks, open)
	act(t, g, fmt.Sprintf(`{"mark":{"I":%d,"M":2}}`, i))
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
	g := newOf(t, `{"size":6,"level":"medium"}`, 7)
	b, _ := g.Save()
	cases := map[string]func(m map[string]any){
		"size":         func(m map[string]any) { m["size"] = 5 },
		"size 10":      func(m map[string]any) { m["size"] = 10 },
		"big size":     func(m map[string]any) { m["size"] = 1e9 },
		"level":        func(m map[string]any) { m["level"] = "wild" },
		"other level":  func(m map[string]any) { m["level"] = "hard" },
		"day":          func(m map[string]any) { m["day"] = "yesterday" },
		"nums":         func(m map[string]any) { m["nums"] = []int{1} },
		"num zero":     func(m map[string]any) { m["nums"].([]any)[0] = 0 },
		"num over":     func(m map[string]any) { m["nums"].([]any)[0] = 7 },
		"nums all one": func(m map[string]any) { m["nums"] = make([]int, 36) },
		"marks":        func(m map[string]any) { m["marks"] = []int{} },
		"mark over":    func(m map[string]any) { m["marks"].([]any)[1] = 3 },
		"mark under":   func(m map[string]any) { m["marks"].([]any)[1] = -1 },
		"mark float":   func(m map[string]any) { m["marks"].([]any)[1] = 0.5 },
		"undo":         func(m map[string]any) { m["undo"] = []map[string]int{{"i": 99, "mark": 0}} },
		"undo mark":    func(m map[string]any) { m["undo"] = []map[string]int{{"i": 1, "mark": 7}} },
		"undo long":    func(m map[string]any) { m["undo"] = make([]map[string]int, numsquare.MaxUndo+1) },
		"mistakes":     func(m map[string]any) { m["mistakes"] = -3 },
		"hints":        func(m map[string]any) { m["hints"] = 1e12 },
		"extra":        func(m map[string]any) { m["sol"] = []int{1} },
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
	// Any one number changed: refused, or still a puzzle of its level with one answer.
	for i := 0; i < 36; i++ {
		for k := 1; k <= 6; k++ {
			var c map[string]any
			json.Unmarshal(b, &c)
			c["nums"].([]any)[i] = k
			bad, _ := json.Marshal(c)
			if h, err := load(bad); err == nil {
				s := h.(*state)
				if n, _ := count(6, s.Nums, make([]int8, 36), 2); n != 1 || s.Answer() == nil {
					t.Errorf("number %d = %d: loaded with %d answers", i, k, n)
				}
			}
		}
	}
	for _, s := range []string{``, `null`, `[]`, `{"size":5`, strings.Repeat(`[`, 3000), `{"size":5,"nums":[` + strings.Repeat(`1,`, 200000) + `1]}`} {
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
	w := slices.Index(s.Answer(), white)
	act(t, s, fmt.Sprintf(`{"mark":{"I":%d,"M":1}}`, w))
	act(t, s, `{"hint":true}`)
	b, _ = s.Save()
	if _, err := load(b); err != nil || s.Hints != numsquare.MaxCount || s.Mistakes != numsquare.MaxCount {
		t.Fatalf("at the bound: %v, hints %d mistakes %d", err, s.Hints, s.Mistakes)
	}
}

// With a bound of 0 or 1 try, New gives the error and does not hang; a bound of 1 refuses some seeds.
func TestBoundOnTries(t *testing.T) {
	defer func(m int) { maxTries = m }(maxTries)
	for _, bound := range []int{0, 1} {
		maxTries = bound
		refused := 0
		for seed := range uint64(20) {
			done := make(chan error, 1)
			go func() {
				_, err := newGame(json.RawMessage(`{"size":8,"level":"hard"}`), kit.Rand(seed, 5))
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
