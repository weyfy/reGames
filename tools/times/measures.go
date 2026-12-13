package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"time"

	"gamespaper/games/beads"
	"gamespaper/games/cages"
	"gamespaper/games/crosstiles"
	"gamespaper/games/draughts"
	"gamespaper/games/ghost"
	"gamespaper/games/hedge"
	"gamespaper/games/losingchess"
	"gamespaper/games/neighbours"
	"gamespaper/games/plakoto"
	"gamespaper/games/quiz"
	"gamespaper/games/railway"
	"gamespaper/games/wordtree"
	"gamespaper/kit"
	"gamespaper/link/nearby"
)

// job is the timed part of one run; its text goes to the table's note.
type job func(ctx context.Context) (string, error)

// measure is one line of the table. prep runs in the child before the clock starts (run is 1..--runs) and gives
// the timed part.
type measure struct {
	name, what string
	limit      time.Duration // the code's limit, 0 for none
	limitName  string        // the constant, or what bounds the work when there is no time limit
	runs       int           // at most this many runs, 0 for --runs
	fills      bool          // the work runs until limit (a search's time): OVER only past limit and a tenth
	prep       func(run int) (job, error)
}

func (m measure) limitText() string {
	if m.limit > 0 && m.fills {
		return strconv.FormatInt(m.limit.Milliseconds(), 10) + " " + m.limitName + " (fills it)"
	}
	if m.limit > 0 {
		return strconv.FormatInt(m.limit.Milliseconds(), 10) + " " + m.limitName
	}
	if m.limitName != "" {
		return "none (" + m.limitName + ")"
	}
	return "none"
}

// extra holds measurements the tests add (a made-up slow one).
var extra []measure

// measures is the whole list: the required ones first, then the sweep.
func measures() []measure {
	return append(append(required(), extra...), sweep()...)
}

func find(name string) (measure, bool) {
	for _, m := range measures() {
		if m.name == name {
			return m, true
		}
	}
	return measure{}, false
}

// fixed prepares a job that does not depend on the run.
func fixed(j job) func(int) (job, error) { return func(int) (job, error) { return j, nil } }

// heapAdded runs f and gives the heap it leaves alive (after a collection before and after) in MB.
func heapAdded(f func() any) float64 {
	var a, b runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&a)
	keep := f()
	runtime.GC()
	runtime.ReadMemStats(&b)
	runtime.KeepAlive(keep)
	return float64(int64(b.HeapAlloc)-int64(a.HeapAlloc)) / (1 << 20)
}

