//go:build !race

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"gamespaper/kit"
)

func hallsDef(t *testing.T) kit.Def {
	for _, d := range registry() {
		if d.ID == "hallstogether" {
			return d
		}
	}
	t.Fatal("no hallstogether in the registry")
	return kit.Def{}
}

// hallsRun plays one run of the one-tablet way with the careful pair's move alone; every move must be taken.
// It gives the last view, the number of actions and whether a hero followed at some time.
func hallsRun(t *testing.T, def kit.Def, opts string) (v view, acts int, followed bool) {
	t.Helper()
	g, err := def.New(json.RawMessage(opts), kit.Rand(1, 1))
	if err != nil {
		t.Fatalf("new %s: %v", opts, err)
	}
	for acts = 0; ; acts++ {
		v = getView(g)
		for _, h := range arr(v, "heroes") {
			followed = followed || obj(h)["following"] == true
		}
		if hallsOver(v) {
			return v, acts, followed
		}
		if acts > 6000 {
			t.Fatalf("%s: no end after %d actions", opts, acts)
		}
		m := hallsMove(v, true)
		if err := g.Act(json.RawMessage(m)); err != nil {
			t.Fatalf("%s action %d: the game refused the careful pair's move %s: %v\nview: %.600s", opts, acts, m, err, js(v))
		}
	}
}

// hallsScan (GAMES_HALLS_SCAN=1) lists how the careful pair ends dungeons 1-30 of each pair and danger of
// hallsOpts: how the numbers in hallsOpts were chosen.
func TestHallsScan(t *testing.T) {
	if os.Getenv("GAMES_HALLS_SCAN") == "" {
		t.Skip("set GAMES_HALLS_SCAN=1")
	}
	def := hallsDef(t)
	for _, pair := range []string{`["soldier","healer"]`, `["healer","soldier"]`, `["scout","soldier"]`} {
		for diff := range 3 {
			line := ""
			for seed := 1; seed <= 30; seed++ {
				v, acts, f := hallsRun(t, def, fmt.Sprintf(`{"mode":"two","heroes":%s,"diff":%d,"seed":%d}`, pair, diff, seed))
				line += fmt.Sprintf(" %d:%v/%d/d%d/f%v", seed, v["won"], acts, num(v["depth"]), f)
			}
			t.Logf("%s diff %d:%s", pair, diff, line)
		}
	}
}

// TestHallsDriverEnds: the careful pair ends each run of the driver as hallsOpts says (each danger, won, lost,
// with Follow), every move taken; and on two tablets, one seat's move each from its own view, each danger.
func TestHallsDriverEnds(t *testing.T) {
	def := hallsDef(t)
	want := []struct {
		won, follow bool
		diff        int
	}{{true, false, 0}, {true, false, 1}, {false, false, 2}, {true, true, 0}}
	for i, o := range hallsOpts {
		v, acts, followed := hallsRun(t, def, o)
		if v["won"] != want[i].won || followed != want[i].follow || num(v["diff"]) != want[i].diff {
			t.Errorf("%s: won %v, followed %v, danger %v; want %+v", o, v["won"], followed, v["diff"], want[i])
		}
		t.Logf("%s: %d actions, depth %d, won %v", o, acts, num(v["depth"]), v["won"])
	}
	for diff := range 3 {
		g, err := def.New(json.RawMessage(fmt.Sprintf(`{"mode":"linked","heroes":["healer"],"diff":%d,"seed":%d}`, diff, 7+diff)), kit.Rand(1, 1))
		if err != nil {
			t.Fatal(err)
		}
		sg := g.(kit.Seated)
		acts := [2]int{}
		for n := 0; ; n++ {
			if n > 8000 {
				t.Fatalf("danger %d: no end on two tablets", diff)
			}
			v0, v1 := seatView(sg, 0), seatView(sg, 1)
			if hallsOver(v0) {
				if !hallsOver(v1) || v0["seed"] != v1["seed"] {
					t.Fatalf("danger %d: the end on one tablet only", diff)
				}
				t.Logf("danger %d on two tablets: actions %v, depth %d, won %v", diff, acts, num(v0["depth"]), v0["won"])
				break
			}
			moved := 0
			for s, v := range []view{v0, v1} {
				cs := hallsSeatCands(v, nil, n)
				if v["myTurn"] != true {
					if len(cs) != 0 {
						t.Fatalf("danger %d: seat %d not on turn offers %v", diff, s, cs)
					}
					continue
				}
				if len(cs) != 1 {
					t.Fatalf("danger %d: seat %d on turn offers %v", diff, s, cs)
				}
				if err := sg.ActFor(s, json.RawMessage(cs[0])); err != nil {
					t.Fatalf("danger %d seat %d: %s refused: %v", diff, s, cs[0], err)
				}
				acts[s]++
				moved++
				break
			}
			if moved == 0 {
				t.Fatalf("danger %d: neither seat acts", diff)
			}
		}
		if acts[1] == 0 || acts[0] == 0 {
			t.Errorf("danger %d: a seat never acted: %v", diff, acts)
		}
	}
}
