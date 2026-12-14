// Package gin is Gin, the rummy game for two with a knock: 52 cards, ten each. A turn draws one card, from the
// stock or the open pile, and lays one on the pile. Melds are sets of three or four of a rank and runs of three
// or more in one suit, the ace low. A player whose rest (the count of the cards in no meld) is 10 or less may
// knock: both hands open, the other lays off onto the knocker's melds, and the lower rest wins the difference.
// A knock with no rest is gin. The game goes to 100 points (50 or 150 on the New sheet), with a bonus for the
// game and for each hand won.
//
// Seat 0 and seat 1 are the two players. Against the tablet the person has seat 0 and the tablet seat 1. Not on
// one tablet: the hands are secret.
package gin

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"slices"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "gin", Title: "Gin",
		Blurb: "Draw, lay off, knock at ten or less. Against the tablet or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

const (
	levels   = 3
	dealt    = 10
	maxKnock = 10  // the highest rest one may knock with
	ginBonus = 25  // gin, and a knocker beaten at an equal or lower rest
	gameWin  = 100 // the game's bonus
	handWin  = 25  // each hand won
	lastTwo  = 2   // the stock's last cards: no draw from them
	maxHands = 200 // hands in one game: draws could go on for ever; then the game ends with the lead
	maxGames = 100_000
)

const (
	stepFirst   = "first"   // the first card of the pile is offered: take it or pass
	stepDraw    = "draw"    // draw from the stock or the pile
	stepDiscard = "discard" // lay a card on the pile, or knock
	stepLayoff  = "layoff"  // after a knock: the other lays off onto the knocker's melds
	stepScore   = "score"   // the hand is counted; each player taps Next
)

// Hand kinds on the sheet.
const (
	kindKnock = "knock" // the knocker had the lower rest
	kindGin   = "gin"
	kindUnder = "under" // the other had a rest not higher than the knocker's
	kindVoid  = "void"  // the stock ran down to two cards: no score
)

type state struct {
	cards.Match
	Goal        int               `json:"goal"`
	Hands       [2][]cards.Card   `json:"hands"`
	Stock       []cards.Card      `json:"stock"` // the top is the end
	Pile        []cards.Card      `json:"pile"`  // the open pile; the top is the end
	Down        []cards.Card      `json:"down"`  // the knocker's card laid face down (0 or 1)
	Dealer      int               `json:"dealer"`
	FirstDealer int               `json:"firstDealer"` // the dealer of this game's first hand
	Turn        int               `json:"turn"`        // -1 while the hand is counted
	Step        string            `json:"step"`
	Passes      int               `json:"passes"`    // passes on the first card so far
	StockOnly   bool              `json:"stockOnly"` // both passed: the first draw is from the stock
	Taken       []cards.Card      `json:"taken"`     // 0 or 1: the card just taken from the pile, not to be laid back now
	Picks       [2][]cards.Card   `json:"picks"`     // cards each took from the pile and still holds: both saw them
	Discards    [2][]cards.Card   `json:"discards"`  // the cards each laid on the pile in this hand that still lie there
	Knocker     int               `json:"knocker"`   // -1 none
	Melds       [2][][]cards.Card `json:"melds"`     // after a knock: each side's melds (the knocker's with the cards laid off)
	Dead        [2][]cards.Card   `json:"dead"`      // after a knock: each side's rest
	Laid        []cards.Card      `json:"laid"`      // the cards the other laid off
	Points      [2]int            `json:"points"`
	Won         [2]int            `json:"won"` // hands won in this game
	Sheet       []row             `json:"sheet"`
	Ready       [2]bool           `json:"ready"`
	Over        bool              `json:"over"`
	Winner      int               `json:"winner"` // -1 none
	Totals      [2]int            `json:"totals"` // at the end: the points with the bonuses
	Games       int               `json:"games"`
	Last        [2]string         `json:"last"` // what each did last
	rnd         *rand.Rand
}

// row: one hand on the score sheet.
type row struct {
	Winner  int    `json:"winner"` // -1 for a void hand
	Points  int    `json:"points"`
	Kind    string `json:"kind"`
	Knocker int    `json:"knocker"` // -1 for a void hand
	Rest    [2]int `json:"rest"`
}

