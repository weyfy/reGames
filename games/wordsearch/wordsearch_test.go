package wordsearch

import (
	"encoding/json"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"gamespaper/games/numsquare"
	"gamespaper/games/wordlists"
	"gamespaper/games/wordtree"
	"gamespaper/kit"
)

func newOf(t testing.TB, opts string, seed uint64) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 1))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func save(g *state) string { b, _ := g.Save(); return string(b) }

func act(g *state, s string) error { return g.Act(json.RawMessage(s)) }

func mark(a, b int) string { return `{"mark":[` + strconv.Itoa(a) + `,` + strconv.Itoa(b) + `]}` }

// lines: every straight line of the square in all eight directions, as text, with the cells of its letters.
func lines(grid []rune, n int) (texts []string, cells [][]int) {
	for start := range grid {
		for dir := range 8 {
			x, y := start%n, start/n
			// Only lines that begin at the edge they come from: the line is the longest one in that direction.
			if px, py := x-steps[dir][0], y-steps[dir][1]; px >= 0 && px < n && py >= 0 && py < n {
				continue
			}
			var b []rune
			var cs []int
			for x >= 0 && x < n && y >= 0 && y < n {
				b = append(b, grid[y*n+x])
				cs = append(cs, y*n+x)
				x, y = x+steps[dir][0], y+steps[dir][1]
			}
			texts, cells = append(texts, string(b)), append(cells, cs)
		}
	}
	return texts, cells
}

// everyday: the everyday words by length, read straight from the lists (ß written ss).
func everyday(lang string) map[int]map[string]bool {
	out := map[int]map[string]bool{}
	for _, w := range wordlists.Words(lang, 2, 40) {
		if w, ok := wordtree.Normal(lang, w); ok {
			if out[wordtree.Len(w)] == nil {
				out[wordtree.Len(w)] = map[string]bool{}
			}
			out[wordtree.Len(w)][w] = true
		}
	}
	return out
}

// TestPuzzles: 300 puzzles a level and language. The square has the level's size and number of words; each
// listed word stands in it exactly once, in a direction of the level, sharing letters only at Strong; no other
// everyday word of a listed length stands in it; no rude stem stands in it in any direction; and each word is
// found by a mark from its first to its last letter and the other way round (a drag and two taps send the same).
func TestPuzzles(t *testing.T) {
	n := 300
	if testing.Short() {
		n = 20
	}
	for _, lang := range []string{"de", "en"} {
		words := everyday(lang)
		var stems []string
		for _, s := range wordlists.Stems(lang) {
			stems = append(stems, strings.ReplaceAll(s.Text, "ß", "ss"))
		}
		for lv := 1; lv <= Levels; lv++ {
			L := levels[lv]
			t0 := time.Now()
			slowest := time.Duration(0)
			shared := 0
			for s := range n {
				t1 := time.Now()
				g := newOf(t, `{"lang":"`+lang+`","level":`+strconv.Itoa(lv)+`}`, uint64(s))
				slowest = max(slowest, time.Since(t1))
				size := L.size
				if len(g.cells) != size*size || len(g.Words) != L.words {
					t.Fatalf("%s level %d seed %d: %d cells, %d words", lang, lv, s, len(g.cells), len(g.Words))
				}
				texts, cells := lines(g.cells, size)
				lens := map[int]bool{}
				for _, w := range g.Words {
					lens[wordtree.Len(w)] = true
				}
				// Each listed word exactly once, read along every line in both senses.
				count := map[string]int{}
				at := map[string][]int{}
				for i, tx := range texts {
					rs := []rune(tx)
					for a := range rs {
						for b := a + 3; b <= len(rs); b++ {
							w := string(rs[a:b])
							k := b - a
							if !lens[k] || !words[k][w] {
								continue
							}
							count[w]++
							at[w] = []int{cells[i][a], cells[i][b-1]}
						}
					}
					for _, st := range stems {
						if strings.Contains(tx, st) {
							t.Fatalf("%s level %d seed %d: a rude stem stands in the square", lang, lv, s)
						}
					}
				}
				used := map[int]int{}
				for i, w := range g.Words {
					if count[w] != 1 || !slices.Contains(L.dirs, g.places[i].dir) {
						t.Fatalf("%s level %d seed %d: %q stands %d times, direction %d", lang, lv, s, w, count[w], g.places[i].dir)
					}
					for _, c := range g.places[i].cells(size) {
						used[c]++
					}
				}
				for w, k := range count {
					if !slices.Contains(g.Words, w) {
						t.Fatalf("%s level %d seed %d: the unlisted word %q stands %d times", lang, lv, s, w, k)
					}
				}
				for _, k := range used {
					if k > 1 {
						if !L.share {
							t.Fatalf("%s level %d seed %d: words share a letter", lang, lv, s)
						}
						shared++
					}
				}
				// Marks: the first word the other way round, the rest from first to last letter.
				for i, w := range g.Words {
					a, b := at[w][0], at[w][1]
					if i == 0 {
						a, b = b, a
					}
					if err := act(g, mark(a, b)); err != nil {
						t.Fatalf("%s level %d seed %d: %q: %v", lang, lv, s, w, err)
					}
				}
				if !g.solved() {
					t.Fatal("not solved after every mark")
				}
			}
			t.Logf("%s level %d: %d puzzles of %d by %d with %d words in %v, the slowest %v; %d shared letters",
				lang, lv, n, L.size, L.size, L.words, time.Since(t0).Round(time.Millisecond), slowest.Round(time.Millisecond), shared)
		}
	}
}

