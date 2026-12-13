package ghost

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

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

// The rules, one case a line: a row (doubted or not), the side that acts and its action; the error it gives (a
// part of it) or "", and after it the row, the marks and the ending.
func TestRules(t *testing.T) {
	T := cache.Get("en")
	for _, w := range []string{"table", "cats", "cat"} {
		if !T.whole.Has(w) && wordtree.Len(w) >= MinWord {
			t.Fatalf("%q is not in the list", w)
		}
	}
	for _, row := range []string{"tabl", "ca", "tab"} {
		if T.whole.Has(row) || T.whole.Walk(row) < 0 {
			t.Fatalf("the row %q must begin a word and be none", row)
		}
	}
	if T.whole.Walk("tq") >= 0 {
		t.Fatal("tq begins a word: the bluff case needs another row")
	}
	if !cache.Get("de").whole.Has("hand") {
		t.Fatal("hand is not in the German list")
	}
	long := strings.Repeat("q", MaxRow)
	cases := []struct {
		name   string
		lang   string
		row    string
		doubt  bool
		marks  [2]int
		side   int
		act    string
		err    string
		after  string // the row after it, unless the round ended
		ending string // "loser why", when the round ended
	}{
		{"the first letter", "en", "", false, [2]int{}, 0, `{"letter":"t"}`, "", "t", ""},
		{"a capital counts as its small letter", "en", "", false, [2]int{}, 0, `{"letter":"T"}`, "", "t", ""},
		{"a letter that keeps a word possible", "en", "ta", false, [2]int{}, 0, `{"letter":"b"}`, "", "tab", ""},
		{"the word of four letters or more loses", "en", "tabl", false, [2]int{}, 0, `{"letter":"e"}`, "", "", "0 word"},
		{"a four-letter word loses", "en", "cat", false, [2]int{}, 1, `{"letter":"s"}`, "", "", "1 word"},
		{"a short word does not count", "en", "ca", false, [2]int{}, 0, `{"letter":"t"}`, "", "cat", ""},
		{"a bluff is allowed", "en", "t", false, [2]int{}, 1, `{"letter":"q"}`, "", "tq", ""},
		{"doubt the row", "en", "tq", false, [2]int{}, 0, `{"doubt":true}`, "", "tq", ""},
		{"the doubted shows a word: the doubter loses", "en", "tab", true, [2]int{}, 0, `{"word":"table"}`, "", "", "1 shown"},
		{"the doubted shows a word in capitals", "en", "tab", true, [2]int{}, 0, `{"word":"TABLE"}`, "", "", "1 shown"},
		{"the doubted shows no word: the doubted loses", "en", "tq", true, [2]int{}, 1, `{"word":"tqxyz"}`, "", "", "1 failed"},
		{"the doubted gives up", "en", "tq", true, [2]int{}, 1, `{"none":true}`, "", "", "1 failed"},
		{"the shown word must begin with the row", "en", "tab", true, [2]int{}, 0, `{"word":"cable"}`, "must begin with TAB", "", ""},
		{"the shown word needs four letters", "en", "ca", true, [2]int{}, 1, `{"word":"cat"}`, "at least 4", "", ""},
		{"the shown word in digits", "en", "tab", true, [2]int{}, 0, `{"word":"tab1e"}`, "letters only", "", ""},
		{"the shown word too long", "en", "tab", true, [2]int{}, 0, `{"word":"tab` + strings.Repeat("e", MaxWord) + `"}`, "too long", "", ""},
		{"nothing to doubt yet", "en", "", false, [2]int{}, 0, `{"doubt":true}`, "nothing to doubt", "", ""},
		{"a doubt while doubted", "en", "tab", true, [2]int{}, 0, `{"doubt":true}`, "Show a word", "", ""},
		{"a letter while doubted", "en", "tab", true, [2]int{}, 0, `{"letter":"l"}`, "Show a word", "", ""},
		{"a word without a doubt", "en", "tab", false, [2]int{}, 1, `{"word":"table"}`, "Add one letter, or doubt", "", ""},
		{"two letters", "en", "ta", false, [2]int{}, 0, `{"letter":"bl"}`, "Add one letter.", "", ""},
		{"no letter", "en", "ta", false, [2]int{}, 0, `{"letter":""}`, "Add one letter.", "", ""},
		{"a digit", "en", "ta", false, [2]int{}, 0, `{"letter":"4"}`, "Add a letter.", "", ""},
		{"an umlaut in English", "en", "ta", false, [2]int{}, 0, `{"letter":"ä"}`, "Add a letter.", "", ""},
		{"ß is written ss", "de", "", false, [2]int{}, 0, `{"letter":"ß"}`, "written ss", "", ""},
		{"the capital ß is no two letters", "de", "ma", false, [2]int{}, 0, `{"letter":"ẞ"}`, "written ss", "", ""},
		{"an umlaut in German", "de", "", false, [2]int{}, 0, `{"letter":"Ä"}`, "", "ä", ""},
		{"a German word loses", "de", "han", false, [2]int{}, 1, `{"letter":"d"}`, "", "", "1 word"},
		{"giving up loses the round", "en", "ta", false, [2]int{}, 0, `{"none":true}`, "", "", "0 none"},
		{"the other side's letter", "en", "ta", false, [2]int{}, 1, `{"letter":"b"}`, "not your turn", "", ""},
		{"the other side's doubt", "en", "ta", false, [2]int{}, 1, `{"doubt":true}`, "not your turn", "", ""},
		{"the doubter answers the doubt", "en", "tab", true, [2]int{}, 1, `{"word":"table"}`, "not your turn", "", ""},
		{"the fifth letter loses the game", "en", "tabl", false, [2]int{4, 2}, 0, `{"letter":"e"}`, "", "", "0 word"},
		{"no row is that long", "en", long, false, [2]int{}, 0, `{"letter":"q"}`, "that long", "", ""},
		{"two actions at once", "en", "ta", false, [2]int{}, 0, `{"letter":"b","doubt":true}`, "unknown action", "", ""},
		{"a number for a letter", "en", "ta", false, [2]int{}, 0, `{"letter":5}`, "unknown action", "", ""},
		{"a huge action", "en", "ta", false, [2]int{}, 0, `{"letter":"` + strings.Repeat("b", 300) + `"}`, "unknown action", "", ""},
		{"an unknown key", "en", "ta", false, [2]int{}, 0, `{"again":true}`, "unknown action", "", ""},
	}
	for _, c := range cases {
		// First is set so that c.side is at turn when the case wants it (a "not your turn" case has the other).
		g := &state{Lang: c.lang, Mode: "two", Seed: 3, Marks: c.marks, Rounds: c.marks[0] + c.marks[1], Row: c.row, Doubt: c.doubt}
		if g.Rounds > 0 {
			g.Last = &ending{Loser: 0, Why: "none"}
		}
		turn := c.side
		if strings.Contains(c.err, "not your turn") {
			turn = 1 - c.side
		}
		g.First = (turn + wordtree.Len(c.row) + map[bool]int{true: 1}[c.doubt]) % 2
		if g.turn() != turn {
			t.Fatalf("%s: the case's turn is wrong", c.name)
		}
		before := save(g)
		err := g.act(c.side, json.RawMessage(c.act))
		switch {
		case c.err == "" && err != nil:
			t.Errorf("%s: refused: %v", c.name, err)
			continue
		case c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)):
			t.Errorf("%s: %v, want %q", c.name, err, c.err)
			continue
		case c.err != "":
			if save(g) != before {
				t.Errorf("%s: a refused action changed the game", c.name)
			}
			continue
		}
		if c.ending == "" {
			if g.Row != c.after || g.Marks != c.marks || g.Last != nil && c.marks == [2]int{} {
				t.Errorf("%s: row %q marks %v last %+v", c.name, g.Row, g.Marks, g.Last)
			}
			if c.name == "doubt the row" && (!g.Doubt || g.turn() != 1) {
				t.Errorf("%s: the player before does not answer", c.name)
			}
			continue
		}
		loser, why := int(c.ending[0]-'0'), c.ending[2:]
		want := c.marks
		want[loser]++
		if g.Last == nil || g.Last.Loser != loser || g.Last.Why != why || g.Marks != want {
			t.Errorf("%s: %+v, marks %v; want %s", c.name, g.Last, g.Marks, c.ending)
			continue
		}
		if g.over() {
			if want[loser] != Marks || g.winner() != 1-loser || g.View().(view).Turn != -1 {
				t.Errorf("%s: the game's end is wrong", c.name)
			}
			if err := g.act(1-loser, json.RawMessage(`{"letter":"a"}`)); err == nil || !strings.Contains(err.Error(), "over") {
				t.Errorf("%s: an action after the end: %v", c.name, err)
			}
		} else if g.First != loser || g.Row != "" || g.Doubt || g.turn() != loser {
			t.Errorf("%s: the loser does not begin the next round", c.name)
		}
	}
	if len(cases) < 30 {
		t.Fatalf("%d cases", len(cases))
	}
}

