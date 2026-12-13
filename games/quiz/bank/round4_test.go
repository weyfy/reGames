package bank

import (
	"slices"
	"strconv"
	"testing"
)

// Fix round 4: showAsked's rules on tiny snapshots of its own, each with a row the rule decides.

// tinyPainters is a snap of painters (id, sitelinks; all born in 1850) whose labels are "P"+id and "M"+id.
func tinyPainters(sl map[string]int) *snap {
	s := &snap{files: map[string][][]string{}, items: map[string]item{}, verdicts: map[string]verdict{}}
	for q, n := range sl {
		s.items[q] = item{sl: n, label: [3]string{"P" + q, "M" + q}}
	}
	return s
}

// tinyRow is a painter row of fact painter:work:right whose wrong answers are w, labelled as tinyPainters does.
func tinyRow(id, right string, w ...string) Question {
	q := Question{ID: id, Kind: "painter", fact: "painter:Q9" + id + ":" + right}
	for l, p := range []string{"P", "M"} {
		q.Text[l] = [5]string{"work", p + right, p + w[0], p + w[1], p + w[2]}
	}
	return q
}

// A painter on a row's never list is never put there, also from the wide pool (BC B5): X, right once and in no
// near pool, goes to the row of C, not to the row of B nearer him in fame, whose painting's item names him.
func TestShowAskedHonoursTheNeverList(t *testing.T) {
	sl := map[string]int{"Q1": 1000, "Q2": 990, "Q3": 10}
	for i := 10; i <= 22; i++ {
		sl["Q"+strconv.Itoa(i)] = 990
	}
	s := tinyPainters(sl)
	for q := range sl {
		s.files["people.tsv"] = append(s.files["people.tsv"], []string{q, "painter", "1850"})
	}
	for _, r := range [][2]string{{"Q901", "Q1"}, {"Q902", "Q2"}, {"Q903", "Q3"}} {
		s.files["paintings.tsv"] = append(s.files["paintings.tsv"], []string{r[0], r[1]})
		s.items[r[0]] = item{sl: 50, label: [3]string{"Work " + r[0], "Werk " + r[0]}}
		s.verdicts["painter:"+r[0]+":"+r[1]] = verdict{keep: true}
	}
	s.verdicts["painter:Q902:Q2"] = verdict{keep: true, never: map[string]bool{"Q1": true}}
	qs := s.makerKind(&Report{Count: map[string]map[string]int{}}, "painter", "paintings.tsv")
	rows := map[string]*Question{}
	for i := range qs {
		rows[answerOf(qs[i])] = &qs[i]
	}
	if len(rows) != 3 {
		t.Fatalf("%d painter rows, want 3", len(qs))
	}
	if slices.Contains(rows["Q2"].Text[0][2:], "PQ1") {
		t.Errorf("the row whose never list holds Q1 shows him: %v", rows["Q2"].Text[0])
	}
	if !slices.Contains(rows["Q3"].Text[0][2:], "PQ1") {
		t.Errorf("Q1, right once, shows in no row: %v", rows["Q3"].Text[0])
	}
}

// An item whose only showing as a wrong answer is a slot keeps it (BC B1): N takes the place of the filler in
// slot 3, not that of A in slot 4, which no other row shows.
func TestShowAskedKeepsAnOnlyShowing(t *testing.T) {
	s := tinyPainters(map[string]int{"Q1": 50, "Q2": 50, "Q3": 50, "Q10": 50, "Q11": 50, "Q12": 50, "Q13": 50,
		"Q14": 50, "Q15": 50, "Q16": 50, "Q17": 50})
	qs := []Question{
		tinyRow("ra", "Q1", "Q10", "Q11", "Q12"), // A = Q1 is right here
		tinyRow("rn", "Q2", "Q13", "Q14", "Q15"), // N = Q2 is right here
		tinyRow("rb", "Q3", "Q16", "Q17", "Q1"),  // A's only showing: slot 4
	}
	pools := map[string][]string{"ra": {"Q10", "Q11", "Q12"}, "rn": {"Q13", "Q14", "Q15"},
		"rb": {"Q16", "Q17", "Q1", "Q2"}}
	s.showAsked(qs, func(q Question) []string { return pools[q.ID] }, func(q Question) []string { return pools[q.ID] })
	if got := qs[2].Text[0]; got[4] != "PQ1" || got[3] != "PQ2" {
		t.Errorf("row rb %v, want N (PQ2) in slot 3 and A (PQ1) still in slot 4", got)
	}
}

// showAsked counts the showings by the item's id, row by row, not by its English label (BC N6): Z, a painter of
// the same English label as Y, shows in row rz; Y, right in row ry, shows nowhere and goes to row r3.
func TestShowAskedCountsByID(t *testing.T) {
	s := tinyPainters(map[string]int{"Q1": 50, "Q2": 50, "Q3": 50, "Q4": 50, "Q10": 50, "Q11": 50, "Q12": 50,
		"Q13": 50, "Q14": 50, "Q15": 50, "Q16": 50})
	s.items["Q1"] = item{sl: 50, label: [3]string{"Same Name", "MY"}} // Y
	s.items["Q2"] = item{sl: 50, label: [3]string{"Same Name", "MZ"}} // Z
	qs := []Question{
		tinyRow("rz", "Q3", "Q10", "Q11", "Q2"),
		tinyRow("r3", "Q4", "Q12", "Q13", "Q14"),
		tinyRow("ry", "Q1", "Q15", "Q16", "Q10"),
	}
	for l, lab := range s.labels("Q2") {
		qs[0].Text[l][4] = lab
	}
	qs[2].Text[0][1], qs[2].Text[1][1] = "Same Name", "MY"
	pools := map[string][]string{"rz": {"Q10", "Q11", "Q2"}, "r3": {"Q12", "Q13", "Q14", "Q1"},
		"ry": {"Q15", "Q16", "Q10"}}
	s.showAsked(qs, func(q Question) []string { return pools[q.ID] }, func(q Question) []string { return pools[q.ID] })
	if !slices.Contains(qs[1].Text[1][2:], "MY") {
		t.Errorf("Y, right in ry, shows wrong in no row: r3 is %v", qs[1].Text[1])
	}
}

