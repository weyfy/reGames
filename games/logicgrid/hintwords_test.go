package logicgrid

import (
	"runtime"
	"strings"
	"sync"
	"testing"

	"gamespaper/kit"
)

// wordSeeds: the puzzles a level TestHintWords plays by hints.
const wordSeeds = 500

// TestLastHintWords: the hint of last resort (no step found: not reached in play, so forced here by taking the
// what-if depths away) keeps to the same bounds in every world: at most 3 sentences of at most 20 words, the
// answer's mark for the cell, and the puzzle is finished by such hints alone.
func TestLastHintWords(t *testing.T) {
	keep := hintDepths
	hintDepths = nil
	defer func() { hintDepths = keep }()
	seen, longest := map[*world]bool{}, 0
	for s := 0; len(seen) < len(worlds) && s < 400; s++ {
		b, _, err := generate(kit.Rand(uint64(s+1), 23), levels[s%len(levels)])
		if err != nil {
			t.Fatal(err)
		}
		seen[b.w] = true
		g := fresh(b, levels[s%len(levels)], "")
		for range b.ncell + 1 {
			if g.Solved() {
				break
			}
			i, m, why := g.nextHint()
			if !strings.HasPrefix(why, "No short step shows this cell from here. The answer says ") {
				t.Fatalf("seed %d: not the last hint: %q", s+1, why)
			}
			if m != g.sol[i] || g.Marks[i] == m {
				t.Fatalf("seed %d: cell %d gets %d, the answer %d, the mark %d", s+1, i, m, g.sol[i], g.Marks[i])
			}
			sents := strings.SplitAfter(why, ". ")
			if len(sents) > 3 {
				t.Fatalf("seed %d: %d sentences: %q", s+1, len(sents), why)
			}
			for _, sn := range sents {
				k := len(strings.Fields(sn))
				longest = max(longest, k)
				if k > 20 {
					t.Fatalf("seed %d: a sentence of %d words: %q", s+1, k, sn)
				}
			}
			if err := g.Act([]byte(`{"hint":true}`)); err != nil {
				t.Fatal(err)
			}
		}
		if !g.Solved() {
			t.Fatalf("seed %d: the last hints did not finish the puzzle", s+1)
		}
	}
	t.Logf("the last hint in %d worlds: longest sentence %d words", len(seen), longest)
	if len(seen) != len(worlds) {
		t.Fatalf("%d worlds of %d", len(seen), len(worlds))
	}
}

// TestHintWords: every hint of wordSeeds puzzles a level, played from the empty grid by hints only, in all eight
// worlds: at most 3 sentences, each of at most 20 words. The log names the longest sentence of each level.
func TestHintWords(t *testing.T) {
	for _, level := range levels {
		t.Run(level, func(t *testing.T) {
			type found struct {
				words, sents int
				long, why    string
				world        *world
			}
			out := make([]found, wordSeeds)
			var wg sync.WaitGroup
			next := make(chan int)
			for range 4 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for s := range next {
						b, _, err := generate(kit.Rand(uint64(s+1), 23), level)
						if err != nil {
							panic(err)
						}
						g := fresh(b, level, "")
						f := found{world: b.w}
						for range b.ncell + 1 {
							if g.Solved() {
								break
							}
							_, _, why := g.nextHint()
							if err := g.Act([]byte(`{"hint":true}`)); err != nil {
								panic(err)
							}
							sents := strings.SplitAfter(why, ". ")
							if len(sents) > f.sents {
								f.sents = len(sents)
							}
							for _, sn := range sents {
								if n := len(strings.Fields(sn)); n > f.words {
									f.words, f.long, f.why = n, sn, why
								}
							}
						}
						if !g.Solved() {
							panic("the hints did not finish a puzzle")
						}
						out[s] = f
					}
				}()
			}
			for s := range wordSeeds {
				next <- s
			}
			close(next)
			wg.Wait()
			runtime.GC()
			best, sents, seen := found{}, 0, map[*world]bool{}
			for _, f := range out {
				seen[f.world] = true
				sents = max(sents, f.sents)
				if f.words > best.words {
					best = f
				}
			}
			t.Logf("%s: longest sentence %d words (%q, in %q); most sentences %d; worlds %d",
				level, best.words, best.long, best.why, sents, len(seen))
			if len(seen) != len(worlds) {
				t.Errorf("%s: %d worlds of %d", level, len(seen), len(worlds))
			}
			if best.words > 20 || sents > 3 {
				t.Errorf("%s: a sentence of %d words or a hint of %d sentences", level, best.words, sents)
			}
		})
	}
}

// TestLineWordsPlain (review AT, N4): a line full of crosses reads "no <noun> is left for <item>", in every group
// of every world. A noun that makes a saying there is not taken: "no time is left for the cow" reads as being
// late, "no room is left" as being full. The rows of times are hours ("no hour is left for the cow"). The log holds
// one such clause per group, to read.
func TestLineWordsPlain(t *testing.T) {
	saying := map[string]bool{"time": true, "room": true, "space": true, "way": true, "chance": true, "hope": true}
	for _, w := range worlds {
		var reads []string
		for g := 1; g < len(w.Groups); g++ {
			noun := w.Groups[g].Noun
			if saying[noun] {
				t.Errorf("%s: the group of %s is called %q: \"no %s is left for ...\" reads as a saying", w.Name,
					w.Groups[g].Words[0].Label, noun, noun)
			}
			reads = append(reads, "no "+noun+" is left for the "+w.Groups[0].Words[0].Label)
		}
		t.Logf("%s: %s", w.Name, strings.Join(reads, "; "))
	}
}
