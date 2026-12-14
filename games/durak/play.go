package durak

import "gamespaper/kit/cards"

// The rules of a bout, on a small struct that the game and the tablet's search share: the hands, the table, who
// attacks and who defends, and whose word it is. It knows nothing of the stock: a bout ends here, and the game
// (durak.go) draws and picks the next attacker.

// The steps of a bout.
const (
	stepLead   = "lead"   // the attacker lays the first card or cards of one rank
	stepDefend = "defend" // the defender beats an open card or takes
	stepThrow  = "throw"  // every attack card is beaten: the attackers in turn may add a card of a rank on the table
	stepPile   = "pile"   // the defender takes: the attackers in turn may first add fitting cards
	stepCount  = "count"  // the game is over; each person taps Next or Again
)

const (
	handOf   = 6 // a hand is filled up to six after each bout
	maxBout  = 6 // attack cards in a bout
	maxFirst = 5 // attack cards in the first bout of a game
)

// pair: one attack card and the card that beat it (B valid only when Beaten).
type pair struct {
	A      cards.Card `json:"a"`
	B      cards.Card `json:"b"`
	Beaten bool       `json:"beaten"`
}

// high: the order within a suit, six low, ace high.
func high(c cards.Card) int {
	if c.Rank() == cards.Ace {
		return 14
	}
	return c.Rank()
}

// beats tells whether d beats a, with trump suit t: a higher card of a's suit, or any trump on a card that is
// not a trump. A trump is beaten only by a higher trump.
func beats(d, a cards.Card, t int) bool {
	if d.Suit() == a.Suit() {
		return high(d) > high(a)
	}
	return d.Suit() == t
}

// bout is the table of one bout and the order of the seats.
type bout struct {
	N        int             // places at the table, 2 to 4
	Hands    [4][]cards.Card // the hands of all places
	Trump    int             // the trump suit
	Table    []pair
	Attacker int // the place that led this bout
	Defender int
	Limit    int    // the most attack cards this bout may hold
	Step     string // lead, defend, throw, pile
	Turn     int    // the place to act
}

// next: the place on the left of p (the next in the order of play) that still holds cards or may get them.
// active tells which places still play.
func nextOf(p, n int, active func(int) bool) int {
	for i := 1; i <= n; i++ {
		q := (p + i) % n
		if active(q) {
			return q
		}
	}
	return -1
}

// ranks: the ranks that lie on the table.
func (b *bout) onTable(r int) bool {
	for _, x := range b.Table {
		if x.A.Rank() == r || x.Beaten && x.B.Rank() == r {
			return true
		}
	}
	return false
}

// open: the places in Table of attack cards that are not beaten.
func (b *bout) open() []int {
	var out []int
	for i, x := range b.Table {
		if !x.Beaten {
			out = append(out, i)
		}
	}
	return out
}

// room: how many attack cards may still come.
func (b *bout) room() int { return b.Limit - len(b.Table) }

// canAdd: the cards of place p's hand that may be added now (throw or pile step): a rank on the table, room left.
func (b *bout) canAdd(p int) []cards.Card {
	if b.room() <= 0 || p == b.Defender {
		return nil
	}
	var out []cards.Card
	for _, c := range b.Hands[p] {
		if b.onTable(c.Rank()) {
			out = append(out, c)
		}
	}
	return out
}

// leads: the cards the attacker may lead with: any card (several of one rank make one action).
func (b *bout) canBeat(c cards.Card) []int {
	var out []int
	for i, x := range b.Table {
		if !x.Beaten && beats(c, x.A, b.Trump) {
			out = append(out, i)
		}
	}
	return out
}

// throwers: the places that may add cards, in the order they are asked: the attacker, then the others in turn on
// the attacker's left, never the defender. Only places with cards.
func (b *bout) throwers() []int {
	out := []int{b.Attacker}
	for i := 1; i < b.N; i++ {
		q := (b.Attacker + i) % b.N
		if q != b.Defender && q != b.Attacker && len(b.Hands[q]) > 0 {
			out = append(out, q)
		}
	}
	return out
}

