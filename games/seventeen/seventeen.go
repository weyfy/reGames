// Package seventeen is Seventeen and four: one person against the tablet as the dealer, for play chips only.
// Each round uses one fresh pack of 52, shuffled with the kit's random source. The person and the dealer get
// two cards each; one of the dealer's cards lies face down. The person draws cards to come near 21 without
// going over; then the dealer draws to 16 and stands on every 17. The higher count wins; an equal count
// gives the stake back.
//
// Fixed points of this build (rules.md): an ace counts 1 or 11, pictures 10. Two cards making 21 at the deal
// pay 3 to 2 (a half chip rounds up); the dealer looks at the face-down card when the deal is made, and
// 21 from two cards there ends the round at once. Double: on the first two cards, the stake once more, then
// exactly one card. Split: two cards of the same rank, once, with the stake once more; no double after a
// split; split aces get one card each; 21 from two cards after a split counts as 21, not as 3 to 2. No side
// stakes. 100 chips to start; stakes 1, 5, 10 or 25; at 0 chips "New stack" gives 100 again.
package seventeen

import (
	"encoding/json"
	"math/rand/v2"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// Def lists the game. Without Ways: one person against the dealer, no "Who plays?" row and no level.
func Def() kit.Def {
	return kit.Def{ID: "seventeen", Title: "Seventeen and four",
		Blurb: "Come near 21 against the dealer. Play chips only.",
		New:   newGame, Load: load}
}

const (
	start    = 100       // chips of a fresh stack
	maxChips = 1_000_000 // a save with more is refused; play stops raising the stack there
	maxRound = 100_000_000
)

// stakes: the stakes the stake row offers.
var stakes = []int{1, 5, 10, 25}

func okStake(s int) bool {
	for _, x := range stakes {
		if s == x {
			return true
		}
	}
	return false
}

// hand is one hand of the person: two hands after a split.
type hand struct {
	Cards   []cards.Card `json:"cards"`
	Stake   int          `json:"stake"`
	Doubled bool         `json:"doubled"`
	Done    bool         `json:"done"` // stood, over 21, 21, doubled, or a split ace with its one card
	// The end of the round: "win", "loss", "push" or "natural" (21 from the deal, 3 to 2); "" while open.
	Result string `json:"result"`
	Back   int    `json:"back"` // chips that came back to the stack at the end: stake and win
}

type state struct {
	Chips  int          `json:"chips"`  // the stack, without the stakes on the table
	High   int          `json:"high"`   // the highest stack since the last fresh stack
	Rounds int          `json:"rounds"` // rounds played since the last fresh stack
	Stake  int          `json:"stake"`  // the stake the next round uses
	Play   bool         `json:"play"`   // a round runs: the person's turn
	Pack   []cards.Card `json:"pack"`   // the cards not dealt yet; the last is the top
	Dealer []cards.Card `json:"dealer"` // the second card lies face down while Play
	Hands  []hand       `json:"hands"`  // empty before the first round
	At     int          `json:"at"`     // the hand in play
	Net    int          `json:"net"`    // the last round: chips won (above 0) or lost (below 0)
	Stacks int          `json:"stacks"` // fresh stacks taken after the first
	rnd    *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	var o struct{}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Chips: start, High: start, Stake: 10, Pack: []cards.Card{}, Dealer: []cards.Card{}, Hands: []hand{}, rnd: rnd}
	return g, nil
}

// value: the count of a card, an ace as 1.
func value(c cards.Card) int { return min(c.Rank(), 10) }

// count: the best count of cards, and whether an ace counts 11 in it (a soft count).
func count(cs []cards.Card) (int, bool) {
	n, ace := 0, false
	for _, c := range cs {
		n += value(c)
		ace = ace || c.Rank() == cards.Ace
	}
	if ace && n+10 <= 21 {
		return n + 10, true
	}
	return n, false
}

// natural: 21 from the two cards of the deal (not after a split).
func (g *state) natural(h hand) bool {
	n, _ := count(h.Cards)
	return len(g.Hands) == 1 && len(h.Cards) == 2 && n == 21
}

func dealerNatural(cs []cards.Card) bool { n, _ := count(cs); return len(cs) == 2 && n == 21 }

