package draughts

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"gamespaper/kit"
)

// The door of tools/times, which measures on the tablet how long the slow parts take. It changes no play.

// TimesLimit is turnLimit: the most one search of the tablet's turn may take.
const TimesLimit = turnLimit

// TimesLevels is the number of the tablet's levels.
const TimesLevels = levels

// TimesBudget is the search's time at the top level, budget[levels]; turnLimit stops it at the latest.
func TimesBudget() time.Duration { return budget[levels] }

// TimesTurn prepares the tablet's turn as Think searches it, without the pause Think adds for the screen: the
// board of rules after plies random legal turns drawn from seed (and on, turn by turn, to the first position with two
// turns or more: a forced turn is not searched), then search at level with the source Think gives
// it (kit.Rand(seed, 1)). turn runs the search and returns the turn's path and the count of positions searched.
func TimesTurn(rules string, level, plies int, seed uint64) (turn func(ctx context.Context) (string, int), err error) {
	p, err := timesPos(rules, level, plies, seed)
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context) (string, int) {
		m, n := search(ctx, p, level, kit.Rand(seed, 1))
		return timesPath(m), n
	}, nil
}

func timesPos(rules string, level, plies int, seed uint64) (pos, error) {
	v, ok := variantOf(rules)
	if !ok || level < 1 || level > levels || plies < 0 {
		return pos{}, errors.New("bad rules, level or plies")
	}
	p := newPos(v)
	r := kit.Rand(seed, 2)
	for i := 0; i < plies; i++ {
		ms := p.moves()
		if len(ms) == 0 {
			return pos{}, errors.New("the game ended before the position")
		}
		p.do(ms[r.IntN(len(ms))])
	}
	for i := 0; ; i++ {
		ms := p.moves()
		if len(ms) >= 2 {
			return p, nil
		}
		if len(ms) == 0 || i == 40 {
			return pos{}, errors.New("no position with two turns")
		}
		p.do(ms[0])
	}
}

func timesPath(m move) string {
	s := make([]string, len(m.path))
	for i, q := range m.path {
		s[i] = strconv.Itoa(int(q))
	}
	return strings.Join(s, "-")
}
