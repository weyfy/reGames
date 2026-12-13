package wordchain

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"testing"
)

// childGame plays one game of a simulated child (side 0) against the tablet at level lv. The child knows pct in
// 100 of the everyday words, drawn for the game, and enters a random one it knows that fits; with none it taps
// I have none. It gives whether the child won and the tablet's moves in order ("-" for I have none).
func childGame(t testing.TB, lang string, lv, pct int, seed uint64) (bool, []string) {
	g := newOf(t, fmt.Sprintf(`{"mode":"tablet","lang":"%s","level":%d}`, lang, lv), seed)
	L := g.lists()
	rnd := rand.New(rand.NewPCG(seed, 31))
	known := make([]bool, len(L.day))
	for i := range known {
		known[i] = rnd.IntN(100) < pct
	}
	var moves []string
	for !g.over() {
		if g.turn() == 0 {
			used := g.used()
			var fit []string
			for _, id := range L.every.from(g.need()) {
				if w := L.day[id]; known[id] && !used[w] {
					fit = append(fit, w)
				}
			}
			act := `{"none":true}`
			if len(fit) > 0 {
				act = `{"word":"` + fit[rnd.IntN(len(fit))] + `"}`
			}
			if err := g.Act(json.RawMessage(act)); err != nil {
				t.Fatal(err)
			}
			continue
		}
		w, _ := tabletMove(g)
		act := `{"none":true}`
		if w == "" {
			moves = append(moves, "-")
		} else {
			moves = append(moves, w)
			if rude(lang, w) || g.Level < 3 && !L.everyday(w) {
				t.Fatalf("%s level %d entered a word it must not", lang, g.Level)
			}
			act = `{"word":"` + w + `"}`
		}
		if err := g.act(1, json.RawMessage(act)); err != nil {
			t.Fatalf("the tablet: %v", err)
		}
	}
	return g.winner() == 0, moves
}

// A child at Gentle: over 600 games a language, the child who knows 25 in 100 everyday words wins 40 to 60 in
// 100, the child who knows 10 in 100 at least 25 in 100.
func TestGentleChild(t *testing.T) {
	const games = 600
	for _, lang := range []string{"de", "en"} {
		for _, c := range []struct{ pct, lo, hi int }{{10, 25, 100}, {25, 40, 60}} {
			won, turns := 0, 0
			for s := range uint64(games) {
				w, moves := childGame(t, lang, 1, c.pct, s)
				if w {
					won++
				}
				turns += len(moves)
			}
			per := 100 * won / games
			t.Logf("%s, Gentle against the child who knows %d in 100: the child wins %d of %d (%d in 100); %.1f tablet turns a game",
				lang, c.pct, won, games, per, float64(turns)/games)
			if per < c.lo || per > c.hi {
				t.Errorf("%s: the child who knows %d in 100 wins %d in 100, not %d to %d", lang, c.pct, per, c.lo, c.hi)
			}
		}
	}
}

// Fair and Strong play the same moves as before Gentle was made softer: 50 seeded games each against the child
// who knows 25 in 100, as one checksum a level and language.
func TestFairStrongKeepTheirMoves(t *testing.T) {
	want := map[string]string{ // as before Gentle changed (master d019eb55)
		"de 2": "4e72a1f18443ef2b934fbece910af6d49ae4e8a2904ed1581e43181f24e3daa4",
		"de 3": "61dbb2edc0f53e7922e4f30d931afb549456cd2e71f7cb1dca9ab93caeb85080",
		"en 2": "2e0c4c8c4bb3d7babb35bb283e01fd2b5c3ebe3aaf386dee2a6c948fd4e9a330",
		"en 3": "d8de7aa6dadbc8a23bbeb6ea5bb92656b1789f9fe8fc95d9caaf8fec91dbc9de",
	}
	for _, lang := range []string{"de", "en"} {
		for lv := 2; lv <= 3; lv++ {
			h := sha256.New()
			won := 0
			for s := range uint64(50) {
				w, moves := childGame(t, lang, lv, 25, s)
				if w {
					won++
				}
				for _, m := range moves {
					fmt.Fprintln(h, m)
				}
				fmt.Fprintln(h, w)
			}
			key := fmt.Sprintf("%s %d", lang, lv)
			sum := fmt.Sprintf("%x", h.Sum(nil))
			t.Logf("%s level %d: the child wins %d of 50; moves %s", lang, lv, won, sum)
			if sum != want[key] {
				t.Errorf("%s level %d plays other moves", lang, lv)
			}
		}
	}
}