func (g *state) draw() cards.Card { return cards.Draw(&g.Pack, 1)[0] }

// What the person may do now.
func (g *state) canCard() bool  { return g.Play && !g.Hands[g.At].Done }
func (g *state) canStand() bool { return g.canCard() }
func (g *state) canDouble() bool {
	return g.canCard() && len(g.Hands) == 1 && len(g.Hands[0].Cards) == 2 && g.Chips >= g.Hands[0].Stake
}
func (g *state) canSplit() bool {
	if !g.canCard() || len(g.Hands) != 1 {
		return false
	}
	h := g.Hands[0]
	return len(h.Cards) == 2 && h.Cards[0].Rank() == h.Cards[1].Rank() && g.Chips >= h.Stake
}

// deal starts a round with the chosen stake: a fresh pack, two cards each.
func (g *state) deal() {
	p := cards.Deck52()
	cards.Shuffle(p, g.rnd)
	g.begin(p)
}

// begin deals from a given pack (the last card is the top): the tests stack it.
func (g *state) begin(pack []cards.Card) {
	g.Pack = pack
	g.Chips -= g.Stake
	g.Hands = []hand{{Cards: []cards.Card{}, Stake: g.Stake}}
	g.Dealer = []cards.Card{}
	g.At, g.Net, g.Play = 0, 0, true
	for range 2 {
		g.Hands[0].Cards = append(g.Hands[0].Cards, g.draw())
		g.Dealer = append(g.Dealer, g.draw())
	}
	// The dealer looks at the face-down card: 21 from two cards on either side ends the round at once.
	if g.natural(g.Hands[0]) || dealerNatural(g.Dealer) {
		g.finish(false)
	}
}

// next moves to the next open hand; when none is left, the dealer plays and the round ends.
func (g *state) next() {
	for g.At < len(g.Hands) && g.Hands[g.At].Done {
		g.At++
	}
	if g.At < len(g.Hands) {
		return
	}
	g.At = len(g.Hands) - 1
	live := false
	for _, h := range g.Hands {
		n, _ := count(h.Cards)
		live = live || n <= 21
	}
	g.finish(live)
}

// finish: the dealer draws (when a hand of the person still stands), then each hand is paid.
func (g *state) finish(dealerDraws bool) {
	if dealerDraws {
		for {
			if n, _ := count(g.Dealer); n >= 17 {
				break
			}
			g.Dealer = append(g.Dealer, g.draw())
		}
	}
	back := 0
	for i := range g.Hands {
		h := &g.Hands[i]
		h.Done = true
		h.Result = result(g, *h)
		h.Back = payBack(h.Result, h.Stake)
		back += h.Back
		g.Net += h.Back - h.Stake
	}
	g.Chips = min(g.Chips+back, maxChips)
	g.High = max(g.High, g.Chips)
	g.Play = false
	g.Rounds = min(g.Rounds+1, maxRound)
	if g.Chips > 0 && g.Stake > g.Chips {
		g.Stake = fitStake(g.Chips)
	}
}

// payBack: the chips a hand brings back to the stack, the stake included.
func payBack(result string, stake int) int {
	switch result {
	case "win":
		return 2 * stake
	case "push":
		return stake
	case "natural":
		return stake + (3*stake+1)/2 // 3 to 2; a half chip rounds up
	}
	return 0
}

// fitStake: the largest stake the stack can pay.
func fitStake(chips int) int {
	s := stakes[0]
	for _, x := range stakes {
		if x <= chips {
			s = x
		}
	}
	return s
}

type action struct {
	Deal   int  `json:"deal"`   // start a round with this stake
	Card   bool `json:"card"`   // one more card
	Stand  bool `json:"stand"`  // no more cards on this hand
	Double bool `json:"double"` // the stake once more and exactly one card
	Split  bool `json:"split"`  // two hands of the pair
	Again  bool `json:"again"`  // a new stack of 100, at 0 chips
}