type options struct {
	cards.Options
	Goal int `json:"goal"` // 50, 100 or 150
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{cards.Defaults(), 100}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Match: cards.Match{Mode: o.Mode, Level: o.Level}, Goal: o.Goal, FirstDealer: 1}
	if err := g.Check(levels, false); err != nil {
		return nil, err
	}
	if o.Goal != 50 && o.Goal != 100 && o.Goal != 150 {
		return nil, errors.New("bad settings")
	}
	g.rnd = g.Rand(rnd)
	g.start()
	return g, nil
}

// start: a new game; its first dealer is the other of the last game's first dealer (seat 1 in the first game, so
// the person who began it plays first).
func (g *state) start() {
	g.Points, g.Won, g.Sheet, g.Over, g.Winner, g.Totals = [2]int{}, [2]int{}, []row{}, false, -1, [2]int{}
	g.Dealer, g.Moves = g.FirstDealer, 0
	g.deal()
}

// deal: ten cards each, one at a time from the dealer's other; the next card starts the pile. The dealer's
// other is offered it first.
func (g *state) deal() {
	d := cards.Deck52()
	cards.Shuffle(d, g.rnd)
	g.dealFrom(d)
}

// dealFrom deals a shuffled deck: cards 0 to 19 to the players in turn, the dealer's other first; card 20 starts
// the pile; the rest is the stock, its top the deck's end. Tests pass a fixed deck.
func (g *state) dealFrom(d []cards.Card) {
	o := 1 - g.Dealer
	g.Hands = [2][]cards.Card{{}, {}}
	for i := range 2 * dealt {
		p := o
		if i%2 == 1 {
			p = g.Dealer
		}
		g.Hands[p] = append(g.Hands[p], d[i])
	}
	g.Pile = []cards.Card{d[2*dealt]}
	g.Stock = slices.Clone(d[2*dealt+1:])
	g.Down, g.Taken, g.Laid = []cards.Card{}, []cards.Card{}, []cards.Card{}
	g.Picks, g.Discards = [2][]cards.Card{{}, {}}, [2][]cards.Card{{}, {}}
	g.Melds, g.Dead = [2][][]cards.Card{{}, {}}, [2][]cards.Card{{}, {}}
	g.Knocker, g.Passes, g.StockOnly, g.Ready = -1, 0, false, [2]bool{}
	g.Step, g.Turn = stepFirst, o
	g.Last = [2]string{}
}

// Outcome tells the room whether the game is over and who won (kit.Ender).
func (g *state) Outcome() (bool, int) {
	if !g.Over {
		return false, -1
	}
	return true, g.Winner
}

// FirstSeat: the seat that acts first in the first game (kit.Starter): the first dealer's other.
func (g *state) FirstSeat() int { return 0 }

// Seats: 2 people in a linked game, else 1 (kit.Seated).
func (g *state) Seats() int { return g.Match.Seats() }

// person tells whether a person (not the tablet) plays seat p.
func (g *state) person(p int) bool { return p == 0 || g.Mode == cards.Linked }

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

type action struct {
	Take    bool        `json:"take"` // the pile's top card
	Draw    bool        `json:"draw"` // the stock's top card
	Pass    bool        `json:"pass"` // leave the first card
	Discard *cards.Card `json:"discard"`
	Knock   *cards.Card `json:"knock"` // the card laid face down
	Layoff  *cards.Card `json:"layoff"`
	Onto    *int        `json:"onto"` // the knocker's meld it goes onto
	Done    bool        `json:"done"` // no more to lay off
	Next    bool        `json:"next"` // the next hand
	Again   bool        `json:"again"`
}

func (g *state) Act(raw json.RawMessage) error { return g.ActFor(0, raw) }

func (g *state) ActFor(seat int, raw json.RawMessage) error {
	if err := g.Seat(seat); err != nil {
		return err
	}
	var a action
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	if !cards.One(a.Take, a.Draw, a.Pass, a.Discard != nil, a.Knock != nil, a.Layoff != nil, a.Done, a.Next, a.Again) ||
		(a.Onto != nil) != (a.Layoff != nil) {
		return kit.Errorf("unknown action")
	}
	switch {
	case a.Again:
		if !g.Over {
			return kit.Errorf("the game is not over")
		}
		if g.WantAgain(seat) {
			g.FirstDealer = 1 - g.FirstDealer
			g.start()
		}
		return nil
	case g.Over:
		return kit.Errorf("the game is over")
	case a.Next:
		if g.Step != stepScore {
			return kit.Errorf("the hand is not over")
		}
		g.Ready[seat] = true
		if g.Mode != cards.Linked || g.Ready[1-seat] {
			g.Moves++
			g.deal()
		}
		return nil
	}
	return g.do(seat, a)
}

