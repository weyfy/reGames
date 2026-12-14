package gamebook

import (
	"fmt"
	"math/big"
	"os"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"gamespaper/games/wordlists"
)

// The build's checks of the story files (docs/story-format.md). Every story file in story/ passes all ten
// (check 8's estimate only warns):
//
//  1. the file reads: the head, the passages, every line in the format; every thing, flag and count a line
//     names is declared; a flag that is tested is set somewhere; an ending has no choice; a chapter has its
//     title; the start passage exists
//  2. every choice leads to a passage
//  3. every passage and every ending is reached on some way
//  4. no page without a choice that is not an ending
//  5. no state that cannot happen: a count out of its range, a full pack taking more, a thing taken twice or
//     dropped while absent, a "must:" that fails, a loop that changes nothing; no condition that is never true
//  6. a bad or mixed ending only after a passage with its "sign:", whose words stand in that passage's text and
//     are shown on every page that offers the ending (not only in a text whose condition fails on some way)
//  7. both languages hold the same graph
//  8. at most four choices on a page; the estimate of the page fit, upright and on its side, gives warnings
//     only: the page test (tools/qmltest/tst_gamebook.qml, test_1_scenes over every scene) renders every page
//     and decides
//  9. no word of the rude list or the deny list and no screen word (helper/words_test.go); a hit names the list
//     and the passage, never the word
//  10. the ways to the endings can be counted: the walk ends and has no loop
//
// The walk visits every page a reader can reach: a passage with one state of the pack, the flags and the counts.

type wkey struct {
	pid int
	st  string
}

type wchoice struct {
	c    *Choice
	key  wkey
	next int // the node it leads to
}

type wnode struct {
	pid     int
	st      state // after the arrival
	text    []string
	choices []wchoice
}

type walked struct {
	b        *Book
	nodes    []*wnode // in the order the walk first entered them
	at       map[wkey]int
	faults   map[string]bool
	seenTrue map[[2]int]bool
	seenCond map[[2]int]bool
	cyclic   bool
}

func (b *Book) showState(st state) string {
	var bits []string
	for i, t := range b.Things {
		if st.things[i] {
			bits = append(bits, t.ID)
		}
	}
	sort.Strings(bits)
	var fl []string
	for f, i := range b.flagAt {
		if st.flags[i] {
			fl = append(fl, f)
		}
	}
	sort.Strings(fl)
	bits = append(bits, fl...)
	for i, c := range b.Counts {
		bits = append(bits, fmt.Sprintf("%s=%d", c.ID, st.counts[i]))
	}
	if len(bits) == 0 {
		return "empty"
	}
	return strings.Join(bits, " ")
}

// walk visits every node a reader can reach, in the checker's order: a stack, the choices pushed in order.
func (b *Book) walk() *walked {
	w := &walked{b: b, at: map[wkey]int{}, faults: map[string]bool{}, seenTrue: map[[2]int]bool{}, seenCond: map[[2]int]bool{}}
	add := func(f string) { w.faults[f] = true }
	if b.Passage(b.start) == nil {
		return w
	}
	type pending struct {
		pid int
		st  state
	}
	todo := []pending{{b.start, b.startState()}}
	for len(todo) > 0 {
		k := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		key := wkey{k.pid, k.st.key()}
		if _, ok := w.at[key]; ok {
			continue
		}
		pid, st := k.pid, k.st
		p := b.Passage(pid)
		for _, it := range p.Items {
			if it.Kind == "fx" {
				lk := [2]int{pid, it.Line}
				if len(it.Cond) > 0 {
					w.seenCond[lk] = true
				}
				if b.holds(it.Cond, st) {
					w.seenTrue[lk] = true
					st = b.apply(it.Fx, st, fmt.Sprintf("passage %d (line %d)", pid, it.Line), add)
				}
			}
		}
		for _, it := range p.Items {
			lk := [2]int{pid, it.Line}
			switch it.Kind {
			case "must":
				if !b.holds(it.Cond, st) {
					add(fmt.Sprintf(`passage %d: the writer's "must:" on line %d fails on a way here`, pid, it.Line))
				}
			case "text":
				if len(it.Cond) > 0 {
					w.seenCond[lk] = true
				}
				if b.holds(it.Cond, st) {
					w.seenTrue[lk] = true
				}
			}
		}
		n := &wnode{pid: pid, st: st, text: b.paragraphs(p, st)}
		var nexts []state
		for i := range p.Choices {
			c := &p.Choices[i]
			lk := [2]int{pid, c.Line}
			w.seenCond[lk] = true
			if b.holds(c.Cond, st) {
				w.seenTrue[lk] = true
				if b.Passage(c.To) != nil {
					nst := b.apply(c.Fx, st, fmt.Sprintf("choice on line %d of passage %d", c.Line, pid), add)
					n.choices = append(n.choices, wchoice{c: c, key: wkey{c.To, nst.key()}})
					nexts = append(nexts, nst)
				}
			}
		}
		if p.End == "" && len(n.choices) == 0 {
			add(fmt.Sprintf("passage %d: a dead end, no choice can be taken (state: %s)", pid, b.showState(st)))
		}
		w.at[key] = len(w.nodes)
		w.nodes = append(w.nodes, n)
		for i, ch := range n.choices {
			if _, ok := w.at[ch.key]; !ok {
				todo = append(todo, pending{ch.key.pid, nexts[i]})
			}
		}
	}
	for _, n := range w.nodes {
		for i := range n.choices {
			n.choices[i].next = w.at[n.choices[i].key]
		}
	}
	return w
}

