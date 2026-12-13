//go:build !race

package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"gamespaper/games/seabattle"
	"gamespaper/kit"
	"gamespaper/link"
)

// T7's open path (pack T8, point 4), through a real room: a solo game ends and counts, Undo takes the end back,
// a lobby game of the same kind plays to its end and counts, the solo game comes back, and the same last move
// ends it again. Records hold one end of the solo game and one of the lobby game. Sea battle has no Undo, so the
// solo game here is a shown game under sea battle's id (its view is what the last act set); the lobby game is
// the real sea battle on two tablets. The same move ends the game with the same save, or with a save that also
// counts the Undo (as a game's history does): then only the Undo's mark keeps the end from counting again.
func TestRecordsUndoThenLobbyThenSameMove(t *testing.T) {
	const won = `{"solo":true,"phase":"over","result":"won","shots":21}`
	t.Run("same-save", func(t *testing.T) { undoLobbySameMove(t, won, won) })
	t.Run("save-counts-undo", func(t *testing.T) {
		undoLobbySameMove(t, won, `{"solo":true,"phase":"over","result":"won","shots":21,"undos":1}`)
	})
}

func undoLobbySameMove(t *testing.T, won, again string) {
	noPause()
	sb := seabattle.Def()
	own := sb
	own.New = func(raw json.RawMessage, r *rand.Rand) (kit.Game, error) {
		if strings.Contains(string(raw), `"linked"`) {
			return sb.New(raw, r)
		}
		return &shown{V: json.RawMessage(`{"solo":true,"phase":"play"}`)}, nil
	}
	own.Load = func(data []byte) (kit.Game, error) { // the solo save is any view, also the Undo's {"undo":true}
		if g, err := sb.Load(data); err == nil {
			return g, nil
		}
		return &shown{V: append(json.RawMessage{}, data...)}, nil
	}
	c := startCounting(t, 3*time.Second)
	a := newSlateWith(t, c.addr, "Anna", "", []kit.Def{own})
	b := newSlate(t, c.addr, "Ben", "")
	ends := func() (solo, sheet int) {
		a.s.mu.Lock()
		defer a.s.mu.Unlock()
		if g := a.s.records().rec.Games["seabattle"]; g != nil {
			solo = g.Won + g.Lost
			for _, w := range g.Vs {
				solo += w.W + w.L + w.D
			}
		}
		for _, ev := range a.s.records().eve.Evenings {
			sheet += len(ev.Rounds)
		}
		return solo, sheet
	}
	soloEnd := func() { a.s.handle(inEnd, `{"game":"seabattle","result":"win"}`) }

	a.s.handle(inReady, `{}`)
	b.s.handle(inReady, `{}`)
	a.s.handle(inOpen, `{"game":"seabattle"}`)
	a.wait("the solo game", func(v togView) bool { return v.Phase == "play" && !v.Link.Together })
	a.s.handle(inAct, `{"game":"seabattle","act":`+won+`}`)
	a.wait("the solo end", func(v togView) bool { return v.Phase == "over" && !v.Link.Together })
	soloEnd()
	if s, n := ends(); s != 1 || n != 0 {
		t.Fatalf("the solo end: solo %d, sheet %d; want 1 and 0", s, n)
	}
	a.s.handle(inAct, `{"game":"seabattle","act":{"undo":true}}`)
	a.wait("the Undo", func(v togView) bool { return v.Phase == "" })
	a.s.mu.Lock()
	undone := a.s.records().rec.Games["seabattle"].Undone
	a.s.mu.Unlock()
	if !undone {
		t.Fatal("the Undo did not mark the counted end")
	}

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
	if s, n := ends(); s != 1 || n != 1 {
		t.Fatalf("the lobby end: solo %d, sheet %d; want 1 and 1", s, n)
	}
	_, notes := a.k.last(outNotice)
	b.s.handle(inLeave, `{"game":"seabattle","back":true}`)
	a.s.handle(inLeave, `{"game":"seabattle","back":true}`)
	a.s.handle(inOpen, `{"game":"seabattle"}`)
	a.wait("the solo game again, as Undo left it", func(v togView) bool { return v.Phase == "" && !v.Link.Together })
	if body, n := a.k.last(outNotice); n != notes {
		t.Fatalf("a notice on the way back: %s", body)
	}
	if body, _ := a.k.last(outView); !strings.Contains(body, `"view":{"undo":true}`) {
		t.Fatalf("the solo game came back as %s", body)
	}

	a.s.handle(inAct, `{"game":"seabattle","act":`+again+`}`) // the same last move
	a.wait("the same end", func(v togView) bool { return v.Phase == "over" && !v.Link.Together })
	soloEnd()
	if s, n := ends(); s != 1 || n != 1 {
		t.Errorf("Undo, a lobby game, the same move: solo %d, sheet %d; want 1 and 1", s, n)
	}
}
