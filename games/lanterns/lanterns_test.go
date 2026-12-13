package lanterns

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
	"sync/atomic"
	"testing"
	"time"

	"gamespaper/games/numsquare"
	"gamespaper/kit"
)

var levelNames = []string{"easy", "medium", "hard"}

// The tests' own view of a grid, sharing no code with the solver.

// seen: the white cells cell i sees in its row and column, up to a black cell or the edge.
func seen(n int, grid []int8, i int) []int {
	var out []int
	for _, d := range [][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
		for r, c := i/n+d[0], i%n+d[1]; r >= 0 && r < n && c >= 0 && c < n && grid[r*n+c] == white; r, c = r+d[0], c+d[1] {
			out = append(out, r*n+c)
		}
	}
	return out
}

// beside: the cells at the four sides of cell i.
func beside(n, i int) []int {
	var out []int
	r, c := i/n, i%n
	for _, d := range [][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
		if rr, cc := r+d[0], c+d[1]; rr >= 0 && rr < n && cc >= 0 && cc < n {
			out = append(out, rr*n+cc)
		}
	}
	return out
}

// litBy: cell i holds a lantern or sees one.
func litBy(n int, grid []int8, lamps []bool, i int) bool {
	if lamps[i] {
		return true
	}
	return slices.ContainsFunc(seen(n, grid, i), func(j int) bool { return lamps[j] })
}

// count counts the answers by plain search, white cell by white cell in order, a lantern or none: a lantern may
// not see a lantern already set; a number never has more lanterns beside it than it says, and has exactly that
// many once its last side is passed; a cell is lit once the last cell it sees is passed. fixed: 1 a lantern,
// 2 none, 0 open. It shares no code with the solver.
func count(n int, grid, fixed []int8, limit int) (int, []bool) {
	lamps := make([]bool, n*n)
	// done[i]: the numbers and the white cells whose last side or last seen cell is cell i.
	nums, cells := make([][]int, n*n), make([][]int, n*n)
	for i, x := range grid {
		last := i
		if x == white {
			for _, j := range seen(n, grid, i) {
				last = max(last, j)
			}
			cells[last] = append(cells[last], i)
		} else if x != plain {
			for _, j := range beside(n, i) {
				last = max(last, j)
			}
			nums[last] = append(nums[last], i)
		}
	}
	near := func(c int) int {
		k := 0
		for _, j := range beside(n, c) {
			if lamps[j] {
				k++
			}
		}
		return k
	}
	found := 0
	var first []bool
	var rec func(i int)
	rec = func(i int) {
		if found >= limit {
			return
		}
		if i > 0 {
			for _, c := range nums[i-1] {
				if near(c) != int(grid[c]) {
					return
				}
			}
			for _, x := range cells[i-1] {
				if !litBy(n, grid, lamps, x) {
					return
				}
			}
		}
		if i == n*n {
			if found == 0 {
				first = slices.Clone(lamps)
			}
			found++
			return
		}
		if grid[i] != white {
			rec(i + 1)
			return
		}
		if fixed[i] != dot && !litBy(n, grid, lamps, i) {
			lamps[i] = true
			over := false
			for _, c := range beside(n, i) {
				if grid[c] != white && grid[c] != plain && near(c) > int(grid[c]) {
					over = true
				}
			}
			if !over {
				rec(i + 1)
			}
			lamps[i] = false
		}
		if fixed[i] != lamp {
			rec(i + 1)
		}
	}
	rec(0)
	return found, first
}

func lampsOf(sol []int8) []bool {
	out := make([]bool, len(sol))
	for i, m := range sol {
		out[i] = m == lamp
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

func mark(t *testing.T, g *state, i int, m int8) {
	t.Helper()
	act(t, g, fmt.Sprintf(`{"mark":{"I":%d,"M":%d}}`, i, m))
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
					c, first := count(n, g.Grid, make([]int8, n*n), 2)
					if c != 1 || !slices.Equal(first, lampsOf(g.Answer())) {
						t.Fatalf("seed %d: %d answers", seed, c)
					}
					if tier := tierOf(newBoard(n, g.Grid)); tier != numsquare.Levels[lv] {
						t.Fatalf("seed %d: tier %d", seed, tier)
					}
				}
			})
		}
	}
}