// The lost rounds spell GHOST, in German GEIST.
func TestWord(t *testing.T) {
	if Word("en") != "GHOST" || Word("de") != "GEIST" || len(Word("de")) != Marks {
		t.Fatal(Word("en"), Word("de"))
	}
}

// The tablet: Act refuses the person while the tablet is at turn; Think makes the tablet's move.
func TestThink(t *testing.T) {
	old := Pause
	Pause = 0
	defer func() { Pause = old }()
	g := newOf(t, `{"mode":"tablet","lang":"en","level":3}`, 5)
	if err := g.Act(json.RawMessage(`{"letter":"t"}`)); err != nil {
		t.Fatal(err)
	}
	if err := g.Act(json.RawMessage(`{"letter":"a"}`)); err == nil || !strings.Contains(err.Error(), "Wait") {
		t.Fatalf("the person acted at the tablet's turn: %v", err)
	}
	g.Think()(t.Context())()
	if wordtree.Len(g.Row) != 2 && g.Last == nil {
		t.Fatalf("the tablet did not move: %q", g.Row)
	}
	if g.Think() != nil {
		t.Fatal("the tablet thinks at the person's turn")
	}
}

// person: a random player for the legality test: mostly a letter toward a word, now and then a random letter, a
// doubt or giving up; doubted, mostly a word, else something wrong.
func person(g *state, rnd *rand.Rand) string {
	if g.Doubt {
		if w := Shows(g.Lang, g.Row); w != "" && rnd.IntN(5) > 0 {
			return `{"word":"` + w + `"}`
		}
		if rnd.IntN(2) == 0 {
			return `{"none":true}`
		}
		return `{"word":"` + g.Row + `zzzz"}`
	}
	alpha := []rune("abcdefghijklmnopqrstuvwxyz")
	if g.Lang == "de" {
		alpha = append(alpha, 'ä', 'ö', 'ü')
	}
	switch k := rnd.IntN(20); {
	case k == 0 && g.Row != "":
		return `{"doubt":true}`
	case k <= 4 || wordtree.Len(g.Row) >= MaxRow:
		if wordtree.Len(g.Row) >= MaxRow {
			return `{"none":true}`
		}
		return `{"letter":"` + string(alpha[rnd.IntN(len(alpha))]) + `"}`
	}
	T := g.trees()
	if v := T.whole.Walk(g.Row); v >= 0 {
		f, n := T.whole.Kids(v)
		if n > 0 {
			return `{"letter":"` + string(wordtree.Letter(T.whole.Let(f+rnd.IntN(n)))) + `"}`
		}
	}
	return `{"doubt":true}`
}

