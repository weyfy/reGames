package hallstogether

import (
	"math/rand/v2"

	"gamespaper/games/deephalls"
	"gamespaper/kit"
)

// level is a level of the game of two: the level of the game alone with the same number, a second start, and
// the knobs of the danger.
type level struct {
	tiles  []byte
	starts [2]pos
	stairs pos
	items  []Item
	foes   []Foe
}

// coopRand is the game of two's own stream of a level: the second start, then the knobs.
func coopRand(seed, depth int) *rand.Rand {
	return kit.Rand(uint64(seed), uint64(depth)*7919+0x6475)
}

func makeLevel(seed, depth, diff int) level {
	solo := deephalls.MakeLevel(seed, depth, diff)
	lv := level{tiles: solo.Tiles, stairs: solo.Stairs, items: solo.Items, foes: solo.Foes}
	if lv.items == nil {
		lv.items = []Item{}
	}
	if lv.foes == nil {
		lv.foes = []Foe{}
	}
	rnd := coopRand(seed, depth)
	lv.starts[0] = solo.Start
	lv.starts[1] = secondStart(rnd, lv)
	k := knobs[diff]
	for f := range lv.foes {
		if lv.foes[f].Kind == deephalls.Keeper {
			lv.foes[f].HP = foeMax(deephalls.Keeper, diff)
		}
	}
	d0 := deephalls.Steps(lv.tiles, lv.starts[0], true)
	d1 := deephalls.Steps(lv.tiles, lv.starts[1], true)
	for n := 0; n < k.ExtraFoes; n++ {
		free := lv.free(func(i int) bool { return d0[i] >= 5 && d1[i] >= 5 })
		if len(free) == 0 {
			break
		}
		p := free[rnd.IntN(len(free))]
		lv.foes = append(lv.foes, deephalls.NewFoe(deephalls.PickFoe(rnd, depth), p, diff, false))
	}
	for n := 0; n < k.ExtraPotion; n++ {
		free := lv.free(func(i int) bool { return true })
		if len(free) == 0 {
			break
		}
		p := free[rnd.IntN(len(free))]
		lv.items = append(lv.items, Item{Kind: "potion", X: p.X, Y: p.Y})
	}
	return lv
}

// free lists the floor tiles with no thing, no foe and no start on them that ok lets through.
func (lv *level) free(ok func(i int) bool) []pos {
	var out []pos
	for i, t := range lv.tiles {
		p := deephalls.At(i)
		if t == tFloor && ok(i) && !lv.taken(p) {
			out = append(out, p)
		}
	}
	return out
}

func (lv *level) taken(p pos) bool {
	if p == lv.starts[0] || p == lv.starts[1] || p == lv.stairs {
		return true
	}
	for _, it := range lv.items {
		if it.X == p.X && it.Y == p.Y {
			return true
		}
	}
	for _, f := range lv.foes {
		if f.X == p.X && f.Y == p.Y {
			return true
		}
	}
	return false
}

// secondStart is the start of hero 1: a free floor tile next to hero 0's start, in one step (never diagonal
// through a doorway); with none free, the nearest free floor tile by steps.
func secondStart(rnd *rand.Rand, lv level) pos {
	start := lv.starts[0]
	lv.starts[1] = start
	var near []pos
	for _, n := range deephalls.Around(start) {
		if n.In() && lv.tiles[n.Index()] == tFloor && !lv.taken(n) && deephalls.CanStep(lv.tiles, start, n) {
			near = append(near, n)
		}
	}
	if len(near) > 0 {
		return near[rnd.IntN(len(near))]
	}
	d := deephalls.Steps(lv.tiles, start, true)
	best := -1
	for i := range lv.tiles {
		if d[i] > 0 && lv.tiles[i] == tFloor && !lv.taken(deephalls.At(i)) && (best < 0 || d[i] < best) {
			best = d[i]
		}
	}
	for i := range lv.tiles {
		if best > 0 && d[i] == best && lv.tiles[i] == tFloor && !lv.taken(deephalls.At(i)) {
			near = append(near, deephalls.At(i))
		}
	}
	if len(near) == 0 {
		return start // a level with no other floor tile; gen_test.go holds that none is made
	}
	return near[rnd.IntN(len(near))]
}

// foeMax is a foe's full health in the game of two: the deep keeper's by the danger's knob.
func foeMax(kind, diff int) int {
	m := deephalls.FoeMax(kind, diff)
	if kind == deephalls.Keeper {
		m = max(1, m*knobs[diff].KeeperPct/100)
	}
	return m
}
