package gin

import (
	"math/rand/v2"
	"slices"

	"gamespaper/kit/cards"
)

// know: what one seat may know: its own hand, the open pile (every card laid on it was seen), the cards the other
// took from the pile and still holds, the counts. Never the other hand, the stock's order or a face-down card.
type know struct {
	Me         int
	Hand       []cards.Card
	Pile       []cards.Card // the open pile, its top the end
	Step       string
	StockOnly  bool
	Taken      []cards.Card
	Stock      int
	TheirCount int
	TheirPicks []cards.Card // taken from the pile by the other, still in its hand
	TheirLaid  []cards.Card // laid on the pile by the other in this hand
	KnockMelds [][]cards.Card
	MyDead     []cards.Card
	left       *int // the groupings the choice may still weigh (evalCap); then it guesses without them
}

// evalCap: the most eleven-card groupings one choice weighs. A grouping takes some microseconds; the cap keeps a
// choice well under a second on a slow tablet. Past it, a card counts as joining nothing.
const evalCap = 1200

func (g *state) knowFor(p int) know {
	k := know{Me: p, Hand: slices.Clone(g.Hands[p]), Pile: slices.Clone(g.Pile), Step: g.Step, StockOnly: g.StockOnly,
		Taken: slices.Clone(g.Taken), Stock: len(g.Stock), TheirCount: len(g.Hands[1-p]),
		TheirPicks: slices.Clone(g.Picks[1-p]), TheirLaid: slices.Clone(g.Discards[1-p])}
	if g.Knocker >= 0 {
		for _, m := range g.Melds[g.Knocker] {
			k.KnockMelds = append(k.KnockMelds, slices.Clone(m))
		}
		k.MyDead = slices.Clone(g.Dead[p])
	}
	return k
}

// decide: the tablet's action at its level.
//   - 1 (Gentle): takes the open card only when it lands in a meld; lays any card of its rest; knocks as soon as
//     it may.
//   - 2 (Fair): as Gentle, but lays its highest card of the rest.
//   - 3 (Strong): weighs each card it could keep by the unseen cards that would join it, remembers the pile and
//     what the other took from it, does not feed a meld it saw being built, and weighs a knock against waiting for
//     gin.
func decide(k know, lv int, r *rand.Rand) action {
	a, _ := decideCount(k, lv, r)
	return a
}

// decideCount: decide, and how many of evalCap it used.
func decideCount(k know, lv int, r *rand.Rand) (action, int) {
	left := evalCap
	k.left = &left
	a := choose(k, lv, r)
	return a, evalCap - left
}

func choose(k know, lv int, r *rand.Rand) action {
	switch k.Step {
	case stepFirst:
		if wantPile(k, lv) {
			return action{Take: true}
		}
		return action{Pass: true}
	case stepDraw:
		if !k.StockOnly && len(k.Pile) > 0 && wantPile(k, lv) {
			return action{Take: true}
		}
		return action{Draw: true}
	case stepDiscard:
		return discardAt(k, lv, r)
	case stepLayoff:
		if c, i, ok := nextLayOff(k.MyDead, k.KnockMelds); ok {
			return action{Layoff: &c, Onto: &i}
		}
		return action{Done: true}
	}
	return safe(k)
}

// safe: the plainest legal action of a step.
func safe(k know) action {
	switch k.Step {
	case stepFirst:
		return action{Pass: true}
	case stepDraw:
		return action{Draw: true}
	case stepDiscard:
		for _, c := range k.Hand {
			if !cards.Has(k.Taken, c) {
				return action{Discard: &c}
			}
		}
	}
	return action{Done: true}
}

// without: a hand less one card.
func without(h []cards.Card, c cards.Card) []cards.Card {
	out := make([]cards.Card, 0, len(h))
	for _, x := range h {
		if x != c {
			out = append(out, x)
		}
	}
	return out
}

// unseen: the cards this seat has not seen: not in its hand, not on the pile; at Strong also not among the
// other's picks from the pile.
func unseen(k know, lv int) []cards.Card {
	seen := make([]bool, cards.Size)
	for _, c := range k.Hand {
		seen[c] = true
	}
	if lv >= 3 {
		for _, c := range k.Pile {
			seen[c] = true
		}
	}
	if lv >= 3 {
		for _, c := range k.TheirPicks {
			seen[c] = true
		}
	}
	var out []cards.Card
	for c := range cards.Card(cards.Size) {
		if !seen[c] {
			out = append(out, c)
		}
	}
	return out
}

// related: card u could form a meld with two cards of hand h.
func related(h []cards.Card, u cards.Card) bool {
	has := func(r, s int) bool { return r >= 1 && r <= 13 && cards.Has(h, cards.Of(r, s)) }
	n := 0
	for _, c := range h {
		if c.Rank() == u.Rank() {
			n++
		}
	}
	r, s := u.Rank(), u.Suit()
	return n >= 2 || has(r-1, s) && has(r-2, s) || has(r-1, s) && has(r+1, s) || has(r+1, s) && has(r+2, s)
}

// maxDead: the highest card of a grouping's rest, 0 for none.
func maxDead(g grouping) int {
	m := 0
	for _, c := range g.Dead {
		m = max(m, value(c))
	}
	return m
}

// gain: the expected fall of the rest of a ten-card hand h at its next draw from the unseen cards us, when it
// then lays its highest card of the rest.
func gain(h []cards.Card, us []cards.Card, left *int) float64 {
	if len(us) == 0 {
		return 0
	}
	b := best(h)
	md := maxDead(b)
	total := 0
	h11 := append(slices.Clone(h), 0)
	for _, u := range us {
		if related(h, u) && *left > 0 {
			*left--
			h11[len(h)] = u
			b11 := best(h11)
			total += b.Rest - (b11.Rest - maxDead(b11))
		} else {
			total += max(0, md-value(u))
		}
	}
	return float64(total) / float64(len(us))
}

