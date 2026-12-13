// Package wordsearch is Word search: a square of letters with a list of words beside or below it. Each listed
// word stands in the square once, in a straight line; mark it by a drag along its letters or by a tap on its
// first and its last letter. Three levels: 8 by 8 with words to the right and down, 10 by 10 also slanting
// downwards, 12 by 12 in all eight directions with shared letters. German or English, a new puzzle or the
// puzzle of the day. Own code; the words are the everyday words of games/wordlists.
package wordsearch

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"time"

	"gamespaper/games/numsquare"
	"gamespaper/games/wordtree"
	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "wordsearch", Title: "Word search", Blurb: "Find the listed words in a square of letters.",
		New: newGame, Load: load}
}

// MaxCount: the most hints a puzzle counts.
const MaxCount = 999

type state struct {
	Lang  string   `json:"lang"`
	Level int      `json:"level"`
	Day   string   `json:"day,omitempty"`
	Grid  string   `json:"grid"` // the letters, row by row
	Words []string `json:"words"`
	Found []bool   `json:"found"`
	Hints int      `json:"hints"`

	cells  []rune
	places []place
	hint   int // the first cell of the hinted word plus one, until the next move
}

type opts struct {
	Lang  string `json:"lang"`
	Level int    `json:"level"`
	Today bool   `json:"today"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := opts{Lang: "de", Level: 1}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, kit.Errorf("bad settings")
	}
	if o.Lang != "de" && o.Lang != "en" || o.Level < 1 || o.Level > Levels {
		return nil, kit.Errorf("bad settings")
	}
	day := ""
	if o.Today {
		day, rnd = numsquare.Today("wordsearch", levels[o.Level].size, o.Lang+strconv.Itoa(o.Level))
	}
	grid, words, places, ok := generate(o.Lang, o.Level, rnd)
	if !ok {
		return nil, kit.Errorf("no puzzle found: try again")
	}
	return &state{Lang: o.Lang, Level: o.Level, Day: day, Grid: string(grid), Words: words,
		Found: make([]bool, len(words)), cells: grid, places: places}, nil
}

func (g *state) size() int { return levels[g.Level].size }

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	bad := kit.Errorf("bad save")
	if g.Lang != "de" && g.Lang != "en" || g.Level < 1 || g.Level > Levels || g.Hints < 0 || g.Hints > MaxCount {
		return nil, bad
	}
	if g.Day != "" {
		if _, err := time.Parse("2006-01-02", g.Day); err != nil {
			return nil, bad
		}
	}
	L := levels[g.Level]
	n := L.size
	if len(g.Grid) > 2*n*n || len(g.Words) != L.words || len(g.Found) != L.words {
		return nil, bad
	}
	g.cells = []rune(g.Grid)
	if len(g.cells) != n*n {
		return nil, bad
	}
	for _, c := range g.cells {
		if i := wordtree.Index(c); i < 0 || i >= 26 && g.Lang != "de" {
			return nil, bad
		}
	}
	p := poolOf(g.Lang)
	for i, w := range g.Words {
		if k := wordtree.Len(w); k < L.minLen || k > L.maxLen || !slices.Contains(p.words, w) || slices.Contains(g.Words[:i], w) {
			return nil, bad
		}
	}
	// Each word stands once, in a direction of the level; then the whole square passes the maker's check.
	g.places = make([]place, len(g.Words))
	for i, w := range g.Words {
		pl, count := find(g.cells, n, w)
		if count != 1 || !slices.Contains(L.dirs, pl.dir) {
			return nil, bad
		}
		g.places[i] = pl
	}
	used := map[int]int{}
	for _, pl := range g.places {
		for _, c := range pl.cells(n) {
			used[c]++
		}
	}
	for _, k := range used {
		if k > 1 && !L.share {
			return nil, bad
		}
	}
	free := make([]bool, n*n)
	for i := range free {
		free[i] = used[i] == 0
	}
	if b, _ := check(p, n, g.cells, g.Words, g.places, free); len(b) > 0 {
		return nil, bad
	}
	return g, nil
}

// find: where w stands and how often.
func find(grid []rune, n int, w string) (place, int) {
	rs := []rune(w)
	var at place
	count := 0
	for start := range grid {
		for dir := range 8 {
			x, y := start%n, start/n
			if !fits(n, x, y, dir, len(rs)) {
				continue
			}
			ok := true
			for k := range rs {
				if grid[(y+k*steps[dir][1])*n+x+k*steps[dir][0]] != rs[k] {
					ok = false
					break
				}
			}
			if ok {
				at = place{start, dir, len(rs)}
				count++
			}
		}
	}
	return at, count
}

type action struct {
	Ends []int `json:"mark"` // the first and the last cell marked
	Hint bool  `json:"hint"`
}

func (g *state) Act(raw json.RawMessage) error {
	if len(raw) > 200 {
		return kit.Errorf("unknown action")
	}
	var a action
	if err := kit.Decode(raw, &a); err != nil || (a.Ends == nil) == !a.Hint {
		return kit.Errorf("unknown action")
	}
	if g.solved() {
		return kit.Errorf("The puzzle is solved.")
	}
	if a.Hint {
		for i, f := range g.Found {
			if !f {
				if at := g.places[i].at + 1; g.hint != at { // a second press on the same frame is no second hint
					g.hint = at
					g.Hints = min(g.Hints+1, MaxCount)
				}
				return nil
			}
		}
		return nil
	}
	if len(a.Ends) != 2 {
		return kit.Errorf("unknown action")
	}
	w := g.word(a.Ends[0], a.Ends[1])
	if w < 0 {
		return kit.Errorf("No word of the list stands there.")
	}
	if g.Found[w] {
		return kit.Errorf("%s is found already.", strings.ToUpper(g.Words[w]))
	}
	g.Found[w] = true
	g.hint = 0
	return nil
}

// word: the listed word from cell a to cell b, either way round, or -1.
func (g *state) word(a, b int) int {
	n := g.size()
	if a < 0 || b < 0 || a >= n*n || b >= n*n {
		return -1
	}
	for i, pl := range g.places {
		cs := pl.cells(n)
		if cs[0] == a && cs[len(cs)-1] == b || cs[0] == b && cs[len(cs)-1] == a {
			return i
		}
	}
	return -1
}

func (g *state) solved() bool { return !slices.Contains(g.Found, false) }

// ---- View ----

type view struct {
	Lang   string   `json:"lang"`
	Level  int      `json:"level"`
	Day    string   `json:"day"`
	Size   int      `json:"size"`
	Grid   []string `json:"grid"`  // one capital letter a cell
	Words  []string `json:"words"` // in capitals, in the order of the list
	Found  []bool   `json:"found"`
	Rings  [][2]int `json:"rings"` // the first and last cell of each found word
	Hint   int      `json:"hint"`  // the cell the hint frames, or -1
	Hints  int      `json:"hints"`
	Left   int      `json:"left"`
	Solved bool     `json:"solved"`
	Status string   `json:"status"`
	Record string   `json:"record"` // the kind of the record: language and level, "de1"
}

func (g *state) View() any {
	n := g.size()
	v := view{Lang: g.Lang, Level: g.Level, Day: g.Day, Size: n, Found: g.Found, Rings: [][2]int{}, Hint: g.hint - 1,
		Hints: g.Hints, Solved: g.solved(), Record: g.Lang + strconv.Itoa(g.Level)}
	for _, c := range g.cells {
		v.Grid = append(v.Grid, strings.ToUpper(string(c)))
	}
	for i, w := range g.Words {
		v.Words = append(v.Words, strings.ToUpper(w))
		if g.Found[i] {
			cs := g.places[i].cells(n)
			v.Rings = append(v.Rings, [2]int{cs[0], cs[len(cs)-1]})
		} else {
			v.Left++
		}
	}
	switch {
	case v.Solved:
		v.Status = "Solved: all " + strconv.Itoa(len(g.Words)) + " words found."
	case v.Hint >= 0:
		v.Status = "Hint: a word begins at the framed letter."
	default:
		v.Status = strconv.Itoa(v.Left) + " of " + strconv.Itoa(len(g.Words)) + " words to find."
	}
	return v
}
