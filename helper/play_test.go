//go:build !race

// Property tests over every game of the build (registry): random play to the end from many seeds.
// At every step: save then load gives the same view and the same save; an action that fails changes nothing;
// hostile actions fail and change nothing; the tablet player returns a move within its time limit.
// The race run of build.sh skips this file: it plays thousands of moves and the race detector makes it slow.
// ./build.sh test plays one seed per option of every game, people only (about 30 s), and the fixed cases.
// The long run also plays the tablet at its lowest and highest level and three seeds (about 5 min):
// tools/go.sh env GAMES_PLAY=long go test -count=1 -timeout 30m -run TestPlay ./helper/ (from games-paper/).
// GAMES_PLAY_SEEDS=n plays n seeds per option, also against the tablet; GAMES_PLAY_LEVELS=all plays the tablet at every level.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

// hostile are actions that no game may take. Each must fail and change nothing.
func hostile(keys []string) []string {
	out := []string{`null`, `1`, `"undo"`, `[]`, `{}`, `{"nosuch":1}`, `{"undo":true,"nosuch":1}`, `{"undo":true} {}`,
		`{"undo":`, ``, `{"undo":1e999}`, strings.Repeat(`[`, 5000) + strings.Repeat(`]`, 5000)}
	bad := []string{`"zz"`, `9999999999`, `-9999999999`, `1e30`, `2.5`, `{"q":1}`, `[[[]]]`, `[9999999,-9999999]`,
		`"` + strings.Repeat("x", 100000) + `"`}
	for _, k := range keys {
		for _, b := range bad {
			out = append(out, `{"`+k+`":`+b+`}`)
		}
	}
	return out
}

type snap struct{ save, view string }

func snapshot(t *testing.T, g kit.Game, norm func(view)) snap {
	t.Helper()
	b, err := g.Save()
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if norm != nil {
		var m view
		if json.Unmarshal(b, &m) == nil {
			norm(m)
			b = []byte(js(m))
		}
	}
	return snap{string(b), viewJSON(g, norm)}
}

func viewJSON(g kit.Game, norm func(view)) string {
	var v view
	if err := json.Unmarshal([]byte(js(g.View())), &v); err != nil {
		panic(err)
	}
	if norm != nil {
		norm(v)
	}
	return js(v)
}

func getView(g kit.Game) view {
	var v view
	json.Unmarshal([]byte(js(g.View())), &v)
	return v
}

type playResult struct {
	steps, acts, fails, thinks int
	ended                      bool
	slowest                    time.Duration
	// undone: the game took Undo at its end and ended again; other: that second end has another save (the
	// Records count it once all the same, pack T7).
	undone, other bool
}

