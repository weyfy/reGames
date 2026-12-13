package bank

import (
	"sort"
	"strings"
)

// The six continents of the kind, by their GeoNames code; Q538 (insular Oceania) and Q3960 (Australia as a
// continent) count as Oceania, as in stage 1.
var continentQ = map[string]string{"AF": "Q15", "AS": "Q48", "EU": "Q46", "NA": "Q49", "SA": "Q18", "OC": "Q55643"}

var continentCode = map[string]string{"Q15": "AF", "Q48": "AS", "Q46": "EU", "Q49": "NA", "Q18": "SA",
	"Q55643": "OC", "Q538": "OC", "Q3960": "OC"}

// partContinents are the items of a whole or a part of continents: a never-list that names one rules out each
// continent it touches (the Americas both, Eurasia both).
var partContinents = map[string][]string{"Q828": {"NA", "SA"}, "Q5401": {"EU", "AS"}, "Q27611": {"NA"}}

// nearContinents are the other continents of each, the nearest first: the wrong answers of the continent kind.
var nearContinents = map[string][]string{
	"AF": {"EU", "AS", "SA", "OC", "NA"}, "AS": {"EU", "OC", "AF", "NA", "SA"},
	"EU": {"AS", "AF", "NA", "SA", "OC"}, "NA": {"SA", "EU", "AS", "OC", "AF"},
	"SA": {"NA", "AF", "EU", "OC", "AS"}, "OC": {"AS", "SA", "NA", "AF", "EU"},
}

// farFrom reports whether continent other lies in another part of the world than continent code: neither code
// itself nor its nearest continent. A child row's wrong answers come from there (but one of the neighbour kind).
func farFrom(code, other string) bool { return other != code && other != nearContinents[code][0] }

// childPlace is what a place kind gives childRows, each from the id parts of a question of the most known third:
// the key of its right answer (a country), the candidates for its wrong answers from far, those from near (the
// neighbour kind only; nil: all three from far), and a candidate's labels.
type childPlace struct {
	answer func(p []string) string
	far    func(p []string) []string
	near   func(p []string) []string
	label  func(string) [2]string
}

// Counted in the report: the children's rows whose kind takes one wrong answer from near but which have none.
const countNoNear = "questions for children with no wrong answer from near"

// childRows adds the children's rows of a place kind: one per question of the most known third whose fact is not
// surprising (marks.tsv), the same subject and right answer. Each wrong answer is the right answer of another
// children's row of the kind, so that no choice is known as one that is never right; the neighbour kind takes one
// of the three from the subject's own continent, the others from far. A row whose answers run short is dropped,
// and its answer leaves the candidates, until no more rows drop.
func (s *snap) childRows(rep *Report, qs []Question, cp childPlace) []Question {
	var base []Question
	answers := map[string]bool{}
	for _, q := range qs {
		if q.Level == 1 && !s.marked(q.fact, markSurprising) {
			base = append(base, q)
			answers[cp.answer(strings.Split(q.ID, ":"))] = true
		}
	}
	for {
		_, kept := s.childPass(&Report{Count: map[string]map[string]int{}}, base, answers, cp)
		if len(kept) == len(answers) {
			break
		}
		answers = kept
	}
	rows, _ := s.childPass(rep, base, answers, cp)
	return append(qs, rows...)
}

// childPass makes the children's rows of base with the wrong answers from answers, and says whose answers have a row.
// The candidates used least so far go first, ties in an order drawn from the row's id: the use spreads over all.
func (s *snap) childPass(rep *Report, base []Question, answers map[string]bool, cp childPlace) ([]Question, map[string]bool) {
	use, kept := map[string]int{}, map[string]bool{}
	var out []Question
	for _, q := range base {
		p := strings.Split(q.ID, ":")
		if !answers[cp.answer(p)] {
			rep.add(q.Kind, dropWrong, 1)
			continue
		}
		right := [2]string{q.Text[0][1], q.Text[1][1]}
		seen := [2]map[string]bool{{caseFold(right[0]): true}, {caseFold(right[1]): true}}
		var wrong [][2]string
		var took []string
		take := func(cands []string, seed string, n int) {
			var in []string
			for _, o := range cands {
				if answers[o] {
					in = append(in, o)
				}
			}
			sort.Slice(in, func(i, j int) bool { return qnum(in[i]) < qnum(in[j]) })
			newGen(seed).shuffle(len(in), func(i, j int) { in[i], in[j] = in[j], in[i] })
			sort.SliceStable(in, func(i, j int) bool { return use[in[i]] < use[in[j]] })
			for _, o := range in {
				if len(took) == n {
					return
				}
				l := cp.label(o)
				if l[0] == "" || l[1] == "" || seen[0][caseFold(l[0])] || seen[1][caseFold(l[1])] {
					continue
				}
				seen[0][caseFold(l[0])], seen[1][caseFold(l[1])] = true, true
				wrong, took = append(wrong, l), append(took, o)
			}
		}
		if cp.near != nil {
			take(cp.near(p), "child near:"+q.ID, 1)
		}
		near := len(took)
		take(cp.far(p), "child:"+q.ID, 3)
		if len(wrong) < 3 {
			rep.add(q.Kind, dropWrong, 1)
			continue
		}
		c := question(q.ID+":child", q.Kind, q.fact, q.fame, [2]string{q.Text[0][0], q.Text[1][0]}, right, wrong)
		c.Child = true
		if !accept(rep, c) {
			continue
		}
		if cp.near != nil && near == 0 {
			rep.add(q.Kind, countNoNear, 1)
		}
		for _, o := range took {
			use[o]++
		}
		kept[cp.answer(p)] = true
		out = append(out, c)
	}
	return out, kept
}

