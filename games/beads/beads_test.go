package beads

import (
	"cmp"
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

// count counts the answers by plain search (linetest.Walk), up to limit, with its own bead checks: a bead is
// passed, black turning and white running straight, checked once its cell is done; a black bead's string runs
// straight on through both next cells, a white bead's turns in one, checked once those cells are done. fixed:
// line or cross where a piece is fixed, open elsewhere. It shares no code with the solver.
func count(n int, beads, fixed []int8, limit int) int {
	g := grids[n]
	dr, dc := [4]int{-1, 0, 1, 0}, [4]int{0, 1, 0, -1}
	// piece: the piece from cell (y, x) in direction d, or -1 off the board.
	piece := func(y, x, d int) int {
		y2, x2 := y+dr[d], x+dc[d]
		switch {
		case y < 0 || x < 0 || y >= n || x >= n || y2 < 0 || x2 < 0 || y2 >= n || x2 >= n:
			return -1
		case y2 == y:
			return g.Across(y, min(x, x2))
		}
		return g.Down(min(y, y2), x)
	}
	// ready[i]: the beads whose next cells are all done once cell i is done (the cell below, or the next cell of
	// the last row). needs[p]: the pieces bead p's checks read.
	ready, needs := make([][]int, n*n), map[int][]int{}
	for p, b := range beads {
		if b == none {
			continue
		}
		y, x := p/n, p%n
		at := (y+1)*n + x
		if y == n-1 {
			at = y*n + min(x+1, n-1)
		}
		ready[at] = append(ready[at], p)
		for d := 0; d < 4; d++ {
			needs[p] = append(needs[p], piece(y, x, d), piece(y+dr[d], x+dc[d], d))
		}
	}
	// keep[i]: before cell i, the done pieces that a bead's checks still to come read, in order.
	keep := make([][]int, n*n)
	for i := range keep {
		seen := map[int]bool{}
		for at := i; at < n*n; at++ {
			for _, p := range ready[at] {
				for _, e := range needs[p] {
					if e >= 0 && g.Ends[e][0] < i && !seen[e] {
						seen[e] = true
						keep[i] = append(keep[i], e)
					}
				}
			}
		}
		slices.Sort(keep[i])
	}
	has := func(on []bool, y, x, d int) bool {
		e := piece(y, x, d)
		return e >= 0 && on[e]
	}
	check := func(i int, on []bool) bool {
		if b := beads[i]; b != none {
			var h [4]bool
			k := 0
			for d := range h {
				h[d] = has(on, i/n, i%n, d)
				if h[d] {
					k++
				}
			}
			if k != 2 || (h[0] && h[2] || h[1] && h[3]) != (b == white) {
				return false
			}
		}
		for _, p := range ready[i] {
			y, x := p/n, p%n
			turns := false
			for d := 0; d < 4; d++ {
				if has(on, y, x, d) && !has(on, y+dr[d], x+dc[d], d) {
					turns = true
				}
			}
			if turns == (beads[p] == black) {
				return false
			}
		}
		return true
	}
	key := func(i int, on []bool) string {
		b := make([]byte, len(keep[i]))
		for k, e := range keep[i] {
			b[k] = "01"[btoi(on[e])]
		}
		return string(b)
	}
	return linetest.Walk(n, n, fixed, nil, limit, check, key)
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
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

// openWith: the first piece whose answer has mark m.
func openWith(g *state, m int8) int { return slices.Index(g.Answer(), m) }

// TestEveryPuzzleHasOneAnswer: 200 puzzles a size and level: the plain search finds exactly one answer, the
// solver's; the level's tier is the lowest that solves it.
func TestEveryPuzzleHasOneAnswer(t *testing.T) {
	for _, n := range sizes {
		for _, lv := range levelNames {
			t.Run(fmt.Sprint(n, lv), func(t *testing.T) {
				t.Parallel()
				nb := 0
				for seed := uint64(1); seed <= 200; seed++ {
					g := newOf(t, fmt.Sprintf(`{"size":%d,"level":%q}`, n, lv), seed)
					open := make([]int8, grids[n].Pieces())
					if c := count(n, g.Beads, open, 2); c != 1 || count(n, g.Beads, g.Answer(), 1) != 1 {
						t.Fatalf("seed %d: %d answers", seed, c)
					}
					if tier := linegrid.TierOf(grids[n], g.rules, open); tier != numsquare.Levels[lv] {
						t.Fatalf("seed %d: tier %d", seed, tier)
					}
					for _, b := range g.Beads {
						nb += btoi(b != none)
					}
				}
				t.Logf("%d x %d %s: %.1f beads a puzzle", n, n, lv, float64(nb)/200)
			})
		}
	}
}

// TestLoopsSpread: over 200 puzzles a size and level the answers differ (Gentle at least 60, Fair and Strong 40;
// Strong 6 x 6 gives 56), and every answer passes at
// least a quarter of the cells (a closed string passes as many cells as it has pieces), so on 8 x 8 and 9 x 9
// it does not shrink to a corner.
func TestLoopsSpread(t *testing.T) {
	for _, n := range sizes {
		for _, lv := range levelNames {
			t.Run(fmt.Sprint(n, lv), func(t *testing.T) {
				t.Parallel()
				seen := map[string]bool{}
				var shares []float64
				for seed := uint64(1); seed <= 200; seed++ {
					g := newOf(t, fmt.Sprintf(`{"size":%d,"level":%q}`, n, lv), seed)
					seen[fmt.Sprint(g.Answer())] = true
					on := 0
					for _, m := range g.Answer() {
						on += btoi(m == linegrid.Line)
					}
					share := float64(on) / float64(n*n)
					if share < 0.25 {
						t.Fatalf("seed %d: the answer passes %d of %d cells", seed, on, n*n)
					}
					shares = append(shares, share)
				}
				if least := map[string]int{"easy": 60, "medium": 40, "hard": 40}[lv]; len(seen) < least {
					t.Fatalf("%d different answers in 200", len(seen))
				}
				slices.Sort(shares)
				t.Logf("%d x %d %s: %d different answers; share of cells passed: least %.2f, median %.2f",
					n, n, lv, len(seen), shares[0], shares[100])
			})
		}
	}
}

// TestCountSeesAll: the plain search sees every answer of a small board: 6 by 6 with every piece empty but
// those inside the 3 by 3 corner, some beads there. A second plain count tries every set of the 12 pieces
// inside and keeps those that make one loop and keep every bead's rule as the rules page says it.
func TestCountSeesAll(t *testing.T) {
	n := 6
	g := grids[n]
	var inside []int
	fixed := make([]int8, g.Pieces())
	for e := range fixed {
		fixed[e] = linegrid.Cross
	}
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if c < 2 {
				inside = append(inside, g.Across(r, c))
			}
			if r < 2 {
				inside = append(inside, g.Down(r, c))
			}
		}
	}
	for _, e := range inside {
		fixed[e] = linegrid.Open
	}
	for _, c := range []struct {
		beads map[int]int8
		least int
	}{{nil, 13}, {map[int]int8{1: white}, 2}, {map[int]int8{0: black}, 2}, {map[int]int8{7: black}, 0},
		{map[int]int8{7: white}, 1}, {map[int]int8{0: black, 13: white}, 1}, {map[int]int8{1: white, 6: white}, 1}} {
		beads := make([]int8, n*n)
		for p, b := range c.beads {
			beads[p] = b
		}
		want := 0
		for set := 0; set < 1<<len(inside); set++ {
			on := make([]bool, g.Pieces())
			for k, e := range inside {
				on[e] = set>>k&1 == 1
			}
			want += btoi(oneLoop(n, on) && beadsKept(n, beads, on))
		}
		if got := count(n, beads, fixed, 100); got != want || want < c.least {
			t.Fatalf("beads %v: %d answers, %d by the second count", c.beads, got, want)
		}
		t.Logf("beads %v: %d answers", c.beads, want)
	}
}

