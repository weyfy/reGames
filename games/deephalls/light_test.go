package deephalls

import (
	"encoding/json"
	"testing"

	"gamespaper/kit"
)

// G11 point 3a: the steps of the hero's light by distance and sight.
func TestLightSteps(t *testing.T) {
	for _, c := range []struct {
		dx, dy, r int
		want      byte
	}{
		{0, 0, 4, 1}, {1, 0, 4, 1}, {1, 1, 4, 1}, {2, 0, 4, 2}, {2, 2, 4, 2}, {3, 0, 4, 3}, {4, 0, 4, 3}, {4, 2, 4, 3},
		{0, 0, 6, 1}, {2, 1, 6, 1}, {2, 2, 6, 2}, {4, 0, 6, 2}, {3, 3, 6, 3}, {6, 0, 6, 3}, {5, 4, 6, 3},
	} {
		if got := lightStep(c.dx, c.dy, c.r); got != c.want {
			t.Errorf("lightStep(%d, %d, sight %d) = %d, want %d", c.dx, c.dy, c.r, got, c.want)
		}
	}
	// The scout's wider sight gives a wider light: more tiles in each step, on an open floor.
	count := func(r int) (n [4]int) {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if dx*dx+dy*dy <= r*r+r {
					n[lightStep(dx, dy, r)]++
				}
			}
		}
		return
	}
	four, six := count(4), count(6)
	for k := 1; k <= 3; k++ {
		if six[k] <= four[k] {
			t.Errorf("step %d: %d tiles with sight 6, not more than %d with sight 4", k, six[k], four[k])
		}
	}
}

// G11 point 3a: no tile the hero does not see now has a light step, over 200 generated levels; every tile seen
// now has one; the steps grow with the distance. Levels of every depth, walked a little; every fourth after the
// light scroll, whose tiles are remembered.
func TestLightOnlyInSight(t *testing.T) {
	levels, lit := 0, 0
	for seed := 1; seed <= 200; seed++ {
		hero := heroes[seed%len(heroes)].ID
		g := fresh(seed, seed%3, hero, []Run{})
		if d := 1 + seed%Depths; d > 1 {
			g.enter(d)
		}
		rnd := kit.Rand(uint64(seed), 11)
		b := &beginner{}
		for k := 0; k < seed%40 && g.Over == ""; k++ {
			if err := g.Act(json.RawMessage(stepper(b, g))); err != nil {
				_ = g.Act(json.RawMessage(randomAction(g, rnd)))
			}
		}
		if seed%4 == 0 && g.Over == "" {
			g.Pack = append(g.Pack, "light")
			if err := g.Act(json.RawMessage(`{"use":"light"}`)); err != nil {
				t.Fatalf("dungeon %d: the light scroll: %v", seed, err)
			}
		}
		v := g.View().(view)
		if len(v.Lit) != W*H {
			t.Fatalf("dungeon %d: lit has %d tiles", seed, len(v.Lit))
		}
		levels++
		for i, c := range v.Cells {
			l := v.Lit[i]
			if (c[1] == 'v') != (l != '0') {
				t.Fatalf("dungeon %d, tile %d: cell %q has light %c", seed, i, c, l)
			}
			if l < '0' || l > '3' {
				t.Fatalf("dungeon %d, tile %d: light %c", seed, i, l)
			}
			if l != '0' {
				lit++
				p := at(i)
				if want := '0' + lightStep(p.X-v.X, p.Y-v.Y, g.sight()); l != want {
					t.Fatalf("dungeon %d, tile %d: light %c, want %c", seed, i, l, want)
				}
			}
		}
		if v.Lit[v.Y*W+v.X] != '1' {
			t.Fatalf("dungeon %d: the hero's own tile has light %c", seed, v.Lit[v.Y*W+v.X])
		}
	}
	if levels != 200 || lit == 0 {
		t.Fatalf("%d levels, %d lit tiles", levels, lit)
	}
}
