package goban

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
)

func start(t *testing.T, size int) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(fmt.Sprintf(`{"size":%d}`, size)), nil)
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func pt(s *state, r, c int) int { return r*s.Size + c }

func act(s *state, a string) error { return s.Act(json.RawMessage(a)) }

func put(t *testing.T, s *state, moves ...[2]int) {
	t.Helper()
	for _, m := range moves {
		var err error
		if m[0] < 0 {
			err = act(s, `{"pass":true}`)
		} else {
			err = act(s, fmt.Sprintf(`{"play":%d}`, pt(s, m[0], m[1])))
		}
		if err != nil {
			t.Fatalf("move %v: %v", m, err)
		}
	}
}

func TestCaptureAndSuicide(t *testing.T) {
	s := start(t, 9)
	// White stone at (0,0) in the corner; black takes both liberties.
	put(t, s, [2]int{0, 1}, [2]int{0, 0}, [2]int{1, 0})
	if s.b[0] != 0 || s.caps[1] != 1 {
		t.Fatalf("no capture: %d, caps %v", s.b[0], s.caps)
	}
	// White may not play back into (0,0): no liberties and nothing to take.
	if err := act(s, `{"play":0}`); err == nil || !strings.Contains(err.Error(), "suicide") {
		t.Fatalf("suicide passed: %v", err)
	}
	if act(s, fmt.Sprintf(`{"play":%d}`, pt(s, 0, 1))) == nil {
		t.Fatal("a taken point passed")
	}
	if act(s, `{"play":81}`) == nil || act(s, `{"play":-2}`) == nil {
		t.Fatal("a point off the board passed")
	}
}

func TestKo(t *testing.T) {
	s := start(t, 9)
	// The classic ko shape around (1,1) and (1,2).
	put(t, s,
		[2]int{0, 1}, [2]int{0, 2},
		[2]int{1, 0}, [2]int{1, 3},
		[2]int{2, 1}, [2]int{2, 2},
		[2]int{5, 5}, [2]int{1, 1}, // white plays into (1,1): black's (1,2) is not yet there
	)
	// Black takes at (1,2): white (1,1) has no liberty left.
	put(t, s, [2]int{1, 2})
	if s.b[pt(s, 1, 1)] != 0 {
		t.Fatal("black did not take the ko")
	}
	// White may not take back at once.
	if err := act(s, fmt.Sprintf(`{"play":%d}`, pt(s, 1, 1))); err == nil || !strings.Contains(err.Error(), "ko") {
		t.Fatalf("ko retake passed: %v", err)
	}
	// After a move elsewhere and a reply, the retake is legal.
	put(t, s, [2]int{7, 7}, [2]int{7, 6}, [2]int{1, 1})
	if s.b[pt(s, 1, 2)] != 0 {
		t.Fatal("the retake did not capture")
	}
}

func TestCountAndScore(t *testing.T) {
	s := start(t, 9)
	// Black wall on column 3, white wall on column 5, a white stone inside black's area; both pass.
	var moves [][2]int
	for r := 0; r < 9; r++ {
		moves = append(moves, [2]int{r, 3}, [2]int{r, 5})
	}
	moves = append(moves, [2]int{-1, 0}, [2]int{1, 1}, [2]int{-1, 0}, [2]int{-1, 0})
	put(t, s, moves...)
	if s.Phase != "count" {
		t.Fatalf("phase %s", s.Phase)
	}
	if act(s, `{"play":0}`) == nil {
		t.Fatal("a stone in the count passed")
	}
	// Mark the white stone at (1,1) dead.
	if err := act(s, fmt.Sprintf(`{"mark":%d}`, pt(s, 1, 1))); err != nil {
		t.Fatal(err)
	}
	v := s.View().(view)
	// Black: columns 0-3 = 36 points. White: columns 5-8 = 36 points + 6.5. Column 4 is shared: nobody's.
	if v.Black != 36 || v.White != 42.5 {
		t.Fatalf("score %g %g", v.Black, v.White)
	}
	act(s, `{"done":true}`)
	if v := s.View().(view); s.Phase != "over" || !strings.HasPrefix(v.Status, "White wins by 6.5") {
		t.Fatalf("end: %s %q", s.Phase, v.Status)
	}
	data, _ := s.Save()
	h, err := load(data)
	if err != nil || h.(*state).View().(view).Status != s.View().(view).Status {
		t.Fatalf("load: %v", err)
	}
}

