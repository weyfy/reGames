package wordsearch

import (
	"math/rand/v2"
	"slices"
	"strings"
	"sync"

	"gamespaper/games/wordlists"
	"gamespaper/games/wordtree"
)

// A level: the size of the square, the number of words, their lengths, the directions they run in, and whether
// two words may share a letter.
type level struct {
	size, words, minLen, maxLen int
	dirs                        []int
	share                       bool
}

// The eight directions: right, down, down right, down left, then the four the other way.
var steps = [8][2]int{{1, 0}, {0, 1}, {1, 1}, {-1, 1}, {-1, 0}, {0, -1}, {-1, -1}, {1, -1}}

var levels = [4]level{
	{},
	{size: 8, words: 8, minLen: 4, maxLen: 7, dirs: []int{0, 1}},
	{size: 10, words: 10, minLen: 4, maxLen: 9, dirs: []int{0, 1, 2, 3}},
	{size: 12, words: 14, minLen: 4, maxLen: 11, dirs: []int{0, 1, 2, 3, 4, 5, 6, 7}, share: true},
}

// Levels: Gentle, Fair, Strong.
const Levels = 3

// pool: the words a puzzle takes from, per language: the everyday words (wordlists de.txt and en.txt, ß written
// ss) of 4 to 11 letters, without a word that reads the same both ways and without a word that holds a rude stem
// anywhere (strict: also where the allow list would let it pass). byLen: every everyday word of a length, the
// words no square may show unless it lists them.
type pool struct {
	words []string
	byLen map[int]map[string]bool
	stems map[string]bool // every rude stem, ß written ss
	long  int             // the longest stem or deny word in letters
	lang  string
}

var (
	poolMu sync.Mutex
	pools  = map[string]*pool{}
)

func poolOf(lang string) *pool {
	poolMu.Lock()
	defer poolMu.Unlock()
	if p := pools[lang]; p != nil {
		return p
	}
	p := &pool{byLen: map[int]map[string]bool{}, stems: map[string]bool{}, lang: lang}
	for _, s := range wordlists.Stems(lang) {
		t := strings.ReplaceAll(s.Text, "ß", "ss")
		p.stems[t] = true
		p.long = max(p.long, wordtree.Len(t))
	}
	for _, w := range wordlists.Deny(lang) {
		p.long = max(p.long, wordtree.Len(strings.ReplaceAll(w, "ß", "ss")))
	}
	for _, w := range wordlists.Words(lang, 2, 40) {
		w, ok := wordtree.Normal(lang, w)
		if !ok {
			continue
		}
		n := wordtree.Len(w)
		if p.byLen[n] == nil {
			p.byLen[n] = map[string]bool{}
		}
		p.byLen[n][w] = true
		if n < 4 || n > 11 || reads(w) == w || p.holdsStem([]rune(w)) || p.holdsDenied(w) || wordlists.Barred(lang, w) {
			continue
		}
		p.words = append(p.words, w)
	}
	slices.Sort(p.words)
	p.words = slices.Compact(p.words)
	pools[lang] = p
	return p
}

// reads: a word backwards.
func reads(w string) string {
	r := []rune(w)
	slices.Reverse(r)
	return string(r)
}

// holdsStem: a rude stem stands somewhere in the letters.
func (p *pool) holdsStem(rs []rune) bool {
	for i := range rs {
		for j := i + 1; j <= len(rs) && j-i <= p.long; j++ {
			if p.stems[string(rs[i:j])] {
				return true
			}
		}
	}
	return false
}

// holdsDenied: a deny word stands somewhere in the letters, either way; check would refuse every square with it.
func (p *pool) holdsDenied(w string) bool {
	for _, rs := range [][]rune{[]rune(w), []rune(reads(w))} {
		for i := range rs {
			for j := i + 3; j <= len(rs) && j-i <= p.long; j++ {
				if wordlists.Denied(p.lang, string(rs[i:j])) {
					return true
				}
			}
		}
	}
	return false
}

// A place: where a word stands: its first cell, its direction and its length.
type place struct{ at, dir, n int }

func (pl place) cells(size int) []int {
	out := make([]int, pl.n)
	x, y := pl.at%size, pl.at/size
	for i := range out {
		out[i] = y*size + x
		x += steps[pl.dir][0]
		y += steps[pl.dir][1]
	}
	return out
}

// fits: the place lies inside the square.
func fits(size, x, y, dir, n int) bool {
	ex, ey := x+steps[dir][0]*(n-1), y+steps[dir][1]*(n-1)
	return ex >= 0 && ex < size && ey >= 0 && ey < size
}

// fill letters: a to z, German also ä, ö and ü (rarer).
func fillLetters(lang string) []rune {
	var out []rune
	for c := 'a'; c <= 'z'; c++ {
		out = append(out, c, c, c)
	}
	if lang == "de" {
		out = append(out, 'ä', 'ö', 'ü')
	}
	return out
}