func required() []measure {
	var out []measure

	// 1. Draughts: the tablet's turn at levels 3 and 4 on the large and the Turkish board.
	positions := []struct {
		name  string
		plies int
		seed  uint64
		what  string
	}{{"start", 0, 1, "start"}, {"mid1", 16, 1, "16 random plies, seed 1"}, {"mid2", 30, 2, "30 random plies, seed 2"}}
	for _, b := range []struct{ id, rules string }{{"large", "international"}, {"turkish", "turkish"}} {
		for _, lv := range []int{3, 4} {
			for _, p := range positions {
				out = append(out, measure{
					name:  fmt.Sprintf("draughts-%s-l%d-%s", b.id, lv, p.name),
					what:  fmt.Sprintf("draughts %s, level %d, %s", b.rules, lv, p.what),
					limit: draughts.TimesLimit, limitName: "draughts.turnLimit",
					prep: func(int) (job, error) {
						turn, err := draughts.TimesTurn(b.rules, lv, p.plies, p.seed)
						if err != nil {
							return nil, err
						}
						return func(ctx context.Context) (string, error) {
							path, n := turn(ctx)
							if path == "" {
								return "", errNoMove
							}
							return fmt.Sprintf("%d positions", n), nil
						}, nil
					},
				})
			}
		}
	}

	// 2. Losing chess (no time limit: a node cap) and Plakoto (Choose under thinkLimit) at the top level.
	top := losingchess.TimesLevels
	for _, p := range []struct {
		name  string
		plies int
		what  string
	}{{"start", 0, "start"}, {"mid", 20, "20 random plies, seed 1"}} {
		out = append(out, measure{
			name: "losingchess-l" + strconv.Itoa(top) + "-" + p.name, what: fmt.Sprintf("losing chess, level %d, %s", top, p.what),
			limitName: fmt.Sprintf("cap %d losingchess.Nodes", losingchess.TimesNodes(top)),
			prep: func(int) (job, error) {
				turn, err := losingchess.TimesTurn(top, p.plies, 1)
				if err != nil {
					return nil, err
				}
				return func(ctx context.Context) (string, error) {
					m, n := turn(ctx)
					if m == "" {
						return "", errNoMove
					}
					return fmt.Sprintf("%d positions", n), nil
				}, nil
			},
		})
	}
	ptop := plakoto.TimesLevels
	for _, p := range []struct {
		name  string
		turns int
		dice  [2]int8
		what  string
	}{{"start", 0, [2]int8{3, 3}, "start, dice 3 3"}, {"mid", 20, [2]int8{3, 3}, "after 20 random turns (seed 1), dice 3 3"}} {
		out = append(out, measure{
			name: "plakoto-l" + strconv.Itoa(ptop) + "-" + p.name, what: fmt.Sprintf("plakoto, level %d, %s", ptop, p.what),
			limit: plakoto.TimesLimit, limitName: "plakoto.thinkLimit",
			prep: func(int) (job, error) {
				pos, err := plakotoPos(p.turns, 1)
				if err != nil {
					return nil, err
				}
				left := plakoto.Turn(p.dice[0], p.dice[1])
				return func(ctx context.Context) (string, error) {
					tctx, cancel := context.WithTimeout(ctx, plakoto.TimesLimit) // as Think
					defer cancel()
					pl := plakoto.Choose(tctx, pos, left, ptop, kit.Rand(1, 4))
					return fmt.Sprintf("%d steps", len(pl.Steps)), nil
				}, nil
			},
		})
	}

	// 3. New puzzles at the largest size and the hardest level; run i is seed i.
	for _, p := range []struct {
		id   string
		def  kit.Def
		opts string
	}{
		{"neighbours", neighbours.Def(), `{"size":9,"level":"hard"}`},
		{"beads", beads.Def(), `{"size":9,"level":"hard"}`},
		{"hedge", hedge.Def(), `{"size":9,"level":"hard"}`},
		{"railway", railway.Def(), `{"size":8,"level":"hard"}`},
	} {
		out = append(out, measure{
			name: p.id + "-new", what: p.id + " New " + p.opts + ", run i: seed i",
			limitName: "maxTries",
			prep: func(run int) (job, error) {
				return func(context.Context) (string, error) {
					_, err := p.def.New(json.RawMessage(p.opts), kit.Rand(uint64(run), 1))
					return "", err
				}, nil
			},
		})
	}

	// 4. Cages: the hint at size 6 on a half-filled puzzle, and on the fresh one.
	for _, c := range []struct {
		name string
		half bool
		what string
	}{{"cages-6-hint", true, "half the empty cells right"}, {"cages-6-hint-fresh", false, "no cell filled"}} {
		out = append(out, measure{
			name: c.name, what: `cages {"size":6,"level":"hard"} seed 1, ` + c.what + ", hint",
			prep: func(int) (job, error) {
				g, err := filled(cages.Def(), `{"size":6,"level":"hard"}`, 1, c.half)
				if err != nil {
					return nil, err
				}
				return func(context.Context) (string, error) {
					return "", g.Act(json.RawMessage(`{"hint":true}`))
				}, nil
			},
		})
	}

	// 5. The word tree of each language, and Ghost's first start at Strong (its trees and their solved table).
	for _, lang := range []string{"de", "en"} {
		out = append(out, measure{
			name: "wordtree-" + lang, what: fmt.Sprintf("wordtree.Build(Whole(%s), %d): the whole list", lang, ghost.MinWord),
			prep: fixed(func(context.Context) (string, error) {
				var t *wordtree.Tree
				mb := heapAdded(func() any { t = wordtree.Build(wordtree.Whole(lang), ghost.MinWord); return t })
				return fmt.Sprintf("%d words, %d nodes, +%.1f MB heap", t.Words, t.Nodes(), mb), nil
			}),
		})
	}
	for _, lang := range []string{"de", "en"} {
		opts := fmt.Sprintf(`{"mode":"tablet","lang":"%s","level":%d}`, lang, ghost.Levels)
		out = append(out, measure{
			name: "ghost-" + lang + "-strong", what: "ghost New " + opts + ", first start",
			prep: fixed(func(context.Context) (string, error) {
				var err error
				mb := heapAdded(func() any {
					var g kit.Game
					g, err = ghost.Def().New(json.RawMessage(opts), kit.Rand(1, 1))
					return g
				})
				return fmt.Sprintf("+%.1f MB heap", mb), err
			}),
		})
	}

	// 6. Play nearby: one whole key exchange, both sides in this process.
	out = append(out, measure{
		name: "nearby-key-exchange", what: "link/nearby: guest and host handshake over a socket pair",
		prep: fixed(func(context.Context) (string, error) { return "", nearby.TimesShake("482913", "482913") }),
	})

	// 7. The quiz: the bank as the helper reads it at its start, then a first round.
	for _, lang := range []string{"de", "en"} {
		opts := fmt.Sprintf(`{"mode":"tablet","vs":3,"lang":"%s","level":3}`, lang)
		out = append(out, measure{
			name: "quiz-" + lang, what: "quiz: read the bank, New " + opts,
			prep: fixed(func(context.Context) (string, error) {
				n, err := quiz.TimesBank()
				if err != nil {
					return "", err
				}
				_, err = quiz.Def().New(json.RawMessage(opts), kit.Rand(1, 1))
				return fmt.Sprintf("%d questions", n), err
			}),
		})
	}

	// 8. Crossword tiles, German, Strong: New (it builds the word tree), the first move, a move on a middle board.
	ctop := crosstiles.TimesLevels
	copts := fmt.Sprintf(`{"mode":"tablet","level":%d,"lang":"de"}`, ctop)
	out = append(out, measure{
		name: fmt.Sprintf("crosstiles-de-l%d-new", ctop), what: "crosstiles New " + copts + ", word tree cold",
		prep: fixed(func(context.Context) (string, error) {
			var err error
			mb := heapAdded(func() any {
				var g kit.Game
				g, err = crosstiles.Def().New(json.RawMessage(copts), kit.Rand(1, 1))
				return g
			})
			return fmt.Sprintf("+%.1f MB heap", mb), err
		}),
	})
	for _, p := range []struct {
		name          string
		turns, blanks int
		what          string
	}{{"first", 0, 0, "first move, empty board"}, {"mid", 8, 0, "after 8 turns at level 1 (seed 1)"},
		{"mid-blanks", 8, 2, "after 8 turns at level 1 (seed 1), two blanks"}} {
		out = append(out, measure{
			name: fmt.Sprintf("crosstiles-de-l%d-%s", ctop, p.name), what: fmt.Sprintf("crosstiles de, level %d, %s", ctop, p.what),
			limitName: "step cap of the level",
			prep: func(int) (job, error) {
				choice, err := crosstiles.TimesTurn("de", ctop, p.turns, p.blanks, 1)
				if err != nil {
					return nil, err
				}
				return func(context.Context) (string, error) { return choice(), nil }, nil
			},
		})
	}
	return out
}

