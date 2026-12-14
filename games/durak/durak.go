// Package durak is Durak, the old Russian game of attack and defence, in its throw-in form: 36 cards, six to ace,
// two to four places, each for itself. The card under the stock names the trump. An attacker lays a card or
// several of one rank; the defender on the attacker's left beats each with a higher card of its suit or a trump,
// or takes the table. The attackers may throw in cards of the ranks on the table. Hands fill up to six after each
// bout. With the stock empty a place without cards is out; the last place that holds cards is the fool.
//
// The places are 0 to N-1 in the order of play: the attack goes from place p to place p+1, its left. Against the
// tablet one person sits at place 0 and the tablet plays the other places. Linked through the game room two
// people sit at place 0 and place N/2 (seats 0 and 1); the room plays the other places (Think). Not on one
// tablet: the hands are secret.
package durak

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"strconv"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "durak", Title: "Durak",
		Blurb: "Attack, defend, do not be the fool. Against the tablet or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

const (
	levels    = 3
	maxPlaces = 4
	maxGames  = 100_000
	maxMoves  = 3000 // actions in one game: taking back and forth could go on for ever; then the game is a draw
)

type state struct {
	cards.Match
	N         int                     `json:"n"` // places at the table, 2 to 4
	Hands     [maxPlaces][]cards.Card `json:"hands"`
	Stock     []cards.Card            `json:"stock"` // Stock[0] lies face up under the stock (the trump card); the last is the top
	TrumpCard cards.Card              `json:"trumpCard"`
	Gone      []cards.Card            `json:"gone"`  // the cards of beaten bouts, out of the game
	Known     [maxPlaces][]cards.Card `json:"known"` // cards every place saw go into a hand (a take, the trump card), still held
	Table     []pair                  `json:"table"`
	Attacker  int                     `json:"attacker"`
	Defender  int                     `json:"defender"`
	Limit     int                     `json:"limit"`
	Step      string                  `json:"step"`
	Turn      int                     `json:"turn"`
	FirstBout bool                    `json:"firstBout"`
	Fools     [maxPlaces]int          `json:"fools"` // games each place lost
	Games     int                     `json:"games"` // games finished
	Draws     int                     `json:"draws"`
	Fool      int                     `json:"fool"`  // the fool of this game once it is over, -1 none (a draw, or not over)
	Loser     int                     `json:"loser"` // the fool of the last finished game, -1 none: who defends first next
	Over      bool                    `json:"over"`
	Last      [maxPlaces]string       `json:"last"` // what each place did last, without the faces of cards
	rnd       *rand.Rand
}

type options struct {
	cards.Options
	Seats int `json:"seats"` // places at the table, 2 to 4
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{cards.Defaults(), 2}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Match: cards.Match{Mode: o.Mode, Level: o.Level}, N: o.Seats, Fool: -1, Loser: -1}
	if err := g.Check(levels, false); err != nil {
		return nil, err
	}
	if g.N < 2 || g.N > maxPlaces {
		return nil, errors.New("bad settings")
	}
	g.rnd = g.Rand(rnd)
	g.deal()
	return g, nil
}

// place of a seat: seat 0 at place 0; in a linked game seat 1 sits at place N/2 (across at four).
func (g *state) place(seat int) int {
	if seat == 0 {
		return 0
	}
	return g.N / 2
}

// seatAt: the seat of a person's place, -1 for a place of the tablet.
func (g *state) seatAt(p int) int {
	switch {
	case p == 0:
		return 0
	case g.Mode == cards.Linked && p == g.N/2:
		return 1
	}
	return -1
}

// person tells whether a person (not the tablet) plays place p.
func (g *state) person(p int) bool { return g.seatAt(p) >= 0 }

// trump: the trump suit.
func (g *state) trump() int { return g.TrumpCard.Suit() }