// The tablet's moves: 5,000 games a level and language against a random person. It never bluffs (each of its
// letters leaves the row the beginning of a word that is not rude), never makes a rude row, shows a word that is
// not rude whenever it is doubted, doubts only a row that begins no word, and reads at most MoveCap words. Strong
// never completes a word when another letter avoids it and takes a winning letter when the row has one.
func TestTabletIsLegal(t *testing.T) {
	games := 5000
	if testing.Short() {
		games = 100
	}
	for _, lang := range []string{"de", "en"} {
		for lv := 1; lv <= Levels; lv++ {
			t0 := time.Now()
			var moves, completed, deadRows, doubts, shown, maxLooked int
			for s := range games {
				g := newOf(t, `{"mode":"tablet","lang":"`+lang+`","level":`+string(rune('0'+lv))+`}`, uint64(s))
				T := g.trees()
				rnd := rand.New(rand.NewPCG(uint64(s), 9))
				for !g.over() {
					if g.turn() == 0 {
						if err := g.Act(json.RawMessage(person(g, rnd))); err != nil {
							t.Fatalf("the person: %v", err)
						}
						continue
					}
					row := g.Row
					d := T.decide(lv, row, g.Doubt, g.rnd())
					moves++
					maxLooked = max(maxLooked, d.looked)
					if d.looked > MoveCap {
						t.Fatalf("%s level %d read %d words", lang, lv, d.looked)
					}
					v := T.whole.Walk(row)
					switch {
					case g.Doubt:
						if d.Word == "" || !strings.HasPrefix(d.Word, row) || !T.whole.Has(d.Word) || rude(lang, d.Word) {
							t.Fatalf("%s level %d, doubted: it shows %q", lang, lv, d.Word)
						}
						shown++
					case v < 0:
						deadRows++
						if d.Doubt {
							doubts++
						} else if !d.None {
							t.Fatalf("%s level %d adds a letter to a row that begins no word", lang, lv)
						}
					case d.Doubt:
						t.Fatalf("%s level %d doubts a row that begins a word", lang, lv)
					case d.Letter != "":
						next := row + d.Letter
						k := T.whole.Walk(next)
						if k < 0 || rude(lang, next) || Shows(lang, next) == "" {
							t.Fatalf("%s level %d: a letter that bluffs or leads to a rude word", lang, lv)
						}
						if T.whole.End(k) {
							completed++
							if lv == 3 && avoidable(T, row) {
								t.Fatalf("%s Strong completes a word it could avoid", lang)
							}
						}
						if lv == 3 && get(T.win, v) && cleanWins(T, row) && (T.whole.End(k) || get(T.win, k)) {
							t.Fatalf("%s Strong misses a winning letter", lang)
						}
					}
					if err := g.act(1, d.act()); err != nil {
						t.Fatalf("%s level %d: %v", lang, lv, err)
					}
				}
			}
			t.Logf("%s level %d: %d games, %d tablet moves, %d words completed, %d times shown a word when doubted, "+
				"doubted %d of %d rows that begin no word (%.0f %%, set %d %%), at most %d words read in a move, %v",
				lang, lv, games, moves, completed, shown, doubts, deadRows, 100*float64(doubts)/float64(max(1, deadRows)), Doubt[lv],
				maxLooked, time.Since(t0).Round(time.Millisecond))
			if deadRows > 200 {
				if got := 100 * doubts / deadRows; got < Doubt[lv]-8 || got > Doubt[lv]+8 {
					t.Errorf("%s level %d doubts %d %% of the rows that begin no word, not %d %%", lang, lv, got, Doubt[lv])
				}
			}
		}
	}
}

