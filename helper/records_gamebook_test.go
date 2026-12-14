package main

import (
	"encoding/json"
	"slices"
	"strconv"
	"testing"
	"time"

	"gamespaper/games/gamebook"
	"gamespaper/kit"
)

// The gamebook (pack G28): each ending reached counts once as a round, never as a win or a loss; the record is
// the most endings found. The same ending told again (the page shown again) counts nothing new; another reading
// that finds no new ending is a round with the best unchanged.
func TestRecordsGamebook(t *testing.T) {
	r := newRecRigOf(t, t.TempDir(), evening8, "gamebook")
	defer r.s.stop()
	end := `{"game":"gamebook","result":"draw","top":0,"together":false,"me":"","other":""}`
	v := r.end("gamebook", `{"id":31,"found":1,"of":4,"path":[1,0,2]}`, end)
	if v.End.Best != 1 || v.End.Unit != "endings" || v.End.NewBest {
		t.Fatalf("the first ending: %+v", v.End)
	}
	v = r.end("gamebook", `{"id":44,"found":2,"of":4,"path":[1,0,1,3]}`, end)
	if v.End.Best != 2 || !v.End.NewBest {
		t.Fatalf("a second ending: %+v", v.End)
	}
	r.s.handle(inEnd, end) // the same ending again
	v = r.end("gamebook", `{"id":31,"found":2,"of":4,"path":[0,0,2]}`, end)
	if v.End.Best != 2 || v.End.NewBest {
		t.Fatalf("an ending found before: %+v", v.End)
	}
	g := r.s.records().rec.Games["gamebook"]
	if g == nil || g.Rounds != 3 || g.Won != 0 || g.Lost != 0 || len(g.Vs) != 0 || g.Best[""] != 2 {
		t.Fatalf("record %+v", g)
	}
	if line := v.Lines["gamebook"]; line != "Best 2 endings" {
		t.Errorf("the list card says %q", line)
	}
	for _, rg := range v.Games {
		if rg.ID == "gamebook" && (rg.Round != 3 || rg.Best != "2 endings") {
			t.Errorf("records page row %+v", rg)
		}
	}
}

// gbRig: the helper with the real gamebook, so its save (and the readings counter in it) makes the end's key.
func gbRig(t *testing.T, dir string) *recRig {
	r := &recRig{t: t, dir: dir, k: &typedSink{}, at: evening8}
	r.s = newServer([]kit.Def{gamebook.Def()}, dir, r.k.out)
	r.s.now = func() time.Time { return r.at }
	r.s.handle(inReady, `{}`)
	return r
}

// gbPage: the page the helper sent last.
func (r *recRig) gbPage() (page struct {
	End     *struct{ Kind string } `json:"end"`
	Choices []struct{ I int }      `json:"choices"`
	Found   int                    `json:"found"`
}) {
	r.t.Helper()
	body, n := r.k.last(outView)
	var m struct {
		View json.RawMessage `json:"view"`
	}
	if n == 0 || json.Unmarshal([]byte(body), &m) != nil || json.Unmarshal(m.View, &page) != nil {
		r.t.Fatalf("no page: %q", body)
	}
	return page
}

// gbReadToEnd takes the first choice shown on every page until an ending; the same book read the same way each time.
func (r *recRig) gbReadToEnd() []int {
	r.t.Helper()
	way := []int{}
	for range 500 {
		p := r.gbPage()
		if p.End != nil {
			return way
		}
		if len(p.Choices) == 0 {
			r.t.Fatal("a page with no choice and no ending")
		}
		way = append(way, p.Choices[0].I)
		r.s.handle(inAct, `{"game":"gamebook","act":{"a":"pick","i":`+strconv.Itoa(p.Choices[0].I)+`}}`)
	}
	r.t.Fatal("no ending after 500 pages")
	return nil
}

// The readings counter (BF-5) through the helper and the real book: a second reading of the same way to the same
// ending is a second end, as the reader read it twice; the end card of one reading sent again, after the page
// was closed and opened, or after a restart of the helper, stays one end.
func TestRecordsGamebookReadings(t *testing.T) {
	dir := t.TempDir()
	r := gbRig(t, dir)
	end := `{"game":"gamebook","result":"draw","top":0,"together":false,"me":"","other":""}`
	rounds := func(r *recRig, want int, when string) {
		t.Helper()
		if g := r.s.records().rec.Games["gamebook"]; g == nil || g.Rounds != want || g.Best[""] != 1 {
			t.Fatalf("%s: record %+v, want %d rounds and the best 1 ending", when, g, want)
		}
	}
	r.s.handle(inOpen, `{"game":"gamebook"}`)
	r.s.wg.Wait()
	first := r.gbReadToEnd()
	r.s.handle(inEnd, end)
	rounds(r, 1, "the first reading")
	r.s.handle(inAct, `{"game":"gamebook","act":{"a":"again","from":"start"}}`)
	if again := r.gbReadToEnd(); !slices.Equal(again, first) {
		t.Fatalf("the second reading went %v, the first %v", again, first)
	}
	if p := r.gbPage(); p.Found != 1 {
		t.Fatalf("the same ending again: %d found", p.Found)
	}
	r.s.handle(inEnd, end)
	rounds(r, 2, "the same way read again")
	r.s.handle(inEnd, end)
	rounds(r, 2, "the end card sent again")
	r.s.handle(inLeave, `{"game":"gamebook"}`)
	r.s.handle(inOpen, `{"game":"gamebook"}`)
	r.s.wg.Wait()
	r.s.handle(inEnd, end)
	rounds(r, 2, "the end card after the page closed and opened")
	r.s.stop()

	r2 := gbRig(t, dir)
	defer r2.s.stop()
	r2.s.handle(inOpen, `{"game":"gamebook"}`)
	r2.s.wg.Wait()
	if p := r2.gbPage(); p.End == nil {
		t.Fatal("after the restart the reading is not at its ending")
	}
	r2.s.handle(inEnd, end)
	rounds(r2, 2, "the end card after a restart")
}
