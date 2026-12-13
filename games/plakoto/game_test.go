package plakoto

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"gamespaper/games/backgammon"
	"gamespaper/kit"
	"gamespaper/kit/table"
)

func init() { table.Pause = 0 }

func newG(t testing.TB, opts string) *game {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*game)
}

func must(t testing.TB, g *game, a string) {
	t.Helper()
	if err := g.Act(json.RawMessage(a)); err != nil {
		t.Fatalf("%s: %v", a, err)
	}
}

// think runs the tablet's turn as the helper does: the job outside, the result applied.
func think(t testing.TB, g *game) {
	t.Helper()
	job := g.Think()
	if job == nil {
		t.Fatal("the tablet does not move")
	}
	apply := job(context.Background())
	if apply == nil {
		t.Fatal("the tablet found no move")
	}
	apply()
}

func vw(g *game) view { return g.View().(view) }

// person plays one random action a person may take now: the roll, or one of the offered steps.
func person(t testing.TB, g *game, rnd *rand.Rand) {
	t.Helper()
	v := vw(g)
	switch {
	case v.Roll:
		must(t, g, `{"roll":true}`)
	case len(v.Moves) > 0:
		m := v.Moves[rnd.IntN(len(v.Moves))]
		b, _ := json.Marshal(map[string]any{"move": m})
		must(t, g, string(b))
	default:
		t.Fatalf("a person's turn with nothing to do: %+v", v)
	}
}

func TestNewOptions(t *testing.T) {
	g := newG(t, `{}`)
	if g.Mode != "tablet" || g.Human != "w" || g.Level != 2 {
		t.Fatalf("defaults: %+v", g.saved)
	}
	if v := vw(g); !v.Roll || v.Turn != 0 || v.Prompt != "White: tap Roll." || len(v.Points) != 24 ||
		v.Points[23] != (pointView{15, 0, -1}) || v.Points[0] != (pointView{15, 1, -1}) {
		t.Fatalf("start view: %+v", v)
	}
	for _, bad := range []string{`{"mode":"x"}`, `{"mode":"linked"}`, `{"level":0}`, `{"level":4}`, `{"side":"red"}`,
		`{"cube":true}`, `{"mode":"tablet","level":"2"}`, `[]`} {
		if _, err := newGame(json.RawMessage(bad), kit.Rand(1, 1)); err == nil {
			t.Errorf("%s accepted", bad)
		}
	}
	for i := range 20 {
		g, _ := newGame(json.RawMessage(`{"side":"random"}`), kit.Rand(uint64(i), 9))
		if h := g.(*game).Human; h != "w" && h != "b" {
			t.Fatalf("random side %q", h)
		}
	}
	for l := 1; l <= levels; l++ {
		g := newG(t, `{"mode":"tablet","side":"b","level":`+string(rune('0'+l))+`}`)
		if g.Level != l || g.Think() == nil {
			t.Fatalf("level %d: the tablet as white does not begin", l)
		}
	}
}

// A whole game against the tablet at each level, the person playing random offered steps: the tablet answers
// each turn, the person never sees the tablet's turn half played, and the end card says who won and why.
func TestAgainstTablet(t *testing.T) {
	for l := 1; l <= levels; l++ {
		for _, side := range []string{"w", "b"} {
			g := newG(t, `{"mode":"tablet","side":"`+side+`","level":`+string(rune('0'+l))+`}`)
			rnd := kit.Rand(uint64(l), 7)
			for n := 0; !g.over(); n++ {
				if n > 3000 {
					t.Fatal("no end")
				}
				if g.person(g.turn) {
					if g.Think() != nil {
						t.Fatal("the tablet thinks on the person's turn")
					}
					person(t, g, rnd)
					continue
				}
				if v := vw(g); v.Roll || len(v.Moves) > 0 {
					t.Fatalf("the person is offered a step on the tablet's turn: %+v", v)
				}
				turn := g.turn
				think(t, g)
				if len(g.dice) > 0 && g.turn == turn && !g.over() && len(g.left) > 0 && len(g.Log) > 0 &&
					g.Log[len(g.Log)-1][0] == logStep {
					t.Fatal("the tablet stopped in the middle of its roll")
				}
			}
			v := vw(g)
			if !v.Over || v.Prompt == "" || v.Roll || len(v.Moves) > 0 || g.Think() != nil {
				t.Fatalf("end view: %+v", v)
			}
			if err := g.Act(json.RawMessage(`{"roll":true}`)); err == nil {
				t.Fatal("a roll after the end")
			}
			t.Logf("level %d, person %s: %d actions; %s", l, side, len(g.Log), v.Prompt)
		}
	}
}

