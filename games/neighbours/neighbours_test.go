package neighbours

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

// near: the cells around cell i and i itself.
func near(n, i int) []int {
	var out []int
	for r := i/n - 1; r <= i/n+1; r++ {
		for c := i%n - 1; c <= i%n+1; c++ {
			if r >= 0 && r < n && c >= 0 && c < n {
				out = append(out, r*n+c)
			}
		}
	}
	return out
}

// count counts the answers by plain search, cell by cell in order, black or white: a number never has more black
// cells around it than it says, nor too few cells left for them, and has exactly that many once its last cell
// is passed. fixed: 1 black, 2 white, 0 open. It shares no code with the solver.
func count(n int, nums, fixed []int8, limit int) (int, []bool) {
	blacks := make([]bool, n*n)
	dark := make([]int, n*n) // per number: its black cells so far
	found := 0
	var first []bool
	var rec func(i int)
	rec = func(i int) {
		if found >= limit {
			return
		}
		if i == n*n {
			if found == 0 {
				first = slices.Clone(blacks)
			}
			found++
			return
		}
		for _, b := range []bool{true, false} {
			if b && fixed[i] == ring || !b && fixed[i] == black {
				continue
			}
			blacks[i] = b
			ok := true
			for _, c := range near(n, i) {
				if nums[c] == none {
					continue
				}
				if b {
					dark[c]++
				}
				left := 0
				for _, j := range near(n, c) {
					if j > i {
						left++
					}
				}
				if dark[c] > int(nums[c]) || dark[c]+left < int(nums[c]) {
					ok = false
				}
			}
			if ok {
				rec(i + 1)
			}
			for _, c := range near(n, i) {
				if nums[c] != none && b {
					dark[c]--
				}
			}
			blacks[i] = false
		}
	}
	rec(0)
	return found, first
}

func blacksOf(sol []int8) []bool {
	out := make([]bool, len(sol))
	for i, m := range sol {
		out[i] = m == black
	}
	return out
}

func newOf(t *testing.T, opts string, seed uint64) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 13))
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
					c, first := count(n, g.Nums, make([]int8, n*n), 2)
					if c != 1 || !slices.Equal(first, blacksOf(g.Answer())) {
						t.Fatalf("seed %d: %d answers", seed, c)
					}
					if tier := tierOf(newBoard(n, g.Nums)); tier != numsquare.Levels[lv] {
						t.Fatalf("seed %d: tier %d", seed, tier)
					}
				}
			})
		}
	}
}

// TestCountFindsTwo: the plain search sees every answer of a small grid, and the rules cut the false ones.
func TestCountFindsTwo(t *testing.T) {
	o := none
	// 2 by 2 with a 1 in a corner: four answers (any one cell black).
	if c, _ := count(2, []int8{1, o, o, o}, make([]int8, 4), 9); c != 4 {
		t.Fatalf("a 1 on 2 by 2: %d answers, want 4", c)
	}
	// A 4: all black, one answer.
	if c, first := count(2, []int8{4, o, o, o}, make([]int8, 4), 9); c != 1 || !slices.Equal(first, []bool{true, true, true, true}) {
		t.Fatalf("a 4 on 2 by 2: %d answers", c)
	}
	// A 1 and a 0 side by side on 2 by 2: their squares are the same four cells, no answer.
	if c, _ := count(2, []int8{1, 0, o, o}, make([]int8, 4), 9); c != 0 {
		t.Fatalf("a 1 and a 0 over the same cells: %d answers", c)
	}
	nums := []int8{1, o, o, o}
	if _, _, _, ok := solve(newBoard(2, nums), 3); ok {
		t.Fatal("the solver finished a grid with four answers")
	}
	fixed := []int8{ring, ring, ring, open}
	if c, first := count(2, nums, fixed, 9); c != 1 || !first[3] {
		t.Fatalf("with three white cells: %d answers", c)
	}
	// 3 by 3, a 0 in each corner and a 1 in the centre: the corners' squares cover every cell, so all is white
	// and the 1 fails.
	if c, _ := count(3, []int8{0, o, 0, o, 1, o, 0, o, 0}, make([]int8, 9), 9); c != 0 {
		t.Fatalf("zeros round a 1: %d answers", c)
	}
}

