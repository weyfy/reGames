package hallstogether

import (
	"bytes"
	"strings"
	"testing"

	"gamespaper/games/deephalls"
)

// The second start: found on every level, a floor tile no thing, foe or the stairs stand on, other than the
// first start, next to it where one is free, and reached from the stairs.
func TestSecondStart(t *testing.T) {
	seeds := 10000
	if testing.Short() {
		seeds = 300
	}
	near := 0
	for seed := 1; seed <= seeds; seed++ {
		for depth := 1; depth <= Depths; depth++ {
			lv := makeLevel(seed, depth, seed%3)
			a, b := lv.starts[0], lv.starts[1]
			if !b.In() || a == b || lv.tiles[b.Index()] != tFloor || b == lv.stairs {
				t.Fatalf("dungeon %d level %d: second start %v (first %v)", seed, depth, b, a)
			}
			for _, it := range lv.items {
				if it.X == b.X && it.Y == b.Y {
					t.Fatalf("dungeon %d level %d: a thing on the second start", seed, depth)
				}
			}
			for _, f := range lv.foes {
				if f.X == b.X && f.Y == b.Y {
					t.Fatalf("dungeon %d level %d: a foe on the second start", seed, depth)
				}
			}
			if d := deephalls.Steps(lv.tiles, lv.stairs, true); d[b.Index()] < 0 || d[a.Index()] < 0 {
				t.Fatalf("dungeon %d level %d: a start not reached from the stairs", seed, depth)
			}
			// Where a free neighbour can be stepped to, the second start is one of them.
			if deephalls.Near(a, b) && deephalls.CanStep(lv.tiles, a, b) {
				near++
			} else {
				for _, n := range deephalls.Around(a) {
					if n.In() && lv.tiles[n.Index()] == tFloor && !lv.taken(n) && n != b && deephalls.CanStep(lv.tiles, a, n) {
						t.Fatalf("dungeon %d level %d: a free neighbour %v, yet the second start is %v", seed, depth, n, b)
					}
				}
			}
		}
	}
	if near*10 < seeds*Depths*9 {
		t.Fatalf("the second start is next to the first on only %d of %d levels", near, seeds*Depths)
	}
}

// The level is the game alone's: the same walls, the same stairs, the same first start, the things and foes of
// the game alone kept in place.
func TestSameDungeonAsAlone(t *testing.T) {
	for seed := 1; seed <= 300; seed++ {
		for depth := 1; depth <= Depths; depth++ {
			diff := seed % 3
			solo := deephalls.MakeLevel(seed, depth, diff)
			lv := makeLevel(seed, depth, diff)
			if !bytes.Equal(lv.tiles, solo.Tiles) || lv.stairs != solo.Stairs || lv.starts[0] != solo.Start {
				t.Fatalf("dungeon %d level %d differs from the game alone", seed, depth)
			}
			for k, it := range solo.Items {
				if lv.items[k] != it {
					t.Fatalf("dungeon %d level %d: thing %d moved", seed, depth, k)
				}
			}
			for k, f := range solo.Foes {
				g := lv.foes[k]
				if g.Kind != f.Kind || g.X != f.X || g.Y != f.Y {
					t.Fatalf("dungeon %d level %d: foe %d moved", seed, depth, k)
				}
			}
		}
	}
}

// The knobs: the added foes sleep at least 5 steps from both starts, on free floor; the added draughts lie on
// free floor; the keeper's health follows its knob; a level is the same every time.
func TestKnobsOnTheLevel(t *testing.T) {
	saved := knobs
	defer func() { knobs = saved }()
	knobs[1] = knob{ExtraFoes: 4, KeeperPct: 50, WanderEach: 100, ExtraPotion: 2}
	for seed := 1; seed <= 300; seed++ {
		for depth := 1; depth <= Depths; depth++ {
			solo := deephalls.MakeLevel(seed, depth, 1)
			lv := makeLevel(seed, depth, 1)
			again := makeLevel(seed, depth, 1)
			if len(again.foes) != len(lv.foes) || len(again.items) != len(lv.items) || again.starts != lv.starts {
				t.Fatalf("dungeon %d level %d is not the same twice", seed, depth)
			}
			d0 := deephalls.Steps(lv.tiles, lv.starts[0], true)
			d1 := deephalls.Steps(lv.tiles, lv.starts[1], true)
			added := lv.foes[len(solo.Foes):]
			if len(added) > 4 {
				t.Fatal("too many foes added")
			}
			seen := map[pos]bool{lv.starts[0]: true, lv.starts[1]: true}
			if depth < Depths {
				seen[lv.stairs] = true // on the last level the heart stone lies there
			}
			for _, it := range lv.items {
				p := pos{X: it.X, Y: it.Y}
				if seen[p] {
					t.Fatalf("dungeon %d level %d: two on one tile at %v", seed, depth, p)
				}
				seen[p] = true
			}
			for _, f := range lv.foes {
				p := pos{X: f.X, Y: f.Y}
				if seen[p] {
					t.Fatalf("dungeon %d level %d: two on one tile at %v", seed, depth, p)
				}
				seen[p] = true
				if f.Kind == deephalls.Keeper && f.HP != max(1, deephalls.FoeMax(f.Kind, 1)/2) {
					t.Fatalf("dungeon %d: the keeper's health %d", seed, f.HP)
				}
			}
			for _, f := range added {
				i := pos{X: f.X, Y: f.Y}.Index()
				if f.Awake || lv.tiles[i] != tFloor || d0[i] < 5 || d1[i] < 5 {
					t.Fatalf("dungeon %d level %d: an added foe %+v", seed, depth, f)
				}
			}
			for _, it := range lv.items[len(solo.Items):] {
				if it.Kind != "potion" || lv.tiles[pos{X: it.X, Y: it.Y}.Index()] != tFloor {
					t.Fatalf("dungeon %d level %d: an added thing %+v", seed, depth, it)
				}
			}
		}
	}
}

// Loop bounds: a far walk with a follower takes two ticks a step; the run ends at 12,000 ticks (the rest of
// 100 ticks: TestRest).
func TestLoopBounds(t *testing.T) {
	g := hand(t, "soldier", "soldier",
		"##################",
		"#@&.............+#",
		"#...............'#",
		"##################")
	g.Seen = strings.Repeat("1", W*H)
	g.Map = strings.Replace(g.Map, "+#", ".#", 1)
	mustAct(t, g, 0, `{"follow":true}`)
	mustAct(t, g, 0, goAct(at(15, 2)))
	// Each step of the leader is a tick, and the follower's act after it another.
	if g.Turn > 2*15 || g.Heroes[0].at() != at(15, 2) {
		t.Fatalf("a far walk of 15 steps with a follower took %d ticks", g.Turn)
	}
	if !deephalls.Near(g.Heroes[0].at(), g.Heroes[1].at()) {
		t.Fatal("the follower fell behind on an open floor")
	}
	// Ten thousand waits on one tablet end the run at the tick limit, never later.
	g = hand(t, "soldier", "scout",
		"########",
		"#@..&..#",
		"########")
	g.Mode = "two"
	for k := 0; k < maxTicks+10 && g.Over == ""; k++ {
		me := g.Heroes[g.Seat].at()
		if err := act(g, g.Seat, goAct(me)); err != nil {
			t.Fatal(err)
		}
	}
	if g.Over != "loss" || g.Turn != maxTicks {
		t.Fatalf("waits ended at tick %d", g.Turn)
	}
}