// avoidable: a letter at row leaves no word complete and the row still the beginning of a clean word.
func avoidable(T *trees, row string) bool {
	f, n := T.whole.Kids(T.whole.Walk(row))
	for k := f; k < f+n; k++ {
		next := row + string(wordtree.Letter(T.whole.Let(k)))
		if !T.whole.End(k) && !rude(T.lang, next) && Shows(T.lang, next) != "" {
			return true
		}
	}
	return false
}

// cleanWins: a winning letter at row leads to a row that is not rude and begins a clean word.
func cleanWins(T *trees, row string) bool {
	f, n := T.whole.Kids(T.whole.Walk(row))
	for k := f; k < f+n; k++ {
		next := row + string(wordtree.Letter(T.whole.Let(k)))
		if !T.whole.End(k) && !get(T.win, k) && !rude(T.lang, next) && Shows(T.lang, next) != "" {
			return true
		}
	}
	return false
}

// The caps: with every word of four letters or more taken for rude (and no shorter row), the tablet looks for a
// clean word under every letter and finds none; a move still reads no more than MoveCap words, at every row of
// one and two letters, doubted or not.
func TestCap(t *testing.T) {
	old := rude
	rude = func(_, w string) bool { return wordtree.Len(w) >= MinWord }
	defer func() { rude = old }()
	for _, lang := range []string{"de", "en"} {
		T := cache.Get(lang)
		worst := 0
		rows := []string{""}
		f, n := T.whole.Kids(0)
		for k := f; k < f+n; k++ {
			a := string(wordtree.Letter(T.whole.Let(k)))
			rows = append(rows, a)
			g, m := T.whole.Kids(k)
			for j := g; j < g+m; j++ {
				rows = append(rows, a+string(wordtree.Letter(T.whole.Let(j))))
			}
		}
		for _, row := range rows {
			for lv := 1; lv <= Levels; lv++ {
				for _, doubted := range []bool{false, true} {
					if doubted && row == "" {
						continue
					}
					d := T.decide(lv, row, doubted, rand.New(rand.NewPCG(1, 2)))
					worst = max(worst, d.looked)
					if d.looked > MoveCap || d.Letter != "" || d.Word != "" {
						t.Fatalf("%s %q level %d: %+v", lang, row, lv, d)
					}
				}
			}
		}
		t.Logf("%s: %d rows, at most %d words read in a move (cap %d)", lang, len(rows), worst, MoveCap)
	}
}