// checkWalk: checks 3 to 6 on the walk, in the checker's order and words.
func (w *walked) checkWalk() []string {
	b := w.b
	var errs []string
	fs := make([]string, 0, len(w.faults))
	for f := range w.faults {
		fs = append(fs, f)
	}
	sort.Strings(fs)
	for _, f := range fs {
		errs = append(errs, fmt.Sprintf("%s: impossible state: %s", b.Name, f))
	}
	reached := map[int]bool{}
	for _, n := range w.nodes {
		reached[n.pid] = true
	}
	at := func(line int, format string, args ...any) {
		errs = append(errs, fmt.Sprintf("%s:%d: %s", b.Name, line, fmt.Sprintf(format, args...)))
	}
	for _, p := range b.Passages {
		if !reached[p.ID] {
			what := "an unreached passage"
			if p.End != "" {
				what = "an ending no way reaches"
			}
			at(p.Line, "passage %d: %s", p.ID, what)
			continue
		}
		for _, it := range p.Items {
			k := [2]int{p.ID, it.Line}
			if w.seenCond[k] && !w.seenTrue[k] {
				at(it.Line, "passage %d: this condition is never true on any way here", p.ID)
			}
		}
		for _, c := range p.Choices {
			if !w.seenTrue[[2]int{p.ID, c.Line}] {
				at(c.Line, "passage %d: this choice is never shown (its condition is never true)", p.ID)
			}
		}
	}
	absent := map[[2]int]bool{} // signs whose words stand in no text of their passage: told once above
	for _, p := range b.Passages {
		if p.End != "bad" && p.End != "mixed" {
			continue
		}
		for _, q := range b.Passages {
			if !slices.ContainsFunc(q.Choices, func(c Choice) bool { return c.To == p.ID }) {
				continue
			}
			var signs []Item
			for _, it := range q.Items {
				if it.Kind == "sign" {
					signs = append(signs, it)
				}
			}
			if len(signs) == 0 {
				at(q.Line, `passage %d: leads to the %s ending %d with no "sign:"`, q.ID, p.End, p.ID)
			}
			for _, s := range signs {
				ok := false
				for _, it := range q.Items {
					ok = ok || it.Kind == "text" && strings.Contains(strings.ToLower(it.Text), strings.ToLower(s.Text))
				}
				if !ok && !absent[[2]int{q.ID, s.Line}] {
					absent[[2]int{q.ID, s.Line}] = true
					at(s.Line, "passage %d: the sign's words do not stand in its text", q.ID)
				}
			}
		}
	}
	errs = append(errs, w.unseenSigns(absent)...)
	return append(errs, w.checkLoops()...)
}

// unseenSigns: check 6 on the walk. On every page that shows a choice to a bad or mixed ending, the paragraphs
// shown hold the words of each sign of its passage; a sign in a text whose condition fails on that way is not
// read. One fault per sign, with the first such page's state (the walk's order); signs whose words stand in no
// text at all are told by the check above.
func (w *walked) unseenSigns(absent map[[2]int]bool) []string {
	b := w.b
	type miss struct {
		pid, line int
		msg       string
	}
	seen := map[[2]int]bool{}
	var out []miss
	for _, n := range w.nodes {
		var end *Passage
		for _, ch := range n.choices {
			if e := b.Passage(ch.c.To); e.End == "bad" || e.End == "mixed" {
				end = e
				break
			}
		}
		if end == nil {
			continue
		}
		p := b.Passage(n.pid)
		for _, it := range p.Items {
			k := [2]int{p.ID, it.Line}
			if it.Kind != "sign" || absent[k] || seen[k] {
				continue
			}
			words := strings.ToLower(it.Text)
			if !slices.ContainsFunc(n.text, func(s string) bool { return strings.Contains(strings.ToLower(s), words) }) {
				seen[k] = true
				out = append(out, miss{p.ID, it.Line, fmt.Sprintf("%s:%d: passage %d: the sign's words are not shown on a way that offers the %s ending %d (state: %s)",
					b.Name, it.Line, p.ID, end.End, end.ID, b.showState(n.st))})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].pid != out[j].pid {
			return out[i].pid < out[j].pid
		}
		return out[i].line < out[j].line
	})
	errs := make([]string, len(out))
	for i, m := range out {
		errs[i] = m.msg
	}
	return errs
}

// checkLoops: a way that comes back to the same passage in the same state.
func (w *walked) checkLoops() []string {
	var errs []string
	colour := make([]int8, len(w.nodes))
	type frame struct{ node, next int }
	for root := range w.nodes {
		if colour[root] != 0 {
			continue
		}
		stack := []frame{{root, 0}}
		colour[root] = 1
		for len(stack) > 0 {
			f := &stack[len(stack)-1]
			chs := w.nodes[f.node].choices
			if f.next >= len(chs) {
				colour[f.node] = 2
				stack = stack[:len(stack)-1]
				continue
			}
			nk := chs[f.next].next
			f.next++
			if colour[nk] == 1 {
				w.cyclic = true
				errs = append(errs, fmt.Sprintf("%s: impossible state: a loop that changes nothing at passage %d", w.b.Name, w.nodes[nk].pid))
				continue
			}
			if colour[nk] == 0 {
				colour[nk] = 1
				stack = append(stack, frame{nk, 0})
			}
		}
	}
	return errs
}

func nodeWords(n *wnode) int {
	words := 0
	for _, t := range n.text {
		words += len(fields(t))
	}
	for _, c := range n.choices {
		words += len(fields(c.c.Text))
	}
	return words
}

// way: the ways from a node to one ending: how many, the fewest and most passages, the fewest and most words.
type way struct {
	cnt              *big.Int
	lo, hi, wlo, whi int
}

// ways counts, per ending, the ways from the start. Empty for a walk with a loop.
func (w *walked) ways() map[int]*way {
	if w.cyclic || len(w.nodes) == 0 {
		return map[int]*way{}
	}
	memo := make([]map[int]*way, len(w.nodes))
	var gof func(i int) map[int]*way
	gof = func(i int) map[int]*way {
		if memo[i] != nil {
			return memo[i]
		}
		n := w.nodes[i]
		wd := nodeWords(n)
		res := map[int]*way{}
		if w.b.Passage(n.pid).End != "" {
			res[n.pid] = &way{big.NewInt(1), 1, 1, wd, wd}
		}
		for _, c := range n.choices {
			for e, v := range gof(c.next) {
				r := res[e]
				if r == nil {
					r = &way{new(big.Int), 1000000000, 0, 1000000000, 0}
					res[e] = r
				}
				r.cnt.Add(r.cnt, v.cnt)
				r.lo, r.hi = min(r.lo, v.lo+1), max(r.hi, v.hi+1)
				r.wlo, r.whi = min(r.wlo, v.wlo+wd), max(r.whi, v.whi+wd)
			}
		}
		memo[i] = res
		return res
	}
	return gof(0)
}

