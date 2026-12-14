package gamebook

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// played: a reading with three on the tablet that has reached a later chapter, found an ending and stands on the
// page after the chapter start of a second reading.
func played(t testing.TB) *game {
	t.Helper()
	return playedIn(t, "de")
}

func playedIn(t testing.TB, lang string) *game {
	t.Helper()
	g := newG(t, `{"lang":"`+lang+`","names":["Anna","Ben","Cleo"]}`)
	goTo(t, g, laterChapter(g.b), "a later chapter")
	goTo(t, g, isEnd, "an ending")
	act(t, g, `{"a":"again","from":"chapter"}`)
	act(t, g, fmt.Sprintf(`{"a":"pick","i":%d}`, viewOf(g).Choices[0].I))
	return g
}

func saveMap(t testing.TB, g *game) map[string]any {
	t.Helper()
	raw, err := g.Save()
	must(t, err)
	var m map[string]any
	must(t, json.Unmarshal(raw, &m))
	return m
}

func loadMap(m map[string]any) (*game, error) {
	raw, _ := json.Marshal(m)
	g, err := load(raw)
	if err != nil {
		return nil, err
	}
	return g.(*game), nil
}

func TestSaveRoundTrip(t *testing.T) {
	for _, g := range []*game{newG(t, `{}`), newG(t, `{"lang":"en"}`), played(t)} {
		raw, err := g.Save()
		must(t, err)
		h, err := load(raw)
		must(t, err)
		if !reflect.DeepEqual(h.View(), g.View()) {
			t.Fatalf("the view changes over a save:\n%+v\n%+v", h.View(), g.View())
		}
		again, _ := h.Save()
		if string(again) != string(raw) {
			t.Fatalf("the save changes over a load:\n%s\n%s", raw, again)
		}
	}
	// the save holds the way, not the story's state
	m := saveMap(t, played(t))
	for _, k := range []string{"book", "stamp", "lang", "from", "path", "names", "turn", "keep"} {
		if _, ok := m[k]; !ok {
			t.Fatalf("save lacks %q", k)
		}
	}
	if len(m) != 8 {
		t.Fatalf("save has fields %v", m)
	}
}

// TestLoadHostile: a save that does not hold is refused whole; unknown books and endings are dropped.
func TestLoadHostile(t *testing.T) {
	base := saveMap(t, played(t))
	book := base["book"].(string)
	ch := fmt.Sprint(int(base["from"].(float64)))
	set := func(k string, v any) func(map[string]any) {
		return func(m map[string]any) { m[k] = v }
	}
	long := make([]int, maxPath+1)
	bad := map[string]func(map[string]any){
		"wrong book":          set("book", "no-such-book"),
		"no book":             func(m map[string]any) { delete(m, "book") },
		"wrong lang":          set("lang", "fr"),
		"index not shown":     func(m map[string]any) { m["path"] = append(m["path"].([]any), 99) },
		"negative index":      set("path", []int{-1}),
		"path too long":       set("path", long),
		"path not a list":     set("path", "0,1"),
		"one name":            set("names", []string{"Anna"}),
		"five names":          set("names", []string{"A", "B", "C", "D", "E"}),
		"empty name":          set("names", []string{"Anna", ""}),
		"name too long":       set("names", []string{"Anna", strings.Repeat("x", 13)}),
		"name with a control": set("names", []string{"Anna", "B\n"}),
		"turn past names":     set("turn", 3),
		"negative turn":       set("turn", -1),
		"turn alone":          func(m map[string]any) { m["names"] = []string{}; m["turn"] = 1 },
		"chapter not reached": set("from", 999),
		"unknown field":       set("x", 1),
		"a bookmark elsewhere": func(m map[string]any) {
			m["keep"].(map[string]any)[book].(map[string]any)["marks"].(map[string]any)[ch] = []int{}
		},
		"a bookmark not shown": func(m map[string]any) {
			m["keep"].(map[string]any)[book].(map[string]any)["marks"].(map[string]any)[ch] = []int{99}
		},
		"a bookmark of no chapter": func(m map[string]any) {
			m["keep"].(map[string]any)[book].(map[string]any)["marks"].(map[string]any)["77"] = []int{}
		},
		"a bookmark too long": func(m map[string]any) {
			m["keep"].(map[string]any)[book].(map[string]any)["marks"].(map[string]any)[ch] = long
		},
		"too many books": func(m map[string]any) {
			k := m["keep"].(map[string]any)
			for i := 0; i < 40; i++ {
				k[fmt.Sprint("b", i)] = map[string]any{}
			}
		},
	}
	// A choice the passage holds but does not show (its condition fails on this way): the way there loads, the
	// way with it does not.
	b := volAt[book].langs[base["lang"].(string)]
	hidden := func(n node) int {
		for i, c := range n.p.Choices {
			if !slices.Contains(b.shown(n.p, n.st), i) && b.Passage(c.To) != nil {
				return i
			}
		}
		return -1
	}
	start, _ := b.begin()
	way, ok := route(b, start, func(n node) bool { return hidden(n) >= 0 })
	if !ok {
		t.Fatal("the book has no choice hidden by its condition")
	}
	nodes, err := b.replay(way)
	if err != nil {
		t.Fatal(err)
	}
	fromStart := func(path []int) func(map[string]any) {
		return func(m map[string]any) {
			m["from"], m["path"], m["names"], m["turn"] = b.beginChapter(), path, []string{}, 0
		}
	}
	m0 := saveMap(t, played(t))
	fromStart(way)(m0)
	if _, err := loadMap(m0); err != nil {
		t.Fatalf("the way to a hidden choice: %v", err)
	}
	bad["a choice whose condition fails"] = fromStart(append(slices.Clone(way), hidden(nodes[len(nodes)-1])))

	for name, f := range bad {
		m := saveMap(t, played(t))
		f(m)
		if _, err := loadMap(m); err == nil {
			t.Errorf("%s: loaded, want a refusal", name)
		}
	}
	for _, raw := range []string{``, `{}`, `null`, `[]`, `{"book":1}`, `{"path":[1]} {}`, strings.Repeat("[", 5000)} {
		if _, err := load([]byte(raw)); err == nil {
			t.Errorf("%q: loaded", raw)
		}
	}

	// dropped, not refused: endings that are none, a book this game does not have, an ending twice
	m := saveMap(t, played(t))
	k := m["keep"].(map[string]any)
	own := k[book].(map[string]any)
	found := own["found"].([]any)
	own["found"] = append(found, 99999, found[0], float64(base["from"].(float64)))
	k["no-such-book"] = map[string]any{"found": []int{1}}
	g, err := loadMap(m)
	must(t, err)
	if v := viewOf(g); v.Found != len(found) || len(g.s.Keep) != 1 {
		t.Fatalf("dropped: found %d, keep %v", v.Found, g.s.Keep)
	}
}

