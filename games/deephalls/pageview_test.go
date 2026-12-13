package deephalls

import (
	"bytes"
	"encoding/json"
	"os"
	"regexp"
	"testing"
)

// stepper plays like the test player (beginner) but one square per action: a tap on a far square becomes the
// first step of its way, so each action of a recorded walk is one step of the hero or one stand.
func stepper(b *beginner, g *state) string {
	a := b.next(g)
	var m struct {
		Go []int `json:"go"`
	}
	if json.Unmarshal([]byte(a), &m) == nil && len(m.Go) == 2 {
		p := pos{m.Go[0], m.Go[1]}
		if p != g.me() && !near(p, g.me()) {
			if way := g.path(p, g.visible()); len(way) > 0 {
				return goAct(way[0])
			}
		}
	}
	return a
}

// pageViews are the views the page test (testdata/tst_page.qml) draws: a fresh level, a level half walked with
// remembered halls and things, a foe in sight, the scout after the light scroll, the end of a run, and the end of
// a run with one foe slain (a count of 1 meets its noun: "You slew 1 foe").
func pageViews(t *testing.T) [][2]any {
	t.Helper()
	var out [][2]any
	add := func(name string, g *state) { out = append(out, [2]any{name, g.View()}) }
	play := func(g *state, n int, stop func(*state) bool) {
		t.Helper()
		b := &beginner{}
		for k := 0; k < n && g.Over == "" && !stop(g); k++ {
			if err := act(g, stepper(b, g)); err != nil {
				if err := act(g, goAct(g.me())); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	never := func(*state) bool { return false }
	g := fresh(7, 0, "soldier", []Run{})
	add("open", g)
	play(g, 90, never)
	add("play", g)
	play(g, 400, func(g *state) bool { return g.foesInSight(g.visible()) })
	if !g.foesInSight(g.visible()) {
		t.Fatal("no foe came in sight")
	}
	add("fight", g)
	s := fresh(12, 1, "scout", []Run{})
	play(s, 25, never)
	if err := act(s, `{"use":"light"}`); err != nil {
		t.Fatal(err)
	}
	add("lit", s)
	e := fresh(3, 2, "healer", []Run{})
	playOut(t, e, firstTimer)
	add("end", e)
	// One foe slain: the soldier plays as the test player until its first kill, then stands until it falls.
	one := fresh(2, 0, "soldier", []Run{})
	b := &beginner{}
	for k := 0; one.Over == "" && one.Kills == 0 && k < 3*maxTurns; k++ {
		if act(one, b.next(one)) != nil {
			if err := act(one, goAct(one.me())); err != nil {
				t.Fatal(err)
			}
		}
	}
	for k := 0; one.Over == "" && k < 3*maxTurns; k++ {
		if err := act(one, goAct(one.me())); err != nil {
			t.Fatal(err)
		}
	}
	if one.Over != "loss" || one.Kills != 1 {
		t.Fatalf("the run of one kill: over %q, %d kills", one.Over, one.Kills)
	}
	add("endOne", one)
	// The screen's cost (G11 point 4, screencost_test.go): an ordinary step of the recorded walk and its step down a stair.
	walk := recordWalk(t, 7, "soldier", 200)
	for s := 1; s < len(walk); s++ {
		if walk[s].Depth != walk[s-1].Depth {
			out = append(out, [2]any{"stairA", walk[s-1]}, [2]any{"stairB", walk[s]})
			break
		}
	}
	if a, b := walk[99], walk[100]; a.Depth != b.Depth || a.X == b.X && a.Y == b.Y {
		t.Fatal("step 100 of the walk is no ordinary step")
	}
	out = append(out, [2]any{"stepA", walk[99]}, [2]any{"stepB", walk[100]})
	return out
}

// TestPageView keeps testdata/views.js, the views of the page test, equal to what the rules make. After a change of
// the view: GAMES_WRITE_VIEW=1 writes the file again.
//
//	tools/go.sh env GAMES_WRITE_VIEW=1 go test -count=1 -timeout 5m -run TestPageView ./games/deephalls/
func TestPageView(t *testing.T) {
	var buf bytes.Buffer
	buf.WriteString("// The views of games/deephalls/pageview_test.go (TestPageView): do not edit; GAMES_WRITE_VIEW=1 writes them again.\n")
	for _, n := range pageViews(t) {
		raw, err := json.Marshal(n[1])
		if err != nil {
			t.Fatal(err)
		}
		buf.WriteString("var " + n[0].(string) + " = ")
		buf.Write(raw)
		buf.WriteString("\n")
	}
	// A count of one meets its noun in the views (review AT, N5): "1 foes" coming back changes them.
	if !regexp.MustCompile(`\b1 foe\b`).Match(buf.Bytes()) {
		t.Error(`no view says "1 foe"`)
	}
	keep(t, "testdata/views.js", buf.Bytes())
}

// keep compares a test file with what the test made, or writes it with GAMES_WRITE_VIEW=1.
func keep(t *testing.T, path string, b []byte) {
	t.Helper()
	if os.Getenv("GAMES_WRITE_VIEW") == "1" {
		if err := os.WriteFile(path, b, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	old, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(old, b) {
		t.Fatalf("%s is not what the rules make now; GAMES_WRITE_VIEW=1 writes it again", path)
	}
}
