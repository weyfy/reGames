// Package bank is stage 2 of the quiz's questions: from the snapshot in games/quiz/source/ (stage 1, run by hand
// with the network: source/tools/README.md) it makes games/quiz/bank.tsv. It is pure: no network, no clock, and
// no chance but fixed seeds, so the same snapshot always gives the same bytes (TestBankIsMadeFromSnapshot, and
// tools/quiz-bank.sh check).
//
// One line per question, sorted by id, 13 fields: id, kind, level (quiz.LevelField: 1 to 3 for Middle and Hard,
// a "c" after it for a row that is also the children's, "c" alone for a row only for children), then the
// subject, the right answer and the three wrong ones in English, then the same in German. The prompts live in
// quiz.Kinds.
package bank

import (
	"bufio"
	"bytes"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"gamespaper/games/quiz"
)

// Question is one line of the bank.
type Question struct {
	ID    string
	Kind  string
	Level int  // 1..3; 0 for a row only for children
	Child bool // a row of the children's (quiz.Kind.Child says which)
	// Text per language (quiz.Langs): the subject, then the right answer, then the three wrong ones.
	Text [2][5]string
	fact string // the fact id of verdicts.tsv (numbers: the id), for the levels
	fame int    // the lower sitelink count of subject and answer (places, elements, works)
}

// Report says what each rule cost, per kind: the facts read, kept by their verdict, and each drop of stage 2.
type Report struct {
	Kinds []string
	Count map[string]map[string]int // kind -> what -> how many
}

func (r *Report) add(kind, what string, n int) {
	if r.Count[kind] == nil {
		r.Count[kind] = map[string]int{}
		r.Kinds = append(r.Kinds, kind)
	}
	r.Count[kind][what] += n
}

// String writes the report one kind a line.
func (r *Report) String() string {
	var b strings.Builder
	for _, k := range r.Kinds {
		var ws []string
		for w := range r.Count[k] {
			ws = append(ws, w)
		}
		sort.Strings(ws)
		fmt.Fprintf(&b, "%s:", k)
		for _, w := range ws {
			fmt.Fprintf(&b, " %s %d;", w, r.Count[k][w])
		}
		b.WriteString("\n")
	}
	return b.String()
}

// Stage 2's drops, by name in the report.
const (
	dropVerdict  = "dropped by its verdict"
	dropLabel    = "dropped: no label in en or de"
	dropGive     = "dropped: the subject gives the answer away"
	dropWrong    = "dropped: fewer than three wrong answers"
	dropField    = "dropped: a tab or a line break in a field"
	dropSecond   = "dropped: the second method disagrees"
	dropSame     = "dropped: two choices read the same"
	dropLong     = "dropped: the subject is longer than two lines of the page"
	countKept    = "facts kept"
	countFacts   = "facts read"
	countQuestns = "questions"
	countChild   = "questions for children"
)

// Make runs stage 2 on the snapshot folder src (games/quiz/source/) and returns the bank's bytes.
func Make(src fs.FS) ([]byte, error) {
	b, _, err := MakeReport(src)
	return b, err
}

// MakeReport is Make with the report of what each rule cost.
func MakeReport(src fs.FS) ([]byte, *Report, error) {
	s, err := load(src)
	if err != nil {
		return nil, nil, err
	}
	qs, rep, err := s.questions()
	if err != nil {
		return nil, nil, err
	}
	return write(qs), rep, nil
}

