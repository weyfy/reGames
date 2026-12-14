package gin

import (
	"math/bits"
	"slices"

	"gamespaper/kit/cards"
)

// value: the count of a card in the rest: the ace 1, the court cards 10, the others their number.
func value(c cards.Card) int { return min(c.Rank(), 10) }

// sum: the count of a list of cards.
func sum(cs []cards.Card) int {
	n := 0
	for _, c := range cs {
		n += value(c)
	}
	return n
}

// isMeld: three or four cards of one rank, or three or more of one suit in a row; the ace is low (A-2-3 is a
// run, Q-K-A is not).
func isMeld(cs []cards.Card) bool {
	if len(cs) < 3 {
		return false
	}
	set, run := len(cs) <= 4, true
	for _, c := range cs[1:] {
		if c.Rank() != cs[0].Rank() {
			set = false
		}
		if c.Suit() != cs[0].Suit() {
			run = false
		}
	}
	if set {
		return true
	}
	if !run {
		return false
	}
	r := make([]int, len(cs))
	for i, c := range cs {
		r[i] = c.Rank()
	}
	slices.Sort(r)
	for i := 1; i < len(r); i++ {
		if r[i] != r[i-1]+1 {
			return false
		}
	}
	return true
}

// fits: card c may be laid off onto meld m: the fourth of a set, or the card just below or above a run.
func fits(m []cards.Card, c cards.Card) bool {
	if len(m) < 3 || cards.Has(m, c) {
		return false
	}
	return isMeld(append(slices.Clone(m), c))
}

// grouping: a hand split into melds and the rest (the deadwood). Rest is the count of the rest.
type grouping struct {
	Melds [][]cards.Card
	Dead  []cards.Card
	Rest  int
}

// best: the grouping of a hand with the lowest rest. Among equal rests the first found in a fixed order (the
// melds of the lowest card first, sets before runs) wins, so the same hand always groups the same way. A hand of
// up to 11 cards; the search is exact.
func best(hand []cards.Card) grouping {
	n := len(hand)
	h := slices.Clone(hand)
	slices.SortFunc(h, func(a, b cards.Card) int { return order(a) - order(b) })
	ms := meldMasks(h)
	vals := make([]int, n)
	for i, c := range h {
		vals[i] = value(c)
	}
	// melds by their lowest card
	byLow := make([][]uint16, n)
	for _, m := range ms {
		low := 0
		for m>>low&1 == 0 {
			low++
		}
		byLow[low] = append(byLow[low], m)
	}
	memo := make([]int, 1<<n) // -1: not yet solved
	choice := make([]uint16, 1<<n)
	for i := range memo {
		memo[i] = -1
	}
	var solve func(free uint16) int
	solve = func(free uint16) int {
		if free == 0 {
			return 0
		}
		if v := memo[free]; v >= 0 {
			return v
		}
		i := 0
		for free>>i&1 == 0 {
			i++
		}
		bestV, bestM := vals[i]+solve(free&^(1<<i)), uint16(1<<i)
		for _, m := range byLow[i] {
			if m&free == m {
				if v := solve(free &^ m); v < bestV {
					bestV, bestM = v, m
				}
			}
		}
		memo[free], choice[free] = bestV, bestM
		return bestV
	}
	all := uint16(1<<n - 1)
	g := grouping{Melds: [][]cards.Card{}, Dead: []cards.Card{}, Rest: solve(all)}
	for free := all; free != 0; {
		m := choice[free]
		if m&(m-1) == 0 {
			i := 0
			for m>>i&1 == 0 {
				i++
			}
			g.Dead = append(g.Dead, h[i])
		} else {
			var cs []cards.Card
			for i := range n {
				if m>>i&1 == 1 {
					cs = append(cs, h[i])
				}
			}
			g.Melds = append(g.Melds, cs)
		}
		free &^= m
	}
	return g
}

// meldMasks: every meld of a hand in order's order, each as a bit mask over it.
func meldMasks(h []cards.Card) []uint16 {
	n := len(h)
	var ms []uint16
	for i := range n {
		for j := i + 1; j < n; j++ {
			for k := j + 1; k < n; k++ {
				ms = addMeld(ms, h, 1<<i|1<<j|1<<k)
				for l := k + 1; l < n; l++ {
					if h[i].Rank() == h[j].Rank() && h[j].Rank() == h[k].Rank() && h[k].Rank() == h[l].Rank() {
						ms = append(ms, 1<<i|1<<j|1<<k|1<<l)
					}
				}
			}
		}
	}
	// runs longer than three: grow each run of the suit
	for s := range 4 {
		for lo := 1; lo <= 11; lo++ {
			var m uint16
			for r := lo; r <= 13; r++ {
				i := slices.Index(h, cards.Of(r, s))
				if i < 0 {
					break
				}
				m |= 1 << i
				if r-lo >= 3 {
					ms = append(ms, m)
				}
			}
		}
	}
	return ms
}

