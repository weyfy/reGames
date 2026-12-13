//go:build !race

package main

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"gamespaper/games/seabattle"
	"gamespaper/kit"
	"gamespaper/link"
)

// swapIn puts a save on the board in place of the game there, as a lobby game takes the own game's place
// (keepSolo) and the own game comes back after it (soloBack).
func swapIn(s *server, id, save string) { s.games[id].g = &shown{V: json.RawMessage(save)} }

// An end counts once also around a lobby game of the same kind (fix round 1, review BD finding 1): the own
// game ends and counts, a lobby game of the same kind ends, the own game comes back and its end card opens
// again: the own end does not count again, before or after Undo and the same move. The other way round: the
// lobby game's end counts once when its card opens again after the own game was on the board.
func TestRecordsLobbyEndKeepsOwn(t *testing.T) {
	own, lobby := `{"draw":1,"moves":90,"won":true}`, `{"lobby":1,"won":true}`
	winMsg := `{"game":"patience","result":"win"}`
	togMsg := `{"game":"patience","result":"win","together":true,"me":"Anna","other":"Ben"}`
	counts := func(r *recRig) (int, int) {
		g := r.s.records().rec.Games["patience"]
		n := 0
		for _, ev := range r.s.records().eve.Evenings {
			n += len(ev.Rounds)
		}
		if g == nil {
			return 0, n
		}
		return g.Won, n
	}

	t.Run("own-first", func(t *testing.T) {
		r := newRecRig(t, t.TempDir(), evening8)
		defer r.s.stop()
		r.end("patience", own, winMsg)
		swapIn(r.s, "patience", lobby)
		r.s.handle(inEnd, togMsg)
		if w, n := counts(r); w != 1 || n != 1 {
			t.Fatalf("own end and lobby end: won %d, sheet %d; want 1 and 1", w, n)
		}
		swapIn(r.s, "patience", own)
		r.s.handle(inEnd, winMsg)
		if w, n := counts(r); w != 1 || n != 1 {
			t.Fatalf("the own end counted again after a lobby game: won %d, sheet %d", w, n)
		}
		r.s.handle(inAct, `{"game":"patience","act":{"undo":true}}`)
		r.s.handle(inAct, `{"game":"patience","act":{"draw":1,"moves":91,"won":true}}`)
		r.s.handle(inEnd, winMsg)
		if w, n := counts(r); w != 1 || n != 1 {
			t.Fatalf("Undo and the same move after a lobby game counted again: won %d, sheet %d", w, n)
		}
	})
	t.Run("lobby-first", func(t *testing.T) {
		r := newRecRig(t, t.TempDir(), evening8)
		defer r.s.stop()
		r.s.handle(inOpen, `{"game":"patience"}`)
		r.s.wg.Wait()
		swapIn(r.s, "patience", lobby)
		r.s.handle(inEnd, togMsg)
		swapIn(r.s, "patience", own)
		r.s.handle(inEnd, winMsg)
		if w, n := counts(r); w != 1 || n != 1 {
			t.Fatalf("lobby end and own end: won %d, sheet %d; want 1 and 1", w, n)
		}
		swapIn(r.s, "patience", lobby)
		r.s.handle(inEnd, togMsg)
		if w, n := counts(r); w != 1 || n != 1 {
			t.Fatalf("the lobby end counted again after the own game: won %d, sheet %d", w, n)
		}
	})
	t.Run("lobby-restart", func(t *testing.T) { // the lobby end's key is in the marks file
		dir := t.TempDir()
		r := newRecRig(t, dir, evening8)
		r.end("patience", own, winMsg)
		swapIn(r.s, "patience", lobby)
		r.s.handle(inEnd, togMsg)
		r.s.stop()
		r2 := newRecRig(t, dir, evening8)
		defer r2.s.stop()
		r2.s.handle(inOpen, `{"game":"patience"}`)
		r2.s.wg.Wait()
		swapIn(r2.s, "patience", lobby)
		r2.s.handle(inEnd, togMsg)
		swapIn(r2.s, "patience", own)
		r2.s.handle(inEnd, winMsg)
		if w, n := counts(r2); w != 1 || n != 1 {
			t.Fatalf("after a restart an end counted again: won %d, sheet %d", w, n)
		}
	})
}

