package logicgrid

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"gamespaper/games/numsquare"
)

// every answer of a shape: has, who and the marks of each, made once per shape.
type answers struct {
	has, who [][][]int
	marks    [][]int8
}

var shapeAnswers sync.Map // [2]int -> *answers

func allAnswers(b *board) *answers {
	key := [2]int{b.n, b.k}
	if v, ok := shapeAnswers.Load(key); ok {
		return v.(*answers)
	}
	var perms [][]int
	var perm func(p []int, used []bool)
	perm = func(p []int, used []bool) {
		if len(p) == b.k {
			perms = append(perms, slices.Clone(p))
			return
		}
		for i := range b.k {
			if !used[i] {
				used[i] = true
				perm(append(p, i), used)
				used[i] = false
			}
		}
	}
	perm(nil, make([]bool, b.k))
	a := &answers{}
	id := make([]int, b.k)
	for i := range id {
		id[i] = i
	}
	var fill func(has [][]int)
	fill = func(has [][]int) {
		if len(has) == b.n {
			h := slices.Clone(has)
			c := *b
			c.has = h
			a.has, a.who, a.marks = append(a.has, h), append(a.who, whoOf(h)), append(a.marks, c.answer())
			return
		}
		for _, p := range perms {
			fill(append(has, p))
		}
	}
	fill([][]int{id})
	shapeAnswers.Store(key, a)
	return a
}

// forced: in every answer that agrees with the marks and makes sentence ci true, cell c has mark m (and one does).
func forced(b *board, marks []int8, ci, c int, m int8) bool {
	a := allAnswers(b)
	some := false
	for x := range a.has {
		agrees := true
		for d, v := range marks {
			if v != open && a.marks[x][d] != v {
				agrees = false
				break
			}
		}
		if !agrees || !b.holds(b.clues[ci], a.has[x], a.who[x]) {
			continue
		}
		if a.marks[x][c] != m {
			return false
		}
		some = true
	}
	return some
}

var (
	reClue   = regexp.MustCompile(`^Sentence (\d+) shows that (.+)\.$`)
	reMarks  = regexp.MustCompile(`^With the marks so far, sentence (\d+) decides this cell\. So ([^.]+)\.$`)
	reLeft   = regexp.MustCompile(`^Every other cell of this (row|column) in the block has a cross\. So ([^.]+)\.$`)
	reTaken  = regexp.MustCompile(`^This (row|column) of the block has its tick already\. So ([^.]+)\.$`)
	reVia    = regexp.MustCompile(`^No (.+?) is left (that both|for both) ([^.]+)\. So ([^.]+)\.$`)
	reIfN    = regexp.MustCompile(`^A (tick|cross) here means that ([^.]+)\. (Then|Later,) ([^.]+)\. So ([^.]+)\.$`)
	reIf0    = regexp.MustCompile(`^A (tick|cross) here means that ([^.]+)\. So ([^.]+)\.$`)
	reBreaks = regexp.MustCompile(`^sentence (\d+) breaks$`)
	reEmpty  = regexp.MustCompile(`^no (.+?) is left (for|that) (.+)$`)
	reCarry  = regexp.MustCompile(`^The marks show that ([^.]+)\. They also show that ([^.]+)\. So ([^.]+)\.$`)
	reUndone = regexp.MustCompile(`^The answer says ([^.]+)\. So this (tick|cross) goes\.$`)
)

// putOn: the marks with cell c marked m, as a tick or cross of the player's: a tick crosses the open cells of its
// row and column in the block.
func putOn(b *board, marks []int8, c int, m int8) []int8 {
	out := slices.Clone(marks)
	out[c] = m
	if m == tick {
		for _, ln := range b.lines {
			if slices.Contains(ln.cells, c) {
				for _, d := range ln.cells {
					if out[d] == open {
						out[d] = cross
					}
				}
			}
		}
	}
	return out
}

// eachOn: the one-each rule read on the marks next to cell c gives it mark m: the rest of a row or column is
// crossed, or it holds a tick; or a third group joins the two items: both ticked with one of its items, one ticked
// and one crossed, or every item of it crossed with one of the two.
func eachOn(b *board, marks []int8, c int, m int8) bool {
	x, y := b.ends(c)
	for _, ln := range [2][2]el{{x, y}, {y, x}} {
		rest, ticked := true, false
		for j := range b.k {
			if d := b.cell(ln[0], el{ln[1].G, j}); d != c {
				rest = rest && marks[d] == cross
				ticked = ticked || marks[d] == tick
			}
		}
		if m == tick && rest || m == cross && ticked {
			return true
		}
	}
	for f := range b.n {
		if f == x.G || f == y.G {
			continue
		}
		none := true
		for z := range b.k {
			e := el{f, z}
			p, q := marks[b.cell(x, e)], marks[b.cell(e, y)]
			if p == tick && q == m || q == tick && p == m {
				return true
			}
			none = none && (p == cross || q == cross)
		}
		if m == cross && none {
			return true
		}
	}
	return false
}