// player: a level of the tablet, or the stand-in (0) that knows only the everyday words: it plays the solved
// game of the everyday tree, doubts a row that begins no everyday word, and shows an everyday word.
func player(T *trees, who int, row string, doubted bool, rnd *rand.Rand) decision {
	if who > 0 {
		return T.decide(who, row, doubted, rnd)
	}
	v := T.day.Walk(row)
	if doubted {
		if v >= 0 {
			if w, _ := cleanWord(T.lang, T.day, v, row, rnd); w != "" {
				return decision{Word: w}
			}
		}
		return decision{None: true}
	}
	if v < 0 {
		if row == "" {
			return decision{None: true}
		}
		return decision{Doubt: true}
	}
	var win, safe, all []int
	f, n := T.day.Kids(v)
	for k := f; k < f+n; k++ {
		all = append(all, k)
		if !get(T.dayEnd, k) {
			safe = append(safe, k)
			if !get(T.dayWin, k) {
				win = append(win, k)
			}
		}
	}
	for _, ks := range [][]int{win, safe, all} {
		if len(ks) > 0 {
			return decision{Letter: string(wordtree.Letter(T.day.Let(ks[rnd.IntN(len(ks))])))}
		}
	}
	return decision{None: true}
}

// match plays one game between player a (side 0) and b (side 1); it gives the winning side.
func match(t testing.TB, lang string, a, b int, seed uint64) int {
	g := newOf(t, `{"mode":"two","lang":"`+lang+`"}`, seed)
	T := g.trees()
	for !g.over() {
		side, who := g.turn(), a
		if side == 1 {
			who = b
		}
		d := player(T, who, g.Row, g.Doubt, g.rnd())
		if err := g.act(side, d.act()); err != nil {
			t.Fatalf("%+v: %v", d, err)
		}
	}
	return g.winner()
}

// Strength: each level against the next lower one, and each level against the stand-in, 200 games each way
// and language. The higher level wins most; Gentle loses most against the stand-in.
func TestStrength(t *testing.T) {
	n := 200
	if testing.Short() {
		n = 20
	}
	names := []string{"stand-in", "Gentle", "Fair", "Strong"}
	for _, p := range [][2]int{{2, 1}, {3, 2}, {1, 0}, {2, 0}, {3, 0}} {
		wins, games := 0, 0
		for _, lang := range []string{"de", "en"} {
			lw := 0
			for s := range n {
				if match(t, lang, p[0], p[1], uint64(s)) == 0 {
					lw++
				}
				if match(t, lang, p[1], p[0], uint64(s)+1e6) == 1 {
					lw++
				}
			}
			t.Logf("%s, %s against %s: %d of %d won", lang, names[p[0]], names[p[1]], lw, 2*n)
			wins, games = wins+lw, games+2*n
		}
		t.Logf("%s against %s: %d of %d games won (%.0f %%)", names[p[0]], names[p[1]], wins, games, 100*float64(wins)/float64(games))
		switch {
		case p[1] > 0 && 2*wins <= games:
			t.Errorf("%s does not beat %s", names[p[0]], names[p[1]])
		case p[0] == 1 && 2*wins >= games:
			t.Errorf("Gentle does not lose most games against the stand-in")
		case p[0] == 3 && 2*wins <= games:
			t.Errorf("Strong does not beat the stand-in")
		}
	}
}

// The trees: their size and build time, logged; the solved game from the empty row. They stay under 8 MB.
func TestTrees(t *testing.T) {
	for _, lang := range []string{"de", "en"} {
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		t0 := time.Now()
		T := buildTrees(lang)
		d := time.Since(t0)
		runtime.GC()
		runtime.ReadMemStats(&b)
		wins := ""
		f, n := T.whole.Kids(0)
		for k := f; k < f+n; k++ {
			if !get(T.win, k) && !T.whole.End(k) {
				wins += string(wordtree.Letter(T.whole.Let(k)))
			}
		}
		t.Logf("%s: whole list %d words of 4 letters or more, %d rows; everyday %d words, %d rows; built and solved in %v; "+
			"heap +%.1f MB, trees %.1f MB; the first player wins: %v, with the first letters %q",
			lang, T.whole.Words, T.whole.Nodes(), T.dayWords, T.day.Nodes(), d.Round(time.Millisecond),
			float64(int64(b.HeapAlloc)-int64(a.HeapAlloc))/1e6, float64(T.Bytes())/1e6, get(T.win, 0), wins)
		if T.Bytes() > 8<<20 {
			t.Errorf("%s: the trees take %d bytes", lang, T.Bytes())
		}
		runtime.KeepAlive(T)
	}
}