// active: place p still plays: it holds cards, or the stock can give it some.
func (g *state) active(p int) bool {
	return p >= 0 && p < g.N && (len(g.Hands[p]) > 0 || len(g.Stock) > 0)
}

// deal: six cards each; the next card lies face up under the stock. In the first game the lowest trump attacks;
// later the place on the right of the last fool attacks, so the fool defends. A deal in which no hand holds a
// trump (and no fool is known) is dealt again.
func (g *state) deal() {
	for {
		d := cards.Deck36()
		cards.Shuffle(d, g.rnd)
		g.dealFrom(d)
		if g.firstAttacker() >= 0 {
			break
		}
	}
	g.startBout(g.firstAttacker())
}

// dealFrom deals a shuffled deck: the first cards to the places in turn, six each; the next card is the trump
// card, the bottom of the stock. Tests pass a fixed deck.
func (g *state) dealFrom(d []cards.Card) {
	for p := range maxPlaces {
		g.Hands[p], g.Known[p], g.Last[p] = []cards.Card{}, []cards.Card{}, ""
	}
	at := 0
	for range handOf {
		for p := range g.N {
			g.Hands[p] = append(g.Hands[p], d[at])
			at++
		}
	}
	rest := d[at:]
	g.Stock = make([]cards.Card, 0, len(rest))
	g.Stock = append(g.Stock, rest[0]) // the trump card, drawn last
	for i := len(rest) - 1; i >= 1; i-- {
		g.Stock = append(g.Stock, rest[i])
	}
	g.TrumpCard = rest[0]
	g.Gone, g.Table = []cards.Card{}, []pair{}
	g.FirstBout, g.Over, g.Fool, g.Moves = true, false, -1, 0
}

// firstAttacker: the place on the right of the last fool, else the place with the lowest trump; -1 when no hand
// holds a trump and no fool is known.
func (g *state) firstAttacker() int {
	if g.Loser >= 0 && g.Loser < g.N {
		return (g.Loser + g.N - 1) % g.N
	}
	best, at := 99, -1
	for p := range g.N {
		for _, c := range g.Hands[p] {
			if c.Suit() == g.trump() && high(c) < best {
				best, at = high(c), p
			}
		}
	}
	return at
}

// startBout: att leads against the next place on its left that still plays.
func (g *state) startBout(att int) {
	g.Attacker = att
	g.Defender = nextOf(att, g.N, g.active)
	lim := maxBout
	if g.FirstBout {
		lim = maxFirst
	}
	g.Limit = min(lim, len(g.Hands[g.Defender]))
	g.Table, g.Step, g.Turn = []pair{}, stepLead, att
}

// bout: the bout's view of the game; the game takes it back with setBout.
func (g *state) bout() *bout {
	b := &bout{N: g.N, Trump: g.trump(), Table: append([]pair{}, g.Table...), Attacker: g.Attacker, Defender: g.Defender,
		Limit: g.Limit, Step: g.Step, Turn: g.Turn}
	for p := range g.N {
		b.Hands[p] = append([]cards.Card{}, g.Hands[p]...)
	}
	return b
}

func (g *state) setBout(b *bout) {
	for p := range g.N {
		g.Hands[p] = b.Hands[p]
		g.Known[p] = keep(g.Known[p], g.Hands[p])
	}
	g.Table, g.Step, g.Turn = b.Table, b.Step, b.Turn
}

// keep: the cards of known that are still in hand.
func keep(known, hand []cards.Card) []cards.Card {
	out := []cards.Card{}
	for _, c := range known {
		if cards.Has(hand, c) {
			out = append(out, c)
		}
	}
	return out
}

