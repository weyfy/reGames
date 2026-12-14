package gamebook

import (
	"encoding/json"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"gamespaper/kit"
)

// The save holds no story state: only the way the reader took. Load replays the path from the start, step by
// step, as the engine would show it, so a save can never put the reader where the story does not lead.

const (
	maxPath  = 2000 // choices in one reading; a book without loops (check 5) has far fewer
	maxNames = 4
	maxName  = 12 // runes of a name, as the helper's names
	maxReads = 999999999
)

// keep: what stays of one book across readings: the endings found and the kind each was found as, per chapter
// the way that first led to its start (from the beginning), so a bookmark starts the chapter with the pack of
// that first reading, and the count of readings begun, so two readings of the same way save differently.
type keep struct {
	Stamp string         `json:"stamp"`
	Found []int          `json:"found"`
	Kinds map[int]string `json:"kinds"` // ending number to its kind; a save without it (an old one) loads
	Marks map[int][]int  `json:"marks"`
	Reads int            `json:"reads"` // raised by a reading again, a bookmark's start and New; a save without it loads as 0
}

func newKeep(stamp string) *keep {
	return &keep{Stamp: stamp, Found: []int{}, Kinds: map[int]string{}, Marks: map[int][]int{}}
}

// read counts one more reading begun.
func (k *keep) read() {
	if k.Reads < maxReads {
		k.Reads++
	}
}

type save struct {
	Book  string           `json:"book"`
	Stamp string           `json:"stamp"`
	Lang  string           `json:"lang"`
	From  int              `json:"from"`          // the chapter the reading started in (the start passage's for the beginning)
	Path  []int            `json:"path"`          // the choices taken since, each an index into its passage's choices
	Names []string         `json:"names"`         // empty: only me; 2 to 4: they take turns
	Turn  int              `json:"turn"`          // who chooses next, an index into Names
	Ask   bool             `json:"ask,omitempty"` // made with the defaults and nothing done since: the page asks first
	Keep  map[string]*keep `json:"keep"`          // per book
}

// beginChapter: the chapter of the start passage, 0 when it opens none. A reading from there starts at the start.
func (b *Book) beginChapter() int {
	if p := b.Passage(b.start); p != nil && p.HasChapter {
		return p.Chapter
	}
	return 0
}

// replay walks from the start along path and gives every node on the way (the start first). A choice the page
// would not show, or a fault of the book, refuses the whole path.
func (b *Book) replay(path []int) ([]node, error) {
	n, err := b.begin()
	if err != nil {
		return nil, kit.Errorf("the book cannot start")
	}
	nodes := []node{n}
	for _, i := range path {
		if !slices.Contains(b.shown(n.p, n.st), i) {
			return nil, kit.Errorf("the saved way takes a choice the book does not show")
		}
		if n, err = b.step(n, i); err != nil {
			return nil, kit.Errorf("the saved way takes a choice the book does not show")
		}
		nodes = append(nodes, n)
	}
	return nodes, nil
}

// okName: a name of one who chooses: 1 to 12 letters, no control characters, no space at either end.
func okName(s string) bool {
	if s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > maxName || strings.TrimSpace(s) != s {
		return false
	}
	for _, r := range s {
		if unicode.Is(unicode.Cc, r) || unicode.Is(unicode.Cf, r) {
			return false
		}
	}
	return true
}

func okNames(names []string) error {
	if len(names) == 1 || len(names) > maxNames {
		return kit.Errorf("two to four names take turns")
	}
	for _, n := range names {
		if !okName(n) {
			return kit.Errorf("a name is 1 to 12 letters")
		}
	}
	return nil
}

// cleanKeep checks what a save or the start sheet brings of each book. Unknown books and endings are dropped, and
// an ending found as another kind than the book now gives it (its way changed): a number that is still an ending
// of the same kind stays. A mark must replay to a start of its chapter. With strict, a bad mark or count of a book
// whose way did not change refuses the whole save; else it is dropped. Marks of a changed book are dropped.
func cleanKeep(in map[string]*keep, lang string, strict bool) (map[string]*keep, error) {
	out := map[string]*keep{}
	for id, k := range in {
		v := volAt[id]
		if v == nil || k == nil {
			continue
		}
		b := v.langs[lang]
		c := newKeep(v.stamp)
		for _, e := range k.Found {
			p := b.Passage(e)
			if p == nil || p.End == "" || slices.Contains(c.Found, e) {
				continue
			}
			if was, ok := k.Kinds[e]; ok && was != p.End {
				continue
			}
			c.Found = append(c.Found, e)
			c.Kinds[e] = p.End
		}
		if k.Reads >= 0 && k.Reads <= maxReads {
			c.Reads = k.Reads
		} else if strict && k.Stamp == v.stamp {
			return nil, kit.Errorf("a count of readings out of range")
		}
		if k.Stamp == v.stamp {
			for ch, path := range k.Marks {
				if err := b.checkMark(ch, path); err != nil {
					if strict {
						return nil, err
					}
					continue
				}
				c.Marks[ch] = slices.Clone(path)
			}
		}
		out[id] = c
	}
	return out, nil
}

