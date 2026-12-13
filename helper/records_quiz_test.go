package main

import (
	"testing"
)

// The quiz (pack G27): against the tablet the records count the tablet's strength (vs), not the questions' level;
// alone the best is the most right answers of a round, one best for each language and level ("en2"), and a kind
// the rule does not list sets none. The first result of a kind is its best without "New best"; a round alone is
// counted as a round, never as won.
func TestRecordsQuiz(t *testing.T) {
	r := newRecRigOf(t, t.TempDir(), evening8, "quiz")
	defer r.s.stop()
	v := r.end("quiz", `{"mode":"tablet","vs":1,"lang":"en","level":3,"scores":[7,5],"record":"en3","result":"win"}`,
		`{"game":"quiz","result":"win","top":0}`)
	if !v.End.Vs || v.End.Level != 1 || v.End.Stars != 1 || v.End.Next != 0 {
		t.Fatalf("Ben beats the tablet at Gentle on hard questions: %+v", v.End)
	}
	if v := r.end("quiz", `{"mode":"tablet","vs":3,"lang":"de","level":1,"scores":[4,8],"record":"de1","result":"loss"}`,
		`{"game":"quiz","result":"loss","top":0}`); v.End.Level != 3 {
		t.Fatalf("a loss to the tablet at Strong: %+v", v.End)
	}
	for i, c := range []struct {
		view string
		best int
		news bool
	}{
		{`{"mode":"","lang":"en","level":2,"scores":[6,0],"record":"en2"}`, 6, false},
		{`{"mode":"","lang":"en","level":2,"scores":[4,0],"record":"en2"}`, 6, false},
		{`{"mode":"","lang":"en","level":2,"scores":[9,0],"record":"en2"}`, 9, true},
		{`{"mode":"","lang":"de","level":2,"scores":[3,0],"record":"de2"}`, 3, false},
		{`{"mode":"","lang":"fr","level":2,"scores":[10,0],"record":"fr2"}`, 0, false},
	} {
		v := r.end("quiz", c.view, `{"game":"quiz","result":"win","top":0}`)
		if v.End.Best != c.best || v.End.NewBest != c.news || (c.best > 0 && v.End.Unit != "right") {
			t.Errorf("round %d alone: %+v, want best %d (new %v)", i, v.End, c.best, c.news)
		}
	}
	g := r.s.records().rec.Games["quiz"]
	if len(g.Best) != 2 || g.Best["en2"] != 9 || g.Best["de2"] != 3 {
		t.Errorf("the quiz's bests: %v", g.Best)
	}
	if g.Rounds != 5 || g.Won != 0 || g.Lost != 0 {
		t.Errorf("the quiz alone: %d rounds, %d won, %d lost; want 5 rounds", g.Rounds, g.Won, g.Lost)
	}
	if g.Vs["1"] == nil || g.Vs["1"].W != 1 || g.Vs["3"] == nil || g.Vs["3"].L != 1 || len(g.Vs) != 2 {
		t.Errorf("the quiz against the tablet: %v", g.Vs)
	}
	if line := r.last().Lines["quiz"]; line != "Best 3 right" && line != "Best 9 right" {
		t.Errorf("the list card says %q", line)
	}
}
