// Package ghost is Ghost, a word game for two: the players add one letter a turn at the end of a row. Who
// completes a word of four letters or more loses the round; the row must stay the beginning of a word, and the
// player at turn may doubt it instead of adding a letter. Each lost round gives the loser the next letter of
// GHOST (German: GEIST); all five lose the game. Against the tablet at three levels, two people at one tablet,
// or on two tablets through the game room (kit/duo). Own code; the word lists are those of games/wordlists.
package ghost

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"strings"

	"gamespaper/games/wordtree"
	"gamespaper/kit"
	"gamespaper/kit/cards"
	"gamespaper/kit/duo"
)

// Def lists the game.
func Def() kit.Def {
	return duo.Def(kit.Def{ID: "ghost", Title: "Ghost",
		Blurb: "Add a letter. Who completes a word loses.",
		New:   newGame, Load: load, Ways: []string{kit.WayTablet, kit.WayTwo}}, link)
}

var link = duo.Entry{
	Two: duo.Pass("lang"),
	Turn: func(g kit.Game) int {
		s := g.(*state)
		if s.over() {
			return -1
		}
		return s.turn()
	},
	Winner: func(g kit.Game) int { return g.(*state).winner() },
	Acts:   []string{"letter", "doubt", "word", "none"},
}

// Limits.
const (
	Levels  = 3
	Marks   = 5  // G, H, O, S, T: the fifth loses the game
	MaxRow  = 20 // no word of the lists is this long: the row must be doubted then
	MaxWord = 40 // the longest word a player may send (bytes)
)

// Doubt is the chance in percent that the tablet doubts a row that begins no word, per level; else it gives up
// the round. The tablet never doubts a row that begins a word.
var Doubt = [Levels + 1]int{0, 35, 80, 100}

// Slip is the chance in percent that Gentle adds a letter without looking whether it completes a word.
const Slip = 75

// GiveUp is the chance in percent that Gentle gives up the round at its turn once the row begins a word. With Slip
// it makes Gentle soft: a simulated child who knows a quarter of the everyday words wins about half its games
// (TestGentleChild).
const GiveUp = 7

// Pause: the least time the tablet's move takes on the screen.
var Pause = cards.Pause

// Word: the letters of the loss in each language.
func Word(lang string) string {
	if lang == "de" {
		return "GEIST"
	}
	return "GHOST"
}

// ending: how the last round ended.
type ending struct {
	Loser int    `json:"loser"`
	Why   string `json:"why"`  // "word": the loser completed Row; "shown": the doubter lost, Word begins with Row; "failed": the doubted player had no word (Word: what they typed, or ""); "none": the loser gave up
	Row   string `json:"row"`  // the row at the end
	Word  string `json:"word"` // the word, see Why
}

type state struct {
	Lang   string  `json:"lang"`
	Mode   string  `json:"mode"`
	Level  int     `json:"level"`
	Seed   uint64  `json:"seed"`
	Marks  [2]int  `json:"marks"`
	Rounds int     `json:"rounds"` // rounds played before this one
	First  int     `json:"first"`  // the side that adds the first letter of this round
	Row    string  `json:"row"`
	Doubt  bool    `json:"doubt"` // the row is doubted: the player before answers with a word
	Last   *ending `json:"last"`

	T *trees `json:"-"`
}