// forcedAny: cell c has mark m by the one-each rule on the marks next to it (eachOn), or in every answer that
// agrees with the marks, and one does; by the one-each rule alone (every answer keeps it) or with one sentence.
func forcedAny(b *board, marks []int8, c int, m int8) bool {
	if eachOn(b, marks, c, m) {
		return true
	}
	a := allAnswers(b)
	for ci := -1; ci < len(b.clues); ci++ {
		some, all := false, true
		for x := range a.has {
			agrees := true
			for d, v := range marks {
				if v != open && a.marks[x][d] != v {
					agrees = false
					break
				}
			}
			if !agrees || ci >= 0 && !b.holds(b.clues[ci], a.has[x], a.who[x]) {
				continue
			}
			some = true
			if a.marks[x][c] != m {
				all = false
				break
			}
		}
		if some && all {
			return true
		}
	}
	return false
}

// clashOn: the clash in words holds on the marks: the sentence holds in no answer that agrees with them; the row
// or column of the item named, in the block of the group named, is full of crosses ("no food is left for the owl",
// "no animal is left that eats plums"); or the one-each rule breaks: a line has two ticks, or two ticks join two
// items across a cross.
func clashOn(t *testing.T, b *board, marks []int8, words, why string) bool {
	t.Helper()
	if p := reBreaks.FindStringSubmatch(words); p != nil {
		ci, _ := strconv.Atoi(p[1])
		if ci < 1 || ci > len(b.clues) {
			return false
		}
		a := allAnswers(b)
		for x := range a.has {
			agrees := true
			for d, v := range marks {
				if v != open && a.marks[x][d] != v {
					agrees = false
					break
				}
			}
			if agrees && b.holds(b.clues[ci-1], a.has[x], a.who[x]) {
				return false
			}
		}
		return true
	}
	if p := reEmpty.FindStringSubmatch(words); p != nil {
		other, names := -1, map[string]el{}
		for g := 0; g < b.n; g++ {
			if g > 0 && p[2] == "for" && b.grp(g).Noun == p[1] || g == 0 && p[2] == "that" && b.w.Key == p[1] {
				other = g
			}
			for i := 0; i < b.k; i++ {
				if p[2] == "for" {
					names[b.np(el{g, i})] = el{g, i}
				} else if g > 0 {
					names[b.says(el{g, i}, true)] = el{g, i}
				}
			}
		}
		e, ok := names[p[3]]
		for _, ln := range b.lines {
			if ok && ln.e == e && ln.other == other {
				return !slices.ContainsFunc(ln.cells, func(c int) bool { return marks[c] != cross })
			}
		}
		t.Fatalf("%q: no line of %q", why, words)
	}
	if words != "the one-each rule breaks" {
		t.Fatalf("%q: no clash of a known form: %q", why, words)
	}
	for _, ln := range b.lines {
		if len(slices.DeleteFunc(slices.Clone(ln.cells), func(c int) bool { return marks[c] != tick })) > 1 {
			return true
		}
	}
	for xz := 0; xz < b.ncell; xz++ {
		for zy := 0; zy < b.ncell; zy++ {
			if marks[xz] != tick || marks[zy] != tick || xz == zy {
				continue
			}
			p, q := b.ends(xz)
			r, s := b.ends(zy)
			// the shared item z, and x, y the other two, of three groups
			for _, e := range [][2]el{{p, q}, {q, p}} {
				x, z := e[0], e[1]
				var y el
				switch z {
				case r:
					y = s
				case s:
					y = r
				default:
					continue
				}
				if x.G != y.G && x.G != z.G && y.G != z.G && marks[b.cell(x, y)] == cross {
					return true
				}
			}
		}
	}
	return false
}

