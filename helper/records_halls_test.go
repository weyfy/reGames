package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"gamespaper/kit"
)

// Deep halls together (pack G26): both people play on one side. A run on one tablet or on two counts as won
// or lost for the game, in the fields a game alone uses; it is never a round a, b or draw on tonight's sheet,
// and a "who won?" tap for it notes nothing. The same end again counts once. The file keeps its shape: it
// decodes strictly into the records of the build before this one and passes its check.
func TestRecordsHallsTogetherWonOrLost(t *testing.T) {
	dir := t.TempDir()
	r := &recRig{t: t, dir: dir, k: &typedSink{}, at: evening8}
	r.s = newServer([]kit.Def{shownDef("hallstogether")}, dir, r.k.out)
	r.s.now = func() time.Time { return r.at }
	r.s.handle(inReady, `{}`)
	r.s.handle(inTonight, `{"do":"pair","a":"Anna","b":"Ben"}`)

	v := r.end("hallstogether", `{"mode":"two","won":true}`, `{"game":"hallstogether","result":"win"}`)
	if v.End == nil || v.End.Result != "win" || v.End.Shared || v.End.Vs || v.End.Next != 0 {
		t.Fatalf("one tablet, won: %+v", v.End)
	}
	r.s.handle(inTonight, `{"do":"round","game":"hallstogether","win":"a"}`) // a hostile tap: nothing
	r.s.handle(inEnd, `{"game":"hallstogether","result":"win"}`)             // the same end again
	v = r.end("hallstogether", `{"mode":"linked","lost":true}`, `{"game":"hallstogether","result":"loss","together":true,"me":"Cleo","other":"Dan"}`)
	if v.End == nil || v.End.Result != "loss" || v.End.Shared {
		t.Fatalf("two tablets, lost: %+v", v.End)
	}
	if v.Lines["hallstogether"] != "Won 1" {
		t.Fatalf("list line %q", v.Lines["hallstogether"])
	}
	for _, ev := range v.Evenings {
		if len(ev.Rounds) != 0 {
			t.Fatalf("a run of two went on tonight's sheet: %+v", ev.Rounds)
		}
	}
	g := r.s.records().rec.Games["hallstogether"]
	if g == nil || g.Won != 1 || g.Lost != 1 || g.Rounds != 0 || len(g.Vs) != 0 {
		t.Fatalf("record %+v", g)
	}
	r.s.stop()

	data, err := os.ReadFile(filepath.Join(dir, recordsFile))
	if err != nil {
		t.Fatal(err)
	}
	var f recFile
	if err := kit.Decode(data, &f); err != nil || f.check() != nil {
		t.Fatalf("the file is not one the build before reads: %v %s", err, data)
	}
	r2 := &recRig{t: t, dir: dir, k: &typedSink{}, at: evening8.Add(time.Hour)}
	r2.s = newServer([]kit.Def{shownDef("hallstogether")}, dir, r2.k.out)
	r2.s.now = func() time.Time { return r2.at }
	r2.s.handle(inReady, `{}`)
	defer r2.s.stop()
	if v := r2.last(); v.Lines["hallstogether"] != "Won 1" {
		t.Fatalf("after a restart: %q", v.Lines["hallstogether"])
	}
}