// The pool: every word is an everyday word of 4 to 11 letters, reads differently backwards, and holds no rude
// stem and no word of deny.txt.
func TestPool(t *testing.T) {
	for _, lang := range []string{"de", "en"} {
		p := poolOf(lang)
		for _, w := range p.words {
			if k := wordtree.Len(w); k < 4 || k > 11 || reads(w) == w || p.holdsStem([]rune(w)) || p.holdsDenied(w) || !p.byLen[k][w] {
				t.Fatalf("%s: %d-letter word in the pool", lang, k)
			}
		}
		t.Logf("%s: %d words in the pool", lang, len(p.words))
		if len(p.words) < 1000 {
			t.Fatalf("%s: the pool is small", lang)
		}
	}
}

// The actions: marks either way round, a wrong mark, a word found twice, the hint, and the end.
func TestActions(t *testing.T) {
	g := newOf(t, `{"lang":"en","level":3}`, 4)
	n := g.size()
	cs := g.places[1].cells(n)
	a, b := cs[0], cs[len(cs)-1]
	for _, c := range []struct {
		name, act, err string
	}{
		{"a cell to itself", mark(a, a), "No word"},
		{"the first and the second letter", mark(a, cs[1]), "No word"},
		{"outside the square", mark(-1, b), "No word"},
		{"past the end", mark(a, n*n), "No word"},
		{"three cells", `{"mark":[1,2,3]}`, "unknown action"},
		{"one cell", `{"mark":[1]}`, "unknown action"},
		{"no cell", `{"mark":[]}`, "unknown action"},
		{"a mark and a hint", `{"mark":[1,2],"hint":true}`, "unknown action"},
		{"a hint that is false", `{"hint":false}`, "unknown action"},
		{"words for cells", `{"mark":["a","b"]}`, "unknown action"},
		{"a fraction", `{"mark":[1.5,2]}`, "unknown action"},
		{"a huge action", `{"mark":[` + strings.Repeat("1,", 200) + `1]}`, "unknown action"},
		{"an unknown key", `{"undo":true}`, "unknown action"},
		{"no action", `{}`, "unknown action"},
	} {
		before := save(g)
		if err := act(g, c.act); err == nil || !strings.Contains(err.Error(), c.err) {
			t.Errorf("%s: %v", c.name, err)
		}
		if save(g) != before {
			t.Errorf("%s: a refused action changed the game", c.name)
		}
	}
	if err := act(g, mark(b, a)); err != nil || !g.Found[1] {
		t.Fatalf("the word backwards: %v", err)
	}
	if err := act(g, mark(a, b)); err == nil || !strings.Contains(err.Error(), "found already") {
		t.Fatalf("a word found twice: %v", err)
	}
	// The hint frames the first letter of the first word not found; a mark clears the frame.
	if err := act(g, `{"hint":true}`); err != nil {
		t.Fatal(err)
	}
	v := g.View().(view)
	if v.Hint != g.places[0].at || v.Hints != 1 || !strings.Contains(v.Status, "framed") {
		t.Fatalf("the hint: %+v", v)
	}
	if err := act(g, `{"hint":true}`); err != nil {
		t.Fatal(err)
	}
	if v := g.View().(view); v.Hint != g.places[0].at || v.Hints != 1 {
		t.Fatalf("a second press on the same frame counts as a hint: %+v", v)
	}
	c0 := g.places[0].cells(n)
	if err := act(g, mark(c0[0], c0[len(c0)-1])); err != nil {
		t.Fatal(err)
	}
	if v := g.View().(view); v.Hint != -1 || v.Hints != 1 || len(v.Rings) != 2 || v.Rings[0] != [2]int{c0[0], c0[len(c0)-1]} {
		t.Fatalf("after the hint: %+v", v)
	}
	for i, pl := range g.places {
		if !g.Found[i] {
			cs := pl.cells(n)
			if err := act(g, mark(cs[len(cs)-1], cs[0])); err != nil {
				t.Fatal(err)
			}
		}
	}
	v = g.View().(view)
	if !v.Solved || v.Left != 0 || !strings.HasPrefix(v.Status, "Solved") {
		t.Fatalf("the end: %+v", v)
	}
	if err := act(g, `{"hint":true}`); err == nil || !strings.Contains(err.Error(), "solved") {
		t.Fatalf("a hint after the end: %v", err)
	}
}

