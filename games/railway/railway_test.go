package railway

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

// count counts the answers by plain search (linetest.Walk), up to limit: tracks from gate to gate through the
// cells. A row's count is checked at each of its cells (no more cells with track than the count, and enough
// cells left to reach it), a column's the same way. fixed: line or cross where a piece is fixed, open elsewhere.
// It shares no code with the solver.
func count(n int, cnt []int8, gates [2]int, fixed []int8, limit int) int {
	across := func(y, x int) int { return y*(n-1) + x }
	down := func(y, x int) int { return n*(n-1) + y*n + x }
	gate := make([]bool, n*n)
	var gp []int
	for _, k := range gates {
		p := outCells(n)[k]
		gate[p] = true
		gp = append(gp, p)
	}
	track := func(j int, on []bool) bool {
		y, x := j/n, j%n
		return gate[j] || x > 0 && on[across(y, x-1)] || x < n-1 && on[across(y, x)] ||
			y > 0 && on[down(y-1, x)] || y < n-1 && on[down(y, x)]
	}
	// tallies: per row and column, the cells with track among cells before i.
	tallies := func(i int, on []bool) []int {
		t := make([]int, 2*n)
		for j := 0; j < i; j++ {
			if track(j, on) {
				t[j/n]++
				t[n+j%n]++
			}
		}
		return t
	}
	check := func(i int, on []bool) bool {
		t := tallies(i+1, on)
		y, x := i/n, i%n
		row, col := t[y], t[n+x]
		return row <= int(cnt[y]) && row+n-1-x >= int(cnt[y]) && col <= int(cnt[n+x]) && col+n-1-y >= int(cnt[n+x])
	}
	key := func(i int, on []bool) string {
		t := tallies(i, on)
		b := make([]byte, 0, n+1)
		for x := 0; x < n; x++ {
			b = append(b, byte(t[n+x]))
		}
		return string(append(b, byte(t[i/n])))
	}
	return linetest.Walk(n, n, fixed, gp, limit, check, key)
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

func lineOf(sol, given []int8) []int {
	var out []int
	for e, m := range sol {
		if m == linegrid.Line && given[e] == linegrid.Open {
			out = append(out, e)
		}
	}
	return out
}

// TestEveryPuzzleHasOneAnswer: 200 puzzles a size and level: the plain search finds exactly one answer, the
// solver's; the level's tier is the lowest that solves it; some piece is given.
func TestEveryPuzzleHasOneAnswer(t *testing.T) {
	for _, n := range sizes {
		for _, lv := range levelNames {
			t.Run(fmt.Sprint(n, lv), func(t *testing.T) {
				t.Parallel()
				shown := 0
				for seed := uint64(1); seed <= 200; seed++ {
					g := newOf(t, fmt.Sprintf(`{"size":%d,"level":%q}`, n, lv), seed)
					c := count(n, g.Count, g.Gates, g.Given(), 2)
					if c != 1 || count(n, g.Count, g.Gates, g.Answer(), 1) != 1 {
						t.Fatalf("seed %d: %d answers", seed, c)
					}
					if tier := linegrid.TierOf(grids[n], g.rules, g.Given()); tier != numsquare.Levels[lv] {
						t.Fatalf("seed %d: tier %d", seed, tier)
					}
					k := 0
					for _, sh := range g.Shown {
						if sh != 0 {
							k++
						}
					}
					if k == 0 {
						t.Fatalf("seed %d: no piece given", seed)
					}
					shown += k
				}
				t.Logf("%d x %d %s: %.1f given cells a puzzle", n, n, lv, float64(shown)/200)
			})
		}
	}
}

// TestCountSeesAll: the plain search sees every answer of a small board. 6 by 6, gate A left of row 1. Gate B
// above column 2, counts row 1: 2, columns 1 and 2: 1: the one step across (and none with that step crossed).
// Gate B left of row 2, rows 1 and 2 at 2, columns 1 and 2 at 2: once round the 2 by 2 square. Then a block of
// whole rows (every other count 0): the track must pass every cell of the block, so the search must agree with
// a second plain count of the paths through all its cells: 3 rows to the right side of row 3 (some), 2 rows to
// the right side of row 2 (none: both ends have one colour of a chess board, and 12 cells need two).
func TestCountSeesAll(t *testing.T) {
	n := 6
	open := make([]int8, grids[n].Pieces())
	counts := func(rows, cols []int) []int8 {
		c := make([]int8, 2*n)
		for i, k := range rows {
			c[i] = int8(k)
		}
		for i, k := range cols {
			c[n+i] = int8(k)
		}
		return c
	}
	a := 3 * n // left of row 1
	if got := count(n, counts([]int{2}, []int{1, 1}), [2]int{a, 1}, open, 10); got != 1 {
		t.Fatalf("one step: %d answers", got)
	}
	fixed := slices.Clone(open)
	fixed[grids[n].Across(0, 0)] = linegrid.Cross
	if got := count(n, counts([]int{2}, []int{1, 1}), [2]int{a, 1}, fixed, 10); got != 0 {
		t.Fatalf("the step crossed: %d answers", got)
	}
	if got := count(n, counts([]int{2, 2}, []int{2, 2}), [2]int{a, 3*n + 1}, open, 10); got != 1 {
		t.Fatalf("round the square: %d answers", got)
	}
	for _, h := range []int{3, 2} {
		rows, cols := make([]int, h), make([]int, n)
		for i := range rows {
			rows[i] = n
		}
		for i := range cols {
			cols[i] = h
		}
		want := fullPaths(h, n, 0, h*n-1)
		if got := count(n, counts(rows, cols), [2]int{a, n + h - 1}, open, 1000); got != want || h == 3 && want < 2 {
			t.Fatalf("a block of %d rows: %d answers, %d paths", h, got, want)
		}
		t.Logf("a block of %d rows: %d answers", h, want)
	}
}

// fullPaths: the paths through every cell of an h by w block from cell a to cell b, by plain search.
func fullPaths(h, w, a, b int) int {
	used := make([]bool, h*w)
	var walk func(p, k int) int
	walk = func(p, k int) int {
		if p == b {
			return btoi(k == h*w)
		}
		sum := 0
		y, x := p/w, p%w
		for _, d := range [][2]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}} {
			if yy, xx := y+d[0], x+d[1]; yy >= 0 && yy < h && xx >= 0 && xx < w && !used[yy*w+xx] {
				used[yy*w+xx] = true
				sum += walk(yy*w+xx, k+1)
				used[yy*w+xx] = false
			}
		}
		return sum
	}
	used[a] = true
	return walk(a, 1)
}