// TestCountFindsTwo: the plain search sees every answer of a small grid, and the rules cut the false ones.
func TestCountFindsTwo(t *testing.T) {
	// 3 by 3, the centre black without a number: two opposite corners (2 ways), the four side middles (1), or a
	// corner and the two side middles away from it (4). Seven answers.
	o := white
	grid := []int8{o, o, o, o, plain, o, o, o, o}
	if c, _ := count(3, grid, make([]int8, 9), 9); c != 7 {
		t.Fatalf("an open ring: %d answers, want 7", c)
	}
	// A 4 in the centre: the four side middles only.
	grid[4] = 4
	if c, first := count(3, grid, make([]int8, 9), 9); c != 1 || !first[1] || !first[3] || !first[5] || !first[7] {
		t.Fatalf("a 4 in the centre: %d answers", c)
	}
	// A 0: the two pairs of corners.
	grid[4] = 0
	c, _ := count(3, grid, make([]int8, 9), 9)
	if c != 2 {
		t.Fatalf("a 0 in the centre: %d answers, want 2", c)
	}
	if _, _, _, ok := solve(newBoard(3, grid), 3); ok {
		t.Fatal("the solver finished a grid with two answers")
	}
	fixed := make([]int8, 9)
	fixed[0] = lamp
	if c, first := count(3, grid, fixed, 9); c != 1 || !first[8] {
		t.Fatalf("with a lantern in the corner: %d answers", c)
	}
	// A 1 next to a white cell that no other cell can light: no answer.
	if c, _ := count(2, []int8{1, plain, plain, white}, make([]int8, 4), 9); c != 0 {
		t.Fatalf("a 1 with no free side: %d answers", c)
	}
}

// TestGeneratorTime: a guard against a maker that hangs, no more: a puzzle of the largest size at each level in 5 s
// at most. Alone on this machine the slowest took 0.42 s (2026-12-12); a wall clock says little on a busy machine,
// so the bound is wide.
func TestGeneratorTime(t *testing.T) {
	n := sizes[len(sizes)-1]
	for _, lv := range levelNames {
		var worst time.Duration
		for seed := uint64(1); seed <= 30; seed++ {
			t0 := time.Now()
			if _, err := Generate(kit.Rand(seed, 9), n, lv); err != nil {
				t.Fatal(err)
			}
			worst = max(worst, time.Since(t0))
		}
		t.Logf("%d x %d %s: slowest of 30 puzzles %v", n, n, lv, worst)
		if worst > 5*time.Second {
			t.Fatalf("a puzzle took %v", worst)
		}
	}
}

// TestPlayToTheEnd: the answer's lanterns solve the puzzle, with one mistake on the way; dots need not be set;
// then a mark is refused, Undo still works.
func TestPlayToTheEnd(t *testing.T) {
	g := newOf(t, `{"size":8,"level":"medium"}`, 4)
	sol := g.Answer()
	w := -1
	for _, i := range g.b.whites {
		if sol[i] == dot {
			w = i
			break
		}
	}
	mark(t, g, w, lamp) // a lantern where none goes: a mistake
	mark(t, g, w, dot)
	last := -1
	for _, i := range g.b.whites {
		if sol[i] != lamp {
			continue
		}
		if g.Solved() {
			t.Fatal("solved before the last lantern")
		}
		mark(t, g, i, lamp)
		last = i
	}
	v := g.View().(view)
	if !v.Solved || v.Status != "Solved." || v.Mistakes != 1 || v.Record != "8medium" || v.Dark != 0 || len(v.Broken) != 0 {
		t.Fatalf("view at the end: %+v", v)
	}
	if len(v.Met) != len(g.b.nums) {
		t.Fatalf("at the end %d of %d numbers met", len(v.Met), len(g.b.nums))
	}
	refuse(t, g, fmt.Sprintf(`{"mark":{"I":%d,"M":0}}`, last))
	refuse(t, g, `{"hint":true}`)
	act(t, g, `{"undo":true}`)
	if g.Solved() {
		t.Fatal("undo of the last lantern: still solved")
	}
}