func (g *state) Act(raw json.RawMessage) error {
	var a action
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	n := 0
	for _, b := range []bool{a.Deal != 0, a.Card, a.Stand, a.Double, a.Split, a.Again} {
		if b {
			n++
		}
	}
	if n != 1 {
		return kit.Errorf("unknown action")
	}
	switch {
	case a.Again:
		if g.Play || g.Chips > 0 {
			return kit.Errorf("a new stack comes only at 0 chips")
		}
		g.Chips, g.High, g.Rounds, g.Stake, g.Net = start, start, 0, 10, 0
		g.Hands, g.Dealer, g.Pack, g.At = []hand{}, []cards.Card{}, []cards.Card{}, 0
		g.Stacks = min(g.Stacks+1, maxRound)
		return nil
	case a.Deal != 0:
		if g.Play {
			return kit.Errorf("finish this round first")
		}
		if !okStake(a.Deal) {
			return kit.Errorf("the stakes are 1, 5, 10 and 25")
		}
		if a.Deal > g.Chips {
			return kit.Errorf("not enough chips for this stake")
		}
		g.Stake = a.Deal
		g.deal()
		return nil
	}
	if !g.Play {
		return kit.Errorf("choose a stake and deal first")
	}
	h := &g.Hands[g.At]
	switch {
	case a.Card:
		if !g.canCard() {
			return kit.Errorf("no card now")
		}
		h.Cards = append(h.Cards, g.draw())
		if c, _ := count(h.Cards); c >= 21 {
			h.Done = true
		}
	case a.Stand:
		if !g.canStand() {
			return kit.Errorf("no stand now")
		}
		h.Done = true
	case a.Double:
		if !g.canDouble() {
			return kit.Errorf("double only on the first two cards, with chips for it")
		}
		g.Chips -= h.Stake
		h.Stake *= 2
		h.Doubled = true
		h.Cards = append(h.Cards, g.draw())
		h.Done = true
	case a.Split:
		if !g.canSplit() {
			return kit.Errorf("split only a pair, once, with chips for it")
		}
		g.Chips -= h.Stake
		a, b := h.Cards[0], h.Cards[1]
		g.Hands = []hand{{Cards: []cards.Card{a, g.draw()}, Stake: h.Stake}, {Cards: []cards.Card{b}, Stake: h.Stake}}
		g.Hands[1].Cards = append(g.Hands[1].Cards, g.draw())
		aces := a.Rank() == cards.Ace
		for i := range g.Hands {
			c, _ := count(g.Hands[i].Cards)
			g.Hands[i].Done = aces || c >= 21
		}
	}
	g.next()
	return nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// load: a save is hostile. Every number, every card and every length is checked, and the round must be one
// the rules can reach.
func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if g.Pack == nil || g.Dealer == nil || g.Hands == nil {
		return nil, kit.Errorf("bad save")
	}
	bad := g.Chips < 0 || g.Chips > maxChips || g.High < start || g.High > maxChips || g.High < g.Chips ||
		g.Rounds < 0 || g.Rounds > maxRound || g.Stacks < 0 || g.Stacks > maxRound || !okStake(g.Stake) ||
		len(g.Hands) > 2 || g.At < 0 || g.At > max(0, len(g.Hands)-1) || g.Net < -50 || g.Net > 50
	if bad {
		return nil, kit.Errorf("bad save")
	}
	piles := [][]cards.Card{g.Pack, g.Dealer}
	for _, h := range g.Hands {
		if h.Cards == nil {
			return nil, kit.Errorf("bad save")
		}
		piles = append(piles, h.Cards)
	}
	if len(g.Hands) == 0 {
		// Before the first round of a stack: no cards on the table, nothing in play.
		if len(g.Pack)+len(g.Dealer) > 0 || g.Play || g.Net != 0 || g.At != 0 {
			return nil, kit.Errorf("bad save")
		}
	} else if err := g.checkRound(piles); err != nil {
		return nil, err
	}
	if !g.Play && g.Chips > 0 && g.Stake > g.Chips {
		return nil, kit.Errorf("bad save")
	}
	g.rnd = cards.Reseed()
	return g, nil
}