// chances: per ending, the chance a reader who picks any shown choice with the same odds ends there. The sums
// run in the checker's order, so the numbers match to the last digit.
type chanceMap struct {
	keys []int
	v    map[int]float64
}

func (w *walked) chances() map[int]float64 {
	if w.cyclic || len(w.nodes) == 0 {
		return map[int]float64{}
	}
	memo := make([]*chanceMap, len(w.nodes))
	var gof func(i int) *chanceMap
	gof = func(i int) *chanceMap {
		if memo[i] != nil {
			return memo[i]
		}
		n := w.nodes[i]
		res := &chanceMap{v: map[int]float64{}}
		put := func(e int, x float64) {
			if _, ok := res.v[e]; !ok {
				res.keys = append(res.keys, e)
			}
			res.v[e] += x
		}
		if w.b.Passage(n.pid).End != "" {
			put(n.pid, 1.0)
		}
		k := float64(len(n.choices))
		for _, c := range n.choices {
			sub := gof(c.next)
			for _, e := range sub.keys {
				put(e, sub.v[e]/k)
			}
		}
		memo[i] = res
		return res
	}
	return gof(0).v
}

func sameGraph(books []*Book) (diffs []string, compared bool) {
	if len(books) < 2 {
		return nil, false
	}
	h0, p0 := books[0].signature()
	for _, b := range books[1:] {
		h1, p1 := b.signature()
		var diff []string
		if h0 != h1 {
			diff = append(diff, "the head (things, counts, flags, chapters, start or pack) differs")
		}
		var ids []int
		for id := range p0 {
			ids = append(ids, id)
		}
		for id := range p1 {
			if _, ok := p0[id]; !ok {
				ids = append(ids, id)
			}
		}
		sort.Ints(ids)
		for _, id := range ids {
			a0, ok0 := p0[id]
			a1, ok1 := p1[id]
			if !ok0 || !ok1 {
				diff = append(diff, fmt.Sprintf("passage %d stands in only one language", id))
				continue
			}
			if a0[0] != a1[0] || a0[1] != a1[1] {
				diff = append(diff, fmt.Sprintf("passage %d: the chapter or the ending kind differs", id))
			}
			if a0[2] != a1[2] {
				diff = append(diff, fmt.Sprintf(`passage %d: its conditions, effects, signs or "must:" lines differ`, id))
			}
			if a0[3] != a1[3] {
				diff = append(diff, fmt.Sprintf("passage %d: its choices differ (targets, conditions or effects)", id))
			}
		}
		for _, d := range diff {
			diffs = append(diffs, fmt.Sprintf("%s / %s: languages differ: %s", books[0].Name, b.Name, d))
		}
	}
	return diffs, true
}

// The screen words, read from helper/words_test.go, so both tests hold one list.
var screenRx = func() *regexp.Regexp {
	src, err := os.ReadFile("../../helper/words_test.go")
	if err != nil {
		panic(err)
	}
	m := regexp.MustCompile("var screenWords = regexp.MustCompile\\(`([^`]+)`\\)").FindSubmatch(src)
	if m == nil {
		panic("helper/words_test.go holds no screenWords")
	}
	return regexp.MustCompile(string(m[1]))
}()

var rxLetters = regexp.MustCompile(`[\p{L}\p{Nl}\p{No}]+`)

// words: check 9 over every line a reader can see: the head's title, pack name, things, count labels and words,
// chapter titles; each passage's ending title, text, signs and choices.
func (b *Book) words() []string {
	lang := b.Head["lang"]
	type line struct {
		pid  int
		head bool
		text string
	}
	var ls []line
	for _, k := range []string{"title", "packname"} {
		if v, ok := b.Head[k]; ok {
			ls = append(ls, line{0, true, v})
		}
	}
	for _, t := range b.Things {
		ls = append(ls, line{0, true, t.Word})
	}
	for _, c := range b.Counts {
		ls = append(ls, line{0, true, c.Label})
	}
	for _, c := range b.Counts {
		for _, w := range c.Words {
			ls = append(ls, line{0, true, w})
		}
	}
	for _, t := range b.Chapters {
		ls = append(ls, line{0, true, t})
	}
	for _, p := range b.Passages {
		ls = append(ls, line{p.ID, false, p.EndTitle})
		for _, it := range p.Items {
			ls = append(ls, line{p.ID, false, it.Text})
		}
		for _, c := range p.Choices {
			ls = append(ls, line{p.ID, false, c.Text})
		}
	}
	hits := map[string]bool{}
	for _, l := range ls {
		at := "the head"
		if !l.head {
			at = fmt.Sprintf("passage %d", l.pid)
		}
		if screenRx.MatchString(l.text) {
			hits[fmt.Sprintf("%s: a screen word (helper/words_test.go) in %s", b.Name, at)] = true
		}
		for _, w := range rxLetters.FindAllString(strings.ToLower(l.text), -1) {
			if (lang == "de" || lang == "en") && wordlists.Barred(lang, w) {
				hits[fmt.Sprintf("%s: a word the rude list bars in %s", b.Name, at)] = true
			}
			if (lang == "de" || lang == "en") && wordlists.Denied(lang, w) {
				hits[fmt.Sprintf("%s: a word the deny list holds in %s", b.Name, at)] = true
			}
		}
	}
	out := make([]string, 0, len(hits))
	for h := range hits {
		out = append(out, h)
	}
	sort.Strings(out)
	return out
}

// The page bound, measured on the tablet's page (docs/story-format.md, check 8): story text in Source Serif 4
// at 44 px, one line 73 px. Upright the text is 1400 px wide and holds 18 lines above four one-line choices; on
// its side it is 1300 px wide and holds 19 lines, the choices in the right column. cpl: the fewest characters a
// full line held, so the estimate errs long. A paragraph gap is 0.36 of a line, a chapter or ending title 1.3.
var bound = []struct {
	side       string
	lines, cpl int
}{{"upright", 18, 56}, {"side", 19, 50}}

var choiceCPL = map[string]int{"upright": 60, "side": 26}

const (
	choiceLine = 0.6  // an extra choice line upright, in text lines
	choiceFree = 1.8  // a choice fewer than four upright gives back this many text lines
	sideColumn = 1259 // px for the choices in the right column on its side
	wpm        = 130  // words a minute a fourth-grader reads
)