// do applies one action of player p: the person's, or the tablet's through Think.
func (g *state) do(p int, a action) error {
	if g.Turn != p {
		if g.Step == stepScore {
			return kit.Errorf("the hand is over: tap Next")
		}
		return kit.Errorf("wait for your turn")
	}
	switch {
	case g.Step == stepFirst && a.Pass:
		g.Passes++
		g.Last[p] = "passed"
		if g.Passes == 1 {
			g.Turn = g.Dealer
		} else {
			g.Turn, g.Step, g.StockOnly, g.Passes = 1-g.Dealer, stepDraw, true, 0
		}
	case (g.Step == stepFirst || g.Step == stepDraw) && a.Take:
		if g.StockOnly {
			return kit.Errorf("both passed the first card: draw from the stock")
		}
		c := g.Pile[len(g.Pile)-1]
		g.Pile = g.Pile[:len(g.Pile)-1]
		g.Hands[p] = append(g.Hands[p], c)
		g.Picks[p] = append(g.Picks[p], c)
		cards.Remove(&g.Discards[0], c)
		cards.Remove(&g.Discards[1], c)
		g.Taken = []cards.Card{c}
		g.Step, g.StockOnly, g.Passes = stepDiscard, false, 0
		g.Last[p] = "took the " + cards.Name(c)
	case g.Step == stepDraw && a.Draw:
		c := cards.Draw(&g.Stock, 1)[0]
		g.Hands[p] = append(g.Hands[p], c)
		g.Taken, g.Step, g.StockOnly = []cards.Card{}, stepDiscard, false
		g.Last[p] = "drew from the stock"
	case g.Step == stepDiscard && (a.Discard != nil || a.Knock != nil):
		c := a.Discard
		if c == nil {
			c = a.Knock
		}
		if !cards.Has(g.Hands[p], *c) {
			return kit.Errorf("not in your hand")
		}
		if cards.Has(g.Taken, *c) {
			return kit.Errorf("the card just taken from the pile stays this turn")
		}
		left := slices.Clone(g.Hands[p])
		cards.Remove(&left, *c)
		if a.Knock != nil {
			if r := rest(left); r > maxKnock {
				return kit.Errorf("a knock needs a rest of 10 or less: yours would be %d", r)
			}
			g.Hands[p] = left
			cards.Remove(&g.Picks[p], *c)
			g.knock(p, *c)
			break
		}
		g.Hands[p] = left
		g.Pile = append(g.Pile, *c)
		g.Discards[p] = append(g.Discards[p], *c)
		cards.Remove(&g.Picks[p], *c)
		g.Taken = []cards.Card{}
		g.Last[p] = "laid the " + cards.Name(*c)
		if len(g.Stock) <= lastTwo {
			g.void()
		} else {
			g.Turn, g.Step = 1-p, stepDraw
		}
	case g.Step == stepLayoff && a.Layoff != nil:
		k, i, c := g.Knocker, *a.Onto, *a.Layoff
		if !cards.Has(g.Dead[p], c) {
			return kit.Errorf("lay off only a card of your rest")
		}
		if i < 0 || i >= len(g.Melds[k]) || !fits(g.Melds[k][i], c) {
			return kit.Errorf("that card fits no meld there")
		}
		cards.Remove(&g.Dead[p], c)
		g.Melds[k][i] = sortMeld(append(g.Melds[k][i], c))
		g.Laid = append(g.Laid, c)
		g.Last[p] = "laid off the " + cards.Name(c)
		if !g.canLayOff() {
			g.score()
		}
	case g.Step == stepLayoff && a.Done:
		g.Last[p] = "laid off no more"
		g.score()
	default:
		return kit.Errorf("%s", g.notNow(a))
	}
	g.Moves = min(g.Moves+1, 100_000)
	return nil
}

// notNow: why an action does not fit the step.
func (g *state) notNow(a action) string {
	switch {
	case a.Layoff != nil && g.Knocker >= 0 && len(g.Dead[g.Knocker]) == 0:
		return "after gin there is no lay-off"
	case a.Knock != nil || a.Discard != nil:
		return "draw a card first"
	case g.Step == stepFirst:
		return "take the open card, or pass"
	case g.Step == stepDraw:
		if g.StockOnly {
			return "draw from the stock"
		}
		return "draw from the stock or the pile"
	case g.Step == stepDiscard:
		return "lay a card on the pile, or knock"
	case g.Step == stepLayoff:
		return "lay off a card, or Done"
	}
	return "not now"
}