// TestGeneratorTime: the maker's work, counted in rounds of the solver (settleRounds in solver.go) over the same
// 30 puzzles of the largest size at each level. The count is the same on any machine, so the bound is sharp: a
// maker that needs half again as many rounds fails, on a busy machine as on an idle one. Measured 2026-12-12
// (mostRounds); a change to the maker that needs more rounds moves them, with a word in its commit. How fast one
// round is, TestSolverQuicker holds (against the fresh look, in the same run). Beside it a guard of 10 s a puzzle
// against a hang: alone the slowest Strong 9 by 9 over 2,000 seeds took 0.35 s, starved (a quarter of a core) 0.9 s.
func TestGeneratorTime(t *testing.T) {
	mostRounds := map[string]int64{"easy": 191_940, "medium": 200_465, "hard": 3_449_618}
	n := sizes[len(sizes)-1]
	for _, lv := range levelNames {
		var worst time.Duration
		rounds0 := settleRounds.Load()
		for seed := uint64(1); seed <= 30; seed++ {
			t0 := time.Now()
			if _, err := Generate(kit.Rand(seed, 9), n, lv); err != nil {
				t.Fatal(err)
			}
			worst = max(worst, time.Since(t0))
		}
		rounds := settleRounds.Load() - rounds0
		t.Logf("%d x %d %s: %d rounds of the solver (at most %d); slowest of 30 puzzles %v", n, n, lv, rounds, mostRounds[lv]*3/2, worst)
		if rounds > mostRounds[lv]*3/2 {
			t.Errorf("%s: the maker took %d rounds of the solver, more than half again the %d measured", lv, rounds, mostRounds[lv])
		}
		if worst > 10*time.Second {
			t.Fatalf("a puzzle took %v", worst)
		}
	}
}

// TestPlayToTheEnd: the answer's black cells solve the puzzle, with one mistake on the way; rings need not be
// set; then a mark is refused, Undo still works.
func TestPlayToTheEnd(t *testing.T) {
	g := newOf(t, `{"size":8,"level":"medium"}`, 4)
	sol := g.Answer()
	w := slices.Index(sol, ring)
	mark(t, g, w, black) // black where white goes: a mistake
	mark(t, g, w, ring)
	last := -1
	for i, m := range sol {
		if m != black {
			continue
		}
		if g.Solved() {
			t.Fatal("solved before the last black cell")
		}
		mark(t, g, i, black)
		last = i
	}
	v := g.View().(view)
	if !v.Solved || v.Status != "Solved." || v.Mistakes != 1 || v.Record != "8medium" || v.Left != 0 || len(v.Broken) != 0 {
		t.Fatalf("view at the end: %+v", v)
	}
	if len(v.Met) != len(g.b.clues) {
		t.Fatalf("at the end %d of %d numbers met", len(v.Met), len(g.b.clues))
	}
	refuse(t, g, fmt.Sprintf(`{"mark":{"I":%d,"M":0}}`, last))
	refuse(t, g, `{"hint":true}`)
	act(t, g, `{"undo":true}`)
	if g.Solved() {
		t.Fatal("undo of the last black cell: still solved")
	}
}

