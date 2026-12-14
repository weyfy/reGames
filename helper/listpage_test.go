package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Tests of pack E2 that read the screen's QML text (the pattern of who_test.go): the list's tabs and an old
// saved tab name, the level names, and the end card.

func readShell(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("../shell/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// listTabs reads the tab ids, the alias map and the kinds map of shell/ListPage.qml.
func listTabs(t *testing.T) (tabs []string, alias map[string]string, kinds map[string]string) {
	t.Helper()
	src := readShell(t, "ListPage.qml")
	for _, m := range regexp.MustCompile(`\{ id: "(\w+)", title: "([^"]+)" \}`).FindAllStringSubmatch(src, -1) {
		tabs = append(tabs, m[1])
	}
	alias = map[string]string{}
	if m := regexp.MustCompile(`property var alias: \(\{([^}]*)\}\)`).FindStringSubmatch(src); m != nil {
		for _, p := range regexp.MustCompile(`(\w+): "(\w+)"`).FindAllStringSubmatch(m[1], -1) {
			alias[p[1]] = p[2]
		}
	}
	kinds = map[string]string{}
	if m := regexp.MustCompile(`(?s)property var kinds: \(\{(.*?)\}\)`).FindStringSubmatch(src); m != nil {
		for _, p := range regexp.MustCompile(`(\w+): "(\w+)"`).FindAllStringSubmatch(m[1], -1) {
			kinds[p[1]] = p[2]
		}
	}
	if len(tabs) == 0 || len(kinds) == 0 {
		t.Fatal("shell/ListPage.qml: tabs or kinds not found")
	}
	return
}

// An old Prefs.listTab value still opens a sensible tab: "table" (the tab of table games, later "Cards and
// dice") opens Cards, "tool" and an unknown name open Board; the new tabs open themselves. The rule is
// ListPage.qml's `tab`: alias first, then a known tab, else "board".
func TestListOldTabNameOpensASensibleTab(t *testing.T) {
	tabs, alias, _ := listTabs(t)
	src := readShell(t, "ListPage.qml")
	if !strings.Contains(src, `const t = alias[Prefs.listTab] || Prefs.listTab`) ||
		!strings.Contains(src, `return tabs.some(x => x.id === t) ? t : "board"`) {
		t.Fatal("shell/ListPage.qml: the tab no longer resolves an old name by alias, then a known tab, else board")
	}
	open := func(saved string) string {
		n := saved
		if a, ok := alias[saved]; ok {
			n = a
		}
		for _, x := range tabs {
			if x == n {
				return n
			}
		}
		return "board"
	}
	for saved, want := range map[string]string{
		"table": "cards", "tool": "board", "nonsense": "board", "": "board",
		"together": "together", "board": "board", "cards": "cards", "dice": "dice", "puzzle": "puzzle", "words": "words",
	} {
		if got := open(saved); got != want {
			t.Errorf("Prefs.listTab %q opens %q, want %q", saved, got, want)
		}
	}
}

// "Cards and dice" is two tabs, Cards and Dice; one page holds 2 columns of 7 rows upright and 3 columns of 5
// rows on its side (shell/ListPage.qml's field at 1620 x 2160). Each tab has the pages this test names.
func TestListCardsAndDiceAreTwoTabsOfOnePage(t *testing.T) {
	tabs, _, kinds := listTabs(t)
	src := readShell(t, "ListPage.qml")
	if strings.Contains(src, `title: "Cards and dice"`) {
		t.Error(`shell/ListPage.qml: the tab "Cards and dice" is still there`)
	}
	has := map[string]bool{}
	for _, x := range tabs {
		has[x] = true
	}
	if !has["cards"] || !has["dice"] {
		t.Fatalf("tabs %v: want both cards and dice", tabs)
	}
	list, err := os.ReadFile("../games.list")
	if err != nil {
		t.Fatal(err)
	}
	count := map[string]int{}
	for _, l := range strings.Split(string(list), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		k := kinds[l]
		if k == "" {
			k = "board"
		}
		count[k]++
	}
	// One page holds 14 tiles upright (2 x 7) and 15 on its side (3 x 5). A tab with more has a pager and then
	// holds 12 a page both ways; its pages share the rows evenly. tools/qmltest/tst_listblurbs.qml reads these
	// numbers from the page itself, so this table and the page stay in step.
	const upright, paged = 2 * 7, 12
	pagesOf := func(n int) int {
		if n <= upright {
			return 1
		}
		return (n + paged - 1) / paged
	}
	// Cards: two pages since the card duels (pack G2), 25 games on three pages since Durak and Gin (pack G30). Puzzles: two pages since the puzzle shelf (pack G4), 19
	// games since the number squares (pack G18), 25 on three pages since the place puzzles (pack G20) and the
	// line puzzles (pack G21), 27 with the logic grid and the maze (packs G23, G24), 28 with Deep halls together
	// (pack G26). Board: two pages, 23 games since Losing chess and Plakoto (pack G17), 24 since Sprouts (pack G25):
	// the last that fits two pages; three pages since Star jumps (pack G29), 25 games. Words: 11 games since the
	// word games (pack G22), 12 with the quiz (pack G27), 13 with the gamebook (pack G28), still one page (14 fit
	// upright, 15 on its side).
	for k, want := range map[string]int{"cards": 3, "dice": 1, "puzzle": 3, "board": 3, "words": 1} {
		if n := count[k]; n == 0 || pagesOf(n) != want {
			t.Errorf("tab %s holds %d games on %d page(s); want %d page(s) (%d on one page, then %d a page)", k, n, pagesOf(n), want, upright, paged)
		}
	}
}

// The level names come from one place (shell/Levels.qml) for scales of 2 to 6 levels; the Level row and the
// seats of the table and of the dice games use it; a scale above 6 keeps bare numbers.
func TestLevelNamesFromOnePlace(t *testing.T) {
	src := readShell(t, "Levels.qml")
	if !strings.Contains(src, "pragma Singleton") {
		t.Error("shell/Levels.qml is not a singleton")
	}
	if !strings.Contains(readShell(t, "qmldir"), "singleton Levels ") {
		t.Error("shell/qmldir does not name Levels as a singleton")
	}
	ladder := regexp.MustCompile(`(?m)^\s*(\d): \[([^\]]*)\]`)
	seen := map[string]int{}
	for _, m := range ladder.FindAllStringSubmatch(src, -1) {
		names := regexp.MustCompile(`"(\w+)"`).FindAllStringSubmatch(m[2], -1)
		seen[m[1]] = len(names)
		if m[1] != string(rune('0'+len(names))) {
			t.Errorf("Levels.qml: the scale of %s levels has %d names", m[1], len(names))
		}
		if len(names) > 0 && names[0][1] != "Gentle" {
			t.Errorf("Levels.qml: the scale of %s starts at %s, want Gentle", m[1], names[0][1])
		}
	}
	for _, n := range []string{"2", "3", "4", "5", "6"} {
		if seen[n] == 0 {
			t.Errorf("Levels.qml: no names for a scale of %s levels", n)
		}
	}
	if seen["7"] != 0 || seen["8"] != 0 {
		t.Error("Levels.qml: a scale above 6 levels gets names; it should keep bare numbers")
	}
	if !strings.Contains(src, `n + " · " + s`) {
		t.Error(`Levels.qml: label() does not read "3 · Fair"`)
	}
	for file, use := range map[string]string{
		"Choice.qml":         "Levels.label(",
		"TableSetup.qml":     "Levels.seat(",
		"dice/DiceSeats.qml": "Levels.seat(",
		"dice/DiceFrame.qml": "Levels.seat(",
		"EndCard.qml":        "Levels.name(",
	} {
		if !strings.Contains(readShell(t, file), use) {
			t.Errorf("shell/%s does not use %s", file, use)
		}
	}
}

// The end card keeps the game's own line (a ranking, a score), shows the rosette for a win, "New best", the
// kind words after a loss and the next-level offer; DuoEnd is an EndCard, so it has the same look. Neither animates.
func TestEndCardKeepsTheGameTextAndShowsTheRosette(t *testing.T) {
	end := readShell(t, "EndCard.qml")
	for _, want := range []string{
		"text: card.text", "Rosette {", `"New best: "`, `"Try level "`, "card.app.nextLevel = card.next",
		"Good game.", "app.ended(",
	} {
		if !strings.Contains(end, want) {
			t.Errorf("shell/EndCard.qml lacks %q", want)
		}
	}
	if !regexp.MustCompile(`(?m)^EndCard \{`).MatchString(readShell(t, "DuoEnd.qml")) {
		t.Error("shell/DuoEnd.qml is no EndCard: it does not get the same look")
	}
	ros := readShell(t, "Rosette.qml")
	for _, bad := range []string{"Animation", "Behavior", "Timer"} {
		if strings.Contains(ros, bad) {
			t.Errorf("shell/Rosette.qml uses %s; the rosette is drawn once", bad)
		}
	}
	for _, want := range []string{"Theme.on ?", "Clean {", "Theme.ink"} {
		if !strings.Contains(ros, want) {
			t.Errorf("shell/Rosette.qml lacks %q (colour off, a clean draw, ink outlines)", want)
		}
	}
}

// Every game of games.list has its own entry in the kinds map of ListPage.qml: without one a game shows under
// Board and no other test fails. The trick games are card games.
func TestListEveryGameHasItsKind(t *testing.T) {
	_, _, kinds := listTabs(t)
	for _, d := range registry() {
		if kinds[d.ID] == "" {
			t.Errorf("%s: no entry in the kinds map of shell/ListPage.qml", d.ID)
		}
	}
	for _, id := range []string{"hearts", "skat"} {
		if kinds[id] != "cards" {
			t.Errorf("%s: kind %q, want \"cards\"", id, kinds[id])
		}
	}
}
