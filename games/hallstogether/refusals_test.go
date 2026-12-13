package hallstogether

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"gamespaper/games/deephalls"
)

// refusedWith: the action is refused for the one reason want names, and the game stays as it was. A refusal
// that only some later rule catches names another reason, so each rule's guard has a case that fails without it.
func refusedWith(t *testing.T, g *state, seat int, a, want string) {
	t.Helper()
	before := mustSave(t, g)
	err := act(g, seat, a)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("%s from seat %d: refused with %v, want %q", a, seat, err, want)
		return
	}
	if !bytes.Equal(before, mustSave(t, g)) {
		t.Errorf("%s: the refusal changed the game", a)
	}
}

// Each refusal of an action, in the one case where only it applies.
func TestEachRefusalNamesItsRule(t *testing.T) {
	base := func() *state {
		g := hand(t, "soldier", "scout",
			"##################",
			"#@&..............#",
			"#~################",
			"##################",
			"####.....#########",
			"####.....#########",
			"####.....#########",
			"##################")
		if g.Seat != 0 {
			t.Fatal("seat 0 begins")
		}
		wall := at(8, 0).Index() // a wall the heroes saw before: remembered
		g.Seen = g.Seen[:wall] + "1" + g.Seen[wall+1:]
		return g
	}
	room := at(6, 5) // a closed room nobody has seen
	if g := base(); g.Seen[room.Index()] != '0' || g.Seen[at(8, 0).Index()] != '1' {
		t.Fatalf("the hand-made level: room seen %c, the wall above the hall seen %c", g.Seen[room.Index()], g.Seen[at(8, 0).Index()])
	}

	g := base()
	refusedWith(t, g, 0, `[1]`, "bad action")
	refusedWith(t, g, 0, `{"hero":1}`, "a hero is a name")
	refusedWith(t, g, 0, `{"use":"potion"}`, "a pack slot is a number")
	refusedWith(t, g, 2, `{"rest":true}`, "no such seat")
	refusedWith(t, g, 0, goAct(at(2, 1)), "a hero stands there")
	refusedWith(t, g, 0, goAct(at(1, 0)), "a wall")
	refusedWith(t, g, 0, goAct(at(1, 2)), "the water is too deep")
	refusedWith(t, g, 0, goAct(room), "you have not seen that place yet")
	refusedWith(t, g, 0, goAct(at(8, 0)), "there is no way to stand there")
	refusedWith(t, g, 0, `{"down":true}`, "there are no stairs here")

	known := base()
	known.Seen = known.Seen[:room.Index()] + "1" + known.Seen[room.Index()+1:]
	refusedWith(t, known, 0, goAct(room), "you know no way there")

	full := base()
	full.Heroes[0].Pack = []string{"potion", "spark"}
	refusedWith(t, full, 0, `{"use":0}`, "your health is full")
	refusedWith(t, full, 0, `{"use":1}`, "no foe in sight for the spark")

	fallen := base()
	fallen.Heroes[1].HP = 0
	refusedWith(t, fallen, 1, `{"lead":true}`, "a fallen hero leads nobody")
	following := base()
	following.Heroes[1].Follow = true
	refusedWith(t, following, 1, `{"lead":true}`, "you follow: take over first")
	// Act refuses Follow me off the turn before follow is asked; follow keeps its own guard.
	off := base()
	before := mustSave(t, off)
	if err := off.follow(1, false); err == nil || !strings.Contains(err.Error(), "it is not your turn") || !bytes.Equal(before, mustSave(t, off)) {
		t.Errorf("follow off the turn: %v", err)
	}

	pick := fresh("linked", 1, 0, []string{"soldier"}, []Run{})
	refusedWith(t, pick, 1, `{"rest":true}`, "the second hero is not picked yet")

	corner := hand(t, "soldier", "scout",
		"#####",
		"#@#&#",
		"##..#",
		"#####")
	foe(corner, 0, at(2, 2))
	corner.look()
	refusedWith(t, corner, 0, goAct(at(2, 2)), "you can not reach it round the corner")
}

// The save checks and view checks that share a name with another check each have a case only they refuse.
func TestChecksOfTheSameName(t *testing.T) {
	base := played(t)
	if len(base.Log) == 0 {
		t.Fatal("no log after play")
	}
	saves := map[string]func(g *state){
		"log: fresh past the end": func(g *state) { g.Fresh = len(g.Log) + 1 },
		"log: a bad line":         func(g *state) { g.Log[0].W = 3 },
		"hall: too many good rows": func(g *state) {
			g.Hall = nil
			for range deephalls.MaxHall + 1 {
				g.Hall = append(g.Hall, Run{Seed: 1, Won: true, Depth: Depths, Heroes: [2]string{"soldier", "scout"}})
			}
		},
	}
	for name, f := range saves {
		g := base.clone()
		f(g)
		_, err := load(mustJSON(t, g))
		if want, _, _ := strings.Cut(name, ":"); err == nil || !strings.Contains(err.Error(), "bad save: "+want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func mustJSON(t *testing.T, g *state) []byte {
	t.Helper()
	b, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