// plakotoPos plays turns random whole turns (dice and plays drawn from seed) from the start; the side to move
// after them is the mover of the position.
func plakotoPos(turns int, seed uint64) (plakoto.Pos, error) {
	p := plakoto.Start()
	r := kit.Rand(seed, 2)
	for i := 0; i < turns; i++ {
		if p.Over() {
			return p, errors.New("the game ended before the position")
		}
		plays := p.Plays(plakoto.Turn(int8(1+r.IntN(6)), int8(1+r.IntN(6))))
		p = plays[r.IntN(len(plays))].After.Flip()
	}
	if p.Over() {
		return p, errors.New("the game is over")
	}
	return p, nil
}

// filled makes a number puzzle; with half it sets every second empty cell to its answer, as a player would.
func filled(def kit.Def, opts string, seed uint64, half bool) (kit.Game, error) {
	g, err := def.New(json.RawMessage(opts), kit.Rand(seed, 1))
	if err != nil {
		return nil, err
	}
	a, ok := g.(interface{ Answer() []int8 })
	if !ok {
		return nil, errors.New("the game shows no answer")
	}
	data, err := g.Save()
	if err != nil {
		return nil, err
	}
	var s struct {
		Givens []int8 `json:"givens"`
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	sol, k := a.Answer(), 0
	for i, v := range s.Givens {
		if v != 0 {
			continue
		}
		if k++; half && k%2 == 0 {
			if err := g.Act(json.RawMessage(fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, i, sol[i]))); err != nil {
				return nil, err
			}
		}
	}
	return g, nil
}