func estLines(paras []string, cpl int) float64 {
	total := 0
	for _, t := range paras {
		n, cur := 1, 0
		for _, w := range fields(t) {
			lw := utf8.RuneCountInString(w)
			if cur > 0 && cur+1+lw > cpl {
				n++
				cur = lw
			} else {
				if cur > 0 {
					cur++
				}
				cur += lw
			}
		}
		total += n
	}
	return float64(total) + float64(max(0, len(paras)-1))*0.36
}

type fit struct {
	pid         int
	side        string
	lines, room float64
}

// pageFit: check 8. The worst page of each passage on each side, the faults (more than four choices) and the
// warnings of the estimate (a page or a right column too long); the page test decides those.
func (w *walked) pageFit() (map[[2]string]fit, []string, []string) {
	b := w.b
	worst := map[[2]string]fit{}
	faults, warns := map[string]bool{}, map[string]bool{}
	for _, n := range w.nodes {
		p := b.Passage(n.pid)
		titled := 0.0
		if p.HasChapter || p.End != "" {
			titled = 1.3
		}
		var choices []string
		for _, c := range n.choices {
			choices = append(choices, c.c.Text)
		}
		for _, bd := range bound {
			lines := estLines(n.text, bd.cpl) + titled
			var room float64
			if bd.side == "upright" {
				extra := 0.0
				for _, c := range choices {
					extra += estLines([]string{c}, choiceCPL[bd.side]) - 1
				}
				room = float64(bd.lines) - extra*choiceLine + float64(4-len(choices))*choiceFree
			} else {
				room = float64(bd.lines)
				col := 0.0
				for _, c := range choices {
					col += max(96, 43*estLines([]string{c}, choiceCPL[bd.side])+32)
				}
				col += float64(20 * max(0, len(choices)-1))
				if col > sideColumn {
					warns[fmt.Sprintf("%s: passage %d: its choices do not fit the right column on its side", b.Name, p.ID)] = true
				}
			}
			if len(choices) > 4 {
				faults[fmt.Sprintf("%s: passage %d: more than four choices shown at once", b.Name, p.ID)] = true
			}
			key := [2]string{fmt.Sprint(n.pid), bd.side}
			if old, ok := worst[key]; !ok || lines-room > old.lines-old.room {
				worst[key] = fit{n.pid, bd.side, lines, room}
			}
		}
	}
	for _, f := range worst {
		if f.lines > f.room {
			warns[fmt.Sprintf("%s: passage %d is too long for one page %s: about %.1f lines, room for %.1f", b.Name, f.pid, f.side, f.lines, f.room)] = true
		}
	}
	sorted := func(m map[string]bool) []string {
		out := make([]string, 0, len(m))
		for f := range m {
			out = append(out, f)
		}
		sort.Strings(out)
		return out
	}
	return worst, sorted(faults), sorted(warns)
}

// tightest: the pages with the least room left, as the checker sorts them.
func tightest(worst map[[2]string]fit, n int) []fit {
	var fs []fit
	for _, f := range worst {
		fs = append(fs, f)
	}
	sort.Slice(fs, func(i, j int) bool {
		a, b := fs[i], fs[j]
		if da, db := a.lines-a.room, b.lines-b.room; da != db {
			return da > db
		}
		if a.pid != b.pid {
			return a.pid > b.pid
		}
		if a.side != b.side {
			return a.side > b.side
		}
		if a.lines != b.lines {
			return a.lines > b.lines
		}
		return a.room > b.room
	})
	return fs[:min(n, len(fs))]
}

type storyFile struct {
	name string
	data []byte
}

// checked: the story files of one book read and checked, and what the report shows.
type checked struct {
	books    []*Book
	walks    []*walked // nil where the walk did not run (a fault of check 1 or 2)
	errors   []string
	warnings []string // check 8's estimate: the page test decides
	out      strings.Builder
}

// checkBook runs the ten checks over the files of one book (German first) and writes the report in the
// checker's form.
func checkBook(files []storyFile) *checked {
	c := &checked{}
	for _, f := range files {
		b := Parse(f.name, f.data)
		b.CheckIDs()
		var w *walked
		if len(b.Errors) == 0 {
			w = b.walk()
			b.Errors = append(b.Errors, w.checkWalk()...)
		}
		c.books = append(c.books, b)
		c.walks = append(c.walks, w)
		c.errors = append(c.errors, b.Errors...)
	}
	o := &c.out
	o.WriteString("== Books\n")
	for i, b := range c.books {
		var ends []string
		choices := 0
		for _, p := range b.Passages {
			if p.End != "" {
				ends = append(ends, fmt.Sprintf("%d %s", p.ID, p.End))
			}
			choices += len(p.Choices)
		}
		nodes := 0
		if c.walks[i] != nil {
			nodes = len(c.walks[i].nodes)
		}
		fmt.Fprintf(o, "%s: %d passages, %d endings (%s), %d reachable pages (a passage with one state), %d choices\n",
			b.Name, len(b.Passages), len(ends), strings.Join(ends, ", "), nodes, choices)
	}
	o.WriteString("== Same graph in both languages\n")
	if diffs, ok := sameGraph(c.books); ok {
		c.errors = append(c.errors, diffs...)
		if len(diffs) == 0 {
			o.WriteString("same\n")
		} else {
			fmt.Fprintf(o, "%d differences\n", len(diffs))
		}
	}
	o.WriteString("== Words (rude list, deny list, screen words)\n")
	var wh []string
	for _, b := range c.books {
		wh = append(wh, b.words()...)
	}
	c.errors = append(c.errors, wh...)
	if len(wh) == 0 {
		o.WriteString("none\n")
	} else {
		fmt.Fprintf(o, "%d hits\n", len(wh))
	}
	o.WriteString("== Page fit (estimate from the measured bound; the page test renders every page)\n")
	for i, b := range c.books {
		w := c.walks[i]
		if w == nil {
			continue
		}
		worst, faults, warns := w.pageFit()
		c.errors = append(c.errors, faults...)
		c.warnings = append(c.warnings, warns...)
		var parts []string
		for _, f := range tightest(worst, 3) {
			parts = append(parts, fmt.Sprintf("%d %s %.1f/%.1f lines", f.pid, f.side, f.lines, f.room))
		}
		fmt.Fprintf(o, "%s: tightest pages: %s\n", b.Name, strings.Join(parts, "; "))
		for _, wn := range warns {
			fmt.Fprintf(o, "warning: %s (the page test decides)\n", wn)
		}
	}
	fmt.Fprintf(o, "== Ways to each ending (passages read; minutes at %d words a minute, choices read too)\n", wpm)
	for i, b := range c.books {
		w := c.walks[i]
		if w == nil {
			continue
		}
		ws := w.ways()
		if len(ws) == 0 {
			fmt.Fprintf(o, "%s: not counted (errors above)\n", b.Name)
			c.errors = append(c.errors, fmt.Sprintf("%s: the ways to the endings cannot be counted", b.Name))
			continue
		}
		total := new(big.Int)
		var es []int
		for e, v := range ws {
			total.Add(total, v.cnt)
			es = append(es, e)
		}
		sort.Ints(es)
		fmt.Fprintf(o, "%s: %s ways in all\n", b.Name, total)
		ch := w.chances()
		fmt.Fprintf(o, "  %-34s %-6s %7s %6s %7s %9s %9s\n", "ending", "kind", "ways", "share", "random", "passages", "minutes")
		for _, e := range es {
			v, p := ws[e], b.Passage(e)
			share, _ := new(big.Rat).SetFrac(new(big.Int).Mul(big.NewInt(100), v.cnt), total).Float64()
			fmt.Fprintf(o, "  %-34s %-6s %7s %5.1f%% %6.1f%% %4d-%-4d %4.1f-%-4.1f\n", fmt.Sprintf("%d %s", e, p.EndTitle), p.End,
				v.cnt, share, 100*ch[e], v.lo, v.hi, float64(v.wlo)/wpm, float64(v.whi)/wpm)
		}
		o.WriteString("  (share: of all ways; random: the chance for a reader who picks any shown choice with the same odds)\n")
	}
	o.WriteString("== Errors\n")
	for _, e := range c.errors {
		o.WriteString(e + "\n")
	}
	fmt.Fprintf(o, "%d errors\n", len(c.errors))
	return c
}

