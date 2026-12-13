package hedge

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"gamespaper/games/linegrid"
	"gamespaper/games/linegrid/linetest"
	"gamespaper/games/numsquare"
	"gamespaper/kit"
)

var levelNames = []string{"easy", "medium", "hard"}

// count counts the answers by plain search (linetest.Walk), up to limit. A cell's number is checked at each dot
// of its corners: no more sides of hedge than the number, and enough sides not yet decided to reach it. fixed:
// line or cross where a piece is fixed, open elsewhere. It shares no code with the solver.
func count(n int, clues, fixed []int8, limit int) int {
	g, d := grids[n], n+1
	// sides[cell]: top, left, right, bottom; each decided at its top or left dot, top left first.
	sides := make([][4]int, n*n)
	for i := range sides {
		r, c := i/n, i%n
		sides[i] = [4]int{g.Across(r, c), g.Down(r, c), g.Down(r, c+1), g.Across(r+1, c)}
	}
	at := func(e int) int { return g.Ends[e][0] } // the dot where piece e is decided
	ok := func(cell, i int, on []bool) bool {
		k := int(clues[cell])
		if k < 0 {
			return true
		}
		lines, open := 0, 0
		for _, e := range sides[cell] {
			switch {
			case at(e) > i:
				open++
			case on[e]:
				lines++
			}
		}
		return lines <= k && lines+open >= k
	}
	check := func(i int, on []bool) bool {
		r, c := i/d, i%d
		for _, rc := range [4][2]int{{r - 1, c - 1}, {r - 1, c}, {r, c - 1}, {r, c}} {
			if rc[0] >= 0 && rc[1] >= 0 && rc[0] < n && rc[1] < n && !ok(rc[0]*n+rc[1], i, on) {
				return false
			}
		}
		return true
	}
	// key: per cell with a number that is begun and not yet done before dot i, its sides of hedge so far.
	key := func(i int, on []bool) string {
		var b []byte
		for cell, k := range clues {
			if k < 0 || at(sides[cell][0]) >= i || at(sides[cell][3]) < i {
				continue
			}
			lines := byte('0')
			for _, e := range sides[cell] {
				if at(e) < i && on[e] {
					lines++
				}
			}
			b = append(b, lines)
		}
		return string(b)
	}
	return linetest.Walk(d, d, fixed, nil, limit, check, key)
}

