package wordchain

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"runtime"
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

// inList: the test's words must be in the whole list; a change of the lists shows here first.
func inList(t *testing.T, lang string, ws ...string) {
	t.Helper()
	L := cache.Get(lang)
	for _, w := range ws {
		if !L.has(w) {
			t.Fatalf("%s: %q is not in the whole list", lang, w)
		}
	}
}

// The rules, one case a line: a chain, a side and an action; the error it gives (a part of it) or "", and the
// chain's length and the wins after it.
func TestRules(t *testing.T) {
	inList(t, "en", "lamp", "plum", "moon", "nest", "tree", "egg", "goal", "lemon", "nap")
	inList(t, "de", "strasse", "eule", "fuss", "menü", "uhr", "oma", "ärger", "eis")
	long := strings.Repeat("a", MaxWord+1)
	cases := []struct {
		name  string
		lang  string
		chain []string
		side  int
		act   string
		err   string
		n     int // the chain's length after it; 0: as before
		wins  [2]int
	}{
		{"a word that fits", "en", []string{"lamp"}, 0, `{"word":"plum"}`, "", 2, [2]int{}},
		{"capitals count as small letters", "en", []string{"lamp"}, 0, `{"word":"PLUM"}`, "", 2, [2]int{}},
		{"mixed case", "en", []string{"lamp"}, 0, `{"word":"Plum"}`, "", 2, [2]int{}},
		{"the next side answers", "en", []string{"lamp", "plum"}, 1, `{"word":"moon"}`, "", 3, [2]int{}},
		{"the wrong first letter", "en", []string{"lamp"}, 0, `{"word":"moon"}`, "must begin with P", 0, [2]int{}},
		{"two letters are too few", "en", []string{"lamp"}, 0, `{"word":"pa"}`, "at least 3 letters", 0, [2]int{}},
		{"one letter", "en", []string{"lamp"}, 0, `{"word":"p"}`, "at least 3 letters", 0, [2]int{}},
		{"a word used in this round", "en", []string{"lamp", "plum", "moon", "nest", "tree", "egg", "goal", "lemon", "nap"}, 0,
			`{"word":"plum"}`, "used already", 0, [2]int{}},
		{"not in the list", "en", []string{"lamp"}, 0, `{"word":"pqxzv"}`, "not in the word list", 0, [2]int{}},
		{"a digit", "en", []string{"lamp"}, 0, `{"word":"pl4m"}`, "letters only", 0, [2]int{}},
		{"a space", "en", []string{"lamp"}, 0, `{"word":"pl um"}`, "letters only", 0, [2]int{}},
		{"an umlaut in English", "en", []string{"lamp"}, 0, `{"word":"plüm"}`, "letters only", 0, [2]int{}},
		{"an empty word", "en", []string{"lamp"}, 0, `{"word":""}`, "letters only", 0, [2]int{}},
		{"a word too long", "en", []string{"lamp"}, 0, `{"word":"` + long + `"}`, "too long", 0, [2]int{}},
		{"a huge action", "en", []string{"lamp"}, 0, `{"word":"` + strings.Repeat("p", 300) + `"}`, "unknown action", 0, [2]int{}},
		{"a word and none at once", "en", []string{"lamp"}, 0, `{"word":"plum","none":true}`, "unknown action", 0, [2]int{}},
		{"no action", "en", []string{"lamp"}, 0, `{}`, "unknown action", 0, [2]int{}},
		{"a number for a word", "en", []string{"lamp"}, 0, `{"word":5}`, "unknown action", 0, [2]int{}},
		{"an unknown key", "en", []string{"lamp"}, 0, `{"letter":"p"}`, "unknown action", 0, [2]int{}},
		{"the other side's turn", "en", []string{"lamp"}, 1, `{"word":"plum"}`, "not your turn", 0, [2]int{}},
		{"I have none loses the round", "en", []string{"lamp", "plum"}, 1, `{"none":true}`, "", 1, [2]int{1, 0}},
		{"ß is typed as ss, and a word ending in ß asks for S", "de", []string{"fuss"}, 0, `{"word":"Straße"}`, "", 2, [2]int{}},
		{"a word ending in ss asks for S", "de", []string{"fuss"}, 0, `{"word":"Eule"}`, "must begin with S", 0, [2]int{}},
		{"after Straße comes E", "de", []string{"strasse"}, 0, `{"word":"Eule"}`, "", 2, [2]int{}},
		{"the same word with ß and with ss is used already", "de", []string{"fuss", "strasse", "eis"}, 0, `{"word":"Straße"}`, "used already", 0, [2]int{}},
		{"a word ending in ü is followed by U", "de", []string{"menü"}, 0, `{"word":"Uhr"}`, "", 2, [2]int{}},
		{"Ä counts as A at the beginning", "de", []string{"oma"}, 0, `{"word":"Ärger"}`, "", 2, [2]int{}},
		{"Ä is not E", "de", []string{"eule"}, 0, `{"word":"ärger"}`, "must begin with E", 0, [2]int{}},
		{"ß in English is no letter", "en", []string{"lamp"}, 0, `{"word":"paß"}`, "letters only", 0, [2]int{}},
	}
	for _, c := range cases {
		g := &state{Lang: c.lang, Mode: "two", Seed: 7, Chain: append([]string(nil), c.chain...)}
		g.First = 0
		for i, w := range g.Chain {
			if !g.lists().has(w) || i > 0 && first(w) != last(g.Chain[i-1]) {
				t.Fatalf("%s: the chain before is not a chain at %q", c.name, w)
			}
		}
		before := save(g)
		err := g.act(c.side, json.RawMessage(c.act))
		switch {
		case c.err == "" && err != nil:
			t.Errorf("%s: refused: %v", c.name, err)
		case c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)):
			t.Errorf("%s: %v, want %q", c.name, err, c.err)
		case c.err != "" && save(g) != before:
			t.Errorf("%s: a refused word changed the game", c.name)
		}
		if c.err == "" && (len(g.Chain) != c.n || g.Wins != c.wins) {
			t.Errorf("%s: chain %v, wins %v; want %d words, wins %v", c.name, g.Chain, g.Wins, c.n, c.wins)
		}
	}
	if len(cases) < 25 {
		t.Fatalf("%d cases", len(cases))
	}
}