// oneLoop: the pieces on make one closed loop: every cell has none or two, and all are joined.
func oneLoop(n int, on []bool) bool {
	g := grids[n]
	deg := make([]int, n*n)
	start, total := -1, 0
	for e, o := range on {
		if o {
			deg[g.Ends[e][0]]++
			deg[g.Ends[e][1]]++
			start, total = g.Ends[e][0], total+1
		}
	}
	for _, d := range deg {
		if d != 0 && d != 2 {
			return false
		}
	}
	if start < 0 {
		return false
	}
	seen := map[int]bool{start: true}
	todo := []int{start}
	reached := 0
	for len(todo) > 0 {
		p := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		for e, o := range on {
			if o && (g.Ends[e][0] == p || g.Ends[e][1] == p) {
				reached++
				q := g.Other(e, p)
				if !seen[q] {
					seen[q] = true
					todo = append(todo, q)
				}
			}
		}
	}
	return reached == 2*total
}

// beadsKept: each bead's rule, read from the pieces on by row and column: a black bead's string turns there and
// runs straight on through the next cell both ways; a white bead's runs straight through and turns in the
// cell before or after.
func beadsKept(n int, beads []int8, on []bool) bool {
	g := grids[n]
	dr, dc := [4]int{-1, 0, 1, 0}, [4]int{0, 1, 0, -1}
	has := func(y, x, d int) bool {
		y2, x2 := y+dr[d], x+dc[d]
		if y < 0 || x < 0 || y >= n || x >= n || y2 < 0 || x2 < 0 || y2 >= n || x2 >= n {
			return false
		}
		if y == y2 {
			return on[g.Across(y, min(x, x2))]
		}
		return on[g.Down(min(y, y2), x)]
	}
	for p, b := range beads {
		if b == none {
			continue
		}
		y, x := p/n, p%n
		var ds []int
		for d := 0; d < 4; d++ {
			if has(y, x, d) {
				ds = append(ds, d)
			}
		}
		if len(ds) != 2 {
			return false
		}
		straight := ds[1]-ds[0] == 2
		if (b == black) == straight {
			return false
		}
		onward := 0
		for _, d := range ds {
			onward += btoi(has(y+dr[d], x+dc[d], d))
		}
		if b == black && onward != 2 || b == white && onward == 2 {
			return false
		}
	}
	return true
}

