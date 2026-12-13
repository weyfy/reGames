package crosstiles

import (
	"encoding/json"
	"errors"
	"fmt"

	"gamespaper/kit"
)

// The door of tools/times, which measures on the tablet how long the slow parts take. It changes no play.

// TimesLevels is the number of the tablet's levels.
const TimesLevels = levels

// TimesTurn prepares a choice of the tablet's player as Think makes it, without the pause Think adds for the
// screen: a new game against the tablet in lang at level from seed (New builds the language's word tree), then
// turns whole turns of both seats, each the choice of level 1 (drawn from seed), and the word list of level built.
// blanks (0 to 2) of the rack of the seat to move turn into blanks, as TestThinkTime gives them for the widest
// search. choice chooses for that seat at level and returns what it does.
func TimesTurn(lang string, level, turns, blanks int, seed uint64) (choice func() string, err error) {
	if level < 1 || level > levels || turns < 0 || blanks < 0 || blanks > 2 {
		return nil, errors.New("bad level, turns or blanks")
	}
	gm, err := newGame(json.RawMessage(fmt.Sprintf(`{"mode":"tablet","level":%d,"lang":%q}`, level, lang)), kit.Rand(seed, 1))
	if err != nil {
		return nil, err
	}
	g := gm.(*state)
	r := kit.Rand(seed, 2)
	for i := 0; i < turns; i++ {
		if g.Over {
			return nil, errors.New("the game ended before the position")
		}
		g.apply(g.Turn, choose(g.knowFor(g.Turn), 1, r))
	}
	if g.Over {
		return nil, errors.New("the game is over")
	}
	dictOf(lang, levelsTable[level].words)
	k, rnd := g.knowFor(g.Turn), kit.Rand(seed, 3)
	if len(k.Rack) < blanks {
		return nil, errors.New("too few tiles on the rack")
	}
	for i := 0; i < blanks; i++ {
		k.Rack[i] = blankTile
	}
	return func() string { return timesSay(choose(k, level, rnd)) }, nil
}

func timesSay(d decision) string {
	switch {
	case len(d.Lay) > 0:
		return fmt.Sprintf("lays %d tiles", len(d.Lay))
	case len(d.Swap) > 0:
		return fmt.Sprintf("swaps %d tiles", len(d.Swap))
	}
	return "passes"
}