// Take back at one tablet and against the tablet: back to the last place a person moved a man, the roll kept.
func TestUndo(t *testing.T) {
	g := newG(t, `{"mode":"tablet","side":"w","level":2}`)
	if err := g.Act(json.RawMessage(`{"undo":true}`)); err == nil || vw(g).CanUndo {
		t.Fatal("undo at the start")
	}
	must(t, g, `{"roll":true}`)
	if vw(g).CanUndo {
		t.Fatal("a roll alone can be undone: that would let the player roll again")
	}
	before, _ := json.Marshal(g.View())
	dice := append([]int8{}, g.dice...)
	rnd := kit.Rand(3, 3)
	person(t, g, rnd)
	must(t, g, `{"undo":true}`)
	after, _ := json.Marshal(g.View())
	if string(before) != string(after) || !slices.Equal(g.dice, dice) {
		t.Fatalf("undo of one step:\n%s\n%s", before, after)
	}
	// Play the rest of the turn and let the tablet answer; undo then takes back the tablet's turn as well.
	for g.turn == 0 {
		person(t, g, rnd)
	}
	for g.turn == 1 && !g.over() {
		think(t, g)
	}
	n := len(g.Log)
	must(t, g, `{"undo":true}`)
	if len(g.Log) >= n || g.turn != 0 || len(g.left) == 0 || g.Think() != nil {
		t.Fatalf("undo after the tablet's turn: log %d of %d, turn %d", len(g.Log), n, g.turn)
	}
	// At one tablet undo takes back the other player's last step too.
	h := newG(t, `{"mode":"two"}`)
	must(t, h, `{"roll":true}`)
	for h.turn == 0 {
		person(t, h, rnd)
	}
	must(t, h, `{"roll":true}`)
	must(t, h, `{"undo":true}`)
	if h.turn != 0 || len(h.left) != 1 {
		t.Fatalf("undo at one tablet: turn %d, left %v", h.turn, h.left)
	}
}

func TestResign(t *testing.T) {
	g := newG(t, `{"mode":"tablet","side":"b","level":1}`)
	must(t, g, `{"resign":true}`) // on the tablet's turn: the person still resigns
	if g.Won != 0 || g.Count != 1 || g.Reason != "resign" || vw(g).Prompt != "Black resigned. White wins." {
		t.Fatalf("resign: %+v %q", g.saved, vw(g).Prompt)
	}
	b, _ := g.Save()
	if _, err := load(b); err != nil {
		t.Fatalf("a resigned game does not load: %v", err)
	}
	h := newG(t, `{"mode":"two"}`)
	must(t, h, `{"roll":true}`)
	must(t, h, `{"resign":true}`)
	if h.Won != 1 {
		t.Fatalf("at one tablet the side to move resigns: won %d", h.Won)
	}
	if err := h.Act(json.RawMessage(`{"undo":true}`)); err == nil || !h.over() {
		t.Fatal("undo after a resign with no step to take back")
	}
}

