// Package wordchain is Word chain: the players take turns, and each word begins with the last letter of the
// word before. A word has three letters or more, is in the list and was not used in this round; the app draws
// the first word. Who has none loses the round; three rounds won win the game. Against the tablet at three
// levels, two people at one tablet, or on two tablets through the game room (kit/duo). Own code; the word
// lists are those of games/wordlists.
package wordchain

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"slices"

	"gamespaper/games/wordtree"
	"gamespaper/kit"
	"gamespaper/kit/cards"
	"gamespaper/kit/duo"
)

// Def lists the game.
func Def() kit.Def {
	return duo.Def(kit.Def{ID: "wordchain", Title: "Word chain",
		Blurb: "Each word begins with the last letter of the one before.",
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
	Acts:   []string{"word", "none"},
}

// Limits.
const (
	Target   = 3   // rounds won win the game
	Levels   = 3   // Gentle, Fair, Strong
	MaxChain = 500 // a round ends here: who entered the last word wins it
	MaxWord  = 40  // the longest word a player may send (bytes)
)

// Pause: the least time the tablet's word takes on the screen.
var Pause = cards.Pause

// ending: how the last round ended.
type ending struct {
	Loser int      `json:"loser"`
	Why   string   `json:"why"`  // "none": had no word; "long": the chain reached MaxChain
	Word  string   `json:"word"` // the word that was to be answered
	Fits  []string `json:"fits"` // words that would have fitted
}

type state struct {
	Lang  string   `json:"lang"`
	Mode  string   `json:"mode"`  // "tablet" or "two"
	Level int      `json:"level"` // 1 to 3 against the tablet, else 0
	Seed  uint64   `json:"seed"`
	Wins  [2]int   `json:"wins"`
	First int      `json:"first"` // the side that answers the drawn word in this round
	Chain []string `json:"chain"` // this round's words; the first is drawn
	Last  *ending  `json:"last"`  // the round before, or the last round once the game is over

	L *lists `json:"-"`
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
	g.lists()
	g.Chain = []string{g.L.draw(g.rnd(0))}
	return g, nil
}

// lists: the word lists, built on first use.
func (g *state) lists() *lists {
	if g.L == nil {
		g.L = cache.Get(g.Lang)
	}
	return g.L
}

// Shelve lets the word lists go while the game rests in the list (the helper calls it on the way back).
func (g *state) Shelve() { g.L = nil }

// rnd: the chance of step n of this round, from the game's seed: a loaded game goes on as it would have.
func (g *state) rnd(n int) *rand.Rand {
	return kit.Rand(g.Seed, uint64(g.Wins[0]+g.Wins[1])<<20|uint64(n))
}

func (g *state) over() bool { return g.Wins[0] >= Target || g.Wins[1] >= Target }

func (g *state) winner() int {
	switch {
	case g.Wins[0] >= Target:
		return 0
	case g.Wins[1] >= Target:
		return 1
	}
	return -1
}

// turn: the side to enter the next word.
func (g *state) turn() int { return (g.First + len(g.Chain) - 1) % 2 }

// need: the folded letter the next word begins with.
func (g *state) need() int { return last(g.Chain[len(g.Chain)-1]) }

func (g *state) used() map[string]bool {
	m := make(map[string]bool, len(g.Chain))
	for _, w := range g.Chain {
		m[w] = true
	}
	return m
}

// check: why a word can not follow, or "" when it can. w is normal (wordtree.Normal).
func (g *state) check(w string) string {
	switch {
	case wordtree.Len(w) < MinLen:
		return "A word has at least 3 letters."
	case first(w) != g.need():
		return "The word must begin with " + upper(g.need()) + "."
	case slices.Contains(g.Chain, w):
		return upperWord(w) + " is used already in this round."
	case !g.lists().has(w):
		return upperWord(w) + " is not in the word list."
	}
	return ""
}

func upper(l int) string {
	return string(wordtree.Letter(l) - 'a' + 'A')
}

func upperWord(w string) string {
	out := []rune(w)
	for i, r := range out {
		switch r {
		case 'ä':
			out[i] = 'Ä'
		case 'ö':
			out[i] = 'Ö'
		case 'ü':
			out[i] = 'Ü'
		default:
			out[i] = r - 'a' + 'A'
		}
	}
	return string(out)
}

func (g *state) Act(raw json.RawMessage) error {
	if g.Mode == "tablet" && g.turn() != 0 && !g.over() {
		return kit.Errorf("Wait: the tablet is thinking.")
	}
	return g.act(g.turn(), raw)
}

type action struct {
	Word *string `json:"word"`
	None bool    `json:"none"`
}

func (g *state) act(side int, raw json.RawMessage) error {
	if len(raw) > 200 {
		return kit.Errorf("unknown action")
	}
	var a action
	if err := kit.Decode(raw, &a); err != nil || (a.Word == nil) == !a.None {
		return kit.Errorf("unknown action")
	}
	if g.over() {
		return kit.Errorf("the game is over")
	}
	if side != g.turn() {
		return kit.Errorf("not your turn")
	}
	if a.None {
		g.endRound(side, "none")
		return nil
	}
	if len(*a.Word) > MaxWord {
		return kit.Errorf("That word is too long.")
	}
	w, ok := wordtree.Normal(g.Lang, *a.Word)
	if !ok {
		return kit.Errorf("Type letters only.")
	}
	if why := g.check(w); why != "" {
		return kit.Errorf("%s", why)
	}
	g.Chain = append(g.Chain, w)
	if len(g.Chain) >= MaxChain {
		g.endRound(g.turn(), "long")
	}
	return nil
}

// endRound: loser had no word (or the chain is long enough). The other side wins the round; the loser begins
// the next one, which starts with a new drawn word.
func (g *state) endRound(loser int, why string) {
	rnd := g.rnd(MaxChain + 1)
	g.Last = &ending{Loser: loser, Why: why, Word: g.Chain[len(g.Chain)-1], Fits: g.lists().fits(g.need(), g.used(), rnd)}
	g.Wins[1-loser]++
	if g.over() {
		return
	}
	g.First = loser
	g.Chain = []string{g.lists().draw(g.rnd(0))}
}

// Think: the tablet's word (side 1), outside the lock.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.over() || g.turn() != 1 {
		return nil
	}
	L, lv, need, used, n, rnd := g.lists(), g.Level, g.need(), g.used(), len(g.Chain), g.rnd(len(g.Chain))
	wins := g.Wins
	return func(ctx context.Context) func() {
		w, _ := L.move(lv, need, used, rnd)
		if !cards.Wait(ctx, Pause) {
			return nil
		}
		return func() {
			if len(g.Chain) != n || g.Wins != wins || g.over() {
				return
			}
			if w == "" {
				_ = g.act(1, json.RawMessage(`{"none":true}`))
				return
			}
			b, _ := json.Marshal(map[string]string{"word": w})
			_ = g.act(1, b)
		}
	}
}

