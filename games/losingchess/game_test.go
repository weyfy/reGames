package losingchess

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"gamespaper/games/chess"
	"gamespaper/kit"
)

func newG(t testing.TB, opts string) *game {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*game)
}

func act(t testing.TB, g *game, a string) {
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

func TestNewOptions(t *testing.T) {
	g := newG(t, `{}`)
	if g.Mode != "tablet" || g.Human != "w" || g.Level != 2 {
		t.Fatalf("defaults: %+v", g.saved)
	}
	for _, bad := range []string{`{"mode":"x"}`, `{"level":0}`, `{"level":5}`, `{"side":"red"}`, `{"clock":5}`, `{"mode":"tablet","level":"2"}`} {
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
}

// Against the tablet: the tablet plays black after the player's move, the view says what to do, undo goes back
// to the player's turn.
func TestAgainstTablet(t *testing.T) {
	g := newG(t, `{"mode":"tablet","side":"w","level":1}`)
	if g.Think() != nil {
		t.Fatal("the tablet moves on the player's turn")
	}
	act(t, g, `{"move":"e2e3"}`)
	if err := g.Act(json.RawMessage(`{"move":"d2d3"}`)); err == nil {
		t.Fatal("a move on the tablet's turn")
	}
	if v := g.View().(view); v.Status != "The tablet thinks." || len(v.Legal) != 0 {
		t.Fatalf("view while the tablet thinks: %q %v", v.Status, v.Legal)
	}
	think(t, g)
	if len(g.Moves) != 2 || !g.cur().white {
		t.Fatalf("moves %v", g.Moves)
	}
	act(t, g, `{"undo":true}`)
	if len(g.Moves) != 0 {
		t.Fatalf("undo left %v", g.Moves)
	}
	// The tablet as white moves first.
	b := newG(t, `{"mode":"tablet","side":"b","level":2}`)
	think(t, b)
	if len(b.Moves) != 1 || b.View().(view).Status == "The tablet thinks." {
		t.Fatalf("tablet's first move: %v", b.Moves)
	}
	if err := b.Act(json.RawMessage(`{"undo":true}`)); err == nil {
		t.Fatal("undo of the tablet's own first move")
	}
}

// The view names the compulsory capture.
func TestViewMustTake(t *testing.T) {
	g := newG(t, `{"mode":"two"}`)
	for _, u := range []string{"e2e4", "d7d5"} {
		act(t, g, `{"move":"`+u+`"}`)
	}
	v := g.View().(view)
	if !v.Must || v.Status != "White must take." || !slices.Equal(v.Legal["e4"], []string{"d5"}) || len(v.Legal) != 1 {
		t.Fatalf("view %+v", v)
	}
	err := g.Act(json.RawMessage(`{"move":"g1f3"}`))
	if err == nil || !strings.Contains(err.Error(), "must take") {
		t.Fatalf("a quiet move past a capture: %v", err)
	}
	act(t, g, `{"move":"e4d5"}`)
	if v := g.View().(view); v.TakenB != "p" || v.Left != [2]int{16, 15} || g.sans[2] != "exd5" {
		t.Fatalf("after the capture: %q %v %v", v.TakenB, v.Left, g.sans)
	}
}

// Resign and the agreed draw end the game and stay after a reload.
func TestResignAndDraw(t *testing.T) {
	g := newG(t, `{"mode":"tablet","side":"b","level":1}`)
	act(t, g, `{"resign":true}`)
	if g.Result != "1-0" || g.Reason != "resign" || g.Think() != nil {
		t.Fatalf("resign: %+v", g.saved)
	}
	if err := g.Act(json.RawMessage(`{"draw":true}`)); err == nil {
		t.Fatal("a draw after the end")
	}
	h := newG(t, `{"mode":"two"}`)
	act(t, h, `{"move":"e2e3"}`)
	act(t, h, `{"draw":true}`)
	b, _ := h.Save()
	l, err := load(b)
	if err != nil || l.(*game).Result != "1/2-1/2" || l.View().(view).Status != "Draw agreed." {
		t.Fatalf("reload of a draw: %v %+v", err, l)
	}
	if err := newG(t, `{}`).Act(json.RawMessage(`{"draw":true}`)); err == nil {
		t.Fatal("a draw against the tablet")
	}
}

// A whole game by random moves: saved and loaded at every move, the same view each time; the end is the rules'.
func TestSaveRoundTrip(t *testing.T) {
	for seed := range uint64(6) {
		g := newG(t, `{"mode":"two"}`)
		rnd := kit.Rand(seed, 4)
		for g.Result == "" {
			ms := g.cur().legal()
			if err := g.push(ms[rnd.IntN(len(ms))].uci()); err != nil {
				t.Fatal(err)
			}
			b, _ := g.Save()
			l, err := load(b)
			if err != nil {
				t.Fatalf("load: %v\n%s", err, b)
			}
			x, _ := json.Marshal(g.View())
			y, _ := json.Marshal(l.View())
			if string(x) != string(y) {
				t.Fatalf("views differ after load")
			}
		}
		t.Logf("seed %d: %d plies, %s by %s", seed, len(g.Moves), g.Result, g.Reason)
	}
}

// Hostile saves: each is refused, and nothing panics.
func TestHostileSaves(t *testing.T) {
	long := `"` + strings.Repeat("e2e4", 400) + `"`
	many := strings.TrimSuffix(strings.Repeat(`"g1f3","g8f6","f3g1","f6g8",`, 3), ",")
	for _, b := range []string{
		``, `[]`, `null`, `{"moves":[],"mode":"two","human":"","level":2,"result":"","reason":"","x":1}`,
		`{"moves":["e2e5"],"mode":"two","level":2}`,
		`{"moves":["e2e4","e7e5","e1g1"],"mode":"two","level":2}`, // castling does not exist
		`{"moves":["e2e4","d7d5","g1f3"],"mode":"two","level":2}`, // a quiet move past a capture
		`{"moves":[` + long + `],"mode":"two","level":2}`,
		`{"moves":[` + many + `],"mode":"two","level":2}`, // a repetition ends the game before the end of the list
		`{"moves":[],"mode":"tablet","human":"x","level":2}`,
		`{"moves":[],"mode":"tablet","human":"w","level":9}`,
		`{"moves":[],"mode":"tablet","human":"w","level":-1}`,
		`{"moves":[],"mode":"room","level":2}`,
		`{"moves":[],"mode":"two","level":2,"result":"1-0","reason":"pieces"}`, // an end the rules do not see
		`{"moves":[],"mode":"two","level":2,"result":"1-0","reason":"agreed"}`, // a won agreed draw
		`{"moves":[],"mode":"two","level":2,"result":"2-0","reason":"resign"}`, // no such result
		`{"moves":[],"mode":"tablet","human":"w","level":2,"result":"1/2-1/2","reason":"agreed"}`,
		`{"moves":[1],"mode":"two","level":2}`,
		`{"moves":"e2e4","mode":"two","level":2}`,
		`{"moves":[],"mode":"two","level":1e99}`,
	} {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("loaded: %.120s", b)
		}
	}
	// A game that the rules end, saved with another end, is refused.
	g := newG(t, `{"mode":"two"}`)
	for _, u := range []string{"g1f3", "g8f6", "f3g1", "f6g8", "g1f3", "g8f6", "f3g1", "f6g8"} {
		act(t, g, `{"move":"`+u+`"}`)
	}
	g.Result, g.Reason = "1-0", "resign"
	b, _ := g.Save()
	if _, err := load(b); err == nil {
		t.Fatal("a draw by repetition saved as a resign loaded")
	}
}

// FuzzLoad: any file either loads to a game whose view and moves are sound, or is refused; never a panic.
// Run it a minute: go test -run '^$' -fuzz FuzzLoad -fuzztime 1m ./games/losingchess/
func FuzzLoad(f *testing.F) {
	for i := range uint64(4) {
		g := newG(f, `{"mode":"tablet","side":"w","level":3}`)
		rnd := kit.Rand(i, 2)
		for range 30 {
			if g.Result != "" {
				break
			}
			ms := g.cur().legal()
			_ = g.push(ms[rnd.IntN(len(ms))].uci())
		}
		b, _ := g.Save()
		f.Add(b)
	}
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"moves":["e2e4","d7d5","e4d5"],"mode":"two","level":2,"result":"","reason":""}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		gg, err := load(b)
		if err != nil {
			return
		}
		g := gg.(*game)
		v := g.View().(view)
		if _, err := json.Marshal(v); err != nil {
			t.Fatal(err)
		}
		if len(g.pos) != len(g.Moves)+1 || len(g.Moves) > maxPlies || g.Level < 1 || g.Level > levels {
			t.Fatalf("unsound game %+v", g.saved)
		}
		for from, tos := range v.Legal {
			for _, to := range tos {
				u := from + to
				if slices.Contains(v.Promo, u) {
					u += "q"
				}
				if _, ok := g.cur().find(u); !ok {
					t.Fatalf("the view offers %s, the rules refuse it", u)
				}
			}
		}
		again, _ := g.Save()
		if _, err := load(again); err != nil {
			t.Fatalf("a loaded game does not load again: %v", err)
		}
	})
}

