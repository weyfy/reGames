package xiangqi

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"gamespaper/kit"
)

// set builds a game of two on a board given row by row, row 0 at Black's side (G general, A advisor, E elephant,
// H horse, R chariot, C cannon, S soldier; upper case Red, lower case Black, . empty), with the side to move.
func set(t *testing.T, turn int8, rows ...string) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(`{"mode":"two"}`), kit.Rand(1, 2))
	if err != nil {
		t.Fatal(err)
	}
	s := g.(*state)
	if len(rows) != ranks {
		t.Fatalf("%d rows", len(rows))
	}
	s.p = pos{turn: turn}
	for y, row := range rows {
		if len(row) != files {
			t.Fatalf("row %d: %q", y, row)
		}
		for x := 0; x < files; x++ {
			ch := row[x]
			if ch == '.' {
				continue
			}
			k, ok := letters[ch|0x20]
			if !ok {
				t.Fatalf("row %d: %q", y, row)
			}
			side := black
			if ch < 'a' {
				side = red
			}
			s.p.b[y*files+x] = pieceOf(side, k)
		}
	}
	s.p.rehash()
	s.hist = []uint64{s.p.hash}
	return s
}

func pt(x, y int) int { return y*files + x }

func mvAct(fx, fy, tx, ty int) string {
	return `{"move":[` + strconv.Itoa(pt(fx, fy)) + `,` + strconv.Itoa(pt(tx, ty)) + `]}`
}

// A board with both generals apart and nothing else, to add pieces to.
const (
	top    = "...g....."
	bottom = ".....G..."
	empty9 = "........."
)

func board(rows map[int]string) []string {
	out := []string{top, empty9, empty9, empty9, empty9, empty9, empty9, empty9, empty9, bottom}
	for y, r := range rows {
		out[y] = r
	}
	return out
}

type ruleCase struct {
	name string
	turn int8
	rows []string
	kind string // legal, illegal, count (moves of the piece at from), after (play, then look)
	f, t [2]int // from, to (x, y)
	n    int    // count: the legal moves of the piece
	// after: what the game shows.
	winner int8
	why    string // mate, stuck, chase, repeat, quiet; "" while the game runs
	check  bool
	then   []string // more moves to play first, for after (each "fx fy tx ty")
	calm   int      // after: plies without a capture before the move
}