// Tries: puzzles a search makes at most before it takes the best it has (a test shows none is needed).
const Tries = 400

// make: a square of a level with its words: every listed word stands in it exactly once, no other everyday word
// of a listed length stands in it, and no rude stem stands in it in any of the eight directions.
func generate(lang string, lv int, rnd *rand.Rand) (grid []rune, words []string, places []place, ok bool) {
	p, L := poolOf(lang), levels[lv]
	fill := fillLetters(lang)
	for range Tries {
		grid, words, places = layOut(p, L, rnd)
		if len(words) < L.words {
			continue
		}
		free := make([]bool, len(grid))
		for i, c := range grid {
			free[i] = c == 0
		}
		for i := range grid {
			if free[i] {
				grid[i] = fill[rnd.IntN(len(fill))]
			}
		}
		// Bad windows over fill letters get new fill letters; a bad window of word letters alone starts again.
		for range 60 {
			bad, fixable := check(p, L.size, grid, words, places, free)
			if len(bad) == 0 {
				return grid, words, places, true
			}
			if !fixable {
				break
			}
			for _, i := range bad {
				grid[i] = fill[rnd.IntN(len(fill))]
			}
		}
	}
	return nil, nil, nil, false
}

// layOut: words placed at random, longest first; cells without a word are 0.
func layOut(p *pool, L level, rnd *rand.Rand) ([]rune, []string, []place) {
	n := L.size
	grid := make([]rune, n*n)
	var words []string
	var places []place
	var cands []string
	for _, w := range p.words {
		if k := wordtree.Len(w); k >= L.minLen && k <= L.maxLen {
			cands = append(cands, w)
		}
	}
	rnd.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
	if len(cands) > 6*L.words {
		cands = cands[:6*L.words]
	}
	slices.SortStableFunc(cands, func(a, b string) int { return wordtree.Len(b) - wordtree.Len(a) })
	for _, w := range cands {
		if len(words) == L.words {
			break
		}
		if inside(words, w) {
			continue
		}
		rs := []rune(w)
		for range 80 {
			dir := L.dirs[rnd.IntN(len(L.dirs))]
			x, y := rnd.IntN(n), rnd.IntN(n)
			if !fits(n, x, y, dir, len(rs)) {
				continue
			}
			pl := place{y*n + x, dir, len(rs)}
			cs := pl.cells(n)
			ok, shared := true, 0
			for i, c := range cs {
				if grid[c] != 0 {
					if !L.share || grid[c] != rs[i] {
						ok = false
						break
					}
					shared++
				}
			}
			if !ok || shared == len(cs) {
				continue
			}
			for i, c := range cs {
				grid[c] = rs[i]
			}
			words = append(words, w)
			places = append(places, pl)
			break
		}
	}
	return grid, words, places
}

// inside: w holds a listed word or a listed word holds w, either way round.
func inside(words []string, w string) bool {
	b := reads(w)
	for _, x := range words {
		if strings.Contains(x, w) || strings.Contains(w, x) || strings.Contains(x, b) || strings.Contains(b, x) {
			return true
		}
	}
	return false
}

// check: the cells of each bad window: a rude stem, an everyday word of a listed length that is not listed, a
// listed word away from its place. fixable is false when a bad window has no fill cell.
func check(p *pool, n int, grid []rune, words []string, places []place, free []bool) (bad []int, fixable bool) {
	lens := map[int]bool{}
	at := map[string]place{}
	for i, w := range words {
		lens[wordtree.Len(w)] = true
		at[w] = places[i]
	}
	fixable = true
	mark := map[int]bool{}
	longest := max(p.long, levels[Levels].maxLen)
	buf := make([]rune, 0, n)
	for start := range grid {
		x0, y0 := start%n, start/n
		for dir := range 8 {
			buf = buf[:0]
			var cells []int
			x, y := x0, y0
			for k := 1; k <= longest && x >= 0 && x < n && y >= 0 && y < n; k++ {
				buf = append(buf, grid[y*n+x])
				cells = append(cells, y*n+x)
				x += steps[dir][0]
				y += steps[dir][1]
				if k < 3 {
					continue
				}
				s := string(buf)
				wrong := p.stems[s] || wordlists.Denied(p.lang, s) // a deny word reads in no row, column or diagonal, either way
				if !wrong && lens[k] {
					if pl, ok := at[s]; ok {
						wrong = pl != place{start, dir, k}
					} else {
						wrong = p.byLen[k][s]
					}
				}
				if !wrong {
					continue
				}
				any := false
				for _, c := range cells {
					if free[c] {
						mark[c], any = true, true
					}
				}
				if !any {
					fixable = false
				}
			}
		}
	}
	for c := range mark {
		bad = append(bad, c)
	}
	slices.Sort(bad)
	if len(bad) == 0 && !fixable {
		bad = []int{-1}
	}
	return bad, fixable
}
