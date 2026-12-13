package bank

import (
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// The second pack's drop rules, over the bank as built: each kind keeps out what stage 1 drops.

// groupWords: the folded words of a group's name, as stage 1's GROUP_WORDS; an animal's name holds none.
var groupWords = []string{"mammal", "bird", "reptile", "amphibian", "fish", "insect", "arachnid", "spider",
	"saugetier", "vogel", "reptil", "amphibie", "lurch", "fisch", "insekt", "spinne"}

// greek: the names of the Greek letters; a star's own name holds none, nor a Greek character or a digit.
var greek = regexp.MustCompile(`\b(alpha|beta|gamma|delta|epsilon|zeta|eta|theta|iota|kappa|lambda|mu|nu|xi|omicron|pi|rho|sigma|tau|upsilon|phi|chi|psi|omega)\b|[0-9\x{0370}-\x{03FF}]`)

// genericPainting: titles of a generic form, in both languages (stage 1 keeps a longer list of their words).
var genericPainting = regexp.MustCompile(`(?i)^(self-?portrait|selbstbildnis|selbstporträt|still life|stillleben|` +
	`portrait of a (young )?(man|woman|lady|girl|boy)|bildnis einer? .*|madonna and child|madonna mit kind|` +
	`landscape|landschaft|untitled|ohne titel)$`)

// pack2Rows: the bank's rows of a kind.
func pack2Rows(t *testing.T, kind string) []Question {
	t.Helper()
	var out []Question
	for _, q := range parseBank(t) {
		if q.Kind == kind {
			out = append(out, q)
		}
	}
	return out
}

func TestBankAnimalNamesHoldNoGroup(t *testing.T) {
	for _, q := range pack2Rows(t, "animal") {
		for l := range 2 {
			name := fold(q.Text[l][0])
			for _, w := range groupWords {
				if strings.Contains(name, w) {
					t.Errorf("%s: %q holds the group word %q", q.ID, q.Text[l][0], w)
				}
			}
		}
	}
}

// One name, one group: no animal's name is also the name of an animal of another group.
func TestBankAnimalNameIsOneGroups(t *testing.T) {
	group := map[[2]string]string{}
	for _, q := range pack2Rows(t, "animal") {
		for l := range 2 {
			k := [2]string{string(rune('0' + l)), caseFold(q.Text[l][0])}
			if g, ok := group[k]; ok && g != q.Text[l][1] {
				t.Errorf("%s: %q is a %s and a %s", q.ID, q.Text[l][0], g, q.Text[l][1])
			}
			group[k] = q.Text[l][1]
		}
	}
}

func TestBankStarsHaveOwnNames(t *testing.T) {
	for _, q := range pack2Rows(t, "star") {
		for l := range 2 {
			if greek.MatchString(fold(q.Text[l][0])) || greek.MatchString(q.Text[l][0]) {
				t.Errorf("%s: %q is a Greek letter's or a catalogue's name", q.ID, q.Text[l][0])
			}
		}
	}
}

func TestBankMoonsHaveNames(t *testing.T) {
	for _, q := range pack2Rows(t, "moon") {
		if strings.HasPrefix(q.ID, "moon:Q405:") {
			t.Errorf("%s: the Moon itself", q.ID)
		}
		for l := range 2 {
			if strings.ContainsAny(q.Text[l][0], "0123456789/") {
				t.Errorf("%s: %q is a designation", q.ID, q.Text[l][0])
			}
		}
	}
}

// A painting's title is not generic and holds no word of its painter's name; a title is one work's.
func TestBankPaintingTitles(t *testing.T) {
	for _, q := range pack2Rows(t, "painter") {
		for l := range 2 {
			title, painter := q.Text[l][0], q.Text[l][1]
			if genericPainting.MatchString(title) {
				t.Errorf("%s: %q is a generic title", q.ID, title)
			}
			ws := words(painter)
			if len(ws) > 0 {
				sur := ws[len(ws)-1]
				for _, w := range words(title) {
					if w == sur {
						t.Errorf("%s: %q names its painter %q", q.ID, title, painter)
					}
				}
			}
		}
	}
	titleOnce(t, "painter")
}

// titleOnce: no two rows of the kind share a title in a language.
func titleOnce(t *testing.T, kind string) {
	t.Helper()
	for l := range 2 {
		seen := map[string]string{}
		for _, q := range pack2Rows(t, kind) {
			k := caseFold(q.Text[l][0])
			if id, ok := seen[k]; ok {
				t.Errorf("%s and %s: the title %q twice", id, q.ID, q.Text[l][0])
			}
			seen[k] = q.ID
		}
	}
}

// The wrong answers of the second pack, over the questions stage 2 makes (TestBankIsMadeFromSnapshot holds them equal to the
// embedded bank): each kind takes them where its rule says.

// builtRows: the questions of a kind as stage 2 makes them from the snapshot.
func builtRows(t *testing.T, s *snap, kind string) []Question {
	t.Helper()
	qs, _, err := s.questions()
	if err != nil {
		t.Fatal(err)
	}
	var out []Question
	for _, q := range qs {
		if q.Kind == kind {
			out = append(out, q)
		}
	}
	if len(out) == 0 {
		t.Fatalf("no %s questions", kind)
	}
	return out
}

// itemsOf: the items of the snapshot's file whose first field names one, by their English label.
func itemsOf(t *testing.T, s *snap, file string, keep func(r []string) bool) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, r := range s.files[file] {
		if keep(r) {
			out[s.label(r[0], 0)] = r[0]
		}
	}
	return out
}