// TestGeneratorTime: the maker's work, counted in solver steps (stepCalls in rules.go) over the same 30 puzzles
// of the largest size at each level. The count is the same on any machine, so the bound is sharp: a maker that
// needs half again as many steps fails, on a busy machine as on an idle one. The counts were measured 2026-12-12
// (mostSteps); a change to the maker that needs more steps moves them, with a word in its commit. Beside it a
// guard of 30 s a puzzle against a hang: alone the slowest took 0.60 s, starved (a quarter of a core) 2.7 s.
// TRIES_MEASURE=1 logs the loops tried a puzzle.
func TestGeneratorTime(t *testing.T) {
	mostSteps := map[string]int64{"easy": 99_215, "medium": 111_057, "hard": 937_057}
	n := sizes[len(sizes)-1]
	for _, lv := range levelNames {
		var worst, sum time.Duration
		tries, most := 0, 0
		steps0 := stepCalls.Load()
		for seed := uint64(1); seed <= 30; seed++ {
			t0 := time.Now()
			_, k, err := generate(kit.Rand(seed, 9), n, lv)
			if err != nil {
				t.Fatal(err)
			}
			d := time.Since(t0)
			worst, sum, tries, most = max(worst, d), sum+d, tries+k, max(most, k)
		}
		steps := stepCalls.Load() - steps0
		t.Logf("%d x %d %s: %d solver steps (at most %d); slowest of 30 puzzles %v, mean %v; loops tried a puzzle: mean %.1f, most %d",
			n, n, lv, steps, mostSteps[lv]*3/2, worst, sum/30, float64(tries)/30, most)
		if steps > mostSteps[lv]*3/2 {
			t.Errorf("%s: the maker took %d solver steps, more than half again the %d measured", lv, steps, mostSteps[lv])
		}
		if worst > 30*time.Second {
			t.Fatalf("a puzzle took %v", worst)
		}
	}
	if os.Getenv("TRIES_MEASURE") == "" {
		return
	}
	for _, n := range sizes {
		for _, lv := range levelNames {
			tries, most := 0, 0
			var worst time.Duration
			for seed := uint64(1); seed <= 200; seed++ {
				t0 := time.Now()
				_, k, _ := generate(kit.Rand(seed, 9), n, lv)
				tries, most, worst = tries+k, max(most, k), max(worst, time.Since(t0))
			}
			t.Logf("%d x %d %s: loops tried a puzzle over 200: mean %.2f, most %d; slowest %v", n, n, lv, float64(tries)/200, most, worst)
		}
	}
}

// TestPlayToTheEnd: the answer's string drawn by taps solves the puzzle, with one mistake on the way; crosses
// need not be set; then a tap is refused, Undo still works.
func TestPlayToTheEnd(t *testing.T) {
	g := newOf(t, `{"size":8,"level":"medium"}`, 4)
	sol := g.Answer()
	x := openWith(g, linegrid.Cross)
	act(t, g, fmt.Sprintf(`{"tap":%d}`, x)) // string on a piece of no string: a mistake
	act(t, g, fmt.Sprintf(`{"tap":%d}`, x)) // a cross
	last, beads := -1, 0
	for _, b := range g.Beads {
		beads += btoi(b != none)
	}
	for e, m := range sol {
		if m != linegrid.Line {
			continue
		}
		if g.Solved() {
			t.Fatal("solved before the last piece")
		}
		act(t, g, fmt.Sprintf(`{"tap":%d}`, e))
		last = e
	}
	v := g.View().(view)
	if !v.Solved || v.Status != "Solved." || v.Mistakes != 1 || v.Record != "8medium" || !v.Loop || len(v.Bad) != 0 || len(v.Met) != beads {
		t.Fatalf("view at the end: %+v", v)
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
// that goes back over string takes those pieces away.
func TestDrag(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"easy"}`, 3)
	gr := grids[6]
	row := []int{gr.Across(2, 0), gr.Across(2, 1), gr.Across(2, 2)}
	act(t, g, fmt.Sprintf(`{"tap":%d}`, row[1]))
	act(t, g, fmt.Sprintf(`{"tap":%d}`, row[1])) // a cross: the drag draws over it
	act(t, g, fmt.Sprintf(`{"draw":[%d,%d,%d]}`, row[0], row[1], row[2]))
	for _, e := range row {
		if g.Marks[e] != linegrid.Line {
			t.Fatalf("after the drag: piece %d is %d", e, g.Marks[e])
		}
	}
	act(t, g, `{"undo":true}`)
	if g.Marks[row[0]] != linegrid.Open || g.Marks[row[1]] != linegrid.Cross || g.Marks[row[2]] != linegrid.Open {
		t.Fatal("one undo takes the drag back")
	}
	act(t, g, fmt.Sprintf(`{"draw":[%d,%d,%d]}`, row[0], row[1], row[2]))
	act(t, g, fmt.Sprintf(`{"erase":[%d,%d]}`, row[2], row[1]))
	if g.Marks[row[0]] != linegrid.Line || g.Marks[row[1]] != linegrid.Open || g.Marks[row[2]] != linegrid.Open {
		t.Fatal("the drag back took the wrong pieces")
	}
	refuse(t, g, `{"draw":[1],"erase":[2]}`)
	refuse(t, g, fmt.Sprintf(`{"draw":[%d]}`, gr.Pieces()))
}

// TestIllegal: a tap out of range, an unknown action, bad options.
func TestIllegal(t *testing.T) {
	g := newOf(t, `{}`, 2)
	if g.Size != 6 || g.Level != "easy" {
		t.Fatalf("the default: %d %s", g.Size, g.Level)
	}
	refuse(t, g, `{"undo":true}`)
	refuse(t, g, `{"tap":-1}`)
	refuse(t, g, fmt.Sprintf(`{"tap":%d}`, grids[6].Pieces()))
	refuse(t, g, `{"tap":0.5}`)
	refuse(t, g, `{"jump":1}`)
	refuse(t, g, `{}`)
	for _, o := range []string{`{"size":7}`, `{"size":10}`, `{"level":"wild"}`, `{"size":"6"}`, `{"colour":1}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("new game %s was taken", o)
		}
	}
}