// The view: one capital letter a cell, the words in capitals.
func TestView(t *testing.T) {
	g := newOf(t, `{"lang":"de","level":2}`, 9)
	v := g.View().(view)
	if v.Size != 10 || len(v.Grid) != 100 || len(v.Words) != 10 || v.Hint != -1 || v.Record != "de2" || v.Left != 10 {
		t.Fatalf("%+v", v)
	}
	for _, c := range v.Grid {
		if c != strings.ToUpper(c) || wordtree.Len(c) != 1 {
			t.Fatalf("the cell %q", c)
		}
	}
}

// Today's puzzle is the same all day and another the next day, in each level and language.
func TestToday(t *testing.T) {
	old := numsquare.Now
	defer func() { numsquare.Now = old }()
	day := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	numsquare.Now = func() time.Time { return day }
	for _, lang := range []string{"de", "en"} {
		for lv := 1; lv <= Levels; lv++ {
			o := `{"lang":"` + lang + `","level":` + strconv.Itoa(lv) + `,"today":true}`
			a, b := newOf(t, o, 1), newOf(t, o, 2)
			if a.Grid != b.Grid || a.Day != "2026-12-10" {
				t.Fatalf("%s level %d: today's puzzle differs", lang, lv)
			}
			numsquare.Now = func() time.Time { return day.Add(24 * time.Hour) }
			if c := newOf(t, o, 1); c.Grid == a.Grid {
				t.Fatalf("%s level %d: the next day has the same puzzle", lang, lv)
			}
			numsquare.Now = func() time.Time { return day }
		}
	}
}

// Save and load: a game goes on as it was, with its found words and hints.
func TestSaveLoad(t *testing.T) {
	g := newOf(t, `{"lang":"de","level":3,"today":true}`, 1)
	_ = act(g, `{"hint":true}`)
	cs := g.places[2].cells(g.size())
	_ = act(g, mark(cs[0], cs[len(cs)-1]))
	h, err := load([]byte(save(g)))
	if err != nil {
		t.Fatal(err)
	}
	if save(h.(*state)) != save(g) {
		t.Fatal("the loaded game differs")
	}
	if a, b := json.Marshal(g.View()); string(a) != func() string { x, _ := json.Marshal(h.View()); return string(x) }() || b != nil {
		t.Fatal("the loaded view differs")
	}
}