// A painter right in k rows shows wrong in at least k-1 rows and at least once (fix round 4, 1.2), here from the
// wide pool: Q1, right in three rows, shows in two of the other three; Q3, Q4 and Q5, each right once and in no
// near pool, in one; Q2, in the wide pool but right in no row, in none.
func TestShowAskedKMinusOne(t *testing.T) {
	sl := map[string]int{"Q1": 1000, "Q2": 900, "Q3": 100, "Q4": 100, "Q5": 100}
	for i := 10; i <= 24; i++ {
		sl["Q"+strconv.Itoa(i)] = 5
	}
	s := tinyPainters(sl)
	qs := []Question{
		tinyRow("r1", "Q1", "Q10", "Q11", "Q12"),
		tinyRow("r2", "Q1", "Q13", "Q14", "Q15"),
		tinyRow("r3", "Q1", "Q16", "Q17", "Q18"),
		tinyRow("r4", "Q3", "Q19", "Q20", "Q21"),
		tinyRow("r5", "Q4", "Q22", "Q23", "Q24"),
		tinyRow("r6", "Q5", "Q10", "Q13", "Q16"),
	}
	fill := []string{"Q10", "Q11", "Q12", "Q13", "Q14", "Q15", "Q16", "Q17", "Q18", "Q19", "Q20", "Q21", "Q22",
		"Q23", "Q24"}
	wide := func(q Question) []string { return append([]string{"Q1", "Q2", "Q3", "Q4", "Q5"}, fill...) }
	s.showAsked(qs, func(Question) []string { return fill }, wide)
	n := map[string]int{}
	for _, q := range qs {
		for _, w := range q.Text[0][2:] {
			n[w]++
		}
	}
	if n["PQ1"] < 2 {
		t.Errorf("Q1, right in 3 rows, shows wrong in %d, want 2", n["PQ1"])
	}
	if n["PQ2"] != 0 {
		t.Errorf("Q2 is right in no row but shows wrong in %d", n["PQ2"])
	}
	for _, p := range []string{"PQ3", "PQ4", "PQ5"} {
		if n[p] < 1 {
			t.Errorf("%s, right once, shows wrong in no row", p)
		}
	}
}

// A painter is not put in a row where a choice already has his label, case-folded, in either language: A, right
// in ra, is in the near pool of r2, whose right answer B has A's German label in small letters, so A goes to r4,
// whose wide pool alone holds him.
func TestShowAskedPassesOverASameLabel(t *testing.T) {
	s := tinyPainters(map[string]int{"Q1": 50, "Q2": 50, "Q3": 50, "Q10": 50, "Q11": 50, "Q12": 50, "Q13": 50,
		"Q14": 50, "Q15": 50, "Q16": 50, "Q17": 50, "Q18": 50})
	s.items["Q2"] = item{sl: 50, label: [3]string{"PB", "mq1"}} // B
	qs := []Question{
		tinyRow("ra", "Q1", "Q10", "Q11", "Q12"),
		tinyRow("r2", "Q2", "Q13", "Q14", "Q15"),
		tinyRow("r4", "Q3", "Q16", "Q17", "Q18"),
	}
	qs[1].Text[0][1], qs[1].Text[1][1] = "PB", "mq1"
	pools := map[string][]string{"ra": {"Q10", "Q11", "Q12"}, "r2": {"Q13", "Q14", "Q15", "Q1"},
		"r4": {"Q16", "Q17", "Q18"}}
	wide := func(q Question) []string { return append(pools[q.ID], "Q1") }
	s.showAsked(qs, func(q Question) []string { return pools[q.ID] }, wide)
	if slices.Contains(qs[1].Text[1][2:], "MQ1") {
		t.Errorf("row r2 shows A beside B of the same German label: %v", qs[1].Text[1])
	}
	if !slices.Contains(qs[2].Text[1][2:], "MQ1") {
		t.Errorf("A shows wrong in no row: r4 is %v", qs[2].Text[1])
	}
}

// bornYears reads a year before the common era as a negative number (BC N6).
func TestBornYearsSigned(t *testing.T) {
	s := &snap{files: map[string][][]string{"people.tsv": {{"Q1", "painter", "-500"}, {"Q2", "painter", "1850"},
		{"Q3", "author", "1700"}}}}
	got := bornYears(t, s, "painter")
	if len(got) != 2 || got["Q1"] != -500 || got["Q2"] != 1850 {
		t.Errorf("bornYears %v, want Q1 -500 and Q2 1850", got)
	}
}