// openWith: the first piece of the board that is not given and has mark m in the answer.
func openWith(g *state, m int8) int {
	for e, x := range g.Answer() {
		if x == m && g.Given()[e] == linegrid.Open {
			return e
		}
	}
	return -1
}

// TestGeneratorTime: a guard against a maker that hangs, no more: a puzzle of the largest size at each level in 5 s
// at most. Alone on this machine the slowest took 0.07 s (2026-12-12); a wall clock says little on a busy machine,
// so the bound is wide. TRIES_MEASURE=1 logs the tracks tried a puzzle.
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
		t.Logf("%d x %d %s: slowest of 30 puzzles %v, mean %v; tracks tried a puzzle: mean %.1f, most %d", n, n, lv,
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
			t.Logf("%d x %d %s: tracks tried a puzzle over 200: mean %.2f, most %d", n, n, lv, float64(tries)/200, most)
		}
	}
}

// TestPlayToTheEnd: the answer's track drawn by taps solves the puzzle, with one mistake on the way; crosses
// need not be set; a given piece can not be tapped; then a tap is refused, Undo still works.
func TestPlayToTheEnd(t *testing.T) {
	g := newOf(t, `{"size":7,"level":"medium"}`, 4)
	sol := g.Answer()
	x := openWith(g, linegrid.Cross)
	act(t, g, fmt.Sprintf(`{"tap":%d}`, x)) // track on a piece of no track: a mistake
	act(t, g, fmt.Sprintf(`{"tap":%d}`, x)) // a cross
	given := slices.IndexFunc(g.Given()[:grids[7].Pieces()-28], func(m int8) bool { return m != linegrid.Open })
	if given >= 0 {
		refuse(t, g, fmt.Sprintf(`{"tap":%d}`, given))
	}
	last := -1
	for _, e := range lineOf(sol, g.Given()) {
		if g.Solved() {
			t.Fatal("solved before the last piece")
		}
		act(t, g, fmt.Sprintf(`{"tap":%d}`, e))
		last = e
	}
	v := g.View().(view)
	if !v.Solved || v.Status != "Solved." || v.Mistakes != 1 || v.Record != "7medium" || !v.Loop || len(v.Bad) != 0 || len(v.Met) != 14 {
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
// that goes back over track takes those pieces away; given pieces stay.
func TestDrag(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"easy"}`, 3)
	gr := grids[6]
	var row []int
	// Three open pieces side by side in a row.
	for r := 0; r < 6 && len(row) < 3; r++ {
		row = row[:0]
		for c := 0; c+1 < 6 && len(row) < 3; c++ {
			if e := gr.Across(r, c); g.Given()[e] == linegrid.Open {
				row = append(row, e)
			} else {
				row = row[:0]
			}
		}
	}
	if len(row) != 3 {
		t.Fatal("no three open pieces in a row")
	}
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
	out := outPiece(gr, g.Gates[0])
	act(t, g, fmt.Sprintf(`{"erase":[%d]}`, out)) // a gate's piece is given: it stays
	if g.Marks[out] != linegrid.Line {
		t.Fatal("a drag took a gate away")
	}
	refuse(t, g, fmt.Sprintf(`{"tap":%d}`, out))
	// A given cross (beside a shown piece of track) stays under a drag: the helper refuses it, not only the page.
	shut := slices.Index(g.Given(), linegrid.Cross)
	if shut < 0 {
		t.Fatal("no given cross in this puzzle")
	}
	act(t, g, fmt.Sprintf(`{"draw":[%d]}`, shut))
	if g.Marks[shut] != linegrid.Cross {
		t.Fatal("a drag laid track over a given cross")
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
	for _, o := range []string{`{"size":9}`, `{"size":5}`, `{"level":"wild"}`, `{"size":"6"}`, `{"colour":1}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("new game %s was taken", o)
		}
	}
}

