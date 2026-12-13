//go:build !race

// TestPlaySeated plays games for two tablets (kit.Seated) at random with both seats, without a room: each seat
// acts on its own view. At every step: a refused action changes neither the save nor either seat's view, save
// then load gives the same views, each view passes the game's CheckView, and no view shows what the other seat
// hides. Each game reads from a seat's own view whether that seat waits (waits): an action it takes then fails
// the test, and now and then a waiting seat tries the other seat's candidates, which must all be refused. At the
// end both seats try the last actions again, the candidates of their views, Next and Again: each is refused but
// the game's one key for a new match (restart), and that key from both seats begins one. The pen games, and
// since pack T7 Go with the count both agree on, dominoes, liar's dice and Mystery cards (the tablet places of
// Mystery play by the game's own thinking).
package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"gamespaper/kit"
)

type seatedCase struct {
	opts  []string
	cands func(v view, r *rand.Rand, step int) []string
	// secret checks one seat's view: it returns what the view shows that it must not, or "".
	secret func(v view) string
	keys   []string          // the action fields for hostile values; nil: the pen games' fields
	over   func(v view) bool // the end in seat 0's view; nil: phase "end"
	// restart: the one action a seat may still take after the end; from both seats it begins a new match.
	restart string
	// waits: this seat's own view says that the action is not its move now; nil: both seats move at any time.
	waits func(v view, act string) bool
	// series: the restart begins the next race of one series, whose round counts on (Sudoku race).
	series bool
	steps  int // the bound of steps before "no end"; 0: 4000
}

// has: the action has this key.
func has(a, key string) bool {
	var m map[string]json.RawMessage
	json.Unmarshal([]byte(a), &m)
	_, ok := m[key]
	return ok
}