// readHint reads a hint's sentence back and checks it against the board and the marks before it: the claim after
// "so" names the cell and the mark the hint placed, and the reason holds. It says which reason it read.
func readHint(t *testing.T, b *board, before []int8, cell int, m int8, why string) string {
	t.Helper()
	claims := map[string][2]int{}
	for c := 0; c < b.ncell; c++ {
		for _, mm := range []int8{cross, tick} {
			claims[b.claim(c, mm)] = [2]int{c, int(mm)}
		}
	}
	names := map[string]el{}
	for g := 0; g < b.n; g++ {
		for i := 0; i < b.k; i++ {
			names[b.np(el{g, i})] = el{g, i}
		}
	}
	place := func(claim string) {
		t.Helper()
		got, ok := claims[claim]
		if !ok || got != [2]int{cell, int(m)} {
			t.Fatalf("%q names %v, the hint marked cell %d with %d", why, got, cell, m)
		}
	}
	lineOf := func(word string) *line {
		for li := range b.lines {
			if slices.Contains(b.lines[li].cells, cell) && lineName(b.lines[li]) == word {
				return &b.lines[li]
			}
		}
		t.Fatalf("%q: no %s holds the cell", why, word)
		return nil
	}
	fail := func() { t.Helper(); t.Fatalf("%q does not hold on the marks %v", why, before) }
	clueNum := func(s string) int {
		n, _ := strconv.Atoi(s)
		if n < 1 || n > len(b.clues) {
			t.Fatalf("%q: no sentence %d", why, n)
		}
		return n - 1
	}
	switch {
	case reClue.MatchString(why):
		p := reClue.FindStringSubmatch(why)
		place(p[2])
		if !forced(b, make([]int8, b.ncell), clueNum(p[1]), cell, m) {
			fail()
		}
		return "sentence"
	case reMarks.MatchString(why):
		p := reMarks.FindStringSubmatch(why)
		place(p[2])
		if !forced(b, before, clueNum(p[1]), cell, m) {
			fail()
		}
		return "sentence and marks"
	case reLeft.MatchString(why):
		p := reLeft.FindStringSubmatch(why)
		place(p[2])
		for _, c := range lineOf(p[1]).cells {
			if c != cell && before[c] != cross || m != tick {
				fail()
			}
		}
		return "last open cell"
	case reTaken.MatchString(why):
		p := reTaken.FindStringSubmatch(why)
		place(p[2])
		if !slices.ContainsFunc(lineOf(p[1]).cells, func(c int) bool { return c != cell && before[c] == tick }) || m != cross {
			fail()
		}
		return "line has its tick"
	case reVia.MatchString(why):
		p := reVia.FindStringSubmatch(why)
		place(p[4])
		f := -1
		for g := 1; g < b.n; g++ {
			if b.grp(g).Noun == p[1] {
				f = g
			}
		}
		// Through the first group the hint says what its item does: "No animal is left that both lives in the red
		// hut and eats plums"; through another it names the two items: "No hut is left for both the owl and the …".
		if p[2] == "that both" {
			if f = 0; p[1] != b.w.Key {
				fail()
			}
			names = map[string]el{}
			for g := 1; g < b.n; g++ {
				for i := 0; i < b.k; i++ {
					names[b.says(el{g, i}, true)] = el{g, i}
				}
			}
		}
		var x, y el
		found := false
		for nx, ex := range names {
			if ey, ok := names[strings.TrimPrefix(p[3], nx+" and ")]; ok && strings.HasPrefix(p[3], nx+" and ") {
				x, y, found = ex, ey, true
			}
		}
		if f < 0 || !found || x.G == y.G || b.cell(x, y) != cell || m != cross {
			fail()
		}
		for z := 0; z < b.k; z++ {
			if before[b.cell(x, el{f, z})] != cross && before[b.cell(el{f, z}, y)] != cross {
				fail()
			}
		}
		return "through a third group"
	case reIfN.MatchString(why), reIf0.MatchString(why):
		// A what-if, read on its own: the tried mark goes on a copy of the marks (a tick crosses the rest of its row
		// and column in the block); the first mark named follows from them by one sentence or by the one-each rule
		// alone; the clash named holds on the marks then ("Then", or at once), or after more marks as a fresh run
		// finds them ("Later"). At most three sentences of at most 20 words.
		if n := len(strings.SplitAfter(why, ". ")); n > 3 {
			t.Fatalf("%q: %d sentences", why, n)
		}
		for _, sn := range strings.SplitAfter(why, ". ") {
			if n := len(strings.Fields(sn)); n > 20 {
				t.Fatalf("%q: a sentence of %d words", why, n)
			}
		}
		p, at0 := reIfN.FindStringSubmatch(why), false
		if p == nil {
			q := reIf0.FindStringSubmatch(why)
			p, at0 = []string{q[0], q[1], "", "", q[2], q[3]}, true
		}
		place(p[5])
		try := tick
		if p[1] == "cross" {
			try = cross
		}
		if try == m {
			fail()
		}
		marks := putOn(b, before, cell, try)
		if at0 {
			if !clashOn(t, b, marks, p[4], why) {
				fail()
			}
			return "what-if at once"
		}
		x, ok := claims[p[2]]
		if !ok || marks[x[0]] != open || !forcedAny(b, marks, x[0], int8(x[1])) {
			t.Fatalf("%q: the first mark %q does not follow from the tried one", why, p[2])
		}
		marks = putOn(b, marks, x[0], int8(x[1]))
		f, ok := newSolver(b, before).try(cell, try, noLimit)
		if !ok || f.first != x[0] || f.fm != int8(x[1]) || f.c.clause(b) != p[4] {
			fail()
		}
		if p[3] == "Then" {
			if f.depth != 1 || !clashOn(t, b, marks, p[4], why) {
				fail()
			}
			return "what-if, then"
		}
		if f.depth < 2 {
			fail()
		}
		if f.depth > 3 {
			// The hint takes a long what-if only when no what-if of at most 3 more marks is left.
			if _, ok := hintStep(b, before, []int{3}); ok {
				t.Fatalf("%q: a what-if of %d more marks, while one of at most 3 is left", why, f.depth)
			}
			return "what-if, later, over 3 marks"
		}
		return "what-if, later"
	case reCarry.MatchString(why):
		p := reCarry.FindStringSubmatch(why)
		place(p[3])
		a, okA := claims[p[1]]
		bb, okB := claims[p[2]]
		if !okA || !okB || a[1] != int(tick) || before[a[0]] != tick || before[bb[0]] != int8(bb[1]) || int8(bb[1]) != m {
			fail()
		}
		seen := map[el]int{}
		for _, c := range []int{a[0], bb[0], cell} {
			x, y := b.ends(c)
			seen[x]++
			seen[y]++
		}
		if len(seen) != 3 {
			fail()
		}
		return "carried"
	}
	t.Fatalf("a hint of no known form: %q", why)
	return ""
}