// play runs one game from opts at random to its end. Every 7th step it also sends the hostile actions.
func play(t *testing.T, def kit.Def, dr driver, opts string, seed uint64, ends bool) playResult {
	t.Helper()
	r := rand.New(rand.NewPCG(seed, 99))
	g, err := def.New(json.RawMessage(opts), kit.Rand(seed, 7))
	if err != nil {
		t.Fatalf("new %s: %v", opts, err)
	}
	limit := dr.think
	if limit == 0 {
		limit = 4 * time.Second
	}
	host := hostile(dr.keys)
	var res playResult
	trace := []string{}
	last := "" // the last action a person took
	fail := func(format string, args ...any) {
		t.Helper()
		if len(trace) > 12 {
			trace = trace[len(trace)-12:]
		}
		t.Fatalf("%s %s seed %d step %d: %s\nlast actions: %s\nview: %s", def.ID, opts, seed, res.steps, fmt.Sprintf(format, args...),
			strings.Join(trace, " "), viewJSON(g, nil))
	}
	for ; res.steps < dr.max; res.steps++ {
		// Save, then load: the same view and the same save.
		before := snapshot(t, g, dr.norm)
		g2, err := def.Load([]byte(before.save))
		if err != nil {
			fail("load of its own save: %v\nsave: %.300s", err, before.save)
		}
		dropT := func(v view) {
			if dr.norm != nil {
				dr.norm(v)
			}
			for _, k := range dr.transient {
				delete(v, k)
			}
		}
		if got, want := snapshot(t, g2, dropT), snapshot(t, g, dropT); got != want {
			if got.view != want.view {
				fail("view after save and load differs:\nbefore %s\nafter  %s", want.view, got.view)
			}
			fail("save after load differs:\nbefore %.400s\nafter  %.400s", want.save, got.save)
		}
		if res.steps%7 == 3 {
			for _, h := range host {
				if err := g.Act(json.RawMessage(h)); err == nil {
					fail("hostile action %.80s was taken", h)
				}
				if got := snapshot(t, g, dr.norm); got != before {
					fail("hostile action %.80s changed the game:\nbefore %s\nafter  %s", h, before.view, got.view)
				}
			}
		}
		if th, ok := g.(kit.Thinker); ok && !(dr.race && r.IntN(4) != 0) {
			if job := th.Think(); job != nil {
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				t0 := time.Now()
				apply := job(ctx)
				d := time.Since(t0)
				cancel()
				if d > res.slowest {
					res.slowest = d
				}
				// A guard against a think that does not stop, no more: a think capped in nodes takes longer the
				// busier the machine is, and how close a think stops to its time limit is for each game's own
				// tests. A think past its limit and 20 s fails; the context's 30 s are still further.
				if d > limit+20*time.Second {
					fail("the tablet thought %v (limit %v and a guard of 20 s)", d, limit)
				}
				if apply == nil {
					fail("the tablet's job returned nothing: the helper would start it again at once")
				}
				apply()
				res.thinks++
				trace = append(trace, "think")
				if snapshot(t, g, dr.norm) == before {
					fail("the tablet's move changed nothing")
				}
				continue
			}
		}
		v := getView(g)
		if dr.over(v) {
			res.ended = true
			break
		}
		cands := dr.cands(v, r, res.steps)
		sort.Strings(cands)
		r.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
		acted := false
		for _, c := range cands {
			if err := g.Act(json.RawMessage(c)); err != nil {
				res.fails++
				if err.Error() == "" {
					fail("action %s: empty error", c)
				}
				if got := snapshot(t, g, dr.norm); got != before {
					fail("action %s failed (%v) but changed the game:\nbefore %s\nafter  %s", c, err, before.view, got.view)
				}
				continue
			}
			trace = append(trace, c)
			last = c
			res.acts++
			acted = true
			break
		}
		if !acted {
			if dr.alone != nil && dr.alone(v) {
				break // it waits for a second tablet: seated_test.go plays both seats
			}
			// Also for a game that may never end: a game that offers no action while it is not over is stuck.
			fail("not over, but no action is taken and the tablet does not move; tried %v", cands)
		}
	}
	if !res.ended && !dr.noEnd {
		fail("no end after %d steps", res.steps)
	}
	if res.ended {
		// At the end: no move is taken, nothing changes.
		end := snapshot(t, g, dr.norm)
		if th, ok := g.(kit.Thinker); ok && th.Think() != nil {
			fail("the tablet thinks after the end")
		}
		// Every candidate of 20 draws and each of the driver's keys as a plain true: one draw alone meets a rare
		// action (Clear all in Bridges) only by chance (review AZ).
		var tries []string
		seen := map[string]bool{}
		try := func(c string) {
			if !seen[c] {
				seen[c] = true
				tries = append(tries, c)
			}
		}
		for range 20 {
			for _, c := range dr.cands(getView(g), r, res.steps) {
				try(c)
			}
		}
		for _, k := range dr.keys {
			try(`{"` + k + `":true}`)
		}
		for _, c := range tries {
			// Undo, a new round, the chess clock's flag and the sudoku check (both only read) may still be taken.
			if strings.Contains(c, "undo") || strings.Contains(c, "again") || strings.Contains(c, "resume") || strings.Contains(c, "flag") ||
				c == `{"check":true}` || (dr.nextMatch && c == `{"next":true}`) {
				continue
			}
			if err := g.Act(json.RawMessage(c)); err == nil {
				fail("after the end, action %s was taken", c)
			}
			if snapshot(t, g, dr.norm) != end {
				fail("after the end, action %s changed the game", c)
			}
		}
		if ends {
			res.undone, res.other = endThroughHelper(t, def, dr, g, last, fail)
			if !res.undone && !long() { // the default run's endGames
				fail("the end did not go through the helper: no Undo at the end, or no end again")
			}
		}
	}
	return res
}