// TestLoadChangedStamp: a save of another text of the book starts the reading again, says so once and keeps the
// endings found; its bookmarks are gone (their ways may lead elsewhere now).
func TestLoadChangedStamp(t *testing.T) {
	m := saveMap(t, played(t))
	m["stamp"] = "0000000000000000"
	m["path"] = []int{99, 99} // the old way is not read
	k := m["keep"].(map[string]any)[m["book"].(string)].(map[string]any)
	k["stamp"] = "0000000000000000"
	g, err := loadMap(m)
	must(t, err)
	v := viewOf(g)
	if !v.Changed || v.ID != g.b.Start() || v.Found != 1 || len(v.Chapters) != 1 || v.Back {
		t.Fatalf("changed book: %+v", v)
	}
	if g.s.Stamp != g.vol.stamp || g.own().Stamp != g.vol.stamp {
		t.Fatal("the save keeps the old stamp")
	}
	raw, _ := g.Save()
	h, err := load(raw)
	must(t, err)
	if viewOf(h.(*game)).Changed {
		t.Fatal("the change is told twice")
	}
	act(t, g, fmt.Sprintf(`{"a":"pick","i":%d}`, v.Choices[0].I))
	if viewOf(g).Changed {
		t.Fatal("the change is told after a page turn")
	}
	// a keep of a changed book that comes from the start sheet keeps its endings and drops its marks
	n := newG(t, `{"keep":{"`+g.s.Book+`":{"stamp":"x","found":[`+fmt.Sprint(g.own().Found[0])+`],"marks":{"2":[0]}}}}`)
	if v := viewOf(n); v.Found != 1 || len(v.Chapters) != 1 {
		t.Fatalf("new reading with an old keep: %+v", v)
	}
}

