package bank

import (
	"slices"
	"sort"
	"strconv"
	"strings"
)

// bornNear is the most years a wrong answer's birth may be from the right maker's.
const bornNear = 60

// makerNear is how many people nearest in fame to the right maker a row's wrong answers are drawn from.
const makerNear = 12

// makerKind asks who made a kept work: kind's facts are the rows "work, maker" of file, the fact id
// kind:work:maker. Wrong answers: of the people of the same kind (people.tsv: person, kind, birth year) born
// within bornNear years of the right one and never named by the work's item, the makerNear nearest in fame
// (sitelinks) that can be a choice; the hash of the fact id draws three of them (subjectKind). Then a maker who is
// right in k rows shows wrong in at least k-1 rows and at least once, in rows whose pool holds him or else whose
// wider pool (born within bornNear years, not named) does (showAsked). Near in fame, so the right maker is not
// mostly the best known of the four; drawn, so no three stand together in many rows; wrong where he is right, so
// his name does not give the answer.
func (s *snap) makerKind(rep *Report, kind, file string) []Question {
	born := map[string]int{}
	var people []string
	for _, r := range s.files["people.tsv"] {
		y, err := strconv.Atoi(r[2])
		if r[1] != kind || err != nil {
			continue
		}
		born[r[0]] = y
		people = append(people, r[0])
	}
	pool := func(a string) []string {
		y, ok := born[a]
		if !ok {
			return nil
		}
		var near []string
		for _, p := range people {
			if abs(born[p]-y) <= bornNear {
				near = append(near, p)
			}
		}
		return near
	}
	qs := s.subjectKind(rep, kind, file, pool, makerNear)
	wide := func(q Question) []string {
		a := answerOf(q)
		var ids []string
		for _, o := range pool(a) {
			if o != a && !s.never(q.fact, o) {
				ids = append(ids, o)
			}
		}
		return ids
	}
	s.showAsked(qs, func(q Question) []string { return s.nearest(wide(q), answerOf(q), makerNear) }, wide)
	return qs
}

// answerOf is the right answer's id of a row of subjectKind: the fact id's last part.
func answerOf(q Question) string { return q.fact[strings.LastIndex(q.fact, ":")+1:] }

// showAsked makes each item that is the right answer of k rows a wrong answer of at least max(1, k-1) rows (its
// target), where the hash did not: in the order of the ids, an item below its target takes a place in the rows whose
// pool holds it (in its own hash order of the rows), then in the rows whose wide pool holds it (the row whose right
// answer is nearest it in fame first, ties by the row's id), until it reaches its target. A row that shows it
// already, or a choice of the same label in either language, is passed over. In a row it takes the place of the last
// wrong answer that is no right answer or that shows wrong more often than its own target. So a painter is not the
// one choice that shows mostly where it is right. The rows' wrong answers are known by id, row by row (from the
// row's pool, then from what showAsked put there), never by a label across rows.
func (s *snap) showAsked(qs []Question, pool, wide func(q Question) []string) {
	right := map[string]int{}
	for _, q := range qs {
		right[answerOf(q)]++
	}
	target := func(o string) int {
		if right[o] == 0 {
			return 0
		}
		return max(1, right[o]-1)
	}
	ids := make([][5]string, len(qs)) // per row: the ids of its choices (slot 1 the right answer, 2 to 4 wrong)
	shown := map[string]int{}
	for i, q := range qs {
		byLabel := map[string]string{}
		for _, o := range pool(q) {
			byLabel[s.label(o, 0)] = o
		}
		ids[i][1] = answerOf(q)
		for k := 2; k <= 4; k++ {
			ids[i][k] = byLabel[q.Text[0][k]]
			shown[ids[i][k]]++
		}
	}
	var asked []string
	for a := range right {
		asked = append(asked, a)
	}
	sort.Slice(asked, func(i, j int) bool { return qnum(asked[i]) < qnum(asked[j]) })
	for _, a := range asked {
		if shown[a] >= target(a) {
			continue
		}
		var near, far []int
		for i, q := range qs {
			switch {
			case answerOf(q) == a: // his own row; labelTaken below would pass it over too
			case slices.Contains(pool(q), a):
				near = append(near, i)
			case slices.Contains(wide(q), a):
				far = append(far, i)
			}
		}
		key := map[string]int{}
		var nearIDs []string
		for _, i := range near {
			key[qs[i].ID] = i
			nearIDs = append(nearIDs, qs[i].ID)
		}
		mixed(nearIDs, a)
		dist := func(i int) int { return abs(s.sl(answerOf(qs[i])) - s.sl(a)) }
		sort.Slice(far, func(x, y int) bool {
			if dx, dy := dist(far[x]), dist(far[y]); dx != dy {
				return dx < dy
			}
			return qs[far[x]].ID < qs[far[y]].ID
		})
		var order []int
		for _, r := range nearIDs {
			order = append(order, key[r])
		}
		order = append(order, far...)
		lab := s.labels(a)
		for _, i := range order {
			if shown[a] >= target(a) {
				break
			}
			if s.labelTaken(qs[i], lab) { // also a row that shows a: a's labels stand in it
				continue
			}
			for k := 4; k >= 2; k-- {
				if o := ids[i][k]; shown[o] > target(o) {
					shown[o]--
					shown[a]++
					ids[i][k] = a
					for l := range 2 {
						qs[i].Text[l][k] = lab[l]
					}
					break
				}
			}
		}
	}
}

// labelTaken says whether a choice of row q has label lab's text (case-folded) in either language.
func (s *snap) labelTaken(q Question, lab [2]string) bool {
	for l := range 2 {
		for _, c := range q.Text[l][1:] {
			if caseFold(c) == caseFold(lab[l]) {
				return true
			}
		}
	}
	return false
}

// painters asks who painted a kept painting.
func (s *snap) painters(rep *Report) []Question { return s.makerKind(rep, "painter", "paintings.tsv") }