// country holds what the place kinds need of a member country.
type countries struct {
	cont map[string]string // country -> GeoNames continent code (the group of wrong answers)
	ids  []string          // the kept countries, by id number
}

func (s *snap) countries() countries {
	c := countries{cont: map[string]string{}}
	for _, r := range s.files["countries.tsv"] {
		if s.kept("country:" + r[0]) {
			c.cont[r[0]] = r[1]
			c.ids = append(c.ids, r[0])
		}
	}
	sort.Slice(c.ids, func(i, j int) bool { return qnum(c.ids[i]) < qnum(c.ids[j]) })
	return c
}

// capitalFacts are the kept capital facts: country -> capital, and the facts' ids.
func (s *snap) capitalFacts(rep *Report, kind string) (map[string]string, []string) {
	cs := s.countries()
	cap := map[string]string{}
	var ids []string
	for _, r := range s.files["capitals.tsv"] {
		rep.add(kind, countFacts, 1)
		f := "capital:" + r[0] + ":" + r[1]
		if !s.kept(f) || cs.cont[r[0]] == "" {
			rep.add(kind, dropVerdict, 1)
			continue
		}
		rep.add(kind, countKept, 1)
		cap[r[0]] = r[1]
		ids = append(ids, r[0])
	}
	sort.Slice(ids, func(i, j int) bool { return qnum(ids[i]) < qnum(ids[j]) })
	return cap, ids
}

func (s *snap) capitals(rep *Report) []Question {
	const kind = "capital"
	cs := s.countries()
	cap, ids := s.capitalFacts(rep, kind)
	var out []Question
	short := 0
	for _, c := range ids {
		k := cap[c]
		f := "capital:" + c + ":" + k
		var pool []string
		for _, o := range ids {
			if o != c && cs.cont[o] == cs.cont[c] && cap[o] != k && !s.never(f, cap[o]) {
				pool = append(pool, cap[o])
			}
		}
		byNear(pool, s.sl, s.sl(k))
		var cands [][2]string
		for _, p := range pool {
			cands = append(cands, s.labels(p))
		}
		wrong := pick(s.labels(k), cands)
		if len(wrong) < 3 {
			short++
			continue
		}
		out = append(out, question("capital:"+c+":"+k, kind, f, min(s.sl(c), s.sl(k)), s.labels(c), s.labels(k), wrong))
	}
	return s.childRows(rep, finish(rep, kind, out, short), childPlace{
		answer: func(p []string) string { return p[1] },
		far: func(p []string) []string {
			c, k := p[1], p[2]
			var pool []string
			for _, o := range ids {
				if farFrom(cs.cont[c], cs.cont[o]) && cap[o] != k && !s.never("capital:"+c+":"+k, cap[o]) {
					pool = append(pool, o)
				}
			}
			return pool
		},
		label: func(o string) [2]string { return s.labels(cap[o]) },
	})
}

func (s *snap) capitalsOf(rep *Report) []Question {
	const kind = "capitalof"
	cs := s.countries()
	cap, ids := s.capitalFacts(rep, kind)
	var out []Question
	short := 0
	for _, c := range ids {
		k := cap[c]
		f := "capital:" + c + ":" + k
		var pool []string
		for _, o := range ids {
			if o != c && cs.cont[o] == cs.cont[c] && !s.never(f, o) {
				pool = append(pool, o)
			}
		}
		byNear(pool, s.sl, s.sl(c))
		var cands [][2]string
		for _, p := range pool {
			cands = append(cands, s.labels(p))
		}
		wrong := pick(s.labels(c), cands)
		if len(wrong) < 3 {
			short++
			continue
		}
		out = append(out, question("capitalof:"+c+":"+k, kind, f, min(s.sl(c), s.sl(k)), s.labels(k), s.labels(c), wrong))
	}
	return s.childRows(rep, finish(rep, kind, out, short), childPlace{
		answer: func(p []string) string { return p[1] },
		far: func(p []string) []string {
			c, k := p[1], p[2]
			var pool []string
			for _, o := range ids {
				if farFrom(cs.cont[c], cs.cont[o]) && !s.never("capital:"+c+":"+k, o) {
					pool = append(pool, o)
				}
			}
			return pool
		},
		label: s.labels,
	})
}