// nextLayOff: the card of dead to lay off next and the meld of onto it goes to, so that the most cards go: first
// every card a run takes (the run may then take one more), then the sets (a set takes only its fourth card, which
// opens nothing).
func nextLayOff(dead []cards.Card, onto [][]cards.Card) (cards.Card, int, bool) {
	for _, run := range []bool{true, false} {
		for _, c := range dead {
			for i, m := range onto {
				if (m[0].Rank() != m[1].Rank()) == run && fits(m, c) {
					return c, i, true
				}
			}
		}
	}
	return 0, 0, false
}

// afterLayOff: the count of what stays of dead when every card that can go onto the melds has gone.
func afterLayOff(dead []cards.Card, onto [][]cards.Card) int {
	dead, onto = slices.Clone(dead), slices.Clone(onto)
	for {
		c, i, ok := nextLayOff(dead, onto)
		if !ok {
			return sum(dead)
		}
		cards.Remove(&dead, c)
		onto[i] = append(slices.Clone(onto[i]), c)
	}
}

// bestToLayOff: the other's grouping after a knock: the one with the lowest rest once it has laid off onto the
// knocker's melds. A player chooses their own melds, and another grouping than the lowest may leave more to lay
// off. Among equal ends the lower rest before the lay-off wins, and best's grouping before any other. A hand of ten
// cards; every grouping is tried.
func bestToLayOff(hand []cards.Card, onto [][]cards.Card) grouping {
	out := best(hand)
	low := afterLayOff(out.Dead, onto)
	h := slices.Clone(hand)
	slices.SortFunc(h, func(a, b cards.Card) int { return order(a) - order(b) })
	ms := meldMasks(h)
	pick := func(m uint16) []cards.Card {
		cs := []cards.Card{}
		for i, c := range h {
			if m>>i&1 == 1 {
				cs = append(cs, c)
			}
		}
		return cs
	}
	var try func(from int, used uint16, chosen []uint16)
	try = func(from int, used uint16, chosen []uint16) {
		dead := pick(^used)
		if end, r := afterLayOff(dead, onto), sum(dead); end < low || end == low && r < out.Rest {
			// the melds by their lowest card, as best lists them
			in := slices.Clone(chosen)
			slices.SortFunc(in, func(a, b uint16) int { return bits.TrailingZeros16(a) - bits.TrailingZeros16(b) })
			out, low = grouping{Melds: [][]cards.Card{}, Dead: dead, Rest: r}, end
			for _, m := range in {
				out.Melds = append(out.Melds, pick(m))
			}
		}
		for j := from; j < len(ms); j++ {
			if ms[j]&used == 0 {
				try(j+1, used|ms[j], append(chosen, ms[j]))
			}
		}
	}
	try(0, 0, nil)
	return out
}

func addMeld(ms []uint16, h []cards.Card, m uint16) []uint16 {
	var cs []cards.Card
	for i := range h {
		if m>>i&1 == 1 {
			cs = append(cs, h[i])
		}
	}
	if isMeld(cs) {
		return append(ms, m)
	}
	return ms
}

// order: the sort of a hand for the grouping: by rank, then suit; so a run's cards follow its rank order.
func order(c cards.Card) int { return c.Rank()*4 + c.Suit() }

// rest: the count of the rest of a hand's best grouping.
func rest(hand []cards.Card) int { return best(hand).Rest }

// sortHand: the hand as the screen shows it: the melds of the best grouping (each in its order), then the rest
// from low to high.
func sortHand(hand []cards.Card) ([]cards.Card, [][]cards.Card) {
	g := best(hand)
	out := []cards.Card{}
	for _, m := range g.Melds {
		out = append(out, sortMeld(m)...)
	}
	return append(out, sortMeld(g.Dead)...), g.Melds
}

// sortMeld: a set by suit, a run up from its lowest card; the rest by rank.
func sortMeld(m []cards.Card) []cards.Card {
	m = slices.Clone(m)
	slices.SortFunc(m, func(a, b cards.Card) int { return order(a) - order(b) })
	return m
}