// TestIllegal: a mark out of range, on a black cell, the same mark again, an unknown action, bad options.
func TestIllegal(t *testing.T) {
	g := newOf(t, `{}`, 2)
	b := slices.IndexFunc(g.Grid, func(x int8) bool { return x != white })
	w := g.b.whites[0]
	refuse(t, g, `{"undo":true}`)
	refuse(t, g, fmt.Sprintf(`{"mark":{"I":%d,"M":3}}`, w))
	refuse(t, g, fmt.Sprintf(`{"mark":{"I":%d,"M":-1}}`, w))
	refuse(t, g, `{"mark":{"I":36,"M":1}}`)
	refuse(t, g, `{"mark":{"I":-1,"M":1}}`)
	refuse(t, g, fmt.Sprintf(`{"mark":{"I":%d,"M":0}}`, w))
	refuse(t, g, fmt.Sprintf(`{"mark":{"I":%d,"M":1}}`, b))
	refuse(t, g, `{"set":{"I":0,"N":1}}`)
	refuse(t, g, `{"jump":1}`)
	for _, o := range []string{`{"size":10}`, `{"size":5}`, `{"size":7}`, `{"level":"wild"}`, `{"size":"6"}`, `{"colour":1}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("new game %s was taken", o)
		}
	}
}

// TestViewRules: two lanterns that see each other and a number with too many lanterns are named, each with its
// sentence; lit cells show the way the light comes; the dark cells count down; a number met is listed.
func TestViewRules(t *testing.T) {
	g := newOf(t, `{"size":8,"level":"easy"}`, 3)
	n := g.Size
	start := g.View().(view)
	if start.Dark != len(g.b.whites) || start.Status != fmt.Sprintf("%d cells still dark.", start.Dark) {
		t.Fatalf("at the start: %d dark, %q", start.Dark, start.Status)
	}
	// Two white cells that see each other in a row.
	a := -1
	for _, i := range g.b.whites {
		if i%n < n-1 && g.Grid[i+1] == white {
			a = i
			break
		}
	}
	mark(t, g, a, lamp)
	v := g.View().(view)
	if v.Lit[a] != 4 || v.Lit[a+1]&1 == 0 || v.Dark != start.Dark-1-len(g.b.sight[a]) {
		t.Fatalf("one lantern: lit %v, dark %d", v.Lit, v.Dark)
	}
	mark(t, g, a+1, lamp)
	v = g.View().(view)
	if !slices.Equal(v.Broken, []int{a, a + 1}) || v.Status != "Two lanterns light each other." {
		t.Fatalf("see: %v %q", v.Broken, v.Status)
	}
	act(t, g, `{"undo":true}`)
	act(t, g, `{"undo":true}`)
	// A number with too many lanterns, and one that is met.
	for _, c := range g.b.nums {
		var free []int
		for _, j := range beside(n, c) {
			if g.Grid[j] == white {
				free = append(free, j)
			}
		}
		k := int(g.Grid[c])
		if k >= len(free) {
			continue
		}
		for _, j := range free[:k] {
			mark(t, g, j, lamp)
		}
		v = g.View().(view)
		if !slices.Contains(v.Met, c) {
			t.Fatalf("the %d at %d with %d lanterns is not met: %v", k, c, k, v.Met)
		}
		mark(t, g, free[k], lamp)
		v = g.View().(view)
		if !slices.Contains(v.Broken, c) || slices.Contains(v.Met, c) || v.Status != "Two lanterns light each other." && v.Status != "A number has too many lanterns." {
			t.Fatalf("the %d at %d with %d lanterns: broken %v %q", k, c, k+1, v.Broken, v.Status)
		}
		return
	}
	t.Fatal("no number with room for one lantern too many")
}

// TestCheckAndOff: a wrong mark is in off at once and in wrong after Check only; a right one in neither.
func TestCheckAndOff(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"easy"}`, 6)
	sol := g.Answer()
	var w, b int
	for _, i := range g.b.whites {
		if sol[i] == lamp {
			b = i
		} else {
			w = i
		}
	}
	mark(t, g, w, lamp)
	mark(t, g, b, lamp)
	v := g.View().(view)
	if !slices.Equal(v.Off, []int{w}) || len(v.Wrong) != 0 {
		t.Fatalf("before Check: off %v wrong %v", v.Off, v.Wrong)
	}
	act(t, g, `{"check":true}`)
	v = g.View().(view)
	if !slices.Equal(v.Wrong, []int{w}) || !v.Checked {
		t.Fatalf("after Check: wrong %v", v.Wrong)
	}
	if !strings.Contains(v.Status, "wrong") && !strings.Contains(v.Status, "light each other") && !strings.Contains(v.Status, "too many") {
		t.Fatalf("status %q", v.Status)
	}
}

