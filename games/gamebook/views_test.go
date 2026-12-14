package gamebook

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"gamespaper/games/numsquare"
)

// layoutKey: the parts of a view that change the page's layout. The sheet line is left out: of the pages that
// differ in it alone, the one with the longest sheet line stands for the others.
func layoutKey(v view) string {
	var choices []string
	for _, c := range v.Choices {
		choices = append(choices, c.Text)
	}
	end := ""
	if v.End != nil {
		end = v.End.Kind + "|" + v.End.Title
	}
	return strings.Join([]string{v.Lang, v.Chapter, v.Picture, end, strings.Join(v.Text, "\n"),
		strings.Join(choices, "\n"), fmt.Sprint(v.Back, len(v.Sheet))}, "\x00")
}

func sheetLen(v view) int { return utf8.RuneCountInString(strings.Join(v.Sheet, " · ")) }

// pageViews: every layout-different page of the book in one language, as a reader alone sees it from the start,
// in the order the walk first meets them; and the page with the longest sheet line.
func pageViews(t *testing.T, lang string) ([]view, view) {
	g := newG(t, `{"lang":"`+lang+`"}`)
	b := g.b
	at := map[string]int{}
	var out []view
	var longest view
	for _, n := range b.walk().nodes {
		p := b.Passage(n.pid)
		g.nodes = []node{{p, n.st}}
		v := viewOf(g)
		// the view of a page within a reading: page back everywhere but at a chapter start and an ending
		v.Back = p.ID != b.Start() && !p.HasChapter && p.End == ""
		if sheetLen(v) > sheetLen(longest) {
			longest = v
		}
		k := layoutKey(v)
		if i, ok := at[k]; ok {
			if sheetLen(v) > sheetLen(out[i]) {
				out[i] = v
			}
			continue
		}
		at[k] = len(out)
		out = append(out, v)
	}
	return out, longest
}

// TestQmlViews writes tools/qmltest/views_gamebook.js (NUMSQUARE_WRITE_VIEWS=1), the views its page test draws,
// and fails when the file is not the views of this build. The scenes, each in German and English:
// "first-<lang>" (a new reading), "page-<lang>-<n>" (every layout-different page, see pageViews), "sheet-<lang>"
// (the longest sheet line), "turns-<lang>" (four take turns, at a page with the most choices, Anna chooses),
// "end-<lang>" (an ending, one found), "bookmarks-<lang>" (a later chapter reached, one ending found, at that
// ending), "changed-<lang>" (a save of another text of the book) and "empty-<lang>" (the empty pack). In German
// alone: "ask-de" (the helper's first reading, made with the defaults: the page opens New over it).
func TestQmlViews(t *testing.T) {
	var scenes [][2]string
	add := func(name string, v any) {
		t.Helper()
		raw, err := json.Marshal(v)
		must(t, err)
		scenes = append(scenes, [2]string{name, string(raw)})
	}
	pages := 0
	for _, lang := range langs {
		first := newG(t, `{"lang":"`+lang+`"}`)
		add("first-"+lang, first.View())
		if lang == "de" {
			add("ask-de", newG(t, `{}`).View()) // the helper's first reading: the page asks first
		}

		all, longest := pageViews(t, lang)
		for i, v := range all {
			add(fmt.Sprintf("page-%s-%d", lang, i+1), v)
		}
		pages += len(all)
		add("sheet-"+lang, longest)

		turns := newG(t, `{"lang":"`+lang+`","names":["Anna","Ben","Cleo","Dan"]}`)
		goTo(t, turns, func(n node) bool { return len(turns.b.shown(n.p, n.st)) >= maxShown(turns.b) }, "the most choices")
		for viewOf(turns).Chooser != "Anna" {
			turns.s.Turn = (turns.s.Turn + 1) % 4
		}
		add("turns-"+lang, turns.View())

		end := newG(t, `{"lang":"`+lang+`"}`)
		goTo(t, end, isEnd, "an ending")
		add("end-"+lang, end.View())

		marks := newG(t, `{"lang":"`+lang+`"}`)
		goTo(t, marks, laterChapter(marks.b), "a later chapter")
		goTo(t, marks, isEnd, "an ending")
		add("bookmarks-"+lang, marks.View())

		m := saveMap(t, marks)
		m["stamp"] = "0000000000000000"
		changed, err := loadMap(m)
		must(t, err)
		add("changed-"+lang, changed.View())

		empty := newG(t, `{"lang":"`+lang+`"}`)
		goTo(t, empty, func(n node) bool { return empty.b.held(n.st) == 0 && n.p.End == "" }, "an empty pack")
		if !strings.HasSuffix(viewOf(empty).Sheet[0], emptyWord[lang]) {
			t.Fatalf("empty pack: %v", viewOf(empty).Sheet)
		}
		add("empty-"+lang, empty.View())
	}
	size := 0
	for _, sc := range scenes {
		size += len(sc[0]) + len(sc[1])
	}
	t.Logf("views: %d scenes, %d layout-different pages, %d bytes", len(scenes), pages, size)
	if err := numsquare.CheckViews("gamebook", scenes); err != nil {
		t.Fatal(err)
	}
}

func maxShown(b *Book) int {
	most := 0
	for _, n := range b.walk().nodes {
		most = max(most, len(n.choices))
	}
	return most
}
