package plakoto

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"gamespaper/kit"
)

// mk builds a position from white's side in board points (white moves from 24 down to 1, black from 1 up to
// 24): white's and black's men per point, and the pinned man's side per point. What is not on the board is
// borne off.
func mk(w, b map[int]int, pins map[int]int) Pos {
	var p Pos
	nw, nb := 0, 0
	for i, n := range w {
		p.Me[i] = int8(n)
		nw += n
	}
	for i, n := range b {
		p.Op[i] = int8(n)
		nb += n
	}
	p.Me[0], p.Op[0] = int8(Men-nw), int8(Men-nb)
	for i, s := range pins {
		if s == white {
			p.Pin[i] = PinMe
		} else {
			p.Pin[i] = PinOp
		}
	}
	return p
}

// steps lists the legal first steps of side with the throw a, b in board points ("8/7", "3/off"), sorted,
// from the engine; simple gives the same from the second rule check.
func steps(p Pos, side, a, b int) string {
	q := p
	if side == black {
		q = p.Flip()
	}
	var out []string
	for _, s := range q.Steps(Turn(int8(a), int8(b))) {
		out = append(out, stepName(side, int(s.From), int(s.To)))
	}
	slices.Sort(out)
	return strings.Join(slices.Compact(out), " ")
}

func stepName(side, from, to int) string {
	if side == black {
		from, to = 25-from, 25-to
	}
	if to == 0 || to == 25 {
		return fmt.Sprintf("%d/off", from)
	}
	return fmt.Sprintf("%d/%d", from, to)
}

func simple(p Pos, side, a, b int) string {
	_, f := sFrom(p).sPlays(side, a, b)
	var out []string
	for s := range f {
		to := s.to
		if to == 25 {
			to = 0
		}
		name := fmt.Sprintf("%d/%d", s.from, to)
		if to == 0 {
			name = fmt.Sprintf("%d/off", s.from)
		}
		out = append(out, name)
	}
	slices.Sort(out)
	return strings.Join(slices.Compact(out), " ")
}

// after plays the given steps (board points) for side and gives the position from white's side.
func after(t *testing.T, p Pos, side int, moves ...[2]int) Pos {
	t.Helper()
	q := p
	if side == black {
		q = p.Flip()
	}
	for _, m := range moves {
		from, to := m[0], m[1]
		if side == black {
			from, to = 25-from, 25-to
			if m[1] == 25 {
				to = 0
			}
		}
		d := from - to
		if to == 0 {
			d = 0
			for x := int8(1); x <= 6; x++ {
				if t2, ok := q.Can(int8(from), x); ok && t2 == 0 {
					d = int(x)
					break
				}
			}
		}
		if _, ok := q.Can(int8(from), int8(d)); !ok {
			t.Fatalf("step %v is not possible", m)
		}
		q.Apply(Step{int8(from), int8(to), int8(d)})
	}
	if side == black {
		q = q.Flip()
	}
	return q
}

type stepCase struct {
	name string
	p    Pos
	side int
	a, b int
	want string
}