// TestViewRules: a black bead with its string straight through and a white bead with a turn are bad at once;
// a bead the answer keeps is met; a branch is named.
func TestViewRules(t *testing.T) {
	gr := grids[8]
	var g *state
	bl, wh := -1, -1
	for seed := uint64(3); bl < 0 || wh < 0; seed++ {
		g, bl, wh = newOf(t, `{"size":8,"level":"easy"}`, seed), -1, -1
		for p, b := range g.Beads {
			if y := p / 8; y == 0 || y == 7 {
				continue
			}
			if b == black && bl < 0 {
				bl = p
			}
			if b == white && wh < 0 && p%8 < 7 {
				wh = p
			}
		}
	}
	act(t, g, fmt.Sprintf(`{"draw":[%d,%d]}`, gr.Side(bl, 0), gr.Side(bl, 2)))
	act(t, g, fmt.Sprintf(`{"draw":[%d,%d]}`, gr.Side(wh, 0), gr.Side(wh, 1)))
	v := g.View().(view)
	if !slices.Contains(v.Bad, bl) || !slices.Contains(v.Bad, wh) {
		t.Fatalf("bad beads %v, want %d and %d", v.Bad, bl, wh)
	}
	act(t, g, `{"undo":true}`)
	act(t, g, `{"undo":true}`)
	if v := g.View().(view); len(v.Bad) != 0 || len(v.Met) != 0 || !strings.HasSuffix(v.Status, "not kept yet.") {
		t.Fatalf("fresh: bad %v met %v %q", v.Bad, v.Met, v.Status)
	}
	var mine []int
	for _, d := range []int{0, 1, 2, 3} {
		if e := gr.Side(bl, d); e >= 0 && g.Answer()[e] == linegrid.Line {
			mine = append(mine, e, gr.Side(gr.Step(bl, d), d))
		}
	}
	act(t, g, fmt.Sprintf(`{"draw":[%d,%d,%d,%d]}`, mine[0], mine[1], mine[2], mine[3]))
	if v := g.View().(view); !slices.Contains(v.Met, bl) {
		t.Fatalf("the black bead with its answer: met %v", v.Met)
	}
	p := 3*8 + 3
	act(t, g, fmt.Sprintf(`{"draw":[%d,%d,%d]}`, gr.Side(p, 0), gr.Side(p, 1), gr.Side(p, 2)))
	if v := g.View().(view); !slices.Contains(v.Branch, p) || v.Status != "The string branches." {
		t.Fatalf("branch: %v %q", v.Branch, v.Status)
	}
}

