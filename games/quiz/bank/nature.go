package bank

import (
	"hash/fnv"
	"slices"
	"sort"
	"strconv"
)

// The animal groups the animal kind asks for (source/animals.tsv names them), with their labels.
var groups = map[string][2]string{
	"mammal":    {"Mammal", "Säugetier"},
	"bird":      {"Bird", "Vogel"},
	"reptile":   {"Reptile", "Reptil"},
	"amphibian": {"Amphibian", "Amphibie"},
	"fish":      {"Fish", "Fisch"},
	"insect":    {"Insect", "Insekt"},
	"arachnid":  {"Arachnid", "Spinnentier"},
}

// mixed orders the strings by a hash of key and each string: a fixed order that differs from question to question.
func mixed(xs []string, key string) {
	h := func(x string) uint32 {
		f := fnv.New32a()
		f.Write([]byte(key + "\x00" + x))
		return f.Sum32()
	}
	sort.SliceStable(xs, func(i, j int) bool {
		hi, hj := h(xs[i]), h(xs[j])
		if hi != hj {
			return hi < hj
		}
		return xs[i] < xs[j]
	})
}

// deadTimes is how many times as often as it is right a group may show as a wrong answer on a game level;
// deadRight is the fewest rows a group must be right in on a game level to be a wrong answer there.
const deadTimes, deadRight = 10, 5

// gameLevels are the game levels a row is drawn on (quiz's fits): 1 for a children's row, 2 for bank level 1 and 2,
// 3 for bank level 2 and 3.
func gameLevels(q Question) []int {
	var out []int
	if q.Child {
		out = append(out, 1)
	}
	if q.Level == 1 || q.Level == 2 {
		out = append(out, 2)
	}
	if q.Level == 2 || q.Level == 3 {
		out = append(out, 3)
	}
	return out
}

// animals asks the group of a kept animal. Wrong answers are three other groups that are the right answer of some
// kept animal, in an order fixed per question; the group the animal is often put in (animals.tsv's third field)
// comes first. The children's animals are the desk's list (marks.tsv, child): Mammal and Bird are always among
// their four choices, so neither shows only when it is right; the often taken group comes next, then the rest in
// the fixed order. Every animal's bank level comes from animalLevels, the children's too: a children's round
// draws by the mark, not the level. Then no dead choice: on each game level (gameLevels) a group right in fewer
// than deadRight rows is no wrong answer, and a group shows wrong in at most deadTimes times as many rows as it is
// right in, both but as the row's often taken group or a children's Mammal or Bird.
func (s *snap) animals(rep *Report) []Question {
	const kind = "animal"
	type animal struct{ q, group, confused string }
	var as []animal
	used := map[string]bool{}
	for _, r := range s.files["animals.tsv"] {
		rep.add(kind, countFacts, 1)
		if _, ok := groups[r[1]]; !ok || !s.kept("animal:"+r[0]+":"+r[1]) {
			rep.add(kind, dropVerdict, 1)
			continue
		}
		rep.add(kind, countKept, 1)
		as = append(as, animal{r[0], r[1], r[2]})
		used[r[1]] = true
	}
	var all []string
	for g := range used {
		all = append(all, g)
	}
	sort.Strings(all)
	// first is the groups a row always offers: a children's Mammal and Bird, then the often taken group
	first := func(a animal, child bool) []string {
		var fs []string
		if child {
			for _, g := range []string{"mammal", "bird"} {
				if g != a.group {
					fs = append(fs, g)
				}
			}
		}
		if _, ok := groups[a.confused]; ok && a.confused != a.group && !slices.Contains(fs, a.confused) {
			fs = append(fs, a.confused)
		}
		return fs
	}
	// others is the other groups of a row but out, in its hash order
	others := func(id string, a animal, fs []string, out map[string]bool) []string {
		var os []string
		for _, g := range all {
			if g != a.group && !slices.Contains(fs, g) && !out[g] {
				os = append(os, g)
			}
		}
		mixed(os, id)
		return os
	}
	var out []Question
	of := map[string]animal{}
	short := 0
	for _, a := range as {
		id := "animal:" + a.q + ":" + a.group
		child := s.marked(id, markChild)
		fs := first(a, child)
		ws := pickGroups(a.group, append(fs, others(id, a, fs, nil)...))
		if len(ws) < 3 {
			short++
			continue
		}
		q := question(id, kind, id, s.sl(a.q), s.labels(a.q), groups[a.group], groupLabels(ws))
		q.Child = child
		out = append(out, q)
		of[id] = a
	}
	qs := finish(rep, kind, out, short)
	animalLevels(qs)
	// no dead choice, per game level (gameLevels): a group right in fewer than deadRight rows there is no wrong
	// answer on its rows, and a group is drawn while it shows wrong in at most deadTimes times as many rows as it is
	// right in, both but as the row's often taken group or a children's Mammal or Bird (first). The rows with the
	// fewest groups to spare go first, then the bank order; a row that finds too few groups with room takes the
	// rest in its hash order.
	right := map[int]map[string]int{1: {}, 2: {}, 3: {}}
	for _, q := range qs {
		for _, l := range gameLevels(q) {
			right[l][of[q.ID].group]++
		}
	}
	type row struct {
		i             int
		first, others []string
	}
	var rows []row
	for i, q := range qs {
		a := of[q.ID]
		out := map[string]bool{}
		for _, l := range gameLevels(q) {
			for _, g := range all {
				if right[l][g] < deadRight {
					out[g] = true
				}
			}
		}
		fs := first(a, q.Child)
		rows = append(rows, row{i, fs, others(q.ID, a, fs, out)})
	}
	slack := func(r row) int { return len(r.first) + len(r.others) - 3 }
	sort.SliceStable(rows, func(x, y int) bool { return slack(rows[x]) < slack(rows[y]) })
	shown := map[int]map[string]int{1: {}, 2: {}, 3: {}}
	draw := make([][]string, len(qs))
	for _, r := range rows {
		ls := gameLevels(qs[r.i])
		room := func(g string) bool {
			for _, l := range ls {
				if shown[l][g] >= deadTimes*right[l][g] {
					return false
				}
			}
			return true
		}
		d := slices.Clone(r.first)
		for _, g := range r.others {
			if len(d) < 3 && room(g) {
				d = append(d, g)
			}
		}
		for _, g := range r.others {
			if len(d) < 3 && !slices.Contains(d, g) {
				d = append(d, g)
			}
		}
		for _, g := range d[len(r.first):] {
			for _, l := range ls {
				shown[l][g]++
			}
		}
		// the fixed order of the choices: the first groups, then the drawn ones in the row's hash order
		var keep []string
		for _, g := range r.others {
			if slices.Contains(d, g) {
				keep = append(keep, g)
			}
		}
		draw[r.i] = append(slices.Clone(r.first), keep...)
	}
	var kept []Question
	for i, q := range qs {
		if len(draw[i]) < 3 {
			rep.add(kind, dropWrong, 1)
			continue
		}
		ls := groupLabels(draw[i])
		for l := range 2 {
			for k, w := range ls {
				q.Text[l][2+k] = w[l]
			}
		}
		kept = append(kept, q)
	}
	return kept
}