// TestRuleSteps: positions with a throw and the legal first steps, each checked by the engine and the second
// rule check.
func TestRuleSteps(t *testing.T) {
	cases := []stepCase{
		{"From the start White moves down from its 24 point: 3 and 1 go to 21 and 23", Start(), white, 3, 1, "24/21 24/23"},
		{"From the start Black moves up from its first point, White's 1: 3 and 1 go to 4 and 2", Start(), black, 3, 1, "1/2 1/4"},
		{"A double from the start: four steps of 2, all from or past the first point", Start(), white, 2, 2, "24/22"},
		{"A point with two men of the other side is closed", mk(map[int]int{13: 1}, map[int]int{10: 2, 1: 13}, nil), white, 3, 1, "13/12"},
		{"A point with one free man of the other side is open: the step pins it", mk(map[int]int{13: 1}, map[int]int{10: 1, 1: 14}, nil), white, 3, 1, "13/10 13/12"},
		{"A pinned man may not move", mk(map[int]int{10: 1, 20: 14}, map[int]int{10: 1, 5: 14}, map[int]int{10: black}), black, 6, 5, "5/11"},
		{"A point with a pinned man is closed to the pinned side", mk(map[int]int{10: 1, 20: 14}, map[int]int{10: 1, 7: 14}, map[int]int{10: black}), black, 3, 2, "7/9"},
		{"The pinning side may add men to its pin", mk(map[int]int{10: 1, 13: 14}, map[int]int{10: 1, 1: 14}, map[int]int{10: black}), white, 3, 3, "10/7 13/10"},
		{"A pinned man of my own closes its point to me", mk(map[int]int{10: 1, 13: 14}, map[int]int{10: 1, 1: 14}, map[int]int{10: white}), white, 3, 1, "13/12"},
		{"Black may land on a single white man and pin it", mk(map[int]int{10: 1, 24: 14}, map[int]int{7: 1, 1: 14}, nil), black, 3, 6, "1/4 1/7 7/10 7/13"},
		{"Both dice must be played when they can: the 1 first, then the 6", mk(map[int]int{8: 1}, map[int]int{2: 2, 15: 13}, nil), white, 6, 1, "8/7"},
		{"Black too must play both dice when it can", mk(map[int]int{23: 2, 20: 13}, map[int]int{17: 1}, nil), black, 6, 1, "17/18"},
		{"When only one of two dice can be played, the larger one", mk(map[int]int{12: 1}, map[int]int{6: 2, 15: 13}, nil), white, 4, 2, "12/8"},
		{"When only the smaller die can be played, it is played", mk(map[int]int{12: 1}, map[int]int{8: 2, 6: 2, 15: 11}, nil), white, 4, 2, "12/10"},
		{"A double: as many of the four steps as can be played", mk(map[int]int{13: 1}, map[int]int{4: 2, 15: 13}, nil), white, 3, 3, "13/10"},
		{"No legal step: the roll is lost", mk(map[int]int{8: 1}, map[int]int{2: 2, 3: 2, 4: 2, 5: 2, 6: 2, 7: 2, 15: 3}, nil), white, 6, 1, ""},
		{"The mother: White's step onto Black's last man on Black's first point pins it", mk(map[int]int{4: 1, 13: 14}, map[int]int{1: 1, 20: 14}, nil), white, 3, 5, "13/10 13/8 4/1"},
		{"Two black men on Black's first point close it: no mother yet", mk(map[int]int{4: 1, 13: 14}, map[int]int{1: 2, 20: 13}, nil), white, 3, 5, "13/10 13/8"},
		{"Black may pin White's mother on White's 24 point", mk(map[int]int{24: 1, 3: 14}, map[int]int{21: 1, 5: 14}, nil), black, 3, 5, "21/24 5/10 5/8"},
		{"Bearing off needs all men in the home board", mk(map[int]int{7: 1, 3: 1}, map[int]int{20: 15}, nil), white, 3, 1, "3/2 7/4 7/6"},
		{"An exact die bears a man off its point", mk(map[int]int{5: 1, 3: 1}, map[int]int{20: 15}, nil), white, 3, 3, "3/off 5/2"},
		{"A larger die bears off from the highest point only", mk(map[int]int{4: 1, 2: 1}, map[int]int{20: 15}, nil), white, 6, 6, "4/off"},
		{"With a man higher up, a larger die moves inside or not at all", mk(map[int]int{6: 1, 2: 1}, map[int]int{20: 15}, nil), white, 5, 4, "6/1 6/2"},
		{"Black bears off upward from its home board, 19 to 24", mk(map[int]int{2: 15}, map[int]int{22: 1, 20: 1}, nil), black, 3, 5, "20/23 20/off 22/off"},
		{"A pinned man of my own in the home board still counts as the highest", mk(map[int]int{5: 1, 3: 1}, map[int]int{5: 1, 20: 14}, map[int]int{5: white}), white, 6, 2, "3/1"},
		{"A man of mine pinned outside the home board stops bearing off", mk(map[int]int{10: 1, 3: 1}, map[int]int{10: 1, 20: 14}, map[int]int{10: white}), white, 3, 3, ""},
		{"A pinned man of the other side in my home board does not stop my bearing off", mk(map[int]int{5: 2, 3: 1}, map[int]int{5: 1, 20: 14}, map[int]int{5: black}), white, 5, 3, "3/off 5/2 5/off"},
		{"Six-six from the start: the men pass the other side's stack", Start(), black, 6, 6, "1/7"},
	}
	for _, c := range cases {
		got, alt := steps(c.p, c.side, c.a, c.b), simple(c.p, c.side, c.a, c.b)
		if got != c.want {
			t.Errorf("%s: engine %q, want %q", c.name, got, c.want)
		}
		if alt != c.want {
			t.Errorf("%s: second rule check %q, want %q", c.name, alt, c.want)
		}
	}
	if len(cases) < 25 {
		t.Fatal("too few cases")
	}
}