// FuzzLoad: no save makes load panic; a save it takes saves the same again and gives a view.
func FuzzLoad(f *testing.F) {
	for _, g := range []*game{newG(f, `{}`), newG(f, `{"lang":"en","names":["Anna","Ben"]}`), played(f)} {
		raw, _ := g.Save()
		f.Add(raw)
	}
	// a save of the shipped book with no stamps: written before the stamp, its marks go and its way restarts
	old := saveMap(f, played(f))
	delete(old, "stamp")
	for _, k := range old["keep"].(map[string]any) {
		delete(k.(map[string]any), "stamp")
	}
	raw, _ := json.Marshal(old)
	f.Add(raw)
	f.Fuzz(func(t *testing.T, data []byte) {
		g, err := load(data)
		if err != nil {
			return
		}
		raw, err := g.Save()
		if err != nil {
			t.Fatal(err)
		}
		h, err := load(raw)
		if err != nil {
			t.Fatalf("a save of a loaded game does not load: %v\n%s", err, raw)
		}
		again, _ := h.Save()
		if string(again) != string(raw) {
			t.Fatalf("the save changes over a load:\n%s\n%s", raw, again)
		}
		if _, err := json.Marshal(h.View()); err != nil {
			t.Fatal(err)
		}
	})
}

// FuzzParse: no text makes the parser panic; a book without faults begins and takes its first choices.
func FuzzParse(f *testing.F) {
	entries, _ := storyFS.ReadDir("story")
	for _, e := range entries {
		raw, _ := storyFS.ReadFile("story/" + e.Name())
		f.Add(raw)
	}
	f.Add([]byte(testHead + "== 1\nA.\n> 2 | Go.\n== 2 end good: Home\nB.\n"))
	f.Add([]byte("\ufeffbook: x\n== 1\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		b := Parse("fuzz.de.story", data)
		b.CheckIDs()
		if len(b.Errors) > 0 {
			return
		}
		n, err := b.begin()
		for k := 0; err == nil && k < 50 && n.p.End == ""; k++ {
			shown := b.shown(n.p, n.st)
			if len(shown) == 0 {
				break
			}
			n, err = b.step(n, shown[k%len(shown)])
		}
		if err == nil {
			_ = b.sheet(n.st)
		}
	})
}

// useVolume puts the book read from the two files in place of the book with its id, or beside the shipped ones,
// for the rest of the test; the shipped books come back after it.
func useVolume(t *testing.T, de, en string) *volume {
	t.Helper()
	id := Parse("x.de.story", []byte(de)).Head["book"]
	v := makeVolume(id, map[string][]byte{"de": []byte(de), "en": []byte(en)})
	if v == nil {
		t.Fatalf("the book %q does not read", id)
	}
	oldAt, oldList := volAt[id], volumes
	volumes = slices.Clone(volumes)
	if i := slices.Index(volumes, oldAt); i >= 0 {
		volumes[i] = v
	} else {
		volumes = append(volumes, v)
	}
	volAt[id] = v
	t.Cleanup(func() {
		volumes = oldList
		if oldAt == nil {
			delete(volAt, id)
		} else {
			volAt[id] = oldAt
		}
	})
	return v
}

// shippedFiles: the two files of the first shipped book, the book the other tests read.
func shippedFiles(t *testing.T) (de, en string) {
	t.Helper()
	id := shipped(t).id
	d, err1 := storyFS.ReadFile("story/" + id + ".de.story")
	e, err2 := storyFS.ReadFile("story/" + id + ".en.story")
	if err1 != nil || err2 != nil {
		t.Fatal(err1, err2)
	}
	return string(d), string(e)
}

// withParagraph: the text with a paragraph put first into passage id; prose only, the way stays the same.
func withParagraph(t *testing.T, text string, id int, para string) string {
	t.Helper()
	loc := regexp.MustCompile(`(?m)^== ` + fmt.Sprint(id) + `\b[^\n]*\n`).FindStringIndex(text)
	if loc == nil {
		t.Fatalf("no passage %d", id)
	}
	return text[:loc[1]] + para + "\n\n" + text[loc[1]:]
}

// The place of a reading: what a fix of the text must keep.
type place struct {
	From  int
	Path  []int
	Names []string
	Turn  int
	ID    int
	Keep  string
}

func placeOf(t *testing.T, g *game) place {
	t.Helper()
	k, err := json.Marshal(g.s.Keep)
	must(t, err)
	return place{g.s.From, g.s.Path, g.s.Names, g.s.Turn, g.cur().p.ID, string(k)}
}