// TestHintsSayWhy plays 200 puzzles of each level to the end by hints alone (every other puzzle after a few right
// ticks of the player's own). Each hint marks the cell its sentence names, with the mark the answer has, and its
// reason is checked on the board: a sentence on its own (every answer it allows has the mark), a sentence with the
// marks so far, a line of a block, a tick carried through a third group, no item of a third group left, or a
// what-if whose first forced mark follows from one sentence or the one-each rule and whose clash holds then, or
// that a fresh run breaks the same way later; a long what-if only where no short one is left. The log counts the
// reasons per level.
//
// A tick crosses the open cells of its row and column at once, so a line with its tick and an open cell comes only
// when the player clears a cross next to a tick (a tap on the cross ticks it, the next clears it). Every fourth
// puzzle does that after its ticks, and there the hint "This row of the block has its tick already" shows (review
// AT, N4: hint play without a cleared cross never showed it).
func TestHintsSayWhy(t *testing.T) {
	for _, level := range levels {
		t.Run(level, func(t *testing.T) {
			tally := map[string]int{}
			var cleared []int
			for s, p := range puzzles(t, level) {
				g := fresh(p.b, level, "")
				if s%2 == 1 {
					for i, m := range g.sol {
						if m == tick && i < g.b.k*g.b.k {
							markAct(t, g, i, tick)
							if i > g.b.k*2 {
								break
							}
						}
					}
				}
				if s%4 == 3 {
					cleared = append(cleared, clearNextToTick(t, g))
				}
				for range g.b.ncell + 1 {
					if g.Solved() {
						break
					}
					before := slices.Clone(g.Marks)
					act(t, g, `{"hint":true}`)
					v := viewOf(g)
					if v.Hint < 0 || g.Marks[v.Hint] != g.sol[v.Hint] {
						t.Fatalf("seed %d: the hint marked cell %d wrong", s+1, v.Hint)
					}
					tally[readHint(t, g.b, before, v.Hint, g.Marks[v.Hint], v.Why)]++
				}
				if !g.Solved() {
					t.Fatalf("seed %d: the hints did not finish it", s+1)
				}
			}
			t.Logf("%s: %v", level, tally)
			if tally["line has its tick"] == 0 {
				t.Fatalf("%s: crosses cleared next to %d ticks, and no hint named a line that has its tick", level,
					len(cleared))
			}
			ifs := 0
			for k, n := range tally {
				if strings.HasPrefix(k, "what-if") {
					ifs += n
				}
			}
			if level == "easy" && (ifs > 0 || tally["through a third group"] > 0) {
				t.Fatalf("Gentle hints need more than single steps: %v", tally)
			}
		})
	}
}

