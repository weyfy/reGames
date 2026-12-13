package deephalls

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
)

// The golden test pins solo Deep halls. Deep halls together shares the level maker and the tables of this
// folder; a change made for the game of two must not change a single level or a single view of the game alone.
// The first two numbers were taken on the commit before any shared code was exported. When a test here fails, the
// solo game changed: find the change, do not write new numbers.
const (
	goldenLevels = "2149b93d45c14baf4a2c863e14e55850c1361d6c4c0b71517ce7ad29a16ba7be"
	goldenViews  = "557a8d76213b4647aa78e8f8393a599b46cd98d7b5b8f9ab82b8c10e76a56182"
	// The third number was taken later (review AP), on the same commit before the pack and on the pack: equal.
	goldenTables = "fc58bfbb9cea1ab423b5aaee5878c7d44f0414033921d1264cc7d335c0d34eb8"
)

// The tables both games play by: the three heroes, the foes, and each foe's health and blow at every danger.
// The levels pin where a foe stands and the views a beginner's first steps; neither pins a foe's might or
// guard, or a hero's.
func TestGoldenTables(t *testing.T) {
	h := sha256.New()
	fmt.Fprintf(h, "%v\n%v\n", heroes, foeKinds)
	for k := range foeKinds {
		for diff := 0; diff < 3; diff++ {
			fmt.Fprintf(h, "%d %d\n", foeMax(k, diff), foeHarm(k, diff))
		}
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != goldenTables {
		t.Errorf("the tables of the game alone changed: hash %s, want %s", got, goldenTables)
	}
}

// Every level of dungeons 1 to 200, on every depth and at every danger: walls, rooms, start, stairs, things
// and foes.
func TestGoldenLevels(t *testing.T) {
	h := sha256.New()
	for seed := 1; seed <= 200; seed++ {
		for depth := 1; depth <= Depths; depth++ {
			for diff := 0; diff < 3; diff++ {
				lv := makeLevel(seed, depth, diff)
				fmt.Fprintf(h, "%d %d %d\n%s\n%v\n%v %v\n%v\n%v\n", seed, depth, diff, lv.tiles, lv.rooms, lv.start,
					lv.stairs, lv.items, lv.foes)
			}
		}
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != goldenLevels {
		t.Errorf("the levels of the game alone changed: hash %s, want %s", got, goldenLevels)
	}
}

// The first 50 actions of a careful beginner in dungeons 1 to 20: each action, its answer, the view and the save.
func TestGoldenViews(t *testing.T) {
	h := sha256.New()
	for seed := 1; seed <= 20; seed++ {
		g := fresh(seed, seed%3, heroes[(seed/3)%len(heroes)].ID, []Run{})
		b := &beginner{}
		fmt.Fprintf(h, "%d\n%s\n%s\n", seed, viewJSON(t, g), mustSave(t, g))
		for n := 0; n < 50 && g.Over == ""; n++ {
			a := b.next(g)
			err := act(g, a)
			fmt.Fprintf(h, "%s %v\n%s\n%s\n", a, err, viewJSON(t, g), mustSave(t, g))
		}
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != goldenViews {
		t.Errorf("the views of the game alone changed: hash %s, want %s", got, goldenViews)
	}
}