// TestLoadAcrossProse: a fix of the text, in German, in English or in both, keeps the stamp, and a save loads
// on the same page with the way, the chapters, the bookmarks and the endings found; the page shows the new text
// and says nothing of a change.
func TestLoadAcrossProse(t *testing.T) {
	de, en := shippedFiles(t)
	for _, lang := range []string{"de", "en"} {
		g := playedIn(t, lang)
		if len(g.own().Marks) == 0 || len(g.own().Found) == 0 || len(g.s.Path) == 0 {
			t.Fatalf("%s: the played reading holds no bookmark, ending or way: %+v", lang, g.s)
		}
		raw, err := g.Save()
		must(t, err)
		before, id := placeOf(t, g), g.cur().p.ID
		paras := map[string]string{"de": "Anna sieht sich noch einmal um.", "en": "Anna looks round once more."}
		for _, edit := range [][]string{{"de"}, {"en"}, {"de", "en"}} {
			t.Run(lang+" save, "+strings.Join(edit, "+")+" fixed", func(t *testing.T) {
				d, e := de, en
				if slices.Contains(edit, "de") {
					d = withParagraph(t, d, id, paras["de"])
				}
				if slices.Contains(edit, "en") {
					e = withParagraph(t, e, id, paras["en"])
				}
				v := useVolume(t, d, e)
				if v.stamp != g.vol.stamp {
					t.Fatalf("a fix of the text changes the stamp: %s, was %s", v.stamp, g.vol.stamp)
				}
				h, err := load(raw)
				must(t, err)
				hg := h.(*game)
				view := viewOf(hg)
				if got := placeOf(t, hg); !reflect.DeepEqual(got, before) || view.Changed || len(view.Chapters) != 1+len(g.own().Marks) {
					t.Fatalf("the place changes over a fix of the text:\n%+v\n%+v\nchanged %v", got, before, view.Changed)
				}
				if got := slices.Contains(view.Text, paras[lang]); got != slices.Contains(edit, lang) {
					t.Fatalf("the page shows the new paragraph: %v, text %q", got, view.Text)
				}
				again, _ := h.Save()
				if string(again) != string(raw) {
					t.Fatalf("the save changes over a fix of the text:\n%s\n%s", raw, again)
				}
			})
		}
	}
}

// TestLoadAcrossStructure: a change of the way restarts the reading once with the sentence that the book changed;
// the endings found stay when their numbers are still endings of the same kind, the others go; the bookmarks go;
// the count of readings stays. An old save (a stamp of the whole text, no kinds, no count) does the same once.
func TestLoadAcrossStructure(t *testing.T) {
	de, en := shippedFiles(t)
	b := shipped(t).langs["de"]
	var ends []int
	for _, p := range b.Passages {
		if p.End != "" {
			ends = append(ends, p.ID)
		}
	}
	if len(ends) < 2 {
		t.Fatal("the trial has fewer than two endings")
	}
	// a save that found every ending, with a bookmark and a way into a later chapter
	g := played(t)
	k := g.own()
	for _, e := range ends {
		if !slices.Contains(k.Found, e) {
			k.Found = append(k.Found, e)
			k.Kinds[e] = b.Passage(e).End
		}
	}
	k.Reads = 7
	raw, err := g.Save()
	must(t, err)

	other := func(kind string) string {
		if kind == "good" {
			return "bad"
		}
		return "good"
	}
	turned, kept := ends[0], ends[1:]
	kindLine := func(text string) string {
		rx := regexp.MustCompile(`(?m)^== ` + fmt.Sprint(turned) + ` end (\w+):`)
		m := rx.FindStringSubmatch(text)
		if m == nil {
			t.Fatalf("no ending %d", turned)
		}
		return rx.ReplaceAllString(text, "== "+fmt.Sprint(turned)+" end "+other(m[1])+":")
	}
	morePack := func(text string) string {
		rx := regexp.MustCompile(`(?m)^pack: (\d+)$`)
		m := rx.FindStringSubmatch(text)
		if m == nil {
			t.Fatal("no pack line")
		}
		var n int
		fmt.Sscan(m[1], &n)
		return rx.ReplaceAllString(text, fmt.Sprintf("pack: %d", n+1))
	}
	cases := map[string]struct {
		de, en string
		found  []int
	}{
		"the pack holds one more":  {morePack(de), morePack(en), append([]int{turned}, kept...)},
		"an ending turns its kind": {kindLine(de), kindLine(en), kept},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			v := useVolume(t, c.de, c.en)
			if v.stamp == g.vol.stamp {
				t.Fatal("a change of the way keeps the stamp")
			}
			h, err := load(raw)
			must(t, err)
			hg := h.(*game)
			view := viewOf(hg)
			if !view.Changed || view.ID != hg.b.Start() || len(hg.s.Path) != 0 || len(view.Chapters) != 1 || view.Back {
				t.Fatalf("the reading does not start again: %+v", view)
			}
			got := slices.Sorted(slices.Values(hg.own().Found))
			if want := slices.Sorted(slices.Values(c.found)); !slices.Equal(got, want) {
				t.Fatalf("found %v, want %v", got, want)
			}
			if len(hg.own().Kinds) != len(got) || hg.own().Reads != 7 || hg.own().Stamp != v.stamp || hg.s.Stamp != v.stamp {
				t.Fatalf("keep %+v", hg.own())
			}
			again, _ := h.Save()
			h2, err := load(again)
			must(t, err)
			if viewOf(h2.(*game)).Changed {
				t.Fatal("the change is told twice")
			}
		})
	}

	// an old save: its stamp was taken over the whole text, it has no kinds and no count of readings
	t.Run("an old save", func(t *testing.T) {
		m := saveMap(t, g)
		m["stamp"] = "0123456789abcdef"
		own := m["keep"].(map[string]any)[g.s.Book].(map[string]any)
		own["stamp"] = "0123456789abcdef"
		delete(own, "kinds")
		delete(own, "reads")
		h, err := loadMap(m)
		must(t, err)
		view := viewOf(h)
		if !view.Changed || view.ID != h.b.Start() || view.Found != len(ends) || len(view.Chapters) != 1 || h.own().Reads != 0 {
			t.Fatalf("an old save: %+v, keep %+v", view, h.own())
		}
	})
}