// A star's wrong answers are constellations of its own half of the sky (the pool they come from:
// TestBankStarWrongsComeFromThePool).
func TestBankStarWrongsShareTheHalf(t *testing.T) {
	s := source(t)
	half := map[string]string{}
	for _, r := range s.files["constellations.tsv"] {
		half[s.label(r[0], 0)] = r[1]
	}
	for _, q := range builtRows(t, s, "star") {
		h := half[q.Text[0][1]]
		for _, w := range q.Text[0][2:] {
			if h == "" || half[w] != h {
				t.Errorf("%s: %q (%s) and the wrong %q (%s)", q.ID, q.Text[0][1], h, w, half[w])
			}
		}
	}
}

// No four constellations stand together in more than starSetMost star rows: the wrong answers are drawn by the
// hash, not the same nearest in fame for every star of a known constellation.
const starSetMost = 4

func TestBankStarChoiceSetsVary(t *testing.T) {
	n := map[string][]string{}
	for _, q := range builtRows(t, source(t), "star") {
		set := slices.Clone(q.Text[0][1:])
		slices.Sort(set)
		k := strings.Join(set, " | ")
		n[k] = append(n[k], q.ID)
	}
	for k, ids := range n {
		if len(ids) > starSetMost {
			t.Errorf("the choices %s stand in %d star rows: %v", k, len(ids), ids)
		}
	}
}

// Every planet that a kept moon circles is a wrong answer of at least moonWrongLeast moon rows: so no planet shows
// only where it is right.
const moonWrongLeast = 2

func TestBankMoonWrongsSpread(t *testing.T) {
	rows := builtRows(t, source(t), "moon")
	n := map[string]int{}
	for _, q := range rows {
		n[q.Text[0][1]] += 0
		for _, w := range q.Text[0][2:] {
			n[w]++
		}
	}
	for p, c := range n {
		if c < moonWrongLeast {
			t.Errorf("%s is a wrong answer of %d moon rows", p, c)
		}
	}
}

// A moon's wrong answers are other planets that a kept moon circles.
func TestBankMoonWrongsHaveMoons(t *testing.T) {
	has := map[string]bool{}
	rows := builtRows(t, source(t), "moon")
	for _, q := range rows {
		has[q.Text[0][1]] = true
	}
	for _, q := range rows {
		for _, w := range q.Text[0][2:] {
			if !has[w] || w == q.Text[0][1] {
				t.Errorf("%s: the wrong %q circles no kept moon", q.ID, w)
			}
		}
	}
}

