package gamebook

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// The game's tests run on the shipped book (story/), whatever its text: they find their ways through it by search,
// so the writer's book can replace the trial without a change here.

func shipped(t testing.TB) *volume {
	t.Helper()
	if len(volumes) == 0 {
		t.Fatal("no book in story/")
	}
	return volumes[0]
}

func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func newG(t testing.TB, opts string) *game {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), nil)
	must(t, err)
	return g.(*game)
}

func act(t testing.TB, g *game, a string) {
	t.Helper()
	if err := g.Act(json.RawMessage(a)); err != nil {
		t.Fatalf("%s: %v", a, err)
	}
}

func refuse(t testing.TB, g *game, a string) {
	t.Helper()
	before, _ := g.Save()
	if err := g.Act(json.RawMessage(a)); err == nil {
		t.Fatalf("%s: taken, want a refusal", a)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("%s: a refusal changed the save", a)
	}
}

func viewOf(g *game) view { return g.View().(view) }

// route: the shortest list of choices from node n to a node that pred accepts, by the shown choices only.
func route(b *Book, n node, pred func(node) bool) ([]int, bool) {
	type item struct {
		n    node
		path []int
	}
	seen := map[string]bool{}
	queue := []item{{n, []int{}}}
	for len(queue) > 0 {
		it := queue[0]
		queue = queue[1:]
		k := fmt.Sprint(it.n.p.ID, it.n.st.key())
		if seen[k] {
			continue
		}
		seen[k] = true
		if len(it.path) > 0 && pred(it.n) {
			return it.path, true
		}
		if it.n.p.End != "" {
			continue
		}
		for _, i := range b.shown(it.n.p, it.n.st) {
			next, err := b.step(it.n, i)
			if err != nil {
				continue
			}
			queue = append(queue, item{next, append(slices.Clone(it.path), i)})
		}
	}
	return nil, false
}

func goTo(t testing.TB, g *game, pred func(node) bool, what string) {
	t.Helper()
	path, ok := route(g.b, g.cur(), pred)
	if !ok {
		t.Fatalf("no way to %s", what)
	}
	for _, i := range path {
		act(t, g, fmt.Sprintf(`{"a":"pick","i":%d}`, i))
	}
}

func isEnd(n node) bool { return n.p.End != "" }

// laterChapter: a passage that opens a chapter other than the beginning's.
func laterChapter(b *Book) func(node) bool {
	return func(n node) bool { return n.p.HasChapter && n.p.Chapter != b.beginChapter() }
}

func TestDef(t *testing.T) {
	d := Def()
	if d.ID != "gamebook" || d.Title != "Gamebook" || d.Blurb != "A story where you choose the way." || d.New == nil || d.Load == nil {
		t.Fatalf("Def: %+v", d)
	}
}

func TestNewOptions(t *testing.T) {
	g := newG(t, `{}`)
	if g.s.Lang != "de" || g.s.Book != shipped(t).id || len(g.s.Names) != 0 {
		t.Fatalf("defaults: %+v", g.s)
	}
	v := viewOf(g)
	if v.ID != g.b.Start() || v.Back || v.Chooser != "" || v.End != nil || len(v.Choices) == 0 {
		t.Fatalf("first page: %+v", v)
	}
	for _, o := range []string{
		`{"lang":"fr"}`, `{"book":"no-such-book"}`, `{"names":["Anna"]}`, `{"names":["A","B","C","D","E"]}`,
		`{"names":["Anna",""]}`, `{"names":["Anna"," Ben"]}`, `{"names":["Anna","Bennnnnnnnnnnn"]}`,
		`{"names":["Anna","B\u0007"]}`, `{"names":["Anna","B​"]}`, `{"seed":1}`, `{"lang":"en"} {}`,
	} {
		if _, err := newGame(json.RawMessage(o), nil); err == nil {
			t.Errorf("%s: taken, want a refusal", o)
		}
	}
	en := newG(t, `{"lang":"en","names":["Anna","Ben"]}`)
	if en.b.Head["lang"] != "en" || viewOf(en).Chooser != "Anna" {
		t.Fatalf("English with turns: %+v", viewOf(en))
	}
}