// pickGroups is the first three groups of gs other than right (gs holds each once).
func pickGroups(right string, gs []string) []string {
	var out []string
	for _, g := range gs {
		if g != right && len(out) < 3 {
			out = append(out, g)
		}
	}
	return out
}

// groupLabels is the groups' labels.
func groupLabels(gs []string) [][2]string {
	var out [][2]string
	for _, g := range gs {
		out = append(out, groups[g])
	}
	return out
}

// animalLevels splits the animals of each group (the right answer) by fame, the children's too: the better known
// half on level 2 (the middle one too, for an odd count), the rest on level 3, ties broken by the id. So sitelinks,
// which favour some groups, order the animals only within their group.
func animalLevels(qs []Question) {
	by := map[string][]int{}
	for i, q := range qs {
		by[q.Text[0][1]] = append(by[q.Text[0][1]], i)
	}
	for _, is := range by {
		sort.Slice(is, func(a, b int) bool {
			qa, qb := qs[is[a]], qs[is[b]]
			if qa.fame != qb.fame {
				return qa.fame > qb.fame
			}
			return qa.ID < qb.ID
		})
		for k, i := range is {
			qs[i].Level = 2
			if k >= (len(is)+1)/2 {
				qs[i].Level = 3
			}
		}
	}
}

// place is the label of a place counted from the Sun: "3rd place", "Platz 3".
func place(n int) [2]string {
	suf := "th"
	switch {
	case n%100 >= 11 && n%100 <= 13:
	case n%10 == 1:
		suf = "st"
	case n%10 == 2:
		suf = "nd"
	case n%10 == 3:
		suf = "rd"
	}
	return [2]string{strconv.Itoa(n) + suf + " place", "Platz " + strconv.Itoa(n)}
}

type planet struct {
	q     string
	place int
}