func TestUndoResumeResign(t *testing.T) {
	s := start(t, 9)
	put(t, s, [2]int{4, 4}, [2]int{-1, 0}, [2]int{-1, 0})
	if s.Phase != "count" {
		t.Fatal("no count after two passes")
	}
	act(s, `{"resume":true}`)
	if s.Phase != "play" || s.turn != 1 || len(s.Moves) != 2 {
		t.Fatalf("resume: %s %d %v", s.Phase, s.turn, s.Moves)
	}
	act(s, `{"undo":true}`)
	act(s, `{"undo":true}`)
	if len(s.Moves) != 0 || s.b[pt(s, 4, 4)] != 0 {
		t.Fatal("undo")
	}
	act(s, `{"resign":true}`)
	if s.Phase != "over" || s.Resigned != 1 || act(s, `{"play":0}`) == nil {
		t.Fatal("resign")
	}
}

func TestHostileFiles(t *testing.T) {
	for k, b := range []string{
		`{"size":19,"moves":[],"dead":[],"phase":"play","resigned":0}`,
		`{"size":9,"moves":[0,0],"dead":[],"phase":"play","resigned":0}`,
		`{"size":9,"moves":[81],"dead":[],"phase":"play","resigned":0}`,
		`{"size":9,"moves":[-1,-1],"dead":[],"phase":"play","resigned":0}`,
		`{"size":9,"moves":[1],"dead":[],"phase":"count","resigned":0}`,
		`{"size":9,"moves":[1,-1,-1],"dead":[5],"phase":"count","resigned":0}`,
		`{"size":9,"moves":[],"dead":[],"phase":"play","resigned":1}`,
		`{"size":9,"moves":[1,5,9,0],"dead":[],"phase":"play","resigned":0}`,
		`{"size":9,"moves":[],"dead":[],"phase":"x","resigned":0}`,
	} {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("hostile file %d loaded", k)
		}
	}
}

// longGame plays random legal stones (a pass only when no stone fits) until only passes are left. It fails when
// the game ends before that.
func longGame(t *testing.T, size int, seed uint64) *state {
	t.Helper()
	s, r := start(t, size), rand.New(rand.NewPCG(seed, 1))
	for !s.longEnough() {
		if s.Phase != "play" {
			t.Fatalf("seed %d: the game ended after %d moves", seed, len(s.Moves))
		}
		played := false
		for _, p := range r.Perm(size * size) {
			if act(s, fmt.Sprintf(`{"play":%d}`, p)) == nil {
				played = true
				break
			}
		}
		if !played {
			if err := act(s, `{"pass":true}`); err != nil {
				t.Fatal(err)
			}
		}
	}
	return s
}

