package durak

import (
	"encoding/json"
	"errors"
	"sort"

	"gamespaper/kit/cards"
)

// view is what one seat sees: its own hand, the table, the trump, counts of the stock, the gone cards and every
// other hand. Never a face of another hand or of the stock, except the trump card while it lies under the stock.
type view struct {
	cards.Common
	Places    int          `json:"places"`
	Trump     int          `json:"trump"`     // the trump suit
	TrumpCard []cards.Card `json:"trumpCard"` // 0 or 1: the face-up card under the stock, while it lies there
	Table     []shownPair  `json:"table"`
	GoneCount int          `json:"goneCount"`
	Others    []other      `json:"others"` // the other places, in turn from my left
	Role      string       `json:"role"`   // "attack", "defend", "throw" (I may add), "" (I wait), "out"
	Step      string       `json:"step"`
	Limit     int          `json:"limit"`
	Room      int          `json:"room"`     // attack cards that may still come this bout
	Playable  []int        `json:"playable"` // places in Hand of the cards I may lay now
	Beats     [][]int      `json:"beats"`    // per place in Hand: the places on the table that card may beat now
	CanTake   bool         `json:"canTake"`
	CanDone   bool         `json:"canDone"`
	Mine      string       `json:"mine"`  // what I did last
	Fools     int          `json:"fools"` // games I lost as the fool
	Games     int          `json:"games"`
	Why       string       `json:"why"` // at the end: who is the fool
}

// other: one other place as a seat sees it.
type other struct {
	Name  string `json:"name"`  // "Left", "Across", "Right"
	Who   string `json:"who"`   // "tablet" or "person"
	Count int    `json:"count"` // cards in hand
	Role  string `json:"role"`  // "attack", "defend", ""
	Turn  bool   `json:"turn"`
	Out   bool   `json:"out"`
	Fool  bool   `json:"fool"`
	Last  string `json:"last"`
	Fools int    `json:"fools"`
}

func (g *state) View() any { return g.ViewFor(0) }

// sortHand: by suit, the trumps apart at the right end; low to high within a suit.
func sortHand(h []cards.Card, t int) []cards.Card {
	order := [4]int{0, 1, 3, 2} // spades, hearts, clubs, diamonds: the colours alternate
	key := func(c cards.Card) int {
		s := order[c.Suit()]
		if c.Suit() == t {
			s = 4
		}
		return s*20 + high(c)
	}
	out := append([]cards.Card{}, h...)
	sort.SliceStable(out, func(i, j int) bool { return key(out[i]) < key(out[j]) })
	return out
}

// shownPair: one attack card and the card that beat it, as the screen gets it (By empty while open).
type shownPair struct {
	A  cards.Card   `json:"a"`
	By []cards.Card `json:"by"`
}

// names of the other places by their offset to my left, at a table of n.
func placeName(off, n int) string {
	switch {
	case n == 2 || n == 4 && off == 2:
		return "Across"
	case off == 1:
		return "Left"
	}
	return "Right"
}

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat >= g.Seats() {
		seat = 0
	}
	me := g.place(seat)
	hand := sortHand(g.Hands[me], g.trump())
	theirs := 0
	if g.Mode == cards.Linked {
		theirs = len(g.Hands[g.place(1-seat)])
	} else {
		for p := 1; p < g.N; p++ {
			theirs += len(g.Hands[p])
		}
	}
	_, w := g.Outcome()
	v := view{
		Common: g.Common(seat, g.Over, w, g.Turn == me, hand, theirs, len(g.Stock)),
		Places: g.N, Trump: g.trump(), TrumpCard: []cards.Card{}, Table: []shownPair{},
		GoneCount: len(g.Gone), Others: []other{}, Step: g.Step, Limit: g.Limit, Playable: []int{}, Beats: [][]int{},
		Mine: g.Last[me], Fools: g.Fools[me], Games: g.Games,
	}
	for _, x := range g.Table {
		sp := shownPair{A: x.A, By: []cards.Card{}}
		if x.Beaten {
			sp.By = append(sp.By, x.B)
		}
		v.Table = append(v.Table, sp)
	}
	if len(g.Stock) > 0 {
		v.TrumpCard = append(v.TrumpCard, g.TrumpCard)
	}
	b := g.bout()
	if !g.Over {
		v.Room = max(0, b.room())
	}
	for i := 1; i < g.N; i++ {
		p := (me + i) % g.N
		o := other{Name: placeName(i, g.N), Who: "tablet", Count: len(g.Hands[p]), Turn: g.Turn == p && !g.Over,
			Out: !g.active(p) && !(g.Over && g.Fool == p), Fool: g.Over && g.Fool == p, Last: g.Last[p], Fools: g.Fools[p]}
		if g.person(p) {
			o.Who = "person"
		}
		if !g.Over {
			o.Role = g.roleOf(p)
		}
		v.Others = append(v.Others, o)
	}
	switch {
	case g.Over:
	case !g.active(me):
		v.Role = "out"
	default:
		v.Role = g.roleOf(me)
	}
	if v.MyTurn {
		for i, c := range hand {
			ok := false
			switch g.Step {
			case stepLead:
				ok = true
			case stepDefend:
				ok = len(b.canBeat(c)) > 0
			default:
				ok = cards.Has(b.canAdd(me), c)
			}
			if ok {
				v.Playable = append(v.Playable, i)
			}
		}
		v.CanTake = g.Step == stepDefend
		v.CanDone = g.Step == stepThrow || g.Step == stepPile
		if g.Step == stepDefend {
			for _, c := range hand {
				v.Beats = append(v.Beats, append([]int{}, b.canBeat(c)...))
			}
		}
		if g.Step == stepThrow || g.Step == stepPile {
			v.Role = "throw"
		}
	}
	if g.Over {
		v.Why = g.why(me)
	}
	v.Status = g.status(me, v)
	return v
}

