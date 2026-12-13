//go:build !race

package main

import (
	"context"
	"encoding/json"
	"maps"
	"math/rand/v2"
	"sort"
	"testing"
	"time"

	"gamespaper/kit"
)

// toEnd plays a game at random with its driver to the end; the tablet makes its own moves. It returns the save at the end and the action that
// ended it.
func toEnd(t *testing.T, def kit.Def, dr driver, opts string, seed uint64) ([]byte, string) {
	t.Helper()
	g, err := def.New(json.RawMessage(opts), kit.Rand(seed, 7))
	if err != nil {
		t.Fatal(err)
	}
	r := rand.New(rand.NewPCG(seed, 99))
	last := ""
	for step := 0; step < dr.max; step++ {
		if th, ok := g.(kit.Thinker); ok {
			if job := th.Think(); job != nil { // the tablet's move, as the helper applies it
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				apply := job(ctx)
				cancel()
				if apply != nil {
					apply()
				}
				continue
			}
		}
		if dr.over(getView(g)) {
			b, err := g.Save()
			if err != nil {
				t.Fatal(err)
			}
			return b, last
		}
		cands := dr.cands(getView(g), r, step)
		sort.Strings(cands)
		r.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
		for _, c := range cands {
			if g.Act(json.RawMessage(c)) == nil {
				last = c
				break
			}
		}
	}
	t.Fatalf("%s: no end after %d steps", def.ID, dr.max)
	return nil, ""
}

// An end counts once (pack T7, review AZ finding 2): a puzzle at its end, Undo, the move that ended it again.
// The end card reports the second end; Records still hold one solve and the best of the first. New, and the
// same kind of puzzle solved again, counts as a new end.
func TestRecordsUndoRedoCountsOnce(t *testing.T) {
	drs := playDrivers()
	defs := map[string]kit.Def{}
	for _, d := range registry() {
		defs[d.ID] = d
	}
	for _, c := range []struct{ game, opts, line string }{
		{"sudoku", `{"level":"easy"}`, "Solved 1"},
		{"bridges", `{"size":"small"}`, "Solved 1"},
		{"mines", `{"size":"small"}`, ""},
		{"pegs", `{"board":"cross"}`, ""},
	} {
		t.Run(c.game, func(t *testing.T) {
			def, dr := defs[c.game], drs[c.game]
			save, last := toEnd(t, def, dr, c.opts, 3)
			dir := t.TempDir()
			if err := newStore(dir).save(c.game, save); err != nil {
				t.Fatal(err)
			}
			k := &typedSink{}
			s := newServer([]kit.Def{def}, dir, k.out)
			s.now = func() time.Time { return evening8 }
			defer s.stop()
			s.handle(inReady, `{}`)
			s.handle(inOpen, `{"game":"`+c.game+`"}`)
			s.wg.Wait()
			endMsg := `{"game":"` + c.game + `","result":"win"}`
			s.handle(inEnd, endMsg)
			first := s.records().rec.Games[c.game]
			if first == nil {
				t.Fatal("the first end was not counted")
			}
			want := *first
			wantBest := maps.Clone(first.Best)
			s.handle(inAct, `{"game":"`+c.game+`","act":{"undo":true}}`)
			if v := getView(s.games[c.game].g); dr.over(v) {
				t.Fatal("undo did not take the end back")
			}
			redo(t, s, c.game, dr, last)
			again, _ := s.games[c.game].g.Save()
			if string(again) == string(save) {
				t.Logf("%s: the redo gave the same save", c.game)
			}
			s.handle(inEnd, endMsg)
			got := s.records().rec.Games[c.game]
			if got.Won != want.Won || got.Lost != want.Lost || !maps.Equal(got.Best, wantBest) {
				t.Fatalf("undo and the same move again changed the records: won %d lost %d best %v, before won %d lost %d best %v",
					got.Won, got.Lost, got.Best, want.Won, want.Lost, wantBest)
			}
			if c.line != "" {
				if v := lastRecords(t, k); v.Lines[c.game] != c.line {
					t.Fatalf("list line %q, want %q", v.Lines[c.game], c.line)
				}
			}
			// A restart between Undo and the end does not count it either.
			s.handle(inAct, `{"game":"`+c.game+`","act":{"undo":true}}`)
			s.stop()
			s2 := newServer([]kit.Def{def}, dir, k.out)
			s2.now = func() time.Time { return evening8 }
			defer s2.stop()
			s2.handle(inReady, `{}`)
			s2.handle(inOpen, `{"game":"`+c.game+`"}`)
			s2.wg.Wait()
			redo(t, s2, c.game, dr, last)
			s2.handle(inEnd, endMsg)
			if got := s2.records().rec.Games[c.game]; got.Won != want.Won || !maps.Equal(got.Best, wantBest) {
				t.Fatalf("after a restart the redo counted: won %d best %v", got.Won, got.Best)
			}
			// New: the next end counts, also when its save is the same as the first end's (the same puzzle again).
			s2.handle(inNew, `{"game":"`+c.game+`","opts":`+c.opts+`}`)
			s2.wg.Wait()
			s2.games[c.game].g, _ = def.Load(save)
			s2.handle(inEnd, endMsg)
			if got := s2.records().rec.Games[c.game]; got.Won != want.Won+1 {
				t.Fatalf("the end after New was not counted: won %d, want %d", got.Won, want.Won+1)
			}
		})
	}
}