// endThroughHelper: an end counts once (pack T7; fix round 1, review BD finding 2), through the helper as on
// the tablet. The game at its end is the save of a helper; the end card reports it; the app closes and opens
// and the card shows again; Undo; the app closes and opens; the action that ended it, then on with the driver
// until the game is over again; the card reports that end. The Records then hold the first end alone: the
// same record (counts, best, last end) and the same sheet as after the first card. It tells whether the game
// took the Undo and ended again, and whether that end has another save than the first.
func endThroughHelper(t *testing.T, def kit.Def, dr driver, g kit.Game, last string, fail func(string, ...any)) (bool, bool) {
	t.Helper()
	endSave, err := g.Save()
	if err != nil {
		fail("save at the end: %v", err)
	}
	if g2, err := def.Load(endSave); err != nil || g2.Act(json.RawMessage(`{"undo":true}`)) != nil {
		return false, false // no Undo at the end: an end of this game cannot come twice
	}
	dir := t.TempDir()
	if err := newStore(dir).save(def.ID, endSave); err != nil {
		fail("store: %v", err)
	}
	endMsg := `{"game":"` + def.ID + `","result":"win"}`
	open := func() *server {
		s := newServer([]kit.Def{def}, dir, (&typedSink{}).out)
		s.now = func() time.Time { return evening8 }
		s.handle(inReady, `{}`)
		s.handle(inOpen, `{"game":"`+def.ID+`"}`)
		s.wg.Wait()
		return s
	}
	held := func(s *server) string { // the game's record and the sheet, as the files keep them
		rs := s.records()
		b, _ := json.Marshal(rs.rec.Games[def.ID])
		c, _ := json.Marshal(rs.eve.Evenings)
		return string(b) + " sheet " + string(c)
	}
	s := open()
	s.handle(inEnd, endMsg)
	first := held(s)
	if g := s.records().rec.Games[def.ID]; g == nil || g.Last == "" {
		fail("the end card counted nothing: %s", first)
	}
	s.stop()
	s = open()
	s.handle(inEnd, endMsg) // the card again on the reopen
	if got := held(s); got != first {
		fail("the end card on a reopen counted again: %s, first %s", got, first)
	}
	seq := s.games[def.ID].seq
	s.handle(inAct, `{"game":"`+def.ID+`","act":{"undo":true}}`)
	s.wg.Wait()
	if s.games[def.ID].seq == seq {
		fail("the helper refused Undo at the end, the game took it")
	}
	if g := s.records().rec.Games[def.ID]; g == nil || !g.Undone {
		fail("Undo from the counted end left no mark")
	}
	s.stop()
	s = open()
	defer s.stop()
	r := rand.New(rand.NewPCG(5, 5))
	next := []string{last}
	for step := 0; ; step++ {
		e := s.games[def.ID]
		v := getView(e.g)
		if dr.over(v) {
			break
		}
		if step >= dr.max {
			return false, false // the driver found no end again: nothing to count
		}
		cands := dr.cands(v, r, step)
		sort.Strings(cands)
		r.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
		for _, c := range append(next, cands...) {
			seq := e.seq
			if s.handle(inAct, `{"game":"`+def.ID+`","act":`+c+`}`); e.seq != seq {
				break
			}
		}
		next = nil
		s.wg.Wait() // the tablet's move, when it has one
	}
	s.handle(inEnd, endMsg)
	if got := held(s); got != first {
		fail("after Undo and the same action, the end counts again: %s, first %s", got, first)
	}
	again, err := s.games[def.ID].g.Save()
	if err != nil {
		fail("save at the second end: %v", err)
	}
	return true, !bytes.Equal(again, endSave)
}

// endGames: the games whose end goes through the helper in every ./build.sh test (first option, first seed):
// three puzzles, a memory game of up to four, chess and a dice race for two people. Each must take Undo at its
// end and end again, or the test fails: the check never goes quiet. The long run (tools/play-long.sh) takes
// every game that has Undo at its end, every option and the first seed, the tablet's levels too.
var endGames = map[string]bool{"bridges": true, "mines": true, "pegs": true, "pairs": true, "chess": true, "plakoto": true}

// throughHelper: whether this play's end goes through the helper.
func throughHelper(id string, option, seed int) bool {
	if long() {
		return seed == 0
	}
	return endGames[id] && option == 0 && seed == 0
}

// undoNote: what the end's Undo check found, for the log.
func undoNote(res playResult) string {
	switch {
	case res.other:
		return "; undo at the end, ended again with another save, counted once"
	case res.undone:
		return "; undo at the end, ended again with the same save, counted once"
	}
	return ""
}

func seedsFromEnv() int {
	if n, err := strconv.Atoi(os.Getenv("GAMES_PLAY_SEEDS")); err == nil && n > 0 {
		return n
	}
	if long() {
		return 3
	}
	return 1
}

// tabletSeeds: the tablet plays one seed per option (i+11), or GAMES_PLAY_SEEDS of them (i+11, i+111, ...).
func tabletSeeds() int {
	if n, err := strconv.Atoi(os.Getenv("GAMES_PLAY_SEEDS")); err == nil && n > 0 {
		return n
	}
	return 1
}

func long() bool { return os.Getenv("GAMES_PLAY") == "long" }

// driven returns the games of the build that have a driver.
func driven() []kit.Def {
	drs := drivers()
	var out []kit.Def
	for _, def := range registry() {
		if _, ok := drs[def.ID]; ok {
			out = append(out, def)
		}
	}
	return out
}