// The trees are built on first use and let go when no game holds them.
func TestTreesGoWhenTheGameRests(t *testing.T) {
	g := newOf(t, `{"mode":"two","lang":"en"}`, 1)
	g.Shelve()
	for range 5 {
		runtime.GC()
		if !cache.Alive("en") {
			break
		}
	}
	if cache.Alive("en") {
		t.Fatal("the trees stay after Shelve")
	}
	built := cache.Built
	for _, a := range []string{"t", "a", "b", "l"} {
		if err := g.Act(json.RawMessage(`{"letter":"` + a + `"}`)); err != nil {
			t.Fatal(err)
		}
	}
	if cache.Built != built+1 || g.T == nil {
		t.Fatal("the trees were not built again on use")
	}
}

// The tablet never shows a rude word and never leads the row into one: at every row of the rude stems' first
// letters, doubted, its word is clean; and no letter it adds makes the row a stem's beginning that only a rude
// word continues.
func TestNoRudeWord(t *testing.T) {
	for _, lang := range []string{"de", "en"} {
		T := cache.Get(lang)
		tried := 0
		for _, s := range wordlists.Rude(lang) {
			s = strings.ReplaceAll(s, "ß", "ss")
			rs := []rune(s)
			for i := 1; i < len(rs) && i < MaxRow; i++ {
				row := string(rs[:i])
				if T.whole.Walk(row) < 0 {
					break
				}
				for lv := 1; lv <= Levels; lv++ {
					for seed := range uint64(4) {
						d := T.decide(lv, row, true, rand.New(rand.NewPCG(seed, 1)))
						if d.Word != "" && rude(lang, d.Word) {
							t.Fatalf("%s: the tablet shows a rude word", lang)
						}
						d = T.decide(lv, row, false, rand.New(rand.NewPCG(seed, 2)))
						if d.Letter != "" && (rude(lang, row+d.Letter) || Shows(lang, row+d.Letter) == "") {
							t.Fatalf("%s: the tablet leads the row into a rude word", lang)
						}
						tried++
					}
				}
			}
		}
		if tried == 0 {
			t.Fatalf("%s: nothing tried", lang)
		}
		t.Logf("%s: %d moves at the beginnings of rude stems", lang, tried)
	}
}

// A word of the deny list is in no list, but it may begin a longer word: the tablet never adds the letter that
// makes the row such a word (review AG, H2). The test names no word: it says the line's number in Deny.
func TestNoDenyRow(t *testing.T) {
	for _, lang := range []string{"de", "en"} {
		T := cache.Get(lang)
		rows := 0
		for i, w := range wordlists.Deny(lang) {
			w = strings.ReplaceAll(w, "ß", "ss")
			rs := []rune(w)
			if len(rs) < 2 || len(rs) > MaxRow || T.whole.Walk(w) < 0 {
				continue
			}
			if !rude(lang, w) {
				t.Fatalf("%s: word %d of the deny list is a row the tablet may make", lang, i)
			}
			rows++
			row := string(rs[:len(rs)-1])
			for lv := 1; lv <= Levels; lv++ {
				for seed := range uint64(200) {
					d := T.decide(lv, row, false, rand.New(rand.NewPCG(seed, 3)))
					if d.Letter != "" && row+d.Letter == w {
						t.Fatalf("%s level %d seed %d: the tablet makes the row word %d of the deny list", lang, lv, seed, i)
					}
				}
			}
		}
		if rows == 0 {
			t.Fatalf("%s: no word of the deny list begins a listed word: the test proves nothing", lang)
		}
		t.Logf("%s: %d words of the deny list begin a listed word", lang, rows)
	}
}

// Save and load: a game goes on as it was, mid-round, doubted and after the end.
func TestSaveLoad(t *testing.T) {
	g := newOf(t, `{"mode":"two","lang":"de"}`, 2)
	rnd := rand.New(rand.NewPCG(1, 1))
	for !g.over() {
		if err := g.act(g.turn(), json.RawMessage(person(g, rnd))); err != nil {
			t.Fatal(err)
		}
		h, err := load([]byte(save(g)))
		if err != nil {
			t.Fatalf("%s: %v", save(g), err)
		}
		if save(h.(*state)) != save(g) {
			t.Fatal("the loaded game differs")
		}
	}
}