// The same path through a real room: sea battle against the tablet at its end counts once; a lobby sea battle
// takes its place and ends; the own game comes back and its end card opens again: the count stays.
func TestRecordsLobbyThenOwnEndAgain(t *testing.T) {
	noPause()
	var sb kit.Def
	for _, d := range registry() {
		if d.ID == "seabattle" {
			sb = d
		}
	}
	end := seaWin(t, sb)
	c := startCounting(t, 3*time.Second)
	a, b := newSlate(t, c.addr, "Anna", ""), newSlate(t, c.addr, "Ben", "")
	if err := newStore(a.dir).save("seabattle", end); err != nil {
		t.Fatal(err)
	}
	vs := func() wld {
		a.s.mu.Lock()
		defer a.s.mu.Unlock()
		g := a.s.records().rec.Games["seabattle"]
		var w wld
		if g != nil {
			for _, c := range g.Vs {
				w.W, w.L, w.D = w.W+c.W, w.L+c.L, w.D+c.D
			}
		}
		return w
	}
	a.s.handle(inReady, `{}`)
	b.s.handle(inReady, `{}`)
	a.s.handle(inOpen, `{"game":"seabattle"}`)
	a.wait("the own game at its end", func(v togView) bool { return v.Phase == "over" && !v.Link.Together })
	a.s.handle(inEnd, `{"game":"seabattle","result":"win"}`)
	first := vs()
	if first.W+first.L+first.D != 1 {
		t.Fatalf("the own end: %+v", first)
	}
	a.s.handle(inLeave, `{"game":"seabattle","back":true}`)

	connectBoth(t, a, b)
	b.s.handle(inOpen, `{"game":"seabattle"}`)
	b.lobby(fmt.Sprintf(`{"do":"ask","to":%d,"game":"seabattle","opts":{"mode":"linked"},"first":"me"}`, a.me().ID))
	v := a.waitHall("the invitation", func(v link.HallView) bool { return len(v.Asks) == 1 })
	a.lobby(fmt.Sprintf(`{"do":"answer","ask":%d,"yes":true}`, v.Asks[0].ID))
	for _, p := range []*slate{a, b} {
		p.wait("the table", func(v togView) bool { return v.Link.Together && v.Link.State == "play" })
	}
	w := playRound(t, []*slate{a, b})
	res := map[bool]string{true: "win", false: "loss"}
	a.s.handle(inEnd, `{"game":"seabattle","result":"`+res[w == 0]+`","together":true,"me":"Anna","other":"Ben"}`)
	b.s.handle(inEnd, `{"game":"seabattle","result":"`+res[w == 1]+`","together":true,"me":"Ben","other":"Anna"}`)
	b.s.handle(inLeave, `{"game":"seabattle","back":true}`)
	a.s.handle(inLeave, `{"game":"seabattle","back":true}`)
	a.s.handle(inOpen, `{"game":"seabattle"}`)
	a.wait("the own game again", func(v togView) bool { return v.Phase == "over" && !v.Link.Together })
	a.s.handle(inEnd, `{"game":"seabattle","result":"win"}`) // the end card reports a shown result on its opening
	if got := vs(); got != first {
		t.Errorf("the own end counted again after a lobby game: %+v, first %+v", got, first)
	}
}

// seaWin: sea battle against the tablet, won at once. The player knows the tablet's fleet from the save and
// shoots each ship from its first cell along its way: a hit shoots again, and the cell after a sunk ship is
// refused, so the tablet never shoots (its shot waits 700 ms).
func seaWin(t *testing.T, def kit.Def) []byte {
	t.Helper()
	g, err := def.New(json.RawMessage(`{"mode":"tablet","level":1}`), kit.Rand(1, 7))
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []string{`{"random":true}`, `{"ready":true}`} {
		if err := g.Act(json.RawMessage(a)); err != nil {
			t.Fatal(a, err)
		}
	}
	b, _ := g.Save()
	var sv struct {
		Fleets [2][]struct{ At, Dir int }
	}
	if err := json.Unmarshal(b, &sv); err != nil {
		t.Fatal(err)
	}
	for _, sh := range sv.Fleets[1] {
		step := map[int]int{0: 1, 1: seabattle.N}[sh.Dir]
		for n := sh.At; n < seabattle.Cells && (sh.Dir == 1 || n/seabattle.N == sh.At/seabattle.N); n += step {
			if g.Act(json.RawMessage(fmt.Sprintf(`{"shot":%d}`, n))) != nil {
				break
			}
		}
	}
	if th, ok := g.(kit.Thinker); ok && th.Think() != nil {
		t.Fatal("the tablet got a shot")
	}
	if !playDrivers()["seabattle"].over(getView(g)) {
		t.Fatal("sea battle did not end")
	}
	b, _ = g.Save()
	return b
}

// A game linked by code and started with New counts its end like a new game (fix round 1, review BD mutant M5):
// the own game's end counted, Undo took it back (the mark), then New on two tablets by code. Such a game is no
// lobby game: its end card sends no together flag, so the mark of the game before must be gone, or its end
// would not count.
func TestRecordsLinkedNewClearsMark(t *testing.T) {
	def := shownDef("patience")
	def.CheckView = func(json.RawMessage) error { return nil }
	r := &recRig{t: t, dir: t.TempDir(), k: &typedSink{}, at: evening8}
	r.s = newServer([]kit.Def{def}, r.dir, r.k.out)
	r.s.now = func() time.Time { return r.at }
	r.s.handle(inReady, `{}`)
	t.Cleanup(r.s.stop)
	winMsg := `{"game":"patience","result":"win"}`
	won := func() int {
		r.s.mu.Lock()
		defer r.s.mu.Unlock()
		return r.s.records().rec.Games["patience"].Won
	}
	r.end("patience", `{"draw":1,"moves":90,"won":true}`, winMsg)
	r.s.handle(inAct, `{"game":"patience","act":{"undo":true}}`)
	r.s.mu.Lock()
	marked := r.s.records().rec.Games["patience"].Undone
	r.s.mu.Unlock()
	if !marked || won() != 1 {
		t.Fatalf("the own end and its Undo: won %d, marked %v", won(), marked)
	}
	c := startCounting(t, 3*time.Second)
	r.s.mu.Lock()
	r.s.room = link.Settings{Address: c.addr}
	r.s.mu.Unlock()
	r.s.handle(inNew, `{"game":"patience","opts":{"link":"host","opts":{}}}`)
	r.s.mu.Lock()
	e := r.s.games["patience"]
	if _, ok := e.g.(*link.Remote); !ok {
		r.s.mu.Unlock()
		t.Fatalf("New by code made no linked game: %T", e.g)
	}
	r.s.stopThinking(e)
	e.g = &shown{V: json.RawMessage(`{"linked":1,"won":true}`)} // the linked game at its end, as its view shows it
	r.s.mu.Unlock()
	r.s.wg.Wait()
	r.s.handle(inEnd, winMsg)
	if w := won(); w != 2 {
		t.Errorf("the end of a game linked by code after an Undo of the own end: won %d, want 2", w)
	}
}
