package plusminus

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

// The tests' own view of a board, sharing no code with the solver. A cell's sign: 0 not placed yet, 1 plus,
// 2 minus, 3 none.

// signsOf: the sign of every cell under the marks (open pieces give 0).
func signsOf(w, h int, pieces [][2]int, marks []int8) []int {
	out := make([]int, w*h)
	for p, pc := range pieces {
		switch marks[p] {
		case pm:
			out[pc[0]], out[pc[1]] = 1, 2
		case mp:
			out[pc[0]], out[pc[1]] = 2, 1
		case empty:
			out[pc[0]], out[pc[1]] = 3, 3
		}
	}
	return out
}

// beside: the cells at the sides of cell i.
func beside(w, h, i int) []int {
	var out []int
	r, c := i/w, i%w
	if r > 0 {
		out = append(out, i-w)
	}
	if r < h-1 {
		out = append(out, i+w)
	}
	if c > 0 {
		out = append(out, i-1)
	}
	if c < w-1 {
		out = append(out, i+1)
	}
	return out
}

// lineCells: the cells of line l (rows first, then columns).
func lineCells(w, h, l int) []int {
	var out []int
	for i := range w * h {
		if l < h && i/w == l || l >= h && i%w == l-h {
			out = append(out, i)
		}
	}
	return out
}

// linesOf: the lines piece pc has a cell in.
func linesOf(w, h int, pc [2]int) []int {
	ls := []int{pc[0] / w, h + pc[0]%w}
	for _, l := range []int{pc[1] / w, h + pc[1]%w} {
		if !slices.Contains(ls, l) {
			ls = append(ls, l)
		}
	}
	return ls
}

// count counts the answers by plain search, piece by piece in order, each plus first, minus first or empty: no
// two equal signs side by side, and a line never has more signs than its number nor too few pieces left for
// them (each gives it at most one of each sign). fixed: a way per piece, or open. It shares no code with the
// solver.
func count(w, h int, pieces [][2]int, counts, fixed []int8, limit int) (int, []int8) {
	n := len(pieces)
	cell := make([]int, w*h)
	owner := make([]int, w*h)
	left := make([]int, w+h)
	for p, pc := range pieces {
		owner[pc[0]], owner[pc[1]] = p, p
		for _, l := range linesOf(w, h, pc) {
			left[l]++
		}
	}
	have := make([][3]int, w+h)
	way := make([]int8, n)
	found := 0
	var first []int8
	var rec func(x int)
	rec = func(x int) {
		if found >= limit {
			return
		}
		if x == n {
			if found == 0 {
				first = slices.Clone(way)
			}
			found++
			return
		}
		pc := pieces[x]
		ls := linesOf(w, h, pc)
		for _, m := range []int8{pm, mp, empty} {
			if fixed[x] != open && fixed[x] != m {
				continue
			}
			s := [2]int{3, 3}
			if m == pm {
				s = [2]int{1, 2}
			} else if m == mp {
				s = [2]int{2, 1}
			}
			cell[pc[0]], cell[pc[1]] = s[0], s[1]
			ok := true
			for k, i := range pc {
				if s[k] == 3 {
					continue
				}
				for _, j := range beside(w, h, i) {
					if owner[j] != x && cell[j] == s[k] {
						ok = false
					}
				}
				have[i/w][s[k]]++
				have[h+i%w][s[k]]++
			}
			for _, l := range ls {
				left[l]--
			}
			for _, l := range ls {
				for g := range 2 {
					if k := int(counts[2*l+g]); k >= 0 && (have[l][g+1] > k || have[l][g+1]+left[l] < k) {
						ok = false
					}
				}
			}
			if ok {
				way[x] = m
				rec(x + 1)
			}
			for k, i := range pc {
				if s[k] != 3 {
					have[i/w][s[k]]--
					have[h+i%w][s[k]]--
				}
			}
			for _, l := range ls {
				left[l]++
			}
			cell[pc[0]], cell[pc[1]] = 0, 0
		}
	}
	rec(0)
	return found, first
}