// Hostile saves: each change of a good save that breaks a rule is refused.
func TestHostileSaves(t *testing.T) {
	g := newOf(t, `{"mode":"tablet","lang":"en","level":2}`, 6)
	_ = g.act(0, json.RawMessage(`{"none":true}`))
	_ = g.act(0, json.RawMessage(`{"letter":"t"}`))
	_ = g.act(1, json.RawMessage(`{"letter":"a"}`))
	good := save(g)
	if _, err := load([]byte(good)); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		edit func(m map[string]any)
	}{
		{"language", func(m map[string]any) { m["lang"] = "fr" }},
		{"mode", func(m map[string]any) { m["mode"] = "linked" }},
		{"level 4", func(m map[string]any) { m["level"] = 4 }},
		{"level at one tablet", func(m map[string]any) { m["mode"] = "two" }},
		{"a huge seed", func(m map[string]any) { m["seed"] = float64(1 << 60) }},
		{"first 2", func(m map[string]any) { m["first"] = 2 }},
		{"negative marks", func(m map[string]any) { m["marks"] = []any{-1, 2} }},
		{"six marks", func(m map[string]any) { m["marks"] = []any{6, 0}; m["rounds"] = 6 }},
		{"both lost", func(m map[string]any) { m["marks"] = []any{5, 5}; m["rounds"] = 10 }},
		{"rounds that do not add up", func(m map[string]any) { m["rounds"] = 7 }},
		{"a row in capitals", func(m map[string]any) { m["row"] = "TA" }},
		{"a row with a digit", func(m map[string]any) { m["row"] = "t4" }},
		{"a row with ß", func(m map[string]any) { m["row"] = "taß" }},
		{"a row too long", func(m map[string]any) { m["row"] = strings.Repeat("q", MaxRow+1) }},
		{"a row that is a word", func(m map[string]any) { m["row"] = "table" }},
		{"a row that holds a word", func(m map[string]any) { m["row"] = "tablex" }},
		{"a doubt on an empty row", func(m map[string]any) { m["row"] = ""; m["doubt"] = true }},
		{"no last round", func(m map[string]any) { m["last"] = nil }},
		{"a loser 2", func(m map[string]any) { m["last"].(map[string]any)["loser"] = 2 }},
		{"a loser without a mark", func(m map[string]any) { m["last"].(map[string]any)["loser"] = 1; m["first"] = 1 }},
		{"the loser does not begin", func(m map[string]any) { m["first"] = 1 }},
		{"an unknown ending", func(m map[string]any) { m["last"].(map[string]any)["why"] = "x" }},
		{"a word ending that is no word", func(m map[string]any) {
			m["last"].(map[string]any)["why"] = "word"
			m["last"].(map[string]any)["row"] = "tqz"
			m["last"].(map[string]any)["word"] = "tqz"
		}},
		{"a shown word that is no word", func(m map[string]any) {
			m["last"].(map[string]any)["why"] = "shown"
			m["last"].(map[string]any)["row"] = "ta"
			m["last"].(map[string]any)["word"] = "taqqq"
		}},
		{"a failed word that is a word", func(m map[string]any) {
			m["last"].(map[string]any)["why"] = "failed"
			m["last"].(map[string]any)["row"] = "ta"
			m["last"].(map[string]any)["word"] = "table"
		}},
		{"a word after giving up", func(m map[string]any) { m["last"].(map[string]any)["word"] = "table" }},
		{"a long word", func(m map[string]any) { m["last"].(map[string]any)["word"] = strings.Repeat("a", 50) }},
		{"a number for a row", func(m map[string]any) { m["row"] = 5 }},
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
	for _, s := range []string{"", "null", "[]", "{", `{"lang":"en"}`, strings.Repeat(`{"a":`, 5000)} {
		if _, err := load([]byte(s)); err == nil {
			t.Errorf("%.20q loaded", s)
		}
	}
}

// FuzzLoad: no save makes load, View, an action or Save fail hard, and what loads saves as it loaded.
func FuzzLoad(f *testing.F) {
	g := newOf(f, `{"mode":"tablet","lang":"de","level":1}`, 1)
	f.Add([]byte(save(g)))
	_ = g.act(0, json.RawMessage(`{"letter":"t"}`))
	_ = g.act(1, json.RawMessage(`{"doubt":true}`))
	f.Add([]byte(save(g)))
	h := newOf(f, `{"mode":"two","lang":"en"}`, 2)
	for !h.over() {
		_ = h.act(h.turn(), json.RawMessage(`{"none":true}`))
	}
	f.Add([]byte(save(h)))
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
		if !g.over() {
			_ = g.trees().decide(max(1, g.Level), g.Row, g.Doubt, kit.Rand(1, 1))
		}
		_ = g.act(g.turn(), json.RawMessage(`{"letter":"e"}`))
		_ = g.act(g.turn(), json.RawMessage(`{"doubt":true}`))
		_ = g.act(g.turn(), json.RawMessage(`{"word":"tables"}`))
		_, _ = json.Marshal(g.View())
	})
}

