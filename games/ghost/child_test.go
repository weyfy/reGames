package ghost

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"sort"
	"strings"
	"testing"
	"unicode/utf8"

	"gamespaper/games/wordtree"
)

// childGame plays one game of a simulated child (side 0) against the tablet at level lv. The child knows each
// everyday word with the chance pct in 100. At its turn it adds the next letter of a word it knows that the row
// begins and that is at least two letters longer. With no such word it is stuck: one time in three it bluffs a
// letter a to z, else it doubts the row (and so gives the round up: the tablet never bluffs). Doubted, it shows a word it knows that begins with the row, or gives up. It
// does not look ahead. The game says whether the child won, and the tablet's moves.
func childGame(t *testing.T, lang string, lv, pct int, seed uint64) (bool, []string) {
	t.Helper()
	g := newOf(t, fmt.Sprintf(`{"mode":"tablet","lang":"%s","level":%d}`, lang, lv), seed)
	T := g.trees()
	rnd := rand.New(rand.NewPCG(seed, 37))
	var known []string // sorted, as Everyday gives them
	for _, w := range wordtree.Everyday(lang, MinWord, T.whole.Has) {
		if rnd.IntN(100) < pct {
			known = append(known, w)
		}
	}
	begins := func(row string, longer int) []string {
		var out []string
		for i := sort.SearchStrings(known, row); i < len(known) && strings.HasPrefix(known[i], row); i++ {
			if utf8.RuneCountInString(known[i]) >= utf8.RuneCountInString(row)+longer {
				out = append(out, known[i])
			}
		}
		return out
	}
	var moves []string
	for !g.over() {
		var a string
		if g.turn() == 1 {
			row := g.Row
			d := T.decide(lv, row, g.Doubt, g.rnd())
			switch {
			case d.Word != "":
				if !T.whole.Has(d.Word) || rude(lang, d.Word) {
					t.Fatalf("%s level %d seed %d: the tablet shows a word it may not: list %v, refused %v", lang, lv, seed,
						T.whole.Has(d.Word), rude(lang, d.Word))
				}
			case d.Letter != "":
				if next := row + d.Letter; T.whole.Walk(next) < 0 || rude(lang, next) {
					t.Fatalf("%s level %d seed %d: the tablet adds a letter that begins no word it may play", lang, lv, seed)
				}
			}
			a = string(d.act())
			moves = append(moves, a)
		} else {
			switch ws := begins(g.Row, 1); {
			case g.Doubt && len(ws) > 0:
				a = fmt.Sprintf(`{"word":%q}`, ws[rnd.IntN(len(ws))])
			case g.Doubt:
				a = `{"none":true}`
			default:
				if ws = begins(g.Row, 2); len(ws) > 0 {
					w := ws[rnd.IntN(len(ws))]
					c, _ := utf8.DecodeRuneInString(w[len(g.Row):])
					a = fmt.Sprintf(`{"letter":%q}`, string(c))
				} else if g.Row == "" || rnd.IntN(100) < childBluffs {
					a = fmt.Sprintf(`{"letter":"%c"}`, 'a'+rnd.IntN(26))
				} else {
					a = `{"doubt":true}`
				}
			}
		}
		if err := g.act(g.turn(), []byte(a)); err != nil {
			t.Fatalf("%s level %d seed %d: %s: %v", lang, lv, seed, a, err)
		}
	}
	return g.winner() == 0, moves
}

// childBluffs: the chance in per cent that the stuck child bluffs. Against Gentle as it was (Slip 25, no give-up),
// a child that always doubts wins 3 to 10 games in 100, whatever it knows; one that always bluffs wins 83 to 87.
const childBluffs = 33

// Gentle is soft: over 600 games a language, the child who knows 25 in 100 everyday words wins 40 to 60 in 100,
// the child who knows 10 in 100 at least 25.
func TestGentleChild(t *testing.T) {
	const games = 600
	for _, lang := range []string{"de", "en"} {
		for _, c := range []struct{ pct, lo, hi int }{{10, 25, 100}, {25, 40, 60}} {
			won := 0
			for s := range uint64(games) {
				if w, _ := childGame(t, lang, 1, c.pct, s); w {
					won++
				}
			}
			per := 100 * won / games
			t.Logf("%s, Gentle against the child who knows %d in 100: the child wins %d of %d (%d in 100)", lang, c.pct, won, games, per)
			if per < c.lo || per > c.hi {
				t.Errorf("%s: the child who knows %d in 100 wins %d in 100, not %d to %d", lang, c.pct, per, c.lo, c.hi)
			}
		}
	}
}

// Fair and Strong play the same moves as before Gentle was made softer: 50 seeded games each against the child
// who knows 25 in 100, as one checksum a level and language.
func TestFairStrongKeepTheirMoves(t *testing.T) {
	want := map[string]string{ // as before Gentle changed (commit 16ee460b)
		"de 2": "db493cc4255fe327c2589017cef7e3d2b1c5efc7599a3f737ccbd760befbbd01",
		"de 3": "7d905020e936dabcd5f55d2e90bca7f1922915c0e7625cfa60ff29bc2c8955ee",
		"en 2": "e8134f5e6bc58c12c376e2fc5bb988a399ad7d73822a3c2f5c1c80a8311ed81e",
		"en 3": "20cd0d130ad9e13e97db9841a9daa262b577a3a68cda9692b0c44b3fb44e9b31",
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