// A word ending in ß asks for S, one ending in ä, ö or ü for A, O or U: the view's letter.
func TestNeedFolds(t *testing.T) {
	inList(t, "de", "fuss", "menü", "möbel")
	for w, want := range map[string]string{"fuss": "s", "menü": "u", "möbel": "l"} {
		g := &state{Lang: "de", Mode: "two", Chain: []string{w}}
		if v := g.View().(view); v.Need != want {
			t.Errorf("after %s the next word begins with %q, want %q", w, v.Need, want)
		}
	}
}

// The end of a round: the other side wins it, the loser begins the next round with a new drawn word, the end
// card's three words fit and are not rude; three rounds won end the game, and then every action is refused.
func TestRoundsAndGame(t *testing.T) {
	g := newOf(t, `{"mode":"two","lang":"en"}`, 3)
	for r := range 5 {
		if g.over() {
			break
		}
		loser := g.turn()
		word := g.Chain[len(g.Chain)-1]
		if err := g.act(loser, json.RawMessage(`{"none":true}`)); err != nil {
			t.Fatal(err)
		}
		e := g.Last
		if e.Loser != loser || e.Why != "none" || e.Word != word || len(e.Fits) != 3 {
			t.Fatalf("round %d: %+v", r, e)
		}
		for _, w := range e.Fits {
			if first(w) != last(word) || !g.lists().has(w) || wordlists.Barred("en", w) {
				t.Fatalf("round %d: %q does not fit %q", r, w, word)
			}
		}
		if !g.over() && (g.First != loser || len(g.Chain) != 1 || g.turn() != loser) {
			t.Fatalf("round %d: the loser does not begin: first %d, chain %v", r, g.First, g.Chain)
		}
	}
	if !g.over() || g.winner() < 0 || g.Wins[g.winner()] != Target {
		t.Fatalf("wins %v", g.Wins)
	}
	v := g.View().(view)
	if !v.Over || v.Turn != -1 || v.Round != g.Wins[0]+g.Wins[1] {
		t.Fatalf("the end view: %+v", v)
	}
	for _, a := range []string{`{"none":true}`, `{"word":"plum"}`} {
		if err := g.act(0, json.RawMessage(a)); err == nil || !strings.Contains(err.Error(), "over") {
			t.Fatalf("%s after the end: %v", a, err)
		}
	}
	if _, err := load([]byte(save(g))); err != nil {
		t.Fatalf("the ended game does not load: %v", err)
	}
}

