package sprouts

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

// rulesGame: the game of the rules page, two people, two dots, played to its end (four lines: player 2 wins).
func rulesGame(t *testing.T) *state {
	t.Helper()
	r := rand.New(rand.NewPCG(9, 9))
	g := newState(t, `{"mode":"two","dots":2}`)
	for _, via := range [][]pt{{{330, 500}, {670, 500}}, {{330, 500}, {330, 300}, {670, 300}, {670, 500}},
		{{330, 500}, {330, 700}, {670, 700}, {670, 500}}} {
		if note := draw(t, g, shaky(r, via...)); note != "" {
			t.Fatal(note)
		}
		done(t, g)
	}
	if note := draw(t, g, shaky(r, g.p.dots[2], g.p.dots[3])); note != "" {
		t.Fatal(note)
	}
	done(t, g)
	if !g.over() || g.st != Done {
		t.Fatal("the game of the rules page does not end")
	}
	return g
}

// TestThinkNeverEmpty (review AN, N5): where the status found room but the tablet's play still finds no line,
// its turn is an answer all the same: the last tries get their full time from then, and when they find nothing
// either, the turn is the honest draw, saved, and loaded again. A think that gives nothing would make the
// helper ask for the same turn again and again (helper/main.go). A real drawing can not bring the case (the
// status and play agree), so the test plants a status of room for a drawing that has none.
func TestThinkNeverEmpty(t *testing.T) {
	g := rulesGame(t)
	g.Mode, g.Human = "tablet", 2 // four lines: the tablet (side 0) would draw next
	b, _ := g.Save()
	key := g.p.memoKey()
	plant := func() {
		statuses.Lock()
		statuses.m[key] = known{Open, Normal}
		statuses.Unlock()
	}
	defer func() {
		statuses.Lock()
		delete(statuses.m, key)
		statuses.Unlock()
	}()
	plant()
	h, err := load(b)
	if err != nil {
		t.Fatal(err)
	}
	s := h.(*state)
	if s.over() || s.humanToMove() || s.st != Open {
		t.Fatalf("the planted status: over %v, the person to move %v, status %d", s.over(), s.humanToMove(), s.st)
	}
	f := s.Think()
	if f == nil {
		t.Fatal("the tablet does not think")
	}
	saved := Pause
	Pause = 0
	defer func() { Pause = saved }()
	apply := f(context.Background())
	if apply == nil {
		t.Fatal("the think gave nothing: the helper would ask for the same turn again and again")
	}
	apply()
	if v := viewOf(s); !s.Stuck || !v.Over || !v.Draw || v.Status != "The tablet finds no line for its turn: a draw." {
		t.Fatalf("after a turn without a line: stuck %v, %+v", s.Stuck, v)
	}
	if s.Think() != nil {
		t.Fatal("the tablet thinks after the draw")
	}
	// The honest draw is saved and loads again; the save holds nothing new.
	sb, _ := s.Save()
	plant()
	h, err = load(sb)
	if err != nil {
		t.Fatalf("the honest draw does not load: %v", err)
	}
	if again, _ := h.(*state).Save(); string(again) != string(sb) || !h.(*state).over() {
		t.Fatal("the honest draw does not load as it was saved")
	}

	// The last tries get their full time from the moment play gave up, even when play used up the think time
	// (begin long past). The drawings: no room, play finds no line, the last tries do. Seeds 25, 261 and 272: the
	// last tries find their line there in 130 to 145 ms alone (2026-12-12). Those tries have a fixed time from the
	// game (thinkTime less rescueSlack, 1.7 s) and no step budget, so the test takes the quickest seeds; the
	// deadline of the first rescue is a guard.
	tried, found := 0, 0
	for _, seed := range []uint64{25, 261, 272} {
		g := noRoomOf(t, seed, 3+int(seed%3))
		if g == nil || g.over() {
			continue
		}
		if _, ok := rescue(context.Background(), g.p, 1, rand.New(rand.NewPCG(seed, 3)), time.Now().Add(time.Minute)); !ok {
			continue
		}
		if _, ok := play(context.Background(), g.p, Floor, 1, rand.New(rand.NewPCG(seed, 4))); ok {
			continue
		}
		tried++
		l, ok := move(context.Background(), g.p, Tight, Floor, 1, rand.New(rand.NewPCG(seed, 4)), time.Now().Add(-time.Hour))
		if ok {
			found++
			if _, _, why := g.p.lift(penOf(l), Floor); why != "" {
				t.Errorf("seed %d: no hand draws the line of the last tries: %s", seed, why)
			}
		}
	}
	t.Logf("%d drawings where play finds no line, %d found by the last tries after play's whole time", tried, found)
	if tried == 0 || found == 0 {
		t.Fatalf("the last tries found no line after play's whole time (%d drawings)", tried)
	}
}

// TestNotesForTheReader (review AN, N1 and N3): on two tablets every refusal speaks to the seat that gets it.
// While a call waits, only the other seat acts: it reads to answer, not to wait. Asked to show the line, it
// reads to draw it or agree. After "A line fits" the caller's second call is refused with the bar's sentence,
// which names both ways in at most 12 words.
func TestNotesForTheReader(t *testing.T) {
	g := roomless(t)
	b, _ := g.Save()
	m := matchAt(t, b, g.Dots)
	a := m.Mover()
	refused := func(seat int, x, want string) {
		t.Helper()
		before, _ := m.G.(kit.Game).Save()
		err := m.G.ActFor(seat, json.RawMessage(x))
		if err == nil || err.Error() != want {
			t.Fatalf("seat %d %s: %v, want %q", seat, x, err, want)
		}
		if after, _ := m.G.(kit.Game).Save(); string(after) != string(before) {
			t.Fatalf("seat %d %s: refused, but the match changed", seat, x)
		}
	}
	taken := func(seat int, x string) {
		t.Helper()
		if err := m.G.ActFor(seat, json.RawMessage(x)); err != nil {
			t.Fatalf("seat %d %s: %v", seat, x, err)
		}
		m.Check()
	}
	taken(a, `{"draw":true}`)
	refused(1-a, `{"draw":true}`, "agree, or say a line fits")
	refused(1-a, `{"pen":[500,500]}`, "agree, or say a line fits")
	taken(1-a, `{"fits":true}`)
	refused(a, `{"draw":true}`, nOneCall)
	if w := strings.Fields(nOneCall); len(w) > 12 || !strings.Contains(nOneCall, "draw a line") || !strings.Contains(nOneCall, "Show me a line") {
		t.Fatalf("the sentence after A line fits: %q (%d words)", nOneCall, len(w))
	}
	taken(a, `{"show":true}`)
	refused(1-a, `{"draw":true}`, "draw the line, or agree to a draw")
	refused(1-a, `{"show":true}`, "draw the line, or agree to a draw")
	m.Reload()
}