func ruleCases() []ruleCase {
	R, B := red, black
	return []ruleCase{
		// The general.
		{name: "the general steps forward in the palace", turn: R, rows: board(nil), kind: "legal", f: [2]int{5, 9}, t: [2]int{5, 8}},
		{name: "the general steps sideways in the palace", turn: R, rows: board(nil), kind: "legal", f: [2]int{5, 9}, t: [2]int{4, 9}},
		{name: "the general on the palace edge has three steps", turn: R, rows: board(map[int]string{9: ".........", 8: ".....G..."}), kind: "count", f: [2]int{5, 8}, n: 3},
		{name: "the general does not leave the palace sideways", turn: R, rows: board(map[int]string{9: ".........", 8: ".....G..."}), kind: "illegal", f: [2]int{5, 8}, t: [2]int{6, 8}},
		{name: "the general does not step slanted", turn: R, rows: board(nil), kind: "illegal", f: [2]int{5, 9}, t: [2]int{4, 8}},
		{name: "the general in the middle has four steps, less the one that faces the other general", turn: R, rows: board(map[int]string{9: ".........", 8: "....G...."}), kind: "count", f: [2]int{4, 8}, n: 3},
		// The advisor.
		{name: "the advisor steps slanted in the palace", turn: R, rows: board(map[int]string{9: "...A.G..."}), kind: "legal", f: [2]int{3, 9}, t: [2]int{4, 8}},
		{name: "the advisor does not step straight", turn: R, rows: board(map[int]string{9: "...A.G..."}), kind: "illegal", f: [2]int{3, 9}, t: [2]int{3, 8}},
		{name: "the advisor does not leave the palace", turn: R, rows: board(map[int]string{7: "...A....."}), kind: "illegal", f: [2]int{3, 7}, t: [2]int{2, 6}},
		{name: "the advisor on a corner has one step", turn: R, rows: board(map[int]string{7: "...A....."}), kind: "count", f: [2]int{3, 7}, n: 1},
		{name: "the advisor in the middle has four steps, less the one its general stands on", turn: R, rows: board(map[int]string{8: "....A...."}), kind: "count", f: [2]int{4, 8}, n: 3},
		// The elephant.
		{name: "the elephant goes two points slanted", turn: R, rows: board(map[int]string{9: "..E..G..."}), kind: "legal", f: [2]int{2, 9}, t: [2]int{4, 7}},
		{name: "a piece on the eye blocks the elephant", turn: R, rows: board(map[int]string{9: "..E..G...", 8: "...s....."}), kind: "illegal", f: [2]int{2, 9}, t: [2]int{4, 7}},
		{name: "the elephant does not go one point", turn: R, rows: board(map[int]string{9: "..E..G..."}), kind: "illegal", f: [2]int{2, 9}, t: [2]int{3, 8}},
		{name: "the red elephant does not cross the river", turn: R, rows: board(map[int]string{5: "..E......"}), kind: "illegal", f: [2]int{2, 5}, t: [2]int{4, 3}},
		{name: "the red elephant at the river has two moves back", turn: R, rows: board(map[int]string{5: "..E......"}), kind: "count", f: [2]int{2, 5}, n: 2},
		{name: "the black elephant does not cross the river", turn: B, rows: board(map[int]string{4: "..e......"}), kind: "illegal", f: [2]int{2, 4}, t: [2]int{4, 6}},
		{name: "the elephant in the middle of its half has four moves", turn: R, rows: board(map[int]string{7: "....E...."}), kind: "count", f: [2]int{4, 7}, n: 4},
		// The horse.
		{name: "the horse steps straight, then slanted", turn: R, rows: board(map[int]string{9: ".H...G..."}), kind: "legal", f: [2]int{1, 9}, t: [2]int{2, 7}},
		{name: "a piece next to the horse blocks that way", turn: R, rows: board(map[int]string{9: ".H...G...", 8: ".S......."}), kind: "illegal", f: [2]int{1, 9}, t: [2]int{2, 7}},
		{name: "a foe next to the horse blocks too", turn: R, rows: board(map[int]string{9: ".H...G...", 8: ".s......."}), kind: "illegal", f: [2]int{1, 9}, t: [2]int{0, 7}},
		{name: "a block on one side leaves the other way open", turn: R, rows: board(map[int]string{9: ".HE..G...", 8: "........."}), kind: "legal", f: [2]int{1, 9}, t: [2]int{2, 7}},
		{name: "the blocked side is closed", turn: R, rows: board(map[int]string{9: ".HE..G..."}), kind: "illegal", f: [2]int{1, 9}, t: [2]int{3, 8}},
		{name: "a free horse in the open has eight moves", turn: R, rows: board(map[int]string{4: "....H...."}), kind: "count", f: [2]int{4, 4}, n: 8},
		{name: "the horse takes a foe", turn: R, rows: board(map[int]string{4: "....H....", 2: ".....r..."}), kind: "legal", f: [2]int{4, 4}, t: [2]int{5, 2}},
		// The chariot.
		{name: "the chariot goes any distance straight", turn: R, rows: board(map[int]string{9: "R....G..."}), kind: "legal", f: [2]int{0, 9}, t: [2]int{0, 1}},
		{name: "the chariot does not jump", turn: R, rows: board(map[int]string{9: "R....G...", 6: "S........"}), kind: "illegal", f: [2]int{0, 9}, t: [2]int{0, 5}},
		{name: "the chariot takes the first foe in line", turn: R, rows: board(map[int]string{9: "R....G...", 6: "s........"}), kind: "legal", f: [2]int{0, 9}, t: [2]int{0, 6}},
		{name: "the chariot does not take its own piece", turn: R, rows: board(map[int]string{9: "R....G...", 6: "S........"}), kind: "illegal", f: [2]int{0, 9}, t: [2]int{0, 6}},
		// The cannon.
		{name: "the cannon moves like the chariot", turn: R, rows: board(map[int]string{7: ".C......."}), kind: "legal", f: [2]int{1, 7}, t: [2]int{1, 2}},
		{name: "the cannon does not take without a screen", turn: R, rows: board(map[int]string{7: ".C.......", 6: ".s......."}), kind: "illegal", f: [2]int{1, 7}, t: [2]int{1, 6}},
		{name: "the cannon takes over one screen", turn: R, rows: board(map[int]string{7: ".C.......", 5: ".S.......", 2: ".r......."}), kind: "legal", f: [2]int{1, 7}, t: [2]int{1, 2}},
		{name: "the cannon does not take over two screens", turn: R, rows: board(map[int]string{7: ".C.......", 5: ".S.......", 4: ".s.......", 2: ".r......."}), kind: "illegal", f: [2]int{1, 7}, t: [2]int{1, 2}},
		{name: "the cannon does not land on an empty point after a screen", turn: R, rows: board(map[int]string{7: ".C.......", 5: ".S......."}), kind: "illegal", f: [2]int{1, 7}, t: [2]int{1, 4}},
		{name: "the cannon does not take its own piece", turn: R, rows: board(map[int]string{7: ".C.......", 5: ".S.......", 2: ".S......."}), kind: "illegal", f: [2]int{1, 7}, t: [2]int{1, 2}},
		// The soldier.
		{name: "the red soldier steps forward", turn: R, rows: board(map[int]string{6: "S........"}), kind: "legal", f: [2]int{0, 6}, t: [2]int{0, 5}},
		{name: "the soldier does not step sideways before the river", turn: R, rows: board(map[int]string{6: "S........"}), kind: "illegal", f: [2]int{0, 6}, t: [2]int{1, 6}},
		{name: "the soldier does not step back", turn: R, rows: board(map[int]string{6: "S........"}), kind: "illegal", f: [2]int{0, 6}, t: [2]int{0, 7}},
		{name: "after the river the soldier steps sideways", turn: R, rows: board(map[int]string{4: "....S...."}), kind: "legal", f: [2]int{4, 4}, t: [2]int{3, 4}},
		{name: "after the river the soldier has three steps", turn: R, rows: board(map[int]string{4: "....S...."}), kind: "count", f: [2]int{4, 4}, n: 3},
		{name: "after the river the soldier still does not step back", turn: R, rows: board(map[int]string{4: "....S...."}), kind: "illegal", f: [2]int{4, 4}, t: [2]int{4, 5}},
		{name: "the black soldier steps down the board", turn: B, rows: board(map[int]string{3: "s........"}), kind: "legal", f: [2]int{0, 3}, t: [2]int{0, 4}},
		{name: "the black soldier does not step up", turn: B, rows: board(map[int]string{3: "s........"}), kind: "illegal", f: [2]int{0, 3}, t: [2]int{0, 2}},
		{name: "a soldier on the last row steps only sideways", turn: R, rows: board(map[int]string{0: "S..g....."}), kind: "count", f: [2]int{0, 0}, n: 1},
		// The generals may not face each other.
		{name: "the general does not step onto the other's open file", turn: R, rows: board(map[int]string{0: "....g....", 9: "...G....."}), kind: "illegal", f: [2]int{3, 9}, t: [2]int{4, 9}},
		{name: "the last piece between the generals stays on the file", turn: R, rows: board(map[int]string{0: "....g....", 5: "....R....", 9: "....G...."}), kind: "illegal", f: [2]int{4, 5}, t: [2]int{3, 5}},
		{name: "the last piece between the generals moves along the file", turn: R, rows: board(map[int]string{0: "....g....", 5: "....R....", 9: "....G...."}), kind: "legal", f: [2]int{4, 5}, t: [2]int{4, 3}},
		{name: "with two pieces between, one may leave the file", turn: R, rows: board(map[int]string{0: "....g....", 3: "....s....", 5: "....R....", 9: "....G...."}), kind: "legal", f: [2]int{4, 5}, t: [2]int{3, 5}},
		// Check.
		{name: "a pinned chariot may not leave the line", turn: R, rows: board(map[int]string{2: ".....r...", 7: ".....R..."}), kind: "illegal", f: [2]int{5, 7}, t: [2]int{2, 7}},
		{name: "in check, a move that does not answer it is refused", turn: R, rows: board(map[int]string{2: ".....r...", 6: "S........"}), kind: "illegal", f: [2]int{0, 6}, t: [2]int{0, 5}},
		{name: "in check, the general steps away", turn: R, rows: board(map[int]string{2: ".....r..."}), kind: "legal", f: [2]int{5, 9}, t: [2]int{4, 9}},
		{name: "the general does not take a guarded piece", turn: R, rows: board(map[int]string{8: ".....r...", 3: ".....r..."}), kind: "illegal", f: [2]int{5, 9}, t: [2]int{5, 8}},
		{name: "a horse two points from the general gives check", turn: R, rows: board(map[int]string{4: ".....H..."}), kind: "after", f: [2]int{5, 4}, t: [2]int{4, 2}, check: true},
		{name: "a blocked horse gives no check", turn: R, rows: board(map[int]string{4: ".....H...", 1: "....a...."}), kind: "after", f: [2]int{5, 4}, t: [2]int{4, 2}, check: false},
		{name: "a cannon behind a screen gives check", turn: R, rows: board(map[int]string{4: "...S.....", 7: "C........"}), kind: "after", f: [2]int{0, 7}, t: [2]int{3, 7}, check: true},
		{name: "a cannon with no screen gives no check", turn: R, rows: board(map[int]string{7: "C........"}), kind: "after", f: [2]int{0, 7}, t: [2]int{3, 7}, check: false},
		{name: "a soldier at the side gives check", turn: R, rows: board(map[int]string{0: "...g.....", 1: "....S...."}), kind: "after", f: [2]int{4, 1}, t: [2]int{4, 0}, check: true},
		// The end.
		{name: "mate: two chariots on the rows", turn: R, rows: []string{"....g....", "R........", empty9, empty9, empty9, "........R", empty9, empty9, empty9, ".....G..."},
			kind: "after", f: [2]int{8, 5}, t: [2]int{8, 0}, winner: R, why: "mate", check: true},
		{name: "no move without check loses too", turn: R, rows: []string{"....g....", "R........", empty9, empty9, empty9, "........R", empty9, empty9, empty9, "...G....."},
			kind: "after", f: [2]int{8, 5}, t: [2]int{5, 5}, winner: R, why: "stuck"},
		{name: "checking through a repeat loses", turn: R, rows: []string{"....g....", "........R", empty9, empty9, empty9, empty9, empty9, empty9, empty9, "...G....."},
			kind: "after", then: []string{"8 1 8 0", "4 0 4 1", "8 0 8 1", "4 1 4 0", "8 1 8 0", "4 0 4 1", "8 0 8 1"}, f: [2]int{4, 1}, t: [2]int{4, 0}, winner: B, why: "chase"},
		// The usual way in: the first check comes from outside the loop, so the checker's own move makes the third time.
		{name: "checking through a repeat loses, the checker's move makes the third time", turn: R, rows: []string{"....g....", empty9, "........R", empty9, empty9, empty9, empty9, empty9, empty9, "...G....."},
			kind: "after", then: []string{"8 2 8 0", "4 0 4 1", "8 0 8 1", "4 1 4 0", "8 1 8 0", "4 0 4 1", "8 0 8 1", "4 1 4 0"}, f: [2]int{8, 1}, t: [2]int{8, 0}, winner: B, why: "chase", check: true},
		{name: "a repeat without checks is a draw", turn: R, rows: []string{"...g....r", empty9, empty9, empty9, empty9, empty9, empty9, empty9, empty9, "R....G..."},
			kind: "after", then: []string{"0 9 0 8", "8 0 8 1", "0 8 0 9", "8 1 8 0", "0 9 0 8", "8 0 8 1", "0 8 0 9"}, f: [2]int{8, 1}, t: [2]int{8, 0}, why: "repeat"},
		{name: "a position twice is no end", turn: R, rows: []string{"...g....r", empty9, empty9, empty9, empty9, empty9, empty9, empty9, empty9, "R....G..."},
			kind: "after", then: []string{"0 9 0 8", "8 0 8 1", "0 8 0 9"}, f: [2]int{8, 1}, t: [2]int{8, 0}},
		{name: "sixty moves each without a capture is a draw", turn: R, rows: board(map[int]string{9: "R....G..."}), kind: "after", calm: 119, f: [2]int{0, 9}, t: [2]int{0, 8}, why: "quiet"},
		{name: "a capture starts the count again", turn: R, rows: board(map[int]string{9: "R....G...", 4: "s........"}), kind: "after", calm: 119, f: [2]int{0, 9}, t: [2]int{0, 4}},
	}
}