// endBout: the table leaves the game (beaten) or goes to the defender (taken); the hands fill up from the stock,
// the attacker first, the defender last; then the game ends or the next bout starts.
func (g *state) endBout(how int) {
	laid := g.bout().laid()
	def := g.Defender
	if how == taken {
		g.Hands[def] = append(g.Hands[def], laid...)
		g.Known[def] = append(g.Known[def], laid...)
	} else {
		g.Gone = append(g.Gone, laid...)
	}
	g.Table = []pair{}
	order := []int{g.Attacker}
	for i := 1; i < g.N; i++ {
		if q := (g.Attacker + i) % g.N; q != def {
			order = append(order, q)
		}
	}
	order = append(order, def)
	for _, p := range order {
		for len(g.Hands[p]) < handOf && len(g.Stock) > 0 {
			c := cards.Draw(&g.Stock, 1)[0]
			g.Hands[p] = append(g.Hands[p], c)
			if c == g.TrumpCard {
				g.Known[p] = append(g.Known[p], c)
			}
		}
	}
	g.FirstBout = false
	holding := []int{}
	for p := range g.N {
		if len(g.Hands[p]) > 0 {
			holding = append(holding, p)
		}
	}
	if len(g.Stock) == 0 && len(holding) <= 1 {
		fool := -1
		if len(holding) == 1 {
			fool = holding[0]
		}
		g.finish(fool)
		return
	}
	next := def
	if how == taken || !g.active(def) {
		next = nextOf(def, g.N, g.active)
	}
	g.startBout(next)
}

// finish: the game is over; fool lost it (-1: nobody holds a card, a draw).
func (g *state) finish(fool int) {
	g.Over, g.Fool, g.Step, g.Turn = true, fool, stepCount, -1
	g.Games = min(g.Games+1, maxGames)
	if fool < 0 {
		g.Draws = min(g.Draws+1, maxGames)
		g.Loser = -1 // after a draw the lowest trump leads again
	} else {
		g.Fools[fool] = min(g.Fools[fool]+1, maxGames)
		g.Loser = fool
	}
	if _, w := g.Outcome(); w >= 0 {
		g.Wins[w] = min(g.Wins[w]+1, cards.MaxWins)
	}
}

// Outcome tells the room whether the game is over and who won (kit.Ender). Linked: the person who is not the
// fool; when a place of the room is the fool, or nobody, both people escaped: no winner. Against the tablet: the
// person wins unless the person is the fool.
func (g *state) Outcome() (bool, int) {
	if !g.Over {
		return false, -1
	}
	if g.Fool < 0 {
		return true, -1
	}
	s := g.seatAt(g.Fool)
	if g.Mode == cards.Linked {
		if s < 0 {
			return true, -1
		}
		return true, 1 - s
	}
	if s == 0 {
		return true, 1
	}
	return true, 0
}

// FirstSeat: the seat whose person acts first (kit.Starter); the room seats the inviting tablet there.
func (g *state) FirstSeat() int { return 0 }

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

type action struct {
	Lead  []cards.Card `json:"lead"`
	Beat  *cards.Card  `json:"beat"`
	On    *int         `json:"on"` // the place on the table of the card to beat
	Take  bool         `json:"take"`
	Add   *cards.Card  `json:"add"`
	Done  bool         `json:"done"`
	Again bool         `json:"again"`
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
	if !cards.One(a.Lead != nil, a.Beat != nil, a.Take, a.Add != nil, a.Done, a.Again) || (a.On != nil) != (a.Beat != nil) {
		return kit.Errorf("unknown action")
	}
	if a.Again {
		if !g.Over {
			return kit.Errorf("the game is not over")
		}
		if g.WantAgain(seat) {
			g.deal()
		}
		return nil
	}
	if g.Over {
		return kit.Errorf("the game is over")
	}
	return g.do(g.place(seat), a)
}

