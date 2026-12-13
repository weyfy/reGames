package plakoto

import (
	"strings"
	"testing"

	"gamespaper/kit"
)

// motherGames plays games of two on one tablet with random steps, seed after seed, and keeps for each kind the
// first game that shows it:
//   - "waits": a pinned mother that has not yet ended the game, the game stopped there;
//   - "mothers": a game that went through a waiting mother and ended in the draw of both mothers pinned;
//   - "away": a game that went through a waiting mother and ended when the pinning side's last man left its first
//     point.
func motherGames(t *testing.T, most int) (map[string]*game, map[string]int) {
	t.Helper()
	found := map[string]*game{}
	count := map[string]int{}
	for seed := uint64(1); seed <= uint64(most) && len(found) < 3; seed++ {
		g := newG(t, `{"mode":"two"}`)
		rnd := kit.Rand(seed, 11)
		waited := false
		for !g.over() {
			person(t, g, rnd)
			if vw(g).Waits != "" && !waited {
				waited = true
				count["waits"]++
				if found["waits"] == nil {
					w := newG(t, `{"mode":"two"}`)
					for _, e := range g.Log {
						if err := w.do(e); err != nil {
							t.Fatal(err)
						}
					}
					found["waits"] = w
				}
			}
		}
		count[g.Reason]++
		count["games"]++
		if waited && (g.Reason == "mothers" || g.Reason == "away") && found[g.Reason] == nil {
			found[g.Reason] = g
		}
	}
	return found, count
}

// TestMotherInPlay: the mother's exception in played games, through the game's own steps.
func TestMotherInPlay(t *testing.T) {
	found, count := motherGames(t, 5000)
	t.Logf("random games: %v", count)
	w := found["waits"]
	if w == nil {
		t.Fatal("no game reached a waiting mother")
	}
	v := vw(w)
	pinned := 0
	if v.Sides[1].MotherPinned {
		pinned = 1
	}
	if v.Over || !v.Sides[pinned].MotherPinned || v.Sides[1-pinned].MotherPinned {
		t.Fatalf("a waiting mother: %+v", v.Sides)
	}
	pinner := names[1-pinned]
	want := names[pinned] + "'s mother is pinned. " + pinner + " wins twice when " + pinner + "'s last man leaves its first point. If " + pinner + "'s mother is pinned too, it is a draw."
	if v.Waits != want {
		t.Errorf("waits: %q", v.Waits)
	}
	// Review AB, N5: the line was one sentence of 23 words. At most 20 words a sentence.
	for _, sn := range strings.SplitAfter(v.Waits, ". ") {
		if n := len(strings.Fields(sn)); n > 20 {
			t.Errorf("waits: a sentence of %d words, at most 20: %q", n, sn)
		}
	}
	// A save that claims the end the old rule gave is refused; the true save loads and still waits.
	for _, s := range []saved{
		{Mode: "two", Level: 2, Log: w.Log, Won: 1 - pinned, Count: 2, Reason: "mother"},
		{Mode: "two", Level: 2, Log: w.Log, Won: 1 - pinned, Count: 2, Reason: "away"},
		{Mode: "two", Level: 2, Log: w.Log, Won: -1, Count: 0, Reason: "mothers"},
	} {
		if _, err := load([]byte(saveOf(t, s))); err == nil {
			t.Errorf("loaded an end the position does not give: %s", s.Reason)
		}
	}
	b, _ := w.Save()
	if g, err := load(b); err != nil || vw(g.(*game)).Waits != want {
		t.Fatalf("the waiting game does not load as it was: %v", err)
	}

	d := found["mothers"]
	if d == nil {
		t.Fatal("no played game ended with both mothers pinned")
	}
	if dv := vw(d); !dv.Over || dv.Won != -1 || dv.Count != 0 || dv.Prompt != "Draw: both mothers are pinned." || dv.Waits != "" {
		t.Errorf("the draw: %+v", dv)
	}
	a := found["away"]
	if a == nil {
		t.Fatal("no played game ended when the pinning side's last man left its first point")
	}
	av := vw(a)
	wn, ln := names[av.Won], names[1-av.Won]
	if !av.Over || av.Count != 2 || av.Prompt != wn+" wins twice: "+ln+"'s mother is still pinned and "+wn+"'s last man has left its first point." {
		t.Errorf("the end by the last man: %+v", av)
	}
	for _, g := range []*game{d, a} {
		b, _ := g.Save()
		h, err := load(b)
		if err != nil || h.(*game).Reason != g.Reason {
			t.Errorf("%s does not load: %v", g.Reason, err)
		}
		if !strings.Contains(string(b), `"reason":"`+g.Reason+`"`) {
			t.Errorf("the save does not hold its reason: %s", b)
		}
	}
}
