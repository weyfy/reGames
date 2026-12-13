package skyline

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

// sees counts, the plain way, the towers seen along the cells from the first.
func sees(board []int8, cells []int) int {
	top, k := int8(0), 0
	for _, i := range cells {
		if board[i] > top {
			top, k = board[i], k+1
		}
	}
	return k
}

// lineOf: the cells seen from edge e, from the edge inward (the tests' own walk).
func lineOf(n, e int) []int {
	var out []int
	k := e % n
	for d := 0; d < n; d++ {
		r, c := d, k // the top
		switch e / n {
		case 1:
			r = n - 1 - d
		case 2:
			r, c = k, d
		case 3:
			r, c = k, n-1-d
		}
		out = append(out, r*n+c)
	}
	return out
}

// edgeMet: edge e has no number, or the full line meets it.
func edgeMet(n int, edges []int, board []int8, e int) bool {
	return edges[e] == 0 || sees(board, lineOf(n, e)) == edges[e]
}

// count counts the answers by plain search (numsquare.Search): a row's edges are checked when the search fills
// its last cell, a column's in the last row, and every edge on the full board; it shares no code with the solver
// or the clues.
func count(n int, edges []int, board []int8, limit int) (int, []int8) {
	prune := func(b []int8, i int) bool {
		r, c := i/n, i%n
		if c == n-1 && (!edgeMet(n, edges, b, 2*n+r) || !edgeMet(n, edges, b, 3*n+r)) {
			return false
		}
		return r < n-1 || (edgeMet(n, edges, b, c) && edgeMet(n, edges, b, n+c))
	}
	holds := func(b []int8) bool {
		for e := range edges {
			if !edgeMet(n, edges, b, e) {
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

// TestEveryPuzzleHasOneAnswer: 200 puzzles a size and level: the plain search finds exactly one answer, the
// solver's; the level's tier is the lowest that solves it; the edge numbers are the answer's.
func TestEveryPuzzleHasOneAnswer(t *testing.T) {
	for _, n := range sizes {
		for _, lv := range levelNames {
			t.Run(fmt.Sprint(n, lv), func(t *testing.T) {
				t.Parallel()
				for seed := uint64(1); seed <= 200; seed++ {
					g := newOf(t, fmt.Sprintf(`{"size":%d,"level":%q}`, n, lv), seed)
					c, first := count(n, g.Edges, g.Givens, 2)
					if c != 1 || !slices.Equal(first, g.Answer()) {
						t.Fatalf("seed %d: %d answers", seed, c)
					}
					if tier := numsquare.Tier(n, &clues{n: n, edges: g.Edges}, g.Givens); tier != numsquare.Levels[lv] {
						t.Fatalf("seed %d: tier %d", seed, tier)
					}
					shown := 0
					for e, k := range g.Edges {
						if k != 0 {
							shown++
							if !edgeMet(n, g.Edges, g.Answer(), e) {
								t.Fatalf("seed %d: edge %d is not the answer's", seed, e)
							}
						}
					}
					if shown == 0 {
						t.Fatalf("seed %d: no edge number", seed)
					}
				}
			})
		}
	}
}

// TestCountFindsTwo: the plain search sees a second answer, and the edge numbers cut it.
func TestCountFindsTwo(t *testing.T) {
	sq := []int8{1, 2, 3, 4, 3, 4, 1, 2, 2, 1, 4, 3, 4, 3, 2, 1}
	open := slices.Clone(sq)
	open[0], open[1], open[8], open[9] = 0, 0, 0, 0 // rows 0 and 2 may swap 1 2 and 2 1
	edges := make([]int, 16)
	if c, _ := count(4, edges, open, 5); c != 2 {
		t.Fatalf("no edge numbers: %d answers, want 2", c)
	}
	if numsquare.Solves(4, &clues{n: 4, edges: edges}, open, 3) {
		t.Fatal("the solver filled a puzzle with two answers")
	}
	edges[8] = 4 // the left of row 0 sees four: 1 2 3 4
	if c, first := count(4, edges, open, 5); c != 1 || !slices.Equal(first, sq) {
		t.Fatalf("with the edge: %d answers", c)
	}
	if !numsquare.Solves(4, &clues{n: 4, edges: edges}, open, 3) {
		t.Fatal("the solver does not fill it")
	}
	edges[8] = 2 // 1 2 3 4 sees four, 2 1 3 4 three: no order sees two
	if c, _ := count(4, edges, open, 5); c != 0 {
		t.Fatalf("an edge no order meets: %d answers", c)
	}
	if lineOf(4, 13)[0] != 7 || lineOf(4, 5)[0] != 13 || sees(sq, lineOf(4, 0)) != 3 {
		t.Fatal("the tests' own lines")
	}
}

// TestGeneratorTime: a guard against a maker that hangs, no more: a puzzle of the largest size at each level in 5 s
// at most. Alone on this machine the slowest took 0.25 s (2026-12-12); a wall clock says little on a busy machine,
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

// TestViewEdges: a full line that does not meet its edge number names it, with the sentence; the right line
// names none.
func TestViewEdges(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"hard"}`, 3)
	n := g.Size
	sol := g.Answer()
	// An edge of 2 or more whose line's first cell and tallest tower are not given.
	e, a, b := -1, 0, 0
	for k, want := range g.Edges {
		cells := lineOf(n, k)
		top := cells[slices.IndexFunc(cells, func(i int) bool { return sol[i] == int8(n) })]
		if want > 1 && g.Givens[top] == 0 && g.Givens[cells[0]] == 0 {
			e, a, b = k, top, cells[0]
			break
		}
	}
	if e < 0 {
		t.Fatal("no edge to break")
	}
	for _, i := range lineOf(n, e) {
		if g.Givens[i] == 0 {
			act(t, g, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, i, sol[i]))
		}
	}
	if v := g.View().(view); len(v.Bad) != 0 {
		t.Fatalf("the answer's line breaks %v", v.Bad)
	}
	// Swap the tallest with the first: from the edge one tower shows, not the edge's number.
	act(t, g, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, a, sol[b]))
	act(t, g, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, b, sol[a]))
	v := g.View().(view)
	if !slices.Contains(v.Bad, e) {
		t.Fatalf("edge %d (%d) not named: %v", e, g.Edges[e], v.Bad)
	}
	if !strings.Contains(v.Status, "repeats") && v.Status != "An edge number is not met." {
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

// fitsHere: with the board's numbers, the row and the column of cell i each have an order with w in i that
// meets their edge numbers, the line's other empty cells taking the numbers the line still lacks. The plain form
// of a single step: what a person sees from the board and the two lines.
func fitsHere(n int, edges []int, board []int8, i int, w int8) bool {
	r, c := i/n, i%n
	return lineFits(n, edges, board, i, w, 2*n+r) && lineFits(n, edges, board, i, w, c)
}

// lineFits: the line from edge e (with its far edge) has such an order.
func lineFits(n int, edges []int, board []int8, i int, w int8, e int) bool {
	cells := lineOf(n, e)
	b := slices.Clone(board)
	b[i] = w
	var rec func(x int) bool
	rec = func(x int) bool {
		if x == n {
			return edgeMet(n, edges, b, e) && edgeMet(n, edges, b, e+n)
		}
		at := cells[x]
		if b[at] != 0 {
			return rec(x + 1)
		}
		for v := int8(1); int(v) <= n; v++ {
			if slices.ContainsFunc(cells, func(j int) bool { return b[j] == v }) {
				continue
			}
			b[at] = v
			if rec(x + 1) {
				return true
			}
			b[at] = 0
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
					checkReason(t, n, g.Edges, before, i, val, v.Why)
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
				k, sol := count(n, g.Edges, g.Givens, 2)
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

func cluesOf(g *state) numsquare.Clues { return &clues{n: g.Size, edges: g.Edges} }

// regions: each line with an edge number, as the plain notes check sees it.
func regions(n int, edges []int) []numtest.Region {
	var out []numtest.Region
	for e := range 4 * n {
		if e%(2*n) >= n || edges[e] == 0 && edges[e+n] == 0 {
			continue
		}
		near, far, cells := edges[e], edges[e+n], lineOf(n, e)
		out = append(out, numtest.Region{Cells: cells, Meets: func(vals []int8) bool {
			b := make([]int8, n*n)
			for x, i := range cells {
				b[i] = vals[x]
			}
			return (near == 0 || sees(b, cells) == near) && (far == 0 || sees(b, lineOf(n, e+n)) == far)
		}})
	}
	return out
}

// orderSeen: for k towers seen from the start, the numbers each place takes in some order of 1 to n.
func orderSeen(n, k int) []uint16 {
	got := make([]uint16, n)
	vals := make([]int8, n)
	cells := make([]int, n)
	for x := range cells {
		cells[x] = x
	}
	var walk func(d int, used uint16)
	walk = func(d int, used uint16) {
		if d == n {
			if sees(vals, cells) == k {
				for x, v := range vals {
					got[x] |= 1 << v
				}
			}
			return
		}
		for v := int8(1); int(v) <= n; v++ {
			if used&(1<<v) == 0 {
				vals[d] = v
				walk(d+1, used|1<<v)
			}
		}
	}
	walk(0, 0)
	return got
}

// TestEdgeRules: the plain sight rules on an empty board with one edge number k: a 1 leaves only the tallest
// in the first cell; the cell d in from the edge stands at most n-k+1+d high; and no rule takes away a number
// that some order seeing k towers puts there.
func TestEdgeRules(t *testing.T) {
	for _, n := range sizes {
		for k := 1; k <= n; k++ {
			can := orderSeen(n, k)
			for e := range 4 * n {
				edges := make([]int, 4*n)
				edges[e] = k
				m := numsquare.Direct(n, &clues{n: n, edges: edges}, make([]int8, n*n))
				for d, i := range lineOf(n, e) {
					want := numsquare.Full(n) & (uint16(1)<<(min(n, n-k+1+d)+1) - 2)
					if k == 1 && d == 0 {
						want = 1 << n
					}
					if m[i] != want || can[d]&^m[i] != 0 {
						t.Fatalf("size %d, edge %d sees %d: cell %d in may hold %b, want %b (orders use %b)", n, e, k, d, m[i], want, can[d])
					}
				}
			}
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
	if fmt.Sprint(a.Edges, a.Givens) == fmt.Sprint(c.Edges, c.Givens) {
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
		"size":          func(m map[string]any) { m["size"] = 6 },
		"big size":      func(m map[string]any) { m["size"] = 1e9 },
		"level":         func(m map[string]any) { m["level"] = "wild" },
		"other level":   func(m map[string]any) { m["level"] = "easy" },
		"day":           func(m map[string]any) { m["day"] = "yesterday" },
		"givens":        func(m map[string]any) { m["givens"] = []int{1} },
		"given value":   func(m map[string]any) { m["givens"].([]any)[0] = 9 },
		"cells":         func(m map[string]any) { m["cells"] = []int{} },
		"cell value":    func(m map[string]any) { m["cells"].([]any)[1] = 6 },
		"cell negative": func(m map[string]any) { m["cells"].([]any)[1] = -1 },
		"notes":         func(m map[string]any) { m["notes"].([]any)[1] = 1 << 9 },
		"note zero bit": func(m map[string]any) { m["notes"].([]any)[1] = 1 },
		"no edges":      func(m map[string]any) { m["edges"] = []any{} },
		"edges short":   func(m map[string]any) { m["edges"] = m["edges"].([]any)[1:] },
		"edge over":     func(m map[string]any) { m["edges"].([]any)[0] = 6 },
		"edge under":    func(m map[string]any) { m["edges"].([]any)[0] = -1 },
		"edge float":    func(m map[string]any) { m["edges"].([]any)[0] = 2.5 },
		"edges cleared": func(m map[string]any) { m["edges"] = make([]int, 20) },
		"undo":          func(m map[string]any) { m["undo"] = []map[string]int{{"i": 99, "val": 0, "note": 0}} },
		"undo value":    func(m map[string]any) { m["undo"] = []map[string]int{{"i": 1, "val": 9, "note": 0}} },
		"undo long":     func(m map[string]any) { m["undo"] = make([]map[string]int, numsquare.MaxUndo+1) },
		"mistakes":      func(m map[string]any) { m["mistakes"] = -3 },
		"hints":         func(m map[string]any) { m["hints"] = 1e12 },
		"extra":         func(m map[string]any) { m["sol"] = []int{1} },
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
	// Any one edge number changed: refused, or still a puzzle of its level with one answer that then solves.
	for e := 0; e < 20; e++ {
		for k := 0; k <= 5; k++ {
			var c map[string]any
			json.Unmarshal(b, &c)
			c["edges"].([]any)[e] = k
			bad, _ := json.Marshal(c)
			if h, err := load(bad); err == nil && h.(*state).Answer() == nil {
				t.Errorf("edge %d = %d: loaded without an answer", e, k)
			}
		}
	}
	for _, s := range []string{``, `null`, `[]`, `{"size":5`, strings.Repeat(`[`, 3000), `{"size":5,"edges":[` + strings.Repeat(`1,`, 200000) + `1]}`} {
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
