package durak

import (
	"math/rand/v2"
	"sort"

	"gamespaper/kit/cards"
)

// The tablet's player. It reads only a know: what the place it plays may see or remember. Never another hand or
// the order of the stock. Level 1 plays its lowest cards; level 2 weighs each card, keeps trumps for need, takes
// early rather than spend a high trump, and counts the gone cards; level 3 also remembers the cards it saw go into
// a hand and searches the open end game (stock empty, two places with cards) to the end.

// know: what place Me may know.
type know struct {
	Me, N     int
	Hand      []cards.Card
	Counts    [maxPlaces]int          // cards in each hand
	Known     [maxPlaces][]cards.Card // cards seen going into another hand, still held (level 3 remembers them)
	Trump     int
	TrumpCard cards.Card // face up under the stock while Stock > 0
	Stock     int
	Gone      []cards.Card
	Table     []pair
	Attacker  int
	Defender  int
	Limit     int
	Step      string
	FirstBout bool
	plain     bool // level 1: a trump is worth no more than its rank
}

// knowFor: what place p may know now.
func (g *state) knowFor(p int) *know {
	k := &know{Me: p, N: g.N, Hand: append([]cards.Card{}, g.Hands[p]...), Trump: g.trump(), TrumpCard: g.TrumpCard,
		Stock: len(g.Stock), Gone: append([]cards.Card{}, g.Gone...), Table: append([]pair{}, g.Table...),
		Attacker: g.Attacker, Defender: g.Defender, Limit: g.Limit, Step: g.Step, FirstBout: g.FirstBout}
	for q := range g.N {
		k.Counts[q] = len(g.Hands[q])
		if q != p {
			k.Known[q] = append([]cards.Card{}, g.Known[q]...)
		}
	}
	return k
}

// unseen: the cards place Me cannot place: not in its hand, not gone, not on the table, not the trump card under
// the stock. With level 3 also not the cards it knows in other hands.
func (k *know) unseen(memory bool) []cards.Card {
	var seen [cards.Size]bool
	mark := func(cs []cards.Card) {
		for _, c := range cs {
			seen[c] = true
		}
	}
	mark(k.Hand)
	mark(k.Gone)
	for _, x := range k.Table {
		seen[x.A] = true
		if x.Beaten {
			seen[x.B] = true
		}
	}
	if k.Stock > 0 {
		seen[k.TrumpCard] = true
	}
	if memory {
		for q := range k.N {
			mark(k.Known[q])
		}
	}
	var out []cards.Card
	for _, c := range cards.Deck36() {
		if !seen[c] {
			out = append(out, c)
		}
	}
	return out
}

// worth: how much a card is worth keeping: six to ace, a trump nine more.
func (k *know) worth(c cards.Card) int {
	if c.Suit() == k.Trump && !k.plain {
		return high(c) + 9
	}
	return high(c)
}

// boutOf: the bout as place Me sees it; the other hands hold nothing (their counts only matter to who may add).
func (k *know) boutOf() *bout {
	b := &bout{N: k.N, Trump: k.Trump, Table: append([]pair{}, k.Table...), Attacker: k.Attacker, Defender: k.Defender,
		Limit: k.Limit, Step: k.Step, Turn: k.Me}
	b.Hands[k.Me] = append([]cards.Card{}, k.Hand...)
	return b
}

// lowFirst: the hand from the least worth to the most.
func (k *know) lowFirst() []cards.Card {
	out := append([]cards.Card{}, k.Hand...)
	sort.SliceStable(out, func(i, j int) bool {
		wi, wj := k.worth(out[i]), k.worth(out[j])
		if wi != wj {
			return wi < wj
		}
		return out[i] < out[j]
	})
	return out
}

// ofRank: the cards of rank r in the hand, least worth first.
func (k *know) ofRank(r int) []cards.Card {
	var out []cards.Card
	for _, c := range k.lowFirst() {
		if c.Rank() == r {
			out = append(out, c)
		}
	}
	return out
}

// decide: the action of the place k plays, at level lv.
func decide(k0 *know, lv int, r *rand.Rand) action {
	k := *k0
	k.plain = lv == 1
	if lv >= 3 {
		if a, ok := endgame(&k); ok {
			return a
		}
	}
	switch k.Step {
	case stepLead:
		return k.leadAt(lv)
	case stepDefend:
		return k.defendAt(lv)
	}
	return k.addAt(lv)
}

// safe: the plainest legal action: lead or add the lowest card, take, or done.
func safe(k *know) action {
	b := k.boutOf()
	switch k.Step {
	case stepLead:
		return action{Lead: k.lowFirst()[:1]}
	case stepDefend:
		return action{Take: true}
	}
	if add := b.canAdd(k.Me); len(add) > 0 && k.Step == stepThrow {
		return action{Add: &add[0]}
	}
	return action{Done: true}
}