// A passage that opens the first chapter again records no bookmark for it (the first chapter is read from the
// start), so the save of such a reading loads.
func TestFirstChapterAgain(t *testing.T) {
	body := func(lang string) string {
		return strings.Replace(testHead, "lang: en", "lang: "+lang, 1) + `== 1 chapter 1
Home.
> 2 | Out.

== 2 chapter 2
Away.
> 3 | Back home.

== 3 chapter 1
Home again.
> 4 | Rest.

== 4 end good: Rest
Rest.
`
	}
	useVolume(t, body("de"), body("en"))
	g := newG(t, `{"book":"test","lang":"en"}`)
	for range 3 {
		act(t, g, `{"a":"pick","i":0}`)
	}
	if _, ok := g.own().Marks[1]; ok || len(g.own().Marks) != 1 {
		t.Fatalf("marks %v", g.own().Marks)
	}
	raw, err := g.Save()
	must(t, err)
	if _, err := load(raw); err != nil {
		t.Fatalf("the save after the first chapter again: %v", err)
	}
}

// TestReadingsCount: each reading begun counts once: New, a reading again from the chapter or the start and a
// bookmark's start; so two readings of the same way give two saves. A save without the count loads as 0, a count
// out of range is refused.
func TestReadingsCount(t *testing.T) {
	g := newG(t, `{}`)
	if g.own().Reads != 1 {
		t.Fatalf("New: %d", g.own().Reads)
	}
	goTo(t, g, isEnd, "an ending")
	first, _ := g.Save()
	act(t, g, `{"a":"again","from":"start"}`)
	goTo(t, g, isEnd, "an ending")
	second, _ := g.Save()
	if string(first) == string(second) || g.own().Reads != 2 {
		t.Fatalf("two readings of the same way save the same:\n%s", first)
	}
	act(t, g, `{"a":"again","from":"chapter"}`)
	if g.own().Reads != 3 {
		t.Fatalf("again from the chapter: %d", g.own().Reads)
	}
	p := played(t)
	n := p.own().Reads
	ch := sortedChapters(p.own().Marks)[0]
	act(t, p, fmt.Sprintf(`{"a":"chapter","n":%d}`, ch))
	if p.own().Reads != n+1 {
		t.Fatalf("a bookmark's start: %d, was %d", p.own().Reads, n)
	}
	refuse(t, p, `{"a":"chapter","n":999}`) // a refused start counts nothing (refuse compares the saves)

	m := saveMap(t, p)
	own := m["keep"].(map[string]any)[p.s.Book].(map[string]any)
	delete(own, "reads")
	h, err := loadMap(m)
	must(t, err)
	if h.own().Reads != 0 {
		t.Fatalf("a save without the count: %d", h.own().Reads)
	}
	for _, bad := range []any{-1, maxReads + 1} {
		own["reads"] = bad
		if _, err := loadMap(m); err == nil {
			t.Fatalf("a count of %v loads", bad)
		}
	}
	// New takes the count on from the last reading's keep and counts itself
	k, _ := json.Marshal(p.s.Keep)
	q := newG(t, `{"keep":`+string(k)+`}`)
	if q.own().Reads != p.own().Reads+1 {
		t.Fatalf("New after a reading: %d, was %d", q.own().Reads, p.own().Reads)
	}
	own["reads"] = maxReads
	full, err := loadMap(m)
	must(t, err)
	act(t, full, `{"a":"chapter","n":`+fmt.Sprint(ch)+`}`)
	if full.own().Reads != maxReads {
		t.Fatalf("the count passes its bound: %d", full.own().Reads)
	}
}