// do applies one action of place p: the person's, or the tablet's through Think.
func (g *state) do(p int, a action) error {
	if g.Turn != p {
		return kit.Errorf("wait for your turn")
	}
	b := g.bout()
	res := refused
	switch {
	case a.Lead != nil:
		if g.Step != stepLead {
			return kit.Errorf("%s", g.notNow())
		}
		if cards.CheckList(a.Lead, maxBout) != nil || len(a.Lead) == 0 {
			return kit.Errorf("lay one card, or several of one rank")
		}
		for _, c := range a.Lead {
			if !cards.Has(g.Hands[p], c) {
				return kit.Errorf("that card is not in your hand")
			}
			if c.Rank() != a.Lead[0].Rank() {
				return kit.Errorf("lay one card, or several of one rank")
			}
		}
		if len(a.Lead) > g.Limit {
			return kit.Errorf("%s", g.limitWords())
		}
		res = b.lead(a.Lead)
		g.Last[p] = "attacked with " + plural(len(a.Lead), "card", "cards")
	case a.Beat != nil:
		if g.Step != stepDefend || p != g.Defender {
			return kit.Errorf("%s", g.notNow())
		}
		i := *a.On
		if !cards.Has(g.Hands[p], *a.Beat) {
			return kit.Errorf("that card is not in your hand")
		}
		if i < 0 || i >= len(g.Table) || g.Table[i].Beaten {
			return kit.Errorf("that card on the table is beaten already")
		}
		if !beats(*a.Beat, g.Table[i].A, g.trump()) {
			return kit.Errorf("%s", beatWords(g.Table[i].A, g.trump()))
		}
		res = b.beat(*a.Beat, i)
		g.Last[p] = "beat a card"
	case a.Take:
		if g.Step != stepDefend || p != g.Defender {
			return kit.Errorf("only the defender takes")
		}
		res = b.take()
		g.Last[p] = "takes the cards"
	case a.Add != nil:
		if g.Step != stepThrow && g.Step != stepPile {
			return kit.Errorf("%s", g.notNow())
		}
		c := *a.Add
		if !cards.Has(g.Hands[p], c) {
			return kit.Errorf("that card is not in your hand")
		}
		if !b.onTable(c.Rank()) {
			return kit.Errorf("add only a rank that lies on the table")
		}
		if b.room() <= 0 {
			return kit.Errorf("%s", g.limitWords())
		}
		res = b.add(p, c)
		g.Last[p] = "added a card"
	default:
		if g.Step != stepThrow && g.Step != stepPile {
			return kit.Errorf("%s", g.notNow())
		}
		res = b.done(p)
		g.Last[p] = "is done"
	}
	if res == refused {
		return kit.Errorf("not now")
	}
	g.setBout(b)
	g.Moves++
	if res != goesOn {
		g.endBout(res)
	}
	if !g.Over && g.Moves >= maxMoves {
		g.finish(-1)
	}
	return nil
}

// notNow: why an action does not fit the step.
func (g *state) notNow() string {
	switch g.Step {
	case stepLead:
		return "attack first: lay one card, or several of one rank"
	case stepDefend:
		return "beat a card or take"
	case stepThrow:
		return "every card is beaten: add a card of a rank on the table, or Done"
	}
	return "the defender takes: add a fitting card, or Done"
}

func (g *state) limitWords() string {
	return "this bout holds at most " + plural(g.Limit, "attack card", "attack cards")
}