// checkOf names the check a fault belongs to (the list at the top of this file).
func checkOf(msg string) int {
	has := func(parts ...string) bool {
		for _, p := range parts {
			if strings.Contains(msg, p) {
				return true
			}
		}
		return false
	}
	switch {
	case has("a choice to nowhere"):
		return 2
	case has("an unreached passage", "an ending no way reaches"):
		return 3
	case has("no choice and no ending", "a dead end"):
		return 4
	case has("impossible state", `"must:" on line`, "never true", "never shown"):
		return 5
	case has(`with no "sign:"`, "the sign's words"):
		return 6
	case has("languages differ"):
		return 7
	case has("too long for one page", "the right column", "more than four choices"):
		return 8
	case has("rude list", "deny list", "a screen word"):
		return 9
	case has("cannot be counted"):
		return 10
	}
	return 1
}

func checksOf(errs []string) []int {
	var out []int
	for _, e := range errs {
		if c := checkOf(e); !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	sort.Ints(out)
	return out
}

// storyBooks: every story file of a folder, grouped by book, German first. A file that is not named
// <book>.<de|en>.story, or a book without both languages, is a fault.
func storyBooks(t *testing.T, read func(string) ([]byte, error), names []string) (map[string][]storyFile, []string) {
	books := map[string][]storyFile{}
	var faults []string
	for _, name := range names {
		id, _, ok := splitName(name)
		if !ok {
			faults = append(faults, name+": a story file is named <book>.de.story or <book>.en.story (small letters, digits and dashes)")
			continue
		}
		data, err := read(name)
		if err != nil {
			t.Fatal(err)
		}
		books[id] = append(books[id], storyFile{name, data})
	}
	for id, fs := range books {
		sort.Slice(fs, func(i, j int) bool { return fs[i].name < fs[j].name })
		if len(fs) != 2 {
			faults = append(faults, id+": a book needs a German and an English file")
		}
	}
	return books, faults
}

func shippedBooks(t *testing.T) map[string][]storyFile {
	t.Helper()
	ents, err := storyFS.ReadDir("story")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range ents {
		names = append(names, e.Name())
	}
	books, faults := storyBooks(t, func(n string) ([]byte, error) { return storyFS.ReadFile(path.Join("story", n)) }, names)
	for _, f := range faults {
		t.Error(f)
	}
	if len(books) == 0 {
		t.Fatal("story/ holds no book")
	}
	return books
}

// TestStoryChecks: every book in story/ passes all ten checks, and the game offers it.
func TestStoryChecks(t *testing.T) {
	for id, files := range shippedBooks(t) {
		c := checkBook(files)
		for _, e := range c.errors {
			t.Errorf("check %d: %s", checkOf(e), e)
		}
		if volAt[id] == nil {
			t.Errorf("%s: the game does not offer the book", id)
		}
	}
	if len(volumes) != len(shippedBooks(t)) {
		t.Errorf("%d books offered, %d in story/", len(volumes), len(shippedBooks(t)))
	}
}

// TestStoryReport prints the checks' report of every book in story/ in the checker's form:
//
//	go test -run TestStoryReport -v ./games/gamebook/
func TestStoryReport(t *testing.T) {
	books := shippedBooks(t)
	var ids []string
	for id := range books {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		c := checkBook(books[id])
		fmt.Print(c.out.String())
	}
}

// The trial book in testdata/: 33 passages, 19,516 pages, 182,394 ways, as the checker counted them.
func trial(t *testing.T) (de, en string) {
	t.Helper()
	d, err1 := os.ReadFile("testdata/over-the-pass.de.story")
	e, err2 := os.ReadFile("testdata/over-the-pass.en.story")
	if err1 != nil || err2 != nil {
		t.Fatal(err1, err2)
	}
	return string(d), string(e)
}

func trialFiles(de, en string) []storyFile {
	return []storyFile{{"over-the-pass.de.story", []byte(de)}, {"over-the-pass.en.story", []byte(en)}}
}

func TestStoryTrialCounts(t *testing.T) {
	de, en := trial(t)
	c := checkBook(trialFiles(de, en))
	if len(c.errors) > 0 {
		t.Fatalf("the trial book: %q", c.errors)
	}
	for i, w := range c.walks {
		ws, total := w.ways(), new(big.Int)
		for _, v := range ws {
			total.Add(total, v.cnt)
		}
		if len(c.books[i].Passages) != 33 || len(w.nodes) != 19516 || total.Int64() != 182394 {
			t.Errorf("%s: %d passages, %d pages, %s ways; the checker: 33, 19516, 182394", c.books[i].Name, len(c.books[i].Passages), len(w.nodes), total)
		}
		want := map[int][5]int64{13: {33, 5, 8}, 29: {3516, 11, 17}, 30: {8505, 11, 18}, 33: {170340, 12, 20}}
		for e, x := range want {
			if v := ws[e]; v == nil || v.cnt.Int64() != x[0] || int64(v.lo) != x[1] || int64(v.hi) != x[2] {
				t.Errorf("%s: ending %d: %+v, want %v", c.books[i].Name, e, v, x)
			}
		}
	}
	if !strings.Contains(c.out.String(), "  13 Ins Wasser                      bad         33   0.0%   12.6%    5-8     3.6-6.2 \n") {
		t.Errorf("the ways part differs from the checker's:\n%s", c.out.String())
	}
}

func sub(t *testing.T, text, a, b string) string {
	t.Helper()
	if strings.Count(text, a) != 1 {
		t.Fatalf("%q stands %d times", a, strings.Count(text, a))
	}
	return strings.Replace(text, a, b, 1)
}

// The breaks of the trial: each fails by its own check and no other, with the checker's words. The third, a
// passage too long, gives check 8's two warnings and no error: the page test decides the page fit.
func TestStoryBreaks(t *testing.T) {
	de, en := trial(t)
	long := strings.Repeat("Oma erzählt noch lange von früher. Sie erzählt von dem Winter, in dem der Schnee bis zu den Fenstern lag, "+
		"von der Kuh, die über den Zaun sprang, und von ihrem ersten Weg über den Pass, als sie so alt war wie du. "+
		"Damals gab es die Fähre noch nicht, und man musste über eine Furt waten. Das Wasser war so kalt, dass sie "+
		"bis heute davon träumt. Sie erzählt auch von Tamos Mutter, die die Hütte vor ihr geführt hat, und von den "+
		"Wintern, in denen die Hütte ganz zugeschneit war. ", 2)
	cases := []struct {
		name   string
		de, en string
		checks []int
		want   []string
		warns  []string
	}{
		{"1 choice to nowhere",
			sub(t, de, "> 17 | Steig die Stufen hinauf.", "> 71 | Steig die Stufen hinauf."),
			sub(t, en, "> 17 | Climb the steps.", "> 71 | Climb the steps."),
			[]int{2}, []string{
				"over-the-pass.de.story:193: passage 16: a choice to nowhere (passage 71 does not exist)",
				"over-the-pass.en.story:193: passage 16: a choice to nowhere (passage 71 does not exist)"}, nil},
		{"2 unreached passage",
			de + "\n== 34\nEin Raum, zu dem kein Weg führt.\n> 25 | Geh zur Hütte.\n",
			en + "\n== 34\nA room no way leads to.\n> 25 | Go to the hut.\n",
			[]int{3}, []string{
				"over-the-pass.de.story:362: passage 34: an unreached passage",
				"over-the-pass.en.story:362: passage 34: an unreached passage"}, nil},
		{"3 passage too long",
			sub(t, de, "Sie faltet die Karte zusammen.", long+"\n\nSie faltet die Karte zusammen."),
			en,
			nil, nil, []string{
				"over-the-pass.de.story: passage 2 is too long for one page side: about 37.8 lines, room for 19.0",
				"over-the-pass.de.story: passage 2 is too long for one page upright: about 33.8 lines, room for 21.6"}},
		{"4 condition on an impossible thing",
			sub(t, sub(t, de, "flag cairn\n", "flag cairn\nflag owl\n"), "Pip legt dir den Kopf aufs Knie.", "? flag owl | Eine Eule sieht dir zu.\nPip legt dir den Kopf aufs Knie."),
			sub(t, sub(t, en, "flag cairn\n", "flag cairn\nflag owl\n"), "Pip lays his head on your knee.", "? flag owl | An owl is watching you.\nPip lays his head on your knee."),
			[]int{1}, []string{
				`over-the-pass.de.story:267: passage 24: condition on the flag "owl", which no passage or choice sets`,
				`over-the-pass.en.story:267: passage 24: condition on the flag "owl", which no passage or choice sets`}, nil},
		// Passage 24's only way in is the choice the break hides: it is unreached as well (check 3).
		{"6 condition never true",
			sub(t, de, "> 24 | Kletter auf den Felsen", "> 24 ? time >= 12 | Kletter auf den Felsen"),
			sub(t, en, "> 24 | Climb onto the rock", "> 24 ? time >= 12 | Climb onto the rock"),
			[]int{3, 5}, []string{
				"over-the-pass.de.story:248: passage 22: this choice is never shown (its condition is never true)",
				"over-the-pass.de.story:260: passage 24: an unreached passage",
				"over-the-pass.de.story:303: passage 27: this condition is never true on any way here",
				"over-the-pass.en.story:248: passage 22: this choice is never shown (its condition is never true)",
				"over-the-pass.en.story:260: passage 24: an unreached passage",
				"over-the-pass.en.story:303: passage 27: this condition is never true on any way here"}, nil},
		// Not one of the trial's breaks: check 6 had no case, and with its "no sign" branch gone the tests passed.
		{"7 no sign before a bad ending",
			sub(t, de, "sign: Auf nassem Holz rennt man nicht\n", ""),
			sub(t, en, "sign: Never run on wet wood\n", ""),
			[]int{6}, []string{
				`over-the-pass.de.story:148: passage 12: leads to the bad ending 13 with no "sign:"`,
				`over-the-pass.en.story:148: passage 12: leads to the bad ending 13 with no "sign:"`}, nil},
		{"5 languages differ",
			de,
			sub(t, en, "> 7 ? has rope | Tie the rope", "> 8 ? has rope | Tie the rope"),
			[]int{7}, []string{
				"over-the-pass.de.story / over-the-pass.en.story: languages differ: passage 6: its choices differ (targets, conditions or effects)"}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := checkBook(trialFiles(tc.de, tc.en))
			if got := checksOf(c.errors); !slices.Equal(got, tc.checks) {
				t.Errorf("fails by checks %v, want %v: %q", got, tc.checks, c.errors)
			}
			if !slices.Equal(c.errors, tc.want) {
				t.Errorf("faults\n%s\nwant\n%s", strings.Join(c.errors, "\n"), strings.Join(tc.want, "\n"))
			}
			if !slices.Equal(c.warnings, tc.warns) {
				t.Errorf("warnings\n%s\nwant\n%s", strings.Join(c.warnings, "\n"), strings.Join(tc.warns, "\n"))
			}
			for _, w := range tc.warns {
				if !strings.Contains(c.out.String(), "warning: "+w+" (the page test decides)\n") {
					t.Errorf("the report lacks the warning %q", w)
				}
			}
		})
	}
}

