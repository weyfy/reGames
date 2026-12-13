package ghost

import (
	"math/rand/v2"
	"strings"

	"gamespaper/games/wordlists"
	"gamespaper/games/wordtree"
)

// MinWord: a completed word of this many letters or more ends the round; a doubted player shows one.
const MinWord = 4

// trees: the letter trees of one language and the solved game on each.
//
// The whole tree holds every word of the whole list with four letters or more; a person may show any of them.
// The everyday tree holds the everyday words (Gentle and Fair). win marks the rows at which the player to add a
// letter wins when both play the tree out: a row wins when one of its letters makes no word and leads to a row
// that loses. A row whose every letter completes a word loses. Only words of four letters or more count, so
// both trees hold only those; a row of the everyday tree counts as a word when the whole list holds it. On the
// whole tree (Strong) both players play out only the letters the tablet may play (clean): the row they make is
// not rude and begins a word that is not rude.
type trees struct {
	lang     string
	whole    *wordtree.Tree
	win      []uint64
	day      *wordtree.Tree
	dayEnd   []uint64 // a row of the everyday tree that the whole list holds as a word
	dayWin   []uint64
	dayWords int
}

var cache = wordtree.NewCache(buildTrees)

func buildTrees(lang string) *trees {
	T := &trees{lang: lang}
	T.whole = wordtree.Build(wordtree.Whole(lang), MinWord)
	T.win = solveWhole(lang, T.whole)
	ws := wordtree.Everyday(lang, MinWord, T.whole.Has)
	T.dayWords = len(ws)
	T.day = wordtree.BuildWords(ws)
	T.dayEnd = make([]uint64, (T.day.Nodes()+63)/64)
	// The rows of the everyday tree, walked beside the whole tree.
	var walk func(v, w int)
	walk = func(v, w int) {
		if T.whole.End(w) {
			set(T.dayEnd, v)
		}
		f, n := T.day.Kids(v)
		for k := f; k < f+n; k++ {
			walk(k, T.whole.Child(w, T.day.Let(k)))
		}
	}
	walk(0, 0)
	T.dayWin = solve(T.day, func(v int) bool { return get(T.dayEnd, v) }, nil)
	return T
}

func set(b []uint64, v int)      { b[v/64] |= 1 << (v % 64) }
func get(b []uint64, v int) bool { return b[v/64]>>(v%64)&1 == 1 }

// solve: the rows at which the player to move wins; a letter may lead only to a row that legal marks (nil: to
// every row). Children come after their parent in a tree, so one pass from the last node back settles each row
// after its children.
func solve(t *wordtree.Tree, end func(int) bool, legal []uint64) []uint64 {
	win := make([]uint64, (t.Nodes()+63)/64)
	for v := t.Nodes() - 1; v >= 0; v-- {
		f, n := t.Kids(v)
		for k := f; k < f+n; k++ {
			if (legal == nil || get(legal, k)) && !end(k) && !get(win, k) {
				set(win, v)
				break
			}
		}
	}
	return win
}

// solveWhole: the solved game of the whole tree (Strong), played out over the clean rows only.
func solveWhole(lang string, t *wordtree.Tree) []uint64 { return solve(t, t.End, cleanRows(lang, t)) }

// cleanRows: the rows of t a letter may lead to, as decide plays: the row is not rude, and a word that is not
// rude begins with it.
func cleanRows(lang string, t *wordtree.Tree) []uint64 {
	out := make([]uint64, (t.Nodes()+63)/64)
	var row []rune
	var walk func(v int, hit bool) bool // a word that is not rude begins with the row of v
	walk = func(v int, hit bool) bool {
		isRude := false
		if v > 0 {
			isRude, hit = rudeRow(lang, string(row), hit)
		}
		below := t.End(v) && !isRude
		f, n := t.Kids(v)
		for k := f; k < f+n; k++ {
			row = append(row, wordtree.Letter(t.Let(k)))
			if walk(k, hit) {
				below = true
			}
			row = row[:len(row)-1]
		}
		if below && !isRude {
			set(out, v)
		}
		return below
	}
	walk(0, false)
	return out
}

// Bytes: the memory of both trees and their solved games.
func (T *trees) Bytes() int {
	return T.whole.Bytes() + T.day.Bytes() + 8*(cap(T.win)+cap(T.dayWin)+cap(T.dayEnd))
}

// rude: a row or word a stem of the rude list catches (wordlists.Barred), or a word of the deny list itself
// (wordlists.Denied): no list holds such a word, but it may begin a longer one, and then it is a row the tablet
// must not make. A test sets another to hold the caps.
var rude = func(lang, w string) bool { return wordlists.Barred(lang, w) || wordlists.Denied(lang, w) }

// rudeRow is rude for the rows of a tree walked letter by letter (wordlists.BarredStep): hit tells whether a stem
// caught the row less its last letter, and it gives that for row. A test that sets rude sets this too.
var rudeRow = func(lang, row string, hit bool) (bool, bool) {
	barred, hit := wordlists.BarredStep(lang, row, hit)
	return barred || wordlists.Denied(lang, row), hit
}

// Look is the most words the tablet reads under one row to find a word that is not rude. A move reads under at
// most Letters+2 rows, so at most MoveCap words (a test holds it).
const (
	Look    = 400
	MoveCap = (wordtree.Letters + 2) * Look
)

// cleanWord: a word of t under node v (whose row is row) that no rude stem catches, or "", and the words it read:
// at most Look, the shorter ones first along each branch; rnd, when not nil, starts at a random branch.
func cleanWord(lang string, t *wordtree.Tree, v int, row string, rnd *rand.Rand) (string, int) {
	looked := 0
	var b strings.Builder
	b.WriteString(row)
	var dfs func(v int) string
	dfs = func(v int) string {
		if t.End(v) {
			looked++
			if w := b.String(); !rude(lang, w) {
				return w
			}
		}
		f, n := t.Kids(v)
		at := 0
		if rnd != nil && n > 1 {
			at = rnd.IntN(n)
		}
		for i := range n {
			if looked >= Look {
				return ""
			}
			k := f + (at+i)%n
			keep := b.Len()
			b.WriteRune(wordtree.Letter(t.Let(k)))
			if w := dfs(k); w != "" {
				return w
			}
			s := b.String()[:keep]
			b.Reset()
			b.WriteString(s)
		}
		return ""
	}
	w := dfs(v)
	return w, looked
}

// Shows gives a word of the whole list that begins with row and is not rude, or "" when none: for the
// helper's random players and the tests.
func Shows(lang, row string) string {
	T := cache.Get(lang)
	v := T.whole.Walk(row)
	if v < 0 {
		return ""
	}
	w, _ := cleanWord(lang, T.whole, v, row, nil)
	return w
}
