package bank

import (
	"bytes"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"unicode"
	"unicode/utf8"

	"gamespaper/games/quiz"
)

func source(t *testing.T) *snap {
	t.Helper()
	s, err := load(os.DirFS("../source"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// parseBank reads the embedded bank back into questions.
func parseBank(t *testing.T) []Question {
	t.Helper()
	var qs []Question
	for i, line := range strings.Split(strings.TrimSuffix(quiz.BankFile, "\n"), "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 13 {
			t.Fatalf("bank line %d: %d fields", i+1, len(f))
		}
		l, child, ok := quiz.ParseLevel(f[2])
		if !ok {
			t.Fatalf("bank line %d: level %q", i+1, f[2])
		}
		q := Question{ID: f[0], Kind: f[1], Level: l, Child: child}
		copy(q.Text[0][:], f[3:8])
		copy(q.Text[1][:], f[8:13])
		qs = append(qs, q)
	}
	return qs
}

func TestBankIsMadeFromSnapshot(t *testing.T) {
	b, err := Make(os.DirFS("../source"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b, []byte(quiz.BankFile)) {
		t.Fatalf("stage 2 gives %d bytes, the embedded bank.tsv has %d: run tools/quiz-bank.sh write", len(b), len(quiz.BankFile))
	}
}

// Every id that verdicts.tsv, accepted.tsv and labels.tsv name is an item of the snapshot.
func TestSnapshotIDsAreItems(t *testing.T) {
	s := source(t)
	has := func(where, q string) {
		if _, ok := s.items[q]; !ok {
			t.Errorf("%s: %s is not in items.tsv", where, q)
		}
	}
	for f, v := range s.verdicts {
		parts := strings.Split(f, ":")
		if parts[0] == "animal" || parts[0] == "planet" {
			parts = parts[:len(parts)-1] // the last part is a value: the animal's group, the planet's place
		}
		for _, q := range parts[1:] {
			has(f, q)
		}
		for q := range v.never {
			has(f+" never", q)
		}
	}
	for _, r := range s.files["accepted.tsv"] {
		if _, ok := s.verdicts[r[0]]; !ok {
			t.Errorf("accepted.tsv: %s has no verdict", r[0])
		}
		for _, q := range strings.Split(r[0], ":")[1:] {
			has("accepted.tsv", q)
		}
	}
	for _, r := range s.files["labels.tsv"] {
		q, lang, ok := strings.Cut(r[0], ":")
		if !ok || lang != "en" && lang != "de" {
			t.Errorf("labels.tsv: %q is no item:lang", r[0])
		}
		has("labels.tsv", q)
	}
	if len(s.verdicts) < 1000 {
		t.Fatalf("only %d verdicts", len(s.verdicts))
	}
}

func TestBankChoicesDifferAfterCaseFolding(t *testing.T) {
	for _, q := range parseBank(t) {
		for l := range 2 {
			seen := map[string]bool{}
			for _, c := range q.Text[l][1:] {
				if seen[caseFold(c)] {
					t.Errorf("%s: %q twice", q.ID, c)
				}
				seen[caseFold(c)] = true
			}
		}
	}
}

func TestBankHasNoGiveAway(t *testing.T) {
	for _, q := range parseBank(t) {
		for l := range 2 {
			if givesAway(q.Text[l][0], q.Text[l][1]) || givesAway(q.Text[l][0], q.Text[1-l][1]) {
				t.Errorf("%s: %q gives %q or %q away", q.ID, q.Text[l][0], q.Text[l][1], q.Text[1-l][1])
			}
		}
	}
}

// No subject of the bank is longer than the page shows in two lines (the qml test reads the five longest of each
// language on the page itself).
func TestBankSubjectsFitTheLines(t *testing.T) {
	for _, q := range parseBank(t) {
		for l := range 2 {
			if n := utf8.RuneCountInString(q.Text[l][0]); n > subjectMost {
				t.Errorf("%s: %q has %d characters, over %d", q.ID, q.Text[l][0], n, subjectMost)
			}
		}
	}
}

func TestBankEachKindOnEachLevel(t *testing.T) {
	n := map[string]map[int]int{}
	total := 0
	for _, q := range parseBank(t) {
		if _, ok := quiz.KindOf(q.Kind); !ok {
			t.Fatalf("%s: kind %q is not in the table", q.ID, q.Kind)
		}
		if n[q.Kind] == nil {
			n[q.Kind] = map[int]int{}
		}
		n[q.Kind][q.Level]++
		if q.Kind == "animal" && q.Child {
			n[q.Kind][1]++ // the animals take levels 2 and 3 by the halves rule; level 1 draws the children's by the mark
		}
		total++
	}
	// Smaller kinds by design: the eight planets each way (a fixed list, 3, 3 and 2 a level), and the paintings
	// a museum's open data confirms (the price of the second source; the draw gives a small category half a share).
	least := map[string]int{"planet": 2, "planetplace": 2, "painter": 4}
	for _, k := range quiz.Kinds {
		for l := 1; l <= 3; l++ {
			want, ok := least[k.ID]
			if !ok {
				want = 10
			}
			if n[k.ID][l] < want {
				t.Errorf("%s level %d: %d questions", k.ID, l, n[k.ID][l])
			}
		}
	}
	if total < 2000 {
		t.Errorf("%d questions in all", total)
	}
}

// The fact kinds' levels are tertiles: the counts of the three levels differ by one at most, per kind. The animals
// have their own rule (TestBankAnimalLevelsHalvesPerGroup).
func TestBankLevelsAreTertiles(t *testing.T) {
	n := map[string][4]int{}
	for _, q := range parseBank(t) {
		if q.Kind == "animal" {
			continue
		}
		c := n[q.Kind]
		c[q.Level]++
		n[q.Kind] = c
	}
	for k, c := range n {
		lo, hi := min(c[1], c[2], c[3]), max(c[1], c[2], c[3])
		slack := 1
		if k == "neighbour" {
			slack = 2 // a border is asked both ways
		}
		if hi-lo > slack {
			t.Errorf("%s: levels %v", k, c[1:])
		}
	}
}

func TestBankNumbersPassTheirSecondMethod(t *testing.T) {
	n := 0
	for _, q := range parseBank(t) {
		k, _ := quiz.KindOf(q.Kind)
		if k.Category != quiz.CatNumbers {
			continue
		}
		n++
		if err := checkNumbers(q); err != nil {
			t.Error(err)
		}
	}
	if n != 5*3*perLevel {
		t.Errorf("%d numbers questions", n)
	}
}

// No value twice in a level of a numbers kind.
func TestBankNumbersNoValueTwice(t *testing.T) {
	seen := map[string]bool{}
	for _, q := range parseBank(t) {
		k, _ := quiz.KindOf(q.Kind)
		if k.Category != quiz.CatNumbers {
			continue
		}
		key := q.Kind + strconv.Itoa(q.Level) + "|" + valueKey(q.Kind, q.Text[0][0], q.Text[0][1], q.Text[0][2:])
		if seen[key] {
			t.Errorf("%s: %s twice in its level", q.ID, key)
		}
		seen[key] = true
	}
}

// A wrong answer is never the label of an id on its fact's never-list (any statement of the subject, any rank, and
// the check source's).
func TestBankWrongIsNeverOnTheNeverList(t *testing.T) {
	s := source(t)
	for _, q := range parseBank(t) {
		p := strings.Split(q.ID, ":")
		var f string
		switch q.Kind {
		case "capital", "capitalof":
			f = "capital:" + p[1] + ":" + p[2]
		case "neighbour":
			a, b := p[1], p[2]
			if qnum(a) > qnum(b) {
				a, b = b, a
			}
			f = "border:" + a + ":" + b
		case "author":
			f = "work:" + p[1] + ":" + p[2]
		case "elname", "elnumber", "elsymbol":
			f = "element:" + p[1]
		default:
			continue
		}
		v, ok := s.verdicts[f]
		if !ok || !v.keep {
			t.Fatalf("%s: fact %s is not kept", q.ID, f)
		}
		for nq := range v.never {
			for l := range 2 {
				lab := s.label(nq, l)
				if lab == "" || lab == q.Text[l][1] {
					continue
				}
				for _, w := range q.Text[l][2:] {
					if caseFold(w) == caseFold(lab) {
						t.Errorf("%s: wrong answer %q is %s, on the never-list", q.ID, w, nq)
					}
				}
			}
		}
	}
}

// Old works: the three wrong authors share a form of work with the asked work.
func TestBankAuthorsShareAForm(t *testing.T) {
	s := source(t)
	form := map[string]map[string]bool{}
	for _, r := range s.files["work-props.tsv"] {
		if r[1] == "form" {
			if form[r[0]] == nil {
				form[r[0]] = map[string]bool{}
			}
			form[r[0]][r[2]] = true
		}
	}
	byName := map[string][]string{} // en label -> author ids
	works := map[string][]string{}  // author -> works
	for _, r := range s.files["works.tsv"] {
		if s.kept("work:" + r[0] + ":" + r[1]) {
			works[r[1]] = append(works[r[1]], r[0])
			byName[s.label(r[1], 0)] = append(byName[s.label(r[1], 0)], r[1])
		}
	}
	n := 0
	for _, q := range parseBank(t) {
		if q.Kind != "author" {
			continue
		}
		n++
		w := strings.Split(q.ID, ":")[1]
		for _, name := range q.Text[0][2:] {
			ok := false
			for _, a := range byName[name] {
				for _, ow := range works[a] {
					for f := range form[ow] {
						ok = ok || form[w][f]
					}
				}
			}
			if !ok {
				t.Errorf("%s: %q wrote no work of its form", q.ID, name)
			}
		}
	}
	if n < 100 {
		t.Errorf("%d author questions", n)
	}
}

func TestFold(t *testing.T) {
	for in, want := range map[string]string{
		"São Tomé and Príncipe": "sao tome and principe",
		"Straße":                "strasse",
		"Ærø, Łódź":             " r    odz",
		"Đà Nẵng":               " a nang",
	} {
		if got := fold(in); got != want {
			t.Errorf("fold(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGivesAway(t *testing.T) {
	for _, c := range []struct {
		subj, right string
		want        bool
	}{
		{"Mexico", "Mexico City", true},
		{"Guatemala", "Guatemala City", true},
		{"Kuwait", "Kuwait City", true},
		{"Central African Republic", "Bangui", false},
		{"Saint Lucia", "Castries", false},
		{"Vatican City", "Rome", false},
		{"Panamá", "Panama City", true},
		{"Djibouti", "Dschibuti (Stadt)", false},
		{"Bosnia", "Bos", false},
		{"Oliver Twist", "Charles Dickens", false},
		{"The Sorrows of Young Werther", "Werther", true},
	} {
		if got := givesAway(c.subj, c.right); got != c.want {
			t.Errorf("givesAway(%q, %q) = %v", c.subj, c.right, got)
		}
	}
}

// Each second method refuses a lie.
func TestSecondMethodsCatchLies(t *testing.T) {
	q := func(kind, subj, right string, wrong ...string) Question {
		x := Question{ID: kind + ":test", Kind: kind}
		x.Text[0] = [5]string{subj, right, wrong[0], wrong[1], wrong[2]}
		x.Text[1] = x.Text[0]
		return x
	}
	good := []Question{
		q("sum", "47 + 38", "85", "84", "95", "75"),
		q("sum", "47 × 8", "376", "384", "368", "386"),
		q("numeral", "XLIV", "44", "46", "49", "54"),
		q("fraction", "", "3/4", "2/3", "1/2", "3/5"),
		q("prime", "", "97", "91", "93", "87"),
		q("row", "2, 5, 8, 11, 14, …", "17", "16", "18", "20"),
		q("row", "1, 2, 3, 5, 8, …", "13", "11", "12", "14"),
		q("row", "3, 6, 12, 24, 48, …", "96", "72", "95", "97"),
		q("row", "1, 3, 7, 13, 21, …", "31", "29", "30", "32"),
		q("row", "10, 17, 14, 21, 18, …", "25", "22", "26", "24"),
	}
	for _, g := range good {
		if err := checkNumbers(g); err != nil {
			t.Errorf("a true question fails: %v", err)
		}
	}
	lies := []Question{
		q("sum", "47 + 38", "86", "84", "95", "75"),
		q("sum", "47 + 38", "85", "85", "95", "75"),
		q("sum", "47 × 8", "386", "384", "368", "376"),
		q("numeral", "XLIV", "46", "44", "49", "54"),
		q("numeral", "XLIV", "44", "44", "49", "54"),
		q("fraction", "", "2/3", "3/4", "1/2", "3/5"),
		q("fraction", "", "3/4", "6/8", "1/2", "3/5"),
		q("prime", "", "91", "97", "93", "87"),
		q("prime", "", "97", "89", "93", "87"),
		q("row", "2, 5, 8, 11, 14, …", "18", "17", "16", "20"),
		q("row", "1, 2, 3, 5, 8, …", "11", "13", "12", "14"),
		q("row", "3, 6, 12, 24, 48, …", "72", "96", "95", "97"),
	}
	for _, l := range lies {
		if checkNumbers(l) == nil {
			t.Errorf("a lie passes: %v", l.Text[0])
		}
	}
	mixed := q("sum", "47 + 38", "85", "84", "95", "75")
	mixed.Text[1][1] = "86"
	if checkNumbers(mixed) == nil {
		t.Error("languages that differ pass")
	}
}

func TestNumeralReaderReadsTheWriter(t *testing.T) {
	for n := 1; n <= 3999; n++ {
		w := writeNumeral(n)
		if v, ok := readNumeral(w); !ok || v != n {
			t.Fatalf("%d: written %q, read %d", n, w, v)
		}
	}
	if _, ok := readNumeral("XIQ"); ok {
		t.Error("a sign that is no numeral reads")
	}
}

// ---------------------------------------------------------------------------------------------- small snapshots

// tiny is a snapshot of a few made-up facts; each test changes one file. Countries Q1..Q5 with capitals Q21..Q25,
// the six continents by their real ids, books Q101..Q105 by authors Q201..Q205.
func tiny() fstest.MapFS {
	f := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	return fstest.MapFS{
		"countries.tsv":  f("# country\tcontinent\nQ1\tEU\nQ2\tEU\nQ3\tEU\nQ4\tEU\nQ5\tEU\n"),
		"capitals.tsv":   f("Q1\tQ21\nQ2\tQ22\nQ3\tQ23\nQ4\tQ24\nQ5\tQ25\n"),
		"borders.tsv":    f("Q1\tQ2\nQ3\tQ4\n"),
		"continents.tsv": f("Q1\tQ46\n"),
		"elements.tsv":   f(""),
		"works.tsv":      f("Q101\tQ201\nQ102\tQ202\nQ103\tQ203\nQ104\tQ204\nQ105\tQ205\n"),
		"authors.tsv":    f("Q201\t1800\nQ202\t1810\nQ203\t1820\nQ204\t1830\nQ205\t1700\n"),
		"work-props.tsv": f("Q101\tform\tQ8\nQ102\tform\tQ8\nQ103\tform\tQ8\nQ104\tform\tQ8\nQ105\tform\tQ9\n" +
			"Q101\tlang\tQ7\nQ102\tlang\tQ7\nQ103\tlang\tQ6\nQ104\tlang\tQ7\nQ105\tlang\tQ7\n"),
		"items.tsv": f("Q1\t100\tAland\tAland\t\nQ2\t90\tBeland\tBeland\t\nQ3\t80\tCeland\tCeland\t\n" +
			"Q4\t70\tDeland\tDeland\t\nQ5\t60\tEland\tEland\t\n" +
			"Q21\t50\tAcity\tAstadt\t\nQ22\t40\tBcity\tBstadt\t\nQ23\t30\tCcity\tCstadt\t\nQ24\t20\tDcity\tDstadt\t\n" +
			"Q25\t10\tEcity\tEstadt\t\n" +
			"Q15\t300\tAfrica\tAfrika\t\nQ48\t300\tAsia\tAsien\t\nQ46\t300\tEurope\tEuropa\t\n" +
			"Q49\t300\tNorth America\tNordamerika\t\nQ18\t300\tSouth America\tSüdamerika\t\nQ55643\t300\tOceania\tOzeanien\t\n" +
			"Q828\t\t\t\t\n" +
			"Q101\t50\tFirst Book\tErstes Buch\t\nQ102\t40\tSecond Book\tZweites Buch\t\nQ103\t30\tThird Book\tDrittes Buch\t\n" +
			"Q104\t20\tFourth Book\tViertes Buch\t\nQ105\t10\tFifth Book\tFünftes Buch\t\n" +
			"Q201\t50\tAnna Author\tAnna Author\t\nQ202\t50\tBen Author\tBen Author\t\nQ203\t50\tCleo Author\tCleo Author\t\n" +
			"Q204\t50\tDan Author\tDan Author\t\nQ205\t50\tEve Author\tEve Author\t\n"),
		"verdicts.tsv": f("country:Q1\tkept\t-\ncountry:Q2\tkept\t-\ncountry:Q3\tkept\t-\ncountry:Q4\tkept\t-\ncountry:Q5\tkept\t-\n" +
			"capital:Q1:Q21\tkept\t-\ncapital:Q2:Q22\tkept\t-\ncapital:Q3:Q23\tkept\t-\ncapital:Q4:Q24\tkept\t-\n" +
			"capital:Q5:Q25\tkept\t-\nborder:Q1:Q2\tkept\t-\nborder:Q3:Q4\tr7\t-\ncontinent:Q1:Q46\tkept\t-\n" +
			"work:Q101:Q201\tkept\t-\nwork:Q102:Q202\tkept\t-\nwork:Q103:Q203\tkept\t-\nwork:Q104:Q204\tkept\t-\n" +
			"work:Q105:Q205\tkept\t-\n"),
		"labels.tsv":   f("# item:lang\tlabel\treason\n"),
		"accepted.tsv": f("# fact\tvalue\treason\n"),
		"marks.tsv":    f("# fact\tmark\treason\n"),
		// the second pack's tables, empty: a test of its kinds fills the one it needs
		"animals.tsv": f(""), "planets.tsv": f(""), "moons.tsv": f(""), "stars.tsv": f(""),
		"constellations.tsv": f(""), "paintings.tsv": f(""), "people.tsv": f(""),
	}
}

// edit replaces old by new in one file of m; the old text must be there.
func edit(t *testing.T, m fstest.MapFS, name, old, new string) fstest.MapFS {
	t.Helper()
	d := string(m[name].Data)
	if !strings.Contains(d, old) {
		t.Fatalf("%s holds no %q", name, old)
	}
	m[name] = &fstest.MapFile{Data: []byte(strings.Replace(d, old, new, 1))}
	return m
}

func makeTiny(t *testing.T, m fstest.MapFS) map[string]Question {
	t.Helper()
	s, err := load(m)
	if err != nil {
		t.Fatal(err)
	}
	qs, _, err := s.questions()
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]Question{}
	for _, q := range qs {
		out[q.ID] = q
	}
	return out
}

func TestTinyCapitalWrongByFame(t *testing.T) {
	q := makeTiny(t, tiny())["capital:Q3:Q23"]
	// Ccity has 30 sitelinks: Bcity (40) and Dcity (20) are nearest, then Acity (50) before Ecity (10) by id
	if got := [4]string(q.Text[0][1:]); got != [4]string{"Ccity", "Bcity", "Dcity", "Acity"} {
		t.Errorf("capital of Celand: %v", got)
	}
	if q.Text[1] != [5]string{"Celand", "Cstadt", "Bstadt", "Dstadt", "Astadt"} {
		t.Errorf("German: %v", q.Text[1])
	}
	q = makeTiny(t, tiny())["capitalof:Q3:Q23"]
	if q.Text[0] != [5]string{"Ccity", "Celand", "Beland", "Deland", "Aland"} {
		t.Errorf("capital of which country: %v", q.Text[0])
	}
}

func TestTinyNeverListIsNeverAWrongAnswer(t *testing.T) {
	m := edit(t, tiny(), "verdicts.tsv", "capital:Q3:Q23\tkept\t-", "capital:Q3:Q23\tkept\tQ22,Q4")
	qs := makeTiny(t, m)
	q := qs["capital:Q3:Q23"]
	if got := [3]string(q.Text[0][2:]); got != [3]string{"Dcity", "Acity", "Ecity"} {
		t.Errorf("with Q22 on the never-list: %v", got)
	}
	q = qs["capitalof:Q3:Q23"]
	if got := [3]string(q.Text[0][2:]); got != [3]string{"Beland", "Aland", "Eland"} {
		t.Errorf("with Q4 on the never-list: %v", got)
	}
}

func TestTinyOnlyKeptFacts(t *testing.T) {
	qs := makeTiny(t, tiny())
	if _, ok := qs["neighbour:Q3:Q4"]; ok {
		t.Error("a border that its verdict drops is asked")
	}
	// no other country has a kept border: no wrong answer is left
	if _, ok := qs["neighbour:Q1:Q2"]; ok {
		t.Error("a border with fewer than three wrong answers is asked")
	}
	m := edit(t, tiny(), "verdicts.tsv", "capital:Q5:Q25\tkept", "capital:Q5:Q25\tr7")
	qs = makeTiny(t, m)
	if _, ok := qs["capital:Q5:Q25"]; ok {
		t.Error("a capital its verdict drops is asked")
	}
	for _, q := range qs {
		if strings.Contains(strings.Join(q.Text[0][:], "|"), "Ecity") {
			t.Errorf("a dropped capital is a choice: %v", q.Text[0])
		}
	}
	m = edit(t, tiny(), "verdicts.tsv", "country:Q5\tkept", "country:Q5\tr2")
	for _, q := range makeTiny(t, m) {
		if strings.Contains(strings.Join(q.Text[0][:], "|"), "Eland") {
			t.Errorf("a dropped country is a choice: %v", q.Text[0])
		}
	}
}

// A border with enough countries of land around it is asked both ways, and an island is no wrong answer.
func TestTinyNeighboursBothWaysNoIsland(t *testing.T) {
	m := edit(t, tiny(), "verdicts.tsv", "border:Q3:Q4\tr7", "border:Q3:Q4\tkept")
	// Q5 borders Q4; Q6, an island, has only a sea border, which its verdict drops
	m = edit(t, m, "borders.tsv", "Q3\tQ4\n", "Q3\tQ4\nQ4\tQ5\nQ5\tQ6\n")
	m = edit(t, m, "verdicts.tsv", "continent:", "border:Q4:Q5\tkept\t-\nborder:Q5:Q6\tr7\t-\ncontinent:")
	m = edit(t, m, "countries.tsv", "Q5\tEU\n", "Q5\tEU\nQ6\tEU\n")
	m = edit(t, m, "verdicts.tsv", "country:Q5\tkept\t-\n", "country:Q5\tkept\t-\ncountry:Q6\tkept\t-\n")
	m = edit(t, m, "items.tsv", "Q5\t60\tEland\tEland\t\n", "Q5\t60\tEland\tEland\t\nQ6\t95\tIsle\tInsel\t\n")
	qs := makeTiny(t, m)
	for _, id := range []string{"neighbour:Q1:Q2", "neighbour:Q2:Q1", "neighbour:Q3:Q4", "neighbour:Q4:Q3"} {
		q, ok := qs[id]
		if !ok {
			t.Errorf("%s is not asked", id)
			continue
		}
		if strings.Contains(strings.Join(q.Text[0][:], "|"), "Isle") {
			t.Errorf("%s offers the island: %v", id, q.Text[0])
		}
	}
	if got := qs["neighbour:Q1:Q2"].Text[0]; got != [5]string{"Aland", "Beland", "Celand", "Deland", "Eland"} {
		t.Errorf("neighbour of Aland: %v", got)
	}
}

func TestTinyLabels(t *testing.T) {
	m := edit(t, tiny(), "items.tsv", "Q22\t40\tBcity\tBstadt\t", "Q22\t40\t\t\tB'mul")
	m = edit(t, m, "items.tsv", "Q24\t20\tDcity\tDstadt\t", "Q24\t20\tDcity\t\t")
	m = edit(t, m, "labels.tsv", "reason\n", "reason\nQ23:de\tC-Stadt\ta plainer name\n")
	qs := makeTiny(t, m)
	if q := qs["capital:Q3:Q23"]; q.Text[1][1] != "C-Stadt" {
		t.Errorf("labels.tsv does not win: %v", q.Text[1])
	}
	if q := qs["capital:Q2:Q22"]; q.Text[0][1] != "B’mul" || q.Text[1][1] != "B’mul" {
		t.Errorf("the mul label with a typographic apostrophe: %v / %v", q.Text[0], q.Text[1])
	}
	if _, ok := qs["capital:Q4:Q24"]; ok {
		t.Error("a capital without a German label is asked")
	}
	for _, q := range qs {
		if q.Kind == "capital" && strings.Contains(strings.Join(q.Text[0][:], "|"), "Dcity") {
			t.Errorf("a city without a German label is a choice: %v", q.Text[0])
		}
	}
	if _, err := load(edit(t, tiny(), "labels.tsv", "reason\n", "reason\nQ23:de\tC-Stadt\t\n")); err == nil {
		t.Error("a labels.tsv line without a reason loads")
	}
}

func TestTinyChoicesThatReadTheSame(t *testing.T) {
	m := edit(t, tiny(), "items.tsv", "Q22\t40\tBcity\tBstadt\t", "Q22\t40\tCCITY\tBstadt\t")
	q := makeTiny(t, m)["capital:Q3:Q23"]
	if got := [3]string(q.Text[0][2:]); got != [3]string{"Dcity", "Acity", "Ecity"} {
		t.Errorf("a wrong answer that reads as the right one is taken: %v", got)
	}
	m = edit(t, tiny(), "items.tsv", "Q22\t40\tBcity\tBstadt\t", "Q22\t40\tBcity\tStraße\t")
	m = edit(t, m, "items.tsv", "Q24\t20\tDcity\tDstadt\t", "Q24\t20\tDcity\tSTRASSE\t")
	q = makeTiny(t, m)["capital:Q3:Q23"]
	if got := [3]string(q.Text[1][2:]); got != [3]string{"Straße", "Astadt", "Estadt"} {
		t.Errorf("ß and ss count as one: %v", got)
	}
}

func TestTinyGiveAway(t *testing.T) {
	m := edit(t, tiny(), "items.tsv", "Q21\t50\tAcity\tAstadt\t", "Q21\t50\tAland City\tAland-Stadt\t")
	if _, ok := makeTiny(t, m)["capital:Q1:Q21"]; ok {
		t.Error("Aland City for Aland is asked")
	}
	rep := &Report{Count: map[string]map[string]int{}}
	ok := Question{Kind: "capital", Text: [2][5]string{{"A", "B", "C", "D", "E"}, {"A", "B", "C", "D", "E"}}}
	if !accept(rep, ok) {
		t.Error("a good question is refused")
	}
	tab := ok
	tab.Text[1][3] = "D\tx"
	if accept(rep, tab) || rep.Count["capital"][dropField] != 1 {
		t.Error("a tab in a field passes")
	}
	// the English subject holds the German answer: a give-away to a player who knows both languages
	cross := ok
	cross.Text[0][0], cross.Text[1][1] = "Lyra Minor", "Lyra"
	if accept(rep, cross) || rep.Count["capital"][dropGive] != 1 {
		t.Error("a subject that names the answer in the other language passes")
	}
	// a subject the page would cut: one character over the bound in German, the bound itself in English
	long := ok
	long.Text[0][0], long.Text[1][0] = strings.Repeat("ü", subjectMost), strings.Repeat("ü", subjectMost+1)
	if accept(rep, long) || rep.Count["capital"][dropLong] != 1 {
		t.Error("a subject longer than two lines of the page passes")
	}
	long.Text[1][0] = long.Text[0][0]
	if !accept(rep, long) {
		t.Error("a subject of subjectMost characters is refused")
	}
	empty := ok
	empty.Text[0][0] = ""
	if accept(rep, empty) {
		t.Error("an empty subject passes for a place")
	}
	empty.Kind = "prime"
	if !accept(rep, empty) {
		t.Error("an empty subject is refused for a numbers kind")
	}
}

func TestTinyAuthorsSameFormThenLanguage(t *testing.T) {
	q := makeTiny(t, tiny())["author:Q101:Q201"]
	// Q205 has another form; of the same form Q202 and Q204 share the language, Q203 does not: two are too few, so
	// the language rule gives way and the nearest in death year come first
	if got := [3]string(q.Text[0][2:]); got != [3]string{"Ben Author", "Cleo Author", "Dan Author"} {
		t.Errorf("wrong authors of the first book: %v", got)
	}
	m := edit(t, tiny(), "work-props.tsv", "Q105\tform\tQ9\n", "Q105\tform\tQ8\n")
	q = makeTiny(t, m)["author:Q101:Q201"]
	if got := [3]string(q.Text[0][2:]); got != [3]string{"Ben Author", "Dan Author", "Eve Author"} {
		t.Errorf("with three of the same form and language: %v", got)
	}
	if _, ok := makeTiny(t, tiny())["author:Q105:Q205"]; ok {
		t.Error("a work with fewer than three authors of its form is asked")
	}
	m = edit(t, m, "verdicts.tsv", "work:Q101:Q201\tkept\t-", "work:Q101:Q201\tkept\tQ202")
	q = makeTiny(t, m)["author:Q101:Q201"]
	if got := [3]string(q.Text[0][2:]); got != [3]string{"Cleo Author", "Dan Author", "Eve Author"} {
		t.Errorf("with Ben on the never-list: %v", got)
	}
}

func TestTinyLevels(t *testing.T) {
	qs := makeTiny(t, tiny())
	want := map[string]int{"capital:Q1:Q21": 1, "capital:Q2:Q22": 1, "capital:Q3:Q23": 2, "capital:Q4:Q24": 2, "capital:Q5:Q25": 3}
	for id, l := range want {
		if qs[id].Level != l {
			t.Errorf("%s: level %d, want %d", id, qs[id].Level, l)
		}
	}
	// the least known city made the most known: it moves to level 1; the fame is the lower count of the two
	m := edit(t, tiny(), "items.tsv", "Q25\t10\t", "Q25\t65\t")
	qs = makeTiny(t, m)
	if qs["capital:Q5:Q25"].Level != 1 || qs["capital:Q3:Q23"].Level != 2 || qs["capital:Q4:Q24"].Level != 3 {
		t.Errorf("levels by fame: %d %d %d", qs["capital:Q5:Q25"].Level, qs["capital:Q3:Q23"].Level, qs["capital:Q4:Q24"].Level)
	}
	// equal fame: the fact id decides, not the order of the file
	m = tiny()
	for _, c := range []string{"Q21\t50\t", "Q22\t40\t", "Q23\t30\t", "Q24\t20\t", "Q25\t10\t"} {
		m = edit(t, m, "items.tsv", c, c[:4]+"25\t")
	}
	m = edit(t, m, "capitals.tsv", "Q1\tQ21\n", "")
	m = edit(t, m, "capitals.tsv", "Q5\tQ25\n", "Q5\tQ25\nQ1\tQ21\n")
	qs = makeTiny(t, m)
	for id, l := range want {
		if qs[id].Level != l {
			t.Errorf("equal fame, %s: level %d, want %d", id, qs[id].Level, l)
		}
	}
}

func TestTinyContinentNeverList(t *testing.T) {
	q, ok := makeTiny(t, tiny())["continent:Q1:Q46"]
	if !ok {
		t.Fatal("no continent question")
	}
	if q.Text[0][1] != "Europe" || q.Text[0][2] != "Asia" || q.Text[0][3] != "Africa" {
		t.Errorf("the two nearest continents first: %v", q.Text[0])
	}
	m := edit(t, tiny(), "verdicts.tsv", "continent:Q1:Q46\tkept\t-", "continent:Q1:Q46\tkept\tQ828,Q48")
	if q, ok := makeTiny(t, m)["continent:Q1:Q46"]; ok {
		t.Errorf("the Americas and Asia on the never-list leave two continents, yet it is asked: %v", q.Text[0])
	}
	m = edit(t, tiny(), "verdicts.tsv", "continent:Q1:Q46\tkept\t-", "continent:Q1:Q46\tkept\tQ828")
	q = makeTiny(t, m)["continent:Q1:Q46"]
	if q.Text[0] != [5]string{"Aland", "Europe", "Asia", "Africa", "Oceania"} {
		t.Errorf("the Americas on the never-list: %v", q.Text[0])
	}
}

// An element's name is written as a name, with a capital, in both languages.
func TestBankElementNamesStartWithACapital(t *testing.T) {
	for _, q := range parseBank(t) {
		var names []string
		switch q.Kind {
		case "elname", "elnumber":
			names = []string{q.Text[0][1], q.Text[0][2], q.Text[0][3], q.Text[0][4], q.Text[1][1], q.Text[1][4]}
		case "elsymbol":
			names = []string{q.Text[0][0], q.Text[1][0]}
		}
		for _, n := range names {
			if r, _ := utf8.DecodeRuneInString(n); !unicode.IsUpper(r) {
				t.Errorf("%s: %q", q.ID, n)
			}
		}
	}
}

// A wrong answer of a row is never a term the row shows: that would be no trap but a slip.
func TestBankRowWrongIsNoShownTerm(t *testing.T) {
	for _, q := range parseBank(t) {
		if q.Kind != "row" {
			continue
		}
		shown := map[string]bool{}
		for _, x := range strings.Split(strings.TrimSuffix(q.Text[0][0], ", …"), ", ") {
			shown[x] = true
		}
		for _, w := range q.Text[0][2:] {
			if shown[w] {
				t.Errorf("%s: %s offers %s, a shown term", q.ID, q.Text[0][0], w)
			}
		}
	}
}

// childTiny is tiny with two more groups of five countries like Europe's, both better known than Europe: Q81..Q85 in
// North America (Naaland.., capitals Q91..Q95, Naacity..) and Q86..Q90 in Oceania (Ocaland.., capitals Q96..Q100),
// each with the borders of its first and second and of its third, fourth and fifth (Europe's Q3:Q4 and Q4:Q5
// kept); and thirty little-known countries of Africa (Q301.., capitals Q401..) with eighteen borders, so that
// the most known third of each place kind is the three groups. It gives the continent of each label.
func childTiny(t *testing.T) (fstest.MapFS, map[string]string) {
	m := tiny()
	m = edit(t, m, "borders.tsv", "Q3\tQ4\n", "Q3\tQ4\nQ4\tQ5\n")
	m = edit(t, m, "verdicts.tsv", "border:Q3:Q4\tr7", "border:Q3:Q4\tkept\t-\nborder:Q4:Q5\tkept")
	cont := map[string]string{}
	for _, w := range strings.Fields("Aland Beland Celand Deland Eland Acity Bcity Ccity Dcity Ecity") {
		cont[w] = "EU"
	}
	var countries, capitals, borders, items, verdicts string
	add := func(c, k int, code, land, city, stadt string, sl int) {
		countries += fmt.Sprintf("Q%d\t%s\n", c, code)
		capitals += fmt.Sprintf("Q%d\tQ%d\n", c, k)
		items += fmt.Sprintf("Q%d\t%d\t%s\t%s\t\nQ%d\t%d\t%s\t%s\t\n", c, sl, land, land, k, sl, city, stadt)
		verdicts += fmt.Sprintf("country:Q%d\tkept\t-\ncapital:Q%d:Q%d\tkept\t-\n", c, c, k)
		cont[land], cont[city] = code, code
	}
	border := func(a, b int) {
		borders += fmt.Sprintf("Q%d\tQ%d\n", a, b)
		verdicts += fmt.Sprintf("border:Q%d:Q%d\tkept\t-\n", a, b)
	}
	for g, code := range []string{"NA", "OC"} {
		pre := map[string]string{"NA": "Na", "OC": "Oc"}[code]
		for i, l := range []string{"a", "b", "c", "d", "e"} {
			add(81+5*g+i, 91+5*g+i, code, pre+l+"land", pre+l+"city", pre+l+"stadt", 99-10*i-g)
		}
		border(81+5*g, 82+5*g)
		border(83+5*g, 84+5*g)
		border(84+5*g, 85+5*g)
	}
	for i := range 30 {
		n := "Af" + string(rune('a'+i/26)) + string(rune('a'+i%26))
		add(301+i, 401+i, "AF", n+"land", n+"city", n+"stadt", 1)
		if i < 18 {
			border(301+i, 302+i)
		}
	}
	m = edit(t, m, "countries.tsv", "Q5\tEU\n", "Q5\tEU\n"+countries)
	m = edit(t, m, "capitals.tsv", "Q5\tQ25\n", "Q5\tQ25\n"+capitals)
	m = edit(t, m, "borders.tsv", "Q4\tQ5\n", "Q4\tQ5\n"+borders)
	m = edit(t, m, "items.tsv", "Q828\t", items+"Q828\t")
	m = edit(t, m, "verdicts.tsv", "continent:", verdicts+"continent:")
	return m, cont
}

// The children's rows of the place kinds (only of the most known third): every wrong answer is the right answer
// of a children's row of its kind; the capital kinds take their three from another part of the world (for Europe
// neither Europe nor Asia), the neighbour kind one from the subject's own continent that borders neither country
// and two from far, or three from far when its continent has none; never one of the fact's never list; and the
// use spreads over the answers.
func TestTinyChildRowsTakeTheirWrongsFromTheAnswers(t *testing.T) {
	m, cont := childTiny(t)
	m = edit(t, m, "verdicts.tsv", "capital:Q1:Q21\tkept\t-", "capital:Q1:Q21\tkept\tQ91,Q86")
	m = edit(t, m, "verdicts.tsv", "border:Q1:Q2\tkept\t-", "border:Q1:Q2\tkept\tQ81")
	// Ocaland's sea borders, which their verdict drops, with each other country of Oceania: its border with
	// Ocbland has no near one left either way
	m = edit(t, m, "borders.tsv", "Q4\tQ5\n", "Q4\tQ5\nQ86\tQ88\nQ86\tQ89\nQ86\tQ90\n")
	m = edit(t, m, "verdicts.tsv", "continent:", "border:Q86:Q88\tr7\t-\nborder:Q86:Q89\tr7\t-\nborder:Q86:Q90\tr7\t-\ncontinent:")
	next := map[string]bool{"Aland:Beland": true, "Celand:Deland": true, "Deland:Eland": true}
	for _, pre := range []string{"Na", "Oc"} {
		next[pre+"aland:"+pre+"bland"], next[pre+"cland:"+pre+"dland"], next[pre+"dland:"+pre+"eland"] = true, true, true
	}
	next["Ocaland:Occland"], next["Ocaland:Ocdland"], next["Ocaland:Oceland"] = true, true, true
	qs := makeTiny(t, m)
	n, rights, use := map[string]int{}, map[string]map[string]bool{}, map[string]map[string]int{}
	for _, q := range qs {
		if q.Child && q.Level == 0 {
			if rights[q.Kind] == nil {
				rights[q.Kind], use[q.Kind] = map[string]bool{}, map[string]int{}
			}
			rights[q.Kind][q.Text[0][1]] = true
		}
	}
	for _, q := range qs {
		if !q.Child || q.Kind != "capital" && q.Kind != "capitalof" && q.Kind != "neighbour" {
			continue
		}
		n[q.Kind]++
		base := qs[strings.TrimSuffix(q.ID, ":child")]
		if q.Level != 0 || base.Level != 1 || [2]string(base.Text[0][:2]) != [2]string(q.Text[0][:2]) {
			t.Errorf("%s: level %d, its fact's row %s on level %d", q.ID, q.Level, base.ID, base.Level)
		}
		home, near := cont[q.Text[0][0]], 0
		for _, w := range q.Text[0][2:] {
			use[q.Kind][w]++
			if !rights[q.Kind][w] {
				t.Errorf("%s: %s is the right answer of no children's row", q.ID, w)
			}
			if w == "Naacity" && q.ID == "capital:Q1:Q21:child" || w == "Ocaland" && q.ID == "capitalof:Q1:Q21:child" ||
				w == "Naaland" && strings.HasPrefix(q.ID, "neighbour:Q1:Q2") {
				t.Errorf("%s: %s is on the never list", q.ID, w)
			}
			switch c := cont[w]; {
			case q.Kind == "neighbour" && c == home:
				near++
				if next[q.Text[0][0]+":"+w] || next[w+":"+q.Text[0][0]] || next[q.Text[0][1]+":"+w] || next[w+":"+q.Text[0][1]] {
					t.Errorf("%s: %s is a neighbour", q.ID, w)
				}
			case !farFrom(home, c):
				t.Errorf("%s: %s (%s) is near %s", q.ID, w, c, home)
			}
		}
		want := 1
		if strings.HasPrefix(q.ID, "neighbour:Q86:Q87:") || strings.HasPrefix(q.ID, "neighbour:Q87:Q86:") {
			want = 0
		}
		if q.Kind == "neighbour" && near != want {
			t.Errorf("%s: %d wrong answers from near, want %d: %v", q.ID, near, want, q.Text[0])
		}
	}
	for k, u := range use {
		lo, hi := 1<<30, 0
		for a := range rights[k] {
			lo, hi = min(lo, u[a]), max(hi, u[a])
		}
		t.Logf("%s: %d children's rows, each answer a wrong one %d to %d times", k, n[k], lo, hi)
		// in Oceania four neighbour rows have only Ocbland for the near one: the capital kinds show the spread
		if k != "neighbour" && hi > 2*max(lo, 1) {
			t.Errorf("%s: the use is not spread: %d to %d (%v)", k, lo, hi, u)
		}
	}
	if n["capital"] < 10 || n["capitalof"] < 10 || n["neighbour"] < 12 {
		t.Errorf("children's rows: %v", n)
	}
}

// A children's row that finds too few wrong answers is dropped, and its answer is then no wrong answer of the
// others: Naaland's capital row, with all but one of Europe and Oceania on its never list, has none, and Naacity
// leaves the capital rows.
func TestTinyChildAnswerLeavesWithItsDroppedRow(t *testing.T) {
	m, _ := childTiny(t)
	m = edit(t, m, "verdicts.tsv", "capital:Q81:Q91\tkept\t-",
		"capital:Q81:Q91\tkept\tQ21,Q22,Q23,Q24,Q25,Q96,Q97,Q98,Q99")
	qs := makeTiny(t, m)
	if _, ok := qs["capital:Q81:Q91:child"]; ok {
		t.Error("a children's row with too few wrong answers")
	}
	if _, ok := qs["capital:Q82:Q92:child"]; !ok {
		t.Error("Nabland's capital has no children's row")
	}
	for id, q := range qs {
		if q.Kind == "capital" && q.Child && strings.Contains(strings.Join(q.Text[0][2:], "|"), "Naacity") {
			t.Errorf("%s offers the answer of a dropped row: %v", id, q.Text[0])
		}
	}
}

// noNear are the children's neighbour rows whose continent has no country for a wrong answer from near: North
// America's three answers are Canada, the United States and Mexico, and the third borders the second.
var noNear = map[string]bool{"neighbour:Q16:Q30:child": true, "neighbour:Q30:Q16:child": true,
	"neighbour:Q30:Q96:child": true, "neighbour:Q96:Q30:child": true}

// childUseBound is the most a candidate may stand as a wrong answer in the children's rows of a kind. The rule of
// far sets it: the 48 capital rows of Europe and Asia have only the ten answers of Africa and the Americas for
// their 144 wrong answers (15 at least for one); the 148 neighbour rows of Europe and Asia take two each of the
// thirteen answers of Africa and the Americas (23 at least), which also stand near in their own continent.
var childUseBound = map[string]int{"capital": 15, "capitalof": 15, "neighbour": 24}

// The children's place rows of the bank: each wrong answer is the right answer of a children's row of its kind and
// stands at most childUseBound times; a neighbour row has exactly one wrong answer of the subject's continent
// (or is on noNear), a neighbour of neither country in borders.tsv nor on the fact's never list, and its two
// others are far; the capital kinds have three far ones.
func TestBankChildPlaceWrongs(t *testing.T) {
	s := source(t)
	cont, byLabel := map[string]string{}, map[string]string{} // country -> continent; en label of a country or capital -> country
	for _, r := range s.files["countries.tsv"] {
		cont[r[0]] = r[1]
		byLabel[s.label(r[0], 0)] = r[0]
	}
	for _, r := range s.files["capitals.tsv"] {
		if s.kept("capital:" + r[0] + ":" + r[1]) {
			byLabel[s.label(r[1], 0)] = r[0]
		}
	}
	next := map[string]bool{}
	for _, r := range s.files["borders.tsv"] {
		next[r[0]+":"+r[1]], next[r[1]+":"+r[0]] = true, true
	}
	rights := map[string][2]map[string]bool{}
	use := map[string]map[string]int{}
	var rows []Question
	for _, q := range parseBank(t) {
		if q.Level != 0 || q.Kind != "capital" && q.Kind != "capitalof" && q.Kind != "neighbour" {
			continue
		}
		if _, ok := rights[q.Kind]; !ok {
			rights[q.Kind] = [2]map[string]bool{{}, {}}
			use[q.Kind] = map[string]int{}
		}
		for l := range 2 {
			rights[q.Kind][l][q.Text[l][1]] = true
		}
		rows = append(rows, q)
	}
	seenNoNear := 0
	for _, q := range rows {
		p := strings.Split(q.ID, ":")
		home, near := cont[p[1]], 0
		for i, w := range q.Text[0][2:] {
			use[q.Kind][w]++
			for l := range 2 {
				if !rights[q.Kind][l][q.Text[l][2+i]] {
					t.Errorf("%s: %s is the right answer of no children's %s row", q.ID, q.Text[l][2+i], q.Kind)
				}
			}
			o := byLabel[w]
			if o == "" {
				t.Fatalf("%s: %s is no country and no capital", q.ID, w)
			}
			if q.Kind == "neighbour" && cont[o] == home {
				near++
				if next[p[1]+":"+o] || next[p[2]+":"+o] || s.never(factOf(q), o) {
					t.Errorf("%s: %s, the one from near, borders one of the two or is on the never list", q.ID, w)
				}
			} else if !farFrom(home, cont[o]) {
				t.Errorf("%s: %s (%s) is near %s", q.ID, w, cont[o], home)
			}
		}
		if q.Kind == "neighbour" {
			want := 1
			if noNear[q.ID] {
				want = 0
				seenNoNear++
			}
			if near != want {
				t.Errorf("%s: %d wrong answers from %s, want %d", q.ID, near, home, want)
			}
		}
	}
	if seenNoNear != len(noNear) {
		t.Errorf("%d rows of noNear in the bank, want %d", seenNoNear, len(noNear))
	}
	for _, k := range []string{"capital", "capitalof", "neighbour"} {
		var ws []string
		for w := range use[k] {
			ws = append(ws, w)
		}
		sort.Slice(ws, func(i, j int) bool {
			return use[k][ws[i]] > use[k][ws[j]] || use[k][ws[i]] == use[k][ws[j]] && ws[i] < ws[j]
		})
		if len(ws) == 0 {
			t.Fatalf("%s: no children's rows", k)
		}
		t.Logf("%s: %d answers, %d of them a wrong answer, %d to %d times", k, len(rights[k][0]), len(ws),
			use[k][ws[len(ws)-1]], use[k][ws[0]])
		if use[k][ws[0]] > childUseBound[k] {
			t.Errorf("%s: %s is a wrong answer %d times, more than %d", k, ws[0], use[k][ws[0]], childUseBound[k])
		}
	}
}

// A surprising fact (marks.tsv) is never a question for children: no child row of its border, its continent row
// only for Middle and Hard; the facts without the mark keep theirs.
func TestTinySurprisingIsNoChildRow(t *testing.T) {
	m, _ := childTiny(t)
	m = edit(t, m, "marks.tsv", "reason\n",
		"reason\nborder:Q1:Q2\tsurprising\ta border between continents\ncontinent:Q1:Q46\tsurprising\tit surprises\n")
	m = edit(t, m, "verdicts.tsv", "continent:Q1:Q46\tkept\t-\n", "continent:Q1:Q46\tkept\t-\ncontinent:Q2:Q46\tkept\t-\n")
	m = edit(t, m, "continents.tsv", "Q1\tQ46\n", "Q1\tQ46\nQ2\tQ46\n")
	qs := makeTiny(t, m)
	for id, q := range qs {
		if q.Kind == "neighbour" && q.Child && (q.Text[0][0] == "Aland" || q.Text[0][0] == "Beland") {
			t.Errorf("%s: a surprising border for children", id)
		}
	}
	if q, ok := qs["continent:Q1:Q46"]; !ok || q.Child {
		t.Errorf("the surprising continent: %v, for children %v", ok, q.Child)
	}
	if q, ok := qs["continent:Q2:Q46"]; !ok || !q.Child {
		t.Errorf("a continent that does not surprise: %v, for children %v", ok, q.Child)
	}
	if !qs["capital:Q1:Q21:child"].Child {
		t.Error("a fact without the mark lost its children's row")
	}
	// the mark names a kept fact
	if _, err := load(edit(t, m, "marks.tsv", "border:Q1:Q2\tsurprising", "border:Q3:Q5\tsurprising")); err == nil {
		t.Error("a mark of a fact without a verdict")
	}
}

// factOf is the fact a row of the embedded bank asks.
func factOf(q Question) string {
	p := strings.Split(strings.TrimSuffix(q.ID, ":child"), ":")
	switch q.Kind {
	case "neighbour":
		if qnum(p[1]) > qnum(p[2]) {
			p[1], p[2] = p[2], p[1]
		}
		return "border:" + p[1] + ":" + p[2]
	case "capital", "capitalof":
		return "capital:" + p[1] + ":" + p[2]
	case "continent":
		return strings.Join(p, ":")
	}
	return ""
}

// The desk's never lines (fact/item) reach the fact's never list in verdicts.tsv, and the item is no choice of
// the fact's rows; the surprising facts of marks.tsv have no row for children.
func TestBankDeskNeverAndSurprising(t *testing.T) {
	s := source(t)
	desk, err := readTSV(os.DirFS("../source/tools"), "desk.tsv", 3)
	if err != nil {
		t.Fatal(err)
	}
	never := map[string]string{}
	for _, r := range desk {
		if r[0] == "never" {
			f, q, _ := strings.Cut(r[1], "/")
			never[f] = q
			if !s.verdicts[f].never[q] {
				t.Errorf("desk never %s: %s is not on the fact's never list", f, q)
			}
		}
	}
	surprising, rows := 0, 0
	for f := range s.marks {
		if s.marked(f, markSurprising) {
			surprising++
		}
	}
	for _, q := range parseBank(t) {
		f := factOf(q)
		if q.Child && s.marked(f, markSurprising) {
			t.Errorf("%s: a surprising fact for children", q.ID)
		}
		if item, ok := never[f]; ok {
			rows++
			for l := range 2 {
				for _, c := range q.Text[l][2:] {
					if c == s.labels(item)[l] {
						t.Errorf("%s offers %s", q.ID, c)
					}
				}
			}
		}
	}
	if len(never) < 4 || rows < 4 || surprising < 18 {
		t.Errorf("%d never lines, %d rows of their facts, %d surprising facts", len(never), rows, surprising)
	}
}

// Each line of labels.tsv is the item's label in its language, and the bank shows no long state name, no
// name in another language where the German one is set, and no German name with the father's name (a word in
// -witsch or -jewna before the last).
func TestBankLabelsOverTheSnapshot(t *testing.T) {
	s := source(t)
	for _, r := range s.files["labels.tsv"] {
		q, lang, _ := strings.Cut(r[0], ":")
		if got := s.labels(q)[map[string]int{"en": 0, "de": 1}[lang]]; got != r[1] {
			t.Errorf("%s: %q, labels.tsv says %q", r[0], got, r[1])
		}
	}
	long := []string{"Republic of China", "Volksrepublik", "Kingdom of the", "Königreich der", "Naoero", "Aşgabat",
		"Yaren District", "Earl of", "Joseph Sheridan", "Hodgman", "Lyman", "Mario Alberto", "I Promessi"}
	for _, q := range parseBank(t) {
		for l := range 2 {
			for _, x := range q.Text[l] {
				ws := strings.Fields(x)
				for i, w := range ws {
					// the father's name stands before the surname; a surname may end so too (Malewitsch)
					if l == 1 && i < len(ws)-1 && (strings.HasSuffix(w, "witsch") || strings.HasSuffix(w, "jewna")) {
						t.Errorf("%s: %q holds the father's name", q.ID, x)
					}
				}
				for _, w := range long {
					if strings.Contains(x, w) {
						t.Errorf("%s: %q", q.ID, x)
					}
				}
			}
		}
	}
}
