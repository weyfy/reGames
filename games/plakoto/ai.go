package plakoto

import (
	"context"
	"math/rand/v2"
)

// The tablet player looks at every legal play of its dice and takes the one whose position scores best for it,
// as in backgammon: a plain sum, no search. The sum is this game's own: the race (pips), the pins, the mother
// and the single men the other side may pin.
//   - Level 1 counts the race, the pins and its single men, and takes a random play one time in four.
//   - Level 2 weighs each pin by how far the pinned man still has to go, values made points, guards its mother
//     and never plays at random.
//   - Level 3 weighs each single man by the share of the 36 rolls that pin it, hunts the other side's mother
//     keeps the pins it holds in its own home board, values pins higher and leaves its first point early.
//     (A look one throw ahead, at the other side's best answer to each of the 21 throws, played worse than
//     this sum in trials, so there is none.)
//   - All levels see a pinned mother that has not yet ended the game; levels 2 and 3 also play for it (waiting).

// shots[d] is the number of the 36 rolls that move one man exactly d steps (d up to 24), counting the steps of
// two dice and the steps of doubles; points in between are not checked.
var shots [25]int

func init() {
	for a := 1; a <= 6; a++ {
		for b := 1; b <= 6; b++ {
			hit := [25]bool{}
			if a == b {
				for k := 1; k <= 4; k++ {
					hit[a*k] = true
				}
			} else {
				hit[a], hit[b], hit[a+b] = true, true, true
			}
			for d, h := range hit {
				if h {
					shots[d]++
				}
			}
		}
	}
}

// Values of the score, in pips.
const (
	wonScore   = 100000 // a game won (times its count)
	motherCost = 300    // my mother pinned: the game lost twice
	waitScore  = 1500   // a pinned mother that has not yet ended the game: a double game nearly won or lost
)

// waiting values a pinned mother that has not yet ended the game (MotherWaits), from my side.
//   - Their mother pinned, my men still on my first point: nearly won. Bring those men away, and never leave the
//     last one alone where their men can pin it (that gives a draw).
//   - My mother pinned, their men still on their first point: nearly lost. Go for the draw: pin their last man
//     there, and close the points in front of it so that it cannot leave.
//
// Level 1 sees only the nearly won or lost game.
func waiting(p *Pos, level int) float64 {
	if !p.MotherWaits() {
		return 0
	}
	if p.OpMother() {
		s := float64(waitScore)
		if level >= 2 {
			s -= 60 * float64(p.Me[24])
			if p.Me[24] == 1 {
				s -= float64(reach(p, 24)) / 36 * waitScore
			}
		}
		return s
	}
	s := -float64(waitScore)
	if level >= 2 {
		if p.Op[1] == 1 && p.Pin[1] == PinNone {
			n := 0
			for j := 2; j <= 24; j++ {
				if p.free(int8(j)) > 0 {
					n = max(n, shots[j-1])
				}
			}
			s += float64(n) / 36 * waitScore
		}
		for i := 2; i <= 7; i++ {
			if p.Me[i] >= 2 {
				s += 40
			}
		}
	}
	return s
}

// pinValue is what a pin is worth to the pinner, by the steps the pinned man still has to go (25-i for the
// other side's man on my point i; i for mine). Level 3 values pins higher: that won more games in trials.
func pinValue(steps, level int) float64 {
	if level >= 3 {
		return 25 + float64(steps)*0.8
	}
	return 16 + float64(steps)*0.6
}