// neighbours asks each kept border both ways: the subject a, the right answer b. Wrong answers are countries of a's
// continent that border neither country in either source (the fact's never-list holds both countries' neighbours).
func (s *snap) neighbours(rep *Report) []Question {
	const kind = "neighbour"
	cs := s.countries()
	// a wrong answer has a land border somewhere (a kept border fact): an island state would be no choice at all, and
	// the dropped rows hold the sea borders
	land, next := map[string]bool{}, map[string]bool{}
	for _, r := range s.files["borders.tsv"] {
		if s.kept("border:" + r[0] + ":" + r[1]) {
			land[r[0]], land[r[1]] = true, true
		}
		next[r[0]+":"+r[1]], next[r[1]+":"+r[0]] = true, true
	}
	var out []Question
	short := 0
	for _, r := range s.files["borders.tsv"] {
		rep.add(kind, countFacts, 1)
		f := "border:" + r[0] + ":" + r[1]
		if !s.kept(f) || cs.cont[r[0]] == "" || cs.cont[r[1]] == "" {
			rep.add(kind, dropVerdict, 1)
			continue
		}
		rep.add(kind, countKept, 1)
		for _, ab := range [][2]string{{r[0], r[1]}, {r[1], r[0]}} {
			a, b := ab[0], ab[1]
			var pool []string
			for _, o := range cs.ids {
				if o != a && o != b && land[o] && cs.cont[o] == cs.cont[a] && !s.never(f, o) {
					pool = append(pool, o)
				}
			}
			byNear(pool, s.sl, s.sl(b))
			var cands [][2]string
			for _, p := range pool {
				cands = append(cands, s.labels(p))
			}
			wrong := pick(s.labels(b), cands)
			if len(wrong) < 3 {
				short++
				continue
			}
			out = append(out, question("neighbour:"+a+":"+b, kind, f, min(s.sl(a), s.sl(b)), s.labels(a), s.labels(b), wrong))
		}
	}
	fact := func(a, b string) string { // the smaller id first
		if qnum(a) < qnum(b) {
			return "border:" + a + ":" + b
		}
		return "border:" + b + ":" + a
	}
	return s.childRows(rep, finish(rep, kind, out, short), childPlace{
		answer: func(p []string) string { return p[2] },
		far: func(p []string) []string {
			a, b := p[1], p[2]
			var pool []string
			for _, o := range cs.ids {
				if o != a && o != b && land[o] && farFrom(cs.cont[a], cs.cont[o]) && !s.never(fact(a, b), o) {
					pool = append(pool, o)
				}
			}
			return pool
		},
		// the near one: of a's continent, with land, a neighbour of neither country in borders.tsv (any verdict)
		// nor on the fact's never list (both countries' neighbours in either source)
		near: func(p []string) []string {
			a, b := p[1], p[2]
			var pool []string
			for _, o := range cs.ids {
				if o != a && o != b && land[o] && cs.cont[o] == cs.cont[a] && !next[a+":"+o] && !next[b+":"+o] &&
					!s.never(fact(a, b), o) {
					pool = append(pool, o)
				}
			}
			return pool
		},
		label: s.labels,
	})
}

// continents: the wrong answers are the two continents nearest to the right one and one of the other three, which
// one by the fact's id (a fixed seed).
func (s *snap) continents(rep *Report) []Question {
	const kind = "continent"
	cs := s.countries()
	var out []Question
	short := 0
	for _, r := range s.files["continents.tsv"] {
		rep.add(kind, countFacts, 1)
		f := "continent:" + r[0] + ":" + r[1]
		code := continentCode[r[1]]
		if !s.kept(f) || cs.cont[r[0]] == "" || code == "" {
			rep.add(kind, dropVerdict, 1)
			continue
		}
		rep.add(kind, countKept, 1)
		near := nearContinents[code]
		third := 2 + newGen("continent:"+f).intn(3)
		order := []string{near[0], near[1], near[third]}
		for i, n := range near {
			if i >= 2 && i != third {
				order = append(order, n)
			}
		}
		no := map[string]bool{}
		for q := range s.verdicts[f].never {
			no[continentCode[q]] = true
			for _, c := range partContinents[q] {
				no[c] = true
			}
		}
		var cands [][2]string
		for _, o := range order {
			if !no[o] {
				cands = append(cands, s.labels(continentQ[o]))
			}
		}
		k := continentQ[code]
		wrong := pick(s.labels(k), cands)
		if len(wrong) < 3 {
			short++
			continue
		}
		out = append(out, question("continent:"+r[0]+":"+k, kind, f, min(s.sl(r[0]), s.sl(k)), s.labels(r[0]), s.labels(k), wrong))
	}
	qs := finish(rep, kind, out, short)
	for i := range qs {
		qs[i].Child = !s.marked(qs[i].fact, markSurprising) // the same rows for children, but a surprising fact
	}
	return qs
}
