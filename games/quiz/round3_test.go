package quiz

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"gamespaper/kit"
)

// The sizes of the draw's half shares, by number: a kind of 11 questions is small and one of 12 is not
// (smallKind); a category of 29 questions on the level is small and one of 30 is not (smallCategory). The other
// tests take their sizes from the constants, so these hold the constants themselves.
func TestSmallKindIsTwelve(t *testing.T) {
	pool := [][]int{make([]int, 12), make([]int, 40), make([]int, 11)}
	count := map[int]int{}
	for s := range uint64(30000) {
		count[pickKind([]int{0, 1, 2}, pool, kit.Rand(s, 1))]++
	}
	for k, want := range map[int]float64{0: 40, 1: 40, 2: 20} {
		share := 100 * float64(count[k]) / 30000
		if math.Abs(share-want) > 1.5 {
			t.Errorf("kind %d (%d questions) has %.1f %% of the picks, want %.0f %%", k, len(pool[k]), share, want)
		}
	}
}

func TestSmallCategoryIsThirty(t *testing.T) {
	// three categories of two kinds each, every kind 12 questions or more (no small kind): works 40, numbers 30,
	// sky 29, all on bank level 1 (game level 2)
	var b strings.Builder
	for _, k := range []struct {
		kind string
		n    int
	}{{"author", 20}, {"painter", 20}, {"sum", 15}, {"numeral", 15}, {"star", 15}, {"moon", 14}} {
		kind := k.kind
		for i := range k.n {
			fmt.Fprintf(&b, "%s:%d\t%s\t1\ts\tr%d\tw1\tw2\tw3\ts\tr%d\tw1\tw2\tw3\n", kind, i, kind, i, i)
		}
	}
	bank, err := readBank(b.String())
	must(t, err)
	const seeds, n = 2000, 10
	count := map[string]int{}
	for s := range uint64(seeds) {
		qs, _, err := draw(bank, 2, n, s, nil)
		must(t, err)
		for _, i := range qs {
			count[Kinds[bank.all[i].Kind].Category]++
		}
	}
	for c, want := range map[string]float64{CatWorks: 40, CatNumbers: 40, CatSky: 20} {
		share := 100 * float64(count[c]) / float64(seeds*n)
		if math.Abs(share-want) > 3 {
			t.Errorf("%s has %.1f %% of the places, want %.0f %%", c, share, want)
		}
	}
}
