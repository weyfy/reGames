package losingchess

import (
	"context"
	"errors"

	"gamespaper/kit"
)

// The door of tools/times, which measures on the tablet how long the slow parts take. It changes no play.

// TimesLevels is the number of the tablet's levels. The search has no time limit, only a node cap per level.
const TimesLevels = levels

// TimesNodes gives the node cap of a level.
func TimesNodes(level int) int { return Nodes[level] }

// TimesTurn prepares the tablet's move as Think searches it, without the pause Think adds for the screen: the
// position after plies random legal moves from the start drawn from seed (and on, move by move, to the first
// position with two moves or more: a forced move is not searched), then search at level with the source
// Think gives it (kit.Rand(seed, 3)). turn runs the search and returns the move and the count of positions searched.
func TimesTurn(level, plies int, seed uint64) (turn func(ctx context.Context) (string, int), err error) {
	p, err := timesPos(level, plies, seed)
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context) (string, int) {
		m, n := search(ctx, p, level, kit.Rand(seed, 3))
		return m.uci(), n
	}, nil
}

func timesPos(level, plies int, seed uint64) (pos, error) {
	if level < 1 || level > levels || plies < 0 {
		return pos{}, errors.New("bad level or plies")
	}
	p := startPos()
	r := kit.Rand(seed, 2)
	for i := 0; i < plies; i++ {
		if p.over() {
			return pos{}, errors.New("the game ended before the position")
		}
		ms := p.legal()
		p = p.play(ms[r.IntN(len(ms))])
	}
	for i := 0; ; i++ {
		if p.over() || i == 40 {
			return pos{}, errors.New("no position with two moves")
		}
		ms := p.legal()
		if len(ms) >= 2 {
			return p, nil
		}
		p = p.play(ms[0])
	}
}