// checkRound: the cards of a round are the whole pack, each once; each hand is one the rules can make.
func (g *state) checkRound(piles [][]cards.Card) error {
	if err := cards.Check(cards.Deck52(), true, piles...); err != nil {
		return err
	}
	split := len(g.Hands) == 2
	if len(g.Dealer) < 2 {
		return kit.Errorf("bad save")
	}
	// Every hand has its two cards before any hand is read: the checks below look at the other hand's first card.
	for _, h := range g.Hands {
		if len(h.Cards) < 2 {
			return kit.Errorf("bad save")
		}
	}
	for i, h := range g.Hands {
		n, _ := count(h.Cards)
		late := false // a card drawn at 21 or over: the hand had ended before it
		for k := 2; k < len(h.Cards); k++ {
			if m, _ := count(h.Cards[:k]); m >= 21 {
				late = true
			}
		}
		// The stake of a hand is the round's stake, twice after a double; while the round runs, the round's
		// stake is the one chosen (after it, the chosen stake may fall to what the stack can pay).
		base := h.Stake
		if h.Doubled {
			base = h.Stake / 2
		}
		bad := len(h.Cards) < 2 || !okStake(base) || h.Doubled && h.Stake != 2*base || g.Play && base != g.Stake ||
			split && h.Stake != g.Hands[1-i].Stake || h.Doubled && (split || len(h.Cards) != 3 || !h.Done) ||
			split && i < g.At && !h.Done || i > g.At && h.Done && g.Play && !splitAces(g.Hands) && n < 21 ||
			n > 21 && !h.Done || n > 21 && len(h.Cards) == 2 ||
			split && h.Cards[0].Rank() != g.Hands[1-i].Cards[0].Rank() ||
			split && h.Cards[0].Rank() == cards.Ace && len(h.Cards) != 2 ||
			n >= 21 && !h.Done || late || split && g.Play && i > g.At && len(h.Cards) != 2
		if g.Play {
			bad = bad || h.Result != "" || h.Back != 0
		} else {
			bad = bad || !h.Done || h.Back != payBack(h.Result, h.Stake)
		}
		if bad {
			return kit.Errorf("bad save")
		}
	}
	if g.Play {
		// The person's turn: the dealer has the two cards of the deal, and the hand in play is open. Nothing is
		// paid yet: the round's net is 0.
		if len(g.Dealer) != 2 || g.Hands[g.At].Done || dealerNatural(g.Dealer) || !split && g.natural(g.Hands[0]) ||
			g.Net != 0 {
			return kit.Errorf("bad save")
		}
		return nil
	}
	// After the round: the dealer's cards follow the dealer's rule, and each result follows the counts.
	d, _ := count(g.Dealer)
	live := false
	for _, h := range g.Hands {
		n, _ := count(h.Cards)
		live = live || n <= 21
	}
	early := dealerNatural(g.Dealer) || !split && g.natural(g.Hands[0])
	for k := 2; k < len(g.Dealer); k++ { // each card drawn after the deal was drawn under 17
		if n, _ := count(g.Dealer[:k]); n >= 17 {
			return kit.Errorf("bad save")
		}
	}
	if !early && live && d < 17 || (!live || early) && len(g.Dealer) != 2 {
		return kit.Errorf("bad save")
	}
	// The dealer's 21 from two cards ends the round at the deal: one hand of two cards, no split, no double. A
	// round that ends after the person's turn ends on the last hand.
	if dealerNatural(g.Dealer) && (split || len(g.Hands[0].Cards) != 2) || g.At != len(g.Hands)-1 {
		return kit.Errorf("bad save")
	}
	net := 0
	for _, h := range g.Hands {
		r := result(g, h)
		if h.Result != r {
			return kit.Errorf("bad save")
		}
		net += h.Back - h.Stake
	}
	if net != g.Net {
		return kit.Errorf("bad save")
	}
	return nil
}

func splitAces(hs []hand) bool { return len(hs) == 2 && hs[0].Cards[0].Rank() == cards.Ace }

// result: the end of one hand as finish decides it.
func result(g *state, h hand) string {
	n, _ := count(h.Cards)
	d, _ := count(g.Dealer)
	dNat := dealerNatural(g.Dealer)
	switch {
	case n > 21:
		return "loss"
	case g.natural(h) && dNat:
		return "push"
	case g.natural(h):
		return "natural"
	case dNat:
		return "loss"
	case d > 21 || n > d:
		return "win"
	case n == d:
		return "push"
	}
	return "loss"
}