func TestSaveRoundTrip(t *testing.T) {
	for seed := range uint64(6) {
		g := newG(t, `{"mode":"two"}`)
		rnd := kit.Rand(seed, 4)
		for !g.over() {
			person(t, g, rnd)
			b, _ := g.Save()
			l, err := load(b)
			if err != nil {
				t.Fatalf("load: %v\n%s", err, b)
			}
			x, _ := json.Marshal(g.View())
			y, _ := json.Marshal(l.View())
			if string(x) != string(y) {
				t.Fatalf("views differ after load:\n%s\n%s", x, y)
			}
		}
		t.Logf("seed %d: %d actions, %s", seed, len(g.Log), g.text)
	}
}

// A real game saved by the rules, for the hostile cases.
func playedLog(t testing.TB, seed uint64, n int) [][3]int {
	g := newG(t, `{"mode":"two"}`)
	rnd := kit.Rand(seed, 5)
	for len(g.Log) < n && !g.over() {
		person(t, g, rnd)
	}
	return g.Log
}

func saveOf(t testing.TB, s saved) string {
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// firstStep finds the first step entry from i on.
func firstStep(l [][3]int, i int) int {
	for l[i][0] != logStep {
		i++
	}
	return i
}

// Hostile saves: each is refused, and nothing panics.
func TestHostileSaves(t *testing.T) {
	ok := playedLog(t, 1, 40)
	bad := func(f func(l [][3]int) [][3]int) string {
		l := f(append([][3]int{}, ok...))
		return saveOf(t, saved{Mode: "two", Level: 2, Log: l})
	}
	cases := []string{
		``, `[]`, `null`, `{"x":1}`,
		`{"mode":"two","human":"","level":2,"log":[],"won":0,"count":0,"reason":"","x":1}`,
		`{"mode":"two","level":2,"log":[[0,7,1]]}`,           // a die of 7
		`{"mode":"two","level":2,"log":[[0,0,3]]}`,           // a die of 0
		`{"mode":"two","level":2,"log":[[1,24,21]]}`,         // a step before the roll
		`{"mode":"two","level":2,"log":[[0,3,1],[0,3,1]]}`,   // two rolls
		`{"mode":"two","level":2,"log":[[0,3,1],[1,24,20]]}`, // a step no die gives
		`{"mode":"two","level":2,"log":[[0,3,1],[1,1,4]]}`,   // the other side's man
		`{"mode":"two","level":2,"log":[[0,3,1],[1,24,0]]}`,  // bearing off from the start
		`{"mode":"two","level":2,"log":[[0,3,1],[1,25,22]]}`, // a point that is not there
		`{"mode":"two","level":2,"log":[[0,3,1],[1,-1,22]]}`,
		`{"mode":"two","level":2,"log":[[2,3,1]]}`, // no such entry
		`{"mode":"two","level":2,"log":[[0,3]]}`,   // too short
		`{"mode":"two","level":2,"log":[[0,3,1,4]]}`,
		`{"mode":"two","level":2,"log":"0,3,1"}`,
		`{"mode":"two","level":2,"log":[[0,"3",1]]}`,
		`{"mode":"two","level":2,"log":[[0,3.5,1]]}`,
		`{"mode":"two","level":2,"log":[[0,1e99,1]]}`,
		`{"mode":"tablet","human":"x","level":2,"log":[]}`,
		`{"mode":"tablet","human":"","level":2,"log":[]}`,
		`{"mode":"tablet","human":"w","level":9,"log":[]}`,
		`{"mode":"tablet","human":"w","level":-1,"log":[]}`,
		`{"mode":"linked","level":2,"log":[]}`,
		`{"mode":"two","level":2,"log":[],"won":0,"count":1,"reason":"off"}`,    // an end the rules do not see
		`{"mode":"two","level":2,"log":[],"won":-1,"count":0,"reason":"long"}`,  // not long at all
		`{"mode":"two","level":2,"log":[],"won":0,"count":2,"reason":"resign"}`, // a resign counts once
		`{"mode":"two","level":2,"log":[],"won":-1,"count":1,"reason":"resign"}`,
		`{"mode":"two","level":2,"log":[],"won":2,"count":1,"reason":"resign"}`,
		`{"mode":"two","level":2,"log":[],"won":1,"count":0,"reason":""}`, // a winner with no end
		`{"mode":"two","level":2,"log":[],"won":0,"count":0,"reason":"agreed"}`,
		bad(func(l [][3]int) [][3]int { i := firstStep(l, 5); l[i][1], l[i][2] = l[i][2], l[i][1]; return l }), // a step backwards
		bad(func(l [][3]int) [][3]int { return append(l[:7:7], l[8:]...) }),
		bad(func(l [][3]int) [][3]int { return append(l, l...) }),
	}
	long := make([][3]int, maxLog+1)
	for i := range long {
		long[i] = [3]int{0, 1, 1}
	}
	cases = append(cases, saveOf(t, saved{Mode: "two", Level: 2, Log: long}))
	for _, b := range cases {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("loaded: %.160s", b)
		}
	}
	// A game the rules ended, saved with another end, is refused; so is a step after the end.
	g := newG(t, `{"mode":"two"}`)
	rnd := kit.Rand(8, 8)
	for !g.over() {
		person(t, g, rnd)
	}
	for _, s := range []saved{
		{Mode: "two", Level: 2, Log: g.Log, Won: 1 - g.Won, Count: g.Count, Reason: g.Reason},
		{Mode: "two", Level: 2, Log: g.Log, Won: g.Won, Count: 3 - g.Count, Reason: g.Reason},
		{Mode: "two", Level: 2, Log: g.Log, Won: g.Won, Count: 1, Reason: "resign"},
		{Mode: "two", Level: 2, Log: g.Log},
		{Mode: "two", Level: 2, Log: append(append([][3]int{}, g.Log...), [3]int{0, 3, 1}), Won: g.Won, Count: g.Count, Reason: g.Reason},
	} {
		if _, err := load([]byte(saveOf(t, s))); err == nil {
			t.Errorf("loaded a wrong end: won %d count %d reason %s, log %d", s.Won, s.Count, s.Reason, len(s.Log))
		}
	}
	b, _ := g.Save()
	if _, err := load(b); err != nil {
		t.Fatalf("the true end does not load: %v", err)
	}
}

