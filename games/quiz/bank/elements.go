package bank

import (
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type element struct {
	q, sym string
	num    int
}

// elementFacts are the kept elements, by atomic number.
func (s *snap) elementFacts(rep *Report, kind string) []element {
	var es []element
	for _, r := range s.files["elements.tsv"] {
		rep.add(kind, countFacts, 1)
		n, err := strconv.Atoi(r[1])
		if !s.kept("element:"+r[0]) || err != nil {
			rep.add(kind, dropVerdict, 1)
			continue
		}
		rep.add(kind, countKept, 1)
		es = append(es, element{q: r[0], sym: r[2], num: n})
	}
	sort.Slice(es, func(i, j int) bool { return es[i].num < es[j].num })
	return es
}

// nearest orders the other elements by the distance of their atomic number to e's, the smaller number first.
func nearest(es []element, e element, first func(element) bool) []element {
	var out []element
	for _, o := range es {
		if o.q != e.q {
			out = append(out, o)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		fi, fj := first(out[i]), first(out[j])
		if fi != fj {
			return fi
		}
		di, dj := abs(out[i].num-e.num), abs(out[j].num-e.num)
		if di != dj {
			return di < dj
		}
		return out[i].num < out[j].num
	})
	return out
}

// elementKind makes one element kind: subject and right answer per element, wrong answers from the ordered rest.
// With child, each everyday element (marked "child" in marks.tsv) gets a row for children too, its wrong answers
// from the everyday elements in the same order.
func (s *snap) elementKind(rep *Report, kind string, child bool, subject, answer func(element) [2]string,
	first func(e, o element) bool) []Question {
	es := s.elementFacts(rep, kind)
	one := func(e element, from []element, id string) (Question, bool) {
		f := "element:" + e.q
		var cands [][2]string
		for _, o := range nearest(from, e, func(o element) bool { return first(e, o) }) {
			if !s.never(f, o.q) {
				cands = append(cands, answer(o))
			}
		}
		wrong := pick(answer(e), cands)
		if len(wrong) < 3 {
			return Question{}, false
		}
		return question(id, kind, f, s.sl(e.q), subject(e), answer(e), wrong), true
	}
	var out []Question
	short := 0
	for _, e := range es {
		if q, ok := one(e, es, kind+":"+e.q); ok {
			out = append(out, q)
		} else {
			short++
		}
	}
	qs := finish(rep, kind, out, short)
	if !child {
		return qs
	}
	var everyday []element
	for _, e := range es {
		if s.marked("element:"+e.q, markChild) {
			everyday = append(everyday, e)
		}
	}
	for _, e := range everyday {
		q, ok := one(e, everyday, kind+":"+e.q+":child")
		if !ok {
			rep.add(kind, dropWrong, 1)
			continue
		}
		q.Child = true
		if accept(rep, q) {
			qs = append(qs, q)
		}
	}
	return qs
}

// elementName is an element's name per language with its first letter upper case: the snapshot writes the English
// names small ("sodium"), and a name stands alone on its button.
func (s *snap) elementName(q string) [2]string {
	l := s.labels(q)
	for i, t := range l {
		if r, n := utf8.DecodeRuneInString(t); n > 0 {
			l[i] = string(unicode.ToUpper(r)) + t[n:]
		}
	}
	return l
}

func both(t string) [2]string { return [2]string{t, t} }

// firstLetter is the folded first letter of a text.
func firstLetter(t string) string {
	w := strings.TrimSpace(fold(t))
	if w == "" {
		return ""
	}
	return w[:1]
}

func (s *snap) elNames(rep *Report) []Question {
	return s.elementKind(rep, "elname", true,
		func(e element) [2]string { return both(e.sym) },
		func(e element) [2]string { return s.elementName(e.q) },
		func(e, o element) bool {
			l := firstLetter(e.sym)
			return firstLetter(s.label(o.q, 0)) == l || firstLetter(s.label(o.q, 1)) == l
		})
}

func (s *snap) elNumbers(rep *Report) []Question {
	return s.elementKind(rep, "elnumber", false,
		func(e element) [2]string { return both(strconv.Itoa(e.num)) },
		func(e element) [2]string { return s.elementName(e.q) },
		func(e, o element) bool { return false })
}

func (s *snap) elSymbols(rep *Report) []Question {
	return s.elementKind(rep, "elsymbol", true,
		func(e element) [2]string { return s.elementName(e.q) },
		func(e element) [2]string { return both(e.sym) },
		func(e, o element) bool { return o.sym[:1] == e.sym[:1] })
}