// A painter's wrong answers are painters born within bornNear years of the right one, never one the
// painting's item names (the fact's never list).
func TestBankPainterWrongsBornNear(t *testing.T) {
	s := source(t)
	born := map[string]int{}
	for _, r := range s.files["people.tsv"] {
		if y, err := strconv.Atoi(r[2]); err == nil && r[1] == "painter" {
			born[s.label(r[0], 0)] = y
		}
	}
	who := itemsOf(t, s, "people.tsv", func(r []string) bool { return r[1] == "painter" })
	for _, q := range builtRows(t, s, "painter") {
		y, ok := born[q.Text[0][1]]
		for _, w := range q.Text[0][2:] {
			if wy, wok := born[w]; !ok || !wok || abs(wy-y) > bornNear {
				t.Errorf("%s: %q (%d) and the wrong %q (%d)", q.ID, q.Text[0][1], y, w, born[w])
			}
			if s.never(q.ID, who[w]) {
				t.Errorf("%s: the wrong %q is on the never list", q.ID, w)
			}
		}
	}
}

// An animal people often put in another group has that group among its wrong answers: first, or on a children's
// row after Mammal and Bird.
func TestBankAnimalConfusedGroupIsWrong(t *testing.T) {
	s := source(t)
	confused := map[string]string{}
	for _, r := range s.files["animals.tsv"] {
		if g, ok := groups[r[2]]; ok && r[2] != r[1] {
			confused["animal:"+r[0]+":"+r[1]] = g[0]
		}
	}
	n := 0
	for _, q := range builtRows(t, s, "animal") {
		if g, ok := confused[q.ID]; ok {
			n++
			// a children's row shows Mammal and Bird first (TestBankChildAnimalsShowMammalAndBird)
			if !q.Child && q.Text[0][2] != g || q.Child && !slices.Contains(q.Text[0][2:], g) {
				t.Errorf("%s: %q is often taken for %q, the wrong answers are %q", q.ID, q.Text[0][0], g, q.Text[0][2:])
			}
		}
	}
	if n == 0 {
		t.Error("no kept animal is often taken for another group")
	}
}

// The planets both ways: eight rows each, the wrong answers the three nearest places (the inner first on a tie).
func TestBankPlanetsNearestPlaces(t *testing.T) {
	s := source(t)
	at := map[int]string{}
	for _, r := range s.files["planets.tsv"] {
		n, _ := strconv.Atoi(r[1])
		at[n] = s.label(r[0], 0)
	}
	for _, kind := range []string{"planet", "planetplace"} {
		rows := builtRows(t, s, kind)
		if len(rows) != 8 {
			t.Errorf("%s: %d rows, want 8", kind, len(rows))
		}
		for _, q := range rows {
			n, _ := strconv.Atoi(q.ID[strings.LastIndex(q.ID, ":")+1:])
			var near []int
			for m := range at {
				if m != n {
					near = append(near, m)
				}
			}
			slices.SortFunc(near, func(a, b int) int {
				if d := abs(a-n) - abs(b-n); d != 0 {
					return d
				}
				return a - b
			})
			var want []string
			for _, m := range near[:3] {
				if kind == "planet" {
					want = append(want, at[m])
				} else {
					want = append(want, place(m)[0])
				}
			}
			if got := q.Text[0][2:]; !slices.Equal(got, want) {
				t.Errorf("%s: wrong answers %q, want %q", q.ID, got, want)
			}
		}
	}
}