// TestLongGameEndsInPasses: a long game (many captures) reaches the moves a save holds. Two moves before that bound
// a stone is refused and only passes are left; the two passes start the count, and the save at the bound loads.
// The tablet passes there too.
func TestLongGameEndsInPasses(t *testing.T) {
	// Seed 32 leaves 9 x 9 open enough that the tablet would place a stone.
	for size, seed := range map[int]uint64{9: 32, 13: 18} {
		s := longGame(t, size, seed)
		if len(s.Moves) != s.maxMoves()-2 || s.Phase != "play" {
			t.Fatalf("size %d: %d moves, phase %s", size, len(s.Moves), s.Phase)
		}
		stones := 0
		for p := range size * size {
			if !s.legalAt(p) {
				continue
			}
			stones++
			if err := act(s, fmt.Sprintf(`{"play":%d}`, p)); err == nil || err.Error() != "the game is long enough: pass to count" {
				t.Fatalf("size %d: a stone at %d after %d moves: %v", size, p, len(s.Moves), err)
			}
		}
		if stones == 0 {
			t.Fatalf("size %d: no stone fits, so the refusal goes untested", size)
		}
		// The save before the passes, as a game against the tablet with the tablet to move: it passes.
		b, err := s.Save()
		if err != nil {
			t.Fatal(err)
		}
		if size == 9 {
			var m map[string]any
			json.Unmarshal(b, &m)
			m["mode"], m["level"], m["human"] = "tablet", 1, 3-int(s.turn)
			tb, _ := json.Marshal(m)
			g, err := load(tb)
			if err != nil {
				t.Fatalf("the tablet's save: %v", err)
			}
			tg := g.(*state)
			tg.rnd = rand.New(rand.NewPCG(3, 4))
			tabletMove(t, tg)
			if last := tg.Moves[len(tg.Moves)-1]; last != pass {
				t.Fatalf("the tablet plays %d after %d moves; only a pass is left", last, len(tg.Moves)-1)
			}
		}
		for range 2 {
			if err := act(s, `{"pass":true}`); err != nil {
				t.Fatalf("size %d: pass after %d moves: %v", size, len(s.Moves), err)
			}
		}
		if s.Phase != "count" || len(s.Moves) != s.maxMoves() {
			t.Fatalf("size %d: phase %s after %d moves", size, s.Phase, len(s.Moves))
		}
		b, err = s.Save()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := load(b); err != nil {
			t.Fatalf("size %d: the save at %d moves does not load: %v", size, len(s.Moves), err)
		}
	}
}

// TestOldSaveNearBound: an older build set no bound on play, so its save may hold a stone as move 323 or 324 on
// 9 x 9. It loads; only a pass is taken; the two passes start the count, and that save loads again (review AZ).
func TestOldSaveNearBound(t *testing.T) {
	for _, extra := range []int{1, 2} {
		s := longGame(t, 9, 32)
		for range extra {
			placed := false
			for p := range 81 {
				if s.legalAt(p) {
					if err := s.play(p); err != nil { // as the older build did: no bound
						t.Fatal(err)
					}
					placed = true
					break
				}
			}
			if !placed {
				t.Fatalf("extra %d: no stone fits, so the case goes untested", extra)
			}
		}
		old, err := s.Save()
		if err != nil {
			t.Fatal(err)
		}
		g, err := load(old)
		if err != nil {
			t.Fatalf("the older save of %d moves: %v", len(s.Moves), err)
		}
		s2 := g.(*state)
		for range 2 {
			if err := act(s2, `{"pass":true}`); err != nil {
				t.Fatalf("%d moves: pass: %v", len(s2.Moves), err)
			}
		}
		if s2.Phase != "count" || len(s2.Moves) != s2.maxMoves()-2+extra+2 {
			t.Fatalf("after two passes: phase %s, %d moves", s2.Phase, len(s2.Moves))
		}
		b, err := s2.Save()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := load(b); err != nil {
			t.Fatalf("the count after %d moves does not load: %v", len(s2.Moves), err)
		}
	}
	// One move more than any game can hold is still a bad file.
	s := longGame(t, 9, 32)
	for len(s.Moves) < s.maxMoves()+3 {
		s.Moves = append(s.Moves, pass)
	}
	b, _ := s.Save()
	if _, err := load(b); err == nil || err.Error() != "bad file" {
		t.Fatalf("a save of %d moves: %v", len(s.Moves), err)
	}
}

// TestPlayIsNoPass: a pass sent as a stone at -1 is refused; it would skip the start of the count, and two of
// them would leave a save that does not load (review AZ).
func TestPlayIsNoPass(t *testing.T) {
	s := start(t, 9)
	before, _ := s.Save()
	if err := act(s, `{"play":-1}`); err == nil {
		t.Fatal("a stone at -1 is taken")
	}
	if after, _ := s.Save(); string(after) != string(before) {
		t.Fatal("the refused stone changed the game")
	}
}
