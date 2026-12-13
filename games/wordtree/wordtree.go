// Package wordtree holds the word structures of Word chain and Ghost: a letter tree over a word list of
// games/wordlists, the everyday words a level of the tablet uses, and a cache that builds each structure on
// first use and lets it go when no game holds it (weak pointers). It is not a game and has no line in
// games.list.
package wordtree

import (
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"
	"weak"

	"gamespaper/games/wordlists"
)

// Letters: a to z are 0 to 25; German ä, ö and ü are 26, 27 and 28. A list writes ß as ss.
const Letters = 29

// Index is the number of a letter, or -1 for a character that is no letter of the lists.
func Index(r rune) int {
	switch {
	case r >= 'a' && r <= 'z':
		return int(r - 'a')
	case r == 'ä':
		return 26
	case r == 'ö':
		return 27
	case r == 'ü':
		return 28
	}
	return -1
}

// Letter is the letter of an index.
func Letter(i int) rune {
	switch {
	case i >= 0 && i < 26:
		return rune('a' + i)
	case i == 26:
		return 'ä'
	case i == 27:
		return 'ö'
	case i == 28:
		return 'ü'
	}
	return '?'
}

// Fold is the letter that counts at the ends of a chain: ä as a, ö as o, ü as u, ß as s.
func Fold(r rune) rune {
	switch r {
	case 'ä':
		return 'a'
	case 'ö':
		return 'o'
	case 'ü':
		return 'u'
	case 'ß':
		return 's'
	}
	return r
}

// Normal is a typed word as the lists write it: small letters, ß as ss. ok is false when it holds a character
// that is no letter of the language.
func Normal(lang, w string) (string, bool) {
	w = strings.ToLower(w)
	if lang != "de" && strings.Contains(w, "ß") {
		return "", false
	}
	w = strings.ReplaceAll(w, "ß", "ss")
	if w == "" {
		return "", false
	}
	for _, r := range w {
		if i := Index(r); i < 0 || i >= 26 && lang != "de" {
			return "", false
		}
	}
	return w, true
}

// Len is the number of letters of a word.
func Len(w string) int { return utf8.RuneCountInString(w) }

// ---- Cache ----

// Cache builds a structure per language on first use. It keeps only a weak pointer: the structure lives as
// long as a game holds it, and the next game after that builds it again.
type Cache[T any] struct {
	mu    sync.Mutex
	m     map[string]weak.Pointer[T]
	build func(lang string) *T
	Built int // how many times a structure was built (tests)
}

// NewCache makes a cache with its build function.
func NewCache[T any](build func(lang string) *T) *Cache[T] {
	return &Cache[T]{m: map[string]weak.Pointer[T]{}, build: build}
}

// Get returns the structure of a language, built now when no game holds it.
func (c *Cache[T]) Get(lang string) *T {
	c.mu.Lock()
	defer c.mu.Unlock()
	if p := c.m[lang].Value(); p != nil {
		return p
	}
	p := c.build(lang)
	c.m[lang] = weak.Make(p)
	c.Built++
	return p
}

// Alive tells whether a structure of the language is still in memory (tests).
func (c *Cache[T]) Alive(lang string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.m[lang].Value() != nil
}

// ---- The lists ----

// Whole is the whole list of a language (wordlists.TileList): byte order, ß written ss.
func Whole(lang string) string { return wordlists.TileList(lang) }

// Everyday are the everyday words of a language with at least min letters (wordlists de.txt and en.txt, ß
// written ss), without a word that a rude stem catches (wordlists.Barred), sorted, each once. has, when not nil,
// keeps only the words it holds (the whole list).
func Everyday(lang string, min int, has func(string) bool) []string {
	var out []string
	for _, w := range wordlists.Words(lang, min, 40) {
		w = strings.ReplaceAll(w, "ß", "ss")
		if Len(w) < min || wordlists.Barred(lang, w) {
			continue
		}
		if _, ok := Normal(lang, w); !ok || has != nil && !has(w) {
			continue
		}
		out = append(out, w)
	}
	sort.Strings(out)
	return slices.Compact(out)
}