// A chain of MaxChain words ends the round: the side that entered the last word wins it.
func TestLongChain(t *testing.T) {
	g := newOf(t, `{"mode":"two","lang":"de"}`, 4)
	rnd := rand.New(rand.NewPCG(1, 2))
	for len(g.Chain) < MaxChain && g.Last == nil {
		fits := g.lists().fits(g.need(), g.used(), rnd)
		if len(fits) == 0 {
			t.Skip("the chain ran dry before its end")
		}
		side := g.turn()
		if err := g.act(side, json.RawMessage(`{"word":"`+fits[0]+`"}`)); err != nil {
			t.Fatal(err)
		}
		if g.Last != nil {
			if g.Last.Why != "long" || g.Wins[side] != 1 {
				t.Fatalf("the long round: %+v, wins %v", g.Last, g.Wins)
			}
			return
		}
	}
	t.Fatal("no long round")
}

// The tablet: Act refuses the person while the tablet is at turn; Think enters the tablet's word.
func TestThink(t *testing.T) {
	old := Pause
	Pause = 0
	defer func() { Pause = old }()
	g := newOf(t, `{"mode":"tablet","lang":"en","level":2}`, 5)
	fits := g.lists().fits(g.need(), g.used(), rand.New(rand.NewPCG(3, 4)))
	if err := g.Act(json.RawMessage(`{"word":"` + fits[0] + `"}`)); err != nil {
		t.Fatal(err)
	}
	if err := g.Act(json.RawMessage(`{"none":true}`)); err == nil || !strings.Contains(err.Error(), "Wait") {
		t.Fatalf("the person acted at the tablet's turn: %v", err)
	}
	th := g.Think()
	if th == nil {
		t.Fatal("no thought at the tablet's turn")
	}
	th(t.Context())()
	if len(g.Chain) != 3 && g.Last == nil {
		t.Fatalf("the tablet did not move: %v", g.Chain)
	}
	if g.Think() != nil {
		t.Fatal("the tablet thinks at the person's turn")
	}
}

// tabletMove is what Think enters.
func tabletMove(g *state) (string, int) {
	return g.lists().move(g.Level, g.need(), g.used(), g.rnd(len(g.Chain)))
}

// The tablet's words are always legal and never rude: 5,000 games a level and language against a random person
// who types fitting words and gives up now and then. Gentle and Fair enter only everyday words; Fair and
// Strong give up only when no word of what they know is left.
func TestTabletIsLegal(t *testing.T) {
	games := 5000
	if testing.Short() {
		games = 200
	}
	for _, lang := range []string{"de", "en"} {
		for lv := 1; lv <= Levels; lv++ {
			t0 := time.Now()
			moves, gaveUp, maxLooked := 0, 0, 0
			for s := range games {
				g := newOf(t, `{"mode":"tablet","lang":"`+lang+`","level":`+string(rune('0'+lv))+`}`, uint64(s))
				rnd := rand.New(rand.NewPCG(uint64(s), 9))
				for !g.over() {
					if g.turn() == 0 {
						fits := g.lists().fits(g.need(), g.used(), rnd)
						if len(fits) == 0 || rnd.IntN(25) == 0 {
							_ = g.Act(json.RawMessage(`{"none":true}`))
						} else if err := g.Act(json.RawMessage(`{"word":"` + fits[rnd.IntN(len(fits))] + `"}`)); err != nil {
							t.Fatal(err)
						}
						continue
					}
					w, looked := tabletMove(g)
					maxLooked = max(maxLooked, looked)
					moves++
					if w == "" {
						gaveUp++
						left := g.lists().fits(g.need(), g.used(), rnd)
						if lv == 3 && len(left) > 0 {
							t.Fatalf("%s Strong gave up with %v left", lang, left)
						}
						if lv == 2 {
							for _, f := range left {
								if g.lists().everyday(f) {
									t.Fatalf("%s Fair gave up with the everyday word %s left", lang, f)
								}
							}
						}
						_ = g.act(1, json.RawMessage(`{"none":true}`))
						continue
					}
					if rude(lang, w) || lv < 3 && !g.lists().everyday(w) {
						t.Fatalf("%s level %d entered a word it must not", lang, lv)
					}
					if err := g.act(1, json.RawMessage(`{"word":"`+w+`"}`)); err != nil {
						t.Fatalf("%s level %d: the tablet's %q: %v", lang, lv, w, err)
					}
				}
			}
			t.Logf("%s level %d: %d games, %d tablet turns, gave up %d times, at most %d words looked at in a turn, %v",
				lang, lv, games, moves, gaveUp, maxLooked, time.Since(t0).Round(time.Millisecond))
		}
	}
}

