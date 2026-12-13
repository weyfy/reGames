package quiz

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

// question is one line of the bank: Text per language holds the subject, the right answer, then the three wrong
// ones.
type question struct {
	ID    string
	Kind  int  // index into Kinds
	Level int  // 1..3, the tertile of fame for Middle and Hard; 0: a row only for children
	Child bool // the row is one of the children's (the questions' level 1, For children)
	Text  [2][5]string
	Fact  string // the fact the question asks: a round asks each fact once (factOf)
}

// questions is the bank read from BankFile: the questions in the file's order and an index by id.
type questions struct {
	all  []question
	byID map[string]int
}

var bank = mustRead(BankFile)

func mustRead(file string) *questions {
	b, err := readBank(file)
	if err != nil {
		panic(err) // the embedded bank is checked by the tests and by tools/quiz-bank.sh check
	}
	return b
}

// readBank reads the lines of bank.tsv: id, kind, level, then five fields per language.
func readBank(file string) (*questions, error) {
	b := &questions{byID: map[string]int{}}
	kinds := map[string]int{}
	for i, k := range Kinds {
		kinds[k.ID] = i
	}
	for n, line := range strings.Split(strings.TrimSuffix(file, "\n"), "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 3+2*5 {
			return nil, fmt.Errorf("bank line %d: %d fields", n+1, len(f))
		}
		k, ok := kinds[f[1]]
		if !ok {
			return nil, fmt.Errorf("bank line %d: kind %q", n+1, f[1])
		}
		l, child, ok := ParseLevel(f[2])
		if !ok {
			return nil, fmt.Errorf("bank line %d: level %q", n+1, f[2])
		}
		if _, dup := b.byID[f[0]]; dup {
			return nil, fmt.Errorf("bank line %d: %s twice", n+1, f[0])
		}
		q := question{ID: f[0], Kind: k, Level: l, Child: child}
		copy(q.Text[0][:], f[3:8])
		copy(q.Text[1][:], f[8:13])
		q.Fact = factOf(q.ID, f[1], q.Text[0][1])
		b.byID[q.ID] = len(b.all)
		b.all = append(b.all, q)
	}
	return b, nil
}

// factOf is the fact a question asks, so a round does not ask one fact twice in two kinds or two directions: the
// element for its name, number and symbol; the country and its capital for "the capital of" and "capital of
// which country"; the two countries in either order for a border; the value of the right fraction; the planet
// and its place for both planet kinds. Any other question is its own fact.
func factOf(id, kind, right string) string {
	p := strings.Split(id, ":")
	switch {
	case (kind == "elname" || kind == "elnumber" || kind == "elsymbol") && len(p) >= 2:
		return "element:" + p[1]
	case (kind == "capital" || kind == "capitalof") && len(p) >= 3:
		return "capital:" + p[1] + ":" + p[2]
	case (kind == "planet" || kind == "planetplace") && len(p) >= 3:
		return "planet:" + p[1] + ":" + p[2]
	case kind == "neighbour" && len(p) >= 3:
		return "border:" + min(p[1], p[2]) + ":" + max(p[1], p[2])
	case kind == "fraction":
		if r, ok := new(big.Rat).SetString(right); ok {
			return "fraction:" + r.RatString()
		}
	}
	return id
}

// LevelField is the bank's third field: the level 1..3 of Middle and Hard, with "c" after it when the row is
// also one of the children's, or "c" alone for a row only for children.
func LevelField(level int, child bool) string {
	switch {
	case level == 0 && child:
		return "c"
	case child:
		return strconv.Itoa(level) + "c"
	}
	return strconv.Itoa(level)
}

// ParseLevel reads the bank's third field (LevelField); ok is false for anything else.
func ParseLevel(f string) (level int, child, ok bool) {
	if f == "c" {
		return 0, true, true
	}
	t, child := strings.CutSuffix(f, "c")
	l, err := strconv.Atoi(t)
	if err != nil || l < 1 || l > 3 || strconv.Itoa(l) != t {
		return 0, false, false
	}
	return l, child, true
}

// fits reports whether a question belongs to the questions' level: 1 (For children) the children's rows, 2
// (Middle) the bank levels 1 and 2, 3 (Hard) the bank levels 2 and 3.
func fits(level int, q question) bool {
	switch level {
	case 1:
		return q.Child
	case 2:
		return q.Level == 1 || q.Level == 2
	case 3:
		return q.Level == 2 || q.Level == 3
	}
	return false
}

// pool is the questions of a game level per kind (index into Kinds), in the bank's order.
func (b *questions) pool(level int) [][]int {
	p := make([][]int, len(Kinds))
	for i, q := range b.all {
		if fits(level, q) {
			p[q.Kind] = append(p[q.Kind], i)
		}
	}
	return p
}