// TestHintsFollow: hints alone solve 200 puzzles of every size and level, and the cell each hint names follows
// from the reason it gives, by the board as it stands; a what-if leaves no answer with the other mark there.
func TestHintsFollow(t *testing.T) {
	for _, n := range sizes {
		for _, lv := range levelNames {
			t.Run(fmt.Sprint(n, lv), func(t *testing.T) {
				t.Parallel()
				for seed := uint64(1); seed <= 200; seed++ {
					g := newOf(t, fmt.Sprintf(`{"size":%d,"level":%q}`, n, lv), 1000+seed)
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
						checkReason(t, n, g.Grid, before, i, m, v.Why)
					}
					if v := g.View().(view); v.Mistakes != g.Hints {
						t.Fatalf("seed %d: mistakes %d, hints %d", seed, v.Mistakes, g.Hints)
					}
				}
			})
		}
	}
	t.Cleanup(func() { t.Logf("hints whose what-if went deeper than %d: %d", numsquare.MaxDepth, deep.Load()) })
}

// deep counts the hints whose what-if went deeper than MaxDepth.
var deep atomic.Int64

var (
	saysLit    = regexp.MustCompile(`^The lantern in row (\d+), column (\d+) lights this cell, so no lantern goes here\.$`)
	saysFull   = regexp.MustCompile(`^The (\d) in row (\d+), column (\d+) has all its lanterns, so no lantern goes here\.$`)
	saysNeed   = regexp.MustCompile(`^The (\d) in row (\d+), column (\d+) needs a lantern on each free side, so a lantern goes here\.$`)
	saysSelf   = regexp.MustCompile(`^No other cell can still light this one, so a lantern goes here\.$`)
	saysOnly   = regexp.MustCompile(`^Only this cell can still light the cell in row (\d+), column (\d+), so a lantern goes here\.$`)
	saysDark   = regexp.MustCompile(`^A lantern here would leave the cell in row (\d+), column (\d+) with no way to be lit\. So no lantern goes here\.$`)
	saysStarve = regexp.MustCompile(`^A lantern here would leave the (\d) in row (\d+), column (\d+) too few free sides\. So no lantern goes here\.$`)
	saysIf     = regexp.MustCompile(`^If this cell (held a lantern|had no lantern), (at once|after 1 more mark|after (\d+) more marks) (.+)\. So (no lantern goes here|a lantern goes here)\.$`)
	// The rules a what-if breaks, each at a named place.
	saysClash = regexp.MustCompile(`^(the lanterns in row \d+, column \d+ and row \d+, column \d+ would light each other|` +
		`the \d in row \d+, column \d+ would have too many lanterns|the \d in row \d+, column \d+ could no longer get its lanterns|` +
		`the cell in row \d+, column \d+ could no longer be lit)$`)
)

