package logicgrid

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"gamespaper/kit"
)

// whole: a board of a world with all four groups and all five words, the answer item x with item x.
func whole(w int) *board {
	groups := []int{0, 1, 2, 3}
	wordsOf := make([][]int, 4)
	has := make([][]int, 4)
	for g := range wordsOf {
		wordsOf[g] = []int{0, 1, 2, 3, 4}
		has[g] = []int{0, 1, 2, 3, 4}
	}
	return newBoard(w, groups, wordsOf, has, nil)
}

// every: every sentence of a pattern a board can say, true or not.
func every(b *board, kind int) []clue {
	var out []clue
	var items []el
	for g := 0; g < b.n; g++ {
		for i := 0; i < b.k; i++ {
			items = append(items, el{g, i})
		}
	}
	for _, x := range items {
		for _, y := range items {
			switch kind {
			case kIs, kNot:
				if x.G != y.G && y.G != 0 {
					out = append(out, clue{Kind: kind, It: []el{x, y}})
				}
			case kEither:
				for _, z := range items {
					if x.G != y.G && y.G == z.G && y.I != z.I {
						out = append(out, clue{Kind: kind, It: []el{x, y, z}})
					}
				}
			case kPair:
				if x.G != 0 || y.G != 0 || x.I == y.I {
					continue
				}
				for _, a := range items {
					for _, c := range items {
						if a.G != 0 && c.G != 0 && a != c {
							out = append(out, clue{Kind: kind, It: []el{x, y, a, c}})
						}
					}
				}
			case kExact:
				for d := -(b.k - 1); d < b.k; d++ {
					if c := (clue{Kind: kind, It: []el{x, y}, D: d}); d != 0 && b.valid(c) {
						out = append(out, c)
					}
				}
			default:
				if c := (clue{Kind: kind, It: []el{x, y}}); b.valid(c) {
					out = append(out, c)
				}
			}
		}
	}
	return out
}

var (
	aBeforeVowel  = regexp.MustCompile(`(?i)\ba [aeiou]`)
	anBeforeOther = regexp.MustCompile(`(?i)\ban [^aeiou]`)
)

// tidy: what is wrong with a sentence's words, or "".
func tidy(s string) string {
	switch {
	case strings.ContainsAny(s, "%!()") || strings.Contains(s, "EXTRA") || strings.Contains(s, "MISSING"):
		return "a placeholder is left"
	case len(strings.Fields(s)) > 20:
		return "more than 20 words"
	case strings.Contains(s, "  ") || strings.TrimSpace(s) != s:
		return "a double space"
	case aBeforeVowel.MatchString(s) || anBeforeOther.MatchString(s):
		return "a wrong a or an"
	case strings.Contains(strings.ToLower(s), "the the") || strings.Contains(s, " the a ") || strings.Contains(s, " the an "):
		return "a doubled article"
	}
	return ""
}

// TestEverySentence renders every pattern with every word of every world (the whole world on one board) and checks
// its words: no placeholder left, at most 20 words, "a" and "an" right, a capital first and one full stop at the
// end, and no two different sentences with the same words. The claims of the hints (what a mark says) and the
// names in them are checked the same way, and each claim names one cell only. SENTENCES_SHOW=1 prints 50
// sentences of each pattern, drawn at random over the worlds.
func TestEverySentence(t *testing.T) {
	seen := map[string]bool{}
	byKind := make([][]string, kindCount)
	total, fails := 0, 0
	for w := range worlds {
		b := whole(w)
		for kind := range kindCount {
			for _, c := range every(b, kind) {
				s := b.sentence(c)
				if bad := tidy(s); bad != "" {
					if fails++; fails < 30 {
						t.Errorf("%s: %s: %q", worlds[w].Name, bad, s)
					}
					continue
				}
				if s[:1] != strings.ToUpper(s[:1]) || !strings.HasSuffix(s, ".") || strings.Count(s, ".") != 1 {
					t.Fatalf("%s: %q", worlds[w].Name, s)
				}
				if seen[s] {
					t.Fatalf("%s: two sentences say %q", worlds[w].Name, s)
				}
				seen[s] = true
				byKind[kind] = append(byKind[kind], s)
				total++
			}
		}
		claims, names := map[string]int{}, map[string]el{}
		for c := 0; c < b.ncell; c++ {
			for _, m := range []int8{cross, tick} {
				s := b.claim(c, m)
				if bad := tidy(s); bad != "" {
					t.Fatalf("%s: %s: %q", worlds[w].Name, bad, s)
				}
				if _, twice := claims[s]; twice {
					t.Fatalf("%s: two cells claim %q", worlds[w].Name, s)
				}
				claims[s] = c
			}
		}
		for g := 0; g < b.n; g++ {
			for i := 0; i < b.k; i++ {
				s := b.np(el{g, i})
				if _, twice := names[s]; twice || tidy(s) != "" {
					t.Fatalf("%s: the name %q", worlds[w].Name, s)
				}
				names[s] = el{g, i}
			}
		}
	}
	for kind, all := range byKind {
		if len(all) == 0 {
			t.Fatalf("no sentence of pattern %q", kindNames[kind])
		}
	}
	t.Logf("%d sentences checked, %d wrong", total, fails)
	if os.Getenv("SENTENCES_SHOW") == "1" {
		rnd := kit.Rand(23, 23)
		for kind, all := range byKind {
			fmt.Printf("== %s (%d)\n", kindNames[kind], len(all))
			for range 50 {
				fmt.Println(all[rnd.IntN(len(all))])
			}
		}
	}
}