// The chess game is untouched: a save in today's chess format loads, and its next move plays.
func TestOldChessSaveLoads(t *testing.T) {
	old := `{"start":"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1","moves":["e2e4","e7e5","g1f3"],` +
		`"mode":"tablet","human":"b","level":5,"clock":0,"whiteMs":0,"blackMs":0,"result":"","reason":""}`
	g, err := chess.Def().Load([]byte(old))
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Act(json.RawMessage(`{"move":"b8c6"}`)); err != nil {
		t.Fatal(err)
	}
	b, _ := g.Save()
	if !strings.Contains(string(b), `"b8c6"`) || !strings.Contains(string(b), `"level":5`) {
		t.Fatalf("save after the move: %s", b)
	}
	// And a losing chess save is not a chess save: each game refuses the other's file.
	lc, _ := newG(t, `{"mode":"two"}`).Save()
	if _, err := chess.Def().Load(lc); err == nil {
		t.Fatal("chess loads a losing chess save")
	}
	if _, err := load([]byte(old)); err == nil {
		t.Fatal("losing chess loads a chess save")
	}
}

// The tablet stops at once when the player leaves. Here the player left before the search began: the search
// does the first depth, which always ends, and less than a tenth of the nodes of a full search. Counted in nodes,
// the same on a busy machine as on an idle one. The clock only guards against a hang (5 s; the job took well
// under 1 ms alone on this machine). A stop in the middle of a depth is TestThinkStopsInADepth.
func TestThinkStops(t *testing.T) {
	g := newG(t, `{"mode":"tablet","side":"b","level":4}`)
	job := g.Think()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	if apply := job(ctx); apply != nil {
		t.Fatal("a result after the player left")
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("stopped after %v", d)
	}
	p := *g.cur()
	_, left := search(ctx, p, 4, kit.Rand(1, 3))
	_, full := search(context.Background(), p, 4, kit.Rand(1, 3))
	t.Logf("level 4 from the start: %d nodes after the player left, %d without", left, full)
	if left*10 > full {
		t.Fatalf("the search went on after the player left: %d nodes, %d without", left, full)
	}
}