// askFrom: in the throw or pile step, the first place from position i of the throwers that has a card to add;
// -1 when none.
func (b *bout) askFrom(i int) int {
	ts := b.throwers()
	for ; i < len(ts); i++ {
		if len(b.canAdd(ts[i])) > 0 {
			return ts[i]
		}
	}
	return -1
}

// after: the position of p among the throwers, plus one.
func (b *bout) after(p int) int {
	for i, q := range b.throwers() {
		if q == p {
			return i + 1
		}
	}
	return len(b.throwers())
}

// The ends of a bout, as lay and the actions below report them.
const (
	goesOn  = 0
	beaten  = 1 // every attack card is beaten and nobody adds: the cards leave the game
	taken   = 2 // the defender takes the table
	refused = -1
)

// lead: the attacker lays cs (one rank). The defender's word next.
func (b *bout) lead(cs []cards.Card) int {
	if b.Step != stepLead || len(cs) == 0 || len(cs) > b.Limit || cards.CheckList(cs, maxBout) != nil {
		return refused
	}
	for _, c := range cs {
		if c.Rank() != cs[0].Rank() || !cards.Has(b.Hands[b.Attacker], c) {
			return refused
		}
	}
	cards.RemoveAll(&b.Hands[b.Attacker], cs)
	for _, c := range cs {
		b.Table = append(b.Table, pair{A: c})
	}
	b.Step, b.Turn = stepDefend, b.Defender
	return goesOn
}

// beat: the defender lays d on the attack card at place i of the table.
func (b *bout) beat(d cards.Card, i int) int {
	if b.Step != stepDefend || i < 0 || i >= len(b.Table) || b.Table[i].Beaten || !cards.Has(b.Hands[b.Defender], d) ||
		!beats(d, b.Table[i].A, b.Trump) {
		return refused
	}
	cards.Remove(&b.Hands[b.Defender], d)
	b.Table[i].B, b.Table[i].Beaten = d, true
	if len(b.open()) > 0 {
		return goesOn
	}
	return b.ask(stepThrow, 0)
}

// take: the defender will not beat. The attackers may first add fitting cards.
func (b *bout) take() int {
	if b.Step != stepDefend || len(b.open()) == 0 {
		return refused
	}
	return b.ask(stepPile, 0)
}

// add: place p lays c in the throw or pile step.
func (b *bout) add(p int, c cards.Card) int {
	if (b.Step != stepThrow && b.Step != stepPile) || b.Turn != p || !cards.Has(b.canAdd(p), c) {
		return refused
	}
	cards.Remove(&b.Hands[p], c)
	b.Table = append(b.Table, pair{A: c})
	if b.Step == stepThrow {
		b.Step, b.Turn = stepDefend, b.Defender
		return goesOn
	}
	return b.ask(stepPile, b.after(p)-1) // the same place may add more; else the next is asked
}

// done: place p adds no more cards now.
func (b *bout) done(p int) int {
	if (b.Step != stepThrow && b.Step != stepPile) || b.Turn != p {
		return refused
	}
	return b.ask(b.Step, b.after(p))
}

// ask: in step s, the first thrower from position i with a card to add has the word; when none has, the bout
// ends: beaten after a throw step, taken after a pile step.
func (b *bout) ask(s string, i int) int {
	b.Step = s
	if q := b.askFrom(i); q >= 0 {
		b.Turn = q
		return goesOn
	}
	if s == stepThrow {
		return beaten
	}
	return taken
}

// laid: every card on the table.
func (b *bout) laid() []cards.Card {
	out := make([]cards.Card, 0, 2*len(b.Table))
	for _, x := range b.Table {
		out = append(out, x.A)
		if x.Beaten {
			out = append(out, x.B)
		}
	}
	return out
}

// onTableBefore: rank r lies among the first i pairs of the table.
func (b *bout) onTableBefore(r, i int) bool {
	for _, x := range b.Table[:i] {
		if x.A.Rank() == r || x.Beaten && x.B.Rank() == r {
			return true
		}
	}
	return false
}