// knock: player p knocks with card c face down. Both hands open: the knocker's with its best grouping; the other's
// with its best after gin, which ends the hand at once, else with the one best for the lay-off.
func (g *state) knock(p int, c cards.Card) {
	o := 1 - p
	g.Down, g.Taken, g.Knocker = []cards.Card{c}, []cards.Card{}, p
	show := func(q int, b grouping) {
		g.Melds[q], g.Dead[q] = b.Melds, sortMeld(b.Dead)
		for i := range g.Melds[q] {
			g.Melds[q][i] = sortMeld(g.Melds[q][i])
		}
	}
	show(p, best(g.Hands[p]))
	if len(g.Dead[p]) == 0 {
		show(o, best(g.Hands[o]))
		g.Last[p] = "gin"
		g.score()
		return
	}
	show(o, bestToLayOff(g.Hands[o], g.Melds[p]))
	g.Last[p] = "knocked"
	g.Step, g.Turn = stepLayoff, o
	if !g.canLayOff() {
		g.score()
	}
}

// canLayOff: a card of the other's rest fits a meld of the knocker's.
func (g *state) canLayOff() bool { return len(g.layoffs()) > 0 }

// layoffs: each card of the other's rest that fits, with the knocker's melds it fits (in the rest's order).
func (g *state) layoffs() map[cards.Card][]int {
	out := map[cards.Card][]int{}
	if g.Knocker < 0 || len(g.Dead[g.Knocker]) == 0 {
		return out
	}
	for _, c := range g.Dead[1-g.Knocker] {
		for i, m := range g.Melds[g.Knocker] {
			if fits(m, c) {
				out[c] = append(out[c], i)
			}
		}
	}
	return out
}

// score: the hand after a knock. Gin: the other's rest and 25. Else the lower rest wins the difference; a knocker
// whose rest is not lower is beaten: the other gets the difference and 25. The winner deals next.
func (g *state) score() {
	k := g.Knocker
	o := 1 - k
	r := [2]int{}
	r[k], r[o] = sum(g.Dead[k]), sum(g.Dead[o])
	x := row{Knocker: k, Rest: r}
	switch {
	case r[k] == 0:
		x.Winner, x.Points, x.Kind = k, r[o]+ginBonus, kindGin
	case r[o] > r[k]:
		x.Winner, x.Points, x.Kind = k, r[o]-r[k], kindKnock
	default:
		x.Winner, x.Points, x.Kind = o, r[k]-r[o]+ginBonus, kindUnder
	}
	g.Points[x.Winner] = min(g.Points[x.Winner]+x.Points, 1_000_000)
	g.Won[x.Winner]++
	g.Dealer = x.Winner
	g.endHand(x)
}

// void: the stock is down to two cards and nobody knocked: no score; the same dealer deals again.
func (g *state) void() {
	g.Last[g.Turn] += "; the stock is down to two"
	g.endHand(row{Winner: -1, Kind: kindVoid, Knocker: -1})
}

func (g *state) endHand(x row) {
	g.Sheet = append(g.Sheet, x)
	g.Step, g.Turn, g.Ready, g.Taken = stepScore, -1, [2]bool{}, []cards.Card{}
	switch {
	case g.Points[0] >= g.Goal || g.Points[1] >= g.Goal:
		w := 0
		if g.Points[1] > g.Points[0] {
			w = 1
		}
		g.finish(w)
	case len(g.Sheet) >= maxHands:
		w := -1
		if g.Points[0] != g.Points[1] {
			w = 0
			if g.Points[1] > g.Points[0] {
				w = 1
			}
		}
		g.finish(w)
	}
}

// finish: the game is over. The winner adds 100, each side 25 for each hand it won; a loser who won no hand
// doubles the winner's total.
func (g *state) finish(w int) {
	g.Over, g.Winner = true, w
	for p := range 2 {
		g.Totals[p] = g.Points[p] + handWin*g.Won[p]
	}
	if w >= 0 {
		g.Totals[w] += gameWin
		if g.Won[1-w] == 0 {
			g.Totals[w] *= 2
		}
		g.Wins[w] = min(g.Wins[w]+1, cards.MaxWins)
	}
	g.Games = min(g.Games+1, maxGames)
}