// TestViewRules: a row with too many cells of track, or too few left, is bad; one with its count is met; a
// branch and a track that joins the gates early are named.
func TestViewRules(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"easy"}`, 3)
	gr := grids[6]
	// Cross every open piece of row 1's cells: unless row 1 has track already at its count, it is bad.
	cross := 0
	for c := 0; c < 6; c++ {
		for d := 0; d < 4; d++ {
			if e := side(gr, c, d); g.Marks[e] == linegrid.Open {
				act(t, g, fmt.Sprintf(`{"tap":%d}`, e))
				act(t, g, fmt.Sprintf(`{"tap":%d}`, e))
				cross++
			}
		}
	}
	lines, opens := g.rules.points(g.Marks)
	has, _ := g.rules.tally(lines, opens, 0)
	v := g.View().(view)
	if has < int(g.Count[0]) != slices.Contains(v.Bad, 0) || has == int(g.Count[0]) != slices.Contains(v.Met, 0) {
		t.Fatalf("row 1, %d of %d cells: bad %v met %v", has, g.Count[0], v.Bad, v.Met)
	}
	for range 2 * cross {
		act(t, g, `{"undo":true}`)
	}
	// A branch: three pieces at a cell in the middle.
	p := 2*6 + 2
	k := 0
	for _, e := range gr.At[p] {
		if g.Marks[e] == linegrid.Open && k < 3 {
			act(t, g, fmt.Sprintf(`{"draw":[%d]}`, e))
			k++
		}
	}
	if v := g.View().(view); k == 3 && (!slices.Contains(v.Branch, p) || v.Status != "The track branches.") {
		t.Fatalf("branch: %v %q", v.Branch, v.Status)
	}
}

// TestCheckAndOff: a wrong mark is in off at once and in wrong after Check only; a right one in neither.
func TestCheckAndOff(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"easy"}`, 6)
	sol, given := g.Answer(), g.Given()
	x, l := -1, -1
	for e := range sol {
		if given[e] != linegrid.Open {
			continue
		}
		if sol[e] == linegrid.Cross && x < 0 {
			x = e
		}
		if sol[e] == linegrid.Line && l < 0 {
			l = e
		}
	}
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

