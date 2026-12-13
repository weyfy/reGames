package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"sync"
	"time"

	"gamespaper/games/backgammon"
	"gamespaper/games/chess"
	"gamespaper/games/crosstiles"
	"gamespaper/games/delta"
	"gamespaper/games/dicecore"
	"gamespaper/games/dominoes"
	"gamespaper/games/draughts"
	"gamespaper/games/fiverow"
	"gamespaper/games/ghost"
	"gamespaper/games/liarsdice"
	"gamespaper/games/mancala"
	"gamespaper/games/mill"
	"gamespaper/games/plakoto"
	"gamespaper/games/reversi"
	"gamespaper/games/sprouts"
	"gamespaper/games/sudokurace"
	"gamespaper/games/wordchain"
	"gamespaper/games/yacht"
	"gamespaper/kit"
	"gamespaper/kit/cards"
	"gamespaper/kit/table"
)

// The sweep, after the required list: every game of games.list with a tablet seat (one tablet move at the top
// level, from the start; also the games in seatedWithoutWays) and every other game without Ways that makes a new game from its seed (a new puzzle at the
// largest size and hardest level, two seeds). Both go through kit.Def alone, the door the helper uses: the options
// are found by trying, highest first, and the note names the ones used. A game this door can not drive shows
// "not measured" with the reason.

var sweepList = sync.OnceValue(func() []measure {
	var out []measure
	for _, d := range games() {
		switch {
		case slices.Contains(d.Ways, kit.WayTablet), slices.Contains(seatedWithoutWays, d.ID):
			out = append(out, tabletMove(d))
		case len(d.Ways) == 0:
			out = append(out, newPuzzle(d))
		}
	}
	return out
})

func sweep() []measure { return sweepList() }

// seatedWithoutWays are the games without Ways that seat the tablet (their own sheet sets the seats): the sweep
// measures their tablet move, not a new game. TestSeatedWithoutWays finds them by trying.
var seatedWithoutWays = []string{"backgammon", "ludo", "yacht", "snakes", "poker"}

// quiet sets the games' pauses that are reachable from here to 0, so a tablet move measures its work and not the
// wait that lets the player see it. Only the sweep's child processes call it.
func quiet() {
	table.Pause, cards.Pause = 0, 0
	crosstiles.Pause, ghost.Pause, wordchain.Pause, sprouts.Pause, delta.Pause = 0, 0, 0, 0, 0
	dominoes.NoWait()
	liarsdice.NoWait()
	sudokurace.NoWait()
}

// pads are the games whose tablet move waits until a shortest time has passed, a value inside the game that is
// not reachable from here (ms): their time is at least this, and a median near it means the work took less. Dots
// waits this long before each line and chooses the line in Think, which is timed too.
var pads = map[string]int{
	"chess": 400, "losingchess": 400, "fourrow": 500, "draughts": 600, "fiverow": 600, "mill": 600, "reversi": 600,
	"mancala": 600, "dots": 600, "tafl": 500, "konane": 500, "xiangqi": 500, "honeycomb": 500, "foxgeese": 500,
	"seabattle": 700, "raid": 600, "racetrack": 400, "dicesheets": 400,
}

// limits are the time limits of the games that have one, at the top level (the doors in the games).
// fills: the search runs until that time (iterative deepening), so a time just over it is the design.
var limits = map[string]struct {
	d     time.Duration
	name  string
	fills bool
}{
	"chess":       {chess.TimesLimit(), "chess.levels[top].ms", true},
	"draughts":    {draughts.TimesBudget(), "draughts.budget[levels]", true},
	"mill":        {mill.TimesLimit(), "mill.budget[levels]", true},
	"reversi":     {reversi.TimesLimit(), "reversi.budget[levels]", true},
	"mancala":     {mancala.TimesLimit(), "mancala.budget[levels]", true},
	"fiverow":     {fiverow.TimesLimit(), "fiverow.budget[levels]", true},
	"sprouts":     {sprouts.TimesLimit, "sprouts.thinkTime", true},
	"plakoto":     {plakoto.TimesLimit, "plakoto.thinkLimit", false},
	"backgammon":  {backgammon.TimesLimit, "backgammon.thinkLimit", false},
	"yacht":       {yacht.TimesLimit(), "yacht.thinkLimit", false},
	"hundred":     {dicecore.Limit, "dicecore.Limit", false},
	"pig":         {dicecore.Limit, "dicecore.Limit", false},
	"ship":        {dicecore.Limit, "dicecore.Limit", false},
	"shutbox":     {dicecore.Limit, "dicecore.Limit", false},
	"tenthousand": {dicecore.Limit, "dicecore.Limit", false},
}