// beatWords: the rule a refused beat breaks.
func beatWords(a cards.Card, t int) string {
	if a.Suit() == t {
		return "a trump is beaten only by a higher trump"
	}
	return "beat with a higher " + cards.SuitName(a.Suit())[:len(cards.SuitName(a.Suit()))-1] + " or a trump"
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

// Think: the next action of a place the tablet plays. It reads only what that place may know (knowFor) and
// decides outside the helper's lock.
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

// Seats: 2 people in a linked game, else 1 (kit.Seated).
func (g *state) Seats() int { return g.Match.Seats() }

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

// valid tests a loaded game: every card once, the sizes and places of the bout, the step and whose word it is.
func (g *state) valid() error {
	if g.N < 2 || g.N > maxPlaces || g.Games < 0 || g.Games > maxGames || g.Draws < 0 || g.Draws > g.Games ||
		g.Fool < -1 || g.Fool >= g.N || g.Loser < -1 || g.Loser >= g.N || !g.TrumpCard.Valid() ||
		g.Moves > maxMoves || len(g.Table) > maxBout {
		return errSave
	}
	sum := g.Draws
	for p := range maxPlaces {
		if g.Fools[p] < 0 || g.Fools[p] > maxGames || p >= g.N && (len(g.Hands[p]) > 0 || len(g.Known[p]) > 0 || g.Fools[p] > 0) ||
			len(g.Last[p]) > 40 || cards.CheckText(g.Last[p]) != nil {
			return errSave
		}
		sum += g.Fools[p]
		if p < g.N && !cards.HasAll(g.Hands[p], g.Known[p]) {
			return errSave
		}
	}
	if sum != g.Games {
		return errSave
	}
	piles := [][]cards.Card{g.Stock, g.Gone, g.bout().laid()}
	for p := range g.N {
		piles = append(piles, g.Hands[p])
		if cards.CheckList(g.Known[p], cards.Size) != nil {
			return errSave
		}
	}
	if err := cards.Check(cards.Deck36(), true, piles...); err != nil {
		return err
	}
	if len(g.Stock) > 0 && g.Stock[0] != g.TrumpCard {
		return errSave
	}
	if g.Over {
		if g.Step != stepCount || g.Turn != -1 {
			return errSave
		}
		if g.Moves >= maxMoves && g.Fool == -1 {
			return nil // a game that ran too long ends where it stood: a draw
		}
		if len(g.Table) > 0 || len(g.Stock) > 0 {
			return errSave
		}
		holding := 0
		for p := range g.N {
			if len(g.Hands[p]) > 0 {
				holding++
				if p != g.Fool {
					return errSave
				}
			}
		}
		if holding == 0 && g.Fool >= 0 {
			return errSave
		}
		return nil
	}
	if g.Fool != -1 || g.Attacker < 0 || g.Attacker >= g.N || g.Defender < 0 || g.Defender >= g.N ||
		g.Attacker == g.Defender || g.Defender != nextOf(g.Attacker, g.N, g.active) || g.Limit < 1 ||
		g.Limit > maxBout || g.FirstBout && g.Limit > maxFirst || len(g.Table) > g.Limit ||
		g.Turn < 0 || g.Turn >= g.N {
		return errSave
	}
	b := g.bout()
	open := len(b.open())
	if len(g.Hands[g.Defender])+len(g.Table)-open < g.Limit {
		// the defender held at least Limit cards when the bout began: what it holds now plus the beats it laid
		return errSave
	}
	for i, x := range g.Table {
		if !x.A.Valid() || x.Beaten && (!x.B.Valid() || !beats(x.B, x.A, g.trump())) || !x.Beaten && x.B != 0 {
			return errSave
		}
		if i > 0 && !b.onTableBefore(x.A.Rank(), i) && !(g.leadSize() > i) {
			return errSave
		}
	}
	switch g.Step {
	case stepLead:
		if len(g.Table) > 0 || g.Turn != g.Attacker || len(g.Hands[g.Attacker]) == 0 {
			return errSave
		}
	case stepDefend:
		if open == 0 || g.Turn != g.Defender {
			return errSave
		}
	case stepThrow, stepPile:
		if g.Step == stepThrow && open > 0 || g.Step == stepPile && open == 0 || g.Turn == g.Defender ||
			len(b.canAdd(g.Turn)) == 0 {
			return errSave
		}
	default:
		return errSave
	}
	return nil
}

// leadSize: how many cards of the first rank opened the bout (a lead of several cards of one rank).
func (g *state) leadSize() int {
	n := 0
	for _, x := range g.Table {
		if x.A.Rank() != g.Table[0].A.Rank() {
			break
		}
		n++
	}
	return n
}