// TestPlayEveryGame: people only, every option, several seeds.
func TestPlayEveryGame(t *testing.T) {
	noPause()
	drs := playDrivers()
	for _, def := range registry() {
		dr, ok := drs[def.ID]
		if !ok {
			t.Errorf("%s: no driver in play_test.go", def.ID)
			continue
		}
		t.Run(def.ID, func(t *testing.T) {
			t.Parallel()
			// Each option and seed is its own subtest: a fault in one does not hide the others.
			for oi, o := range dr.opts {
				for s := 0; s < seedsFromEnv(); s++ {
					t.Run(fmt.Sprintf("%d/%d", oi, s+1), func(t *testing.T) {
						res := play(t, def, dr, o, uint64(s+1), throughHelper(def.ID, oi, s))
						t.Logf("%s seed %d: %d steps, %d refused actions%s", o, s+1, res.steps, res.fails, undoNote(res))
					})
				}
			}
		})
	}
}

// TestPlayAgainstTablet: the tablet at its lowest and highest level (GAMES_PLAY_LEVELS=all: every level).
func TestPlayAgainstTablet(t *testing.T) {
	if !long() {
		t.Skip("plays the tablet at full time: GAMES_PLAY=long")
	}
	noPause()
	drs := playDrivers()
	for _, def := range registry() {
		dr := drs[def.ID]
		for i, o := range dr.tablet {
			t.Run(fmt.Sprintf("%s/%d", def.ID, i), func(t *testing.T) {
				if !dr.serial {
					t.Parallel()
				}
				for k := range tabletSeeds() {
					seed := uint64(i + 11 + 100*k)
					t.Run(fmt.Sprint(seed), func(t *testing.T) {
						res := play(t, def, dr, o, seed, throughHelper(def.ID, i, k))
						t.Logf("%s seed %d: %d steps, %d tablet moves, slowest %v%s", o, seed, res.steps, res.thinks, res.slowest.Round(time.Millisecond), undoNote(res))
					})
				}
			})
		}
	}
}

// fixedCases: games, options and seeds where random play once found a fault. They run in every ./build.sh test.
var fixedCases = []struct {
	game, opts string
	seed       uint64
}{
	// A mark on the sheet was taken after the end (pack T6).
	{"mystery", `{"mode":"tablet","level":2,"places":3,"fill":false}`, 2},
	{"mystery", `{"mode":"tablet","level":1}`, 11},
	// The driver offered no line the game takes at the start of round 2 (pack T6).
	{"categories", `{"mode":"tablet","level":3,"rounds":5}`, 2},
	// A game of 329 moves wrote a save its own load refused (pack T6).
	{"goban", `{"size":9}`, 18},
	// A card left a foundation after the win (pack T6).
	{"patience", `{"draw":1}`, 14},
	{"patience", `{"draw":3}`, 9},
	// The driver offered only asks with a lantern to a player who had none (pack T6).
	{"mystery", `{"mode":"tablet","level":1}`, 10},
	// The driver offered no cell left to shoot at (pack T6).
	{"seabattle", `{"mode":"tablet","level":1}`, 1211},
	// The driver knew no word that fits and offered nothing, not even "I have none" (pack T6).
	{"wordchain", `{"mode":"tablet","lang":"en","level":3}`, 114},
	// Clear all was taken after the solve (pack T6).
	{"bridges", `{"size":"small"}`, 17},
}

// TestPlayFixedCases plays each fixed case to its end, with the tablet at full time.
func TestPlayFixedCases(t *testing.T) {
	noPause()
	drs := playDrivers()
	defs := map[string]kit.Def{}
	for _, def := range registry() {
		defs[def.ID] = def
	}
	for _, c := range fixedCases {
		def, ok := defs[c.game]
		dr, ok2 := drs[c.game]
		if !ok || !ok2 {
			t.Errorf("%s: no such game or no driver", c.game)
			continue
		}
		t.Run(fmt.Sprintf("%s/%d", c.game, c.seed), func(t *testing.T) {
			t.Parallel()
			res := play(t, def, dr, c.opts, c.seed, false)
			t.Logf("%s seed %d: %d steps, %d tablet moves", c.opts, c.seed, res.steps, res.thinks)
		})
	}
}

// A view and a save are plain JSON objects: the screen reads them.
func TestViewsAreObjects(t *testing.T) {
	for _, def := range registry() {
		g, err := def.New(json.RawMessage(`{}`), kit.Rand(1, 2))
		if err != nil {
			t.Fatalf("%s: %v", def.ID, err)
		}
		b := []byte(js(g.View()))
		if !bytes.HasPrefix(b, []byte("{")) {
			t.Errorf("%s: view is not an object: %.40s", def.ID, b)
		}
	}
}