type options struct {
	Mode  string `json:"mode"`
	Lang  string `json:"lang"`
	Level int    `json:"level"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{Mode: "tablet", Lang: "de", Level: 2}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, kit.Errorf("bad settings")
	}
	if o.Lang != "de" && o.Lang != "en" || o.Mode != "tablet" && o.Mode != "two" {
		return nil, kit.Errorf("bad settings")
	}
	if o.Mode == "two" {
		o.Level = 0
	} else if o.Level < 1 || o.Level > Levels {
		return nil, kit.Errorf("bad settings")
	}
	g := &state{Lang: o.Lang, Mode: o.Mode, Level: o.Level, Seed: rnd.Uint64() >> 12}
	g.trees()
	return g, nil
}

func (g *state) trees() *trees {
	if g.T == nil {
		g.T = cache.Get(g.Lang)
	}
	return g.T
}

// Shelve lets the trees go while the game rests in the list (the helper calls it on the way back).
func (g *state) Shelve() { g.T = nil }

func (g *state) rnd() *rand.Rand {
	return kit.Rand(g.Seed, uint64(g.Rounds)<<20|uint64(wordtree.Len(g.Row))<<1|b2u(g.Doubt))
}

func b2u(b bool) uint64 {
	if b {
		return 1
	}
	return 0
}

func (g *state) over() bool { return g.Marks[0] >= Marks || g.Marks[1] >= Marks }

func (g *state) winner() int {
	switch {
	case g.Marks[0] >= Marks:
		return 1
	case g.Marks[1] >= Marks:
		return 0
	}
	return -1
}

// turn: the side to act. While the row is doubted, the player who added its last letter answers.
func (g *state) turn() int {
	t := (g.First + wordtree.Len(g.Row)) % 2
	if g.Doubt {
		t = 1 - t
	}
	return t
}

func (g *state) Act(raw json.RawMessage) error {
	if g.Mode == "tablet" && g.turn() != 0 && !g.over() {
		return kit.Errorf("Wait: the tablet is thinking.")
	}
	return g.act(g.turn(), raw)
}

type action struct {
	Letter *string `json:"letter"`
	Doubt  bool    `json:"doubt"`
	Word   *string `json:"word"`
	None   bool    `json:"none"`
}

func (a action) count() int {
	n := 0
	for _, b := range []bool{a.Letter != nil, a.Doubt, a.Word != nil, a.None} {
		if b {
			n++
		}
	}
	return n
}

func upperWord(w string) string { return strings.ToUpper(w) }

func (g *state) act(side int, raw json.RawMessage) error {
	if len(raw) > 200 {
		return kit.Errorf("unknown action")
	}
	var a action
	if err := kit.Decode(raw, &a); err != nil || a.count() != 1 {
		return kit.Errorf("unknown action")
	}
	if g.over() {
		return kit.Errorf("the game is over")
	}
	if side != g.turn() {
		return kit.Errorf("not your turn")
	}
	switch {
	case a.None:
		if g.Doubt {
			g.end(side, "failed", "")
		} else {
			g.end(side, "none", "")
		}
		return nil
	case a.Doubt:
		if g.Doubt {
			return kit.Errorf("Show a word that begins with the row.")
		}
		if g.Row == "" {
			return kit.Errorf("Add the first letter: there is nothing to doubt yet.")
		}
		g.Doubt = true
		return nil
	case a.Letter != nil:
		if g.Doubt {
			return kit.Errorf("Show a word that begins with the row.")
		}
		return g.letter(*a.Letter)
	}
	if !g.Doubt {
		return kit.Errorf("Add one letter, or doubt the row.")
	}
	return g.answer(side, *a.Word)
}

func (g *state) letter(s string) error {
	if s == "ß" {
		return kit.Errorf("ß is written ss here: add an s.")
	}
	if len(s) > 4 || wordtree.Len(s) != 1 {
		return kit.Errorf("Add one letter.")
	}
	c, ok := wordtree.Normal(g.Lang, s)
	if !ok {
		return kit.Errorf("Add a letter.")
	}
	if wordtree.Len(c) != 1 { // the capital ß: Normal writes it as two letters, and a move adds one
		return kit.Errorf("ß is written ss here: add an s.")
	}
	if wordtree.Len(g.Row) >= MaxRow {
		return kit.Errorf("No word is that long: doubt the row.")
	}
	g.Row += c
	if wordtree.Len(g.Row) >= MinWord && g.trees().whole.Has(g.Row) {
		g.end(g.turnBefore(), "word", g.Row)
	}
	return nil
}

// turnBefore: the side that added the last letter.
func (g *state) turnBefore() int { return (g.First + wordtree.Len(g.Row) - 1) % 2 }

func (g *state) answer(side int, typed string) error {
	if len(typed) > MaxWord {
		return kit.Errorf("That word is too long.")
	}
	w, ok := wordtree.Normal(g.Lang, typed)
	if !ok {
		return kit.Errorf("Type letters only.")
	}
	if !strings.HasPrefix(w, g.Row) {
		return kit.Errorf("The word must begin with %s.", upperWord(g.Row))
	}
	if wordtree.Len(w) < MinWord {
		return kit.Errorf("The word needs at least 4 letters.")
	}
	if g.trees().whole.Has(w) {
		g.end(1-side, "shown", w)
	} else {
		g.end(side, "failed", w)
	}
	return nil
}

// end: loser lost the round and gets a letter; the loser begins the next round.
func (g *state) end(loser int, why, word string) {
	g.Last = &ending{Loser: loser, Why: why, Row: g.Row, Word: word}
	g.Marks[loser]++
	g.Rounds++
	g.Doubt = false
	if g.over() {
		return
	}
	g.First, g.Row = loser, ""
}

// ---- The tablet (side 1) ----

// decision: what the tablet does: a letter, a doubt, a word (when doubted), or giving up.
type decision struct {
	Letter, Word string
	Doubt, None  bool
	looked       int // the words it read (MoveCap at most)
}

func (d decision) act() json.RawMessage {
	var m map[string]any
	switch {
	case d.Letter != "":
		m = map[string]any{"letter": d.Letter}
	case d.Word != "":
		m = map[string]any{"word": d.Word}
	case d.Doubt:
		m = map[string]any{"doubt": true}
	default:
		m = map[string]any{"none": true}
	}
	b, _ := json.Marshal(m)
	return b
}

// decide: the tablet's move at row; doubted: it must show a word.
func (T *trees) decide(level int, row string, doubted bool, rnd *rand.Rand) decision {
	looked := 0
	clean := func(t *wordtree.Tree, v int, row string, rnd *rand.Rand) string {
		w, n := cleanWord(T.lang, t, v, row, rnd)
		looked += n
		return w
	}
	if doubted {
		// The tablet never bluffs: it knows a word, an everyday one when it can.
		if v := T.day.Walk(row); v >= 0 {
			if w := clean(T.day, v, row, rnd); w != "" {
				return decision{Word: w, looked: looked}
			}
		}
		if v := T.whole.Walk(row); v >= 0 {
			if w := clean(T.whole, v, row, rnd); w != "" {
				return decision{Word: w, looked: looked}
			}
		}
		return decision{None: true, looked: looked}
	}
	w := T.whole.Walk(row)
	if w < 0 {
		if rnd.IntN(100) < Doubt[level] {
			return decision{Doubt: true}
		}
		return decision{None: true}
	}
	if level == 1 && row != "" && rnd.IntN(100) < GiveUp {
		return decision{None: true}
	}
	// The letters that keep the row the beginning of a word that is not rude.
	type opt struct {
		c       int
		k       int // the node in the whole tree
		d       int // the node in the everyday tree, or -1
		ends    bool
		winning bool // the row after it loses for the other player (the tree of the level)
	}
	var opts []opt
	dv := T.day.Walk(row)
	f, n := T.whole.Kids(w)
	for k := f; k < f+n; k++ {
		c := T.whole.Let(k)
		next := row + string(wordtree.Letter(c))
		if rude(T.lang, next) {
			continue
		}
		o := opt{c: c, k: k, d: -1, ends: T.whole.End(k)}
		if dv >= 0 {
			o.d = T.day.Child(dv, c)
		}
		if level < 3 && o.d < 0 && dv >= 0 {
			continue // Gentle and Fair keep to the everyday words while they can
		}
		if clean(T.whole, k, next, nil) == "" {
			continue
		}
		switch {
		case level >= 3:
			o.winning = !o.ends && !get(T.win, k)
		case o.d >= 0:
			o.winning = !o.ends && !get(T.dayWin, o.d)
		}
		opts = append(opts, o)
	}
	if len(opts) == 0 {
		return decision{None: true, looked: looked}
	}
	pick := func(keep func(opt) bool) (decision, bool) {
		var in []opt
		for _, o := range opts {
			if keep(o) {
				in = append(in, o)
			}
		}
		if len(in) == 0 {
			return decision{}, false
		}
		o := in[rnd.IntN(len(in))]
		return decision{Letter: string(wordtree.Letter(o.c)), looked: looked}, true
	}
	if level == 1 && rnd.IntN(100) < Slip {
		d, _ := pick(func(opt) bool { return true })
		return d
	}
	if level >= 2 {
		if d, ok := pick(func(o opt) bool { return o.winning }); ok {
			return d
		}
	}
	if d, ok := pick(func(o opt) bool { return !o.ends }); ok {
		return d
	}
	d, _ := pick(func(opt) bool { return true })
	return d
}

// Think: the tablet's move, outside the lock.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.over() || g.turn() != 1 {
		return nil
	}
	T, lv, row, doubted, rnd := g.trees(), g.Level, g.Row, g.Doubt, g.rnd()
	rounds := g.Rounds
	return func(ctx context.Context) func() {
		d := T.decide(lv, row, doubted, rnd)
		if !cards.Wait(ctx, Pause) {
			return nil
		}
		return func() {
			if g.Rounds != rounds || g.Row != row || g.Doubt != doubted || g.over() {
				return
			}
			_ = g.act(1, d.act())
		}
	}
}

// ---- View ----

type view struct {
	Lang    string  `json:"lang"`
	Mode    string  `json:"mode"`
	Level   int     `json:"level"`
	Marks   [2]int  `json:"marks"`
	Ghost   string  `json:"ghost"`
	Round   int     `json:"round"`
	Turn    int     `json:"turn"`
	First   int     `json:"first"`
	Row     string  `json:"row"`
	Doubt   bool    `json:"doubt"`
	Last    *ending `json:"last"`
	Over    bool    `json:"over"`
	Winner  int     `json:"winner"`
	Alpha   string  `json:"alpha"`
	MaxRow  int     `json:"maxRow"`
	MinWord int     `json:"minWord"`
}

func (g *state) View() any {
	v := view{Lang: g.Lang, Mode: g.Mode, Level: g.Level, Marks: g.Marks, Ghost: Word(g.Lang), Round: g.Rounds + 1,
		Turn: g.turn(), First: g.First, Row: g.Row, Doubt: g.Doubt, Last: g.Last, Over: g.over(), Winner: g.winner(),
		Alpha: "abcdefghijklmnopqrstuvwxyz", MaxRow: MaxRow, MinWord: MinWord}
	if g.Lang == "de" {
		v.Alpha += "äöüß"
	}
	if v.Over {
		v.Round, v.Turn = g.Rounds, -1
	}
	return v
}

// Outcome: the game is over once a side has all five letters (kit.Ender).
func (g *state) Outcome() (bool, int) { return g.over(), g.winner() }

// ---- Save ----

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func load(data []byte) (kit.Game, error) {
	var g state
	if err := kit.Decode(data, &g); err != nil {
		return nil, err
	}
	bad := kit.Errorf("bad save")
	if g.Lang != "de" && g.Lang != "en" || g.Mode != "tablet" && g.Mode != "two" {
		return nil, bad
	}
	if g.Mode == "two" && g.Level != 0 || g.Mode == "tablet" && (g.Level < 1 || g.Level > Levels) {
		return nil, bad
	}
	if g.Seed >= 1<<52 || g.First != 0 && g.First != 1 {
		return nil, bad
	}
	if g.Marks[0] < 0 || g.Marks[1] < 0 || g.Marks[0] > Marks || g.Marks[1] > Marks || g.Marks[0] == Marks && g.Marks[1] == Marks ||
		g.Rounds != g.Marks[0]+g.Marks[1] {
		return nil, bad
	}
	if n, ok := wordtree.Normal(g.Lang, g.Row); g.Row != "" && (!ok || n != g.Row) || wordtree.Len(g.Row) > MaxRow {
		return nil, bad
	}
	if g.Doubt && g.Row == "" || (g.Rounds > 0) != (g.Last != nil) {
		return nil, bad
	}
	T := g.trees()
	// A row of four letters or more that is a word ends the round: only the last row of a game may be one.
	rs := []rune(g.Row)
	for i := MinWord; i <= len(rs); i++ {
		if T.whole.Has(string(rs[:i])) && !(i == len(rs) && g.over() && g.Last.Why == "word") {
			return nil, bad
		}
	}
	if e := g.Last; e != nil {
		if e.Loser != 0 && e.Loser != 1 || g.Marks[e.Loser] == 0 {
			return nil, bad
		}
		if !g.over() && g.First != e.Loser || g.over() && (g.winner() != 1-e.Loser || g.Row != e.Row || g.Doubt) {
			return nil, bad
		}
		if r, ok := wordtree.Normal(g.Lang, e.Row); e.Row != "" && (!ok || r != e.Row) || wordtree.Len(e.Row) > MaxRow {
			return nil, bad
		}
		if w, ok := wordtree.Normal(g.Lang, e.Word); e.Word != "" && (!ok || w != e.Word) || len(e.Word) > MaxWord {
			return nil, bad
		}
		switch e.Why {
		case "word":
			if e.Word != e.Row || wordtree.Len(e.Row) < MinWord || !T.whole.Has(e.Row) {
				return nil, bad
			}
		case "shown":
			if !strings.HasPrefix(e.Word, e.Row) || e.Row == "" || wordtree.Len(e.Word) < MinWord || !T.whole.Has(e.Word) {
				return nil, bad
			}
		case "failed":
			if e.Row == "" || e.Word != "" && (!strings.HasPrefix(e.Word, e.Row) || wordtree.Len(e.Word) < MinWord || T.whole.Has(e.Word)) {
				return nil, bad
			}
		case "none":
			if e.Word != "" {
				return nil, bad
			}
		default:
			return nil, bad
		}
	} else if g.First != 0 {
		return nil, bad
	}
	return &g, nil
}