// The weights of Strong (tuned in duels against Fair): what a card's chance to join a meld is worth against its
// count, how much the danger of feeding the other counts, and the margin a pile card must win by.
const (
	potW    = 1.0
	dangerW = 0.3
	pileM   = 0.5
	// waitRest, waitStock, waitOuts: Strong waits for gin at a rest of waitRest or less while the stock holds
	// waitStock or more and at least waitOuts unseen cards would bring gin. Two outs, not four, won 65.3 of 100
	// games against Fair instead of 62.7 (2000 games of paired deals, G30 fix).
	waitRest  = 3
	waitStock = 14
	waitOuts  = 2
)

// pw: the weight of a card's chance at this point of the hand: less as the stock runs down.
func (k know) pw() float64 { return potW * min(1, float64(k.Stock)/20) }

// worth: how good a ten-card hand is to keep at Fair and Strong: its rest, less what the next draws may bring.
func worth(h []cards.Card, us []cards.Card, left *int, w float64) float64 {
	return float64(rest(h)) - w*gain(h, us, left)
}

// danger: at Strong, how much laying c may feed the other: a card of a rank or a run the other took from the
// pile, less so a rank the other laid itself.
func danger(k know, c cards.Card) float64 {
	d := 0.0
	for _, p := range k.TheirPicks {
		switch {
		case p.Rank() == c.Rank():
			d += 6
		case p.Suit() == c.Suit() && abs(p.Rank()-c.Rank()) <= 2:
			d += 4
		}
	}
	for _, p := range k.TheirLaid {
		if p.Rank() == c.Rank() {
			d -= 1
		}
	}
	return dangerW * max(0, d)
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// wantPile: take the open card. All levels take it when it lands in a meld. Only Strong also takes it when the
// best hand with it is worth more than the hand that draws from the stock.
func wantPile(k know, lv int) bool {
	top := k.Pile[len(k.Pile)-1]
	h := append(slices.Clone(k.Hand), top)
	if !cards.Has(best(h).Dead, top) {
		return true
	}
	if lv < 3 {
		return false
	}
	us := unseen(k, lv)
	now := worth(k.Hand, us, k.left, k.pw())
	stock := now - gain(k.Hand, us, k.left)
	bestTake := 1e9
	for _, c := range k.Hand {
		if w := worth(without(h, c), us, k.left, k.pw()) + dangerAt(k, lv, c); w < bestTake {
			bestTake = w
		}
	}
	return bestTake < stock-pileM
}

func dangerAt(k know, lv int, c cards.Card) float64 {
	if lv < 3 {
		return 0
	}
	return danger(k, c)
}

// discardAt: the card to lay, and whether to knock with it.
func discardAt(k know, lv int, r *rand.Rand) action {
	type cand struct {
		c    cards.Card
		rest int
	}
	var cs []cand
	for _, c := range k.Hand {
		if !cards.Has(k.Taken, c) {
			cs = append(cs, cand{c, rest(without(k.Hand, c))})
		}
	}
	// the lowest rest it may knock with; among equal rests the higher card goes face down
	low := cand{rest: 1 << 30}
	for _, x := range cs {
		if x.rest < low.rest || x.rest == low.rest && value(x.c) > value(low.c) {
			low = x
		}
	}
	if low.rest <= maxKnock && knockNow(k, lv, low.c, low.rest) {
		c := low.c
		return action{Knock: &c}
	}
	if lv < 3 {
		// Gentle: any card of the rest of the eleven; Fair: its highest; else the first that may go
		b := best(k.Hand)
		var pick *cards.Card
		var free []cards.Card
		for _, c := range b.Dead {
			if !cards.Has(k.Taken, c) {
				free = append(free, c)
			}
		}
		if lv == 1 && len(free) > 0 {
			c := free[r.IntN(len(free))]
			pick = &c
		}
		for _, c := range free {
			if lv == 2 && (pick == nil || value(c) > value(*pick)) {
				c := c
				pick = &c
			}
		}
		if pick == nil {
			c := cs[0].c
			pick = &c
		}
		return action{Discard: pick}
	}
	us := unseen(k, lv)
	var pick cards.Card
	bestW := 1e9
	for _, x := range cs {
		w := worth(without(k.Hand, x.c), us, k.left, k.pw()) + dangerAt(k, lv, x.c)
		if w < bestW {
			bestW, pick = w, x.c
		}
	}
	return action{Discard: &pick}
}

// knockNow: Gentle and Fair knock as soon as they may. Strong goes gin at once. With a small rest early in the
// hand it waits for gin while enough unseen cards would bring it (gin scores 25 more and cannot be beaten); late
// in the hand, or with few such cards, it knocks.
func knockNow(k know, lv int, down cards.Card, r int) bool {
	if lv < 3 || r == 0 {
		return true
	}
	if r > waitRest || k.Stock < waitStock {
		return true
	}
	h := without(k.Hand, down)
	h11 := append(slices.Clone(h), 0)
	outs := 0
	for _, u := range unseen(k, lv) {
		if !related(h, u) || *k.left <= 0 {
			continue
		}
		*k.left--
		h11[len(h)] = u
		if b := best(h11); b.Rest-maxDead(b) == 0 {
			outs++
		}
	}
	return outs < waitOuts
}