// clearNextToTick clears one cross in the line of the first tick on the board and gives the cell. On the page two
// taps do it (the cross ticked, then cleared); the tick between would also cross other cells, so the test clears
// the cross at once.
func clearNextToTick(t *testing.T, g *state) int {
	t.Helper()
	for _, ln := range g.b.lines {
		if !slices.ContainsFunc(ln.cells, func(c int) bool { return g.Marks[c] == tick }) {
			continue
		}
		for _, c := range ln.cells {
			if g.Marks[c] == cross {
				markAct(t, g, c, open)
				return c
			}
		}
	}
	t.Fatal("no tick with a cross in its line")
	return -1
}

// TestHintTakesWrongMark: a wrong mark goes first, and the hint says what the answer has there.
func TestHintTakesWrongMark(t *testing.T) {
	for _, level := range levels {
		g := mk(t, level, 11)
		c := slices.Index(g.sol, tick)
		markAct(t, g, c, cross)
		act(t, g, `{"hint":true}`)
		v := viewOf(g)
		p := reUndone.FindStringSubmatch(v.Why)
		if v.Hint != c || g.Marks[c] != open || p == nil || p[1] != g.b.claim(c, tick) || p[2] != "cross" {
			t.Fatalf("%s: %d %q", level, v.Hint, v.Why)
		}
		act(t, g, `{"mark":{"I":0,"M":1}}`)
		if viewOf(g).Hint != -1 {
			t.Fatal("a move should clear the hint")
		}
	}
}

// TestHintDepthSeldomBites: the hint's solver tries what-ifs to MaxDepth first. From a hint-played board the deeper
// run is seldom needed: review AK saw 3 such hints in 1,098 what-if hints of 500 Strong puzzles (11, 20 and 25
// marks deep). The game then still names the first mark and the rule that breaks; here at most 1 hint in 100 may
// need it.
func TestHintDepthSeldomBites(t *testing.T) {
	deep, hints := 0, 0
	for _, p := range puzzles(t, "hard") {
		g := fresh(p.b, "hard", "")
		for range g.b.ncell + 1 {
			if g.Solved() {
				break
			}
			s := newSolver(g.b, g.Marks)
			s.maxIfs, s.limit = noLimit, 0
			s.settle(3)
			if len(s.steps) == 0 {
				deep++
			}
			hints++
			act(t, g, `{"hint":true}`)
		}
	}
	if deep*100 > hints {
		t.Fatalf("%d of %d hints needed a what-if deeper than %d", deep, hints, numsquare.MaxDepth)
	}
}

// shortWords: a hint of at most 3 sentences, each of at most 20 words, no word twice in a row.
func shortWords(t *testing.T, why string) {
	t.Helper()
	sents := strings.SplitAfter(why, ". ")
	if len(sents) > 3 {
		t.Fatalf("%q: %d sentences", why, len(sents))
	}
	for _, sn := range sents {
		f := strings.Fields(sn)
		if len(f) > 20 {
			t.Fatalf("%q: a sentence of %d words", why, len(f))
		}
		for i := 1; i < len(f); i++ {
			if f[i] == f[i-1] {
				t.Fatalf("%q: %q twice", why, f[i])
			}
		}
	}
}

// eachBoard: a board of every world with every order of the groups, and its longest claim.
func eachBoard(f func(b *board, w int, order []int, long int)) {
	five := []int{0, 1, 2, 3, 4}
	for w := range worlds {
		for _, order := range [][]int{{1, 2, 3}, {1, 3, 2}, {2, 1, 3}, {2, 3, 1}, {3, 1, 2}, {3, 2, 1}} {
			b := newBoard(w, append([]int{0}, order...), [][]int{five, five, five, five}, nil, nil)
			long, most := 0, 0
			for c := 0; c < b.ncell; c++ {
				for _, m := range []int8{cross, tick} {
					if n := len(strings.Fields(b.claim(c, m))); n > most {
						long, most = c, n
					}
				}
			}
			f(b, w, order, long)
		}
	}
}