// Hostile saves: each change of a good save that breaks a rule is refused.
func TestHostileSaves(t *testing.T) {
	g := newOf(t, `{"lang":"en","level":2,"today":true}`, 6)
	good := save(g)
	if _, err := load([]byte(good)); err != nil {
		t.Fatal(err)
	}
	other := newOf(t, `{"lang":"en","level":2}`, 7)
	swap := func(grid string, i, j int) string {
		rs := []rune(grid)
		rs[i], rs[j] = rs[j], rs[i]
		return string(rs)
	}
	n := g.size()
	cs := g.places[0].cells(n)
	set := func(grid string, i int, c rune) string {
		rs := []rune(grid)
		rs[i] = c
		return string(rs)
	}
	// A copy of the first word written again, backwards, in the first free row if any.
	twice := []rune(g.Grid)
	for i, c := range reads(g.Words[0]) {
		twice[(n-1)*n+i] = c
	}
	// A rude stem written into the last row, read from the file.
	stem := ""
	for _, s := range wordlists.Stems("en") {
		if k := wordtree.Len(s.Text); k >= 3 && k <= n && !strings.ContainsAny(s.Text, "- ") {
			stem = s.Text
			break
		}
	}
	rude := []rune(g.Grid)
	copy(rude[n*(n-1):], []rune(stem))
	for _, c := range []struct {
		name string
		edit func(m map[string]any)
	}{
		{"language", func(m map[string]any) { m["lang"] = "fr" }},
		{"level 0", func(m map[string]any) { m["level"] = 0 }},
		{"level 4", func(m map[string]any) { m["level"] = 4 }},
		{"another level", func(m map[string]any) { m["level"] = 3 }},
		{"a day that is no day", func(m map[string]any) { m["day"] = "2026-13-40" }},
		{"negative hints", func(m map[string]any) { m["hints"] = -1 }},
		{"too many hints", func(m map[string]any) { m["hints"] = MaxCount + 1 }},
		{"a short grid", func(m map[string]any) { m["grid"] = g.Grid[1:] }},
		{"a long grid", func(m map[string]any) { m["grid"] = g.Grid + "a" }},
		{"a huge grid", func(m map[string]any) { m["grid"] = strings.Repeat("a", 1<<16) }},
		{"a capital", func(m map[string]any) { m["grid"] = set(g.Grid, 0, 'A') }},
		{"a digit", func(m map[string]any) { m["grid"] = set(g.Grid, 0, '7') }},
		{"an umlaut in English", func(m map[string]any) { m["grid"] = set(g.Grid, 0, 'ä') }},
		{"a broken word", func(m map[string]any) {
			c := []rune(g.Grid)[cs[1]]
			m["grid"] = set(g.Grid, cs[1], map[bool]rune{true: 'q', false: 'x'}[c != 'q'])
		}},
		{"two letters swapped", func(m map[string]any) { m["grid"] = swap(g.Grid, cs[0], cs[len(cs)-1]) }},
		{"a word twice", func(m map[string]any) { m["grid"] = string(twice) }},
		{"a rude stem", func(m map[string]any) { m["grid"] = string(rude) }},
		{"another puzzle's grid", func(m map[string]any) { m["grid"] = other.Grid }},
		{"another puzzle's words", func(m map[string]any) { m["words"] = other.Words }},
		{"a word missing", func(m map[string]any) { m["words"] = g.Words[1:] }},
		{"a word twice in the list", func(m map[string]any) {
			ws := slices.Clone(g.Words)
			ws[1] = ws[0]
			m["words"] = ws
		}},
		{"a word not in the pool", func(m map[string]any) {
			ws := slices.Clone(g.Words)
			ws[0] = "qqqq"
			m["words"] = ws
		}},
		{"a capital word", func(m map[string]any) {
			ws := slices.Clone(g.Words)
			ws[0] = strings.ToUpper(ws[0])
			m["words"] = ws
		}},
		{"a found list too short", func(m map[string]any) { m["found"] = g.Found[1:] }},
		{"a found list too long", func(m map[string]any) { m["found"] = append(slices.Clone(g.Found), true) }},
		{"a number for found", func(m map[string]any) { m["found"] = []any{1} }},
		{"a number for the grid", func(m map[string]any) { m["grid"] = 5 }},
		{"an unknown key", func(m map[string]any) { m["x"] = 1 }},
	} {
		var mm map[string]any
		_ = json.Unmarshal([]byte(good), &mm)
		c.edit(mm)
		b, _ := json.Marshal(mm)
		if _, err := load(b); err == nil {
			t.Errorf("%s: loaded", c.name)
		}
	}
	if stem == "" {
		t.Fatal("no stem to write")
	}
	for _, s := range []string{"", "null", "[]", "{", `{"lang":"en"}`, strings.Repeat(`{"a":`, 5000)} {
		if _, err := load([]byte(s)); err == nil {
			t.Errorf("%.20q loaded", s)
		}
	}
}

// FuzzLoad: no save makes load, View, an action or Save fail hard, and what loads saves as it loaded.
func FuzzLoad(f *testing.F) {
	for lv := 1; lv <= Levels; lv++ {
		g := newOf(f, `{"lang":"de","level":`+strconv.Itoa(lv)+`}`, uint64(lv))
		f.Add([]byte(save(g)))
		cs := g.places[0].cells(g.size())
		_ = act(g, mark(cs[0], cs[len(cs)-1]))
		_ = act(g, `{"hint":true}`)
		f.Add([]byte(save(g)))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		x, err := load(b)
		if err != nil {
			return
		}
		g := x.(*state)
		s1 := save(g)
		y, err := load([]byte(s1))
		if err != nil || save(y.(*state)) != s1 {
			t.Fatalf("a loaded save does not load again: %v", err)
		}
		_, _ = json.Marshal(g.View())
		_ = act(g, `{"hint":true}`)
		_ = act(g, mark(0, g.size()*g.size()-1))
		for _, pl := range g.places {
			cs := pl.cells(g.size())
			_ = act(g, mark(cs[0], cs[len(cs)-1]))
		}
		_, _ = json.Marshal(g.View())
	})
}