func (s *snap) questions() ([]Question, *Report, error) {
	rep := &Report{Count: map[string]map[string]int{}}
	makers := map[string]func(*snap, *Report) []Question{
		"capital": (*snap).capitals, "capitalof": (*snap).capitalsOf, "neighbour": (*snap).neighbours,
		"continent": (*snap).continents, "elname": (*snap).elNames, "elnumber": (*snap).elNumbers,
		"elsymbol": (*snap).elSymbols, "sum": (*snap).sums, "numeral": (*snap).numerals,
		"fraction": (*snap).fractions, "prime": (*snap).primes, "row": (*snap).rows, "author": (*snap).authors,
		"painter": (*snap).painters, "animal": (*snap).animals,
		"planet": (*snap).planets, "planetplace": (*snap).planetPlaces, "moon": (*snap).moons, "star": (*snap).stars,
	}
	var all []Question
	for _, k := range quiz.Kinds {
		mk := makers[k.ID]
		if mk == nil {
			return nil, nil, fmt.Errorf("kind %s has no maker", k.ID)
		}
		qs := mk(s, rep)
		for _, q := range qs {
			if q.Level < 0 || q.Level > 3 || q.Level == 0 && !q.Child {
				return nil, nil, fmt.Errorf("%s: level %d", q.ID, q.Level)
			}
			if q.Child && k.Child == "" {
				return nil, nil, fmt.Errorf("%s: a row for children of a kind without them", q.ID)
			}
		}
		rep.add(k.ID, countQuestns, len(qs))
		child := 0
		for _, q := range qs {
			if q.Child {
				child++
			}
		}
		rep.add(k.ID, countChild, child)
		for l := 1; l <= 3; l++ {
			n := 0
			for _, q := range qs {
				if q.Level == l {
					n++
				}
			}
			rep.add(k.ID, fmt.Sprintf("questions on level %d", l), n)
		}
		all = append(all, qs...)
	}
	if len(makers) != len(quiz.Kinds) {
		return nil, nil, fmt.Errorf("%d makers for %d kinds", len(makers), len(quiz.Kinds))
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
	for i := 1; i < len(all); i++ {
		if all[i].ID == all[i-1].ID {
			return nil, nil, fmt.Errorf("id %s twice", all[i].ID)
		}
	}
	return all, rep, nil
}

func write(qs []Question) []byte {
	var b bytes.Buffer
	for _, q := range qs {
		f := []string{q.ID, q.Kind, quiz.LevelField(q.Level, q.Child)}
		f = append(f, q.Text[0][:]...)
		f = append(f, q.Text[1][:]...)
		b.WriteString(strings.Join(f, "\t"))
		b.WriteByte('\n')
	}
	return b.Bytes()
}

// subjectMost is the longest subject in characters: the page shows the subject in large type in at most two lines,
// and on its side in the left half. "Ein Sonntagnachmittag auf der Insel La Grande Jatte" (51) fits there; "Der
// Kaiser Napoleon in seinem Arbeitszimmer im Tuilerien-Palast" (63, the title of the German Wikipedia too) is cut.
const subjectMost = 55

// accept checks one question before it goes in: a label in both languages, no tab or line break, four choices
// that read differently after case folding, a subject of at most subjectMost characters, and no give-away, in one
// language or across the two. It counts what it drops.
func accept(rep *Report, q Question) bool {
	k, _ := quiz.KindOf(q.Kind)
	for l := range q.Text {
		for i, t := range q.Text[l] {
			if t == "" && (i > 0 || k.Category != quiz.CatNumbers) {
				rep.add(q.Kind, dropLabel, 1)
				return false
			}
		}
		for _, t := range q.Text[l] {
			if strings.ContainsAny(t, "\t\n\r") {
				rep.add(q.Kind, dropField, 1)
				return false
			}
		}
		seen := map[string]bool{}
		for _, t := range q.Text[l][1:] {
			if seen[caseFold(t)] {
				rep.add(q.Kind, dropSame, 1)
				return false
			}
			seen[caseFold(t)] = true
		}
		if utf8.RuneCountInString(q.Text[l][0]) > subjectMost {
			rep.add(q.Kind, dropLong, 1)
			return false
		}
		// the subject against the right answer in its own language and in the other one: a subject that is the
		// answer's name in the other language gives it away to a player who knows both
		if givesAway(q.Text[l][0], q.Text[l][1]) || givesAway(q.Text[l][0], q.Text[1-l][1]) {
			rep.add(q.Kind, dropGive, 1)
			return false
		}
	}
	return true
}

// caseFold is the form in which two choices may not be equal: lower case, ß as ss.
func caseFold(s string) string {
	return strings.ToLower(strings.NewReplacer("ß", "ss", "ẞ", "ss").Replace(s))
}

// levels gives each question of one kind its level: the tertiles of fame (the lower sitelink count of subject and
// answer) over the kind's facts, the most known first, ties broken by the fact id. The questions of one fact (a
// border asked both ways) share its level.
func levels(qs []Question) {
	fame := map[string]int{}
	for _, q := range qs {
		fame[q.fact] = q.fame
	}
	facts := make([]string, 0, len(fame))
	for f := range fame {
		facts = append(facts, f)
	}
	sort.Slice(facts, func(i, j int) bool {
		if fame[facts[i]] != fame[facts[j]] {
			return fame[facts[i]] > fame[facts[j]]
		}
		return facts[i] < facts[j]
	})
	lv := map[string]int{}
	for i, f := range facts {
		lv[f] = 1 + 3*i/len(facts)
	}
	for i := range qs {
		qs[i].Level = lv[qs[i].fact]
	}
}

// ---------------------------------------------------------------------------------------------- the snapshot

type item struct {
	sl    int
	label [3]string // en, de, mul
}

type verdict struct {
	keep  bool
	never map[string]bool
}

type snap struct {
	items    map[string]item
	over     map[string]string // "Q1:de" -> label (labels.tsv)
	verdicts map[string]verdict
	marks    map[string]map[string]bool // fact id -> its marks of marks.tsv ("child", "surprising")
	files    map[string][][]string
}

// The marks of marks.tsv (stage 1 writes them from the desk's lines and its own findings).
const (
	markChild      = "child"      // an everyday element or an animal of the desk's list for children's questions
	markSurprising = "surprising" // a fact that surprises: never a question for children
)

// The files stage 2 reads, with their number of fields.
var files = map[string]int{
	"countries.tsv": 2, "capitals.tsv": 2, "borders.tsv": 2, "continents.tsv": 2, "elements.tsv": 3,
	"works.tsv": 2, "authors.tsv": 2, "work-props.tsv": 3, "items.tsv": 5, "verdicts.tsv": 3, "labels.tsv": 3,
	"accepted.tsv": 3, "marks.tsv": 3,
	"animals.tsv": 3, "planets.tsv": 2, "moons.tsv": 2, "stars.tsv": 2, "constellations.tsv": 2,
	"paintings.tsv": 2, "people.tsv": 3,
}

func readTSV(src fs.FS, name string, n int) ([][]string, error) {
	data, err := fs.ReadFile(src, name)
	if err != nil {
		return nil, err
	}
	var rows [][]string
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 1<<16), 1<<20)
	for ln := 1; sc.Scan(); ln++ {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != n {
			return nil, fmt.Errorf("%s line %d: %d fields, want %d", name, ln, len(f), n)
		}
		rows = append(rows, f)
	}
	return rows, sc.Err()
}