// Faults the breaks do not reach: the walk's own faults, signs, words, the page's column (a warning), the loop.
func TestStoryWalkFaults(t *testing.T) {
	book := func(body string) []string {
		c := checkBook([]storyFile{{"x.en.story", []byte(testHead + body)}})
		return append(c.errors, c.warnings...)
	}
	cases := []struct {
		body  string
		check int
		want  string
	}{
		{"== 1 chapter 1\n> 2 ! take rope | a\n> 2 | b\n== 2\n> 3 ! take rope | c\n> 3 ? lacks rope | d\n== 3 end good: G\n", 5,
			"x.en.story: impossible state: choice on line 21 of passage 2: takes the rope, which the pack already holds"},
		{"== 1 chapter 1\n> 2 ! time -1 | a\n== 2 end good: G\n", 5,
			"x.en.story: impossible state: choice on line 18 of passage 1: time becomes 0, outside 1..3"},
		{"== 1 chapter 1\nmust: has rope\n> 2 | a\n== 2 end good: G\n", 5,
			`x.en.story: impossible state: passage 1: the writer's "must:" on line 18 fails on a way here`},
		{"== 1 chapter 1\n> 2 ? has rope | a\n> 3 ! take rope | b\n== 2 end good: G\n== 3\n> 2 ? lacks rope | c\n", 4,
			"x.en.story: impossible state: passage 3: a dead end, no choice can be taken (state: rope time=1 moss=2 pip=1)"},
		{"== 1 chapter 1\n> 2 | a\n== 2\n> 1 | b\n> 3 | c\n== 3 end good: G\n", 5,
			"x.en.story: impossible state: a loop that changes nothing at passage 1"},
		{"== 1 chapter 1\n> 2 | a\n> 3 | b\n== 2 end bad: B\n== 3 end good: G\n", 6,
			`x.en.story:17: passage 1: leads to the bad ending 2 with no "sign:"`},
		{"== 1 chapter 1\nsign: dark water\nThe river runs.\n> 2 | a\n> 3 | b\n== 2 end mixed: B\n== 3 end good: G\n", 6,
			"x.en.story:18: passage 1: the sign's words do not stand in its text"},
		{"== 1 chapter 1\nThe bot waits.\n> 2 | a\n== 2 end good: G\n", 9,
			"x.en.story: a screen word (helper/words_test.go) in passage 1"},
		{"== 1 chapter 1\n> 2 | a\n> 2 | b\n> 2 | c\n> 2 | d\n> 2 | e\n== 2 end good: G\n", 8,
			"x.en.story: passage 1: more than four choices shown at once"},
		{"== 1 chapter 1\n" + strings.Repeat("> 2 | "+strings.Repeat("a long way round the hill ", 8)+"\n", 4) + "== 2 end good: G\n", 8,
			"x.en.story: passage 1: its choices do not fit the right column on its side"},
	}
	for _, c := range cases {
		errs := book(c.body)
		if !slices.Contains(errs, c.want) {
			t.Errorf("%q: faults %q, want %q", c.body, errs, c.want)
		}
		if got := checksOf(errs); !slices.Contains(got, c.check) || checkOf(c.want) != c.check {
			t.Errorf("%q: checks %v, want %d", c.body, got, c.check)
		}
	}
}

