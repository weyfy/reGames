package hallstogether

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

// pageViews are the views the page test (testdata/tst_page.qml) draws, each as the rules make it: one tablet
// (open, play); two tablets while the second tablet picks (seat 0 waits, seat 1 picks); play on two tablets
// for each seat (seat 0's turn and seat 1 waiting); a foe in sight; a fallen partner (seen from each seat); following (the follower's
// tablet and the leader's); the end of a won and of a lost run; a step of the partner (before and after, for
// the cost of the screen).
func pageViews(t *testing.T) [][2]any {
	t.Helper()
	var out [][2]any
	add := func(name string, g *state, seat int) { out = append(out, [2]any{name, g.ViewFor(seat)}) }
	play := func(g *state, b *pairBot, n int, stop func(*state) bool) {
		t.Helper()
		for k := 0; k < n && g.Over == "" && !stop(g); k++ {
			s, a := b.next(g)
			if act(g, s, a) != nil {
				mustAct(t, g, s, goAct(g.Heroes[s].at()))
			}
		}
	}
	never := func(*state) bool { return false }

	two := fresh("two", 7, 0, []string{"soldier", "scout"}, []Run{})
	add("twoOpen", two, two.Seat)
	play(two, &pairBot{careful: true}, 120, never)
	add("twoPlay", two, two.Seat)

	g := fresh("linked", 7, 0, []string{"healer"}, []Run{})
	add("pickWait", g, 0)
	add("pick", g, 1)
	mustAct(t, g, 1, `{"hero":"scout"}`)
	b := &pairBot{careful: true}
	play(g, b, 90, func(g *state) bool { return g.Seat == 0 })
	play(g, b, 90, never)
	play(g, b, 4, func(g *state) bool { return g.Seat == 0 })
	if g.Seat != 0 || g.Over != "" {
		t.Fatal("no turn of seat 0 after 90 actions")
	}
	add("mine", g, 0)
	add("waiting", g, 1)
	// A step of the partner: seat 1's tablet watches seat 0 walk one square.
	stepA := g.ViewFor(1)
	mustAct(t, g, 0, goAct(firstStep(t, g, 0)))
	out = append(out, [2]any{"stepA", stepA}, [2]any{"stepB", g.ViewFor(1)})

	f := fresh("linked", 11, 1, []string{"soldier"}, []Run{})
	mustAct(t, f, 1, `{"hero":"healer"}`)
	play(f, &pairBot{careful: true}, 600, func(g *state) bool { return g.foesInSight(g.visible()) })
	if !f.foesInSight(f.visible()) {
		t.Fatal("no foe came in sight")
	}
	add("fight", f, f.Seat)

	d := fresh("linked", 7, 0, []string{"soldier"}, []Run{})
	mustAct(t, d, 1, `{"hero":"scout"}`)
	play(d, &pairBot{careful: true}, 40, never)
	play(d, &pairBot{careful: true}, 4, func(g *state) bool { return g.Seat == 0 })
	d.fall(1)
	add("fallen", d, 0)
	// The other way round: seat 1's tablet, its partner fell (the second picture of the report).
	pf := fresh("linked", 7, 0, []string{"soldier"}, []Run{})
	mustAct(t, pf, 1, `{"hero":"scout"}`)
	play(pf, &pairBot{careful: true}, 40, never)
	play(pf, &pairBot{careful: true}, 4, func(g *state) bool { return g.Seat == 1 })
	if pf.Seat != 1 || pf.Over != "" {
		t.Fatal("no turn of seat 1")
	}
	pf.fall(0)
	add("partnerFell", pf, 1)

	l := fresh("linked", 7, 0, []string{"soldier"}, []Run{})
	mustAct(t, l, 1, `{"hero":"scout"}`)
	play(l, &pairBot{careful: true}, 20, never)
	play(l, &pairBot{careful: true}, 4, func(g *state) bool { return g.Seat == 0 })
	mustAct(t, l, 0, `{"follow":true}`)
	add("follower", l, 1)
	add("leader", l, l.Seat)

	won, lost := runTo(t, "win"), runTo(t, "loss")
	add("won", won, 0)
	add("lost", lost, 1)
	return out
}

// firstStep is a square next to hero s that it may step onto.
func firstStep(t *testing.T, g *state, s int) pos {
	t.Helper()
	h := g.Heroes[s].at()
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			p := pos{X: h.X + dx, Y: h.Y + dy}
			if p == h || p.X < 0 || p.Y < 0 || p.X >= W || p.Y >= H {
				continue
			}
			c := g.clone()
			if act(c, s, goAct(p)) == nil && c.Heroes[s].at() == p {
				return p
			}
		}
	}
	t.Fatal("no step")
	return h
}

// runTo plays dungeons on two tablets on easy with a careful (win) or careless (loss) pair until one ends so.
func runTo(t *testing.T, over string) *state {
	t.Helper()
	for seed := 1; seed < 60; seed++ {
		g := fresh("linked", seed, 0, []string{"soldier"}, []Run{})
		mustAct(t, g, 1, `{"hero":"scout"}`)
		pairOut(t, g, &pairBot{careful: over == "win"})
		if g.Over == over {
			return g
		}
	}
	t.Fatalf("no run ended in a %s", over)
	return nil
}

// TestPageView keeps testdata/views.js, the views of the page test, equal to what the rules make. After a change of
// the view: GAMES_WRITE_VIEW=1 writes the file again.
//
//	tools/go.sh env GAMES_WRITE_VIEW=1 go test -count=1 -timeout 5m -run TestPageView ./games/hallstogether/
func TestPageView(t *testing.T) {
	var buf bytes.Buffer
	buf.WriteString("// The views of games/hallstogether/pageview_test.go (TestPageView): do not edit; GAMES_WRITE_VIEW=1 writes them again.\n")
	for _, n := range pageViews(t) {
		raw, err := json.Marshal(n[1])
		if err != nil {
			t.Fatal(err)
		}
		buf.WriteString("var " + n[0].(string) + " = ")
		buf.Write(raw)
		buf.WriteString("\n")
	}
	keep(t, "testdata/views.js", buf.Bytes())
}

// keep compares a test file with what the test made, or writes it with GAMES_WRITE_VIEW=1.
func keep(t *testing.T, path string, b []byte) {
	t.Helper()
	if os.Getenv("GAMES_WRITE_VIEW") == "1" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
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