// planetFacts are the kept planets (planets.tsv: planet, place from the Sun), by place.
func (s *snap) planetFacts(rep *Report, kind string) []planet {
	var ps []planet
	for _, r := range s.files["planets.tsv"] {
		rep.add(kind, countFacts, 1)
		n, err := strconv.Atoi(r[1])
		if err != nil || !s.kept("planet:"+r[0]+":"+r[1]) {
			rep.add(kind, dropVerdict, 1)
			continue
		}
		rep.add(kind, countKept, 1)
		ps = append(ps, planet{r[0], n})
	}
	sort.Slice(ps, func(i, j int) bool { return ps[i].place < ps[j].place })
	return ps
}

// planetKind asks the planet of a place (byPlace) or the place of a planet. Wrong answers are the other planets
// or places, nearest in place first (the inner one first on a tie). Every row is also the children's.
func (s *snap) planetKind(rep *Report, kind string, byPlace bool) []Question {
	ps := s.planetFacts(rep, kind)
	var out []Question
	short := 0
	for _, p := range ps {
		others := make([]planet, 0, len(ps))
		for _, o := range ps {
			if o.q != p.q {
				others = append(others, o)
			}
		}
		sort.SliceStable(others, func(i, j int) bool {
			di, dj := abs(others[i].place-p.place), abs(others[j].place-p.place)
			if di != dj {
				return di < dj
			}
			return others[i].place < others[j].place
		})
		subject, right := place(p.place), s.labels(p.q)
		if !byPlace {
			subject, right = right, subject
		}
		var cands [][2]string
		for _, o := range others {
			if byPlace {
				cands = append(cands, s.labels(o.q))
			} else {
				cands = append(cands, place(o.place))
			}
		}
		wrong := pick(right, cands)
		if len(wrong) < 3 {
			short++
			continue
		}
		f := "planet:" + p.q + ":" + strconv.Itoa(p.place)
		out = append(out, question(kind+":"+p.q+":"+strconv.Itoa(p.place), kind, f, s.sl(p.q), subject, right, wrong))
	}
	qs := finish(rep, kind, out, short)
	for i := range qs {
		qs[i].Child = true
	}
	return qs
}

func (s *snap) planets(rep *Report) []Question      { return s.planetKind(rep, "planet", true) }
func (s *snap) planetPlaces(rep *Report) []Question { return s.planetKind(rep, "planetplace", false) }

// subjectKind asks the one item a kept subject belongs to: kind's facts are the rows "subject, answer" of file,
// the fact id kind:subject:answer. Wrong answers come from pool(answer), never an item of the fact's never list:
// with near > 0 only the near ones nearest in fame to the answer that could be a choice (a label in both languages,
// none twice), then in an order fixed per question by the hash of the fact id (mixed).
func (s *snap) subjectKind(rep *Report, kind, file string, pool func(answer string) []string, near int) []Question {
	type fact struct{ q, a string }
	var fs []fact
	for _, r := range s.files[file] {
		rep.add(kind, countFacts, 1)
		if !s.kept(kind + ":" + r[0] + ":" + r[1]) {
			rep.add(kind, dropVerdict, 1)
			continue
		}
		rep.add(kind, countKept, 1)
		fs = append(fs, fact{r[0], r[1]})
	}
	var out []Question
	short := 0
	for _, x := range fs {
		f := kind + ":" + x.q + ":" + x.a
		var same []string
		for _, o := range pool(x.a) {
			if o != x.a && !s.never(f, o) {
				same = append(same, o)
			}
		}
		if near > 0 {
			same = s.nearest(same, x.a, near)
		}
		wrong := s.drawn(f, x.a, same)
		if len(wrong) < 3 {
			short++
			continue
		}
		out = append(out, question(f, kind, f, s.sl(x.q), s.labels(x.q), s.labels(x.a), wrong))
	}
	return finish(rep, kind, out, short)
}

// nearest keeps the n ids nearest in fame (sitelinks, the smaller id on a tie) to answer that pick would take as
// choices: a label in both languages, other than the answer's and than each other's after case folding.
func (s *snap) nearest(ids []string, answer string, n int) []string {
	byNear(ids, s.sl, s.sl(answer))
	right := s.labels(answer)
	seen := [2]map[string]bool{{caseFold(right[0]): true}, {caseFold(right[1]): true}}
	var out []string
	for _, o := range ids {
		if len(out) == n {
			break
		}
		c := s.labels(o)
		if c[0] == "" || c[1] == "" || seen[0][caseFold(c[0])] || seen[1][caseFold(c[1])] {
			continue
		}
		seen[0][caseFold(c[0])], seen[1][caseFold(c[1])] = true, true
		out = append(out, o)
	}
	return out
}