// leaveAt is the player leaving at the search's n-th look: from then on Err says so. The search looks every
// 1,024 nodes in each depth after the first, and after each first move there (search.go).
type leaveAt struct {
	context.Context
	n, looks int
}

func (c *leaveAt) Err() error {
	c.looks++
	if c.looks >= c.n {
		return context.Canceled
	}
	return nil
}

// TestThinkStopsInADepth: the player leaves at the search's 60th look, in the middle of a deep depth (a full
// search looks 171 times; at the 60th it has done about a quarter of its nodes). The search must stop at that
// look: by then it has done at most 1,024 nodes a look, so a search that stops only between depths, or not at
// all, runs past it.
func TestThinkStopsInADepth(t *testing.T) {
	const n = 60
	p := *newG(t, `{"mode":"tablet","side":"b","level":4}`).cur()
	_, full := search(context.Background(), p, 4, kit.Rand(1, 3))
	if full < 2*1024*n {
		t.Fatalf("a full search took %d nodes: too few to leave in the middle of it", full)
	}
	_, left := search(&leaveAt{Context: context.Background(), n: n}, p, 4, kit.Rand(1, 3))
	t.Logf("level 4 from the start: %d nodes when the player left at look %d, %d without", left, n, full)
	if left > 1024*n {
		t.Fatalf("the search went on after the player left at look %d: %d nodes, at most %d", n, left, 1024*n)
	}
}

// randomPos plays a random number of random moves from the start; it gives a position still in play.
func randomPos(rnd *rand.Rand) pos {
	for {
		p := startPos()
		n := rnd.IntN(90)
		for i := 0; i < n; i++ {
			ms := p.legal()
			if len(ms) == 0 || p.pieces(p.white) == 0 {
				break
			}
			p = p.play(ms[rnd.IntN(len(ms))])
		}
		if !p.over() {
			return p
		}
	}
}