// Think: the tablet's next action. It reads only what its seat may know (knowFor) and decides outside the
// helper's lock.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Over || g.Turn < 0 || g.person(g.Turn) {
		return nil
	}
	p, n := g.Turn, g.Moves
	k := g.knowFor(p)
	lv := g.Level
	r := rand.New(rand.NewPCG(g.rnd.Uint64(), g.rnd.Uint64()))
	return func(ctx context.Context) func() {
		a := decide(k, lv, r)
		if !cards.Wait(ctx, cards.Pause) {
			return nil
		}
		return func() {
			if g.Moves != n || g.Over || g.Turn != p {
				return
			}
			if g.do(p, a) != nil {
				g.do(p, safe(g.knowFor(p))) // never stuck: the plainest legal action
			}
		}
	}
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.Check(levels, false); err != nil {
		return nil, err
	}
	if err := g.valid(); err != nil {
		return nil, err
	}
	g.rnd = cards.Reseed()
	return g, nil
}

var errSave = errors.New("bad save")

// valid tests a loaded game: every card once, the sizes of the hands for the step, whose word it is, the score.
func (g *state) valid() error {
	if g.Goal != 50 && g.Goal != 100 && g.Goal != 150 || g.Dealer < 0 || g.Dealer > 1 || g.FirstDealer < 0 ||
		g.FirstDealer > 1 || g.Games < 0 || g.Games > maxGames || len(g.Sheet) > maxHands || g.Winner < -1 ||
		g.Winner > 1 || g.Knocker < -1 || g.Knocker > 1 || g.Passes < 0 || g.Passes > 1 || g.Moves > 100_000 {
		return errSave
	}
	for p := range 2 {
		if g.Points[p] < 0 || g.Points[p] > 1_000_000 || g.Won[p] < 0 || g.Won[p] > maxHands || g.Totals[p] < 0 ||
			len(g.Last[p]) > 80 || cards.CheckText(g.Last[p]) != nil || g.Hands[p] == nil || g.Picks[p] == nil ||
			g.Discards[p] == nil || g.Melds[p] == nil || g.Dead[p] == nil {
			return errSave
		}
		if !cards.HasAll(g.Hands[p], g.Picks[p]) || !cards.HasAll(g.Pile, g.Discards[p]) || len(g.Discards[p]) > cards.Size || cards.CheckList(g.Discards[p], cards.Size) != nil ||
			cards.CheckList(g.Picks[p], dealt+1) != nil {
			return errSave
		}
	}
	if g.Stock == nil || g.Pile == nil || g.Down == nil || g.Taken == nil || g.Laid == nil || g.Sheet == nil ||
		len(g.Down) > 1 || len(g.Taken) > 1 || len(g.Stock) < lastTwo {
		return errSave
	}
	if cards.Check(cards.Deck52(), true, g.Hands[0], g.Hands[1], g.Stock, g.Pile, g.Down) != nil {
		return errSave
	}
	// the sheet: each row adds up to the points and the hands won
	pts, won := [2]int{}, [2]int{}
	for _, x := range g.Sheet {
		switch x.Kind {
		case kindVoid:
			if x.Winner != -1 || x.Knocker != -1 || x.Points != 0 || x.Rest != [2]int{} {
				return errSave
			}
			continue
		case kindKnock, kindGin, kindUnder:
		default:
			return errSave
		}
		if x.Winner < 0 || x.Winner > 1 || x.Knocker < 0 || x.Knocker > 1 || x.Rest[0] < 0 || x.Rest[1] < 0 ||
			x.Rest[0] > 100 || x.Rest[1] > 100 || x.Rest[x.Knocker] > maxKnock {
			return errSave
		}
		k, o := x.Rest[x.Knocker], x.Rest[1-x.Knocker]
		ok := x.Kind == kindGin && k == 0 && x.Winner == x.Knocker && x.Points == o+ginBonus ||
			x.Kind == kindKnock && k > 0 && o > k && x.Winner == x.Knocker && x.Points == o-k ||
			x.Kind == kindUnder && k > 0 && o <= k && x.Winner != x.Knocker && x.Points == k-o+ginBonus
		if !ok {
			return errSave
		}
		pts[x.Winner] += x.Points
		won[x.Winner]++
	}
	if pts != g.Points || won != g.Won {
		return errSave
	}
	if g.Over {
		return g.validOver()
	}
	if g.Points[0] >= g.Goal || g.Points[1] >= g.Goal || g.Totals != [2]int{} || g.Winner != -1 {
		return errSave
	}
	return g.validStep()
}