// drawn is three wrong answers of fact f drawn by the hash from ids (mixed): their labels, fewer when ids hold
// fewer that can be a choice.
func (s *snap) drawn(f, answer string, ids []string) [][2]string {
	ids = slices.Clone(ids)
	mixed(ids, f)
	var cands [][2]string
	for _, o := range ids {
		cands = append(cands, s.labels(o))
	}
	return pick(s.labels(answer), cands)
}

// redraw draws each row's wrong answers again by the hash, from pool(row) (the right answer and the fact's never
// list aside): for a pool that depends on the kept rows themselves, their levels or their answers. A row whose pool
// gives fewer than three choices drops (rep: wrong answers short).
func (s *snap) redraw(rep *Report, kind string, qs []Question, pool func(q Question) []string) []Question {
	var out []Question
	for _, q := range qs {
		answer := answerOf(q)
		var ids []string
		for _, o := range pool(q) {
			if o != answer && !s.never(q.fact, o) {
				ids = append(ids, o)
			}
		}
		wrong := s.drawn(q.fact, answer, ids)
		if len(wrong) < 3 {
			rep.add(kind, dropWrong, 1)
			continue
		}
		for l := range 2 {
			for k, w := range wrong {
				q.Text[l][2+k] = w[l]
			}
		}
		out = append(out, q)
	}
	return out
}

// moons asks the planet a kept moon circles. Wrong answers are three drawn by the hash from the planets that a kept
// moon of the same bank level circles: so each of them shows as a wrong answer on that level too, not only where it
// is right, and no planet is offered on a level where it is never right.
func (s *snap) moons(rep *Report) []Question {
	has := map[string]bool{}
	for _, r := range s.files["moons.tsv"] {
		if s.kept("moon:" + r[0] + ":" + r[1]) {
			has[r[1]] = true
		}
	}
	var all []string
	for p := range has {
		all = append(all, p)
	}
	sort.Slice(all, func(i, j int) bool { return qnum(all[i]) < qnum(all[j]) })
	qs := s.subjectKind(rep, "moon", "moons.tsv", func(string) []string { return all }, 0)
	onLevel := map[int][]string{}
	for _, q := range qs {
		p := answerOf(q)
		if !slices.Contains(onLevel[q.Level], p) {
			onLevel[q.Level] = append(onLevel[q.Level], p)
		}
	}
	for _, ps := range onLevel {
		sort.Slice(ps, func(i, j int) bool { return qnum(ps[i]) < qnum(ps[j]) })
	}
	return s.redraw(rep, "moon", qs, func(q Question) []string { return onLevel[q.Level] })
}

// starPool is the least number of constellations of the half of the sky a star's wrong answers come from.
const starPool = 12

// stars asks the constellation of a kept star. Wrong answers are three drawn by the hash from the pool of the same
// half of the sky (constellations.tsv: N or S): every constellation that is the right answer of a kept row of the
// half, filled up to starPool with the best known (sitelinks, then the id). So a constellation that is right is a
// wrong answer too, and no few choices stand together in many rows.
func (s *snap) stars(rep *Report) []Question {
	half := map[string]string{}
	byHalf := map[string][]string{}
	for _, r := range s.files["constellations.tsv"] {
		half[r[0]] = r[1]
		byHalf[r[1]] = append(byHalf[r[1]], r[0])
	}
	for _, cs := range byHalf {
		sort.SliceStable(cs, func(i, j int) bool {
			if s.sl(cs[i]) != s.sl(cs[j]) {
				return s.sl(cs[i]) > s.sl(cs[j])
			}
			return qnum(cs[i]) < qnum(cs[j])
		})
	}
	qs := s.subjectKind(rep, "star", "stars.tsv", func(c string) []string {
		if half[c] == "" {
			return nil
		}
		return byHalf[half[c]]
	}, 0)
	right := map[string]bool{}
	for _, q := range qs {
		right[answerOf(q)] = true
	}
	pool := map[string][]string{}
	for h, cs := range byHalf {
		for _, c := range cs {
			if right[c] {
				pool[h] = append(pool[h], c)
			}
		}
		for _, c := range cs {
			if len(pool[h]) >= starPool {
				break
			}
			if !right[c] {
				pool[h] = append(pool[h], c)
			}
		}
	}
	return s.redraw(rep, "star", qs, func(q Question) []string {
		return pool[half[answerOf(q)]]
	})
}