// The cap: with every word taken for rude, the tablet still looks at no more than Cap words in a turn; the end
// card's words look at most at 2 Cap.
func TestCap(t *testing.T) {
	old := rude
	rude = func(string, string) bool { return true }
	defer func() { rude = old }()
	for _, lang := range []string{"de", "en"} {
		L := cache.Get(lang)
		for need := range 26 {
			for lv := 1; lv <= Levels; lv++ {
				w, looked := L.move(lv, need, map[string]bool{}, rand.New(rand.NewPCG(1, uint64(need))))
				if looked > Cap || lv == 3 && w != "" {
					t.Fatalf("%s %c level %d: %q after %d words", lang, 'a'+need, lv, w, looked)
				}
			}
		}
	}
}

// opponent: a player for the strength tests: a level of the tablet, or the stand-in (0) that knows only the
// everyday words and enters any of them while one is left.
func opponent(L *lists, who, need int, used map[string]bool, rnd *rand.Rand) string {
	if who > 0 {
		w, _ := L.move(who, need, used, rnd)
		return w
	}
	ids := L.every.from(need)
	at := rnd.IntN(max(1, len(ids)))
	for k := range ids {
		if w := L.day[ids[(at+k)%len(ids)]]; !used[w] {
			return w
		}
	}
	return ""
}

// match plays one game between player a (side 0) and b (side 1); it gives the winning side.
func match(t testing.TB, lang string, a, b int, seed uint64) int {
	g := newOf(t, `{"mode":"two","lang":"`+lang+`"}`, seed)
	rnd := rand.New(rand.NewPCG(seed, 11))
	for !g.over() {
		side := g.turn()
		who := a
		if side == 1 {
			who = b
		}
		w := opponent(g.lists(), who, g.need(), g.used(), rnd)
		act := `{"none":true}`
		if w != "" {
			act = `{"word":"` + w + `"}`
		}
		if err := g.act(side, json.RawMessage(act)); err != nil {
			t.Fatal(err)
		}
	}
	return g.winner()
}