// FuzzLoad: any file either loads to a game whose view and steps are sound, or is refused; never a panic.
// Run it a minute: go test -run '^$' -fuzz FuzzLoad -fuzztime 1m ./games/plakoto/
func FuzzLoad(f *testing.F) {
	for i := range uint64(4) {
		f.Add([]byte(saveOf(f, saved{Mode: "tablet", Human: "b", Level: 3, Log: playedLog(f, i, 30+int(i)*40)})))
	}
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"mode":"two","level":2,"log":[[0,6,5],[1,24,18],[1,24,19]],"won":0,"count":0,"reason":""}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		gg, err := load(b)
		if err != nil {
			return
		}
		g := gg.(*game)
		v := vw(g)
		if _, err := json.Marshal(v); err != nil {
			t.Fatal(err)
		}
		if len(g.Log) > maxLog || g.Level < 1 || g.Level > levels || len(g.marks) != len(g.Log)+1 {
			t.Fatalf("unsound game %+v", g.saved)
		}
		men := [2]int{}
		for _, pt := range v.Points {
			if pt.Who >= 0 {
				men[pt.Who] += pt.N
			}
			if pt.Pin >= 0 {
				men[pt.Pin]++
			}
		}
		for s := range 2 {
			if men[s]+v.Sides[s].Off != Men {
				t.Fatalf("side %d has %d men", s, men[s]+v.Sides[s].Off)
			}
		}
		for _, m := range v.Moves {
			c := *g
			c.saved.Log = append([][3]int{}, g.Log...)
			if err := c.do([3]int{logStep, m[0], m[1]}); err != nil {
				t.Fatalf("the view offers %v, the rules refuse it", m)
			}
		}
		again, _ := g.Save()
		if _, err := load(again); err != nil {
			t.Fatalf("a loaded game does not load again: %v", err)
		}
	})
}

