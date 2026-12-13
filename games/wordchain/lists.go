package wordchain

import (
	"math/rand/v2"
	"sort"
	"strings"

	"gamespaper/games/wordlists"
	"gamespaper/games/wordtree"
	"gamespaper/kit"
)

// MinLen is the fewest letters of a word in the chain.
const MinLen = 3

// lists: the words of one language. The whole list is the list a person may type (wordlists.TileList, words of
// three letters and more); the everyday words are the ones Gentle and Fair know. Each list is ordered by the
// folded first and last letter, so the tablet finds the words of a letter at once.
type lists struct {
	lang  string
	text  string   // the whole list as the program holds it
	start []uint32 // where word i begins in text
	size  []uint8  // its bytes
	whole pairs
	every pairs
	day   []string // the everyday words, sorted
}

// pairs: the numbers of the words of a list, by folded first letter, then last letter.
type pairs struct {
	ids []uint32
	at  [26*26 + 1]uint32 // the words of pair (f, l) are ids[at[f*26+l]:at[f*26+l+1]]
	n   [26]int           // words per first letter
}

func (p *pairs) of(f, l int) []uint32 { return p.ids[p.at[f*26+l]:p.at[f*26+l+1]] }

// from: the words with first letter f.
func (p *pairs) from(f int) []uint32 { return p.ids[p.at[f*26]:p.at[f*26+26]] }

func (p *pairs) fill(n int, ends func(i int) (int, int)) {
	count := make([]uint32, 26*26)
	for i := range n {
		f, l := ends(i)
		count[f*26+l]++
	}
	for k := range count {
		p.at[k+1] = p.at[k] + count[k]
	}
	p.ids = make([]uint32, n)
	next := p.at
	for i := range n {
		f, l := ends(i)
		p.ids[next[f*26+l]] = uint32(i)
		next[f*26+l]++
	}
	for f := range 26 {
		p.n[f] = int(p.at[f*26+26] - p.at[f*26])
	}
}

var cache = wordtree.NewCache(buildLists)

func buildLists(lang string) *lists {
	L := &lists{lang: lang, text: wordtree.Whole(lang)}
	pos := 0
	for pos < len(L.text) {
		end := strings.IndexByte(L.text[pos:], '\n')
		if end < 0 {
			end = len(L.text) - pos
		}
		w := L.text[pos : pos+end]
		if wordtree.Len(w) >= MinLen && end < 256 {
			L.start = append(L.start, uint32(pos))
			L.size = append(L.size, uint8(end))
		}
		pos += end + 1
	}
	L.whole.fill(len(L.start), func(i int) (int, int) { return ends(L.word(i)) })
	L.day = wordtree.Everyday(lang, MinLen, L.has)
	L.every.fill(len(L.day), func(i int) (int, int) { return ends(L.day[i]) })
	return L
}

func (L *lists) word(i int) string { s := L.start[i]; return L.text[s : s+uint32(L.size[i])] }

// has tells whether the whole list holds w.
func (L *lists) has(w string) bool {
	i := sort.Search(len(L.start), func(i int) bool { return L.word(i) >= w })
	return i < len(L.start) && L.word(i) == w
}

func (L *lists) everyday(w string) bool {
	i := sort.SearchStrings(L.day, w)
	return i < len(L.day) && L.day[i] == w
}

// Bytes: the memory of the structures, not counting the list's text, which lies in the program file.
func (L *lists) Bytes() int {
	n := cap(L.start)*4 + cap(L.size) + cap(L.whole.ids)*4 + cap(L.every.ids)*4 + len(L.whole.at)*8 // both index arrays
	for _, w := range L.day {
		n += 16 + len(w)
	}
	return n
}

// first and last: the folded letters at the ends of a word, 0 to 25.
func first(w string) int {
	for _, r := range w {
		return wordtree.Index(wordtree.Fold(r))
	}
	return 0
}

func last(w string) int {
	r := []rune(w)
	if len(r) == 0 {
		return 0
	}
	return wordtree.Index(wordtree.Fold(r[len(r)-1]))
}

func ends(w string) (int, int) { return first(w), last(w) }

// rude: a word a stem of the rude list catches (wordlists.Barred). The tablet never enters one. A test sets
// another to hold the cap.
var rude = func(lang, w string) bool { return wordlists.Barred(lang, w) }

// ---- The tablet ----

// Caps: the most words the tablet looks at in one turn, whatever the level (a test holds it).
const (
	Cap         = 4000
	GentleMin   = 4 // Gentle gives up when fewer unused everyday words begin with its letter
	GentleQuits = 5 // the chance in per cent that Gentle gives up a turn early, so a child wins about half the games
)

// gentleHard: the chance in per cent that Gentle leaves the hardest letter, by language; else it leaves the
// easiest. A simulated child who knows a quarter of the everyday words wins about half its games against Gentle
// (TestGentleChild); English needs fewer hard letters for that.
var gentleHard = map[string]int{"de": 20, "en": 10}