// TestCheckAndOff: a wrong mark is in off at once and in wrong after Check only; a right one in neither.
func TestCheckAndOff(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"easy"}`, 6)
	x, l := openWith(g, linegrid.Cross), openWith(g, linegrid.Line)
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
}

const bead = `(the|The) (black|white) bead in row (\d+), column (\d+)`

var (
	dirs     = map[string]int{"up": 0, "right": 1, "down": 2, "left": 3, "top": 0, "bottom": 2, "above": 0, "right of": 1, "below": 2, "left of": 3}
	blackNo  = regexp.MustCompile(`^` + bead + ` can not send its string (up|right|down|left)\. The string could not run straight through the next cell\. So this piece stays empty\.$`)
	blackOff = regexp.MustCompile(`^` + bead + ` can not send its string (up|right|down|left)\. It must go (up|right|down|left) or (up|right|down|left), so this piece is string\.$`)
	blackOne = regexp.MustCompile(`^` + bead + ` already sends its string (up|right|down|left), and it turns\. So this piece stays empty\.$`)
	blackOn  = regexp.MustCompile(`^` + bead + ` sends its string (up|right|down|left), and it runs straight through the next cell\. So this piece is string\.$`)
	whiteOn  = regexp.MustCompile(`^The string enters ` + bead + ` at its (top|right|bottom|left) side and runs straight through\. So this piece is string\.$`)
	whiteOff = regexp.MustCompile(`^The string can not leave ` + bead + ` at its (top|right|bottom|left) side\. So it does not run straight through that way, and this piece stays empty\.$`)
	whiteX   = regexp.MustCompile(`^The string runs straight through ` + bead + ` the other way\. So this piece stays empty\.$`)
	whiteCan = regexp.MustCompile(`^The string can not run straight through ` + bead + ` the other way\. So this piece is string\.$`)
	whiteT   = regexp.MustCompile(`^The string runs straight through ` + bead + ` and through the cell (above|right of|below|left of) it\. So it turns in the cell (above|right of|below|left of) it, and this piece stays empty\.$`)
	ways     = regexp.MustCompile(`^Every way the string can pass ` + bead + ` (has string on this piece\. So it is string|leaves this piece empty\. So it stays empty)\.$`)
)

// checkReason: the hint's sentence holds on the board before it: a shared sentence by linetest, the game's own
// here, each read from the marks by row and column (not by the solver's code).
func checkReason(t *testing.T, g *state, before []int8, e int, m int8, why string) {
	t.Helper()
	n := g.Size
	gr := grids[n]
	cnt := func(fixed []int8, limit int) int { return count(n, g.Beads, fixed, limit) }
	known, err := linetest.New(gr).Check(before, e, m, why, g.rules.Must, cnt)
	if known {
		if err != "" {
			t.Fatalf("piece %d mark %d: %q: %s", e, m, why, err)
		}
		return
	}
	fail := func(what string) { t.Fatalf("piece %d mark %d: %q: %s", e, m, why, what) }
	// mark: the mark from cell p going d; off the board, or from no cell, empty.
	mark := func(p, d int) int8 {
		if p < 0 {
			return linegrid.Cross
		}
		if f := gr.Side(p, d); f >= 0 {
			return before[f]
		}
		return linegrid.Cross
	}
	is := func(p, d int) bool { return p >= 0 && gr.Side(p, d) == e }
	var s []string
	var p int
	for _, re := range []*regexp.Regexp{blackNo, blackOff, blackOne, blackOn, whiteOn, whiteOff, whiteX, whiteCan, whiteT, ways} {
		if s = re.FindStringSubmatch(why); s != nil {
			r, _ := strconv.Atoi(s[3])
			c, _ := strconv.Atoi(s[4])
			p = (r-1)*n + c - 1
			want := map[string]int8{"black": black, "white": white}[s[2]]
			if r < 1 || r > n || c < 1 || c > n || g.Beads[p] != want {
				fail("no such bead")
			}
			s = s[5:]
			switch re {
			case blackNo:
				d := dirs[s[0]]
				q := gr.Step(p, d)
				if !is(p, d) || m != linegrid.Cross || q >= 0 && mark(q, d) != linegrid.Cross && g.Beads[q] != black {
					fail("the next cell lets the string run straight")
				}
			case blackOff:
				d, a, b := dirs[s[0]], dirs[s[1]], dirs[s[2]]
				q := gr.Step(p, d)
				if a != (d+2)%4 || b != d || !is(p, a) || m != linegrid.Line ||
					q >= 0 && mark(p, d) != linegrid.Cross && mark(q, d) != linegrid.Cross && g.Beads[q] != black {
					fail("the way is not closed")
				}
			case blackOne:
				d := dirs[s[0]]
				if mark(p, d) != linegrid.Line || !is(p, (d+2)%4) || m != linegrid.Cross {
					fail("not the opposite of the string")
				}
			case blackOn:
				d := dirs[s[0]]
				if mark(p, d) != linegrid.Line || !is(gr.Step(p, d), d) || m != linegrid.Line {
					fail("not the piece straight on")
				}
			case whiteOn, whiteOff:
				d := dirs[s[0]]
				if mark(p, d) != map[bool]int8{true: linegrid.Line, false: linegrid.Cross}[re == whiteOn] || !is(p, (d+2)%4) ||
					(m == linegrid.Line) != (re == whiteOn) {
					fail("not the opposite side")
				}
			case whiteX, whiteCan:
				ok := false
				for d := 0; d < 4; d++ {
					if is(p, d) {
						a, b := mark(p, (d+1)%4), mark(p, (d+3)%4)
						if re == whiteX {
							ok = (a == linegrid.Line || b == linegrid.Line) && m == linegrid.Cross
						} else {
							ok = (a == linegrid.Cross || b == linegrid.Cross) && m == linegrid.Line
						}
					}
				}
				if !ok {
					fail("the other way is not so")
				}
			case whiteT:
				a, b := dirs[s[0]], dirs[s[1]]
				q, q2 := gr.Step(p, a), gr.Step(p, b)
				if b != (a+2)%4 || mark(p, a) != linegrid.Line || mark(p, b) != linegrid.Line || mark(q, a) != linegrid.Line ||
					!is(q2, b) || m != linegrid.Cross {
					fail("the string does not run so")
				}
			case ways:
				if (m == linegrid.Line) != strings.HasPrefix(s[0], "has") || !waysAgree(n, g.Beads[p], p, before, e, m) {
					fail("not every way agrees")
				}
			}
			return
		}
	}
	fail("a reason of no kind")
}

// waysAgree: every way the string can pass bead b at p, read from the rules page, that fits the marks
// before, gives piece e mark m, and some way fits. A way: the string's two pieces at p and the piece straight
// on beyond each (black: turning, straight on beyond; white: straight, and beyond at least one side it does
// not run straight on); then the other pieces of those cells are empty: two pieces a cell on the string.
func waysAgree(n int, b int8, p int, before []int8, e int, m int8) bool {
	gr := grids[n]
	found := 0
	for d1 := 0; d1 < 4; d1++ {
		for d2 := d1 + 1; d2 < 4; d2++ {
			if (d2-d1 == 2) != (b == white) {
				continue
			}
			for turn := 0; turn < 2; turn++ {
				// turn: for white, which side turns (0 the d1 side, 1 the d2 side); black has one way.
				if b == black && turn == 1 {
					continue
				}
				want := map[int]int8{}
				okay := true
				put := func(f int, x int8) {
					if f < 0 {
						okay = okay && x == linegrid.Cross
						return
					}
					if w, ok := want[f]; ok && w != x {
						okay = false
					}
					want[f] = x
				}
				for d := 0; d < 4; d++ {
					put(gr.Side(p, d), map[bool]int8{true: linegrid.Line, false: linegrid.Cross}[d == d1 || d == d2])
				}
				for k, d := range []int{d1, d2} {
					q := gr.Step(p, d)
					if q < 0 {
						okay = false
						continue
					}
					straight := b == black || k != turn
					if b == white && k != turn {
						continue // the other side may run either way
					}
					put(gr.Side(q, d), map[bool]int8{true: linegrid.Line, false: linegrid.Cross}[straight])
					if straight {
						put(gr.Side(q, (d+1)%4), linegrid.Cross)
						put(gr.Side(q, (d+3)%4), linegrid.Cross)
					}
				}
				for f, x := range want {
					okay = okay && (before[f] == linegrid.Open || before[f] == x)
				}
				if !okay {
					continue
				}
				found++
				if want[e] != m {
					return false
				}
			}
		}
	}
	return found > 0
}

// TestHintsFollow: hints alone solve 200 puzzles of every size and level, the piece each hint names follows
// from the reason it gives, and no sentence of a hint has more than 20 words.
func TestHintsFollow(t *testing.T) {
	for _, n := range sizes {
		for _, lv := range levelNames {
			t.Run(fmt.Sprint(n, lv), func(t *testing.T) {
				t.Parallel()
				long, first := 0, ""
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
						for _, sen := range strings.SplitAfter(v.Why, ". ") {
							if w := len(strings.Fields(sen)); w > 20 {
								long++
								first = cmp.Or(first, fmt.Sprintf("seed %d: %d words in %q", seed, w, sen))
							}
						}
					}
					if v := g.View().(view); v.Mistakes != g.Hints {
						t.Fatalf("seed %d: mistakes %d, hints %d", seed, v.Mistakes, g.Hints)
					}
				}
				if long > 0 {
					t.Errorf("%d hint sentences of more than 20 words; the first, %s", long, first)
				}
			})
		}
	}
}

// TestHintAfterMistake: a wrong mark is the hint's first piece, and it goes.
func TestHintAfterMistake(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"easy"}`, 3)
	x, l := openWith(g, linegrid.Cross), openWith(g, linegrid.Line)
	act(t, g, fmt.Sprintf(`{"tap":%d}`, x))
	act(t, g, `{"hint":true}`)
	if v := g.View().(view); v.Hint != x || g.Marks[x] != linegrid.Open || v.Why != "The answer has no line on this piece, so it goes." {
		t.Fatalf("hint on a wrong line: %d %q", v.Hint, v.Why)
	}
	act(t, g, fmt.Sprintf(`{"tap":%d}`, l))
	act(t, g, fmt.Sprintf(`{"tap":%d}`, l))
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