func load(src fs.FS) (*snap, error) {
	s := &snap{items: map[string]item{}, over: map[string]string{}, verdicts: map[string]verdict{},
		files: map[string][][]string{}, marks: map[string]map[string]bool{}}
	for name, n := range files {
		rows, err := readTSV(src, name, n)
		if err != nil {
			return nil, err
		}
		s.files[name] = rows
	}
	for _, r := range s.files["items.tsv"] {
		it := item{label: [3]string{r[2], r[3], r[4]}}
		if r[1] != "" {
			n, err := strconv.Atoi(r[1])
			if err != nil {
				return nil, fmt.Errorf("items.tsv: %s: sitelinks %q", r[0], r[1])
			}
			it.sl = n
		}
		if _, dup := s.items[r[0]]; dup {
			return nil, fmt.Errorf("items.tsv: %s twice", r[0])
		}
		s.items[r[0]] = it
	}
	for _, r := range s.files["labels.tsv"] {
		if r[1] == "" || r[2] == "" {
			return nil, fmt.Errorf("labels.tsv: %s without a label or a reason", r[0])
		}
		s.over[r[0]] = r[1]
	}
	for _, r := range s.files["marks.tsv"] {
		if r[1] != markChild && r[1] != markSurprising || r[2] == "" {
			return nil, fmt.Errorf("marks.tsv: %s: mark %q, reason %q", r[0], r[1], r[2])
		}
		if s.marks[r[0]] == nil {
			s.marks[r[0]] = map[string]bool{}
		}
		s.marks[r[0]][r[1]] = true
	}
	for _, r := range s.files["verdicts.tsv"] {
		v := verdict{keep: r[1] == "kept", never: map[string]bool{}}
		if r[2] != "-" {
			for _, q := range strings.Split(r[2], ",") {
				v.never[q] = true
			}
		}
		if _, dup := s.verdicts[r[0]]; dup {
			return nil, fmt.Errorf("verdicts.tsv: %s twice", r[0])
		}
		s.verdicts[r[0]] = v
	}
	for f := range s.marks {
		if !s.kept(f) {
			return nil, fmt.Errorf("marks.tsv: %s is no kept fact", f)
		}
	}
	return s, nil
}

