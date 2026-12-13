package bank

import (
	"slices"
	"strconv"
	"testing"
)

// Fix round 6: the rules of showAsked that only the golden bank held (review BE, Low 1).

// drawnPainterRows are the painter rows as the hash draws them, before showAsked: subjectKind with makerKind's
// pool (the people of people.tsv born within bornNear years of the right painter).
func drawnPainterRows(t *testing.T, s *snap) []Question {
	t.Helper()
	born := bornYears(t, s, "painter")
	var people []string
	for _, r := range s.files["people.tsv"] {
		if r[1] == "painter" {
			people = append(people, r[0])
		}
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
	return s.subjectKind(&Report{Count: map[string]map[string]int{}}, "painter", "paintings.tsv", pool, makerNear)
}

// showAsked adds a painter's showings only up to his target, max(1, k-1) for a painter right in k rows (0 for one
// right in none), and takes a place only from a painter shown more often than his own target: so after it every
// painter shows as a wrong answer in at most the larger of his target and the rows the hash had given him.
func TestBankPainterShowingsWithinTarget(t *testing.T) {
	s := source(t)
	_, who, _ := painterRows(t)
	count := func(rows []Question) (right, wrong map[string]int) {
		right, wrong = map[string]int{}, map[string]int{}
		for _, q := range rows {
			right[who[q.Text[0][1]]]++
			for _, w := range q.Text[0][2:] {
				if who[w] == "" {
					t.Fatalf("%s: %q is no painter of people.tsv", q.ID, w)
				}
				wrong[who[w]]++
			}
		}
		return right, wrong
	}
	drawn := drawnPainterRows(t, s)
	_, before := count(drawn)
	right, after := count(builtRows(t, s, "painter"))
	if len(drawn) == 0 {
		t.Fatal("no painter rows drawn")
	}
	for p, n := range after {
		target := 0
		if right[p] > 0 {
			target = max(1, right[p]-1)
		}
		if n > max(target, before[p]) {
			t.Errorf("%s (%s) shows wrong in %d rows: the hash gave him %d, his target is %d",
				s.label(p, 0), p, n, before[p], target)
		}
	}
}

// Each painter row's German wrong answers are the German labels of its English wrong answers, place by place: a
// painter showAsked puts into a row stands there in both languages.
func TestBankPainterGermanMatchesEnglish(t *testing.T) {
	rows, who, s := painterRows(t)
	for _, q := range rows {
		for k := 1; k <= 4; k++ {
			if want := s.label(who[q.Text[0][k]], 1); q.Text[1][k] != want {
				t.Errorf("%s place %d: English %q, German %q, want %q", q.ID, k, q.Text[0][k], q.Text[1][k], want)
			}
		}
	}
}

// fillers are tiny painters right in no row (target 0), so showAsked may take any of their places.
func fillers(sl map[string]int, from, to int) []string {
	var f []string
	for i := from; i <= to; i++ {
		f = append(f, "Q"+strconv.Itoa(i))
		sl["Q"+strconv.Itoa(i)] = 5
	}
	return f
}

// showsIn names the rows whose wrong answers show label lab in English.
func showsIn(qs []Question, lab string) []string {
	var in []string
	for _, q := range qs {
		if slices.Contains(q.Text[0][2:], lab) {
			in = append(in, q.ID)
		}
	}
	return in
}

// The order of the rows showAsked tries: the rows whose near pool holds the painter before those whose wide pool
// alone does, the near rows in the hash order of the painter, and in a row the last place it may take, down to
// place 2.
func TestShowAskedOrder(t *testing.T) {
	// A (Q1), right in ra, stands in the near pool of rn and in the wide pool alone of rf, which comes first: he
	// goes to rn.
	t.Run("near before wide", func(t *testing.T) {
		sl := map[string]int{"Q1": 50, "Q2": 50, "Q3": 50}
		f := fillers(sl, 10, 18)
		s := tinyPainters(sl)
		qs := []Question{
			tinyRow("ra", "Q1", f[0], f[1], f[2]),
			tinyRow("rf", "Q2", f[3], f[4], f[5]),
			tinyRow("rn", "Q3", f[6], f[7], f[8]),
		}
		near := map[string][]string{"ra": f[0:3], "rf": f[3:6], "rn": append(slices.Clone(f[6:9]), "Q1")}
		wide := func(q Question) []string { return append(slices.Clone(near[q.ID]), "Q1") }
		s.showAsked(qs, func(q Question) []string { return near[q.ID] }, wide)
		if got := showsIn(qs, "PQ1"); !slices.Equal(got, []string{"rn"}) {
			t.Errorf("A shows wrong in %v, want the near row rn only", got)
		}
	})
	// A, right in three rows (target 2), stands in the near pools of n6 to n1, listed in that order; the hash of
	// A orders them n1 n3 n2 n5 n4 n6: he goes to n1 and n3.
	t.Run("hash order of the near rows", func(t *testing.T) {
		sl := map[string]int{"Q1": 50}
		f := fillers(sl, 10, 36)
		s := tinyPainters(sl)
		var qs []Question
		near := map[string][]string{}
		for i := range 3 {
			id := "ra" + strconv.Itoa(i+1)
			qs = append(qs, tinyRow(id, "Q1", f[3*i], f[3*i+1], f[3*i+2]))
			near[id] = f[3*i : 3*i+3]
		}
		for i := 6; i >= 1; i-- {
			id, j := "n"+strconv.Itoa(i), 3*(9-i)
			r := "Q" + strconv.Itoa(100+i)
			s.items[r] = item{sl: 50, label: [3]string{"P" + r, "M" + r}}
			qs = append(qs, tinyRow(id, r, f[j], f[j+1], f[j+2]))
			near[id] = append(slices.Clone(f[j:j+3]), "Q1")
		}
		s.showAsked(qs, func(q Question) []string { return near[q.ID] }, func(q Question) []string { return near[q.ID] })
		got := showsIn(qs, "PQ1")
		slices.Sort(got)
		if !slices.Equal(got, []string{"n1", "n3"}) {
			t.Errorf("A shows wrong in %v, want n1 and n3, the first two of his hash order", got)
		}
	})
	// A, right in ra, stands in the pool of rx alone, whose places 3 and 4 hold painters right once and shown
	// only there (at their target): he takes place 2, the filler's.
	t.Run("place 2", func(t *testing.T) {
		sl := map[string]int{"Q1": 50, "Q3": 50, "Q4": 50, "Q5": 50}
		f := fillers(sl, 10, 19)
		s := tinyPainters(sl)
		qs := []Question{
			tinyRow("ra", "Q1", f[0], f[1], f[2]),
			tinyRow("rx", "Q3", f[3], "Q4", "Q5"),
			tinyRow("r4", "Q4", f[4], f[5], f[6]),
			tinyRow("r5", "Q5", f[7], f[8], f[9]),
		}
		near := map[string][]string{"ra": f[0:3], "rx": {f[3], "Q4", "Q5", "Q1"}, "r4": f[4:7], "r5": f[7:10]}
		s.showAsked(qs, func(q Question) []string { return near[q.ID] }, func(q Question) []string { return near[q.ID] })
		if got := qs[1].Text[0]; got[2] != "PQ1" || got[3] != "PQ4" || got[4] != "PQ5" {
			t.Errorf("row rx %v, want A (PQ1) in place 2 and PQ4, PQ5 kept", got)
		}
	})
}