// The fuzz corpus folder holds no finds.
func TestNoFuzzFinds(t *testing.T) {
	if es, err := os.ReadDir("testdata/fuzz/FuzzLoad"); err == nil && len(es) > 0 {
		t.Fatalf("%d fuzz finds kept", len(es))
	}
}

// TestDenyWords: a word of deny.txt, read from the list, written by hand into a square of one filler letter in a
// row, a column and a diagonal, each way round: check marks its free cells, refuses it among word letters (the
// maker starts again), and marks it in the free cells of a made square, whose save load refuses.
func TestDenyWords(t *testing.T) {
	for _, lang := range []string{"de", "en"} {
		p := poolOf(lang)
		n := levels[Levels].size
		// The first deny word of the list that fits, holds no rude stem and is no everyday word: so only the
		// deny list can catch it.
		word := ""
		for _, w := range wordlists.Deny(lang) {
			w = strings.ReplaceAll(w, "ß", "ss")
			rs := []rune(w)
			if len(rs) >= 3 && len(rs) <= 8 && !strings.ContainsAny(w, "- ") && !p.holdsStem(rs) && !p.byLen[len(rs)][w] {
				word = w
				break
			}
		}
		if word == "" {
			t.Fatalf("%s: no deny word to write", lang)
		}
		k := len([]rune(word))
		blank := []rune(strings.Repeat("q", n*n))
		allFree := make([]bool, n*n)
		for i := range allFree {
			allFree[i] = true
		}
		if bad, _ := check(p, n, blank, nil, nil, allFree); len(bad) > 0 {
			t.Fatalf("%s: the blank square is refused", lang)
		}
		for _, dir := range []int{0, 1, 2} {
			for _, back := range []bool{false, true} {
				grid := slices.Clone(blank)
				pl := place{at: 1*n + 1, dir: dir, n: k}
				letters := []rune(word)
				if back {
					letters = []rune(reads(word))
				}
				cs := pl.cells(n)
				for i, c := range cs {
					grid[c] = letters[i]
				}
				bad, fixable := check(p, n, grid, nil, nil, allFree)
				for _, c := range cs {
					if !slices.Contains(bad, c) {
						t.Fatalf("%s: a deny word in direction %d (backwards %v) stands unmarked at cell %d", lang, dir, back, c)
					}
				}
				if !fixable {
					t.Fatalf("%s: a deny word in free cells is not fixable", lang)
				}
				if _, fixable := check(p, n, grid, nil, nil, make([]bool, n*n)); fixable {
					t.Fatalf("%s: a deny word among word letters does not start the square again", lang)
				}
			}
		}
		// A save with the deny word in free cells of a made square, in a row or a column, either way round.
		found := false
		for seed := uint64(1); seed <= 40 && !found; seed++ {
			g := newOf(t, `{"lang":"`+lang+`","level":1}`, seed)
			n := g.size()
			used := map[int]bool{}
			for _, pl := range g.places {
				for _, c := range pl.cells(n) {
					used[c] = true
				}
			}
			for at := 0; at < n*n && !found; at++ {
				for _, dir := range []int{0, 1, 4, 5} {
					x, y := at%n, at/n
					if !fits(n, x, y, dir, k) {
						continue
					}
					pl := place{at, dir, k}
					cs := pl.cells(n)
					if slices.ContainsFunc(cs, func(c int) bool { return used[c] }) {
						continue
					}
					rs := []rune(g.Grid)
					for i, c := range cs {
						rs[c] = []rune(word)[i]
					}
					free := make([]bool, n*n)
					for i := range free {
						free[i] = !used[i]
					}
					bad, _ := check(p, n, rs, g.Words, g.places, free)
					for _, c := range cs {
						if !slices.Contains(bad, c) {
							t.Fatalf("%s: a deny word in free cells of a made square stands unmarked at cell %d", lang, c)
						}
					}
					var mm map[string]any
					_ = json.Unmarshal([]byte(save(g)), &mm)
					mm["grid"] = string(rs)
					b, _ := json.Marshal(mm)
					if _, err := load(b); err == nil {
						t.Fatalf("%s: a save with a deny word in direction %d loaded", lang, dir)
					}
					found = true
					break
				}
			}
		}
		if !found {
			t.Fatalf("%s: no free run of %d cells in 40 squares", lang, k)
		}
		t.Logf("%s: a deny word of %d letters is refused in every direction", lang, k)
	}
}