// The children's animals are the desk's list (marks.tsv, child), and Mammal and Bird stand among the four choices
// of each: so neither shows only when it is right. (Their bank level: TestBankAnimalLevelsHalvesPerGroup.)
func TestBankChildAnimalsShowMammalAndBird(t *testing.T) {
	s := source(t)
	want := map[string]bool{}
	for _, r := range s.files["marks.tsv"] {
		if r[1] == markChild && strings.HasPrefix(r[0], "animal:") {
			want[r[0]] = true
		}
	}
	got := 0
	for _, q := range builtRows(t, s, "animal") {
		if q.Child != want[q.ID] {
			t.Errorf("%s: child %v, level %d; on the desk's list %v", q.ID, q.Child, q.Level, want[q.ID])
		}
		if !q.Child {
			continue
		}
		got++
		for l := range 2 {
			for _, g := range []string{groups["mammal"][l], groups["bird"][l]} {
				if !slices.Contains(q.Text[l][1:], g) {
					t.Errorf("%s: %q, the choices %q lack %q", q.ID, q.Text[l][0], q.Text[l][1:], g)
				}
			}
		}
	}
	if got != len(want) || got < 50 || got > 70 {
		t.Errorf("%d children's animal rows, %d on the desk's list; want 50 to 70", got, len(want))
	}
}

// Every animal stands on level 2 or 3, the children's too (fix round 3), split per group (the right answer) by
// fame: the better known half on level 2, its count equal to that of level 3 or one more, and no animal of level 3
// better known than one of level 2 of its group.
func TestBankAnimalLevelsHalvesPerGroup(t *testing.T) {
	s := source(t)
	type lv struct{ n2, n3, min2, max3 int }
	by := map[string]*lv{}
	for _, q := range builtRows(t, s, "animal") {
		g := by[q.Text[0][1]]
		if g == nil {
			g = &lv{min2: 1 << 30, max3: -1}
			by[q.Text[0][1]] = g
		}
		sl := s.sl(strings.Split(q.ID, ":")[1])
		switch q.Level {
		case 2:
			g.n2++
			g.min2 = min(g.min2, sl)
		case 3:
			g.n3++
			g.max3 = max(g.max3, sl)
		default:
			t.Errorf("%s: level %d", q.ID, q.Level)
		}
	}
	for name, g := range by {
		if g.n2-g.n3 != 0 && g.n2-g.n3 != 1 || g.n3 > 0 && g.max3 > g.min2 {
			t.Errorf("%s: %d on level 2 (at least %d sitelinks), %d on level 3 (at most %d)", name, g.n2, g.min2,
				g.n3, g.max3)
		}
	}
}

// nameWords: the words an English animal name writes with a capital inside it, read from stage 1's NAME_WORDS
// (make.py, which writes every other word small).
func nameWords(t *testing.T) map[string]bool {
	t.Helper()
	b, err := os.ReadFile("../source/tools/make.py")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?s)\nNAME_WORDS = \{(.*?)\}\n`).FindSubmatch(b)
	if m == nil {
		t.Fatal("make.py: no NAME_WORDS = {...}")
	}
	out := map[string]bool{}
	for _, w := range regexp.MustCompile(`'([^']+)'`).FindAllSubmatch(m[1], -1) {
		out[string(w[1])] = true
	}
	if len(out) == 0 {
		t.Fatal("make.py: NAME_WORDS is empty")
	}
	return out
}

// An English animal name starts with a capital, and a later word starts with one only when it is on NAME_WORDS
// (Nile, Komodo, African): "Black mamba", "Nile crocodile", never "Little Owl".
func TestBankAnimalEnglishCapitals(t *testing.T) {
	ok := nameWords(t)
	for _, q := range builtRows(t, source(t), "animal") {
		name := q.Text[0][0]
		ws := strings.Fields(name)
		if r := []rune(name); !unicode.IsUpper(r[0]) {
			t.Errorf("%s: %q starts small", q.ID, name)
		}
		for _, w := range ws[1:] {
			if r := []rune(w); unicode.IsUpper(r[0]) && !ok[w] {
				t.Errorf("%s: %q: %q is no word of NAME_WORDS", q.ID, name, w)
			}
		}
	}
}