func seatedCases() map[string]seatedCase {
	d, sc := drivers(), seatCands()
	phaseOver := func(v view) bool { return v["phase"] == "over" }
	never := func(v view) string { return "" } // the secrecy test reads these games' hidden parts
	again, next := `{"again":true}`, `{"next":true}`
	// The seat waits for the other: not its turn in its view, except the key that is never a move of the turn.
	notMine := func(field, but string) func(v view, a string) bool {
		return func(v view, a string) bool { return v[field] != true && !has(a, but) }
	}
	cs := map[string]seatedCase{
		// Go on two tablets: passes come more often than one point in eighty, so the count comes; at the count
		// a seat marks, offers the count with Done, or goes back to play.
		"goban": {opts: []string{`{"mode":"linked","size":9}`}, keys: d["goban"].keys, over: phaseOver, restart: again,
			steps: 6000, secret: never,
			waits: func(v view, a string) bool { return obj(v["duo"])["mine"] != true && !has(a, "again") },
			cands: func(v view, r *rand.Rand, step int) []string {
				out := d["goban"].cands(v, r, step)
				if v["phase"] == "play" && r.IntN(12) == 0 {
					out = []string{`{"pass":true}`, `{"mark":0}`, `{"done":true}`}
				}
				return append(out, `{"again":true}`)
			}},
		"dominoes": {opts: []string{`{"mode":"linked","level":1,"target":50}`}, keys: []string{"play", "draw", "pass", "next"},
			over: phaseOver, restart: next, secret: never, waits: notMine("myTurn", "next"),
			cands: func(v view, r *rand.Rand, step int) []string {
				return append(sc["dominoes"](v, r, step), `{"play":{"t":28,"end":0}}`, fmt.Sprintf(`{"play":{"t":%d,"end":%d}}`, r.IntN(28), r.IntN(2)))
			}},
		"liarsdice": {opts: []string{`{"mode":"linked","level":1}`}, keys: []string{"bid", "call", "next"},
			over: phaseOver, restart: next, secret: never, waits: notMine("myTurn", "next"),
			cands: func(v view, r *rand.Rand, step int) []string {
				return append(sc["liarsdice"](v, r, step), `{"bid":{"q":0,"f":3}}`, fmt.Sprintf(`{"bid":{"q":%d,"f":%d}}`, 1+r.IntN(4), 1+r.IntN(6)))
			}},
		"mystery": {opts: []string{`{"mode":"linked","level":1,"places":4}`, `{"mode":"linked","level":3,"places":3,"fill":false}`},
			keys: d["mystery"].keys, over: phaseOver, restart: again, secret: never, cands: mysteryCands,
			// The moves of the turn: ask, show a card, answer. The own sheet (mark, fill, its lines) is free.
			waits: func(v view, a string) bool {
				return v["myTurn"] != true && (has(a, "ask") || has(a, "show") || has(a, "answer"))
			}},
	}
	// The other linked games whose seat candidates the drivers have (seatCands): Again begins the next match;
	// Next of Codebreaker and Letters two begins only the next round, so after the end it is refused.
	overField := func(v view) bool { return v["over"] == true }
	hallsOver := func(v view) bool { return v["won"] == true || v["lost"] == true }
	inPhase := func(ps ...string) func(v view, a string) bool {
		return func(v view, a string) bool { return slices.Contains(ps, fmt.Sprint(v["phase"])) }
	}
	for id, o := range map[string]struct {
		opts  string
		over  func(view) bool
		waits func(view, string) bool
	}{
		"codebreaker": {`{"mode":"linked","level":1}`, phaseOver, inPhase("wait", "watch")},
		"letterstwo":  {`{"mode":"linked","lang":"en","level":1,"rounds":2}`, phaseOver, inPhase("wait", "watch")},
		"dicesheets":  {`{"mode":"linked"}`, overField, func(v view, a string) bool { return v["in"] == true }},
		"racetrack": {`{"mode":"linked","track":"t1"}`, overField, func(v view, a string) bool {
			return v["in"] == true || num(obj(v["mine"])["wait"]) > 0
		}},
		"wordsteps": {`{"mode":"linked","lang":"en","len":4}`, overField, func(v view, a string) bool {
			return v["ended"] == true && v["over"] != true
		}},
		"hallstogether": {`{"mode":"linked","diff":0}`, hallsOver, func(v view, a string) bool {
			return v["myTurn"] != true && !hallsOver(v)
		}},
	} {
		cs[id] = seatedCase{opts: []string{o.opts}, keys: d[id].keys, over: o.over, restart: again, secret: never,
			cands: sc[id], waits: o.waits}
	}
	// The race ends when a grid is right: the play test's candidates know the solution. Both seats race at once;
	// Next from both begins the next race.
	race := playDrivers()["sudokurace"]
	cs["sudokurace"] = seatedCase{opts: []string{`{"mode":"linked","level":"easy"}`}, keys: race.keys, over: phaseOver,
		restart: next, secret: never, cands: race.cands, series: true}
	// A hall of two heroes takes some 2000 steps of a big save: 45 s for three seeds, so the long run alone
	// (tools/play-long.sh) plays it.
	if !long() {
		delete(cs, "hallstogether")
	}
	for id, c := range map[string]seatedCase{
		"drawguess": {
			opts: []string{`{"mode":"linked","rounds":2}`, `{"mode":"linked","rounds":4,"own":true}`},
			cands: func(v view, r *rand.Rand, step int) []string {
				d := v["draw"] == true
				return drawguessCands(v, r, step, d, !d)
			},
			// The guesser waits while the drawer chooses the word.
			waits: func(v view, a string) bool { return v["draw"] != true && v["phase"] == "pick" },
			secret: func(v view) string {
				if v["draw"] == true {
					return ""
				}
				switch v["phase"] {
				case "pick", "draw":
					if v["word"] != "" || len(arr(v, "offer")) > 0 {
						return "the guesser sees the word or the offer"
					}
				}
				return ""
			},
		},
		"folded": {
			opts:  []string{`{"mode":"linked"}`},
			cands: foldedCands,
			// A folded part waits for the other; Back unfolds it.
			waits: func(v view, a string) bool { return v["done"] == true && !has(a, "back") },
			secret: func(v view) string {
				if num(v["part"]) >= 3 {
					return ""
				}
				if len(arr(v, "figures")) > 0 {
					return "a figure shows before both are done"
				}
				for _, s := range list(obj(v["strip"])["strokes"]) {
					for i, n := range list(obj(s)["p"]) {
						if i%2 == 1 && num(n) >= 60 {
							return "the strip holds a point below its 60 rows"
						}
					}
				}
				return ""
			},
		},
		"categories": {
			opts:  []string{`{"mode":"linked","rounds":1}`, `{"mode":"linked","rounds":3,"level":3}`},
			cands: categoriesCands,
			// Marks that are in wait for the other's: no mark changes (a second Done changes nothing).
			waits: func(v view, a string) bool { return v["phase"] == "mark" && v["done"] == true && has(a, "mark") },
			secret: func(v view) string {
				if v["phase"] != "write" {
					return ""
				}
				for _, b := range arr(v, "theirs") {
					if len(arr(b.(map[string]any), "strokes")) > 0 {
						return "a seat sees the other's strokes while both write"
					}
				}
				return ""
			},
		},
	} {
		c.restart = again // a pen game ends for good; Again begins the next
		cs[id] = c
	}
	return cs
}

