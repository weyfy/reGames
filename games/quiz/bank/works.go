package bank

import (
	"sort"
	"strconv"
)

// authors asks who wrote a kept work. Wrong answers are authors of other kept works who share a form of work
// (P7937) with it, and, while at least three remain, a language of work (P407); the nearest in death year first.
// Never an author the work names in any statement, nor one the check source names.
func (s *snap) authors(rep *Report) []Question {
	const kind = "author"
	death := map[string]int{}
	for _, r := range s.files["authors.tsv"] {
		if y, err := strconv.Atoi(r[1]); err == nil {
			death[r[0]] = y
		}
	}
	form, lang := map[string]map[string]bool{}, map[string]map[string]bool{}
	for _, r := range s.files["work-props.tsv"] {
		m := form
		if r[1] == "lang" {
			m = lang
		}
		if m[r[0]] == nil {
			m[r[0]] = map[string]bool{}
		}
		m[r[0]][r[2]] = true
	}
	type work struct{ w, a string }
	var ws []work
	for _, r := range s.files["works.tsv"] {
		rep.add(kind, countFacts, 1)
		if !s.kept("work:" + r[0] + ":" + r[1]) {
			rep.add(kind, dropVerdict, 1)
			continue
		}
		rep.add(kind, countKept, 1)
		ws = append(ws, work{r[0], r[1]})
	}
	// an author's forms and languages are those of their kept works
	aForm, aLang := map[string]map[string]bool{}, map[string]map[string]bool{}
	for _, x := range ws {
		for _, p := range []struct{ from, to map[string]map[string]bool }{{form, aForm}, {lang, aLang}} {
			if p.to[x.a] == nil {
				p.to[x.a] = map[string]bool{}
			}
			for v := range p.from[x.w] {
				p.to[x.a][v] = true
			}
		}
	}
	var all []string
	for a := range aForm {
		all = append(all, a)
	}
	sort.Slice(all, func(i, j int) bool { return qnum(all[i]) < qnum(all[j]) })
	shares := func(x, y map[string]bool) bool {
		for v := range x {
			if y[v] {
				return true
			}
		}
		return false
	}
	var out []Question
	short := 0
	for _, x := range ws {
		f := "work:" + x.w + ":" + x.a
		var same []string
		for _, a := range all {
			if a != x.a && !s.never(f, a) && shares(form[x.w], aForm[a]) && s.label(a, 0) != "" && s.label(a, 1) != "" {
				same = append(same, a)
			}
		}
		var tongue []string
		for _, a := range same {
			if shares(lang[x.w], aLang[a]) {
				tongue = append(tongue, a)
			}
		}
		if len(tongue) >= 3 {
			same = tongue
		}
		byNear(same, func(a string) int { return death[a] }, death[x.a])
		var cands [][2]string
		for _, a := range same {
			cands = append(cands, s.labels(a))
		}
		wrong := pick(s.labels(x.a), cands)
		if len(wrong) < 3 {
			short++
			continue
		}
		out = append(out, question("author:"+x.w+":"+x.a, kind, f, min(s.sl(x.w), s.sl(x.a)), s.labels(x.w), s.labels(x.a), wrong))
	}
	return finish(rep, kind, out, short)
}