// The fuzz corpus folder holds no finds.
func TestNoFuzzFinds(t *testing.T) {
	if es, err := os.ReadDir("testdata/fuzz/FuzzLoad"); err == nil && len(es) > 0 {
		t.Fatalf("%d fuzz finds kept", len(es))
	}
}

// The tablet's answer time per level: the trees' build at first use, then each tablet move of 100 games (20 with
// -short) against a random person; mean and slowest, logged. Alone on this machine the slowest move took 0.3 ms
// (2026-12-12). A wall clock says little on a busy machine: the bound is a guard against a hang, no more. A move
// fails past 5 s.
func TestThinkTime(t *testing.T) {
	games := 100
	if testing.Short() {
		games = 20
	}
	for _, lang := range []string{"de", "en"} {
		t0 := time.Now()
		T := buildTrees(lang)
		t.Logf("%s: the trees built and solved in %v", lang, time.Since(t0).Round(time.Millisecond))
		runtime.KeepAlive(T)
		for lv := 1; lv <= Levels; lv++ {
			var sum, slowest time.Duration
			moves := 0
			for s := range games {
				g := newOf(t, `{"mode":"tablet","lang":"`+lang+`","level":`+string(rune('0'+lv))+`}`, uint64(s))
				rnd := rand.New(rand.NewPCG(uint64(s), 3))
				for !g.over() {
					if g.turn() == 0 {
						if err := g.Act(json.RawMessage(person(g, rnd))); err != nil {
							t.Fatal(err)
						}
						continue
					}
					t1 := time.Now()
					d := g.trees().decide(lv, g.Row, g.Doubt, g.rnd())
					took := time.Since(t1)
					sum, slowest, moves = sum+took, max(slowest, took), moves+1
					if err := g.act(1, d.act()); err != nil {
						t.Fatal(err)
					}
				}
			}
			t.Logf("%s level %d: %d tablet moves, mean %v, slowest %v", lang, lv, moves, (sum / time.Duration(max(1, moves))).Round(time.Microsecond), slowest.Round(time.Microsecond))
			if slowest > 5*time.Second {
				t.Errorf("%s level %d: a move took %v", lang, lv, slowest)
			}
		}
	}
}

// TestStrongPlaysClean: the solved game of Strong counts only the letters the tablet may play. A small list of
// made-up words, and rows beginning with "pax" or "qx" taken for rude. At "pa" only the rude x wins, so "p"
// loses for the tablet that plays first; at "q" only the rude x wins for the person, so "q" wins. The table
// matches a plain search over the list at every row, and Strong opens with q.
func TestStrongPlaysClean(t *testing.T) {
	old, oldRow := rude, rudeRow
	rude = func(_, w string) bool { return strings.HasPrefix(w, "pax") || strings.HasPrefix(w, "qx") }
	rudeRow = func(lang, row string, _ bool) (bool, bool) { return rude(lang, row), false }
	defer func() { rude, rudeRow = old, oldRow }()
	ws := []string{"paxa", "payaa", "qaaa", "qxaaa"}
	T := &trees{lang: "en", whole: wordtree.BuildWords(ws), day: wordtree.BuildWords(ws)}
	T.win = solveWhole("en", T.whole)
	isWord := func(r string) bool { return slices.Contains(ws, r) }
	legal := func(r string) bool {
		return !rude("en", r) && slices.ContainsFunc(ws, func(w string) bool { return strings.HasPrefix(w, r) && !rude("en", w) })
	}
	var wins func(r string) bool
	wins = func(r string) bool {
		for _, c := range "apqxy" {
			if next := r + string(c); T.whole.Walk(next) >= 0 && legal(next) && !isWord(next) && !wins(next) {
				return true
			}
		}
		return false
	}
	for _, w := range ws {
		for i := range len(w) {
			if r := w[:i]; get(T.win, T.whole.Walk(r)) != wins(r) {
				t.Errorf("row %q: the table says %v, the search %v", r, get(T.win, T.whole.Walk(r)), wins(r))
			}
		}
	}
	for s := range uint64(20) {
		if d := T.decide(3, "", false, rand.New(rand.NewPCG(s, 1))); d.Letter != "q" {
			t.Fatalf("Strong opens with %+v, not the clean winning q", d)
		}
	}
}
