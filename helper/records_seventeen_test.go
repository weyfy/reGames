package main

import (
	"testing"
	"time"

	"gamespaper/kit"
)

// Seventeen and four (pack G16): each finished round counts once as a round, never as a win or a loss; the
// record is the highest stack. The same end again (a reopen) counts nothing new.
func TestRecordsSeventeenRounds(t *testing.T) {
	r := &recRig{t: t, dir: t.TempDir(), k: &typedSink{}, at: evening8}
	r.s = newServer([]kit.Def{shownDef("seventeen")}, r.dir, r.k.out)
	r.s.now = func() time.Time { return r.at }
	r.s.handle(inReady, `{}`)
	defer r.s.stop()
	v := r.end("seventeen", `{"phase":"stake","chips":110,"high":110,"rounds":1}`, `{"game":"seventeen","result":"win"}`)
	if v.End.Best != 110 || v.End.Unit != "chips" || v.Lines["seventeen"] != "Best 110 chips" {
		t.Fatalf("first round: %+v %q", v.End, v.Lines["seventeen"])
	}
	v = r.end("seventeen", `{"phase":"stake","chips":95,"high":110,"rounds":2}`, `{"game":"seventeen","result":"loss"}`)
	r.s.handle(inEnd, `{"game":"seventeen","result":"loss"}`) // the same round again
	v = r.end("seventeen", `{"phase":"stake","chips":140,"high":140,"rounds":3}`, `{"game":"seventeen","result":"draw"}`)
	if !v.End.NewBest || v.End.Best != 140 {
		t.Fatalf("a higher stack: %+v", v.End)
	}
	g := r.s.records().rec.Games["seventeen"]
	if g == nil || g.Rounds != 3 || g.Won != 0 || g.Lost != 0 || len(g.Vs) != 0 {
		t.Fatalf("record %+v", g)
	}
	for _, rg := range v.Games {
		if rg.ID == "seventeen" && (rg.Round != 3 || rg.Best != "140 chips") {
			t.Fatalf("records page row %+v", rg)
		}
	}
}