// Strength: each level against the next lower one, and each level against the stand-in, 200 games each way
// and language. The higher level wins most of its games; Gentle loses most against the stand-in.
func TestStrength(t *testing.T) {
	n := 200
	if testing.Short() {
		n = 20
	}
	names := []string{"stand-in", "Gentle", "Fair", "Strong"}
	for _, p := range [][2]int{{2, 1}, {3, 2}, {1, 0}, {2, 0}, {3, 0}} {
		wins, games := 0, 0
		for _, lang := range []string{"de", "en"} {
			for s := range n {
				if match(t, lang, p[0], p[1], uint64(s)) == 0 {
					wins++
				}
				if match(t, lang, p[1], p[0], uint64(s)+1e6) == 1 {
					wins++
				}
				games += 2
			}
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

// The lists are built on first use and let go when no game holds them: after Shelve and a collection the cache
// holds nothing, and the next game builds them again.
func TestListsGoWhenTheGameRests(t *testing.T) {
	g := newOf(t, `{"mode":"two","lang":"en"}`, 1)
	if !cache.Alive("en") {
		t.Fatal("no lists while a game holds them")
	}
	g.Shelve()
	for range 5 {
		runtime.GC()
		if !cache.Alive("en") {
			break
		}
	}
	if cache.Alive("en") {
		t.Fatal("the lists stay after Shelve")
	}
	built := cache.Built
	if err := g.Act(json.RawMessage(`{"none":true}`)); err != nil {
		t.Fatal(err)
	}
	if cache.Built != built+1 || g.L == nil {
		t.Fatal("the lists were not built again on use")
	}
}

// Save and load: a game goes on as it was, also mid-round and after the end.
func TestSaveLoad(t *testing.T) {
	g := newOf(t, `{"mode":"tablet","lang":"de","level":3}`, 2)
	for range 3 {
		w, _ := g.lists().move(3, g.need(), g.used(), g.rnd(9))
		if w == "" {
			break
		}
		if err := g.act(g.turn(), json.RawMessage(`{"word":"`+w+`"}`)); err != nil {
			t.Fatal(err)
		}
		h, err := load([]byte(save(g)))
		if err != nil {
			t.Fatal(err)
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
	good := save(g)
	if _, err := load([]byte(good)); err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	_ = json.Unmarshal([]byte(good), &m)
	w := g.Chain[0]
	for _, c := range []struct {
		name string
		edit func(m map[string]any)
	}{
		{"language", func(m map[string]any) { m["lang"] = "fr" }},
		{"mode", func(m map[string]any) { m["mode"] = "linked" }},
		{"level 0 against the tablet", func(m map[string]any) { m["level"] = 0 }},
		{"level 4", func(m map[string]any) { m["level"] = 4 }},
		{"level at one tablet", func(m map[string]any) { m["mode"] = "two" }},
		{"a huge seed", func(m map[string]any) { m["seed"] = float64(1 << 60) }},
		{"first 2", func(m map[string]any) { m["first"] = 2 }},
		{"first -1", func(m map[string]any) { m["first"] = -1 }},
		{"negative wins", func(m map[string]any) { m["wins"] = []any{-1, 1} }},
		{"too many wins", func(m map[string]any) { m["wins"] = []any{9, 0} }},
		{"both sides won", func(m map[string]any) { m["wins"] = []any{3, 3} }},
		{"no chain", func(m map[string]any) { m["chain"] = []any{} }},
		{"no last round", func(m map[string]any) { m["last"] = nil }},
		{"a word not in the list", func(m map[string]any) { m["chain"] = []any{"qqxqq"} }},
		{"a short word", func(m map[string]any) { m["chain"] = []any{"ox"} }},
		{"capitals", func(m map[string]any) { m["chain"] = []any{strings.ToUpper(w)} }},
		{"a word twice", func(m map[string]any) { m["chain"] = []any{"tree", "egg", "goat", "tree"} }},
		{"a broken chain", func(m map[string]any) { m["chain"] = []any{"tree", "goat"} }},
		{"a long word", func(m map[string]any) { m["chain"] = []any{strings.Repeat("a", 50)} }},
		{"a chain too long", func(m map[string]any) {
			c := make([]any, MaxChain+1)
			for i := range c {
				c[i] = w
			}
			m["chain"] = c
		}},
		{"a loser 2", func(m map[string]any) { m["last"].(map[string]any)["loser"] = 2 }},
		{"an unknown ending", func(m map[string]any) { m["last"].(map[string]any)["why"] = "x" }},
		{"four fits", func(m map[string]any) { m["last"].(map[string]any)["fits"] = []any{"tree", "tree", "tree", "tree"} }},
		{"a fit that does not fit", func(m map[string]any) { m["last"].(map[string]any)["fits"] = []any{"qqxqq"} }},
		{"the loser does not begin", func(m map[string]any) { m["first"] = 1 - int(m["first"].(float64)) }},
		{"a wrong loser", func(m map[string]any) { m["last"].(map[string]any)["loser"] = 1 }},
		{"a word of a digit", func(m map[string]any) { m["last"].(map[string]any)["word"] = "tr3e" }},
		{"a number for a word", func(m map[string]any) { m["chain"] = []any{5} }},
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
	// A rude word in the end card's list is refused: the words come from the file.
	L, tried := cache.Get("en"), 0
	for _, r := range wordlists.Rude("en") {
		if !L.has(r) || !wordlists.Barred("en", r) {
			continue
		}
		for _, before := range L.day {
			if last(before) == first(r) && before != r {
				var mm map[string]any
				_ = json.Unmarshal([]byte(good), &mm)
				mm["last"].(map[string]any)["word"] = before
				mm["last"].(map[string]any)["fits"] = []any{r}
				b, _ := json.Marshal(mm)
				if _, err := load(b); err == nil {
					t.Error("a rude word in the end card's list loaded")
				}
				mm["last"].(map[string]any)["fits"] = []any{}
				b, _ = json.Marshal(mm)
				if _, err := load(b); err != nil {
					t.Fatalf("the same save without it does not load: %v", err)
				}
				tried++
				break
			}
		}
	}
	if tried == 0 {
		t.Fatal("no rude word tried")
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
	_ = g.act(0, json.RawMessage(`{"none":true}`))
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
		_ = g.act(g.turn(), json.RawMessage(`{"none":true}`))
		_ = g.act(g.turn(), json.RawMessage(`{"word":"esel"}`))
		_, _ = json.Marshal(g.View())
	})
}

// The fuzz corpus folder holds no finds (a find would be a bug to fix, not a file to keep).
func TestNoFuzzFinds(t *testing.T) {
	if es, err := os.ReadDir("testdata/fuzz/FuzzLoad"); err == nil && len(es) > 0 {
		t.Fatalf("%d fuzz finds kept", len(es))
	}
}

// The view's alphabet holds the letters of the keys; Normal takes each of them.
func TestAlphabet(t *testing.T) {
	for _, lang := range []string{"de", "en"} {
		for _, r := range alphabet(lang) {
			if _, ok := wordtree.Normal(lang, string(r)); !ok {
				t.Errorf("%s: %c is a key but no letter", lang, r)
			}
		}
	}
}

// The tablet's answer time per level: the lists' build at first use, then each tablet turn of 100 games (20 with
// -short) against a person who types fitting words; mean and slowest, logged. Alone on this machine the slowest turn
// took 0.2 ms (2026-12-12). A wall clock says little on a busy machine: the bound is a guard against a hang, no
// more. A turn fails past 5 s.
func TestThinkTime(t *testing.T) {
	games := 100
	if testing.Short() {
		games = 20
	}
	for _, lang := range []string{"de", "en"} {
		t0 := time.Now()
		L := buildLists(lang)
		t.Logf("%s: the lists built in %v", lang, time.Since(t0).Round(time.Millisecond))
		runtime.KeepAlive(L)
		for lv := 1; lv <= Levels; lv++ {
			var sum, slowest time.Duration
			turns := 0
			for s := range games {
				g := newOf(t, `{"mode":"tablet","lang":"`+lang+`","level":`+string(rune('0'+lv))+`}`, uint64(s))
				rnd := rand.New(rand.NewPCG(uint64(s), 3))
				for !g.over() {
					if g.turn() == 0 {
						fits := g.lists().fits(g.need(), g.used(), rnd)
						a := `{"none":true}`
						if len(fits) > 0 && rnd.IntN(25) > 0 {
							a = `{"word":"` + fits[rnd.IntN(len(fits))] + `"}`
						}
						_ = g.Act(json.RawMessage(a))
						continue
					}
					t1 := time.Now()
					w, _ := tabletMove(g)
					d := time.Since(t1)
					sum, slowest, turns = sum+d, max(slowest, d), turns+1
					a := `{"none":true}`
					if w != "" {
						a = `{"word":"` + w + `"}`
					}
					if err := g.act(1, json.RawMessage(a)); err != nil {
						t.Fatal(err)
					}
				}
			}
			t.Logf("%s level %d: %d tablet turns, mean %v, slowest %v", lang, lv, turns, (sum / time.Duration(max(1, turns))).Round(time.Microsecond), slowest.Round(time.Microsecond))
			if slowest > 5*time.Second {
				t.Errorf("%s level %d: a turn took %v", lang, lv, slowest)
			}
		}
	}
}