// option is one set of options New is tried with, and how the note names it.
type option struct{ json, label string }

// tabletLevels are the tablet options by level, the highest first; per level the tablet alone, the tablet second
// (human 2, side b) and a table of tablet seats only. The last holds the bare tablet mode.
func tabletLevels() [][]option {
	var out [][]option
	add := func(lv string, n int) {
		var group []option
		group = append(group,
			option{`{"mode":"tablet","level":` + lv + `}`, "level " + lv},
			option{`{"mode":"tablet","level":` + lv + `,"human":2}`, "level " + lv + ", the tablet first (human 2)"},
			option{`{"mode":"tablet","level":` + lv + `,"side":"b"}`, "level " + lv + ", the tablet first (side b)"})
		if n > 0 {
			for seats := 2; seats <= 4; seats++ {
				ps := table.Defaults(seats)
				for i := range ps {
					ps[i].Tablet, ps[i].Level = true, n
				}
				b, _ := json.Marshal(ps)
				group = append(group, option{`{"players":` + string(b) + `,"dice":"tablet"}`,
					fmt.Sprintf("%d tablet seats at level %d", seats, n)})
			}
		}
		out = append(out, group)
	}
	for lv := 9; lv >= 1; lv-- {
		add(strconv.Itoa(lv), lv)
	}
	for _, w := range levelWords {
		add(strconv.Quote(w), 0)
	}
	add("0", 0)
	return append(out, []option{{`{"mode":"tablet"}`, "the tablet, its defaults"}})
}

// seedsPerLevel: a level New takes is tried with this many seeds (who deals or begins may depend on it) before
// the game counts as one whose player acts first. A lower level is not tried then: it would not be the top one.
const seedsPerLevel = 4

// levelWords are the word levels, hardest first.
var levelWords = []string{"hardest", "expert", "hard", "medium", "normal", "easy"}

// sizeWords are the word sizes, largest first.
var sizeWords = []string{"huge", "large", "big", "medium", "normal", "small"}

// puzzleOptions are tried in this order: the largest size first, per size the hardest level first; then without a
// size, then without both.
func puzzleOptions() []option {
	var sizes, levels []string
	for s := 30; s >= 3; s-- {
		sizes = append(sizes, strconv.Itoa(s))
	}
	for _, w := range sizeWords {
		sizes = append(sizes, strconv.Quote(w))
	}
	for _, w := range levelWords {
		levels = append(levels, strconv.Quote(w))
	}
	for lv := 9; lv >= 1; lv-- {
		levels = append(levels, strconv.Itoa(lv))
	}
	var out []option
	for _, s := range append(sizes, "") {
		for _, lv := range append(levels, "") {
			var js, label []byte
			sep := ""
			if s != "" {
				js, label, sep = append(js, `"size":`+s...), append(label, "size "+s...), ", "
			}
			if lv != "" {
				js, label = append(js, sep+`"level":`+lv...), append(label, sep+"level "+lv...)
			}
			if len(label) == 0 {
				label = []byte("the defaults")
			}
			out = append(out, option{"{" + string(js) + "}", string(label)})
		}
	}
	return out
}

// newGame is d.New that turns a panic into an error (an option the game does not check).
func newGame(d kit.Def, opts string, rnd *rand.Rand) (g kit.Game, err error) {
	defer func() {
		if p := recover(); p != nil {
			g, err = nil, fmt.Errorf("New panicked: %v", p)
		}
	}()
	return d.New(json.RawMessage(opts), rnd)
}

// thinkOf gives the game's tablet job now, or nil (a panic counts as nil).
func thinkOf(g kit.Game) (job func(context.Context) func()) {
	t, ok := g.(kit.Thinker)
	if !ok {
		return nil
	}
	defer func() {
		if recover() != nil {
			job = nil
		}
	}()
	return t.Think()
}

