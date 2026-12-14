// Package gamebook is Gamebook: a story in which the reader chooses the way. Each page shows a passage of the
// book and up to four choices; the pack, the time and the other things the story counts stand in one line
// beneath. A way ends at one of the book's endings; the endings found and the chapters reached stay. One reader
// alone or two to four who take turns. The books are plain text files in story/ (docs/story-format.md); the
// build checks every way through each of them (story_test.go).
package gamebook

import (
	"embed"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "gamebook", Title: "Gamebook", Blurb: "A story where you choose the way.", New: newGame, Load: load}
}

// The chapter pictures: pics/<book>-<chapter>.svg, drawn to PNG for the page.
//
//go:embed pics/*.svg
var picsFS embed.FS

func picture(book string, chapter int) string {
	name := fmt.Sprintf("%s-%d", book, chapter)
	if _, err := picsFS.Open("pics/" + name + ".svg"); err != nil {
		return ""
	}
	return name
}

type game struct {
	s       save
	vol     *volume
	b       *Book
	nodes   []node // the reading's chapter start first, then a node per choice taken
	baseLen int    // the choices from the start to the reading's chapter start
	changed bool   // the book's text changed since the save: the page says so once
}

type options struct {
	Book  string           `json:"book"`
	Lang  string           `json:"lang"`
	Names []string         `json:"names"`
	Keep  map[string]*keep `json:"keep"` // the endings found and the bookmarks, from the view of the last reading
}

func newGame(raw json.RawMessage, _ *rand.Rand) (kit.Game, error) {
	var o options
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	// The defaults (the helper's first game, "{}"): German, as the other word games, and the page opens the New
	// sheet over the first page, so the language and who chooses are asked before the reading begins.
	ask := o.Lang == ""
	if ask {
		o.Lang = "de"
	}
	if len(volumes) == 0 {
		return nil, kit.Errorf("no book to read")
	}
	if o.Book == "" {
		o.Book = volumes[0].id
	}
	v := volAt[o.Book]
	if v == nil {
		return nil, kit.Errorf("a book this game does not have")
	}
	if o.Lang != "de" && o.Lang != "en" {
		return nil, kit.Errorf("the book is in German or English")
	}
	if err := okNames(o.Names); err != nil {
		return nil, err
	}
	if len(o.Keep) > len(volumes)+16 {
		return nil, kit.Errorf("too many books")
	}
	keep, _ := cleanKeep(o.Keep, o.Lang, false)
	names := slices.Clone(o.Names)
	if names == nil {
		names = []string{}
	}
	g := &game{vol: v, b: v.langs[o.Lang], s: save{Book: o.Book, Stamp: v.stamp, Lang: o.Lang, Path: []int{}, Names: names, Keep: keep, Ask: ask}}
	g.own().read()
	g.s.From = g.b.beginChapter()
	if err := g.rebuild(); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *game) cur() node { return g.nodes[len(g.nodes)-1] }