// leadAt: the attack. Level 1 leads its lowest card with its pair; level 2 and 3 lead the lowest non-trump rank,
// all its cards when they are cheap, and in the late game a card the defender cannot beat.
func (k *know) leadAt(lv int) action {
	low := k.lowFirst()
	if lv == 1 {
		cs := k.ofRank(low[0].Rank())
		if low[0].Suit() == k.Trump {
			cs = cs[:1]
		}
		return action{Lead: limit(cs, k.Limit, k.Trump)}
	}
	late := k.Stock <= 2
	if late {
		if c, ok := k.sure(lv >= 3); ok {
			return action{Lead: []cards.Card{c}}
		}
	}
	// the cheapest rank, counting each card of a rank once: pairs of low cards go out together
	best, bestScore := low[0], 1<<30
	for _, c := range low {
		cs := k.ofRank(c.Rank())
		score := 0
		for _, x := range cs {
			if x.Suit() != k.Trump {
				score += k.worth(x)
			} else {
				score += k.worth(x) + 10
			}
		}
		score = score/len(cs) - 2*(len(cs)-1)
		if score < bestScore {
			best, bestScore = c, score
		}
	}
	cs := limit(k.ofRank(best.Rank()), k.Limit, k.Trump)
	if !late && high(best) > 11 && len(cs) > 1 {
		cs = cs[:1]
	}
	return action{Lead: cs}
}

// limit: at most n cards, and no trump among several (a trump goes alone).
func limit(cs []cards.Card, n, trump int) []cards.Card {
	var out []cards.Card
	for _, c := range cs {
		if c.Suit() != trump && len(out) < n {
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		return cs[:1]
	}
	return out
}

// sure: a card no unseen card can beat (level 3 also leaves out the cards it knows in other hands, which still
// may beat: it looks at the defender's known cards and the unseen ones). The lowest such card.
func (k *know) sure(memory bool) (cards.Card, bool) {
	threat := k.unseen(memory)
	if memory {
		threat = append(threat, k.Known[k.Defender]...)
	}
	for _, c := range k.lowFirst() {
		safe := true
		for _, d := range threat {
			if beats(d, c, k.Trump) {
				safe = false
				break
			}
		}
		if safe {
			return c, true
		}
	}
	return 0, false
}

// cover: the cheapest way to beat every open card: for each open card (highest first) the cheapest card that
// beats it. ok false when one cannot be beaten this way.
func (k *know) cover() (moves []action, cost, trumps int, ok bool) {
	b := k.boutOf()
	open := b.open()
	sort.SliceStable(open, func(i, j int) bool { return k.worth(b.Table[open[i]].A) > k.worth(b.Table[open[j]].A) })
	hand := k.lowFirst()
	used := make([]bool, len(hand))
	for _, i := range open {
		found := false
		for j, c := range hand {
			if !used[j] && beats(c, b.Table[i].A, k.Trump) {
				used[j], found = true, true
				c, i := c, i
				moves = append(moves, action{Beat: &c, On: &i})
				cost += k.worth(c)
				if c.Suit() == k.Trump {
					trumps++
				}
				break
			}
		}
		if !found {
			return nil, 0, 0, false
		}
	}
	return moves, cost, trumps, true
}

// defendAt: beat the open card with the first move of the cheapest cover, or take. Level 2 and 3 take while the
// stock is long when beating costs high trumps for low cards.
func (k *know) defendAt(lv int) action {
	moves, cost, trumps, ok := k.cover()
	if !ok {
		return action{Take: true}
	}
	if lv >= 2 && k.Stock > 6 && trumps > 0 {
		laid := 0
		for _, x := range k.Table {
			laid += k.worth(x.A)
			if x.Beaten {
				laid += k.worth(x.B)
			}
		}
		cards := len(k.boutOf().laid())
		// taking a few low cards is cheaper than spending a high trump on them early
		if cost-laid >= 12 && cards <= 3 || trumps >= 2 && k.Stock > 12 && cards <= 2 {
			return action{Take: true}
		}
	}
	return moves[0]
}

// addAt: in the throw and pile steps, add a fitting card or say done. Level 1 adds any fitting non-trump; level 2
// and 3 add cheap cards while the stock lasts, every non-trump late, and a trump only when the stock is empty and
// the defender would be left with nothing better.
func (k *know) addAt(lv int) action {
	b := k.boutOf()
	for _, c := range k.lowFirst() {
		if !cards.Has(b.canAdd(k.Me), c) {
			continue
		}
		trump := c.Suit() == k.Trump
		switch {
		case lv == 1:
			if !trump {
				return action{Add: &c}
			}
		case k.Step == stepPile:
			if !trump && (k.Stock == 0 || k.worth(c) <= 11) {
				return action{Add: &c}
			}
		default:
			if !trump && (k.Stock == 0 || k.worth(c) <= 10) || trump && k.Stock == 0 && k.worth(c) >= 21 {
				return action{Add: &c}
			}
		}
	}
	return action{Done: true}
}