// ignored tells whether New takes opts with key set to a value no game allows: then the game does not read key
// (or does not check it), and the note says so.
func ignored(d kit.Def, opts, key string) bool {
	var m map[string]any
	if json.Unmarshal([]byte(opts), &m) != nil {
		return false
	}
	if _, ok := m[key]; !ok {
		return false
	}
	if _, isWord := m[key].(string); isWord {
		m[key] = "no such value"
	} else {
		m[key] = -1
	}
	b, _ := json.Marshal(m)
	_, err := newGame(d, string(b), kit.Rand(1, 1))
	return err == nil
}

func tabletMove(d kit.Def) measure {
	m := measure{name: "sweep-" + d.ID, what: "one tablet move, top level, from the start (" + d.ID + ")"}
	if l, ok := limits[d.ID]; ok {
		m.limit, m.limitName, m.fills = l.d, l.name, l.fills
	} else if p, ok := pads[d.ID]; ok {
		m.limitName = fmt.Sprintf("its pause of %d ms counts", p)
	}
	m.prep = func(run int) (job, error) {
		quiet()
		var lastErr error
		for _, group := range tabletLevels() {
			taken := false
			for k := range uint64(seedsPerLevel) {
				for _, o := range group {
					g, err := newGame(d, o.json, kit.Rand(uint64(run), 7+k))
					if err != nil {
						lastErr = err
						continue
					}
					taken = true
					if thinkOf(g) == nil {
						continue
					}
					return tabletJob(d, g, o, k), nil
				}
				if !taken {
					break // New takes no option of this level: the next level
				}
			}
			if taken {
				return nil, errors.New(notMeasured + "the player acts first (a card, a bid, ships to place, a word): " +
					"a tablet move needs the player's action, which only the helper's drivers make (hand work)")
			}
		}
		return nil, errors.New(notMeasured + "New takes none of the tablet options tried (" + short(fmt.Sprint(lastErr)) +
			"): no tablet player to time")
	}
	return m
}

// tabletJob times one tablet move of g: Think (which some games use to choose), the job and its apply.
func tabletJob(d kit.Def, g kit.Game, o option, seed uint64) job {
	note := o.label
	if seed > 0 {
		note += fmt.Sprintf(", seed variant %d", seed)
	}
	if ignored(d, o.json, "level") {
		note += " (New takes any level)"
	}
	if p, ok := pads[d.ID]; ok {
		note += fmt.Sprintf("; at least %d ms (its pause)", p)
	}
	return func(ctx context.Context) (string, error) {
		j := thinkOf(g)
		if j == nil {
			return "", errors.New("no tablet move the second time")
		}
		apply := j(ctx)
		if apply == nil {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			return "", errors.New("the tablet's job gave no move")
		}
		apply()
		return note, nil
	}
}

func short(s string) string {
	if len(s) > 80 {
		return s[:80] + "…"
	}
	return s
}

func newPuzzle(d kit.Def) measure {
	return measure{name: "sweep-" + d.ID + "-new", what: "a new game, largest size and hardest level (" + d.ID + ")",
		runs: 2,
		prep: func(run int) (job, error) {
			return func(ctx context.Context) (string, error) {
				var lastErr error
				for _, o := range puzzleOptions() {
					g, err := newGame(d, o.json, kit.Rand(uint64(run), 1))
					if err != nil {
						lastErr = err
						continue
					}
					stopClock(ctx)
					// Untimed: a game that is the same for every seed has no generator.
					other, err := newGame(d, o.json, kit.Rand(uint64(run)+100, 1))
					a, errA := g.Save()
					b, errB := other.Save()
					if err == nil && errA == nil && errB == nil && bytes.Equal(a, b) {
						return "", errors.New(notMeasured + "no generator: the same game for every seed")
					}
					note := o.label
					for _, k := range []string{"size", "level"} {
						if ignored(d, o.json, k) {
							note += " (New takes any " + k + ")"
						}
					}
					return note, nil
				}
				return "", errors.New(notMeasured + "New refused every option tried: " + short(fmt.Sprint(lastErr)))
			}, nil
		}}
}