// Act: {"a":"pick","i":N} takes the shown choice N (its index in the passage), {"a":"back"} goes one page back
// within the chapter, {"a":"again","from":"chapter"|"start"} reads again from an ending, {"a":"chapter","n":N}
// starts at a chapter reached before. A reading again and a chapter's start count one more reading (keep.Reads),
// as New does: the save of a second reading of the same way differs from the first, so the helper counts both.
func (g *game) Act(raw json.RawMessage) error {
	var a struct {
		A    string `json:"a"`
		I    *int   `json:"i"`
		From string `json:"from"`
		N    *int   `json:"n"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	ns := max(1, len(g.s.Names))
	switch a.A {
	case "pick":
		if a.I == nil {
			return kit.Errorf("which choice?")
		}
		n := g.cur()
		if n.p.End != "" || !slices.Contains(g.b.shown(n.p, n.st), *a.I) {
			return kit.Errorf("that choice is not on this page")
		}
		if len(g.s.Path)+g.baseLen >= maxPath {
			return kit.Errorf("the way is too long")
		}
		next, err := g.b.step(n, *a.I)
		if err != nil {
			return kit.Errorf("that choice is not on this page")
		}
		g.s.Path = append(g.s.Path, *a.I)
		g.nodes = append(g.nodes, next)
		g.s.Turn = (g.s.Turn + 1) % ns
		k := g.own()
		if next.p.End != "" && !slices.Contains(k.Found, next.p.ID) {
			k.Found = append(k.Found, next.p.ID)
			k.Kinds[next.p.ID] = next.p.End
		}
		if ch := next.p.Chapter; next.p.HasChapter && ch != g.b.beginChapter() && k.Marks[ch] == nil {
			base, _ := g.base()
			k.Marks[ch] = append(slices.Clone(base), g.s.Path...)
		}
	case "back":
		if !g.canBack() {
			return kit.Errorf("no page back from here")
		}
		g.s.Path = g.s.Path[:len(g.s.Path)-1]
		g.nodes = g.nodes[:len(g.nodes)-1]
		g.s.Turn = (g.s.Turn + ns - 1) % ns
	case "again":
		if g.cur().p.End == "" {
			return kit.Errorf("the story has not ended")
		}
		switch a.From {
		case "chapter":
			l := g.backLimit()
			g.s.Path, g.nodes = g.s.Path[:l], g.nodes[:l+1]
		case "start":
			g.s.From, g.s.Path = g.b.beginChapter(), []int{}
			if err := g.rebuild(); err != nil {
				return err
			}
		default:
			return kit.Errorf("again from the chapter or from the start")
		}
		g.own().read()
	case "chapter":
		if a.N == nil {
			return kit.Errorf("which chapter?")
		}
		if _, ok := g.own().Marks[*a.N]; !ok && *a.N != g.b.beginChapter() {
			return kit.Errorf("a chapter not reached yet")
		}
		old, oldPath := g.s.From, g.s.Path
		g.s.From, g.s.Path = *a.N, []int{}
		if err := g.rebuild(); err != nil {
			g.s.From, g.s.Path = old, oldPath
			return err
		}
		g.own().read()
	default:
		return kit.Errorf("unknown action")
	}
	g.changed, g.s.Ask = false, false
	return nil
}

// canBack: a page back stays within the chapter and never leaves an ending.
func (g *game) canBack() bool {
	return g.cur().p.End == "" && len(g.s.Path) > g.backLimit()
}

// The view: what the page shows, and nothing it does not: the text and the choices shown in this state, an
// ending's title only once found.
type endView struct {
	Kind  string `json:"kind"`
	Title string `json:"title"`
}

type choiceView struct {
	I    int    `json:"i"`
	Text string `json:"text"`
}

type chapterView struct {
	N     int    `json:"n"`
	Title string `json:"title"`
}

type endingView struct {
	ID    int    `json:"id"`    // 0 until found
	Kind  string `json:"kind"`  // "" until found
	Title string `json:"title"` // "" until found
	Found bool   `json:"found"`
}

type bookView struct {
	ID string `json:"id"`
	De string `json:"de"`
	En string `json:"en"`
}

type view struct {
	Book     string           `json:"book"`
	Books    []bookView       `json:"books"`
	Title    string           `json:"title"`
	Lang     string           `json:"lang"`
	ID       int              `json:"id"`
	Chapter  string           `json:"chapter"` // the chapter's title on its first passage, else ""
	Picture  string           `json:"picture"` // pics/<picture>-144.png on a chapter's first passage, else ""
	End      *endView         `json:"end"`
	Text     []string         `json:"text"`
	Choices  []choiceView     `json:"choices"`
	Sheet    []string         `json:"sheet"`
	Back     bool             `json:"back"`
	Chooser  string           `json:"chooser"` // who chooses now when they take turns, else ""
	Names    []string         `json:"names"`
	Found    int              `json:"found"`
	Of       int              `json:"of"`
	Chapters []chapterView    `json:"chapters"` // the chapters reached, the beginning first
	Endings  []endingView     `json:"endings"`
	Changed  bool             `json:"changed"`
	Ask      bool             `json:"ask"`  // a reading with the defaults, nothing done yet: the page opens New
	Keep     map[string]*keep `json:"keep"` // passed back to New by the start sheet
}

// The words of the sheet line that the book does not give.
var emptyWord = map[string]string{"de": "leer", "en": "empty"}

func (b *Book) sheet(st state) []string {
	name := b.Head["packname"]
	if name == "" {
		name = map[string]string{"de": "Rucksack", "en": "Pack"}[b.Head["lang"]]
	}
	var held []string
	for i, t := range b.Things {
		if st.things[i] {
			held = append(held, t.Word)
		}
	}
	line := emptyWord[b.Head["lang"]]
	if len(held) > 0 {
		line = strings.Join(held, ", ")
	}
	out := []string{name + ": " + line}
	for i, c := range b.Counts {
		if !c.Hidden {
			out = append(out, c.Label+": "+c.Words[st.counts[i]-c.Lo])
		}
	}
	return out
}

func (g *game) View() any {
	n, b := g.cur(), g.b
	v := view{Book: g.s.Book, Title: b.Head["title"], Lang: g.s.Lang, ID: n.p.ID, Text: b.paragraphs(n.p, n.st),
		Choices: []choiceView{}, Sheet: b.sheet(n.st), Back: g.canBack(), Names: g.s.Names, Changed: g.changed,
		Ask: g.s.Ask, Keep: g.s.Keep}
	for _, vol := range volumes {
		v.Books = append(v.Books, bookView{vol.id, vol.langs["de"].Head["title"], vol.langs["en"].Head["title"]})
	}
	if n.p.HasChapter {
		v.Chapter, v.Picture = b.Chapters[n.p.Chapter], picture(g.s.Book, n.p.Chapter)
	}
	if n.p.End != "" {
		v.End = &endView{n.p.End, n.p.EndTitle}
	} else {
		for _, i := range b.shown(n.p, n.st) {
			v.Choices = append(v.Choices, choiceView{i, n.p.Choices[i].Text})
		}
		if len(g.s.Names) > 1 {
			v.Chooser = g.s.Names[g.s.Turn]
		}
	}
	k := g.own()
	begin := b.beginChapter()
	title := b.Chapters[begin]
	if title == "" {
		title = b.Head["title"]
	}
	v.Chapters = []chapterView{{begin, title}}
	for _, c := range sortedChapters(k.Marks) {
		v.Chapters = append(v.Chapters, chapterView{c, b.Chapters[c]})
	}
	v.Endings = []endingView{}
	for _, p := range b.Passages {
		if p.End == "" {
			continue
		}
		var e endingView // an ending not found shows only that it is there
		if slices.Contains(k.Found, p.ID) {
			e = endingView{p.ID, p.End, p.EndTitle, true}
			v.Found++
		}
		v.Endings = append(v.Endings, e)
		v.Of++
	}
	return v
}