// checkMark: the way of a bookmark leads from the start to a passage that opens chapter ch.
func (b *Book) checkMark(ch int, path []int) error {
	if _, ok := b.Chapters[ch]; !ok || ch == b.beginChapter() {
		return kit.Errorf("a bookmark of a chapter the book does not have")
	}
	if len(path) > maxPath {
		return kit.Errorf("a bookmark's way is too long")
	}
	nodes, err := b.replay(path)
	if err != nil {
		return err
	}
	if p := nodes[len(nodes)-1].p; !p.HasChapter || p.Chapter != ch {
		return kit.Errorf("a bookmark does not lead to its chapter")
	}
	return nil
}

func load(data []byte) (kit.Game, error) {
	var s save
	if err := kit.Decode(data, &s); err != nil {
		return nil, err
	}
	v := volAt[s.Book]
	switch {
	case v == nil:
		return nil, kit.Errorf("a book this game does not have")
	case s.Lang != "de" && s.Lang != "en":
		return nil, kit.Errorf("the book is in German or English")
	case len(s.Path) > maxPath:
		return nil, kit.Errorf("the saved way is too long")
	case len(s.Keep) > len(volumes)+16:
		return nil, kit.Errorf("too many books in the save")
	}
	if err := okNames(s.Names); err != nil {
		return nil, err
	}
	if s.Turn < 0 || s.Turn >= max(1, len(s.Names)) {
		return nil, kit.Errorf("no such one to choose")
	}
	changed := s.Stamp != v.stamp
	keep, err := cleanKeep(s.Keep, s.Lang, !changed)
	if err != nil {
		return nil, err
	}
	g := &game{vol: v, b: v.langs[s.Lang], s: s}
	g.s.Keep = keep
	g.own() // the reading's book always has its entry
	g.s.Stamp = v.stamp
	if s.Path == nil {
		g.s.Path = []int{}
	}
	if s.Names == nil {
		g.s.Names = []string{}
	}
	if changed {
		// another text of the book: the reading starts again; the endings found stay
		g.s.From, g.s.Path, g.changed = g.b.beginChapter(), []int{}, true
	}
	if err := g.rebuild(); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *game) Save() ([]byte, error) { return json.Marshal(g.s) }

// own: the keep entry of the reading's book.
func (g *game) own() *keep {
	k := g.s.Keep[g.s.Book]
	if k == nil {
		k = newKeep(g.vol.stamp)
		g.s.Keep[g.s.Book] = k
	}
	return k
}

// base: the way from the start to the start of the reading's chapter.
func (g *game) base() ([]int, bool) {
	if g.s.From == g.b.beginChapter() {
		return []int{}, true
	}
	m, ok := g.own().Marks[g.s.From]
	return m, ok
}

// rebuild replays the reading: the way to its chapter, then its path.
func (g *game) rebuild() error {
	base, ok := g.base()
	if !ok {
		return kit.Errorf("a chapter not reached yet")
	}
	full := append(slices.Clone(base), g.s.Path...)
	if len(full) > maxPath {
		return kit.Errorf("the saved way is too long")
	}
	nodes, err := g.b.replay(full)
	if err != nil {
		return err
	}
	g.nodes, g.baseLen = nodes[len(base):], len(base)
	return nil
}

// backLimit: the length of the path at the last chapter start on the way (0 at the reading's own start).
func (g *game) backLimit() int {
	limit := 0
	for k, n := range g.nodes {
		if k > 0 && n.p.HasChapter {
			limit = k
		}
	}
	return limit
}

func sortedChapters(m map[int][]int) []int {
	out := make([]int, 0, len(m))
	for c := range m {
		out = append(out, c)
	}
	sort.Ints(out)
	return out
}