// TestGentleIsSingleSteps: a Gentle puzzle is solved by steps that each look at one bead or one point of the
// string: what one bead's own cell and the string at it give, and at most gentleWays times "every way of one
// bead marks this piece the same". Never the loop step, a step one cell further, or a what-if.
func TestGentleIsSingleSteps(t *testing.T) {
	for _, n := range sizes {
		for seed := uint64(1); seed <= 50; seed++ {
			g := newOf(t, fmt.Sprintf(`{"size":%d,"level":"easy"}`, n), 7000+seed)
			_, steps, tier, ok := linegrid.Solve(grids[n], g.rules, make([]int8, grids[n].Pieces()), 3)
			if !ok || tier != 1 {
				t.Fatalf("%d seed %d: tier %d", n, seed, tier)
			}
			for _, st := range steps {
				far := st.Why == whyBlackNo || st.Why == whyWhiteTurn || st.Why == whyBlackTurn && st.M == linegrid.Line
				if st.Tier != 1 || far || st.Why == linegrid.WhyLoop || st.Why == linegrid.WhyIfLine || st.Why == linegrid.WhyIfCross {
					t.Fatalf("%d seed %d: step %+v", n, seed, st)
				}
			}
			if k := waySteps(steps); k > gentleWays {
				t.Fatalf("%d seed %d: %d steps of every way", n, seed, k)
			}
		}
	}
}