// A word of the rude or deny list is named by its list and passage, never by itself.
func TestStoryWordsNameNoWord(t *testing.T) {
	var rude, deny string
	for _, s := range wordlists.Stems("en") {
		if s.Kind == wordlists.Whole && rxLetters.FindString(s.Text) == s.Text && wordlists.Barred("en", s.Text) {
			rude = s.Text
			break
		}
	}
	for _, w := range wordlists.Deny("en") {
		if rxLetters.FindString(w) == w && w == strings.ToLower(w) && !wordlists.Barred("en", w) {
			deny = w
			break
		}
	}
	if rude == "" || deny == "" {
		t.Fatal("no word to test with")
	}
	errs := checkBook([]storyFile{{"x.en.story", []byte(testHead + "== 1 chapter 1\nA " + rude + " here.\n> 2 | A " + deny + " there.\n== 2 end good: G\n")}}).errors
	want := []string{"x.en.story: a word the deny list holds in passage 1", "x.en.story: a word the rude list bars in passage 1"}
	for _, w := range want {
		if !slices.Contains(errs, w) {
			t.Errorf("faults %d, want %q", len(errs), w)
		}
	}
	for _, e := range errs {
		if strings.Contains(strings.ToLower(e), rude) || strings.Contains(strings.ToLower(e), deny) {
			t.Error("a fault names the word itself")
		}
	}
}

// TestStoryWalkTime: the walk of every book in story/ ends within 60 seconds, and so does a book of 132
// passages made of four copies of the trial in a row (each copy starts again with the start state).
func TestStoryWalkTime(t *testing.T) {
	for id, files := range shippedBooks(t) {
		b := Parse(files[0].name, files[0].data)
		start := time.Now()
		w := b.walk()
		took := time.Since(start)
		t.Logf("%s: %d passages, %d pages walked in %v", id, len(b.Passages), len(w.nodes), took.Round(time.Millisecond))
		if took > 60*time.Second {
			t.Errorf("%s: the walk took %v", id, took)
		}
	}
	de, _ := trial(t)
	long := chain(t, de, 4)
	b := Parse("chain.de.story", []byte(long))
	b.CheckIDs()
	if len(b.Errors) > 0 {
		t.Fatalf("the chained book: %q", b.Errors[:min(5, len(b.Errors))])
	}
	start := time.Now()
	w := b.walk()
	ws := w.ways()
	took := time.Since(start)
	t.Logf("four trials in a row: %d passages, %d pages, %d endings, walked and counted in %v (%.1f µs a page)",
		len(b.Passages), len(w.nodes), len(ws), took.Round(time.Millisecond), float64(took.Microseconds())/float64(len(w.nodes)))
	if took > 60*time.Second || len(w.nodes) < 4*19516 {
		t.Errorf("%d pages in %v", len(w.nodes), took)
	}
}