// TestNewAsks: the helper's first reading (the defaults, "{}") asks the language and who chooses before the first
// page: the view says ask, over a save too, until the first action. A reading from the New sheet names its
// language and does not ask.
func TestNewAsks(t *testing.T) {
	g := newG(t, `{}`)
	if !viewOf(g).Ask {
		t.Fatal("the defaults' first page does not ask")
	}
	raw, err := g.Save()
	must(t, err)
	h, err := load(raw)
	must(t, err)
	if !viewOf(h.(*game)).Ask {
		t.Fatal("ask is lost over a save")
	}
	act(t, g, fmt.Sprintf(`{"a":"pick","i":%d}`, viewOf(g).Choices[0].I))
	if viewOf(g).Ask {
		t.Fatal("a reading under way still asks")
	}
	if raw, _ := g.Save(); strings.Contains(string(raw), `"ask"`) {
		t.Fatalf("a save under way holds ask: %s", raw)
	}
	for _, o := range []string{`{"lang":"de"}`, `{"lang":"en","names":["Anna","Ben"]}`} {
		if viewOf(newG(t, o)).Ask {
			t.Errorf("%s asks", o)
		}
	}
}

// TestChooserOrder: with 2, 3 and 4 names the chooser goes round in their order; a page back gives the choice back.
func TestChooserOrder(t *testing.T) {
	all := []string{"Anna", "Ben", "Cleo", "Dan"}
	for n := 2; n <= 4; n++ {
		names, _ := json.Marshal(all[:n])
		g := newG(t, `{"names":`+string(names)+`}`)
		var got []string
		for k := 0; k < 6 && viewOf(g).End == nil; k++ {
			v := viewOf(g)
			got = append(got, v.Chooser)
			act(t, g, fmt.Sprintf(`{"a":"pick","i":%d}`, v.Choices[0].I))
		}
		for k, c := range got {
			if c != all[k%n] {
				t.Fatalf("%d names: choosers %v", n, got)
			}
		}
		if len(got) < 2 {
			t.Fatalf("%d names: too short a way to test", n)
		}
		if v := viewOf(g); v.End == nil && v.Back {
			act(t, g, `{"a":"back"}`)
			if c := viewOf(g).Chooser; c != got[len(got)-1] {
				t.Fatalf("%d names: after a page back %q chooses, want %q", n, c, got[len(got)-1])
			}
		}
	}
	alone := newG(t, `{}`)
	act(t, alone, fmt.Sprintf(`{"a":"pick","i":%d}`, viewOf(alone).Choices[0].I))
	if viewOf(alone).Chooser != "" {
		t.Fatal("a reader alone gets a chooser line")
	}
}

// TestPageBack: back goes to the chapter start and no further; it never leaves an ending.
func TestPageBack(t *testing.T) {
	g := newG(t, `{"lang":"de"}`) // "{}" would ask on the start page only, and the page back does not ask
	refuse(t, g, `{"a":"back"}`)
	start := viewOf(g)
	act(t, g, fmt.Sprintf(`{"a":"pick","i":%d}`, start.Choices[0].I))
	if !viewOf(g).Back {
		t.Fatal("no page back one page after the start")
	}
	act(t, g, `{"a":"back"}`)
	if v := viewOf(g); !reflect.DeepEqual(v, start) {
		t.Fatalf("a page back does not give the page again:\n%+v\n%+v", v, start)
	}
	refuse(t, g, `{"a":"back"}`)

	goTo(t, g, laterChapter(g.b), "a later chapter")
	if viewOf(g).Back {
		t.Fatal("page back offered at a chapter start")
	}
	refuse(t, g, `{"a":"back"}`)
	v := viewOf(g)
	if v.Chapter == "" {
		t.Fatal("a chapter's first passage shows no chapter title")
	}
	act(t, g, fmt.Sprintf(`{"a":"pick","i":%d}`, v.Choices[0].I))
	if viewOf(g).Chapter != "" || viewOf(g).Picture != "" {
		t.Fatal("the chapter title or picture shows past the chapter's first passage")
	}
	act(t, g, `{"a":"back"}`)
	refuse(t, g, `{"a":"back"}`)

	goTo(t, g, isEnd, "an ending")
	if viewOf(g).Back {
		t.Fatal("page back offered at an ending")
	}
	refuse(t, g, `{"a":"back"}`)
}