// ---- The letter tree ----

// Tree is a letter tree over words: node 0 is the empty row; the children of a node lie side by side, in the
// order of their letters. A tree takes about 7 bytes a node.
type Tree struct {
	first []uint32 // the first child
	kids  []uint8  // the number of children
	let   []uint8  // the letter on the way into the node
	end   []uint64 // a word ends at the node
	Words int
}

// Nodes is the number of nodes.
func (t *Tree) Nodes() int { return len(t.let) }

// Build makes the tree of the words of text (one a line, in byte order) with at least min letters.
func Build(text string, min int) *Tree {
	var buf []uint8
	var offs []uint32
	for line := range strings.SplitSeq(text, "\n") {
		if Len(line) < min {
			continue
		}
		start := len(buf)
		ok := true
		for _, r := range line {
			i := Index(r)
			if i < 0 {
				ok = false
				break
			}
			buf = append(buf, uint8(i))
		}
		if !ok {
			buf = buf[:start]
			continue
		}
		offs = append(offs, uint32(start))
	}
	offs = append(offs, uint32(len(buf)))
	return build(buf, offs)
}

// BuildWords makes the tree of sorted words.
func BuildWords(ws []string) *Tree { return Build(strings.Join(ws, "\n"), 1) }

func build(buf []uint8, offs []uint32) *Tree {
	n := len(offs) - 1
	word := func(i int) []uint8 { return buf[offs[i]:offs[i+1]] }
	t := &Tree{Words: n}
	type span struct{ lo, hi, depth int32 }
	t.first, t.kids, t.let = append(t.first, 0), append(t.kids, 0), append(t.let, 0)
	todo := []span{{0, int32(n), 0}}
	ends := []bool{false}
	for v := 0; v < len(todo); v++ {
		s := todo[v]
		lo := s.lo
		for lo < s.hi && len(word(int(lo))) == int(s.depth) {
			ends[v] = true
			lo++
		}
		t.first[v] = uint32(len(t.let))
		for lo < s.hi {
			c := word(int(lo))[s.depth]
			hi := lo + 1
			for hi < s.hi && word(int(hi))[s.depth] == c {
				hi++
			}
			t.first, t.kids, t.let = append(t.first, 0), append(t.kids, 0), append(t.let, c)
			ends = append(ends, false)
			todo = append(todo, span{lo, hi, s.depth + 1})
			t.kids[v]++
			lo = hi
		}
	}
	t.end = make([]uint64, (len(ends)+63)/64)
	for v, e := range ends {
		if e {
			t.end[v/64] |= 1 << (v % 64)
		}
	}
	t.first, t.kids, t.let = slices.Clip(t.first), slices.Clip(t.kids), slices.Clip(t.let)
	return t
}

// End tells whether a word ends at node v.
func (t *Tree) End(v int) bool { return t.end[v/64]>>(v%64)&1 == 1 }

// Kids are the first child and the number of children of v.
func (t *Tree) Kids(v int) (first, n int) { return int(t.first[v]), int(t.kids[v]) }

// Let is the letter (index) on the way into v.
func (t *Tree) Let(v int) int { return int(t.let[v]) }

// Child is the child of v by letter c, or -1.
func (t *Tree) Child(v, c int) int {
	f, n := t.Kids(v)
	for k := f; k < f+n; k++ {
		if int(t.let[k]) == c {
			return k
		}
	}
	return -1
}

// Walk is the node of a row of letters, or -1 when no word begins with it.
func (t *Tree) Walk(row string) int {
	v := 0
	for _, r := range row {
		c := Index(r)
		if c < 0 {
			return -1
		}
		if v = t.Child(v, c); v < 0 {
			return -1
		}
	}
	return v
}

// Has tells whether the tree holds the word.
func (t *Tree) Has(w string) bool {
	v := t.Walk(w)
	return v >= 0 && t.End(v)
}

// Bytes is the memory of the tree.
func (t *Tree) Bytes() int { return cap(t.first)*4 + cap(t.kids) + cap(t.let) + cap(t.end)*8 }