// TestHintFormWords: every hint that is not a what-if, in every world with every order of the groups, for every cell
// and both marks: a sentence, a sentence with the marks, every line of a block, a tick carried (with the longest
// claim and then every claim), and every third group. The undo hint too. shortWords holds.
func TestHintFormWords(t *testing.T) {
	eachBoard(func(b *board, w int, order []int, long int) {
		for c := 0; c < b.ncell; c++ {
			for _, m := range []int8{cross, tick} {
				for _, why := range []int{whyClue, whyBounds, whyEither} {
					shortWords(t, reason(b, step{I: c, M: m, Why: why, Clue: 11}))
				}
				for li := range b.lines {
					shortWords(t, reason(b, step{I: c, M: m, Why: whyLeft, A: li}))
					shortWords(t, reason(b, step{I: c, M: m, Why: whyTaken, A: li}))
				}
				for _, why := range []int{whyCarryTick, whyCarryCross} {
					shortWords(t, reason(b, step{I: c, M: m, Why: why, A: long, B: long}))
					shortWords(t, reason(b, step{I: long, M: m, Why: why, A: c, B: long}))
					shortWords(t, reason(b, step{I: long, M: m, Why: why, A: long, B: c}))
				}
				x, y := b.ends(c)
				for g := 0; g < b.n; g++ {
					if g != x.G && g != y.G {
						shortWords(t, reason(b, step{I: c, M: m, Why: whyVia, A: g}))
					}
				}
				g := &state{b: b, sol: make([]int8, b.ncell), Marks: make([]int8, b.ncell)}
				g.Marks[c] = cross + tick - m
				g.sol[c] = m
				_, _, why := g.nextHint()
				shortWords(t, why)
			}
		}
		if order[0] == 1 && order[1] == 2 {
			x, y := b.ends(long)
			via := 0
			for via == x.G || via == y.G {
				via++
			}
			t.Logf("%s: %s", worlds[w].Name, reason(b, step{I: long, M: cross, Why: whyVia, A: via}))
		}
	})
}

// TestLineClash: the clash of a line of crosses names that line in the puzzle's words, in every world with every
// order of the groups: read back, it holds when that line is full of crosses, and not when all but one of its cells
// are crosses and every other cell of the grid is one.
func TestLineClash(t *testing.T) {
	eachBoard(func(b *board, w int, order []int, long int) {
		for li, ln := range b.lines {
			words := clash{clashEmpty, li}.clause(b)
			marks := make([]int8, b.ncell)
			for _, c := range ln.cells {
				marks[c] = cross
			}
			if !clashOn(t, b, marks, words, words) {
				t.Fatalf("%q does not hold with its line full of crosses", words)
			}
			for c := range marks {
				marks[c] = cross
			}
			marks[ln.cells[len(ln.cells)/2]] = open
			if clashOn(t, b, marks, words, words) {
				t.Fatalf("%q holds with a cell of its line open", words)
			}
		}
	})
}

// TestIfWords: the what-if sentence in every world, with every order of the groups, every cell, both marks and
// every kind of clash (a line of crosses on every line), at once, then or later: shortWords holds. The first mark
// named is the longest claim of the board, and then every claim.
func TestIfWords(t *testing.T) {
	eachBoard(func(b *board, w int, order []int, long int) {
		col := slices.IndexFunc(b.lines, func(ln line) bool { return !ln.row })
		clashes := []clash{{clashClue, 11}, {clashTwo, col}, {clashCarry, 0}}
		for li := range b.lines {
			clashes = append(clashes, clash{clashEmpty, li})
		}
		check := func(st step) { t.Helper(); shortWords(t, reason(b, st)) }
		for c := 0; c < b.ncell; c++ {
			for _, m := range []int8{cross, tick} {
				why := whyIfTick
				if m == tick {
					why = whyIfCross
				}
				for _, cl := range clashes {
					for _, depth := range []int{0, 1, 2} {
						check(step{I: c, M: m, Why: why, If: ifStep{i: c, depth: depth, first: long, fm: cross, c: cl}})
						check(step{I: long, M: cross, Why: whyIfTick, If: ifStep{i: long, depth: depth, first: c, fm: m, c: cl}})
					}
				}
			}
		}
		if order[0] == 1 && order[1] == 2 {
			t.Logf("%s: %s", worlds[w].Name, reason(b, step{I: long, M: cross, Why: whyIfTick,
				If: ifStep{i: long, depth: 2, first: b.cell(el{0, 1}, el{3, 2}), fm: tick, c: clashes[3]}}))
		}
	})
}