func TestRefusedActions(t *testing.T) {
	g := newG(t, `{}`)
	v := viewOf(g)
	for _, a := range []string{
		`{"a":"pick"}`, `{"a":"pick","i":-1}`, `{"a":"pick","i":99}`, `{"a":"pick","i":"0"}`, `{"a":"jump"}`, `{}`,
		`{"a":"again","from":"chapter"}`, `{"a":"again","from":"start"}`, `{"a":"chapter"}`, `{"a":"chapter","n":999}`,
		`{"a":"pick","i":0,"x":1}`, `[]`, `{"a":"pick","i":0}{}`,
	} {
		refuse(t, g, a)
	}
	// a choice the page does not show (its condition false), when the book has one here
	for i := range g.cur().p.Choices {
		if !slices.ContainsFunc(v.Choices, func(c choiceView) bool { return c.I == i }) {
			refuse(t, g, fmt.Sprintf(`{"a":"pick","i":%d}`, i))
		}
	}
	// a chapter not reached
	for c := range g.b.Chapters {
		if c != g.b.beginChapter() {
			refuse(t, g, fmt.Sprintf(`{"a":"chapter","n":%d}`, c))
		}
	}
	goTo(t, g, isEnd, "an ending")
	refuse(t, g, `{"a":"pick","i":0}`)
	refuse(t, g, `{"a":"again","from":"middle"}`)
	refuse(t, g, `{"a":"again"}`)
}

// TestStaleIndex: an index from an older page is refused when that choice is not on the page now.
func TestStaleIndex(t *testing.T) {
	g := newG(t, `{}`)
	for k := 0; k < 40 && viewOf(g).End == nil; k++ {
		v := viewOf(g)
		shown := map[int]bool{}
		for _, c := range v.Choices {
			shown[c.I] = true
		}
		for i := 0; i < 6; i++ {
			if !shown[i] {
				refuse(t, g, fmt.Sprintf(`{"a":"pick","i":%d}`, i))
			}
		}
		act(t, g, fmt.Sprintf(`{"a":"pick","i":%d}`, v.Choices[len(v.Choices)-1].I))
	}
}

// TestAgainAndBookmarks: the chapter again from an ending, from the beginning, a bookmark that holds the pack of
// the first reading, the endings found and their count.
func TestAgainAndBookmarks(t *testing.T) {
	g := newG(t, `{"names":["Anna","Ben"]}`)
	goTo(t, g, laterChapter(g.b), "a later chapter")
	at := viewOf(g)
	ch := g.cur().p.Chapter
	firstSheet := at.Sheet
	if len(at.Chapters) != 2 || at.Chapters[1].N != ch || at.Chapters[1].Title != g.b.Chapters[ch] {
		t.Fatalf("bookmarks after reaching chapter %d: %+v", ch, at.Chapters)
	}
	goTo(t, g, isEnd, "an ending")
	end := viewOf(g)
	if end.End == nil || end.Found != 1 || end.Of < 2 || len(end.Choices) != 0 || end.Chooser != "" {
		t.Fatalf("ending: %+v", end)
	}
	if end.End.Title != g.cur().p.EndTitle || end.End.Kind != g.cur().p.End {
		t.Fatalf("ending's title and kind: %+v", end.End)
	}
	foundOne, unfound := 0, 0
	for _, e := range end.Endings {
		if e.Found {
			foundOne++
			if e.ID != g.cur().p.ID || e.Title == "" || e.Kind == "" {
				t.Fatalf("found ending: %+v", e)
			}
		} else {
			unfound++
			if e != (endingView{}) {
				t.Fatalf("an ending not found tells something: %+v", e)
			}
		}
	}
	if foundOne != 1 || unfound != end.Of-1 {
		t.Fatalf("endings: %d found, %d not", foundOne, unfound)
	}

	act(t, g, `{"a":"again","from":"chapter"}`)
	if v := viewOf(g); v.ID != at.ID || !slices.Equal(v.Sheet, firstSheet) || v.Back {
		t.Fatalf("again from the chapter: page %d sheet %v, want %d %v", v.ID, v.Sheet, at.ID, firstSheet)
	}
	goTo(t, g, isEnd, "an ending")
	act(t, g, `{"a":"again","from":"start"}`)
	if v := viewOf(g); v.ID != g.b.Start() || v.Found != 1 || len(v.Chapters) != 2 {
		t.Fatalf("again from the start: %+v", v)
	}

	// another way to the same chapter does not move its bookmark
	mark := slices.Clone(g.own().Marks[ch])
	act(t, g, fmt.Sprintf(`{"a":"chapter","n":%d}`, ch))
	if v := viewOf(g); v.ID != at.ID || !slices.Equal(v.Sheet, firstSheet) || v.Back {
		t.Fatalf("the bookmark: page %d sheet %v", v.ID, v.Sheet)
	}
	act(t, g, fmt.Sprintf(`{"a":"chapter","n":%d}`, g.b.beginChapter()))
	if viewOf(g).ID != g.b.Start() {
		t.Fatal("the beginning's bookmark does not lead to the start")
	}
	for _, path := range allRoutes(g.b, ch, 50) {
		h := newG(t, `{}`)
		h.s.Keep = g.s.Keep
		for _, i := range path {
			act(t, h, fmt.Sprintf(`{"a":"pick","i":%d}`, i))
		}
	}
	if !slices.Equal(g.own().Marks[ch], mark) {
		t.Fatal("a later way moved the bookmark")
	}

	// the keep passes to a new reading through the view
	keep, _ := json.Marshal(viewOf(g).Keep)
	n := newG(t, `{"keep":`+string(keep)+`}`)
	if v := viewOf(n); v.Found != 1 || len(v.Chapters) != 2 {
		t.Fatalf("the keep does not pass on: %+v", v)
	}
}