// TestIllegal: a mark out of range, the same mark again, an unknown action, bad options.
func TestIllegal(t *testing.T) {
	g := newOf(t, `{}`, 2)
	refuse(t, g, `{"undo":true}`)
	refuse(t, g, `{"mark":{"I":0,"M":3}}`)
	refuse(t, g, `{"mark":{"I":0,"M":-1}}`)
	refuse(t, g, `{"mark":{"I":25,"M":1}}`)
	refuse(t, g, `{"mark":{"I":-1,"M":1}}`)
	refuse(t, g, `{"mark":{"I":0,"M":0}}`)
	refuse(t, g, `{"set":{"I":0,"N":1}}`)
	refuse(t, g, `{"jump":1}`)
	for _, o := range []string{`{"size":10}`, `{"size":6}`, `{"size":7}`, `{"level":"wild"}`, `{"size":"5"}`, `{"colour":1}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("new game %s was taken", o)
		}
	}
}

// TestViewRules: at the start only the 0s are met; a number with all its black cells is met; one more makes it broken, with its sentence; a number
// whose square has too few open cells left is broken too.
func TestViewRules(t *testing.T) {
	g := newOf(t, `{"size":8,"level":"easy"}`, 3)
	n := g.Size
	start := g.View().(view)
	if start.Left != len(g.b.clues)-len(start.Met) || start.Status != fmt.Sprintf("%d numbers still to meet.", start.Left) {
		t.Fatalf("at the start: %d left, %q", start.Left, start.Status)
	}
	for _, c := range g.b.clues {
		sq := near(n, c)
		k := int(g.Nums[c])
		if k == 0 || k >= len(sq) {
			continue
		}
		for _, j := range sq[:k] {
			mark(t, g, j, black)
		}
		v := g.View().(view)
		if !slices.Contains(v.Met, c) {
			t.Fatalf("the %d at %d with %d black cells is not met: %v", k, c, k, v.Met)
		}
		mark(t, g, sq[k], black)
		v = g.View().(view)
		if !slices.Contains(v.Broken, c) || slices.Contains(v.Met, c) || v.Status != "A number has too many black cells." {
			t.Fatalf("the %d at %d with %d black cells: broken %v %q", k, c, k+1, v.Broken, v.Status)
		}
		for range k + 1 {
			act(t, g, `{"undo":true}`)
		}
		for _, j := range sq[:len(sq)-k+1] {
			mark(t, g, j, ring)
		}
		v = g.View().(view)
		if !slices.Contains(v.Broken, c) || v.Status == "A number has too many black cells." {
			t.Fatalf("the %d at %d with too few cells left: broken %v %q", k, c, v.Broken, v.Status)
		}
		return
	}
	t.Fatal("no number with room for one black cell too many")
}

// TestCheckAndOff: a wrong mark is in off at once and in wrong after Check only; a right one in neither.
func TestCheckAndOff(t *testing.T) {
	g := newOf(t, `{"size":5,"level":"easy"}`, 6)
	sol := g.Answer()
	w, b := slices.Index(sol, ring), slices.Index(sol, black)
	mark(t, g, w, black)
	mark(t, g, b, black)
	v := g.View().(view)
	if !slices.Equal(v.Off, []int{w}) || len(v.Wrong) != 0 {
		t.Fatalf("before Check: off %v wrong %v", v.Off, v.Wrong)
	}
	act(t, g, `{"check":true}`)
	v = g.View().(view)
	if !slices.Equal(v.Wrong, []int{w}) || !v.Checked {
		t.Fatalf("after Check: wrong %v", v.Wrong)
	}
	if !strings.Contains(v.Status, "wrong") && !strings.Contains(v.Status, "too many") {
		t.Fatalf("status %q", v.Status)
	}
}

// TestHintsFollow: hints alone solve 200 puzzles of every size and level, and the cell each hint names follows
// from the reason it gives, by the board as it stands; a what-if leaves no answer with the other colour there.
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
						checkReason(t, n, g.Nums, before, i, m, v.Why)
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
	saysFull  = regexp.MustCompile(`^The (\d) in row (\d+), column (\d+) has all its black cells, so this cell stays white\.$`)
	saysNeed  = regexp.MustCompile(`^The (\d) in row (\d+), column (\d+) needs every open cell of its square black, so this cell is black\.$`)
	saysPairW = regexp.MustCompile(`^Take the (\d) in row (\d+), column (\d+) and the (\d) in row (\d+), column (\d+)\. Together they leave no black cell here\. So this cell stays white\.$`)
	saysPairB = regexp.MustCompile(`^Take the (\d) in row (\d+), column (\d+) and the (\d) in row (\d+), column (\d+)\. Together they need this cell black\. So it is black\.$`)
	saysIf    = regexp.MustCompile(`^If this cell (were black|stayed white), (at once|after 1 more mark|after (\d+) more marks) (.+)\. So (it stays white|it is black)\.$`)
	// The rules a what-if breaks, each at a named number.
	saysClash = regexp.MustCompile(`^the \d in row \d+, column \d+ (would have too many black cells|could no longer get its black cells)$`)
)

func checkReason(t *testing.T, n int, nums, marks []int8, i int, m int8, why string) {
	t.Helper()
	if err := reasonErr(n, nums, marks, i, m, why); err != nil {
		t.Fatal(err)
	}
}

// reasonErr: nil when the cell and mark follow from the sentence by the board as it stands.
func reasonErr(n int, nums, marks []int8, i int, m int8, why string) error {
	bad := fmt.Errorf("cell %d %d: %q does not follow, marks %v", i, m, why, marks)
	// number: the cell of the named number from the groups at k (the number, row, column); -1 when no such
	// number stands there.
	number := func(w []string, k int) int {
		r, _ := strconv.Atoi(w[k+1])
		col, _ := strconv.Atoi(w[k+2])
		c := (r-1)*n + col - 1
		if r < 1 || r > n || col < 1 || col > n || strconv.Itoa(int(nums[c])) != w[k] {
			return -1
		}
		return c
	}
	if i < 0 || i >= n*n || marks[i] != open {
		return bad
	}
	// fits: the colours of the open cells of the named numbers' squares that meet all of them; the cell lies in
	// one of the squares, its colour must be the same in each, and one must exist.
	fits := func(cs ...int) error {
		var cells []int
		inside := false
		for _, c := range cs {
			if c < 0 {
				return bad
			}
			inside = inside || slices.Contains(near(n, c), i)
		}
		if !inside {
			return bad
		}
		for _, c := range cs {
			for _, j := range near(n, c) {
				if marks[j] == open && !slices.Contains(cells, j) {
					cells = append(cells, j)
				}
			}
		}
		seen := map[bool]bool{}
		for bits := 0; bits < 1<<len(cells); bits++ {
			on := func(j int) bool {
				if k := slices.Index(cells, j); k >= 0 {
					return bits>>k&1 == 1
				}
				return marks[j] == black
			}
			ok := true
			for _, c := range cs {
				k := 0
				for _, j := range near(n, c) {
					if on(j) {
						k++
					}
				}
				ok = ok && k == int(nums[c])
			}
			if ok {
				seen[on(i)] = true
			}
		}
		if len(seen) != 1 || seen[m != black] {
			return bad
		}
		return nil
	}
	if w := saysFull.FindStringSubmatch(why); w != nil {
		if m != ring {
			return bad
		}
		return fits(number(w, 1))
	}
	if w := saysNeed.FindStringSubmatch(why); w != nil {
		if m != black {
			return bad
		}
		return fits(number(w, 1))
	}
	if w := saysPairW.FindStringSubmatch(why); w != nil {
		if m != ring {
			return bad
		}
		return fits(number(w, 1), number(w, 4))
	}
	if w := saysPairB.FindStringSubmatch(why); w != nil {
		if m != black {
			return bad
		}
		return fits(number(w, 1), number(w, 4))
	}
	w := saysIf.FindStringSubmatch(why)
	if w == nil {
		return fmt.Errorf("cell %d: a reason of no kind: %q", i, why)
	}
	other, so := black, "it stays white"
	if w[1] == "stayed white" {
		other, so = ring, "it is black"
	}
	if d, _ := strconv.Atoi(w[3]); d > numsquare.MaxDepth {
		deep.Add(1) // a hint where nothing within MaxDepth is left: allowed, counted and logged
	}
	if other == m || w[5] != so || !saysClash.MatchString(w[4]) {
		return bad
	}
	fixed := slices.Clone(marks)
	fixed[i] = other
	if c, _ := count(n, nums, fixed, 1); c != 0 {
		return bad
	}
	return nil
}

// TestReasonCheck: the check refuses a sentence that does not follow (it fails without its code).
func TestReasonCheck(t *testing.T) {
	g := newOf(t, `{"size":5,"level":"easy"}`, 8)
	n := g.Size
	sol := g.Answer()
	c := g.b.clues[0]
	far := -1
	for j := range sol {
		if !slices.Contains(near(n, c), j) {
			far = j
			break
		}
	}
	in := near(n, c)[0]
	num := "The " + strconv.Itoa(int(g.Nums[c])) + " in " + numsquare.Where(n, c)
	for _, x := range []struct {
		why string
		i   int
		m   int8
	}{
		{num + " has all its black cells, so this cell stays white.", far, ring},
		{num + " has all its black cells, so this cell stays white.", in, black},
		{num + " needs every open cell of its square black, so this cell is black.", far, black},
		{"If this cell were black, at once " + strings.ToLower(num[:1]) + num[1:] + " would have too many black cells. So it stays white.", in, black},
		{"If this cell stayed white, at once " + strings.ToLower(num[:1]) + num[1:] + " could no longer get its black cells. So it is black.", in, sol[in]},
		{"A reason of no kind.", in, sol[in]},
	} {
		if reasonErr(n, g.Nums, make([]int8, n*n), x.i, x.m, x.why) == nil {
			t.Errorf("the check took %q on an empty board", x.why)
		}
	}
}

// TestButtons: the real game takes the page's message of every button: a tap (black, ring, clear), Undo, Check,
// Hint.
func TestButtons(t *testing.T) {
	g := newOf(t, `{"size":5,"level":"easy"}`, 3)
	sol := g.Answer()
	i := slices.Index(sol, ring)
	for _, m := range []int8{black, ring, open} {
		mark(t, g, i, m)
		if g.Marks[i] != m {
			t.Fatalf("mark %d: %d", m, g.Marks[i])
		}
	}
	act(t, g, `{"undo":true}`)
	if g.Marks[i] != ring {
		t.Fatalf("undo: %d", g.Marks[i])
	}
	mark(t, g, i, black)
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

// TestGentleIsSingleSteps: a Gentle puzzle is solved by single steps only, each about one number (the level
// for a child).
func TestGentleIsSingleSteps(t *testing.T) {
	for _, n := range sizes {
		for seed := uint64(1); seed <= 50; seed++ {
			g := newOf(t, fmt.Sprintf(`{"size":%d,"level":"easy"}`, n), 3000+seed)
			_, steps, tier, ok := solve(newBoard(n, g.Nums), 1)
			if !ok || tier != 1 {
				t.Fatalf("%d seed %d: tier %d", n, seed, tier)
			}
			for _, st := range steps {
				if st.Why != whyFull && st.Why != whyNeed {
					t.Fatalf("%d seed %d: step %+v", n, seed, st)
				}
			}
		}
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
				b := newBoard(n, g.Nums)
				if c != 1 || tierOf(b) != 3 {
					t.Fatalf("seed %d: %d answers", seed, c)
				}
				_, steps, _, ok := solve(b, 3)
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

// TestEasyAsHard: an easy puzzle saved as Strong is refused (the level check on load).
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
	a := newOf(t, `{"size":8,"level":"medium","today":true}`, 1)
	b := newOf(t, `{"size":8,"level":"medium","today":true}`, 99)
	sa, _ := a.Save()
	sb, _ := b.Save()
	if a.Day != "2026-12-08" || string(sa) != string(sb) {
		t.Fatalf("today on two tablets: %s\n%s\n%s", a.Day, sa, sb)
	}
	numsquare.Now = func() time.Time { return time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC) }
	c := newOf(t, `{"size":8,"level":"medium","today":true}`, 1)
	if slices.Equal(a.Nums, c.Nums) {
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
	mark(t, g, slices.Index(g.Marks, open), ring)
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
	b, _ := g.Save()
	cases := map[string]func(m map[string]any){
		"size":         func(m map[string]any) { m["size"] = 5 },
		"size 10":      func(m map[string]any) { m["size"] = 10 },
		"big size":     func(m map[string]any) { m["size"] = 1e9 },
		"level":        func(m map[string]any) { m["level"] = "wild" },
		"other level":  func(m map[string]any) { m["level"] = "hard" },
		"day":          func(m map[string]any) { m["day"] = "yesterday" },
		"nums":         func(m map[string]any) { m["nums"] = []int{1} },
		"num under":    func(m map[string]any) { m["nums"].([]any)[0] = -2 },
		"num over":     func(m map[string]any) { m["nums"].([]any)[0] = 10 },
		"no number":    func(m map[string]any) { m["nums"] = slices.Repeat([]int{-1}, 64) },
		"all nines":    func(m map[string]any) { m["nums"] = slices.Repeat([]int{9}, 64) },
		"marks":        func(m map[string]any) { m["marks"] = []int{} },
		"mark over":    func(m map[string]any) { m["marks"].([]any)[3] = 3 },
		"mark under":   func(m map[string]any) { m["marks"].([]any)[3] = -1 },
		"mark float":   func(m map[string]any) { m["marks"].([]any)[3] = 0.5 },
		"undo":         func(m map[string]any) { m["undo"] = []map[string]int{{"i": 99, "mark": 0}} },
		"undo mark":    func(m map[string]any) { m["undo"] = []map[string]int{{"i": 3, "mark": 7}} },
		"undo long":    func(m map[string]any) { m["undo"] = make([]map[string]int, numsquare.MaxUndo+1) },
		"mistakes":     func(m map[string]any) { m["mistakes"] = -3 },
		"hints":        func(m map[string]any) { m["hints"] = 1e12 },
		"extra":        func(m map[string]any) { m["sol"] = []int{1} },
		"nums as text": func(m map[string]any) { m["nums"] = "abc" },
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
	for i := 0; i < 64; i++ {
		for k := -1; k <= 9; k++ {
			var c map[string]any
			json.Unmarshal(b, &c)
			c["nums"].([]any)[i] = k
			c["marks"] = make([]int, 64)
			c["undo"] = []int{}
			bad, _ := json.Marshal(c)
			if h, err := load(bad); err == nil {
				s := h.(*state)
				if n, first := count(8, s.Nums, make([]int8, 64), 2); n != 1 || !slices.Equal(first, blacksOf(s.Answer())) {
					t.Errorf("cell %d = %d: loaded with %d answers", i, k, n)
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
	mark(t, s, slices.Index(s.sol, ring), black)
	act(t, s, `{"hint":true}`)
	b, _ = s.Save()
	if _, err := load(b); err != nil || s.Hints != numsquare.MaxCount || s.Mistakes != numsquare.MaxCount {
		t.Fatalf("at the bound: %v, hints %d mistakes %d", err, s.Hints, s.Mistakes)
	}
}

// TestUndoBound: the undo list keeps the last MaxUndo steps.
func TestUndoBound(t *testing.T) {
	g := newOf(t, `{}`, 3)
	for k := 0; k < numsquare.MaxUndo+10; k++ {
		mark(t, g, 0, int8(k%2)+1)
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
				_, err := newGame(json.RawMessage(`{"size":9,"level":"hard"}`), kit.Rand(seed, 5))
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
		_, rnd := numsquare.Today("neighbours", 5, "easy")
		var want *puzzle
		makes := 0
		for makes < todayMakes && want == nil {
			want, _ = Generate(rnd, 5, "easy")
			makes++
		}
		g, err := newGame(json.RawMessage(`{"size":5,"level":"easy","today":true}`), kit.Rand(1, 11))
		if want == nil {
			if err != errNoPuzzle {
				t.Fatalf("day %d: %v after %d makes that gave up", d, err, makes)
			}
			continue
		}
		if err != nil {
			t.Fatalf("day %d: %v, but make %d gives a puzzle", d, err, makes)
		}
		h := newOf(t, `{"size":5,"level":"easy","today":true}`, 99)
		if a := g.(*state); !(slices.Equal(a.Nums, want.b.nums) && slices.Equal(a.sol, want.sol)) || !(slices.Equal(h.Nums, want.b.nums) && slices.Equal(h.sol, want.sol)) {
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
