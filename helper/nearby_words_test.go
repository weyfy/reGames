package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The sentences of play nearby (docs/nearby.md, section 7, "Every sentence of play nearby"): the table and the
// code are the same. Each sentence of the code is a row of the table once, each row's sentence is in the code,
// and each is short, says "Bluetooth" for the radio, and has its next step.

// wordRow is one row of the table.
type wordRow struct{ where, when, words, next string }

func wordTable(t *testing.T) []wordRow {
	t.Helper()
	b, err := os.ReadFile("../docs/nearby.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	i, j := strings.Index(doc, "<!-- nearby-words -->"), strings.Index(doc, "<!-- /nearby-words -->")
	if i < 0 || j < i {
		t.Fatal("docs/nearby.md has no table of sentences between <!-- nearby-words --> and <!-- /nearby-words -->")
	}
	var rows []wordRow
	for _, l := range strings.Split(doc[i:j], "\n") {
		if !strings.HasPrefix(l, "| ") || strings.HasPrefix(l, "| Where ") {
			continue
		}
		c := strings.Split(strings.Trim(l, "| "), " | ")
		if len(c) != 4 {
			t.Fatalf("a row of the table has %d cells, not 4: %s", len(c), l)
		}
		w := c[2]
		if len(w) < 2 || w[0] != '"' || w[len(w)-1] != '"' {
			t.Fatalf("the words of a row are not one quoted sentence: %s", l)
		}
		rows = append(rows, wordRow{c[0], c[1], w[1 : len(w)-1], c[3]})
	}
	if len(rows) == 0 {
		t.Fatal("the table of sentences is empty")
	}
	return rows
}

// goStrings reads the string constants of a Go file: name → value. A constant that names another one
// (link.NearLooking) takes that one's value from more.
func goStrings(t *testing.T, path string, more map[string]string) map[string]string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.CONST {
			continue
		}
		for _, sp := range g.Specs {
			v := sp.(*ast.ValueSpec)
			for k, n := range v.Names {
				if k >= len(v.Values) {
					continue
				}
				switch x := v.Values[k].(type) {
				case *ast.BasicLit:
					if x.Kind == token.STRING {
						out[n.Name], _ = strconv.Unquote(x.Value)
					}
				case *ast.SelectorExpr:
					if s, ok := more[x.Sel.Name]; ok {
						out[n.Name] = s
					}
				}
			}
		}
	}
	return out
}

// codeSentences: every sentence of play nearby in the code, by where it is defined.
func codeSentences(t *testing.T) map[string]string {
	t.Helper()
	all := map[string]string{}
	link := goStrings(t, "../link/client.go", nil)
	for n, s := range link {
		if regexp.MustCompile(`^Near[A-Z]`).MatchString(n) {
			all[s] = "link." + n
		}
	}
	for n, s := range goStrings(t, "nearby.go", link) {
		if regexp.MustCompile(`^near[A-Z]\w*Text$`).MatchString(n) {
			all[s] = n
		}
	}
	// The card's own lines: the QML strings that are sentences.
	b, err := os.ReadFile("../shell/NearbyCard.qml")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`"([A-Z][^"]* [^"]*[.…])"`).FindAllStringSubmatch(string(b), -1) {
		all[m[1]] = "shell/NearbyCard.qml"
	}
	return all
}

func TestNearbyWordsTable(t *testing.T) {
	rows := wordTable(t)
	code := codeSentences(t)
	for _, want := range []string{nearShowText, nearGoneText, nearWaitText, nearNameText, nearDigitsText} {
		if code[want] == "" {
			t.Fatalf("the test misses a sentence of the code: %q", want)
		}
	}
	seen := map[string]int{}
	for _, r := range rows {
		seen[r.words]++
	}
	for s, where := range code {
		if seen[s] != 1 {
			t.Errorf("%s: %q is in the table %d times, not once", where, s, seen[s])
		}
	}
	// Each row's sentence is in the code: a constant above, or (with "Anna" for the name) a line of the link.
	var src strings.Builder
	for _, f := range []string{"nearby.go", "../link/client.go", "../link/remote.go", "../link/together.go", "../shell/NearbyCard.qml"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src.Write(b)
	}
	for _, r := range rows {
		if code[r.words] != "" {
			continue
		}
		for _, part := range strings.Split(r.words, "Anna") {
			if part != "" && !strings.Contains(src.String(), part) {
				t.Errorf("the table's %q is not in the code", r.words)
			}
		}
	}
	radio := regexp.MustCompile(`(?i)\b(radio|BLE|BT|low.energy)\b`)
	for _, r := range rows {
		if n := len(strings.Fields(r.words)); n > 25 {
			t.Errorf("%q has %d words: a sentence of the card is short", r.words, n)
		}
		if w := radio.FindString(r.words); w != "" {
			t.Errorf("%q says %q: the screen says Bluetooth", r.words, w)
		}
		if strings.Contains(strings.ToLower(r.words), "bluetooth") && !strings.Contains(r.words, "Bluetooth") ||
			strings.Count(strings.ToLower(r.words), "bluetooth") != strings.Count(r.words, "Bluetooth") {
			t.Errorf("%q: it is spelt Bluetooth", r.words)
		}
		if w := screenWords.FindString(r.words); w != "" {
			t.Errorf("%q has the word %q", r.words, w)
		}
		if r.where == "" || r.when == "" || r.next == "" {
			t.Errorf("%q: a row says where, when and the next step", r.words)
		}
		if strings.Contains(r.next, "in the sentence") && !nextStep.MatchString(r.words) {
			t.Errorf("%q: the next step is not in the sentence", r.words)
		}
	}
}

// nextStep: the verbs of a sentence that says what to do.
var nextStep = regexp.MustCompile(`\b(Switch|Hold|check|Bring|try|Look|type|Update|tap|Tap|Show|Keep|Give)\b`)

// The page test of the card (tools/qmltest/tst_nearbycard.qml) shows every sentence of the card whole, upright
// and on its side; its copies of the sentences are those of the table.
func TestNearbyCardTestHasTheSentences(t *testing.T) {
	b, err := os.ReadFile("../tools/qmltest/tst_nearbycard.qml")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, r := range wordTable(t) {
		if !strings.Contains(r.where, "card") {
			continue
		}
		n++
		if !strings.Contains(string(b), strconv.Quote(r.words)) {
			t.Errorf("tools/qmltest/tst_nearbycard.qml lacks %q", r.words)
		}
	}
	if n < 20 {
		t.Fatalf("only %d sentences of the card in the table", n)
	}
}