// TestLevelOnLoad: the level check on load. A saved puzzle loads under a level when that level's steps solve
// it and the steps of the level below do not. So a Gentle puzzle loads as Gentle, and also as Fair when it
// needs "every way of one bead" (for Fair a step of tier 2), but not as Fair once tier 1 alone solves it; a
// Strong puzzle never loads as Gentle or Fair, a Fair one not as Strong, and not as Gentle when it needs a
// step one cell further.
func TestLevelOnLoad(t *testing.T) {
	as := func(g *state, level string) error {
		b, _ := g.Save()
		var m map[string]any
		json.Unmarshal(b, &m)
		m["level"] = level
		b, _ = json.Marshal(m)
		_, err := load(b)
		return err
	}
	const refused = "the puzzle is not one of this level with one answer"
	gentle := newOf(t, `{"size":6,"level":"easy"}`, 7)
	if err := as(gentle, "easy"); err != nil {
		t.Fatalf("Gentle as Gentle: %v", err)
	}
	if err := as(gentle, "medium"); err != nil {
		t.Fatalf("Gentle that needs every way, as Fair: %v", err)
	}
	// The same loop with every bead it can hold: tier 1 alone solves it.
	full := newOf(t, `{"size":6,"level":"easy"}`, 7)
	full.Beads = allBeads(6, full.Answer())
	if tier := linegrid.TierOf(grids[6], newRules(6, full.Beads, false), make([]int8, grids[6].Pieces())); tier != 1 {
		t.Fatalf("every bead: tier %d", tier)
	}
	if err := as(full, "easy"); err != nil {
		t.Fatalf("single steps as Gentle: %v", err)
	}
	if err := as(full, "medium"); err == nil || err.Error() != refused {
		t.Fatalf("single steps as Fair: %v", err)
	}
	// A Fair puzzle that Gentle's steps do not solve: on 8 x 8 some need a step one cell further.
	var fair *state
	for seed := uint64(1); fair == nil; seed++ {
		g := newOf(t, `{"size":8,"level":"medium"}`, seed)
		if _, _, _, ok := linegrid.Solve(grids[8], newRules(8, g.Beads, true), make([]int8, grids[8].Pieces()), 1); !ok {
			fair = g
		}
	}
	strong := newOf(t, `{"size":6,"level":"hard"}`, 7)
	for _, c := range []struct {
		g     *state
		from  string
		level string
	}{{gentle, "easy", "hard"}, {full, "easy", "hard"}, {strong, "hard", "easy"}, {strong, "hard", "medium"},
		{fair, "medium", "easy"}, {fair, "medium", "hard"}} {
		if err := as(c.g, c.level); err == nil || err.Error() != refused {
			t.Fatalf("%s as %s: %v", c.from, c.level, err)
		}
	}
}