func (g *state) validOver() error {
	w := g.Winner
	lead := -1
	if g.Points[0] != g.Points[1] {
		lead = 0
		if g.Points[1] > g.Points[0] {
			lead = 1
		}
	}
	reached := g.Points[0] >= g.Goal || g.Points[1] >= g.Goal
	if w != lead || !reached && len(g.Sheet) < maxHands || reached && w < 0 || g.Step != stepScore || g.Turn != -1 {
		return errSave
	}
	t := [2]int{g.Points[0] + handWin*g.Won[0], g.Points[1] + handWin*g.Won[1]}
	if w >= 0 {
		t[w] += gameWin
		if g.Won[1-w] == 0 {
			t[w] *= 2
		}
	}
	if t != g.Totals {
		return errSave
	}
	return g.validHands()
}

// validHands: the hands for the step.
func (g *state) validHands() error {
	n := [2]int{len(g.Hands[0]), len(g.Hands[1])}
	switch g.Step {
	case stepDiscard:
		if n[g.Turn] != dealt+1 || n[1-g.Turn] != dealt || len(g.Down) != 0 {
			return errSave
		}
	case stepScore:
		if g.Knocker < 0 && (n != [2]int{dealt, dealt} || len(g.Down) != 0) {
			return errSave
		}
		if g.Knocker >= 0 && (n != [2]int{dealt, dealt} || len(g.Down) != 1) {
			return errSave
		}
	default:
		if n != [2]int{dealt, dealt} {
			return errSave
		}
	}
	if g.Knocker >= 0 {
		return g.validShown()
	}
	for p := range 2 {
		if len(g.Melds[p]) != 0 || len(g.Dead[p]) != 0 {
			return errSave
		}
	}
	if len(g.Laid) != 0 {
		return errSave
	}
	return nil
}

// validShown: after a knock the melds and the rests are the hands' own, each a real meld.
func (g *state) validShown() error {
	k := g.Knocker
	if g.Step != stepLayoff && g.Step != stepScore || len(g.Down) != 1 {
		return errSave
	}
	for p := range 2 {
		var all []cards.Card
		for _, m := range g.Melds[p] {
			if !isMeld(m) {
				return errSave
			}
			all = append(all, m...)
		}
		all = append(all, g.Dead[p]...)
		want := slices.Clone(g.Hands[p])
		if p == k {
			want = append(want, g.Laid...)
		} else {
			all = append(all, g.Laid...)
		}
		if len(all) != len(want) || !cards.HasAll(want, all) || cards.CheckList(all, cards.Size) != nil {
			return errSave
		}
	}
	if sum(g.Dead[k]) > maxKnock || len(g.Dead[k]) == 0 && len(g.Laid) > 0 || !cards.HasAll(g.Hands[1-k], g.Laid) {
		return errSave
	}
	if g.Step == stepLayoff && (g.Turn != 1-k || !g.canLayOff()) {
		return errSave
	}
	if g.Step == stepScore && g.Turn != -1 {
		return errSave
	}
	return nil
}

// validStep: whose word it is in each step.
func (g *state) validStep() error {
	switch g.Step {
	case stepFirst:
		want := 1 - g.Dealer
		if g.Passes == 1 {
			want = g.Dealer
		}
		if g.Turn != want || g.StockOnly || len(g.Taken) != 0 || len(g.Pile) != 1 || g.Knocker != -1 {
			return errSave
		}
	case stepDraw:
		if g.Turn < 0 || g.Turn > 1 || len(g.Taken) != 0 || g.Knocker != -1 || len(g.Pile) == 0 {
			return errSave
		}
	case stepDiscard:
		if g.Turn < 0 || g.Turn > 1 || g.StockOnly || g.Knocker != -1 ||
			len(g.Taken) == 1 && !cards.Has(g.Hands[g.Turn], g.Taken[0]) {
			return errSave
		}
	case stepLayoff:
		if g.Knocker < 0 || g.StockOnly {
			return errSave
		}
	case stepScore:
		if g.Turn != -1 || len(g.Sheet) == 0 || g.StockOnly {
			return errSave
		}
		if last := g.Sheet[len(g.Sheet)-1]; last.Knocker != g.Knocker || last.Winner >= 0 && last.Winner != g.Dealer {
			return errSave
		}
	default:
		return errSave
	}
	if g.Step != stepScore && g.Ready != [2]bool{} {
		return errSave
	}
	if g.Step != stepFirst && g.Passes != 0 {
		return errSave
	}
	return g.validHands()
}