// roleOf: "attack" for the attacker, "defend" for the defender, else "".
func (g *state) roleOf(p int) string {
	switch p {
	case g.Attacker:
		return "attack"
	case g.Defender:
		return "defend"
	}
	return ""
}

// nameOf: how place p is named on the screen of place me.
func (g *state) nameOf(p, me int) string {
	if p == me {
		return "You"
	}
	return placeName((p-me+g.N)%g.N, g.N)
}

// why: the end of the game in one sentence for place me.
func (g *state) why(me int) string {
	switch {
	case g.Fool < 0 && g.Moves >= maxMoves:
		return "The game ran too long: a draw."
	case g.Fool < 0:
		return "The last attack was beaten with the last card: a draw."
	case g.Fool == me:
		return "You hold the last cards: you are the fool."
	}
	return g.nameOf(g.Fool, me) + " holds the last cards and is the fool."
}

func (g *state) status(me int, v view) string {
	if g.Over {
		return v.Why
	}
	if !v.MyTurn {
		if !g.active(me) {
			return "You are out of cards and safe."
		}
		return g.nameOf(g.Turn, me) + " is playing."
	}
	switch g.Step {
	case stepLead:
		return "Attack: tap a card, or several of one rank, then Attack."
	case stepDefend:
		return "Defend: beat each card, or Take."
	case stepThrow:
		return "All beaten. Add a card of a rank on the table, or Done."
	}
	return g.nameOf(g.Defender, me) + " takes. Add fitting cards, or Done."
}

// CheckView tests a view that a game room sent, before the screen gets it: strict shape, bounded counts.
func CheckView(b json.RawMessage) error {
	var v view
	if err := cards.DecodeView(b, &v); err != nil {
		return err
	}
	if err := v.CheckCommon(levels); err != nil {
		return err
	}
	ok := v.Places >= 2 && v.Places <= maxPlaces && v.Trump >= 0 && v.Trump <= 3 && len(v.TrumpCard) <= 1 &&
		len(v.Table) <= maxBout && v.GoneCount >= 0 && v.GoneCount <= 36 && len(v.Others) == v.Places-1 &&
		len(v.Hand) <= 36 && v.TheirCount <= 36 && v.StockCount <= 36 && v.Limit >= 0 && v.Limit <= maxBout &&
		v.Room >= 0 && v.Room <= maxBout && (len(v.Beats) == 0 || len(v.Beats) == len(v.Hand)) &&
		v.Fools >= 0 && v.Fools <= maxGames && v.Games >= 0 && v.Games <= maxGames
	if !ok {
		return errors.New("bad view")
	}
	switch v.Role {
	case "", "attack", "defend", "throw", "out":
	default:
		return errors.New("bad view")
	}
	switch v.Step {
	case stepLead, stepDefend, stepThrow, stepPile, stepCount:
	default:
		return errors.New("bad view")
	}
	if err := cards.CheckIndexes(v.Playable, len(v.Hand)); err != nil {
		return err
	}
	for _, bs := range v.Beats {
		if err := cards.CheckIndexes(bs, len(v.Table)); err != nil {
			return err
		}
	}
	laid := []cards.Card{}
	for _, x := range v.Table {
		if len(x.By) > 1 {
			return errors.New("bad view")
		}
		laid = append(laid, x.A)
		laid = append(laid, x.By...)
	}
	if err := cards.Check(cards.Deck36(), false, v.Hand, v.TrumpCard, laid); err != nil {
		return err
	}
	for _, o := range v.Others {
		if o.Count < 0 || o.Count > 36 || o.Fools < 0 || o.Fools > maxGames || o.Who != "tablet" && o.Who != "person" ||
			o.Role != "" && o.Role != "attack" && o.Role != "defend" {
			return errors.New("bad view")
		}
		for _, s := range []string{o.Name, o.Last} {
			if err := cards.CheckText(s); err != nil {
				return err
			}
		}
	}
	for _, s := range []string{v.Mine, v.Why} {
		if err := cards.CheckText(s); err != nil {
			return err
		}
	}
	return nil
}