// same: two answers alike, an open piece counted as empty.
func same(a, b []int8) bool {
	for p := range a {
		x, y := a[p], b[p]
		if x == open {
			x = empty
		}
		if y == open {
			y = empty
		}
		if x != y {
			return false
		}
	}
	return len(a) == len(b)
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

func mark(t *testing.T, g *state, p int, m int8) {
	t.Helper()
	act(t, g, fmt.Sprintf(`{"mark":{"P":%d,"M":%d}}`, p, m))
}

func boardOf(g *state) *board {
	w, h := dims(g.Size)
	return newBoard(w, h, g.Pieces, g.Counts)
}

// TestEveryPuzzleHasOneAnswer: 200 puzzles a size and level: the plain search finds exactly one answer, the
// solver's; the level's tier is the lowest that solves it; Gentle shows every number, the others leave some out.
func TestEveryPuzzleHasOneAnswer(t *testing.T) {
	for _, n := range sizes {
		for _, lv := range levelNames {
			t.Run(fmt.Sprint(n, lv), func(t *testing.T) {
				t.Parallel()
				w, h := dims(n)
				hiddenMost := 0
				for seed := uint64(1); seed <= 200; seed++ {
					g := newOf(t, fmt.Sprintf(`{"size":%d,"level":%q}`, n, lv), seed)
					c, first := count(w, h, g.Pieces, g.Counts, make([]int8, len(g.Pieces)), 2)
					if c != 1 || !same(first, g.Answer()) {
						t.Fatalf("seed %d: %d answers", seed, c)
					}
					if tier := tierOf(boardOf(g)); tier != numsquare.Levels[lv] {
						t.Fatalf("seed %d: tier %d", seed, tier)
					}
					left := 0
					for _, k := range g.Counts {
						if k == hidden {
							left++
						}
					}
					if (lv == "easy") != (left == 0) {
						t.Fatalf("seed %d: %d numbers left out", seed, left)
					}
					hiddenMost = max(hiddenMost, left)
				}
				t.Logf("%d by %d %s: at most %d of %d numbers left out", w, h, lv, hiddenMost, 2*(w+h))
			})
		}
	}
}

// TestCountFindsTwo: the plain search sees every answer of a small board, and the rules cut the false ones.
func TestCountFindsTwo(t *testing.T) {
	o := hidden
	two := [][2]int{{0, 1}, {2, 3}}
	// 2 by 2, two pieces across, no numbers: 9 ways, less the two with equal signs one above the other.
	if c, _ := count(2, 2, two, []int8{o, o, o, o, o, o, o, o}, make([]int8, 2), 99); c != 7 {
		t.Fatalf("no numbers: %d answers, want 7", c)
	}
	// One plus and one minus in every line: both magnets, turned against each other; two answers.
	ones := []int8{1, 1, 1, 1, 1, 1, 1, 1}
	if c, _ := count(2, 2, two, ones, make([]int8, 2), 99); c != 2 {
		t.Fatalf("ones: %d answers, want 2", c)
	}
	if _, _, _, ok := solve(newBoard(2, 2, two, ones), 3); ok {
		t.Fatal("the solver finished a board with two answers")
	}
	if c, first := count(2, 2, two, ones, []int8{pm, open}, 99); c != 1 || !slices.Equal(first, []int8{pm, mp}) {
		t.Fatalf("with the first piece set: %d answers %v", c, first)
	}
	// Two pluses in the first row of a 2 by 2: no answer.
	if c, _ := count(2, 2, two, []int8{2, o, o, o, o, o, o, o}, make([]int8, 2), 99); c != 0 {
		t.Fatalf("two pluses in a row of two: %d answers", c)
	}
	// Two pieces upright: one plus in each column and a plus in the first row: the pluses would touch.
	up := [][2]int{{0, 2}, {1, 3}}
	if c, _ := count(2, 2, up, []int8{2, o, o, o, 1, o, 1, o}, make([]int8, 2), 99); c != 0 {
		t.Fatalf("pluses side by side: %d answers", c)
	}
}

// TestGeneratorTime: a guard against a maker that hangs, no more: a puzzle of the largest size at each level in 5 s
// at most. Alone on this machine the slowest took 0.31 s (2026-12-12); a wall clock says little on a busy machine,
// so the bound is wide.
func TestGeneratorTime(t *testing.T) {
	n := sizes[len(sizes)-1]
	w, h := dims(n)
	for _, lv := range levelNames {
		var worst time.Duration
		for seed := uint64(1); seed <= 30; seed++ {
			t0 := time.Now()
			if _, err := Generate(kit.Rand(seed, 9), n, lv); err != nil {
				t.Fatal(err)
			}
			worst = max(worst, time.Since(t0))
		}
		t.Logf("%d by %d %s: slowest of 30 puzzles %v", w, h, lv, worst)
		if worst > 5*time.Second {
			t.Fatalf("a puzzle took %v", worst)
		}
	}
}

// TestPlayToTheEnd: the answer's magnets solve the puzzle, with one mistake on the way; empty pieces need no
// cross; then a mark is refused, Undo still works.
func TestPlayToTheEnd(t *testing.T) {
	g := newOf(t, `{"size":8,"level":"medium"}`, 4)
	sol := g.Answer()
	e := slices.Index(sol, empty)
	mark(t, g, e, pm) // a magnet where the answer has none: a mistake
	mark(t, g, e, empty)
	last := -1
	for p, m := range sol {
		if m == empty {
			continue
		}
		if g.Solved() {
			t.Fatal("solved before the last magnet")
		}
		mark(t, g, p, m)
		last = p
	}
	v := g.View().(view)
	if !v.Solved || v.Status != "Solved." || v.Mistakes != 1 || v.Record != "8medium" || v.Left != 0 ||
		len(v.Broken) != 0 || len(v.Clash) != 0 {
		t.Fatalf("view at the end: %+v", v)
	}
	known := 0
	for _, k := range g.Counts {
		if k >= 0 {
			known++
		}
	}
	if len(v.Met) != known {
		t.Fatalf("at the end %d of %d numbers met", len(v.Met), known)
	}
	refuse(t, g, fmt.Sprintf(`{"mark":{"P":%d,"M":0}}`, last))
	refuse(t, g, `{"hint":true}`)
	act(t, g, `{"undo":true}`)
	if g.Solved() {
		t.Fatal("undo of the last magnet: still solved")
	}
}

// TestIllegal: a mark out of range, the same mark again, an unknown action, bad options.
func TestIllegal(t *testing.T) {
	g := newOf(t, `{}`, 2)
	refuse(t, g, `{"undo":true}`)
	refuse(t, g, `{"mark":{"P":0,"M":4}}`)
	refuse(t, g, `{"mark":{"P":0,"M":-1}}`)
	refuse(t, g, `{"mark":{"P":15,"M":1}}`)
	refuse(t, g, `{"mark":{"P":-1,"M":1}}`)
	refuse(t, g, `{"mark":{"P":0,"M":0}}`)
	refuse(t, g, `{"set":{"P":0,"N":1}}`)
	refuse(t, g, `{"jump":1}`)
	for _, o := range []string{`{"size":10}`, `{"size":7}`, `{"size":5}`, `{"level":"wild"}`, `{"size":"6"}`, `{"colour":1}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("new game %s was taken", o)
		}
	}
}

// TestViewRules on a 2 by 2 of two pieces across: a line with its signs is met; equal signs side by side mark
// both pieces and make a column's number broken; a cross that leaves a line no room breaks its number too.
func TestViewRules(t *testing.T) {
	two := [][2]int{{0, 1}, {2, 3}}
	ones := []int8{1, 1, 1, 1, 1, 1, 1, 1}
	g := &state{Size: 2, Level: "easy", Pieces: two, Counts: ones, Marks: make([]int8, 2), Undo: []undo{},
		b: newBoard(2, 2, two, ones), sol: []int8{pm, mp}}
	v := g.View().(view)
	if v.Left != 8 || v.Status != "8 numbers still to meet." {
		t.Fatalf("at the start: %d left, %q", v.Left, v.Status)
	}
	mark(t, g, 0, pm)
	v = g.View().(view)
	// Row 1 has its plus and its minus; column 1 its plus (line 2, sign 0), column 2 its minus (line 3, sign 1).
	if !slices.Equal(v.Met, []int{0, 1, 4, 7}) || len(v.Broken) != 0 || v.Left != 4 {
		t.Fatalf("one magnet: met %v broken %v", v.Met, v.Broken)
	}
	mark(t, g, 1, pm)
	v = g.View().(view)
	if !slices.Equal(v.Clash, []int{0, 1}) || !slices.Contains(v.Broken, 4) || v.Status != "Two equal signs touch." {
		t.Fatalf("pluses one above the other: clash %v broken %v %q", v.Clash, v.Broken, v.Status)
	}
	mark(t, g, 1, empty)
	v = g.View().(view)
	if len(v.Clash) != 0 || !slices.Contains(v.Broken, 2) || !slices.Contains(v.Broken, 3) {
		t.Fatalf("a cross where row 2 needs its signs: broken %v %q", v.Broken, v.Status)
	}
	mark(t, g, 1, mp)
	if v = g.View().(view); !v.Solved || len(v.Met) != 8 {
		t.Fatalf("the answer: %+v", v)
	}
}

// TestCheckAndOff: a wrong mark is in off at once and in wrong after Check only; a right one in neither.
func TestCheckAndOff(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"easy"}`, 6)
	sol := g.Answer()
	e := slices.Index(sol, empty)
	r := slices.IndexFunc(sol, func(m int8) bool { return m != empty })
	mark(t, g, e, mp)
	mark(t, g, r, sol[r])
	v := g.View().(view)
	if !slices.Equal(v.Off, []int{e}) || len(v.Wrong) != 0 {
		t.Fatalf("before Check: off %v wrong %v", v.Off, v.Wrong)
	}
	act(t, g, `{"check":true}`)
	v = g.View().(view)
	if !slices.Equal(v.Wrong, []int{e}) || !v.Checked {
		t.Fatalf("after Check: wrong %v", v.Wrong)
	}
	if !strings.Contains(v.Status, "wrong") && !strings.Contains(v.Status, "too many") && !strings.Contains(v.Status, "touch") {
		t.Fatalf("status %q", v.Status)
	}
}

// TestHintsFollow: hints alone solve 200 puzzles of every size and level, and the piece each hint names follows
// from the reason it gives, by the board as it stands.
func TestHintsFollow(t *testing.T) {
	for _, n := range sizes {
		for _, lv := range levelNames {
			t.Run(fmt.Sprint(n, lv), func(t *testing.T) {
				t.Parallel()
				w, h := dims(n)
				for seed := uint64(1); seed <= 200; seed++ {
					g := newOf(t, fmt.Sprintf(`{"size":%d,"level":%q}`, n, lv), 1000+seed)
					for k := 0; !g.Solved(); k++ {
						if k > len(g.Pieces) {
							t.Fatalf("seed %d: no end after %d hints", seed, k)
						}
						before := slices.Clone(g.Marks)
						act(t, g, `{"hint":true}`)
						v := g.View().(view)
						p := v.Hint
						m := g.Marks[p]
						if m != g.Answer()[p] || before[p] != open {
							t.Fatalf("seed %d: hint at %d gave %d over %d", seed, p, m, before[p])
						}
						if err := reasonErr(w, h, g.Pieces, g.Counts, before, p, m, v.Why); err != nil {
							t.Fatalf("seed %d: %v", seed, err)
						}
						for _, one := range strings.SplitAfter(v.Why, ". ") {
							if k := len(strings.Fields(one)); k > 20 {
								t.Fatalf("seed %d: a hint sentence of %d words: %q", seed, k, one)
							}
						}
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

const (
	reWay   = `(With plus on the left|With plus on the right|With plus on top|With plus below|If this piece stayed empty)`
	reAfter = `(after 1 more mark |after (\d+) more marks |)`
)

var (
	saysLine = regexp.MustCompile(`^(Row|Column) (\d+) wants (.+)\. Every way left to fill it (gives this piece (plus on the left|plus on the right|plus on top|plus below)|leaves this piece empty)\.$`)
	saysIf   = regexp.MustCompile(`^` + reWay + `, ` + reAfter + `([^.]+)\. ` + reWay + `, ` + reAfter + `([^.]+)\. So this piece (takes (plus on the left|plus on the right|plus on top|plus below)|stays empty)\.$`)
	// The rules a what-if breaks.
	saysOver  = regexp.MustCompile(`^(row|column) (\d+) would have too many (pluses|minuses)$`)
	saysUnder = regexp.MustCompile(`^(row|column) (\d+) could no longer get its (pluses|minuses)$`)
	saysTouch = regexp.MustCompile(`^two (pluses|minuses) would touch in (row|column) (\d+), (columns|rows) (\d+) and (\d+)$`)
	saysNoWay = regexp.MustCompile(`^(row|column) (\d+) could no longer fit its numbers$`)
)

// wayOf: the way a phrase names for piece pc ("plus on the left"), or -1 when it does not fit the piece.
func wayOf(pc [2]int, phrase string) int8 {
	acrossP := pc[1] == pc[0]+1
	switch phrase {
	case "empty":
		return empty
	case "plus on the left":
		if acrossP {
			return pm
		}
	case "plus on the right":
		if acrossP {
			return mp
		}
	case "plus on top":
		if !acrossP {
			return pm
		}
	case "plus below":
		if !acrossP {
			return mp
		}
	}
	return -1
}

// lineNumber: the line "row 3" names, or -1.
func lineNumber(w, h int, kind, num string) int {
	k, _ := strconv.Atoi(num)
	switch {
	case kind == "row" && k >= 1 && k <= h:
		return k - 1
	case kind == "column" && k >= 1 && k <= w:
		return h + k - 1
	}
	return -1
}

// reasonErr: nil when the piece and its way follow from the sentence by the board as it stands.
func reasonErr(w, h int, pieces [][2]int, counts, marks []int8, p int, m int8, why string) error {
	bad := fmt.Errorf("piece %d way %d: %q does not follow, marks %v", p, m, why, marks)
	if p < 0 || p >= len(pieces) || marks[p] != open {
		return bad
	}
	pc := pieces[p]
	if x := saysLine.FindStringSubmatch(why); x != nil {
		l := lineNumber(w, h, strings.ToLower(x[1]), x[2])
		phrase := "empty"
		if x[5] != "" {
			phrase = x[5]
		}
		if l < 0 || wayOf(pc, phrase) != m || x[3] != numbersWords(counts, l) || !slices.Contains(linesOf(w, h, pc), l) {
			return bad
		}
		ways, any := lineFills(w, h, pieces, counts, marks, l, p)
		if !any || len(ways) != 1 || !ways[m] {
			return bad
		}
		return nil
	}
	x := saysIf.FindStringSubmatch(why)
	if x == nil {
		return fmt.Errorf("piece %d: a reason of no kind: %q", p, why)
	}
	phrase := "empty"
	if x[10] != "" {
		phrase = x[10]
	}
	if wayOf(pc, phrase) != m {
		return bad
	}
	tried := map[int8]bool{}
	for _, k := range []int{1, 5} {
		t := "empty"
		if x[k] != "If this piece stayed empty" {
			t = strings.TrimPrefix(x[k], "With ")
		}
		way := wayOf(pc, t)
		if way < 0 || way == m || tried[way] {
			return bad
		}
		tried[way] = true
		fixed := slices.Clone(marks)
		fixed[p] = way
		if x[k+1] == "" {
			if !clashHolds(w, h, pieces, counts, fixed, x[k+3]) {
				return bad
			}
			continue
		}
		if d, _ := strconv.Atoi(x[k+2]); d > numsquare.MaxDepth {
			deep.Add(1) // a hint where nothing within MaxDepth is left: allowed, counted and logged
		}
		if !saysOver.MatchString(x[k+3]) && !saysUnder.MatchString(x[k+3]) && !saysTouch.MatchString(x[k+3]) &&
			!saysNoWay.MatchString(x[k+3]) {
			return bad
		}
		if c, _ := count(w, h, pieces, counts, fixed, 1); c != 0 {
			return bad
		}
	}
	return nil
}

// numbersWords: the shown numbers of line l, as "2 pluses and 1 minus".
func numbersWords(counts []int8, l int) string {
	var parts []string
	for g, words := range [2][2]string{{"plus", "pluses"}, {"minus", "minuses"}} {
		k := counts[2*l+g]
		if k < 0 {
			continue
		}
		word := words[1]
		if k == 1 {
			word = words[0]
		}
		parts = append(parts, fmt.Sprint(k, " ", word))
	}
	return strings.Join(parts, " and ")
}

// clashHolds: the rule the words name is broken on the board as marked (the line's room is its open pieces).
func clashHolds(w, h int, pieces [][2]int, counts, marks []int8, words string) bool {
	sg := signsOf(w, h, pieces, marks)
	tally := func(l, g int) (have, room int) {
		for _, i := range lineCells(w, h, l) {
			if sg[i] == g {
				have++
			}
		}
		for p, pc := range pieces {
			if marks[p] == open && slices.Contains(linesOf(w, h, pc), l) {
				room++
			}
		}
		return
	}
	signNum := map[string]int{"pluses": 1, "minuses": 2}
	if x := saysOver.FindStringSubmatch(words); x != nil {
		l, g := lineNumber(w, h, x[1], x[2]), signNum[x[3]]
		if l < 0 || counts[2*l+g-1] < 0 {
			return false
		}
		have, _ := tally(l, g)
		return have > int(counts[2*l+g-1])
	}
	if x := saysUnder.FindStringSubmatch(words); x != nil {
		l, g := lineNumber(w, h, x[1], x[2]), signNum[x[3]]
		if l < 0 || counts[2*l+g-1] < 0 {
			return false
		}
		have, room := tally(l, g)
		return have+room < int(counts[2*l+g-1])
	}
	if x := saysTouch.FindStringSubmatch(words); x != nil {
		k, _ := strconv.Atoi(x[3])
		a, _ := strconv.Atoi(x[5])
		c, _ := strconv.Atoi(x[6])
		var at [2]int
		switch {
		case x[2] == "row" && x[4] == "columns" && k >= 1 && k <= h && a >= 1 && c == a+1 && c <= w:
			at = [2]int{(k-1)*w + a - 1, (k-1)*w + c - 1}
		case x[2] == "column" && x[4] == "rows" && k >= 1 && k <= w && a >= 1 && c == a+1 && c <= h:
			at = [2]int{(a-1)*w + k - 1, (c-1)*w + k - 1}
		default:
			return false
		}
		g := signNum[x[1]]
		return sg[at[0]] == g && sg[at[1]] == g
	}
	if x := saysNoWay.FindStringSubmatch(words); x != nil {
		l := lineNumber(w, h, x[1], x[2])
		if l < 0 || counts[2*l] < 0 && counts[2*l+1] < 0 {
			return false
		}
		_, any := lineFills(w, h, pieces, counts, marks, l, 0)
		return !any
	}
	return false
}

// lineFills: the ways piece p takes in every filling of line l's open pieces that meets the line's shown numbers
// with no equal signs side by side (other open pieces give no sign); false when no filling does.
func lineFills(w, h int, pieces [][2]int, counts, marks []int8, l, p int) (map[int8]bool, bool) {
	owner := make([]int, w*h)
	var ps []int
	for q, pc := range pieces {
		owner[pc[0]], owner[pc[1]] = q, q
		if marks[q] == open && slices.Contains(linesOf(w, h, pc), l) {
			ps = append(ps, q)
		}
	}
	seen := map[int8]bool{}
	any := false
	fill := slices.Clone(marks)
	total := 1
	for range ps {
		total *= 3
	}
	for code := range total {
		c := code
		for _, q := range ps {
			fill[q] = []int8{pm, mp, empty}[c%3]
			c /= 3
		}
		sg := signsOf(w, h, pieces, fill)
		ok := true
		for i := range w * h {
			if sg[i] != 1 && sg[i] != 2 {
				continue
			}
			for _, j := range beside(w, h, i) {
				if sg[j] == sg[i] && owner[j] != owner[i] {
					ok = false
				}
			}
		}
		for g := range 2 {
			k := int(counts[2*l+g])
			have := 0
			for _, i := range lineCells(w, h, l) {
				if sg[i] == g+1 {
					have++
				}
			}
			if k >= 0 && have != k {
				ok = false
			}
		}
		if ok {
			any = true
			seen[fill[p]] = true
		}
	}
	return seen, any
}

// TestReasonCheck: the check refuses a sentence that does not follow (it fails without its code).
func TestReasonCheck(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"easy"}`, 8)
	w, h := dims(g.Size)
	sol := g.Answer()
	start := make([]int8, len(g.Pieces))
	p := slices.IndexFunc(sol, func(m int8) bool { return m != empty })
	words := numbersWords(g.Counts, 0)
	name := func(m int8) string { return g.b.wayName(p, m) }
	far := -1 // a piece with no cell in row 1
	for q, pc := range g.Pieces {
		if pc[0] >= w && pc[1] >= w {
			far = q
			break
		}
	}
	for _, x := range []struct {
		why string
		p   int
		m   int8
	}{
		{"Row 1 wants " + words + ". Every way left to fill it leaves this piece empty.", far, empty},
		{"Row 1 wants 9 pluses. Every way left to fill it gives this piece " + name(sol[p]) + ".", p, sol[p]},
		{"With " + name(pm) + ", row 1 would have too many pluses. With " + name(mp) +
			", row 1 would have too many minuses. So this piece stays empty.", p, empty},
		{"With " + name(pm) + ", two pluses would touch in row 1, columns 1 and 2. With " +
			name(mp) + ", after 2 more marks row 1 could no longer get its minuses. So this piece stays empty.", p, empty},
		{"With " + name(pm) + ", two pluses would touch in row 1, columns 1 and 3. With " +
			name(mp) + ", row 1 would have too many minuses. So this piece stays empty.", p, empty},
		{"With " + name(pm) + ", row 9 would have too many pluses. With " + name(pm) +
			", row 1 would have too many pluses. So this piece stays empty.", p, empty},
		{"A reason of no kind.", p, sol[p]},
	} {
		if reasonErr(w, h, g.Pieces, g.Counts, start, x.p, x.m, x.why) == nil {
			t.Errorf("the check took %q on an empty board", x.why)
		}
	}
	// And a true one: the first hint of a fresh board passes.
	act(t, g, `{"hint":true}`)
	v := g.View().(view)
	if err := reasonErr(w, h, g.Pieces, g.Counts, start, v.Hint, g.Marks[v.Hint], v.Why); err != nil {
		t.Fatal(err)
	}
}

// TestButtons: the real game takes the page's message of every button: a tap (plus first, minus first, empty,
// clear), Undo, Check, Hint.
func TestButtons(t *testing.T) {
	g := newOf(t, `{"size":6,"level":"easy"}`, 3)
	sol := g.Answer()
	p := slices.Index(sol, empty)
	for _, m := range []int8{pm, mp, empty, open} {
		mark(t, g, p, m)
		if g.Marks[p] != m {
			t.Fatalf("mark %d: %d", m, g.Marks[p])
		}
	}
	act(t, g, `{"undo":true}`)
	if g.Marks[p] != empty {
		t.Fatalf("undo: %d", g.Marks[p])
	}
	mark(t, g, p, pm)
	act(t, g, `{"check":true}`)
	if v := g.View().(view); !v.Checked || !slices.Contains(v.Wrong, p) {
		t.Fatalf("check: %v %v", v.Checked, v.Wrong)
	}
	act(t, g, `{"hint":true}`)
	if v := g.View().(view); v.Hint != p || g.Marks[p] != open || !strings.HasSuffix(v.Why, "so the mark goes.") {
		t.Fatalf("hint with a wrong mark: %d %d %q", v.Hint, g.Marks[p], v.Why)
	}
	q := slices.IndexFunc(sol, func(m int8) bool { return m != empty })
	mark(t, g, q, empty)
	act(t, g, `{"hint":true}`)
	if v := g.View().(view); v.Hint != q || g.Marks[q] != open || v.Why != "This piece is a magnet in the answer, so the cross goes." {
		t.Fatalf("hint with a wrong cross: %d %d %q", v.Hint, g.Marks[q], v.Why)
	}
	act(t, g, `{"hint":true}`)
	if v := g.View().(view); v.Hint < 0 || g.Marks[v.Hint] != sol[v.Hint] || v.Why == "" {
		t.Fatalf("hint: %d %q", v.Hint, v.Why)
	}
}

// TestGentleIsSingleSteps: a Gentle puzzle is solved by single steps only, each a piece whose two other ways
// break a rule at once.
func TestGentleIsSingleSteps(t *testing.T) {
	for _, n := range sizes {
		for seed := uint64(1); seed <= 50; seed++ {
			g := newOf(t, fmt.Sprintf(`{"size":%d,"level":"easy"}`, n), 3000+seed)
			_, steps, tier, ok := solve(boardOf(g), 1)
			if !ok || tier != 1 {
				t.Fatalf("%d seed %d: tier %d", n, seed, tier)
			}
			for _, st := range steps {
				if st.Why != whyAtOnce || st.Tried[0].depth != 0 || st.Tried[1].depth != 0 {
					t.Fatalf("%d seed %d: step %+v", n, seed, st)
				}
			}
		}
	}
}

// TestStrongIsFair: 200 Strong puzzles of every size need at most MaxIfs what-ifs, each with its rule broken
// within MaxDepth more marks, and each gives the answer's way (the count's answer).
func TestStrongIsFair(t *testing.T) {
	for _, n := range sizes {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			w, h := dims(n)
			most, deepest := 0, 0
			for seed := uint64(1); seed <= 200; seed++ {
				g := newOf(t, fmt.Sprintf(`{"size":%d,"level":"hard"}`, n), 5000+seed)
				c, first := count(w, h, g.Pieces, g.Counts, make([]int8, len(g.Pieces)), 2)
				b := boardOf(g)
				if c != 1 || tierOf(b) != 3 {
					t.Fatalf("seed %d: %d answers", seed, c)
				}
				_, steps, _, ok := solve(b, 3)
				ifs := 0
				for _, st := range steps {
					if st.Why != whyIf {
						continue
					}
					ifs++
					for _, tr := range st.Tried {
						if tr.depth > numsquare.MaxDepth || tr.way == st.M {
							t.Fatalf("seed %d: what-if %+v", seed, st)
						}
						deepest = max(deepest, tr.depth)
					}
					if want := first[st.P]; st.M != want && !(st.M == empty && want == open) {
						t.Fatalf("seed %d: what-if %+v, the answer %d", seed, st, want)
					}
				}
				if !ok || ifs == 0 || ifs > numsquare.MaxIfs {
					t.Fatalf("seed %d: %d what-ifs", seed, ifs)
				}
				most = max(most, ifs)
			}
			t.Logf("%d by %d Strong, 200 puzzles: at most %d what-ifs, the deepest %d more marks", w, h, most, deepest)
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
	if slices.Equal(a.Counts, c.Counts) && slices.Equal(a.Pieces, c.Pieces) {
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
	mark(t, g, slices.Index(g.Marks, open), empty)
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
	piece := func(m map[string]any, k int, a, c int) { m["pieces"].([]any)[k] = []int{a, c} }
	cases := map[string]func(m map[string]any){
		"size":           func(m map[string]any) { m["size"] = 6 },
		"size 10":        func(m map[string]any) { m["size"] = 10 },
		"big size":       func(m map[string]any) { m["size"] = 1e9 },
		"level":          func(m map[string]any) { m["level"] = "wild" },
		"other level":    func(m map[string]any) { m["level"] = "hard" },
		"day":            func(m map[string]any) { m["day"] = "yesterday" },
		"pieces":         func(m map[string]any) { m["pieces"] = [][]int{{0, 1}} },
		"piece of three": func(m map[string]any) { m["pieces"].([]any)[0] = []int{0, 1, 2} },
		"piece of one":   func(m map[string]any) { m["pieces"].([]any)[0] = []int{0} },
		"over the edge":  func(m map[string]any) { piece(m, 0, 7, 8) },
		"off the board":  func(m map[string]any) { piece(m, 0, 55, 56) },
		"below":          func(m map[string]any) { piece(m, 0, 50, 58) },
		"negative":       func(m map[string]any) { piece(m, 0, -1, 0) },
		"apart":          func(m map[string]any) { piece(m, 0, 0, 2) },
		"turned": func(m map[string]any) {
			pc := m["pieces"].([]any)[0].([]any)
			piece(m, 0, int(pc[1].(float64)), int(pc[0].(float64)))
		},
		"one cell twice": func(m map[string]any) { m["pieces"].([]any)[1] = m["pieces"].([]any)[0] },
		"counts":         func(m map[string]any) { m["counts"] = []int{1} },
		"count under":    func(m map[string]any) { m["counts"].([]any)[0] = -2 },
		"count over row": func(m map[string]any) { m["counts"].([]any)[0] = 9 },
		"count over col": func(m map[string]any) { m["counts"].([]any)[2*7] = 8 },
		"no number":      func(m map[string]any) { m["counts"] = slices.Repeat([]int{-1}, 30) },
		"all twos":       func(m map[string]any) { m["counts"] = slices.Repeat([]int{2}, 30) },
		"marks":          func(m map[string]any) { m["marks"] = []int{} },
		"mark over":      func(m map[string]any) { m["marks"].([]any)[3] = 4 },
		"mark under":     func(m map[string]any) { m["marks"].([]any)[3] = -1 },
		"mark float":     func(m map[string]any) { m["marks"].([]any)[3] = 0.5 },
		"undo":           func(m map[string]any) { m["undo"] = []map[string]int{{"p": 99, "mark": 0}} },
		"undo mark":      func(m map[string]any) { m["undo"] = []map[string]int{{"p": 3, "mark": 7}} },
		"undo long":      func(m map[string]any) { m["undo"] = make([]map[string]int, numsquare.MaxUndo+1) },
		"mistakes":       func(m map[string]any) { m["mistakes"] = -3 },
		"hints":          func(m map[string]any) { m["hints"] = 1e12 },
		"extra":          func(m map[string]any) { m["sol"] = []int{1} },
		"counts as text": func(m map[string]any) { m["counts"] = "abc" },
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
	// Every cell in one piece, but two pieces run from the end of a row to the start of the next (two, so that
	// the rest can still be cut into pieces): refused as a piece, not only because the puzzle then has no answer.
	w, h := dims(8)
	wrapped := [][]int{{w - 1, w}, {2*w - 1, 2 * w}}
	used := make([]bool, w*h)
	used[w-1], used[w], used[2*w-1], used[2*w] = true, true, true, true
	var tile func() bool
	tile = func() bool {
		i := slices.Index(used, false)
		if i < 0 {
			return true
		}
		for _, j := range []int{i + 1, i + w} {
			if j >= w*h || used[j] || j == i+1 && j%w == 0 {
				continue
			}
			used[i], used[j] = true, true
			wrapped = append(wrapped, []int{i, j})
			if tile() {
				return true
			}
			used[i], used[j] = false, false
			wrapped = wrapped[:len(wrapped)-1]
		}
		return false
	}
	if !tile() || len(wrapped) != w*h/2 {
		t.Fatal("no tiling around the wrapped piece")
	}
	for _, at := range []int{0, len(wrapped) - 1} {
		var c map[string]any
		json.Unmarshal(b, &c)
		wrapped[0], wrapped[at] = wrapped[at], wrapped[0]
		c["pieces"] = wrapped
		bad, _ := json.Marshal(c)
		if _, err := load(bad); err == nil || !strings.Contains(err.Error(), "bad piece") {
			t.Errorf("a piece across a row end (as piece %d): the save gave %v", at, err)
		}
		wrapped[0], wrapped[at] = wrapped[at], wrapped[0]
	}
	// Any one number changed: refused, or still a puzzle of its level with one answer.
	for x := range 2 * (w + h) {
		for k := -1; k <= 8; k++ {
			var c map[string]any
			json.Unmarshal(b, &c)
			c["counts"].([]any)[x] = k
			c["marks"] = make([]int, len(g.Pieces))
			c["undo"] = []int{}
			bad, _ := json.Marshal(c)
			if l, err := load(bad); err == nil {
				s := l.(*state)
				if n, first := count(w, h, s.Pieces, s.Counts, make([]int8, len(s.Pieces)), 2); n != 1 || !same(first, s.Answer()) {
					t.Errorf("number %d = %d: loaded with %d answers", x, k, n)
				}
			}
		}
	}
	for _, s := range []string{``, `null`, `[]`, `{"size":6`, strings.Repeat(`[`, 3000), `{"size":6,"counts":[` + strings.Repeat(`1,`, 200000) + `1]}`} {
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
	mark(t, s, slices.Index(s.sol, empty), pm)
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

// TestTodayGoesOn: when today's maker gives up, it goes on from the date's own random stream, up to todayMakes
// makes, so two tablets still get the same puzzle; with one try a make, some dates need a second or third.
func TestTodayGoesOn(t *testing.T) {
	defer func(f func() time.Time, k int) { numsquare.Now, maxTries = f, k }(numsquare.Now, maxTries)
	maxTries = 1
	again := 0
	for d := 1; d <= 60; d++ {
		numsquare.Now = func() time.Time { return time.Date(2027, 1, d, 9, 0, 0, 0, time.UTC) }
		_, rnd := numsquare.Today("plusminus", 6, "easy")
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
		if a := g.(*state); !(slices.Equal(a.Counts, want.b.counts) && slices.Equal(a.Pieces, want.b.pieces) && slices.Equal(a.sol, want.sol)) || !(slices.Equal(h.Counts, want.b.counts) && slices.Equal(h.Pieces, want.b.pieces) && slices.Equal(h.sol, want.sol)) {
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