// The backgammon game is untouched: a save in today's backgammon format loads and plays on, and each game
// refuses the other's file.
func TestOldBackgammonSaveLoads(t *testing.T) {
	core := func(b string, dice, left, done, text string, moves int) string {
		return `{"board":` + b + `,"turn":0,"dice":` + dice + `,"left":` + left + `,"done":` + done +
			`,"last":[],"lastBy":-1,"hits":0,"text":"` + text + `","won":-1,"result":0,"moves":` + string(rune('0'+moves)) + `}`
	}
	start := `[[0,0,0,0,0,0,5,0,3,0,0,0,0,5,0,0,0,0,0,0,0,0,0,0,2,0],[0,0,0,0,0,0,5,0,3,0,0,0,0,5,0,0,0,0,0,0,0,0,0,0,2,0]]`
	moved := `[[0,0,0,0,0,1,5,0,2,0,0,0,0,5,0,0,0,0,0,0,0,0,0,0,2,0],[0,0,0,0,0,0,5,0,3,0,0,0,0,5,0,0,0,0,0,0,0,0,0,0,2,0]]`
	old := `{"players":[{"side":"near","colour":0,"tablet":false,"level":0},{"side":"far","colour":1,"tablet":false,"level":0}],` +
		`"dice":"real","begins":0,"now":` + core(moved, "[3,1]", "[1]", "[[8,5,3]]", "{0} rolled 3 and 1.", 2) +
		`,"undo":[` + core(start, "[]", "[]", "[]", "{0} begins.", 0) + `,` + core(start, "[3,1]", "[3,1]", "[]", "{0} rolled 3 and 1.", 1) + `]}`
	g, err := backgammon.Def().Load([]byte(old))
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Act(json.RawMessage(`{"move":[6,5]}`)); err != nil {
		t.Fatal(err)
	}
	b, _ := g.Save()
	if !strings.Contains(string(b), `"dice":"real"`) || !strings.Contains(string(b), `[6,5,1]`) {
		t.Fatalf("save after the move: %s", b)
	}
	pk, _ := newG(t, `{"mode":"two"}`).Save()
	if _, err := backgammon.Def().Load(pk); err == nil {
		t.Fatal("backgammon loads a plakoto save")
	}
	if _, err := load([]byte(old)); err == nil {
		t.Fatal("plakoto loads a backgammon save")
	}
}