// TestTodayGoesOn: when today's maker gives up, it goes on from the date's own random stream, up to todayMakes
// makes, so two tablets still get the same puzzle; with one loop a make, some dates need a second or third.
func TestTodayGoesOn(t *testing.T) {
	defer func(f func() time.Time, k int) { numsquare.Now, maxTries = f, k }(numsquare.Now, maxTries)
	maxTries = 1
	again := 0
	for d := 1; d <= 60; d++ {
		numsquare.Now = func() time.Time { return time.Date(2027, 1, d, 9, 0, 0, 0, time.UTC) }
		_, rnd := numsquare.Today("beads", 6, "easy")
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
		if !slices.Equal(g.(*state).Beads, want.beads) || !slices.Equal(h.Beads, want.beads) {
			t.Fatalf("day %d: the tablets differ", d)
		}
		if makes > 1 {
			again++
		}
	}
	if again == 0 {
		t.Fatal("no date needed a second make")
	}
	t.Logf("60 dates with one loop a make: %d needed a second or third", again)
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
	if slices.Equal(a.Beads, c.Beads) {
		t.Fatal("the next day gives the same puzzle")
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
	g.Act(json.RawMessage(`{"check":true}`))
	vj, _ := json.Marshal(g.View())
	hj, _ := json.Marshal(h.View())
	if string(vj) != string(hj) {
		t.Fatalf("view after load differs:\n%s\n%s", vj, hj)
	}
}

// TestHostileSave: a save that lies is refused, never a crash.
func TestHostileSave(t *testing.T) {
	g := newOf(t, `{"size":8,"level":"medium"}`, 7)
	act(t, g, `{"hint":true}`)
	b, _ := g.Save()
	pieces := grids[8].Pieces()
	lines := make([]int, 64)
	for e, m := range g.Answer() {
		if m == linegrid.Line {
			lines[grids[8].Ends[e][0]]++
		}
	}
	empty := -1
	for p := range lines {
		if g.Answer()[grids[8].Side(p, 1)] != linegrid.Line && g.Answer()[grids[8].Side(p, 2)] != linegrid.Line && p%8 < 7 && p/8 < 7 &&
			(p == 0 || grids[8].Side(p, 3) < 0 || g.Answer()[grids[8].Side(p, 3)] != linegrid.Line) &&
			(grids[8].Side(p, 0) < 0 || g.Answer()[grids[8].Side(p, 0)] != linegrid.Line) {
			empty = p
			break
		}
	}
	bead := slices.IndexFunc(g.Beads, func(b int8) bool { return b != none })
	cases := map[string]func(m map[string]any){
		"size":        func(m map[string]any) { m["size"] = 6 },
		"size 7":      func(m map[string]any) { m["size"] = 7 },
		"big size":    func(m map[string]any) { m["size"] = 1e9 },
		"level":       func(m map[string]any) { m["level"] = "wild" },
		"other level": func(m map[string]any) { m["level"] = "hard" },
		"day":         func(m map[string]any) { m["day"] = "yesterday" },
		"beads short": func(m map[string]any) { m["beads"] = []int{1} },
		"beads long":  func(m map[string]any) { m["beads"] = make([]int, 65) },
		"bead over":   func(m map[string]any) { m["beads"].([]any)[0] = 3 },
		"bead under":  func(m map[string]any) { m["beads"].([]any)[0] = -1 },
		"bead float":  func(m map[string]any) { m["beads"].([]any)[0] = 1.5 },
		"bead added":  func(m map[string]any) { m["beads"].([]any)[empty] = 1 }, // a black bead off the string
		"bead other":  func(m map[string]any) { x := m["beads"].([]any); x[bead] = 3 - x[bead].(float64) },
		"no beads":    func(m map[string]any) { m["beads"] = make([]int, 64) },
		"marks":       func(m map[string]any) { m["marks"] = []int{} },
		"marks long":  func(m map[string]any) { m["marks"] = make([]int, pieces+1) },
		"mark over":   func(m map[string]any) { m["marks"].([]any)[1] = 3 },
		"mark float":  func(m map[string]any) { m["marks"].([]any)[1] = 0.5 },
		"undo piece":  func(m map[string]any) { m["undo"] = []map[string]int{{"e": pieces, "was": 0}} },
		"undo mark":   func(m map[string]any) { m["undo"] = []map[string]int{{"e": 0, "was": 5}} },
		"undo long":   func(m map[string]any) { m["undo"] = make([]map[string]int, numsquare.MaxUndo+1) },
		"mistakes":    func(m map[string]any) { m["mistakes"] = -3 },
		"many hints":  func(m map[string]any) { m["hints"] = numsquare.MaxCount + 1 },
		"strange":     func(m map[string]any) { m["colour"] = 1 },
	}
	// The cheap checks refuse these before the solver looks at the puzzle.
	first := map[string]string{"size 7": "bad size", "beads short": "bad file", "beads long": "bad file",
		"bead over": "bad bead", "bead under": "bad bead"}
	if empty < 0 {
		t.Fatal("no empty corner to put a bead in")
	}
	for name, f := range cases {
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		f(m)
		bad, _ := json.Marshal(m)
		_, err := load(bad)
		if err == nil {
			t.Errorf("%s: a bad save loaded", name)
		} else if w, ok := first[name]; ok && !strings.Contains(err.Error(), w) {
			t.Errorf("%s: refused by %q, not first by the check %q", name, err, w)
		}
	}
	for _, bad := range []string{``, `null`, `[]`, `{"size":8}`, `{`, strings.Repeat("[", 10000)} {
		if _, err := load([]byte(bad)); err == nil {
			t.Errorf("%q loaded", bad)
		}
	}
	if _, err := load(b); err != nil {
		t.Fatalf("the save itself: %v", err)
	}
}

// TestCountersStopAtTheBound: mistakes and hints stop at MaxCount, so the own save always loads.
func TestCountersStopAtTheBound(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"easy"}`, 3)
	g.Mistakes, g.Hints = numsquare.MaxCount, numsquare.MaxCount
	act(t, g, fmt.Sprintf(`{"tap":%d}`, openWith(g, linegrid.Cross)))
	act(t, g, `{"hint":true}`)
	b, _ := g.Save()
	if _, err := load(b); err != nil || g.Mistakes != numsquare.MaxCount || g.Hints != numsquare.MaxCount {
		t.Fatalf("at the bound: %v %d %d", err, g.Mistakes, g.Hints)
	}
}

// TestUndoBound: the undo list stops at MaxUndo; the own save still loads.
func TestUndoBound(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"easy"}`, 3)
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

// LOOPS_MEASURE=1: the most patches linegrid.PatchLoop grew for one coarse loop over 100,000 coarse loops of each
// size (the bound MaxPatches stays far above it; the numbers are in the report).
func TestPatchesMeasure(t *testing.T) {
	if os.Getenv("LOOPS_MEASURE") == "" {
		t.Skip("set LOOPS_MEASURE=1")
	}
	for _, n := range sizes {
		rnd, most, sum := kit.Rand(uint64(n), 17), 0, 0
		for range 100_000 {
			ys, xs := spread(rnd, n, loopShape.near), spread(rnd, n, loopShape.near)
			cg := linegrid.NewGrid(len(ys), len(xs), "", "", nil)
			m, k := linegrid.PatchLoopCount(rnd, cg, loopShape.lo, loopShape.hi)
			if m == nil {
				t.Fatalf("%d: no coarse loop", n)
			}
			most, sum = max(most, k), sum+k
		}
		t.Logf("%d x %d: 100,000 coarse loops, at most %d patches a loop, mean %.3f", n, n, most, float64(sum)/100_000)
	}
}