// ---- View ----

type view struct {
	Lang   string   `json:"lang"`
	Mode   string   `json:"mode"`
	Level  int      `json:"level"`
	Wins   [2]int   `json:"wins"`
	Target int      `json:"target"`
	Round  int      `json:"round"`
	Turn   int      `json:"turn"`
	Chain  []string `json:"chain"`
	First  int      `json:"first"`
	Need   string   `json:"need"`
	Last   *ending  `json:"last"`
	Over   bool     `json:"over"`
	Winner int      `json:"winner"`
	Alpha  string   `json:"alpha"`
}

func (g *state) View() any {
	v := view{Lang: g.Lang, Mode: g.Mode, Level: g.Level, Wins: g.Wins, Target: Target,
		Round: g.Wins[0] + g.Wins[1] + 1, Turn: g.turn(), Chain: g.Chain, First: g.First, Need: string(wordtree.Letter(g.need())),
		Last: g.Last, Over: g.over(), Winner: g.winner(), Alpha: alphabet(g.Lang)}
	if v.Over {
		v.Round--
		v.Turn = -1
	}
	return v
}

func alphabet(lang string) string {
	if lang == "de" {
		return "abcdefghijklmnopqrstuvwxyzäöüß"
	}
	return "abcdefghijklmnopqrstuvwxyz"
}

// Outcome: the game is over once a side won three rounds (kit.Ender).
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
	if g.Wins[0] < 0 || g.Wins[1] < 0 || g.Wins[0] > Target || g.Wins[1] > Target || g.Wins[0]+g.Wins[1] > 2*Target-1 ||
		g.Wins[0] == Target && g.Wins[1] == Target {
		return nil, bad
	}
	if len(g.Chain) < 1 || len(g.Chain) > MaxChain || (len(g.Chain) == MaxChain) != (g.Last != nil && g.over() && g.Last.Why == "long") {
		return nil, bad
	}
	if (g.Wins[0]+g.Wins[1] > 0) != (g.Last != nil) {
		return nil, bad
	}
	g.lists()
	seen := map[string]bool{}
	for i, w := range g.Chain {
		if n, ok := wordtree.Normal(g.Lang, w); !ok || n != w || len(w) > MaxWord || seen[w] || !g.L.has(w) || wordtree.Len(w) < MinLen {
			return nil, bad
		}
		if i > 0 && first(w) != last(g.Chain[i-1]) {
			return nil, bad
		}
		seen[w] = true
	}
	if e := g.Last; e != nil {
		if e.Loser != 0 && e.Loser != 1 || e.Why != "none" && e.Why != "long" || len(e.Fits) > 3 || g.Wins[1-e.Loser] == 0 {
			return nil, bad
		}
		if !g.over() && g.First != e.Loser || g.over() && g.winner() != 1-e.Loser {
			return nil, bad
		}
		if n, ok := wordtree.Normal(g.Lang, e.Word); !ok || n != e.Word || len(e.Word) > MaxWord || !g.L.has(e.Word) {
			return nil, bad
		}
		if g.over() && e.Word != g.Chain[len(g.Chain)-1] {
			return nil, bad
		}
		for _, w := range e.Fits {
			if len(w) > MaxWord || !g.L.has(w) || first(w) != last(e.Word) || w == e.Word || rude(g.Lang, w) {
				return nil, bad
			}
		}
	} else if g.First != 0 {
		return nil, bad
	}
	if g.over() && g.Last.Loser != g.turn() {
		return nil, bad
	}
	return &g, nil
}