// cellAt: the cell of "row r, column c" in a match, from the group at k.
func cellAt(n int, w []string, k int) int {
	r, _ := strconv.Atoi(w[k])
	c, _ := strconv.Atoi(w[k+1])
	return (r-1)*n + c - 1
}

func checkReason(t *testing.T, n int, grid, marks []int8, i int, m int8, why string) {
	t.Helper()
	if err := reasonErr(n, grid, marks, i, m, why); err != nil {
		t.Fatal(err)
	}
}

// reasonErr: nil when the cell and mark follow from the sentence by the board as it stands.
func reasonErr(n int, grid, marks []int8, i int, m int8, why string) error {
	bad := fmt.Errorf("cell %d %d: %q does not follow, marks %v", i, m, why, marks)
	lamps := make([]bool, n*n)
	for j, x := range marks {
		lamps[j] = x == lamp
	}
	// free: open and dark, so a lantern may still go there.
	free := func(j int) bool { return grid[j] == white && marks[j] == open && !litBy(n, grid, lamps, j) }
	sees := func(a, b int) bool { return slices.Contains(seen(n, grid, a), b) }
	// number: the named number's cell and the lanterns it still needs; ok false when no such number stands there.
	number := func(w []string) (c, need int, ok bool) {
		c = cellAt(n, w, 2)
		k, _ := strconv.Atoi(w[1])
		if c < 0 || c >= n*n || int(grid[c]) != k || grid[c] == white || grid[c] == plain {
			return 0, 0, false
		}
		for _, j := range beside(n, c) {
			if lamps[j] {
				k--
			}
		}
		return c, k, true
	}
	if i < 0 || i >= n*n || marks[i] != open || grid[i] != white {
		return bad
	}
	if w := saysLit.FindStringSubmatch(why); w != nil {
		if a := cellAt(n, w, 1); a < 0 || a >= n*n || m != dot || !lamps[a] || !sees(a, i) {
			return bad
		}
		return nil
	}
	if w := saysFull.FindStringSubmatch(why); w != nil {
		if c, need, ok := number(w); !ok || m != dot || need != 0 || !slices.Contains(beside(n, c), i) {
			return bad
		}
		return nil
	}
	if w := saysNeed.FindStringSubmatch(why); w != nil {
		c, need, ok := number(w)
		room := 0
		for _, j := range beside(n, c) {
			if free(j) {
				room++
			}
		}
		if !ok || m != lamp || need <= 0 || room != need || !free(i) || !slices.Contains(beside(n, c), i) {
			return bad
		}
		return nil
	}
	// lighters: the free cells that could light x.
	lighters := func(x int) []int {
		var out []int
		for _, j := range append([]int{x}, seen(n, grid, x)...) {
			if free(j) {
				out = append(out, j)
			}
		}
		return out
	}
	if saysSelf.MatchString(why) {
		if m != lamp || litBy(n, grid, lamps, i) || !slices.Equal(lighters(i), []int{i}) {
			return bad
		}
		return nil
	}
	if w := saysOnly.FindStringSubmatch(why); w != nil {
		x := cellAt(n, w, 1)
		if x < 0 || x >= n*n || m != lamp || x == i || grid[x] != white || litBy(n, grid, lamps, x) || !slices.Equal(lighters(x), []int{i}) {
			return bad
		}
		return nil
	}
	if w := saysDark.FindStringSubmatch(why); w != nil {
		x := cellAt(n, w, 1)
		if x < 0 || x >= n*n || m != dot || !free(i) || grid[x] != white || litBy(n, grid, lamps, x) || x == i || sees(i, x) {
			return bad
		}
		l := lighters(x)
		if len(l) == 0 {
			return bad
		}
		for _, j := range l {
			if !sees(i, j) {
				return bad
			}
		}
		return nil
	}
	if w := saysStarve.FindStringSubmatch(why); w != nil {
		c, need, ok := number(w)
		left := 0
		for _, j := range beside(n, c) {
			if free(j) && !sees(i, j) {
				left++
			}
		}
		if !ok || m != dot || !free(i) || slices.Contains(beside(n, c), i) || need <= 0 || left >= need {
			return bad
		}
		return nil
	}
	w := saysIf.FindStringSubmatch(why)
	if w == nil {
		return fmt.Errorf("cell %d: a reason of no kind: %q", i, why)
	}
	other, so := lamp, "no lantern goes here"
	if w[1] == "had no lantern" {
		other, so = dot, "a lantern goes here"
	}
	if d, _ := strconv.Atoi(w[3]); d > numsquare.MaxDepth {
		deep.Add(1) // a hint where nothing within MaxDepth is left: allowed, counted and logged
	}
	if other == m || w[5] != so || !saysClash.MatchString(w[4]) {
		return bad
	}
	fixed := slices.Clone(marks)
	fixed[i] = other
	if c, _ := count(n, grid, fixed, 1); c != 0 {
		return bad
	}
	return nil
}