// chain: n copies of a book in a row. The open ending 33 of each copy but the last becomes a passage that puts
// the start state back and leads to the next copy's start; copy k numbers its passages from 100*k.
func chain(t *testing.T, text string, n int) string {
	b := Parse("x.de.story", []byte(text))
	head, body, _ := strings.Cut(text, "\n== 1 chapter 1\n")
	body = "== 1 chapter 1\n" + body
	var reset []string
	for _, th := range b.Things {
		reset = append(reset, fmt.Sprintf("? has %s ! drop %s", th.ID, th.ID))
	}
	var un, cs []string
	for _, f := range b.Flags {
		un = append(un, "unflag "+f)
	}
	for _, c := range b.Counts {
		cs = append(cs, fmt.Sprintf("%s =%d", c.ID, c.Start))
	}
	reset = append(reset, "! "+strings.Join(un, ", "), "! "+strings.Join(cs, ", "))
	rxNum := regexp.MustCompile(`(?m)^(==|>) (\d+)`)
	var sb strings.Builder
	sb.WriteString(head + "\n")
	for k := range n {
		part := rxNum.ReplaceAllStringFunc(body, func(s string) string {
			var mark string
			var id int
			fmt.Sscanf(s, "%s %d", &mark, &id)
			return fmt.Sprintf("%s %d", mark, id+100*k)
		})
		if k < n-1 {
			endLine := regexp.MustCompile(`(?m)^== ` + fmt.Sprint(33+100*k) + ` end open: .*$`)
			if !endLine.MatchString(part) {
				t.Fatal("the trial's ending 33 is gone")
			}
			part = endLine.ReplaceAllString(part, fmt.Sprintf("== %d", 33+100*k))
			part = strings.TrimRight(part, "\n") + "\n" + strings.Join(reset, "\n") + fmt.Sprintf("\n> %d | Weiter.\n", 1+100*(k+1))
		}
		sb.WriteString(part + "\n")
	}
	return sb.String()
}

// A sign every reader sees (check 6): the sign's words stand only in a text shown after "Look."; a reader who
// did not look is offered the bad ending without them. The book fails by check 6 alone; with the words in a
// plain paragraph it passes.
func TestStorySignSeen(t *testing.T) {
	body := `== 1 chapter 1
Start.
> 2 ! flag seen | Look.
> 2 | Do not look.

== 2
sign: the ice is thin
? flag seen | You see that the ice is thin.
A lake.
> 3 | Cross.
> 4 | Go round.

== 3 end bad: In the lake
In.

== 4 end good: G
G.
`
	c := checkBook([]storyFile{{"x.en.story", []byte(testHead + body)}})
	want := []string{"x.en.story:23: passage 2: the sign's words are not shown on a way that offers the bad ending 3 (state: time=1 moss=2 pip=1)"}
	if !slices.Equal(c.errors, want) || !slices.Equal(checksOf(c.errors), []int{6}) {
		t.Fatalf("faults %q, want %q", c.errors, want)
	}
	seen := strings.Replace(body, "A lake.", "A lake. The ice is thin.", 1)
	if c := checkBook([]storyFile{{"x.en.story", []byte(testHead + seen)}}); len(c.errors) > 0 {
		t.Fatalf("the sign in a plain paragraph: %q", c.errors)
	}
	// a choice to the ending that is shown only after looking needs no sign on the other way
	only := strings.Replace(body, "> 3 | Cross.", "> 3 ? flag seen | Cross.", 1)
	if c := checkBook([]storyFile{{"x.en.story", []byte(testHead + only)}}); len(c.errors) > 0 {
		t.Fatalf("the ending offered only with the sign shown: %q", c.errors)
	}
}

// Check 8: five choices on a page are an error; a right column that the estimate finds too long only warns.
func TestStoryPageFitGrades(t *testing.T) {
	five := checkBook([]storyFile{{"x.en.story", []byte(testHead + "== 1 chapter 1\n> 2 | a\n> 2 | b\n> 2 | c\n> 2 | d\n> 2 | e\n== 2 end good: G\n")}})
	if !slices.Equal(five.errors, []string{"x.en.story: passage 1: more than four choices shown at once"}) || len(five.warnings) > 0 {
		t.Fatalf("five choices: errors %q, warnings %q", five.errors, five.warnings)
	}
	col := checkBook([]storyFile{{"x.en.story", []byte(testHead + "== 1 chapter 1\n" + strings.Repeat("> 2 | "+strings.Repeat("a long way round the hill ", 8)+"\n", 4) + "== 2 end good: G\n")}})
	if len(col.errors) > 0 || !slices.Equal(col.warnings, []string{"x.en.story: passage 1: its choices do not fit the right column on its side"}) {
		t.Fatalf("a long column: errors %q, warnings %q", col.errors, col.warnings)
	}
	// the estimate counts a chapter's title on every chapter's first page, chapter 0 too
	zero := func(ch string) float64 {
		c := checkBook([]storyFile{{"x.en.story", []byte(strings.Replace(testHead, "chapter 1: One", "chapter 0: Zero\nchapter 1: One", 1) +
			"== 1" + ch + "\nA.\n> 2 | a\n== 2 chapter 1\nB.\n> 3 | b\n== 3 end good: G\nC.\n")}})
		worst, _, _ := c.walks[0].pageFit()
		return worst[[2]string{"1", "upright"}].lines
	}
	if with, without := zero(" chapter 0"), zero(""); with-without < 1.29 || with-without > 1.31 {
		t.Fatalf("chapter 0's title: %.2f lines with it, %.2f without", with, without)
	}
}