// The tablet stops at once when the player leaves: before its roll and before its move. Here the tablet's pause
// is a minute, so a job that waits it out instead of stopping fails the guard of 5 s; the job stopped in well
// under 1 ms alone on this machine (2026-12-12), and a busy machine does not come near the guard.
func TestThinkStops(t *testing.T) {
	g := newG(t, `{"mode":"tablet","side":"b","level":3}`)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	defer func() { table.Pause = 0 }()
	stops := func(what string, job func(context.Context) func()) {
		t.Helper()
		table.Pause = time.Minute
		done := make(chan func(), 1)
		go func() { done <- job(ctx) }()
		select {
		case apply := <-done:
			if apply != nil {
				t.Fatalf("a %s after the player left", what)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("no end 5 s after the player left, before the %s", what)
		}
		table.Pause = 0
	}
	stops("roll", g.Think())
	think(t, g) // the roll
	if len(g.dice) != 2 || g.turn != 0 {
		t.Fatal("the tablet did not roll")
	}
	stops("move", g.Think())
	// A job from an older state changes nothing.
	job := g.Think()
	apply := job(context.Background())
	must(t, g, `{"resign":true}`)
	n := len(g.Log)
	apply()
	if len(g.Log) != n {
		t.Fatal("a stale result was applied")
	}
}

// TestTabletLegal: the tablet's choice at every level, for random positions and dice, is checked step by step
// by the second rule check, and its end must be one of the second check's plays.
func TestTabletLegal(t *testing.T) {
	n := positions()
	ps, sides := samplePositions(n, 7)
	rnd := rand.New(rand.NewPCG(7, 7))
	checked, steps := 0, 0
	for i, s := range ps {
		if s.done() {
			continue
		}
		side, level := sides[i], 1+i%levels
		a, b := rnd.IntN(6)+1, rnd.IntN(6)+1
		p := toPos(s)
		if side == black {
			p = p.Flip()
		}
		play := Choose(context.Background(), p, Turn(int8(a), int8(b)), level, rnd)
		q := s
		for _, st := range play.Steps {
			from := int(st.From)
			if side == black {
				from = 25 - from
			}
			var ok bool
			q, _, ok = q.step(side, from, int(st.Die))
			if !ok {
				t.Fatalf("position %d, side %d, throw %d-%d, level %d: step %+v refused by the second check\n%s",
					i, side, a, b, level, st, s)
			}
			steps++
		}
		ends, _ := s.sPlays(side, a, b)
		if !ends[q] {
			t.Fatalf("position %d, side %d, throw %d-%d, level %d: the play %v ends where the rules do not allow\n%s",
				i, side, a, b, level, play.Steps, s)
		}
		checked++
	}
	t.Logf("%d positions checked, %d steps", checked, steps)
}

// TestTabletCap: over random positions and all 21 throws, the tablet weighs at most maxScored plays a turn. TIMES=1
// logs the slowest throws. Alone on this machine the slowest throw took 1.2 ms (2026-12-12). A wall clock says
// little on a busy machine: the bound is a guard against a hang, no more. A throw fails past 5 s.
func TestTabletCap(t *testing.T) {
	n := 1000
	if testing.Short() {
		n = 200
	}
	ps, sides := samplePositions(n, 11)
	most, slowest := 0, time.Duration(0)
	var slow sBoard
	for i, s := range ps {
		if s.done() {
			continue
		}
		p := toPos(s)
		if sides[i] == black {
			p = p.Flip()
		}
		for a := 1; a <= 6; a++ {
			for b := a; b <= 6; b++ {
				start := time.Now()
				_, k := choose(context.Background(), p, Turn(int8(a), int8(b)), levels, nil)
				d := time.Since(start)
				if k > most {
					most = k
				}
				if d > slowest {
					slowest, slow = d, s
				}
			}
		}
	}
	if most > maxScored || slowest > 5*time.Second {
		t.Fatalf("most plays %d (cap %d), slowest %v", most, maxScored, slowest)
	}
	t.Logf("%d positions x 21 throws at level %d: most plays weighed %d (cap %d), slowest %v", n, levels, most, maxScored, slowest)
	if os.Getenv("TIMES") != "" {
		t.Logf("slowest position: %s", slow)
	}
}

// Loading replays the whole log; even a long game loads fast (the room checks each view by a load). Alone on this
// machine a load took 1.1 ms (2026-12-12). A wall clock says little on a busy machine: the bound is a guard against
// a hang, no more. A load fails past 5 s.
func TestReplaySpeed(t *testing.T) {
	var longest []byte
	n := 0
	for seed := range uint64(10) {
		g := newG(t, `{"mode":"two"}`)
		rnd := kit.Rand(seed, 6)
		for !g.over() {
			person(t, g, rnd)
		}
		if len(g.Log) > n {
			n = len(g.Log)
			longest, _ = g.Save()
		}
	}
	b := longest
	start := time.Now()
	const k = 20
	for range k {
		if _, err := load(b); err != nil {
			t.Fatal(err)
		}
	}
	per := time.Since(start) / k
	if per > 5*time.Second {
		t.Fatalf("a game of %d actions loads in %v", n, per)
	}
	t.Logf("a game of %d actions loads in %v", n, per)
}
