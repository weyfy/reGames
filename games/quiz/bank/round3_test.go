package bank

import (
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// Fix round 3: the wrong answers of the painters, the stars, the moons and the animals, over the questions stage 2
// makes from the snapshot.

// painterRows: the painter rows with their people as ids (right, then the three wrong) and the people's sitelinks.
func painterRows(t *testing.T) ([]Question, map[string]string, *snap) {
	t.Helper()
	s := source(t)
	who := itemsOf(t, s, "people.tsv", func(r []string) bool { return r[1] == "painter" })
	rows := builtRows(t, s, "painter")
	for _, q := range rows {
		for _, x := range q.Text[0][1:] {
			if who[x] == "" {
				t.Fatalf("%s: %q is no painter of people.tsv", q.ID, x)
			}
		}
	}
	return rows, who, s
}

// painterShowings: per painter (label) the rows where he is right and wrong, and per painter the number of rows
// other than his own whose wide pool holds him (born within 60 years of the row's right painter, not on its never
// list): where showAsked may put him.
func painterShowings(t *testing.T, rows []Question, who map[string]string, s *snap) (right, wrong, holders map[string]int) {
	t.Helper()
	born := bornYears(t, s, "painter")
	right, wrong, holders = map[string]int{}, map[string]int{}, map[string]int{}
	for _, q := range rows {
		right[q.Text[0][1]]++
		for _, w := range q.Text[0][2:] {
			wrong[w]++
		}
	}
	for p := range right {
		for _, q := range rows {
			a := who[q.Text[0][1]]
			if a != who[p] && abs(born[who[p]]-born[a]) <= 60 && !s.never(q.ID, who[p]) {
				holders[p]++
			}
		}
	}
	return right, wrong, holders
}

// Every painter who is the right answer of k rows is a wrong answer of at least k-1 rows and of at least one, as
// far as the wide pools of the other rows hold him: his name does not give the answer away (fix round 4, 1.2). The
// test names each painter no pool holds often enough (today none); for a painter right in two rows or more that
// fails the test (fix round 6): his name would give the answer in each of his rows.
func TestBankAskedPainterIsWrongToo(t *testing.T) {
	rows, who, s := painterRows(t)
	right, wrong, holders := painterShowings(t, rows, who, s)
	for p, n := range right {
		want := max(1, n-1)
		if holders[p] < want {
			if n >= 2 {
				t.Errorf("%s: right in %d rows, but only %d other rows' pools hold him", p, n, holders[p])
			}
			t.Logf("%s: right in %d rows, %d other rows' pools hold him", p, n, holders[p])
			want = holders[p]
		}
		if wrong[p] < want {
			t.Errorf("%s is right in %d painter rows and wrong in %d, want %d or more", p, n, wrong[p], want)
		}
	}
}

// No painter is the right answer in more than 2 of 3 of the rows that show him, except one whom too few pools
// hold (fix round 4, 1.3; today none).
func TestBankRightPainterAtMostTwoOfThree(t *testing.T) {
	rows, who, s := painterRows(t)
	right, wrong, holders := painterShowings(t, rows, who, s)
	for p, n := range right {
		if 3*n > 2*(n+wrong[p]) && holders[p] >= max(1, n-1) {
			t.Errorf("%s is right in %d of the %d painter rows that show him (at most 2 of 3)", p, n, n+wrong[p])
		}
	}
}

// bestKnownMost is the largest share (in 100) of painter rows whose right painter is the best known of the four:
// over all rows, and per game level: Middle draws bank levels 1 and 2, Hard 2 and 3; and bank level 3 alone.
const bestKnownMost = 60

func TestBankRightPainterNotMostlyBestKnown(t *testing.T) {
	rows, who, s := painterRows(t)
	if bestKnownMost != 60 {
		t.Errorf("bestKnownMost %d, the brief says 60", bestKnownMost)
	}
	groups := []struct {
		name   string
		levels []int
	}{{"all rows", []int{1, 2, 3}}, {"Middle (bank levels 1 and 2)", []int{1, 2}},
		{"Hard (bank levels 2 and 3)", []int{2, 3}}, {"bank level 3", []int{3}}}
	for _, g := range groups {
		best, n := 0, 0
		for _, q := range rows {
			if !slices.Contains(g.levels, q.Level) {
				continue
			}
			n++
			top := true
			for _, w := range q.Text[0][2:] {
				if s.sl(who[w]) >= s.sl(who[q.Text[0][1]]) {
					top = false
				}
			}
			if top {
				best++
			}
		}
		if n == 0 || 100*best > bestKnownMost*n {
			t.Errorf("%s: the right painter is the best known of the four in %d of %d rows (at most %d in 100)",
				g.name, best, n, bestKnownMost)
		}
	}
}

// painterSetMost is the most painter rows one set of three wrong painters may show in.
const painterSetMost = 3

func TestBankPainterWrongSetsVary(t *testing.T) {
	rows, _, _ := painterRows(t)
	n := map[string][]string{}
	for _, q := range rows {
		set := slices.Clone(q.Text[0][2:])
		slices.Sort(set)
		k := strings.Join(set, " | ")
		n[k] = append(n[k], q.ID)
	}
	for k, ids := range n {
		if len(ids) > painterSetMost {
			t.Errorf("the wrong painters %s stand in %d rows: %v", k, len(ids), ids)
		}
	}
}

// A painter's wrong answers are among the 12 painters nearest in fame to the right one that may be its wrong
// answers (born within 60 years, not on the never list, a label of their own); but a painter who is right in k rows
// may show wrong outside those 12 in up to max(1, k-1) rows, each born within 60 years of the row's painter and not
// on its never list (showAsked's wide pool). The numbers stand here as the brief gives them, not as makerNear and
// bornNear, so a change of either constant fails this test.
func TestBankPainterWrongsNearInFame(t *testing.T) {
	rows, who, s := painterRows(t)
	born := bornYears(t, s, "painter")
	var people []string
	for _, r := range s.files["people.tsv"] {
		if r[1] == "painter" {
			people = append(people, r[0])
		}
	}
	right := map[string]int{}
	for _, q := range rows {
		right[q.Text[0][1]]++
	}
	outside := map[string]int{}
	for _, q := range rows {
		a := who[q.Text[0][1]]
		var ok []string
		for _, p := range people {
			if p != a && abs(born[p]-born[a]) <= 60 && !s.never(q.ID, p) {
				ok = append(ok, p)
			}
		}
		sort.SliceStable(ok, func(i, j int) bool {
			di, dj := abs(s.sl(ok[i])-s.sl(a)), abs(s.sl(ok[j])-s.sl(a))
			if di != dj {
				return di < dj
			}
			return qnum(ok[i]) < qnum(ok[j])
		})
		near := ok[:min(12, len(ok))]
		for _, w := range q.Text[0][2:] {
			if slices.Contains(near, who[w]) {
				continue
			}
			outside[w]++
			if right[w] == 0 || outside[w] > max(1, right[w]-1) || !slices.Contains(ok, who[w]) {
				t.Errorf("%s: the wrong %q is not among the 12 nearest in fame to %q", q.ID, w, q.Text[0][1])
			}
		}
	}
}

// bornYears is the birth year of each person of kind in people.tsv, read as a signed number (a year before the
// common era is negative).
func bornYears(t *testing.T, s *snap, kind string) map[string]int {
	t.Helper()
	born := map[string]int{}
	for _, r := range s.files["people.tsv"] {
		if r[1] != kind {
			continue
		}
		y, err := strconv.Atoi(r[2])
		if err != nil {
			t.Fatalf("people.tsv: %v: the birth year %q", r, r[2])
		}
		born[r[0]] = y
	}
	return born
}

// A star's wrong answers are constellations of its own half of the sky, from the pool: every constellation that
// is right in a row of the half, filled up to starPool with the best known; so every constellation that is right
// is a wrong answer of some row of its half too.
func TestBankStarWrongsComeFromThePool(t *testing.T) {
	s := source(t)
	half := map[string]string{}
	byHalf := map[string][]string{}
	for _, r := range s.files["constellations.tsv"] {
		half[s.label(r[0], 0)] = r[1]
		byHalf[r[1]] = append(byHalf[r[1]], r[0])
	}
	rows := builtRows(t, s, "star")
	right := map[string]bool{}
	for _, q := range rows {
		right[q.Text[0][1]] = true
	}
	pool := map[string]map[string]bool{}
	for h, cs := range byHalf {
		pool[h] = map[string]bool{}
		sort.SliceStable(cs, func(i, j int) bool {
			if s.sl(cs[i]) != s.sl(cs[j]) {
				return s.sl(cs[i]) > s.sl(cs[j])
			}
			return qnum(cs[i]) < qnum(cs[j])
		})
		for _, c := range cs {
			if right[s.label(c, 0)] {
				pool[h][s.label(c, 0)] = true
			}
		}
		for _, c := range cs {
			if len(pool[h]) < starPool {
				pool[h][s.label(c, 0)] = true
			}
		}
	}
	wrong := map[string]int{}
	for _, q := range rows {
		h := half[q.Text[0][1]]
		for _, w := range q.Text[0][2:] {
			wrong[w]++
			if h == "" || half[w] != h || !pool[h][w] {
				t.Errorf("%s: the wrong %q (%s) is not in the pool of %q's half (%s)", q.ID, w, half[w], q.Text[0][1], h)
			}
		}
	}
	for c := range right {
		if wrong[c] == 0 {
			t.Errorf("the constellation %q is right in a star row and wrong in none", c)
		}
	}
}

// A moon's wrong answers are planets that a moon of a row of the same bank level circles.
func TestBankMoonWrongsOnTheirLevel(t *testing.T) {
	rows := builtRows(t, source(t), "moon")
	on := map[int]map[string]bool{}
	for _, q := range rows {
		if on[q.Level] == nil {
			on[q.Level] = map[string]bool{}
		}
		on[q.Level][q.Text[0][1]] = true
	}
	for _, q := range rows {
		for _, w := range q.Text[0][2:] {
			if !on[q.Level][w] {
				t.Errorf("%s (level %d): the wrong %q is right in no moon row of the level", q.ID, q.Level, w)
			}
		}
	}
}

// The children's animals stand on the bank levels of the halves rule like every other animal (a children's round
// draws them by the mark), so the levels 2 and 3 keep each group the children's list holds.
func TestBankChildAnimalsOnTheHalvesLevels(t *testing.T) {
	n := 0
	for _, q := range builtRows(t, source(t), "animal") {
		if q.Child {
			n++
			if q.Level != 2 && q.Level != 3 {
				t.Errorf("%s: a children's animal on level %d", q.ID, q.Level)
			}
		}
	}
	if n == 0 {
		t.Error("no children's animal")
	}
}

// No dead choice among the groups: on each game level (1 the children's rows, 2 the bank levels 1 and 2, 3 the
// bank levels 2 and 3) a group shows wrong in at most 10 times as many rows as it is right in, and in none where
// it is right in fewer than 5 rows; the row's often taken group and a children's row's Mammal and Bird aside. The
// numbers stand here, not as deadTimes and deadRight, so a change of either constant fails this test.
func TestBankAnimalNoDeadGroup(t *testing.T) {
	s := source(t)
	confused := map[string]string{}
	for _, r := range s.files["animals.tsv"] {
		if g, ok := groups[r[2]]; ok {
			confused["animal:"+r[0]+":"+r[1]] = g[0]
		}
	}
	on := func(q Question, l int) bool {
		return l == 1 && q.Child || l == 2 && (q.Level == 1 || q.Level == 2) || l == 3 && (q.Level == 2 || q.Level == 3)
	}
	rows := builtRows(t, s, "animal")
	for l := 1; l <= 3; l++ {
		right, shown, other := map[string]int{}, map[string]int{}, map[string]int{}
		for _, q := range rows {
			if !on(q, l) {
				continue
			}
			right[q.Text[0][1]]++
			for _, w := range q.Text[0][2:] {
				shown[w]++
				forced := q.Child && (w == groups["mammal"][0] || w == groups["bird"][0])
				if w != confused[q.ID] && !forced {
					other[w]++
				}
			}
		}
		for g, n := range other {
			most := 10 * right[g]
			if right[g] < 5 {
				most = 0
			}
			if n > most {
				t.Errorf("game level %d: %q is right in %d rows and wrong in %d (%d not as the often taken group)", l,
					g, right[g], shown[g], n)
			}
		}
		t.Logf("game level %d: right %v, wrong %v", l, right, shown)
	}
}

// The direct rules that only golden files pinned: the smallest kind and category the draw counts, the levels'
// tie order, the star pool's size.
func TestLevelsTieOrderByFactID(t *testing.T) {
	qs := []Question{{fact: "k:b", fame: 5}, {fact: "k:a", fame: 5}, {fact: "k:c", fame: 5}}
	levels(qs)
	got := map[string]int{}
	for _, q := range qs {
		got[q.fact] = q.Level
	}
	if got["k:a"] != 1 || got["k:b"] != 2 || got["k:c"] != 3 {
		t.Errorf("three facts of the same fame: levels %v, want k:a 1, k:b 2, k:c 3 (by the id)", got)
	}
}

func TestStarPoolIsTwelve(t *testing.T) {
	if starPool != 12 {
		t.Errorf("starPool %d, want 12", starPool)
	}
	// a half of 14 constellations, one right in a kept row: the pool holds it and the 11 best known besides
	s := &snap{files: map[string][][]string{}, items: map[string]item{}, verdicts: map[string]verdict{}}
	for i := 1; i <= 14; i++ {
		c := "Q" + string(rune('0'+i/10)) + string(rune('0'+i%10))
		s.files["constellations.tsv"] = append(s.files["constellations.tsv"], []string{c, "N"})
		s.items[c] = item{sl: 100 - i, label: [3]string{"C" + c, "C" + c}}
	}
	s.files["stars.tsv"] = [][]string{{"Q99", "Q14"}}
	s.items["Q99"] = item{sl: 50, label: [3]string{"Star", "Stern"}}
	s.verdicts["star:Q99:Q14"] = verdict{keep: true}
	rep := &Report{Count: map[string]map[string]int{}}
	qs := s.stars(rep)
	if len(qs) != 1 {
		t.Fatalf("%d star rows, want 1", len(qs))
	}
	for _, w := range qs[0].Text[0][2:] {
		var n int
		for _, c := range w[2:] {
			n = 10*n + int(c-'0')
		}
		if n > 11 {
			t.Errorf("the wrong %q is not among the 11 best known besides the right one", w)
		}
	}
}

// TestShowAskedWideNearestInFameFirst: a painter right in two rows whom no row's pool holds goes, as a wrong answer,
// to the row of the wide pools whose right answer is nearest him in fame, not to the one farthest (the ids of the
// rows run the other way, so neither the id order nor the order of the rows decides it).
func TestShowAskedWideNearestInFameFirst(t *testing.T) {
	s := &snap{files: map[string][][]string{}, items: map[string]item{}, verdicts: map[string]verdict{}}
	sl := map[string]int{"Q1": 1000, "Q2": 900, "Q3": 100, "Q10": 5, "Q11": 5, "Q12": 5, "Q13": 5, "Q14": 5, "Q15": 5}
	for q, n := range sl {
		s.items[q] = item{sl: n, label: [3]string{"P" + q, "M" + q}}
	}
	row := func(id, right string, w ...string) Question {
		q := Question{ID: id, Kind: "painter", fact: "painter:Q90:" + right}
		for l, p := range []string{"P", "M"} {
			q.Text[l] = [5]string{"work", p + right, p + w[0], p + w[1], p + w[2]}
		}
		return q
	}
	qs := []Question{
		row("r1", "Q1", "Q10", "Q11", "Q12"),
		row("r2", "Q1", "Q10", "Q11", "Q12"),
		row("a-far", "Q3", "Q13", "Q14", "Q15"),
		row("b-near", "Q2", "Q13", "Q14", "Q15"),
	}
	fill := []string{"Q10", "Q11", "Q12", "Q13", "Q14", "Q15"}
	s.showAsked(qs, func(Question) []string { return fill },
		func(q Question) []string {
			if answerOf(q) == "Q1" {
				return fill
			}
			return append([]string{"Q1"}, fill...)
		})
	if !slices.Contains(qs[3].Text[0][2:], "PQ1") || !slices.Contains(qs[3].Text[1][2:], "MQ1") {
		t.Errorf("the row nearest in fame %v does not show the painter right in two rows", qs[3].Text)
	}
	if slices.Contains(qs[2].Text[0][2:], "PQ1") {
		t.Errorf("the row farthest in fame %v shows him", qs[2].Text[0])
	}
}