// TestRuleEnds: pins, the lifted pin, the mother, both mothers and the end of the game with its count.
func TestRuleEnds(t *testing.T) {
	type endCase struct {
		name  string
		check func(t *testing.T) string
	}
	end := func(p Pos) string {
		o, n := p.End()
		return fmt.Sprintf("%d/%d", o, n)
	}
	cases := []endCase{
		{"There is no hitting: the pinned man stays on its point and on the board", func(t *testing.T) string {
			q := after(t, mk(map[int]int{13: 1}, map[int]int{10: 1, 1: 14}, nil), white, [2]int{13, 10})
			if q.Op[10] != 1 || q.Me[10] != 1 || q.Pin[10] != PinOp || q.Op[0] != 0 {
				return fmt.Sprintf("%v %v %v", q.Op[10], q.Me[10], q.Pin[10])
			}
			return ""
		}},
		{"A pin holds while one pinning man stays", func(t *testing.T) string {
			q := after(t, mk(map[int]int{10: 2, 24: 13}, map[int]int{10: 1, 1: 14}, map[int]int{10: black}), white, [2]int{10, 7})
			if q.Pin[10] != PinOp || steps(q, black, 6, 5) != "1/6 1/7" {
				return steps(q, black, 6, 5)
			}
			return ""
		}},
		{"The last pinning man leaves: the pin lifts and the man moves again", func(t *testing.T) string {
			q := after(t, mk(map[int]int{10: 1, 24: 14}, map[int]int{10: 1, 1: 14}, map[int]int{10: black}), white, [2]int{10, 7})
			if q.Pin[10] != PinNone || !strings.Contains(steps(q, black, 6, 5), "10/16") {
				return steps(q, black, 6, 5)
			}
			return ""
		}},
		{"A lifted pin opens the point to the side that was pinned", func(t *testing.T) string {
			q := after(t, mk(map[int]int{10: 1, 24: 14}, map[int]int{10: 1, 7: 14}, map[int]int{10: black}), white, [2]int{10, 4})
			if !strings.Contains(steps(q, black, 3, 2), "7/10") {
				return steps(q, black, 3, 2)
			}
			return ""
		}},
		{"Pinning Black's mother wins at once, and the game counts double", func(t *testing.T) string {
			return end(after(t, mk(map[int]int{4: 1, 13: 14}, map[int]int{1: 1, 20: 14}, nil), white, [2]int{4, 1}))
		}},
		{"Pinning White's mother wins for Black at once, double", func(t *testing.T) string {
			q := after(t, mk(map[int]int{24: 1, 3: 14}, map[int]int{21: 1, 5: 14}, nil), black, [2]int{21, 24})
			return end(q) // seen from White: lost, double
		}},
		{"My own mother pinned: I have lost, double", func(t *testing.T) string {
			return end(mk(map[int]int{24: 1, 3: 14}, map[int]int{24: 1, 5: 14}, map[int]int{24: white}))
		}},
		{"Both mothers pinned: a draw", func(t *testing.T) string {
			return end(mk(map[int]int{24: 1, 1: 1, 3: 13}, map[int]int{24: 1, 1: 1, 20: 13}, map[int]int{24: white, 1: black}))
		}},
		{"A pinned man that has left the first point is no mother", func(t *testing.T) string {
			return end(mk(map[int]int{23: 1, 3: 14}, map[int]int{23: 1, 5: 14}, map[int]int{23: white}))
		}},
		{"The mother's pin ends the turn: the other die is not played", func(t *testing.T) string {
			p := mk(map[int]int{4: 1, 13: 14}, map[int]int{1: 1, 20: 14}, nil)
			n := 0
			for _, pl := range p.Plays(Turn(3, 5)) {
				if pl.Steps[0] == (Step{4, 1, 3}) {
					n++
					if len(pl.Steps) != 1 || !pl.After.OpMother() {
						return fmt.Sprint(pl.Steps)
					}
				}
			}
			if n != 1 {
				return "no play pins the mother first"
			}
			return ""
		}},
		// The exception: a pinned mother ends the game only when the pinning side has no man left on its own
		// first point, for then its own mother can no longer be pinned.
		{"Black's mother pinned while White still has men on its first point: play goes on", func(t *testing.T) string {
			q := after(t, mk(map[int]int{4: 1, 24: 2, 13: 12}, map[int]int{1: 1, 20: 14}, nil), white, [2]int{4, 1})
			if !q.OpMother() || !q.MotherWaits() {
				return "no waiting mother"
			}
			return end(q)
		}},
		{"A pin on a waiting mother does not end the turn: the other die is played", func(t *testing.T) string {
			p := mk(map[int]int{4: 1, 24: 2, 13: 12}, map[int]int{1: 1, 20: 14}, nil)
			for _, pl := range p.Plays(Turn(3, 5)) {
				if pl.Steps[0] == (Step{4, 1, 3}) && len(pl.Steps) == 2 {
					return ""
				}
			}
			return "no play pins the mother and plays the 5"
		}},
		{"White's last man leaves its first point while Black's mother lies pinned: White wins, double", func(t *testing.T) string {
			return end(after(t, mk(map[int]int{24: 1, 1: 1, 13: 13}, map[int]int{1: 1, 20: 14}, map[int]int{1: black}), white, [2]int{24, 21}))
		}},
		{"White still has a man on its first point after the step: play goes on", func(t *testing.T) string {
			return end(after(t, mk(map[int]int{24: 2, 1: 1, 13: 12}, map[int]int{1: 1, 20: 14}, map[int]int{1: black}), white, [2]int{24, 21}))
		}},
		{"Black pins White's mother while its own lies pinned: a draw", func(t *testing.T) string {
			return end(after(t, mk(map[int]int{24: 1, 1: 1, 13: 13}, map[int]int{1: 1, 21: 1, 20: 13}, map[int]int{1: black}), black, [2]int{21, 24}))
		}},
		{"Black's last man leaves its first point while White's mother lies pinned: Black wins, double", func(t *testing.T) string {
			return end(after(t, mk(map[int]int{24: 1, 3: 14}, map[int]int{24: 1, 1: 1, 20: 13}, map[int]int{24: white}), black, [2]int{1, 4}))
		}},
		{"A pin on a waiting mother cannot lift: the pinning man may only bear off, and no side bears off with men on its first point", func(t *testing.T) string {
			p := mk(map[int]int{24: 1, 1: 1, 2: 13}, map[int]int{1: 1, 20: 14}, map[int]int{1: black})
			for d := int8(1); d <= 6; d++ {
				if _, ok := p.Can(1, d); ok {
					return fmt.Sprintf("the pinning man moves by %d", d)
				}
			}
			return end(p)
		}},
		{"A mother no longer pinned is no end", func(t *testing.T) string {
			return end(mk(map[int]int{24: 1, 2: 1, 13: 13}, map[int]int{1: 1, 20: 14}, nil))
		}},
		{"All men borne off: the game is won, single when the loser bore off one", func(t *testing.T) string {
			return end(after(t, mk(map[int]int{2: 1}, map[int]int{20: 14}, nil), white, [2]int{2, 0}))
		}},
		{"The win counts double when the loser bore off no man", func(t *testing.T) string {
			return end(after(t, mk(map[int]int{2: 1}, map[int]int{20: 15}, nil), white, [2]int{2, 0}))
		}},
		{"The game goes on while both sides have men and no mother is pinned", func(t *testing.T) string {
			return end(Start())
		}},
	}
	want := map[string]string{
		"Pinning Black's mother wins at once, and the game counts double":                                                             "1/2",
		"Pinning White's mother wins for Black at once, double":                                                                       "2/2",
		"My own mother pinned: I have lost, double":                                                                                   "2/2",
		"Both mothers pinned: a draw":                                                                                                 "3/0",
		"Black's mother pinned while White still has men on its first point: play goes on":                                            "0/0",
		"White's last man leaves its first point while Black's mother lies pinned: White wins, double":                                "1/2",
		"White still has a man on its first point after the step: play goes on":                                                       "0/0",
		"Black pins White's mother while its own lies pinned: a draw":                                                                 "3/0",
		"Black's last man leaves its first point while White's mother lies pinned: Black wins, double":                                "2/2",
		"A pin on a waiting mother cannot lift: the pinning man may only bear off, and no side bears off with men on its first point": "0/0",
		"A mother no longer pinned is no end":                                                                                         "0/0",
		"A pinned man that has left the first point is no mother":                                                                     "0/0",
		"All men borne off: the game is won, single when the loser bore off one":                                                      "1/1",
		"The win counts double when the loser bore off no man":                                                                        "1/2",
		"The game goes on while both sides have men and no mother is pinned":                                                          "0/0",
	}
	for _, c := range cases {
		if got := c.check(t); got != want[c.name] {
			t.Errorf("%s: got %q, want %q", c.name, got, want[c.name])
		}
	}
}

