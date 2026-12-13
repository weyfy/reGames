package hallstogether

import (
	"strings"
	"testing"

	"gamespaper/games/deephalls"
)

// A run can end in the middle of a step: the hero lifts the stone, or the last hero steps on a trap. The end
// looks once more, so that the hero stands in sight that is on the map: the save of the ended run loads, and
// both seats' views pass the page's check. (Without the last look most won runs ended in a save that was
// refused.)
func TestWonRunSavesAndShows(t *testing.T) {
	won := 0
	for _, mode := range []string{"two", "linked"} {
		for seed := 1; seed <= 12; seed++ {
			g := fresh(mode, seed, seed%3, []string{"scout", "soldier"}, []Run{})
			if mode == "linked" {
				g = fresh(mode, seed, seed%3, []string{"scout"}, []Run{})
				mustAct(t, g, 1, `{"hero":"soldier"}`)
			}
			g.enter(Depths)
			stone := pos{X: -1}
			for _, it := range g.Items {
				if it.Kind == "stone" {
					stone = pos{X: it.X, Y: it.Y}
				}
			}
			if stone.X < 0 {
				t.Fatalf("dungeon %d: no stone on the last depth", seed)
			}
			// Hero 1 stands next to the stone, on a tile the level's own sight has not reached.
			next := pos{X: -1}
			for _, q := range deephalls.Around(stone) {
				if q.In() && g.Map[q.Index()] == tFloor && g.itemAt(q) < 0 && q != g.Heroes[0].at() &&
					deephalls.CanStep(g.mapBytes(), q, stone) {
					next = q
					break
				}
			}
			if next.X < 0 {
				continue
			}
			g.Foes = []Foe{}
			g.Heroes[1].X, g.Heroes[1].Y = next.X, next.Y
			g.look()
			mustAct(t, g, 0, goAct(g.Heroes[0].at()))
			mustAct(t, g, 1, goAct(stone))
			if g.Over != "win" {
				t.Fatalf("%s, dungeon %d: the stone is lifted and the run goes on", mode, seed)
			}
			endedWell(t, g, mode+", a won run")
			won++
		}
	}
	if won < 20 {
		t.Fatalf("only %d won runs were tried", won)
	}
}

func TestRunLostOnATrapSavesAndShows(t *testing.T) {
	// The last hero steps on a trap, into a hall that nobody has seen yet.
	g := hand(t, "soldier", "soldier",
		"##########",
		"#&@T#....#",
		"###.#....#",
		"###......#",
		"##########")
	g.Heroes[1].HP, g.Heroes[0].HP = 0, 1
	mustAct(t, g, 0, goAct(at(3, 1)))
	if g.Over != "loss" || g.Cause != "both heroes fell" {
		t.Fatalf("the end: %q, %q", g.Over, g.Cause)
	}
	endedWell(t, g, "a run lost on a trap")

	// The following hero steps on a trap behind its leader and falls; the run goes on. The save loads and both
	// tablets show it.
	g = hand(t, "soldier", "soldier",
		"##########",
		"#&T@.....#",
		"##########")
	g.Seen = strings.Repeat("1", W*H)
	g.Heroes[1].HP = 1
	mustAct(t, g, 0, `{"follow":true}`)
	mustAct(t, g, 0, goAct(at(5, 1)))
	if !g.Heroes[1].fallen() || g.Over != "" {
		t.Fatalf("the follower on the trap: %+v, over %q", g.Heroes[1], g.Over)
	}
	endedWell(t, g, "a follower fallen on a trap")
}

// The last look of a run says nothing: the line of the end stays the last one. A trap that comes in sight at
// the end is on the map as found, without "spots a trap" after the fall or the stone.
func TestLastLookSaysNothing(t *testing.T) {
	g := hand(t, "scout", "soldier",
		"########",
		"#@&....#",
		"########")
	m := g.mapBytes()
	m[at(4, 1).Index()] = tTrap // unseen until the last look: the scout stands three tiles away
	g.Map = string(m)
	g.say(-1, "", "The halls go dark.")
	lines, n := len(g.Log), g.Fresh
	g.end("loss", "the long dark")
	if g.Map[at(4, 1).Index()] != tFoundTrap {
		t.Fatal("the last look did not find the trap: the test tests nothing")
	}
	if len(g.Log) != lines || g.Fresh != n || g.Log[len(g.Log)-1].It != "The halls go dark." {
		t.Fatalf("the last look spoke: %d lines, were %d; the last: %+v", len(g.Log), lines, g.Log[len(g.Log)-1])
	}
	endedWell(t, g, "a run ended by the long dark")
}

// endedWell: a run (ended or not) saves, loads as it was, and shows on both tablets.
func endedWell(t *testing.T, g *state, what string) {
	t.Helper()
	saveLoad(t, g)
	for s := 0; s < 2; s++ {
		if err := checkView(viewJSON(t, g, s)); err != nil {
			t.Fatalf("%s: the page refuses the view of seat %d: %v", what, s, err)
		}
	}
}

// The last depth has no stairs. A save made by hand that puts stairs there is still a save the check lets
// pass (a tile is a tile); Go down on it is refused, it does not make a ninth level.
func TestNoStairsBelowTheLastDepth(t *testing.T) {
	g := hand(t, "soldier", "scout",
		"######",
		"#@>&.#",
		"######")
	g.Depth = Depths
	mustAct(t, g, 0, goAct(at(2, 1)))
	g.Seat = 0
	refused(t, g, 0, `{"down":true}`, "stairs on the last depth")
	refused(t, g, 0, goAct(at(2, 1)), "a tap on stairs on the last depth")
	g.Depth = Depths - 1
	mustAct(t, g, 0, `{"down":true}`)
	if g.Depth != Depths {
		t.Fatal("the stairs above the last depth do not lead down")
	}
}

// A far walk stops when the other hero is hurt, also with no foe in sight: the following hero steps on a
// trap on its own way.
func TestFarWalkStopsWhenFollowerIsHurt(t *testing.T) {
	g := hand(t, "soldier", "soldier",
		"################",
		"#..@...........#",
		"#T##############",
		"#&##############",
		"################")
	g.Seen = strings.Repeat("1", W*H)
	g.Heroes[1].MaxHP, g.Heroes[1].HP = 99, 99
	mustAct(t, g, 0, `{"follow":true}`)
	mustAct(t, g, 0, goAct(at(14, 1)))
	if g.Heroes[0].X != 4 {
		t.Fatalf("the walk went on to %d while the follower was hurt", g.Heroes[0].X)
	}
	if g.Heroes[1].HP == 99 || g.Heroes[1].at() != at(1, 2) {
		t.Fatalf("the follower did not step on the trap: %+v", g.Heroes[1])
	}
}

// A wanderer comes out of sight and at least six steps from both heroes, never next to them.
func TestWandererComesFromFar(t *testing.T) {
	g := hand(t, "soldier", "scout",
		"####################",
		"#@&#...............#",
		"####################")
	at8 := false
	for n := 0; n < 300; n++ {
		g.Foes = []Foe{}
		g.Turn++
		g.wander(g.visible())
		if len(g.Foes) != 1 {
			t.Fatal("no wanderer with free floor far away")
		}
		x := g.Foes[0].X
		if x < 8 {
			t.Fatalf("a wanderer %d steps from a hero", x-2)
		}
		at8 = at8 || x == 8
	}
	if !at8 {
		t.Fatal("no wanderer at six steps in 300 tries: the tile at six steps is free")
	}
}