// TestReasonCheck: the check refuses a sentence that does not follow (it fails without its code).
func TestReasonCheck(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"easy"}`, 8)
	n := g.Size
	sol := g.Answer()
	i := -1
	for _, j := range g.b.whites {
		if sol[j] == lamp {
			i = j
			break
		}
	}
	far := g.b.whites[len(g.b.whites)-1]
	for _, c := range []struct {
		why string
		m   int8
	}{
		{"The lantern in " + numsquare.Where(n, far) + " lights this cell, so no lantern goes here.", dot},
		{"No other cell can still light this one, so a lantern goes here.", lamp},
		{"Only this cell can still light the cell in " + numsquare.Where(n, far) + ", so a lantern goes here.", lamp},
		{"If this cell held a lantern, at once the cell in row 1, column 1 could no longer be lit. So no lantern goes here.", dot},
		{"If this cell had no lantern, at once the cell in row 1, column 1 could no longer be lit. So no lantern goes here.", dot},
		{"A reason of no kind.", lamp},
	} {
		if reasonErr(n, g.Grid, make([]int8, n*n), i, c.m, c.why) == nil {
			t.Errorf("the check took %q on an empty board", c.why)
		}
	}
}

// TestButtons: the real game takes the page's message of every button: a tap (lantern, dot, clear), Undo,
// Check, Hint.
func TestButtons(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"easy"}`, 3)
	sol := g.Answer()
	i := -1
	for _, j := range g.b.whites {
		if sol[j] == dot {
			i = j
			break
		}
	}
	for _, m := range []int8{lamp, dot, open} {
		mark(t, g, i, m)
		if g.Marks[i] != m {
			t.Fatalf("mark %d: %d", m, g.Marks[i])
		}
	}
	act(t, g, `{"undo":true}`)
	if g.Marks[i] != dot {
		t.Fatalf("undo: %d", g.Marks[i])
	}
	mark(t, g, i, lamp)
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
// within MaxDepth more marks, and each gives the answer's mark (the count's answer).
func TestStrongIsFair(t *testing.T) {
	for _, n := range sizes {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			most, deepest := 0, 0
			for seed := uint64(1); seed <= 200; seed++ {
				g := newOf(t, fmt.Sprintf(`{"size":%d,"level":"hard"}`, n), 5000+seed)
				c, first := count(n, g.Grid, make([]int8, n*n), 2)
				b := newBoard(n, g.Grid)
				if c != 1 || tierOf(b) != 3 {
					t.Fatalf("seed %d: %d answers", seed, c)
				}
				_, steps, _, ok := solve(b, 3)
				ifs := 0
				for _, st := range steps {
					if st.Why != whyIfLamp && st.Why != whyIfDot {
						continue
					}
					ifs++
					if st.If.depth > numsquare.MaxDepth || st.If.i != st.I || st.If.try == st.M || first[st.I] != (st.M == lamp) {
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

// TestEasyAsHard: an easy puzzle saved as Strong is refused (the level check on load).
func TestEasyAsHard(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"easy"}`, 7)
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
	a := newOf(t, `{"size":8,"level":"medium","today":true}`, 1)
	b := newOf(t, `{"size":8,"level":"medium","today":true}`, 99)
	sa, _ := a.Save()
	sb, _ := b.Save()
	if a.Day != "2026-12-08" || string(sa) != string(sb) {
		t.Fatalf("today on two tablets: %s\n%s\n%s", a.Day, sa, sb)
	}
	numsquare.Now = func() time.Time { return time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC) }
	c := newOf(t, `{"size":8,"level":"medium","today":true}`, 1)
	if slices.Equal(a.Grid, c.Grid) {
		t.Fatal("the next day gives the same puzzle")
	}
	if v := c.View().(view); v.Day != "2026-12-09" {
		t.Fatalf("the view's day %q", v.Day)
	}
}

// TestSaveLoad: a game in play loads back the same; the hint mark is not kept.
func TestSaveLoad(t *testing.T) {
	g := newOf(t, `{"size":9,"level":"hard"}`, 5)
	act(t, g, `{"hint":true}`)
	i := -1
	for _, j := range g.b.whites {
		if g.Marks[j] == open {
			i = j
			break
		}
	}
	mark(t, g, i, dot)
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
	g := newOf(t, `{"size":8,"level":"medium"}`, 7)
	black := slices.IndexFunc(g.Grid, func(x int8) bool { return x != white })
	w := g.b.whites[0]
	b, _ := g.Save()
	cases := map[string]func(m map[string]any){
		"size":         func(m map[string]any) { m["size"] = 6 },
		"size 10":      func(m map[string]any) { m["size"] = 10 },
		"big size":     func(m map[string]any) { m["size"] = 1e9 },
		"level":        func(m map[string]any) { m["level"] = "wild" },
		"other level":  func(m map[string]any) { m["level"] = "hard" },
		"day":          func(m map[string]any) { m["day"] = "yesterday" },
		"grid":         func(m map[string]any) { m["grid"] = []int{1} },
		"grid under":   func(m map[string]any) { m["grid"].([]any)[0] = -2 },
		"grid over":    func(m map[string]any) { m["grid"].([]any)[0] = 6 },
		"all white":    func(m map[string]any) { m["grid"] = slices.Repeat([]int{-1}, 64) },
		"all black":    func(m map[string]any) { m["grid"] = slices.Repeat([]int{5}, 64) },
		"marks":        func(m map[string]any) { m["marks"] = []int{} },
		"mark over":    func(m map[string]any) { m["marks"].([]any)[w] = 3 },
		"mark under":   func(m map[string]any) { m["marks"].([]any)[w] = -1 },
		"mark float":   func(m map[string]any) { m["marks"].([]any)[w] = 0.5 },
		"mark black":   func(m map[string]any) { m["marks"].([]any)[black] = 1 },
		"undo":         func(m map[string]any) { m["undo"] = []map[string]int{{"i": 99, "mark": 0}} },
		"undo black":   func(m map[string]any) { m["undo"] = []map[string]int{{"i": black, "mark": 0}} },
		"undo mark":    func(m map[string]any) { m["undo"] = []map[string]int{{"i": w, "mark": 7}} },
		"undo long":    func(m map[string]any) { m["undo"] = make([]map[string]int, numsquare.MaxUndo+1) },
		"mistakes":     func(m map[string]any) { m["mistakes"] = -3 },
		"hints":        func(m map[string]any) { m["hints"] = 1e12 },
		"extra":        func(m map[string]any) { m["sol"] = []int{1} },
		"grid as text": func(m map[string]any) { m["grid"] = "abc" },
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
	// Any one cell of the grid changed: refused, or still a puzzle of its level with one answer.
	for i := 0; i < 64; i++ {
		for k := -1; k <= 5; k++ {
			var c map[string]any
			json.Unmarshal(b, &c)
			c["grid"].([]any)[i] = k
			c["marks"] = make([]int, 64)
			c["undo"] = []int{}
			bad, _ := json.Marshal(c)
			if h, err := load(bad); err == nil {
				s := h.(*state)
				if n, first := count(8, s.Grid, make([]int8, 64), 2); n != 1 || !slices.Equal(first, lampsOf(s.Answer())) {
					t.Errorf("cell %d = %d: loaded with %d answers", i, k, n)
				}
			}
		}
	}
	for _, s := range []string{``, `null`, `[]`, `{"size":6`, strings.Repeat(`[`, 3000), `{"size":6,"grid":[` + strings.Repeat(`1,`, 200000) + `1]}`} {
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
	w := -1
	for _, i := range s.b.whites {
		if s.sol[i] == dot {
			w = i
			break
		}
	}
	mark(t, s, w, lamp)
	act(t, s, `{"hint":true}`)
	b, _ = s.Save()
	if _, err := load(b); err != nil || s.Hints != numsquare.MaxCount || s.Mistakes != numsquare.MaxCount {
		t.Fatalf("at the bound: %v, hints %d mistakes %d", err, s.Hints, s.Mistakes)
	}
}

// TestUndoBound: the undo list keeps the last MaxUndo steps.
func TestUndoBound(t *testing.T) {
	g := newOf(t, `{}`, 3)
	i := g.b.whites[0]
	for k := 0; k < numsquare.MaxUndo+10; k++ {
		mark(t, g, i, int8(k%2)+1)
	}
	if len(g.Undo) != numsquare.MaxUndo {
		t.Fatalf("undo list %d", len(g.Undo))
	}
	b, _ := g.Save()
	if _, err := load(b); err != nil {
		t.Fatal(err)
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
				_, err := newGame(json.RawMessage(`{"size":9,"level":"easy"}`), kit.Rand(seed, 5))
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

// TestTodayGoesOn: when today's maker gives up, it goes on from the date's own random stream, up to todayMakes
// makes, so two tablets still get the same puzzle; with one try a make, some dates need a second or third.
func TestTodayGoesOn(t *testing.T) {
	defer func(f func() time.Time, k int) { numsquare.Now, maxTries = f, k }(numsquare.Now, maxTries)
	maxTries = 1
	again := 0
	for d := 1; d <= 60; d++ {
		numsquare.Now = func() time.Time { return time.Date(2027, 1, d, 9, 0, 0, 0, time.UTC) }
		_, rnd := numsquare.Today("lanterns", 6, "easy")
		var want *puzzle
		makes := 0
		for makes < todayMakes && want == nil {
			want, _ = Generate(rnd, 6, "easy")
			makes++
		}
		g, err := newGame(json.RawMessage(`{"size":6,"level":"easy","today":true}`), kit.Rand(1, 11))
		if want == nil {
			if err != errNoPuzzle {
				t.Fatalf("day %d: %v after %d makes that gave up", d, err, makes)
			}
			continue
		}
		if err != nil {
			t.Fatalf("day %d: %v, but make %d gives a puzzle", d, err, makes)
		}
		h := newOf(t, `{"size":6,"level":"easy","today":true}`, 99)
		if a := g.(*state); !(slices.Equal(a.Grid, want.b.grid) && slices.Equal(a.sol, want.sol)) || !(slices.Equal(h.Grid, want.b.grid) && slices.Equal(h.sol, want.sol)) {
			t.Fatalf("day %d: the tablets differ", d)
		}
		if makes > 1 {
			again++
		}
	}
	if again == 0 {
		t.Fatal("no date needed a second make")
	}
	t.Logf("60 dates with one try a make: %d needed a second or third", again)
}