// Score values the position p after my play, from my side (the other side moves next).
func Score(p Pos, level int) float64 {
	switch out, count := p.End(); out {
	case IWin:
		return float64(wonScore * count)
	case ILose:
		return -float64(wonScore * count)
	case BothMum:
		return 0
	}
	wait := waiting(&p, level)
	if !p.Contact() {
		return race(p, level) + wait
	}
	s := float64(p.OpPips() - p.Pips())
	if level <= 1 {
		for i := 1; i <= 24; i++ {
			switch {
			case p.Pin[i] == PinOp:
				s += 20
			case p.Pin[i] == PinMe:
				s -= 20
			case p.Me[i] == 1:
				s -= 6
			}
		}
		return s + wait
	}
	// Pins: a pinned man is stuck where it lies, the further it still has to go the worse for its side.
	for i := 1; i <= 24; i++ {
		switch p.Pin[i] {
		case PinOp:
			v := pinValue(25-i, level)
			if level >= 3 && i <= 6 {
				v += 8 // a pin in my home board holds while I bring my men in
			}
			s += v
		case PinMe:
			s -= pinValue(i, level)
		}
	}
	// Made points close the way of the other side; the ones in front of their men most.
	for i := 1; i <= 24; i++ {
		if p.Me[i] >= 2 {
			w := 2.0
			if i <= 6 {
				w = 4
			}
			s += w
		}
	}
	// My single men the other side may pin, and my mother.
	for i := 1; i <= 24; i++ {
		if p.Me[i] != 1 || p.Pin[i] != PinNone || p.Op[i] != 0 {
			continue
		}
		n := reach(&p, i)
		if n == 0 {
			continue
		}
		cost := pinValue(i, level) * 1.5
		if i == 24 {
			cost = motherCost
		}
		if level == 2 {
			if i == 24 {
				s -= cost * float64(min(n, 18)) / 36
			} else {
				s -= 5
			}
			continue
		}
		s -= float64(n) / 36 * cost
	}
	// Men piled on my first point are slow to come round, and the last two there guard the mother.
	if level >= 3 && p.Me[24] > 2 {
		s -= 4 * float64(p.Me[24]-2)
	}
	// Their mother alone on my 1 point within reach of my men: a chance to win twice.
	if level >= 3 && p.Op[1] == 1 && p.Pin[1] == PinNone {
		n := 0
		for j := 2; j <= 24; j++ {
			if p.free(int8(j)) > 0 {
				n = max(n, shots[j-1])
			}
		}
		s += float64(n) / 36 * 60
	}
	return s + wait
}

// reach is the largest number of the 36 rolls with which one free man of the other side lands on my point i.
// Their men move up in my numbering, so they come from the points below i.
func reach(p *Pos, i int) int {
	n := 0
	for j := 1; j < i; j++ {
		free := p.Op[j]
		if p.Pin[j] == PinOp {
			free--
		}
		if free > 0 {
			n = max(n, shots[i-j])
		}
	}
	return n
}

// race values a position without contact: fewer pips, and in the home board no men piled on one point.
func race(p Pos, level int) float64 {
	s := float64(p.OpPips()-p.Pips()) + float64(p.Me[0])*2
	if level >= 3 {
		for i := 1; i <= 6; i++ {
			if p.Me[i] > 3 {
				s -= float64(p.Me[i]-3) * 0.6
			}
		}
	}
	return s
}

// maxScored caps the plays the tablet weighs in one turn (its nodes); a turn has far fewer in practice
// (TestTabletCap measures the most).
const maxScored = 20000

// Choose picks the tablet's play for the dice in left. ctx ends the search early (then the best so far).
func Choose(ctx context.Context, p Pos, left []int8, level int, rnd *rand.Rand) Play {
	pl, _ := choose(ctx, p, left, level, rnd)
	return pl
}

// choose is Choose that also tells how many plays it weighed.
func choose(ctx context.Context, p Pos, left []int8, level int, rnd *rand.Rand) (Play, int) {
	plays := p.Plays(left)
	if len(plays) == 1 {
		return plays[0], 0
	}
	if level <= 1 && rnd.IntN(4) == 0 {
		return plays[rnd.IntN(len(plays))], 0
	}
	best, bestScore, n := 0, 0.0, 0
	for i, pl := range plays {
		if n >= maxScored || i%64 == 0 && ctx.Err() != nil {
			break
		}
		sc := Score(pl.After, level)
		n++
		if i == 0 || sc > bestScore {
			best, bestScore = i, sc
		}
	}
	return plays[best], n
}