// allRoutes: up to max ways from the start to the first passage of chapter ch.
func allRoutes(b *Book, ch, most int) [][]int {
	var out [][]int
	var walk func(n node, path []int)
	walk = func(n node, path []int) {
		if len(out) >= most || n.p.End != "" || len(path) > 200 {
			return
		}
		if len(path) > 0 && n.p.HasChapter && n.p.Chapter == ch {
			out = append(out, slices.Clone(path))
			return
		}
		for _, i := range b.shown(n.p, n.st) {
			if next, err := b.step(n, i); err == nil {
				walk(next, append(path, i))
			}
		}
	}
	n, _ := b.begin()
	walk(n, nil)
	return out
}

// TestViewHidesNothing: the view holds what the page shows and nothing more: no hidden count, no flag, no
// passage it does not show, no choice whose condition is false, no title of an ending not found.
func TestViewHidesNothing(t *testing.T) {
	for _, lang := range langs {
		g := newG(t, `{"lang":"`+lang+`"}`)
		b := g.b
		w := b.walk()
		var hidden []string
		for _, c := range b.Counts {
			if c.Hidden {
				hidden = append(hidden, c.ID, c.Label)
			}
		}
		for _, n := range w.nodes {
			g.nodes = []node{{b.Passage(n.pid), n.st}}
			raw, err := json.Marshal(g.View())
			must(t, err)
			s := string(raw)
			// no string of the view is a hidden count's id or label, or a flag (the text may use the word)
			values := map[string]bool{}
			var collect func(x any)
			collect = func(x any) {
				switch x := x.(type) {
				case string:
					values[x] = true
				case []any:
					for _, y := range x {
						collect(y)
					}
				case map[string]any:
					for _, y := range x {
						collect(y)
					}
				}
			}
			var all any
			must(t, json.Unmarshal(raw, &all))
			collect(all)
			for _, h := range append(hidden, b.Flags...) {
				if h != "" && (values[h] || strings.Contains(s, `"`+h+`:`)) {
					t.Fatalf("%s %d: the view names %q", lang, n.pid, h)
				}
			}
			var keys map[string]json.RawMessage
			must(t, json.Unmarshal(raw, &keys))
			want := []string{"ask", "back", "book", "books", "changed", "chapter", "chapters", "choices", "chooser", "end",
				"endings", "found", "id", "keep", "lang", "names", "of", "picture", "sheet", "text", "title"}
			got := make([]string, 0, len(keys))
			for k := range keys {
				got = append(got, k)
			}
			slices.Sort(got)
			if !slices.Equal(got, want) {
				t.Fatalf("view fields %v", got)
			}
			v := g.View().(view)
			p := b.Passage(n.pid)
			shown := b.shown(p, n.st)
			for _, c := range v.Choices {
				if !slices.Contains(shown, c.I) {
					t.Fatalf("%s %d: a choice not shown is in the view", lang, n.pid)
				}
			}
			for k, c := range p.Choices {
				// (two choices may share a text, each under its own condition)
				sameShown := slices.ContainsFunc(v.Choices, func(x choiceView) bool { return x.Text == c.Text })
				if !slices.Contains(shown, k) && !sameShown && strings.Contains(s, jsonText(c.Text)) {
					t.Fatalf("%s %d: the text of a choice not shown is in the view", lang, n.pid)
				}
			}
			for _, it := range p.Items {
				// a text whose condition is false, the writer's claims and the warning's words stay out
				if it.Kind == "text" && len(it.Cond) > 0 && !b.holds(it.Cond, n.st) && strip(it.Text) != "" &&
					!slices.Contains(v.Text, it.Text) && strings.Contains(s, jsonText(it.Text)) {
					t.Fatalf("%s %d: a text whose condition is false is in the view", lang, n.pid)
				}
			}
			for _, e := range b.Passages {
				if e.End != "" && e.ID != p.ID && strings.Contains(s, jsonText(e.EndTitle)) {
					t.Fatalf("%s %d: the title of an ending not found is in the view", lang, n.pid)
				}
			}
		}
	}
}

func jsonText(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