type seatedSnap struct{ save, v0, v1 string }

func seatedSnapshot(t *testing.T, g kit.Seated) seatedSnap {
	t.Helper()
	b, err := g.Save()
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	return seatedSnap{string(b), js(g.ViewFor(0)), js(g.ViewFor(1))}
}

func seatView(g kit.Seated, seat int) view {
	var v view
	json.Unmarshal([]byte(js(g.ViewFor(seat))), &v)
	return v
}

func TestPlaySeated(t *testing.T) {
	noPause()
	cases := seatedCases()
	for _, def := range registry() {
		c, ok := cases[def.ID]
		if !ok {
			continue
		}
		t.Run(def.ID, func(t *testing.T) {
			t.Parallel()
			for _, o := range c.opts {
				for seed := uint64(1); seed <= uint64(seedsFromEnv()*3); seed++ {
					steps, refused := playSeated(t, def, c, o, seed)
					t.Logf("%s seed %d: %d steps, %d refused actions", o, seed, steps, refused)
				}
			}
		})
	}
}

func playSeated(t *testing.T, def kit.Def, c seatedCase, opts string, seed uint64) (int, int) {
	gg, err := def.New(json.RawMessage(opts), kit.Rand(seed, 9))
	if err != nil {
		t.Fatalf("new %s: %v", opts, err)
	}
	g, ok := gg.(kit.Seated)
	if !ok || g.Seats() != 2 {
		t.Fatalf("%s: not a game for two seats", opts)
	}
	r := rand.New(rand.NewPCG(seed, 21))
	refused := 0
	fail := func(step int, format string, args ...any) {
		t.Helper()
		t.Fatalf("%s seed %d step %d: %s\nview 0: %.600s\nview 1: %.600s", opts, seed, step, fmt.Sprintf(format, args...),
			js(g.ViewFor(0)), js(g.ViewFor(1)))
	}
	steps := c.steps
	if steps == 0 {
		steps = 4000
	}
	keys := c.keys
	if keys == nil {
		keys = []string{"pick", "stroke", "box", "mark", "right", "stop"}
	}
	over := c.over
	if over == nil {
		over = func(v view) bool { return v["phase"] == "end" }
	}
	var last []string // the last actions taken, tried again at the end
	for step := 0; step < steps; step++ {
		before := seatedSnapshot(t, g)
		for seat := range 2 {
			raw := js(g.ViewFor(seat))
			if err := def.CheckView(json.RawMessage(raw)); err != nil {
				fail(step, "view of seat %d fails CheckView: %v", seat, err)
			}
			if s := c.secret(seatView(g, seat)); s != "" {
				fail(step, "seat %d: %s", seat, s)
			}
		}
		g2, err := def.Load([]byte(before.save))
		if err != nil {
			fail(step, "load of its own save: %v", err)
		}
		if got := seatedSnapshot(t, g2.(kit.Seated)); got != before {
			fail(step, "views after save and load differ:\n%.600s\n%.600s", got.v0+got.v1, before.v0+before.v1)
		}
		if step%7 == 3 {
			// Not guess: any word of letters is a fair guess.
			for _, h := range hostile(keys) {
				for _, seat := range []int{-1, 0, 1, 2} {
					if g.ActFor(seat, json.RawMessage(h)) == nil {
						fail(step, "hostile action %.80s of seat %d was taken", h, seat)
					}
					if seatedSnapshot(t, g) != before {
						fail(step, "hostile action %.80s changed the game", h)
					}
				}
			}
		}
		if c.waits != nil && step%3 == 1 {
			// A seat that waits tries the moves of the other seat: each is refused and changes nothing.
			for seat := range 2 {
				v := seatView(g, seat)
				for _, a := range c.cands(seatView(g, 1-seat), r, step) {
					if a == c.restart || !c.waits(v, a) {
						continue
					}
					if g.ActFor(seat, json.RawMessage(a)) == nil {
						fail(step, "seat %d took %.200s, a move of the other seat, while its view says it waits", seat, a)
					}
					if seatedSnapshot(t, g) != before {
						fail(step, "seat %d: %.200s of the other seat was refused but changed the game", seat, a)
					}
				}
			}
		}
		if over(seatView(g, 0)) {
			// Nothing after the end but a new match: both seats try the last actions, their candidates, Next and
			// Again; each is refused but the restart key, and that key from both seats begins a new match.
			for seat := range 2 {
				tries := append(append([]string{}, last...), c.cands(seatView(g, seat), r, step)...)
				for _, a := range append(tries, `{"next":true}`, `{"again":true}`) {
					if a == c.restart {
						continue
					}
					if g.ActFor(seat, json.RawMessage(a)) == nil {
						fail(step, "seat %d: %.200s was taken after the end", seat, a)
					}
					refused++
					if seatedSnapshot(t, g) != before {
						fail(step, "seat %d: %.200s after the end changed the game", seat, a)
					}
				}
			}
			for seat := range 2 {
				if !over(seatView(g, 0)) {
					break // Draw and guess begins the new match on one Again
				}
				if err := g.ActFor(seat, json.RawMessage(c.restart)); err != nil {
					fail(step, "seat %d: %s after the end was refused: %v", seat, c.restart, err)
				}
			}
			if over(seatView(g, 0)) {
				fail(step, "%s from both seats began no new match", c.restart)
			}
			// A new match begins at the first round, as a new game does (where the view counts rounds).
			if fresh, err := def.New(json.RawMessage(opts), kit.Rand(seed, 9)); err == nil && !c.series {
				for seat := range 2 {
					want, ok := seatView(fresh.(kit.Seated), seat)["round"]
					if got := seatView(g, seat)["round"]; ok && got != want {
						fail(step, "after %s seat %d sees round %v, a new game round %v", c.restart, seat, got, want)
					}
				}
			}
			for seat := range 2 {
				if err := def.CheckView(json.RawMessage(js(g.ViewFor(seat)))); err != nil {
					fail(step, "the new match: view of seat %d fails CheckView: %v", seat, err)
				}
			}
			return step, refused
		}
		if th, ok := gg.(kit.Thinker); ok {
			if job := th.Think(); job != nil {
				if apply := job(t.Context()); apply != nil {
					apply()
				}
				continue
			}
		}
		seat := r.IntN(2)
		own := seatView(g, seat)
		cands := c.cands(own, r, step)
		r.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
		for _, a := range cands {
			if err := g.ActFor(seat, json.RawMessage(a)); err != nil {
				refused++
				if seatedSnapshot(t, g) != before {
					fail(step, "seat %d: action %.200s failed (%v) but changed the game", seat, a, err)
				}
				continue
			}
			if c.waits != nil && c.waits(own, a) {
				fail(step, "seat %d took %.200s while its own view says it waits", seat, a)
			}
			if last = append(last, a); len(last) > 12 {
				last = last[1:]
			}
			break
		}
	}
	t.Fatalf("%s seed %d: no end after %d steps: %.600s", opts, seed, steps, js(g.ViewFor(0)))
	return 0, 0
}