// move is the tablet's word for need, or "" when it gives up; looked is the number of words it looked at.
func (L *lists) move(level, need int, used map[string]bool, rnd *rand.Rand) (word string, looked int) {
	if level >= 3 {
		return L.strong(need, used, rnd)
	}
	ids := L.every.from(need)
	left := len(ids)
	for w := range used {
		if first(w) == need && L.everyday(w) {
			left--
		}
	}
	if left <= 0 || level <= 1 && left < GentleMin {
		return "", 0
	}
	if level <= 1 {
		if rnd.IntN(100) < GentleQuits {
			return "", 0
		}
		return L.gentle(need, used, rnd.IntN(100) < gentleHard[L.lang], rnd)
	}
	at := rnd.IntN(len(ids))
	for k := range ids {
		if looked >= Cap {
			break
		}
		w := L.day[ids[(at+k)%len(ids)]]
		looked++
		if !used[w] {
			return w, looked
		}
	}
	return "", looked
}

// gentle: an everyday word whose last letter begins the most unused everyday words (hard: the fewest), so a
// child mostly gets a letter with many words.
func (L *lists) gentle(need int, used map[string]bool, hard bool, rnd *rand.Rand) (string, int) {
	var usedFrom [26]int
	for w := range used {
		if L.everyday(w) {
			usedFrom[first(w)]++
		}
	}
	type cand struct{ l, left, tie int }
	var cs []cand
	for l := range 26 {
		if len(L.every.of(need, l)) == 0 {
			continue
		}
		left := L.every.n[l] - usedFrom[l]
		if l == need {
			left--
		}
		cs = append(cs, cand{l, left, rnd.IntN(1 << 20)})
	}
	sort.Slice(cs, func(i, j int) bool {
		if cs[i].left != cs[j].left {
			return (cs[i].left < cs[j].left) == hard
		}
		return cs[i].tie < cs[j].tie
	})
	looked := 0
	for _, c := range cs {
		ids := L.every.of(need, c.l)
		at := rnd.IntN(len(ids))
		for k := range ids {
			if looked >= Cap {
				return "", looked
			}
			looked++
			if w := L.day[ids[(at+k)%len(ids)]]; !used[w] {
				return w, looked
			}
		}
	}
	return "", looked
}

// strong: the word of the whole list whose last letter leaves the fewest unused words of the whole list.
func (L *lists) strong(need int, used map[string]bool, rnd *rand.Rand) (string, int) {
	var usedFrom [26]int
	for w := range used {
		usedFrom[first(w)]++
	}
	type cand struct{ l, left, tie int }
	var cs []cand
	for l := range 26 {
		if len(L.whole.of(need, l)) == 0 {
			continue
		}
		left := L.whole.n[l] - usedFrom[l]
		if l == need {
			left-- // the word itself begins with that letter too
		}
		cs = append(cs, cand{l, left, rnd.IntN(1 << 20)})
	}
	sort.Slice(cs, func(i, j int) bool {
		if cs[i].left != cs[j].left {
			return cs[i].left < cs[j].left
		}
		return cs[i].tie < cs[j].tie
	})
	looked := 0
	for _, c := range cs {
		ids := L.whole.of(need, c.l)
		at := rnd.IntN(len(ids))
		for k := range ids {
			if looked >= Cap {
				return "", looked
			}
			looked++
			w := L.word(int(ids[(at+k)%len(ids)]))
			if !used[w] && !rude(L.lang, w) {
				return w, looked
			}
		}
	}
	return "", looked
}

// fits: up to three unused words for need: everyday words first, then the whole list; never a rude word.
func (L *lists) fits(need int, used map[string]bool, rnd *rand.Rand) []string {
	var out []string
	pick := func(word func(i int) string, ids []uint32) {
		if len(ids) == 0 {
			return
		}
		at := rnd.IntN(len(ids))
		for k := 0; k < len(ids) && k < Cap && len(out) < 3; k++ {
			w := word(int(ids[(at+k)%len(ids)]))
			if !used[w] && !rude(L.lang, w) && !contains(out, w) {
				out = append(out, w)
			}
		}
	}
	pick(func(i int) string { return L.day[i] }, L.every.from(need))
	if len(out) < 3 {
		pick(L.word, L.whole.from(need))
	}
	sort.Strings(out)
	return out
}

func contains(ws []string, w string) bool {
	for _, x := range ws {
		if x == w {
			return true
		}
	}
	return false
}

// draw: the first word of a round, an everyday word whose last letter begins at least 40 everyday words.
func (L *lists) draw(rnd *rand.Rand) string {
	for range 1000 {
		w := L.day[rnd.IntN(len(L.day))]
		if L.every.n[last(w)] >= 40 && wordtree.Len(w) >= 4 {
			return w
		}
	}
	return L.day[0]
}

// Fits gives up to three unused words of the list for the letter need ("a" to "z"), for the helper's random
// players and the tests.
func Fits(lang, need string, used []string, seed uint64) []string {
	if len(need) != 1 || need[0] < 'a' || need[0] > 'z' {
		return nil
	}
	m := make(map[string]bool, len(used))
	for _, w := range used {
		m[w] = true
	}
	return cache.Get(lang).fits(int(need[0]-'a'), m, kit.Rand(seed, 7))
}