// kept reports whether verdicts.tsv keeps the fact (a fact without a verdict is not kept).
func (s *snap) kept(fact string) bool { return s.verdicts[fact].keep }

// marked reports whether marks.tsv gives the fact the mark.
func (s *snap) marked(fact, mark string) bool { return s.marks[fact][mark] }

// never reports whether q may never be a wrong answer for the fact.
func (s *snap) never(fact, q string) bool { return s.verdicts[fact].never[q] }

// label is the item's label in a language (0 en, 1 de): labels.tsv first, then the snapshot's label in that
// language, then its "mul" label; "" when none. Every ' is written ’.
func (s *snap) label(q string, lang int) string {
	t, ok := s.over[q+":"+quiz.Langs[lang]]
	if !ok {
		it := s.items[q]
		t = it.label[lang]
		if t == "" {
			t = it.label[2]
		}
	}
	return strings.ReplaceAll(t, "'", "’")
}

func (s *snap) labels(q string) [2]string { return [2]string{s.label(q, 0), s.label(q, 1)} }

func (s *snap) sl(q string) int { return s.items[q].sl }

// qnum is the number of a Q-id, for an order by id that reads naturally (Q2 before Q10).
func qnum(q string) int {
	n, _ := strconv.Atoi(strings.TrimPrefix(q, "Q"))
	return n
}

// pick takes wrong answers from cands in their order: each needs labels in both languages that differ, after case
// folding, from the right answer and from the wrong ones taken before. It returns at most three.
func pick(right [2]string, cands [][2]string) [][2]string {
	var out [][2]string
	seen := [2]map[string]bool{{caseFold(right[0]): true}, {caseFold(right[1]): true}}
	for _, c := range cands {
		if c[0] == "" || c[1] == "" || seen[0][caseFold(c[0])] || seen[1][caseFold(c[1])] {
			continue
		}
		seen[0][caseFold(c[0])] = true
		seen[1][caseFold(c[1])] = true
		out = append(out, c)
		if len(out) == 3 {
			break
		}
	}
	return out
}

// question puts one question together from its subject, right answer and wrong ones (each per language).
func question(id, kind, fact string, fame int, subject, right [2]string, wrong [][2]string) Question {
	q := Question{ID: id, Kind: kind, fact: fact, fame: fame}
	for l := range 2 {
		q.Text[l][0] = subject[l]
		q.Text[l][1] = right[l]
		for i, w := range wrong {
			q.Text[l][2+i] = w[l]
		}
	}
	return q
}

// finish counts and checks the questions of one fact-based kind and gives them their levels.
func finish(rep *Report, kind string, cands []Question, wrongShort int) []Question {
	if wrongShort > 0 {
		rep.add(kind, dropWrong, wrongShort)
	}
	var qs []Question
	for _, q := range cands {
		if accept(rep, q) {
			qs = append(qs, q)
		}
	}
	levels(qs)
	return qs
}

// abs is |x|.
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// byNear orders ids by the distance of their key to want, then by id number.
func byNear(ids []string, key func(string) int, want int) {
	sort.SliceStable(ids, func(i, j int) bool {
		di, dj := abs(key(ids[i])-want), abs(key(ids[j])-want)
		if di != dj {
			return di < dj
		}
		return qnum(ids[i]) < qnum(ids[j])
	})
}