// redo sends the action that ended the game again, then plays on with the driver until the game is over again
// (a hint shows its cell first and fills it the second time, and a load forgets the shown cell).
func redo(t *testing.T, s *server, game string, dr driver, last string) {
	t.Helper()
	s.handle(inAct, `{"game":"`+game+`","act":`+last+`}`)
	r := rand.New(rand.NewPCG(5, 5))
	for step := 0; step < dr.max && !dr.over(getView(s.games[game].g)); step++ {
		e := s.games[game]
		cands := dr.cands(getView(e.g), r, step)
		sort.Strings(cands)
		r.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
		for _, c := range cands {
			seq := e.seq
			if s.handle(inAct, `{"game":"`+game+`","act":`+c+`}`); e.seq != seq {
				break
			}
		}
	}
	if !dr.over(getView(s.games[game].g)) {
		t.Fatalf("%s: no end again after undo", game)
	}
}

func lastRecords(t *testing.T, k *typedSink) recView {
	t.Helper()
	body, n := k.last(outRecords)
	if n == 0 {
		t.Fatal("no records message")
	}
	var v recView
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// A records file of the build before pack T7 (no "undone") still loads: its counts stay, and its last end, on
// the board again, counts no second time.
func TestRecordsOldFileKeepsLast(t *testing.T) {
	dir := t.TempDir()
	end := []byte(`{"draw":1,"moves":90,"won":true}`)
	old := `{"v":1,"games":{"patience":{"won":4,"best":{"1":90},"kind":"1","last":"` + endKey(end, "win") + `"}},"days":["2026-12-01"]}`
	if err := writeWhole(dir, recordsFile, json.RawMessage(old)); err != nil {
		t.Fatal(err)
	}
	if err := newStore(dir).save("patience", end); err != nil {
		t.Fatal(err)
	}
	r := newRecRig(t, dir, evening8)
	defer r.s.stop()
	r.s.handle(inOpen, `{"game":"patience"}`)
	r.s.wg.Wait()
	r.s.handle(inEnd, `{"game":"patience","result":"win"}`)
	if g := r.s.records().rec.Games["patience"]; g.Won != 4 || g.Best["1"] != 90 || g.Undone {
		t.Fatalf("the old file's last end counted again, or its counts changed: %+v", g)
	}
	r.s.handle(inAct, `{"game":"patience","act":{"undo":true}}`)
	if g := r.s.records().rec.Games["patience"]; !g.Undone {
		t.Fatal("an Undo from the old file's last end left no mark")
	}
	r.s.handle(inAct, `{"game":"patience","act":{"draw":1,"moves":80,"won":true}}`)
	r.s.handle(inEnd, `{"game":"patience","result":"win"}`)
	if v := r.last(); v.End == nil || v.End.NewBest || v.End.Best != 90 || v.Lines["patience"] != "Best 90 moves" {
		t.Fatalf("a redo after Undo made a new best: %+v %q", v.End, v.Lines["patience"])
	}
}

// endOnce: a game on two tablets counts by its own end, also while a game alone of the same id is marked. It
// counts under its own key: the own game's last end and mark stay, and the same end on two tablets counts once.
func TestEndOnceTogether(t *testing.T) {
	g := &gameRec{}
	k1, f1 := g.endOnce([]byte(`a`), "win", false)
	if !f1 || !g.undoFrom([]byte(`a`)) || g.undoFrom([]byte(`a`)) {
		t.Fatal("the first end or its undo")
	}
	if k, f := g.endOnce([]byte(`b`), "win", false); f || k != k1 {
		t.Fatal("the redo counted")
	}
	if k, f := g.endOnce([]byte(`c`), "win", true); !f || k == k1 {
		t.Fatal("an end on two tablets did not count")
	}
	if g.Last != k1 || !g.Undone {
		t.Fatalf("an end on two tablets took the own game's last end or mark: %+v", g)
	}
	if _, f := g.endOnce([]byte(`c`), "win", true); f {
		t.Fatal("the same end on two tablets counted twice")
	}
	if k, f := g.endOnce([]byte(`b`), "win", false); f || k != k1 {
		t.Fatal("the redo counted after an end on two tablets")
	}
	if g2 := (&gameRec{Last: k1}); g2.undoFrom([]byte(`x`)) {
		t.Fatal("an Undo from another save marked the game")
	}
}

// A loss or a draw is an end like a win (fix round 1, review BD finding 6): Undo from it marks the game, and
// the same move again counts no second time.
func TestRecordsLossUndoSame(t *testing.T) {
	t.Run("loss", func(t *testing.T) {
		r := newRecRig(t, t.TempDir(), evening8)
		defer r.s.stop()
		r.end("patience", `{"draw":1,"moves":50,"won":false}`, `{"game":"patience","result":"loss"}`)
		r.s.handle(inAct, `{"game":"patience","act":{"undo":true}}`)
		if g := r.s.records().rec.Games["patience"]; g.Lost != 1 || !g.Undone {
			t.Fatalf("Undo from a loss left no mark: %+v", g)
		}
		r.s.handle(inAct, `{"game":"patience","act":{"draw":1,"moves":51,"won":false}}`)
		r.s.handle(inEnd, `{"game":"patience","result":"loss"}`)
		if g := r.s.records().rec.Games["patience"]; g.Lost != 1 {
			t.Fatalf("the same loss after Undo counted again: %+v", g)
		}
	})
	t.Run("draw", func(t *testing.T) {
		r := newRecRig(t, t.TempDir(), evening8)
		defer r.s.stop()
		r.end("fourrow", `{"mode":"tablet","level":1,"over":true}`, `{"game":"fourrow","result":"draw","top":5}`)
		r.s.handle(inAct, `{"game":"fourrow","act":{"undo":true}}`)
		r.s.handle(inAct, `{"game":"fourrow","act":{"mode":"tablet","level":1,"over":true,"n":2}}`)
		r.s.handle(inEnd, `{"game":"fourrow","result":"draw","top":5}`)
		if g := r.s.records().rec.Games["fourrow"]; g.Vs["1"] == nil || g.Vs["1"].D != 1 || !g.Undone {
			t.Fatalf("the same draw after Undo counted again, or no mark: %+v", g)
		}
	})
}

// "New best" after Undo and the same move needs the best's value too (review BD, mutant M6): a beaten best
// set by the end counted last, then Undo and a worse end, says no new best although the key is the same.
func TestRecordsRedoWorseNoNewBest(t *testing.T) {
	r := newRecRig(t, t.TempDir(), evening8)
	defer r.s.stop()
	win := `{"game":"patience","result":"win"}`
	r.end("patience", `{"draw":1,"moves":90,"won":true}`, win)
	r.s.handle(inNew, `{"game":"patience","opts":{}}`)
	r.s.wg.Wait()
	r.s.handle(inAct, `{"game":"patience","act":{"draw":1,"moves":85,"won":true}}`)
	r.s.handle(inEnd, win)
	if v := r.last(); v.End == nil || !v.End.NewBest || v.End.Best != 85 {
		t.Fatalf("a beaten best: %+v", v.End)
	}
	r.s.handle(inAct, `{"game":"patience","act":{"undo":true}}`)
	r.s.handle(inAct, `{"game":"patience","act":{"draw":1,"moves":95,"won":true}}`)
	r.s.handle(inEnd, win)
	if v := r.last(); v.End == nil || v.End.NewBest || v.End.Best != 85 {
		t.Fatalf("a worse end after Undo said new best: %+v", v.End)
	}
}