var (
	fullSays  = regexp.MustCompile(`^(Row|Column) (\d+) (already has its (\d+) cells? with track|has the number 0)\. The track does not enter the cell in row (\d+), column (\d+)\. So this piece stays empty\.$`)
	needsSays = regexp.MustCompile(`^(Row|Column) (\d+) needs (\d+) cells? with track, and only (\d+) can still hold it\. So the track passes the cell in row (\d+), column (\d+)\. Only two ways are left there, so this piece is track\.$`)
	evenSays  = regexp.MustCompile(`^(Both gates lie on one side|The gates lie on the two sides) of the border between (rows|columns) (\d+) and (\d+)\. So the track crosses that border (an even|an odd) number of times\. This is the last open piece there, so it (is track|stays empty)\.$`)
)

// checkReason: the hint's sentence holds on the board before it: a shared sentence by linetest, the game's own
// here. A row's step names a row with its count and a cell in it whose piece this is, and the count fits; the
// crossing step names two rows next to each other, the piece is the last open one between them, and the parity
// of the track across and of the gates on one side fits.
func checkReason(t *testing.T, g *state, before []int8, e int, m int8, why string) {
	t.Helper()
	n := g.Size
	cnt := func(fixed []int8, limit int) int { return count(n, g.Count, g.Gates, fixed, limit) }
	known, err := linetest.New(grids[n]).Check(before, e, m, why, g.rules.Must, cnt)
	if known {
		if err != "" {
			t.Fatalf("piece %d mark %d: %q: %s", e, m, why, err)
		}
		return
	}
	lines, opens := g.rules.points(before)
	line := func(word, num string) int {
		k, _ := strconv.Atoi(num)
		if word == "Column" || word == "columns" {
			return n + k - 1
		}
		return k - 1
	}
	if s := fullSays.FindStringSubmatch(why); s != nil || needsSays.MatchString(why) {
		var l, r, c int
		if s != nil {
			l = line(s[1], s[2])
			r, _ = strconv.Atoi(s[5])
			c, _ = strconv.Atoi(s[6])
		} else {
			s = needsSays.FindStringSubmatch(why)
			l = line(s[1], s[2])
			r, _ = strconv.Atoi(s[5])
			c, _ = strconv.Atoi(s[6])
		}
		p := (r-1)*n + c - 1
		if l < 0 || l >= 2*n || p < 0 || p >= n*n || !slices.Contains(g.rules.cells(l), p) || !slices.Contains(grids[n].At[p], e) {
			t.Fatalf("piece %d: %q names no cell of its line beside it", e, why)
		}
		has, can := g.rules.tally(lines, opens, l)
		k := int(g.Count[l])
		if fullSays.MatchString(why) {
			if m != linegrid.Cross || has != k || lines[p] != 0 {
				t.Fatalf("piece %d: %q, but the line has %d of %d", e, why, has, k)
			}
			return
		}
		if m != linegrid.Line || can != k || lines[p] != 0 || opens[p] != 2 || s[3] != strconv.Itoa(k) || s[4] != strconv.Itoa(k) {
			t.Fatalf("piece %d: %q, but %d can of %d, the cell %d %d", e, why, can, k, lines[p], opens[p])
		}
		return
	}
	s := evenSays.FindStringSubmatch(why)
	if s == nil {
		t.Fatalf("piece %d: a reason of no kind: %q", e, why)
	}
	s = []string{s[0], s[2], s[3], s[4], s[5], s[1], s[6]} // rows or columns, the two, even or odd, the gates, the mark
	a, _ := strconv.Atoi(s[2])
	b, _ := strconv.Atoi(s[3])
	if b != a+1 || a < 1 || b > n {
		t.Fatalf("piece %d: %q names no two lines side by side", e, why)
	}
	bd := a - 1
	if s[1] == "columns" {
		bd += n - 1
	}
	across, gates := g.rules.border(bd)
	if !slices.Contains(across, e) {
		t.Fatalf("piece %d: %q, but it does not cross there", e, why)
	}
	on := 0
	for _, f := range across {
		if f != e && before[f] == linegrid.Open {
			t.Fatalf("piece %d: %q, but piece %d is open too", e, why, f)
		}
		if before[f] == linegrid.Line {
			on++
		}
	}
	if (gates%2 == 1) != (s[4] == "an odd") || (gates == 1) != (s[5] == "The gates lie on the two sides") ||
		(m == linegrid.Line) != (s[6] == "is track") || (on+gates+btoi(m == linegrid.Line))%2 != 0 {
		t.Fatalf("piece %d: %q, but %d across, %d gates", e, why, on, gates)
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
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

// TestStrongIsFair: 200 Strong puzzles of every size need at most MaxIfs what-ifs, each with its rule broken
// within MaxDepth more marks, and each gives the answer's mark.
func TestStrongIsFair(t *testing.T) {
	for _, n := range sizes {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			most, deepest := 0, 0
			for seed := uint64(1); seed <= 200; seed++ {
				g := newOf(t, fmt.Sprintf(`{"size":%d,"level":"hard"}`, n), 5000+seed)
				_, steps, _, ok := linegrid.Solve(grids[n], g.rules, g.Given(), 3)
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

// TestGentleIsSingleSteps: a Gentle puzzle needs no step of tier 2 or 3: each step looks at one cell or one row
// or column.
func TestGentleIsSingleSteps(t *testing.T) {
	for seed := uint64(1); seed <= 50; seed++ {
		g := newOf(t, `{"size":6,"level":"easy"}`, 7000+seed)
		_, steps, tier, ok := linegrid.Solve(grids[6], g.rules, g.Given(), 1)
		if !ok || tier != 1 {
			t.Fatalf("seed %d: tier %d", seed, tier)
		}
		for _, st := range steps {
			if st.Tier != 1 || st.Why == whyEven || st.Why == linegrid.WhyLoop {
				t.Fatalf("seed %d: step %+v", seed, st)
			}
		}
	}
}

// TestLevelOnLoad: a puzzle saved under another level is refused (the level check on load).
func TestLevelOnLoad(t *testing.T) {
	for _, c := range [][2]string{{"easy", "hard"}, {"hard", "easy"}, {"medium", "easy"}} {
		g := newOf(t, fmt.Sprintf(`{"size":6,"level":%q}`, c[0]), 7)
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
	if slices.Equal(a.Count, c.Count) && a.Gates == c.Gates {
		t.Fatal("the next day gives the same puzzle")
	}
}

// TestSaveLoad: a game in play loads back the same; the hint mark is not kept.
func TestSaveLoad(t *testing.T) {
	g := newOf(t, `{"size":8,"level":"hard"}`, 5)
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
	g := newOf(t, `{"size":7,"level":"medium"}`, 7)
	act(t, g, `{"hint":true}`)
	b, _ := g.Save()
	pieces := grids[7].Pieces()
	lines, _ := g.rules.points(g.Answer())
	empty := slices.Index(lines, 0)
	cases := map[string]func(m map[string]any){
		"size":          func(m map[string]any) { m["size"] = 6 },
		"size 9":        func(m map[string]any) { m["size"] = 9 },
		"big size":      func(m map[string]any) { m["size"] = 1e9 },
		"level":         func(m map[string]any) { m["level"] = "wild" },
		"other level":   func(m map[string]any) { m["level"] = "hard" },
		"day":           func(m map[string]any) { m["day"] = "yesterday" },
		"count short":   func(m map[string]any) { m["count"] = []int{1} },
		"count over":    func(m map[string]any) { m["count"].([]any)[0] = 8 },
		"count under":   func(m map[string]any) { m["count"].([]any)[0] = -1 },
		"count changed": func(m map[string]any) { c := m["count"].([]any); c[0] = float64((int(c[0].(float64)) + 1) % 8) },
		"gate off":      func(m map[string]any) { m["gates"] = []int{0, 28} },
		"gate under":    func(m map[string]any) { m["gates"] = []int{-1, 3} },
		"gates one":     func(m map[string]any) { m["gates"] = []int{0} },
		"gates shared":  func(m map[string]any) { m["gates"] = []int{0, 21} }, // top of column 1 and left of row 1: one cell
		"gate moved": func(m map[string]any) {
			m["gates"].([]any)[0] = float64((int(m["gates"].([]any)[0].(float64)) + 14) % 28)
		},
		"shown short": func(m map[string]any) { m["shown"] = []int{1} },
		"shown over":  func(m map[string]any) { m["shown"].([]any)[0] = 7 },
		"shown under": func(m map[string]any) { m["shown"].([]any)[0] = -1 },
		"shown wrong": func(m map[string]any) { m["shown"].([]any)[empty] = 2 }, // track in a cell the answer leaves empty
		"marks":       func(m map[string]any) { m["marks"] = []int{} },
		"marks long":  func(m map[string]any) { m["marks"] = make([]int, pieces+1) },
		"mark over":   func(m map[string]any) { m["marks"].([]any)[1] = 3 },
		"mark float":  func(m map[string]any) { m["marks"].([]any)[1] = 0.5 },
		"gate mark":   func(m map[string]any) { m["marks"].([]any)[pieces-1] = 0 },
		"undo piece":  func(m map[string]any) { m["undo"] = []map[string]int{{"e": pieces, "was": 0}} },
		"undo gate":   func(m map[string]any) { m["undo"] = []map[string]int{{"e": pieces - 1, "was": 0}} },
		"undo long":   func(m map[string]any) { m["undo"] = make([]map[string]int, numsquare.MaxUndo+1) },
		"mistakes":    func(m map[string]any) { m["mistakes"] = -3 },
		"many hints":  func(m map[string]any) { m["hints"] = numsquare.MaxCount + 1 },
		"strange":     func(m map[string]any) { m["colour"] = 1 },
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
		}
		// The gate check refuses by itself, before the costly check that solves the puzzle again.
		if name == "gates shared" && err != nil && err.Error() != "the gates share a cell" {
			t.Errorf("%s: refused by %q, not first by the gate check", name, err)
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

// TestUndoBound: the undo list stops at MaxUndo; the own save still loads.
func TestUndoBound(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"easy"}`, 3)
	e := slices.Index(g.Given(), linegrid.Open)
	for k := 0; k < numsquare.MaxUndo+5; k++ {
		act(t, g, fmt.Sprintf(`{"tap":%d}`, e))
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
		_, rnd := numsquare.Today("railway", 8, "hard")
		var want *puzzle
		makes := 0
		for makes < todayMakes && want == nil {
			want, _ = Generate(rnd, 8, "hard")
			makes++
		}
		g, err := newGame(json.RawMessage(`{"size":8,"level":"hard","today":true}`), kit.Rand(1, 11))
		if want == nil {
			if err != errNoPuzzle {
				t.Fatalf("day %d: %v after %d makes that gave up", d, err, makes)
			}
			continue
		}
		if err != nil {
			t.Fatalf("day %d: %v, but make %d gives a puzzle", d, err, makes)
		}
		h := newOf(t, `{"size":8,"level":"hard","today":true}`, 99)
		if a := g.(*state); !(slices.Equal(a.Count, want.count) && a.Gates == want.gates && slices.Equal(a.Shown, want.shown)) || !(slices.Equal(h.Count, want.count) && h.Gates == want.gates && slices.Equal(h.Shown, want.shown)) {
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

// LOOPS_MEASURE=1: the most walks track made for one track over 100,000 tracks of each size (the bound maxWalks
// stays far above it; the numbers are in the report).
func TestWalksMeasure(t *testing.T) {
	if os.Getenv("LOOPS_MEASURE") == "" {
		t.Skip("set LOOPS_MEASURE=1")
	}
	for _, n := range sizes {
		rnd, most, sum := kit.Rand(uint64(n), 17), 0, 0
		for range 100_000 {
			m, _, k := walk(rnd, n, 2*n*n/5, 2*n*n/3)
			if m == nil {
				t.Fatalf("%d: no track", n)
			}
			most, sum = max(most, k), sum+k
		}
		t.Logf("%d x %d: 100,000 tracks, at most %d walks a track, mean %.3f", n, n, most, float64(sum)/100_000)
	}
}

// TestTrackEnds: a track longer than the board can never be walked; walk gives nil after maxWalks walks, so the
// maker takes its next try instead of hanging (review AF, L5). The real lengths give a track.
func TestTrackEnds(t *testing.T) {
	rnd := kit.Rand(3, 4)
	if m, _ := track(rnd, 6); m == nil {
		t.Fatal("no track on 6 x 6")
	}
	done := make(chan int, 1)
	go func() {
		m, _, k := walk(rnd, 6, 37, 37)
		if m != nil {
			k = -1
		}
		done <- k
	}()
	select {
	case k := <-done:
		if k != maxWalks {
			t.Fatalf("a track of 37 cells on 6 x 6: %d walks, want nil after %d", k, maxWalks)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("track hangs on a track that can never be walked")
	}
}