func newOf(t testing.TB, opts string, seed uint64) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 11))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func act(t testing.TB, g *state, a string) {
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

func lineOf(sol []int8) []int {
	var out []int
	for e, m := range sol {
		if m == linegrid.Line {
			out = append(out, e)
		}
	}
	return out
}

// TestEveryPuzzleHasOneAnswer: 200 puzzles a size and level: the plain search finds exactly one answer, the
// solver's; the level's tier is the lowest that solves it.
func TestEveryPuzzleHasOneAnswer(t *testing.T) {
	for _, n := range sizes {
		for _, lv := range levelNames {
			t.Run(fmt.Sprint(n, lv), func(t *testing.T) {
				t.Parallel()
				clues := 0
				for seed := uint64(1); seed <= 200; seed++ {
					g := newOf(t, fmt.Sprintf(`{"size":%d,"level":%q}`, n, lv), seed)
					c := count(n, g.Clues, make([]int8, grids[n].Pieces()), 2)
					if c != 1 || count(n, g.Clues, g.Answer(), 1) != 1 {
						t.Fatalf("seed %d: %d answers", seed, c)
					}
					if tier := linegrid.TierOf(grids[n], g.rules, make([]int8, grids[n].Pieces())); tier != numsquare.Levels[lv] {
						t.Fatalf("seed %d: tier %d", seed, tier)
					}
					for _, k := range g.Clues {
						if k != none {
							clues++
						}
					}
				}
				t.Logf("%d x %d %s: %.1f numbers a puzzle", n, n, lv, float64(clues)/200)
			})
		}
	}
}

// TestCountSeesAll: the plain search sees every answer of a small board. 5 by 5, every cell 0 but some: with
// only the top left cell free, no loop (its sides touch 0s); with the 2 by 2 corner free, one (the corner cell's
// own loop: a loop through the other three would run along a 0); with the 3 by 3 corner free, 13 (the patches of
// the 2 by 2 corner that make one loop: 4 cells, 4 pairs side by side, 4 of three cells and the whole square).
func TestCountSeesAll(t *testing.T) {
	for _, c := range []struct {
		free []int
		want int
	}{{[]int{0}, 0}, {[]int{0, 1, 5, 6}, 1}, {[]int{0, 1, 2, 5, 6, 7, 10, 11, 12}, 13}} {
		clues := make([]int8, 25)
		for _, i := range c.free {
			clues[i] = none
		}
		if got := count(5, clues, make([]int8, grids[5].Pieces()), 100); got != c.want {
			t.Fatalf("free cells %v: %d answers, want %d", c.free, got, c.want)
		}
	}
	// A fixed mark: the corner cell's loop with its top side crossed leaves the 3 by 3 corner 13 - 7 (the 7
	// patches that hold the top left cell).
	clues := make([]int8, 25)
	for _, i := range []int{0, 1, 2, 5, 6, 7, 10, 11, 12} {
		clues[i] = none
	}
	fixed := make([]int8, grids[5].Pieces())
	fixed[grids[5].Across(0, 0)] = linegrid.Cross
	if got := count(5, clues, fixed, 100); got != 6 {
		t.Fatalf("with a cross: %d answers, want 6", got)
	}
}

// TestGeneratorTime: a guard against a maker that hangs, no more: a puzzle of the largest size at each level in 5 s
// at most. Alone on this machine the slowest took 0.10 s (2026-12-12); a wall clock says little on a busy machine,
// so the bound is wide. TRIES_MEASURE=1 logs the loops tried a puzzle.
func TestGeneratorTime(t *testing.T) {
	n := sizes[len(sizes)-1]
	for _, lv := range levelNames {
		var worst, sum time.Duration
		tries, most := 0, 0
		for seed := uint64(1); seed <= 30; seed++ {
			t0 := time.Now()
			_, k, err := generate(kit.Rand(seed, 9), n, lv)
			if err != nil {
				t.Fatal(err)
			}
			d := time.Since(t0)
			worst, sum, tries, most = max(worst, d), sum+d, tries+k, max(most, k)
		}
		t.Logf("%d x %d %s: slowest of 30 puzzles %v, mean %v; loops tried a puzzle: mean %.1f, most %d", n, n, lv,
			worst, sum/30, float64(tries)/30, most)
		if worst > 5*time.Second {
			t.Fatalf("a puzzle took %v", worst)
		}
	}
	if os.Getenv("TRIES_MEASURE") == "" {
		return
	}
	for _, n := range sizes {
		for _, lv := range levelNames {
			tries, most := 0, 0
			for seed := uint64(1); seed <= 200; seed++ {
				_, k, _ := generate(kit.Rand(seed, 9), n, lv)
				tries, most = tries+k, max(most, k)
			}
			t.Logf("%d x %d %s: loops tried a puzzle over 200: mean %.2f, most %d", n, n, lv, float64(tries)/200, most)
		}
	}
}

// TestPlayToTheEnd: the answer's line drawn by taps solves the puzzle, with one mistake on the way; crosses need
// not be set; then a tap is refused, Undo still works.
func TestPlayToTheEnd(t *testing.T) {
	g := newOf(t, `{"size":7,"level":"medium"}`, 4)
	sol := g.Answer()
	x := slices.Index(sol, linegrid.Cross)
	act(t, g, fmt.Sprintf(`{"tap":%d}`, x)) // line on a piece of no hedge: a mistake
	act(t, g, fmt.Sprintf(`{"tap":%d}`, x)) // a cross
	last := -1
	for _, e := range lineOf(sol) {
		if g.Solved() {
			t.Fatal("solved before the last piece")
		}
		act(t, g, fmt.Sprintf(`{"tap":%d}`, e))
		last = e
	}
	v := g.View().(view)
	if !v.Solved || v.Status != "Solved." || v.Mistakes != 1 || v.Record != "7medium" || !v.Loop || len(v.Bad) != 0 {
		t.Fatalf("view at the end: %+v", v.View)
	}
	numbers, zeros := 0, 0
	for _, k := range g.Clues {
		if k != none {
			numbers++
		}
		if k == 0 {
			zeros++
		}
	}
	if len(v.Met) != numbers || zeros == 0 {
		t.Fatalf("at the end, %d of %d numbers met (%d zeros)", len(v.Met), numbers, zeros)
	}
	refuse(t, g, fmt.Sprintf(`{"tap":%d}`, last))
	refuse(t, g, `{"hint":true}`)
	refuse(t, g, fmt.Sprintf(`{"draw":[%d]}`, x))
	act(t, g, `{"undo":true}`)
	if g.Solved() {
		t.Fatal("undo of the last piece: still solved")
	}
}

// TestDrag: a drag draws every piece it passes and takes none away; one Undo takes the whole drag back; a drag
// that goes back over line takes those pieces away; given marks and repeats change nothing.
func TestDrag(t *testing.T) {
	g := newOf(t, `{"size":5,"level":"easy"}`, 3)
	gr := grids[5]
	row := []int{gr.Across(0, 0), gr.Across(0, 1), gr.Across(0, 2)}
	act(t, g, fmt.Sprintf(`{"tap":%d}`, row[1]))
	act(t, g, fmt.Sprintf(`{"tap":%d}`, row[1])) // a cross: the drag draws over it
	act(t, g, fmt.Sprintf(`{"draw":[%d,%d,%d]}`, row[0], row[1], row[2]))
	for _, e := range row {
		if g.Marks[e] != linegrid.Line {
			t.Fatalf("after the drag: piece %d is %d", e, g.Marks[e])
		}
	}
	act(t, g, fmt.Sprintf(`{"draw":[%d,%d]}`, row[0], row[1])) // over line: nothing changes, no undo step
	act(t, g, `{"undo":true}`)
	if g.Marks[row[0]] != linegrid.Open || g.Marks[row[1]] != linegrid.Cross || g.Marks[row[2]] != linegrid.Open {
		t.Fatalf("one undo takes the drag back: %d %d %d", g.Marks[row[0]], g.Marks[row[1]], g.Marks[row[2]])
	}
	act(t, g, fmt.Sprintf(`{"draw":[%d,%d,%d]}`, row[0], row[1], row[2]))
	act(t, g, fmt.Sprintf(`{"erase":[%d,%d]}`, row[2], row[1]))
	if g.Marks[row[0]] != linegrid.Line || g.Marks[row[1]] != linegrid.Open || g.Marks[row[2]] != linegrid.Open {
		t.Fatal("the drag back took the wrong pieces")
	}
	act(t, g, `{"undo":true}`)
	if g.Marks[row[1]] != linegrid.Line || g.Marks[row[2]] != linegrid.Line {
		t.Fatal("undo of the drag back")
	}
	refuse(t, g, `{"draw":[1],"erase":[2]}`)
	refuse(t, g, `{"draw":[-1]}`)
	refuse(t, g, fmt.Sprintf(`{"draw":[%d]}`, gr.Pieces()))
	refuse(t, g, fmt.Sprintf(`{"draw":%s}`, strings.Repeat("[", 1)+strings.Repeat("0,", linegrid.MaxDrag)+"0]"))
}

// TestIllegal: a tap out of range, an unknown action, bad options.
func TestIllegal(t *testing.T) {
	g := newOf(t, `{}`, 2)
	refuse(t, g, `{"undo":true}`)
	refuse(t, g, `{"tap":-1}`)
	refuse(t, g, fmt.Sprintf(`{"tap":%d}`, grids[5].Pieces()))
	refuse(t, g, `{"tap":0.5}`)
	refuse(t, g, `{"mark":{"I":0,"M":1}}`)
	refuse(t, g, `{"jump":1}`)
	refuse(t, g, `{}`)
	for _, o := range []string{`{"size":10}`, `{"size":4}`, `{"size":6}`, `{"level":"wild"}`, `{"size":"5"}`, `{"colour":1}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("new game %s was taken", o)
		}
	}
}

// TestViewRules: a number with too many sides, or too few left, is bad; one with its count is met; a branch and
// an early loop are named.
func TestViewRules(t *testing.T) {
	g := newOf(t, `{"size":5,"level":"easy"}`, 3)
	start := g.View().(view)
	unmet := 0
	for _, k := range g.Clues {
		if k > 0 {
			unmet++
		}
	}
	if start.Status != linegrid.Plural(unmet, "number", "numbers")+" not met yet." {
		t.Fatalf("at the start: %q (%d numbers above 0)", start.Status, unmet)
	}
	if len(start.Met) != 0 {
		t.Fatalf("met at the start: %v", start.Met)
	}
	// A number: cross all its sides: bad unless it is 0.
	i := slices.IndexFunc(g.Clues, func(k int8) bool { return k > 0 })
	for _, e := range sides[5][i] {
		act(t, g, fmt.Sprintf(`{"tap":%d}`, e))
		act(t, g, fmt.Sprintf(`{"tap":%d}`, e))
	}
	if v := g.View().(view); !slices.Contains(v.Bad, i) {
		t.Fatalf("a %d with no side left is not bad: %v", g.Clues[i], v.Bad)
	}
	for range 8 {
		act(t, g, `{"undo":true}`)
	}
	// Exactly its count of sides: met.
	for _, e := range sides[5][i][:g.Clues[i]] {
		act(t, g, fmt.Sprintf(`{"tap":%d}`, e))
	}
	if v := g.View().(view); !slices.Contains(v.Met, i) || slices.Contains(v.Bad, i) {
		t.Fatalf("a %d with its sides is not met: %v %v", g.Clues[i], v.Met, v.Bad)
	}
	for range int(g.Clues[i]) {
		act(t, g, `{"undo":true}`)
	}
	// A 0: met only once all four sides are crossed.
	if z := slices.Index(g.Clues, 0); z >= 0 {
		for k, e := range sides[5][z] {
			if v := g.View().(view); slices.Contains(v.Met, z) {
				t.Fatalf("a 0 with %d of its sides crossed is met", k)
			}
			act(t, g, fmt.Sprintf(`{"tap":%d}`, e))
			act(t, g, fmt.Sprintf(`{"tap":%d}`, e))
		}
		if v := g.View().(view); !slices.Contains(v.Met, z) {
			t.Fatalf("a 0 with all sides crossed is not met: %v", v.Met)
		}
		for range 8 {
			act(t, g, `{"undo":true}`)
		}
	}
	// A branch at the dot of the top left corner of row 2, column 2: three pieces.
	gr := grids[5]
	p := 1*6 + 1
	for _, e := range gr.At[p][:3] {
		act(t, g, fmt.Sprintf(`{"tap":%d}`, e))
	}
	if v := g.View().(view); !slices.Equal(v.Branch, []int{p}) || v.Status != "The hedge branches." {
		t.Fatalf("branch: %v %q", v.Branch, v.Status)
	}
	for range 3 {
		act(t, g, `{"undo":true}`)
	}
	// A loop around one cell that is not the answer.
	for _, e := range sides[5][24] {
		act(t, g, fmt.Sprintf(`{"tap":%d}`, e))
	}
	if v := g.View().(view); !v.Loop || v.Solved || v.Status != "The hedge is closed, but it is not the answer yet." {
		t.Fatalf("early loop: %v %q", v.Loop, v.Status)
	}
}

// TestCheckAndOff: a wrong mark is in off at once and in wrong after Check only; a right one in neither.
func TestCheckAndOff(t *testing.T) {
	g := newOf(t, `{"size":5,"level":"easy"}`, 6)
	sol := g.Answer()
	x, l := slices.Index(sol, linegrid.Cross), slices.Index(sol, linegrid.Line)
	act(t, g, fmt.Sprintf(`{"tap":%d}`, x))
	act(t, g, fmt.Sprintf(`{"tap":%d}`, l))
	v := g.View().(view)
	if !slices.Equal(v.Off, []int{x}) || len(v.Wrong) != 0 {
		t.Fatalf("before Check: off %v wrong %v", v.Off, v.Wrong)
	}
	act(t, g, `{"check":true}`)
	v = g.View().(view)
	if !slices.Equal(v.Wrong, []int{x}) || !v.Checked || v.Status != "1 mark is wrong." {
		t.Fatalf("after Check: wrong %v %q", v.Wrong, v.Status)
	}
	act(t, g, fmt.Sprintf(`{"tap":%d}`, x)) // now a cross: right
	if v = g.View().(view); len(v.Off) != 0 || v.Checked {
		t.Fatalf("after the fix: off %v checked %v", v.Off, v.Checked)
	}
}

var (
	hasSays     = regexp.MustCompile(`^The (\d) in row (\d+), column (\d+) (already has (its one side|its two sides|its three sides) of hedge|takes no hedge), so this piece stays empty\.$`)
	needsSays   = regexp.MustCompile(`^The (\d) in row (\d+), column (\d+) needs every side it has left, so this piece is hedge\.$`)
	cornersSays = regexp.MustCompile(`^Give the (\d) in row (\d+), column (\d+) its sides and leave no dot at a loose end\. Every way to do that (has hedge on this piece\. So it is hedge|leaves this piece empty\. So it stays empty)\.$`)
)

// checkReason: the hint's sentence holds on the board before it: a shared sentence by linetest, the game's own
// here. A number's step names a number with its count, the piece is its side, and the count fits; the corner
// step leaves no answer with the other mark.
func checkReason(t *testing.T, g *state, before []int8, e int, m int8, why string) {
	t.Helper()
	n := g.Size
	cnt := func(fixed []int8, limit int) int { return count(n, g.Clues, fixed, limit) }
	known, err := linetest.New(grids[n]).Check(before, e, m, why, g.rules.Must, cnt)
	if known {
		if err != "" {
			t.Fatalf("piece %d mark %d: %q: %s", e, m, why, err)
		}
		return
	}
	var s []string
	for _, re := range []*regexp.Regexp{hasSays, needsSays, cornersSays} {
		if s = re.FindStringSubmatch(why); s != nil {
			break
		}
	}
	if s == nil {
		t.Fatalf("piece %d: a reason of no kind: %q", e, why)
	}
	r, _ := strconv.Atoi(s[2])
	c, _ := strconv.Atoi(s[3])
	i := (r-1)*n + c - 1
	if i < 0 || i >= n*n || strconv.Itoa(int(g.Clues[i])) != s[1] || !slices.Contains(sides[n][i][:], e) {
		t.Fatalf("piece %d: %q names no number beside it", e, why)
	}
	lines, opens := g.rules.count(before, i)
	k := int(g.Clues[i])
	switch {
	case hasSays.MatchString(why):
		if m != linegrid.Cross || lines != k {
			t.Fatalf("piece %d: %q, but the number has %d sides", e, why, lines)
		}
	case needsSays.MatchString(why):
		if m != linegrid.Line || lines+opens != k {
			t.Fatalf("piece %d: %q, but %d + %d", e, why, lines, opens)
		}
	default:
		if (m == linegrid.Line) != strings.Contains(why, "it is hedge") {
			t.Fatalf("piece %d: %q gives the other mark", e, why)
		}
		fixed := slices.Clone(before)
		fixed[e] = linegrid.Line + linegrid.Cross - m
		if cnt(fixed, 1) != 0 {
			t.Fatalf("piece %d: %q, but the other mark has an answer", e, why)
		}
	}
}

// TestHintsFollow: hints alone solve 200 puzzles of every size and level, and the piece each hint names follows
// from the reason it gives.
func TestHintsFollow(t *testing.T) {
	for _, n := range sizes {
		for _, lv := range levelNames {
			t.Run(fmt.Sprint(n, lv), func(t *testing.T) {
				t.Parallel()
				for seed := uint64(1); seed <= 200; seed++ {
					g := newOf(t, fmt.Sprintf(`{"size":%d,"level":%q}`, n, lv), 1000+seed)
					for k := 0; !g.Solved(); k++ {
						if k > grids[n].Pieces() {
							t.Fatalf("seed %d: no end after %d hints", seed, k)
						}
						before := slices.Clone(g.Marks)
						act(t, g, `{"hint":true}`)
						v := g.View().(view)
						e := v.Hint
						if g.Marks[e] != g.Answer()[e] || before[e] != linegrid.Open {
							t.Fatalf("seed %d: hint at %d gave %d over %d", seed, e, g.Marks[e], before[e])
						}
						checkReason(t, g, before, e, g.Marks[e], v.Why)
					}
					if v := g.View().(view); v.Mistakes != g.Hints {
						t.Fatalf("seed %d: mistakes %d, hints %d", seed, v.Mistakes, g.Hints)
					}
				}
			})
		}
	}
}

// TestHintAfterMistake: a wrong mark is the hint's first piece, and it goes.
func TestHintAfterMistake(t *testing.T) {
	g := newOf(t, `{"size":5,"level":"easy"}`, 3)
	sol := g.Answer()
	x, l := slices.Index(sol, linegrid.Cross), slices.Index(sol, linegrid.Line)
	act(t, g, fmt.Sprintf(`{"tap":%d}`, x))
	act(t, g, `{"hint":true}`)
	if v := g.View().(view); v.Hint != x || g.Marks[x] != linegrid.Open || v.Why != "The answer has no line on this piece, so it goes." {
		t.Fatalf("hint on a wrong line: %d %q", v.Hint, v.Why)
	}
	act(t, g, fmt.Sprintf(`{"tap":%d}`, l))
	act(t, g, fmt.Sprintf(`{"tap":%d}`, l)) // a cross on the answer's line
	act(t, g, `{"hint":true}`)
	if v := g.View().(view); v.Hint != l || g.Marks[l] != linegrid.Open || v.Why != "The answer has line on this piece, so the cross goes." {
		t.Fatalf("hint on a wrong cross: %d %q", v.Hint, v.Why)
	}
	if g.Mistakes != 2 {
		t.Fatalf("mistakes %d", g.Mistakes)
	}
}

// TestStrongIsFair: 200 Strong puzzles of every size need at most MaxIfs what-ifs, each with its rule broken
// within MaxDepth more marks, and each gives the answer's mark.
func TestStrongIsFair(t *testing.T) {
	for _, n := range sizes {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			most, deepest := 0, 0
			for seed := uint64(1); seed <= 200; seed++ {
				g := newOf(t, fmt.Sprintf(`{"size":%d,"level":"hard"}`, n), 5000+seed)
				_, steps, _, ok := linegrid.Solve(grids[n], g.rules, make([]int8, grids[n].Pieces()), 3)
				ifs := 0
				for _, st := range steps {
					if st.Why != linegrid.WhyIfLine && st.Why != linegrid.WhyIfCross {
						continue
					}
					ifs++
					if st.If.Depth > numsquare.MaxDepth || st.If.E != st.E || st.If.Try == st.M || g.Answer()[st.E] != st.M {
						t.Fatalf("seed %d: what-if %+v", seed, st)
					}
					deepest = max(deepest, st.If.Depth)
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

// TestGentleIsSingleSteps: a Gentle puzzle needs no step of tier 2 or 3: each step looks at one dot or one
// number.
func TestGentleIsSingleSteps(t *testing.T) {
	for seed := uint64(1); seed <= 50; seed++ {
		g := newOf(t, `{"size":5,"level":"easy"}`, 7000+seed)
		_, steps, tier, ok := linegrid.Solve(grids[5], g.rules, make([]int8, grids[5].Pieces()), 1)
		if !ok || tier != 1 {
			t.Fatalf("seed %d: tier %d", seed, tier)
		}
		for _, st := range steps {
			if st.Tier != 1 || st.Why == whyCorners || st.Why == linegrid.WhyLoop {
				t.Fatalf("seed %d: step %+v", seed, st)
			}
		}
	}
}

// TestLevelOnLoad: a puzzle saved under another level is refused (the level check on load).
func TestLevelOnLoad(t *testing.T) {
	for _, c := range [][2]string{{"easy", "hard"}, {"hard", "easy"}, {"medium", "easy"}} {
		g := newOf(t, fmt.Sprintf(`{"size":5,"level":%q}`, c[0]), 7)
		b, _ := g.Save()
		var m map[string]any
		json.Unmarshal(b, &m)
		m["level"] = c[1]
		bad, _ := json.Marshal(m)
		if _, err := load(bad); err == nil || err.Error() != "the puzzle is not one of this level with one answer" {
			t.Fatalf("%s as %s: %v", c[0], c[1], err)
		}
	}
}

// TestTodayIsTheSameEverywhere: today's puzzle comes from the date: two tablets get the same, another day another.
func TestTodayIsTheSameEverywhere(t *testing.T) {
	defer func(f func() time.Time) { numsquare.Now = f }(numsquare.Now)
	numsquare.Now = func() time.Time { return time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC) }
	a := newOf(t, `{"size":7,"level":"medium","today":true}`, 1)
	b := newOf(t, `{"size":7,"level":"medium","today":true}`, 99)
	sa, _ := a.Save()
	sb, _ := b.Save()
	if a.Day != "2026-12-08" || string(sa) != string(sb) {
		t.Fatalf("today on two tablets: %s\n%s\n%s", a.Day, sa, sb)
	}
	numsquare.Now = func() time.Time { return time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC) }
	c := newOf(t, `{"size":7,"level":"medium","today":true}`, 1)
	if slices.Equal(a.Clues, c.Clues) {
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
	e := slices.Index(g.Marks, linegrid.Open)
	act(t, g, fmt.Sprintf(`{"draw":[%d]}`, e))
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
	g := newOf(t, `{"size":7,"level":"medium"}`, 7)
	act(t, g, `{"hint":true}`)
	b, _ := g.Save()
	pieces := grids[7].Pieces()
	cases := map[string]func(m map[string]any){
		"size":         func(m map[string]any) { m["size"] = 5 },
		"size 10":      func(m map[string]any) { m["size"] = 10 },
		"big size":     func(m map[string]any) { m["size"] = 1e9 },
		"level":        func(m map[string]any) { m["level"] = "wild" },
		"other level":  func(m map[string]any) { m["level"] = "easy" },
		"day":          func(m map[string]any) { m["day"] = "yesterday" },
		"clues short":  func(m map[string]any) { m["clues"] = []int{1} },
		"clue over":    func(m map[string]any) { m["clues"].([]any)[0] = 4 },
		"clue under":   func(m map[string]any) { m["clues"].([]any)[0] = -2 },
		"no clues":     func(m map[string]any) { m["clues"] = make([]int, 49) },
		"clue changed": func(m map[string]any) { m["clues"] = flipClue(m["clues"].([]any)) },
		"marks":        func(m map[string]any) { m["marks"] = []int{} },
		"marks long":   func(m map[string]any) { m["marks"] = make([]int, pieces+1) },
		"mark over":    func(m map[string]any) { m["marks"].([]any)[1] = 3 },
		"mark under":   func(m map[string]any) { m["marks"].([]any)[1] = -1 },
		"mark float":   func(m map[string]any) { m["marks"].([]any)[1] = 0.5 },
		"undo piece":   func(m map[string]any) { m["undo"] = []map[string]int{{"e": pieces, "was": 0}} },
		"undo below":   func(m map[string]any) { m["undo"] = []map[string]int{{"e": -1, "was": 0}} },
		"undo mark":    func(m map[string]any) { m["undo"] = []map[string]int{{"e": 1, "was": 7}} },
		"undo long":    func(m map[string]any) { m["undo"] = make([]map[string]int, numsquare.MaxUndo+1) },
		"mistakes":     func(m map[string]any) { m["mistakes"] = -3 },
		"many hints":   func(m map[string]any) { m["hints"] = numsquare.MaxCount + 1 },
		"strange":      func(m map[string]any) { m["colour"] = 1 },
		"no undo":      func(m map[string]any) { m["undo"] = "x" },
	}
	for name, f := range cases {
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		f(m)
		bad, _ := json.Marshal(m)
		if _, err := load(bad); err == nil {
			t.Errorf("%s: a bad save loaded", name)
		}
	}
	for _, bad := range []string{``, `null`, `[]`, `{"size":7}`, `{`, strings.Repeat("[", 10000)} {
		if _, err := load([]byte(bad)); err == nil {
			t.Errorf("%q loaded", bad)
		}
	}
	if _, err := load(b); err != nil {
		t.Fatalf("the save itself: %v", err)
	}
}

// flipClue: the first number that is set becomes another (or none): the board is no longer the saved puzzle.
func flipClue(c []any) []any {
	for i, x := range c {
		if k := x.(float64); k >= 0 {
			c[i] = float64((int(k) + 1) % 4)
			return c
		}
	}
	return c
}

// TestCountersStopAtTheBound: mistakes and hints stop at MaxCount, so the own save always loads.
func TestCountersStopAtTheBound(t *testing.T) {
	g := newOf(t, `{"size":5,"level":"easy"}`, 3)
	g.Mistakes, g.Hints = numsquare.MaxCount, numsquare.MaxCount
	x := slices.Index(g.Answer(), linegrid.Cross)
	act(t, g, fmt.Sprintf(`{"tap":%d}`, x))
	act(t, g, `{"hint":true}`)
	b, _ := g.Save()
	if _, err := load(b); err != nil || g.Mistakes != numsquare.MaxCount || g.Hints != numsquare.MaxCount {
		t.Fatalf("at the bound: %v %d %d", err, g.Mistakes, g.Hints)
	}
}

// TestUndoBound: the undo list stops at MaxUndo; a drag cut at the start still undoes as one.
func TestUndoBound(t *testing.T) {
	g := newOf(t, `{"size":5,"level":"easy"}`, 3)
	for k := 0; k < numsquare.MaxUndo+5; k++ {
		act(t, g, `{"tap":0}`)
	}
	if len(g.Undo) != numsquare.MaxUndo || g.Undo[0].More {
		t.Fatalf("undo list %d", len(g.Undo))
	}
	b, _ := g.Save()
	if _, err := load(b); err != nil {
		t.Fatal(err)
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
		_, rnd := numsquare.Today("hedge", 5, "easy")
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
		if a := g.(*state); !(slices.Equal(a.Clues, want.clues)) || !(slices.Equal(h.Clues, want.clues)) {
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

// LOOPS_MEASURE=1: the most patches linegrid.PatchLoop grew for one hedge over 100,000 hedges of each size (the
// bound MaxPatches stays far above it; the numbers are in the report).
func TestPatchesMeasure(t *testing.T) {
	if os.Getenv("LOOPS_MEASURE") == "" {
		t.Skip("set LOOPS_MEASURE=1")
	}
	for _, n := range sizes {
		rnd, most, sum := kit.Rand(uint64(n), 17), 0, 0
		for range 100_000 {
			m, k := linegrid.PatchLoopCount(rnd, grids[n], 1.0/3, 3.0/5)
			if m == nil {
				t.Fatalf("%d: no hedge", n)
			}
			most, sum = max(most, k), sum+k
		}
		t.Logf("%d x %d: 100,000 hedges, at most %d patches a hedge, mean %.3f", n, n, most, float64(sum)/100_000)
	}
}