// The rules, case by case.
func TestRuleTable(t *testing.T) {
	cases := ruleCases()
	if len(cases) < 50 {
		t.Fatalf("%d cases, want at least 50", len(cases))
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := set(t, c.turn, c.rows...)
			a := mvAct(c.f[0], c.f[1], c.t[0], c.t[1])
			switch c.kind {
			case "legal":
				if err := g.Act(json.RawMessage(a)); err != nil {
					t.Fatalf("refused: %v\n%s", err, g.rowsText())
				}
			case "illegal":
				before, _ := g.Save()
				if err := g.Act(json.RawMessage(a)); err == nil {
					t.Fatalf("taken\n%s", g.rowsText())
				}
				if after, _ := g.Save(); string(after) != string(before) {
					t.Fatal("a refused move changed the game")
				}
			case "count":
				n := 0
				for _, m := range g.View().(view).Moves {
					if m[0] == pt(c.f[0], c.f[1]) {
						n++
					}
				}
				if n != c.n {
					t.Fatalf("%d moves, want %d\n%s", n, c.n, g.rowsText())
				}
			case "after":
				for _, s := range c.then {
					var fx, fy, tx, ty int
					if _, err := sscan(s, &fx, &fy, &tx, &ty); err != nil {
						t.Fatal(err)
					}
					if err := g.Act(json.RawMessage(mvAct(fx, fy, tx, ty))); err != nil {
						t.Fatalf("%s: %v", s, err)
					}
					if g.over() {
						t.Fatalf("over after %s: %s", s, g.status())
					}
				}
				g.calm = c.calm
				if err := g.Act(json.RawMessage(a)); err != nil {
					t.Fatalf("refused: %v\n%s", err, g.rowsText())
				}
				v := g.View().(view)
				if v.Winner != c.winner || v.Why != c.why {
					t.Fatalf("winner %d why %q, want %d %q: %s", v.Winner, v.Why, c.winner, c.why, v.Status)
				}
				if (v.Check >= 0) != c.check || strings.HasPrefix(v.Status, "Check.") != (c.check && !v.Over) {
					t.Fatalf("check %d, want %v: %s", v.Check, c.check, v.Status)
				}
			default:
				t.Fatalf("kind %q", c.kind)
			}
		})
	}
}

func sscan(s string, xs ...*int) (int, error) {
	f := strings.Fields(s)
	if len(f) != len(xs) {
		return 0, kit.Errorf("bad line %q", s)
	}
	for i, w := range f {
		n, err := strconv.Atoi(w)
		if err != nil {
			return i, err
		}
		*xs[i] = n
	}
	return len(f), nil
}

// rowsText draws the board for a failing test.
func (g *state) rowsText() string {
	var b strings.Builder
	for y := 0; y < ranks; y++ {
		for x := 0; x < files; x++ {
			c := g.p.b[y*files+x]
			ch := byte('.')
			if c != 0 {
				ch = "?gaehrcs"[kindOf(c)]
				if sideOf(c) == red {
					ch -= 0x20
				}
			}
			b.WriteByte(ch)
		}
		b.WriteByte('\n')
	}
	return b.String()
}
