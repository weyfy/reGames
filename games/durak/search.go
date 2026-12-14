package durak

import "gamespaper/kit/cards"

// The open end game: the stock is empty and two places hold cards. Then every card the place does not see lies
// in the other hand, so level 3 searches the game to its end (win, draw, loss) with alpha-beta. A count of
// positions caps the search, not the clock: at the cap it plays its level 2 choice, unless it already proved a
// win.

// nodeCap: positions one search may visit. It holds the tablet's turn far under 3 seconds (TestSearchCap).
var nodeCap = 40_000

type searcher struct {
	me, opp int
	nodes   int
	memo    map[memoKey]memoVal
}

// memoKey: a position at the start of a bout: the two hands and who attacks.
type memoKey struct {
	me, opp  uint64
	attacker int
}

type memoVal struct {
	v, flag int // flag: 0 exact, 1 at least v, -1 at most v
}

func mask(cs []cards.Card) uint64 {
	var m uint64
	for _, c := range cs {
		m |= 1 << c
	}
	return m
}

// endgame: the searched action, when the end game is open and the search ends in time or proves a win.
func endgame(k *know) (action, bool) {
	if k.Stock > 0 {
		return action{}, false
	}
	opp := -1
	for q := range k.N {
		if q != k.Me && k.Counts[q] > 0 {
			if opp >= 0 {
				return action{}, false // three places still hold cards
			}
			opp = q
		}
	}
	if opp < 0 || len(k.Hand) == 0 || k.Defender != k.Me && k.Defender != opp {
		return action{}, false
	}
	theirs := append(k.unseen(true), k.Known[opp]...)
	if len(theirs) != k.Counts[opp] {
		return action{}, false
	}
	b := k.boutOf()
	b.Hands[opp] = theirs
	s := &searcher{me: k.Me, opp: opp, memo: map[memoKey]memoVal{}}
	best, bestV, done := action{}, -2, true
	for _, m := range s.moves(b) {
		nb, end := s.play(b, m)
		v, ok := s.value(nb, end, -1, 1)
		if !ok {
			done = false
			break
		}
		if v > bestV {
			best, bestV = m, v
		}
		if v == 1 {
			return best, true
		}
	}
	if !done || bestV == -2 {
		return action{}, false
	}
	return best, true
}

// moves: the actions of the place to act, the likely best first. A lead is one card, or all cards of a rank.
func (s *searcher) moves(b *bout) []action {
	p := b.Turn
	hand := sortHand(b.Hands[p], b.Trump) // low and plain first, trumps last
	var out []action
	switch b.Step {
	case stepLead:
		for _, c := range hand {
			out = append(out, action{Lead: []cards.Card{c}})
		}
		for _, c := range hand {
			var cs []cards.Card
			for _, x := range hand {
				if x.Rank() == c.Rank() && len(cs) < b.Limit {
					cs = append(cs, x)
				}
			}
			if len(cs) > 1 && cs[0] == c {
				out = append(out, action{Lead: cs})
			}
		}
	case stepDefend:
		byWorth := sortByWorth(hand, b.Trump)
		for _, i := range b.open() {
			for _, c := range byWorth {
				if beats(c, b.Table[i].A, b.Trump) {
					c, i := c, i
					out = append(out, action{Beat: &c, On: &i})
				}
			}
		}
		out = append(out, action{Take: true})
	default:
		for _, c := range b.canAdd(p) {
			c := c
			out = append(out, action{Add: &c})
		}
		out = append(out, action{Done: true})
	}
	return out
}

func sortByWorth(h []cards.Card, t int) []cards.Card {
	k := know{Trump: t, Hand: h}
	return k.lowFirst()
}

// copyBout: a bout with its own hands and table.
func copyBout(b *bout) *bout {
	nb := *b
	for p := range b.N {
		nb.Hands[p] = append([]cards.Card(nil), b.Hands[p]...)
	}
	nb.Table = append([]pair(nil), b.Table...)
	return &nb
}

// play: the bout after action a; end is +1 (I won), 0 (a draw), -1 (I lost) or 2 (the game goes on).
func (s *searcher) play(b *bout, a action) (*bout, int) {
	nb := copyBout(b)
	var res int
	switch {
	case a.Lead != nil:
		res = nb.lead(a.Lead)
	case a.Beat != nil:
		res = nb.beat(*a.Beat, *a.On)
	case a.Take:
		res = nb.take()
	case a.Add != nil:
		res = nb.add(nb.Turn, *a.Add)
	default:
		res = nb.done(nb.Turn)
	}
	if res == goesOn || res == refused {
		return nb, 2
	}
	def := nb.Defender
	laid := nb.laid()
	nb.Table = []pair{}
	if res == taken {
		nb.Hands[def] = append(nb.Hands[def], laid...)
	}
	in := func(p int) bool { return len(nb.Hands[p]) > 0 }
	switch {
	case !in(s.me) && !in(s.opp):
		return nb, 0
	case !in(s.me):
		return nb, 1
	case !in(s.opp):
		return nb, -1
	}
	// two places hold cards: after a beaten bout the defender attacks, after a take the other one (the attacker
	// may be a third place that went out in this bout)
	next := def
	if res == taken {
		next = s.me + s.opp - def
	}
	nb.Attacker = next
	nb.Defender = s.me + s.opp - next
	nb.Limit = min(maxBout, len(nb.Hands[nb.Defender]))
	nb.Step, nb.Turn = stepLead, next
	return nb, 2
}

// value: the result of the position for me under best play, in the window (alpha, beta); ok false at the cap.
func (s *searcher) value(b *bout, end, alpha, beta int) (int, bool) {
	if end != 2 {
		return end, true
	}
	s.nodes++
	if s.nodes > nodeCap {
		return 0, false
	}
	var key memoKey
	lead := b.Step == stepLead
	if lead {
		key = memoKey{mask(b.Hands[s.me]), mask(b.Hands[s.opp]), b.Attacker}
		if m, ok := s.memo[key]; ok {
			switch {
			case m.flag == 0:
				return m.v, true
			case m.flag == 1 && m.v >= beta:
				return m.v, true
			case m.flag == -1 && m.v <= alpha:
				return m.v, true
			}
		}
	}
	a0, b0 := alpha, beta
	maxing := b.Turn == s.me
	best := 2
	if maxing {
		best = -2
	}
	for _, m := range s.moves(b) {
		nb, e := s.play(b, m)
		v, ok := s.value(nb, e, alpha, beta)
		if !ok {
			return 0, false
		}
		if maxing {
			best = max(best, v)
			alpha = max(alpha, v)
		} else {
			best = min(best, v)
			beta = min(beta, v)
		}
		if alpha >= beta {
			break
		}
	}
	if lead {
		flag := 0
		switch {
		case best <= a0:
			flag = -1
		case best >= b0:
			flag = 1
		}
		s.memo[key] = memoVal{best, flag}
	}
	return best, true
}