// two starts a game for two at one tablet and plays log entries.
func two(t *testing.T, log ...[3]int) *game {
	t.Helper()
	g, err := newGame(json.RawMessage(`{"mode":"two"}`), kit.Rand(1, 2))
	if err != nil {
		t.Fatal(err)
	}
	s := g.(*game)
	for _, e := range log {
		if err := s.do(e); err != nil {
			t.Fatalf("%v: %v", e, err)
		}
	}
	return s
}

func act(g *game, a string) error { return g.Act(json.RawMessage(a)) }

// TestRuleGame: the rules as the game applies them, through its actions.
func TestRuleGame(t *testing.T) {
	type gameCase struct {
		name  string
		check func(t *testing.T) string
	}
	cases := []gameCase{
		{"White begins and first rolls", func(t *testing.T) string {
			g := two(t)
			v := g.View().(view)
			if v.Turn != 0 || !v.Roll || len(v.Moves) != 0 || v.Points[23].N != 15 || v.Points[0].N != 15 || v.Points[0].Who != 1 {
				return fmt.Sprintf("%+v", v)
			}
			return ""
		}},
		{"A move before the roll is refused", func(t *testing.T) string {
			if act(two(t), `{"move":[24,21]}`) == nil {
				return "taken"
			}
			return ""
		}},
		{"A second roll before the men have moved is refused", func(t *testing.T) string {
			g := two(t, [3]int{logRoll, 3, 1})
			if act(g, `{"roll":true}`) == nil {
				return "taken"
			}
			return ""
		}},
		{"A step the dice do not give is refused", func(t *testing.T) string {
			g := two(t, [3]int{logRoll, 3, 1})
			if act(g, `{"move":[24,19]}`) == nil {
				return "taken"
			}
			return ""
		}},
		{"After both dice the turn passes to Black", func(t *testing.T) string {
			g := two(t, [3]int{logRoll, 3, 1}, [3]int{logStep, 24, 21}, [3]int{logStep, 24, 23})
			if g.turn != 1 || len(g.dice) != 0 || g.text != "White played 3 and 1. Now Black." {
				return g.text
			}
			return ""
		}},
		{"Black moves from White's 1 point upward", func(t *testing.T) string {
			g := two(t, [3]int{logRoll, 3, 1}, [3]int{logStep, 24, 21}, [3]int{logStep, 24, 23}, [3]int{logRoll, 5, 2})
			v := g.View().(view)
			want := [][2]int{{1, 6}, {1, 3}}
			if fmt.Sprint(v.Moves) != fmt.Sprint(want) {
				return fmt.Sprint(v.Moves)
			}
			return ""
		}},
		{"A pin shows in the view: Black's man lies under White's", func(t *testing.T) string {
			g := two(t, [3]int{logRoll, 3, 1}, [3]int{logStep, 24, 21}, [3]int{logStep, 21, 20},
				[3]int{logRoll, 6, 5}, [3]int{logStep, 1, 7}, [3]int{logStep, 7, 12},
				[3]int{logRoll, 4, 4}, [3]int{logStep, 24, 20}, [3]int{logStep, 20, 16}, [3]int{logStep, 16, 12})
			v := g.View().(view)
			if p := v.Points[11]; p.Who != 0 || p.N != 1 || p.Pin != 1 || v.Sides[1].Pinned != 1 {
				return fmt.Sprintf("%+v", v.Points[11])
			}
			return ""
		}},
		{"A roll with no legal step passes the turn at once", func(t *testing.T) string {
			// Random games with random steps must lose a roll somewhere; the game says so in its text.
			rnd := kit.Rand(5, 6)
			for n := 0; n < 50; n++ {
				g := two(t)
				for !g.over() {
					if len(g.dice) == 0 {
						before := g.turn
						_ = g.do([3]int{logRoll, rnd.IntN(6) + 1, rnd.IntN(6) + 1})
						if g.turn != before && strings.Contains(g.text, "no move") && len(g.dice) == 0 {
							return ""
						}
						continue
					}
					sts := g.mover().Steps(g.left)
					st := sts[rnd.IntN(len(sts))]
					_ = g.do([3]int{logStep, spot(g.turn, int(st.From)), spot(g.turn, int(st.To))})
				}
			}
			return "no lost roll seen"
		}},
		{"Undo takes back one step and keeps the roll", func(t *testing.T) string {
			g := two(t, [3]int{logRoll, 3, 1}, [3]int{logStep, 24, 21})
			if err := act(g, `{"undo":true}`); err != nil {
				return err.Error()
			}
			if len(g.Log) != 1 || len(g.left) != 2 {
				return fmt.Sprint(g.Log)
			}
			return ""
		}},
		{"Undo before any step is refused", func(t *testing.T) string {
			if act(two(t, [3]int{logRoll, 3, 1}), `{"undo":true}`) == nil {
				return "taken"
			}
			return ""
		}},
		{"The tablet's men are not the person's to move", func(t *testing.T) string {
			g, _ := newGame(json.RawMessage(`{"mode":"tablet","side":"b"}`), kit.Rand(1, 2))
			if act(g.(*game), `{"roll":true}`) == nil {
				return "taken"
			}
			return ""
		}},
		{"Resigning gives the other side a single game", func(t *testing.T) string {
			g := two(t, [3]int{logRoll, 3, 1})
			if err := act(g, `{"resign":true}`); err != nil {
				return err.Error()
			}
			if g.Won != 1 || g.Count != 1 || g.View().(view).Prompt != "White resigned. Black wins." {
				return g.View().(view).Prompt
			}
			return ""
		}},
		{"After the end nothing more is played", func(t *testing.T) string {
			g := two(t, [3]int{logRoll, 3, 1})
			_ = act(g, `{"resign":true}`)
			if act(g, `{"roll":true}`) == nil || act(g, `{"move":[24,21]}`) == nil {
				return "taken"
			}
			return ""
		}},
	}
	for _, c := range cases {
		if got := c.check(t); got != "" {
			t.Errorf("%s: %s", c.name, got)
		}
	}
}
