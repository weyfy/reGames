package tafl

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"gamespaper/kit"
)

// set builds a game of two on a board given row by row (A attacker, D defender, K king, . empty), with side to move.
func set(t *testing.T, n int, turn int8, rows ...string) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(`{"mode":"two","size":`+strconv.Itoa(n)+`}`), kit.Rand(1, 2))
	if err != nil {
		t.Fatal(err)
	}
	s := g.(*state)
	s.p = pos{n: int8(n), turn: turn, king: -1}
	if len(rows) != n {
		t.Fatalf("%d rows for a board of %d", len(rows), n)
	}
	for y, row := range rows {
		if len(row) != n {
			t.Fatalf("row %d: %q", y, row)
		}
		for x, ch := range row {
			q := y*n + x
			switch ch {
			case 'A':
				s.p.b[q] = att
			case 'D':
				s.p.b[q] = def
			case 'K':
				s.p.b[q] = king
				s.p.king = int8(q)
			}
		}
	}
	s.seen = map[pos]int{s.p: 1}
	return s
}

// rows writes the board back row by row.
func (g *state) rows() []string {
	n := int(g.p.n)
	out := make([]string, n)
	for y := 0; y < n; y++ {
		var b strings.Builder
		for x := 0; x < n; x++ {
			b.WriteByte(".ADK"[g.p.b[y*n+x]])
		}
		out[y] = b.String()
	}
	return out
}

func mvAct(n int, fx, fy, tx, ty int) string {
	return `{"move":[` + strconv.Itoa(fy*n+fx) + `,` + strconv.Itoa(ty*n+tx) + `]}`
}

// TestRuleTable: each rule of rules.md in its own words, as a position, a move [from x, y, to x, y] (row 0 at the
// top), and what must follow: the board after the move (nil: the move is refused), the winner and why.
func TestRuleTable(t *testing.T) {
	cases := []struct {
		rule  string
		n     int
		turn  int8
		rows  []string
		move  [4]int
		after []string
		win   int8
		why   string
	}{
		{"A piece moves in a straight line over empty squares.", 7, attackers,
			[]string{"...A...", ".......", ".......", "...K...", ".......", ".......", ".....D."},
			[4]int{3, 0, 5, 0}, []string{".....A.", ".......", ".......", "...K...", ".......", ".......", ".....D."}, 0, ""},
		{"A piece moves down as well as across.", 7, attackers,
			[]string{"...A...", ".......", ".......", ".......", ".K.....", ".......", ".....D."},
			[4]int{3, 0, 3, 2}, []string{".......", ".......", "...A...", ".......", ".K.....", ".......", ".....D."}, 0, ""},
		{"It may not jump.", 7, attackers,
			[]string{"...A...", "...D...", ".......", ".......", ".K.....", ".......", "......."},
			[4]int{3, 0, 3, 2}, nil, 0, ""},
		{"It may not move on a slant.", 7, attackers,
			[]string{"...A...", ".......", ".......", ".......", ".K.....", ".......", ".....D."},
			[4]int{3, 0, 4, 1}, nil, 0, ""},
		{"It may not stop on another piece.", 7, attackers,
			[]string{"...A.D.", ".......", ".......", ".......", ".K.....", ".......", "......."},
			[4]int{3, 0, 5, 0}, nil, 0, ""},
		{"The attackers may not move a defender.", 7, attackers,
			[]string{"...A.D.", ".......", ".......", ".......", ".K.....", ".......", "......."},
			[4]int{5, 0, 5, 2}, nil, 0, ""},
		{"The defenders may not move an attacker.", 7, defenders,
			[]string{"...A.D.", ".......", ".......", ".......", ".K.....", ".......", "......."},
			[4]int{3, 0, 3, 2}, nil, 0, ""},
		{"Only the king may stop on the middle square.", 7, defenders,
			[]string{".......", ".......", ".......", "D......", ".......", ".K.....", ".A....."},
			[4]int{0, 3, 3, 3}, nil, 0, ""},
		{"On the large board too, only the king may stop on the middle square.", 9, defenders,
			[]string{".........", ".........", ".........", ".........", "D........", ".........", "..K......", ".........", ".A......."},
			[4]int{0, 4, 4, 4}, nil, 0, ""},
		{"Only the king may stop in a corner of the small board.", 7, attackers,
			[]string{"...A...", ".......", ".......", ".......", ".K.....", ".......", ".....D."},
			[4]int{3, 0, 0, 0}, nil, 0, ""},
		{"Others may pass the empty middle square.", 7, attackers,
			[]string{".......", ".......", ".......", "A......", ".......", ".K.....", ".....D."},
			[4]int{0, 3, 5, 3}, []string{".......", ".......", ".......", ".....A.", ".......", ".K.....", ".....D."}, 0, ""},
		{"The king may stop on the middle square.", 7, defenders,
			[]string{".......", ".......", ".......", "K......", ".......", ".......", ".A....."},
			[4]int{0, 3, 3, 3}, []string{".......", ".......", ".......", "...K...", ".......", ".......", ".A....."}, 0, ""},
		{"The king wins in a corner on the small board.", 7, defenders,
			[]string{".......", ".......", ".......", "K.....A", ".......", ".......", ".A....."},
			[4]int{0, 3, 0, 0}, []string{"K......", ".......", ".......", "......A", ".......", ".......", ".A....."}, defenders, "escaped"},
		{"An edge square that is not a corner does not win on the small board.", 7, defenders,
			[]string{".......", ".......", ".......", ".K....A", ".......", ".......", ".A....."},
			[4]int{1, 3, 0, 3}, []string{".......", ".......", ".......", "K.....A", ".......", ".......", ".A....."}, 0, ""},
		{"The king wins at any edge square on the large board.", 9, defenders,
			[]string{".........", ".........", "A........", ".........", "..K......", ".........", ".........", ".........", "........A"},
			[4]int{2, 4, 2, 0}, []string{"..K......", ".........", "A........", ".........", ".........", ".........", ".........", ".........", "........A"}, defenders, "escaped"},
		{"On the large board an attacker may stop in a corner.", 9, attackers,
			[]string{"...A.....", ".........", ".........", ".........", "..K......", ".........", ".........", ".........", "D........"},
			[4]int{3, 0, 0, 0}, []string{"A........", ".........", ".........", ".........", "..K......", ".........", ".........", ".........", "D........"}, 0, ""},
		{"A defender between two attackers is taken.", 7, attackers,
			[]string{".......", ".A.....", ".D.....", "......A", "...K...", ".......", "......."},
			[4]int{6, 3, 1, 3}, []string{".......", ".A.....", ".......", ".A.....", "...K...", ".......", "......."}, 0, ""},
		{"An attacker between two defenders is taken.", 7, defenders,
			[]string{".......", ".D.....", ".A.....", "......D", "....K..", ".......", "A......"},
			[4]int{6, 3, 1, 3}, []string{".......", ".D.....", ".......", ".D.....", "....K..", ".......", "A......"}, 0, ""},
		{"Pieces on a slant take nothing.", 7, attackers,
			[]string{".......", "A......", ".D.....", "......A", "...K...", ".......", "......."},
			[4]int{6, 3, 2, 3}, []string{".......", "A......", ".D.....", "..A....", "...K...", ".......", "......."}, 0, ""},
		{"Moving between two foes is safe.", 7, defenders,
			[]string{".......", ".A.....", "......D", ".A.....", "....K..", ".......", "A......"},
			[4]int{6, 2, 1, 2}, []string{".......", ".A.....", ".D.....", ".A.....", "....K..", ".......", "A......"}, 0, ""},
		{"An attacker may move between two defenders too.", 7, attackers,
			[]string{".......", ".D.....", "......A", ".D.....", ".......", ".....K.", "......."},
			[4]int{6, 2, 1, 2}, []string{".......", ".D.....", ".A.....", ".D.....", ".......", ".....K.", "......."}, 0, ""},
		{"One move may take two foes.", 7, attackers,
			[]string{"..A....", "..D....", "AD....A", ".......", ".......", "....K..", "......."},
			[4]int{6, 2, 2, 2}, []string{"..A....", ".......", "A.A....", ".......", ".......", "....K..", "......."}, 0, ""},
		{"The king helps to take an attacker.", 7, defenders,
			[]string{".......", ".K.....", ".A.....", "......D", ".......", ".......", "A......"},
			[4]int{6, 3, 1, 3}, []string{".......", ".K.....", ".......", ".D.....", ".......", ".......", "A......"}, 0, ""},
		{"The king himself takes an attacker.", 7, defenders,
			[]string{".......", ".D.....", ".A.....", "......K", ".......", ".......", "A......"},
			[4]int{6, 3, 1, 3}, []string{".......", ".D.....", ".......", ".K.....", ".......", ".......", "A......"}, 0, ""},
		{"On the large board the king does not help to take.", 9, defenders,
			[]string{".........", ".K.......", ".A.......", "........D", ".........", ".........", ".........", ".........", "A........"},
			[4]int{8, 3, 1, 3}, []string{".........", ".K.......", ".A.......", ".D.......", ".........", ".........", ".........", ".........", "A........"}, 0, ""},
		{"On the large board the king himself takes nothing.", 9, defenders,
			[]string{".........", ".D.......", ".A.......", "........K", ".........", ".........", ".........", ".........", "A........"},
			[4]int{8, 3, 1, 3}, []string{".........", ".D.......", ".A.......", ".K.......", ".........", ".........", ".........", ".........", "A........"}, 0, ""},
		{"The empty middle square works as a foe of an attacker next to it.", 7, defenders,
			[]string{".......", "......D", "...A...", ".......", ".......", "K......", ".....A."},
			[4]int{6, 1, 3, 1}, []string{".......", "...D...", ".......", ".......", ".......", "K......", ".....A."}, 0, ""},
		{"The empty middle square works as a foe of a defender next to it.", 7, attackers,
			[]string{".......", ".......", ".......", "..D....", ".......", ".....K.", ".A....."},
			[4]int{1, 6, 1, 3}, []string{".......", ".......", ".......", ".A.....", ".......", ".....K.", "......."}, 0, ""},
		{"On the large board the empty middle square works as a foe as well.", 9, defenders,
			[]string{".........", ".........", "........D", "....A....", ".........", ".........", "..K......", ".........", "A........"},
			[4]int{8, 2, 4, 2}, []string{".........", ".........", "....D....", ".........", ".........", ".........", "..K......", ".........", "A........"}, 0, ""},
		{"A corner of the small board works as a foe of an attacker next to it.", 7, defenders,
			[]string{".A.....", ".......", ".......", "...K...", ".......", "..D....", ".A....."},
			[4]int{2, 5, 2, 0}, []string{"..D....", ".......", ".......", "...K...", ".......", ".......", ".A....."}, 0, ""},
		{"A corner of the large board is no foe.", 9, defenders,
			[]string{".A.......", ".........", ".........", ".........", "....K....", "..D......", ".........", ".........", "........."},
			[4]int{2, 5, 2, 0}, []string{".AD......", ".........", ".........", ".........", "....K....", ".........", ".........", ".........", "........."}, 0, ""},
		{"Small board: two attackers take the king, like any piece.", 7, attackers,
			[]string{".......", ".A.....", ".K.....", "......A", ".......", ".......", ".....D."},
			[4]int{6, 3, 1, 3}, []string{".......", ".A.....", ".......", ".A.....", ".......", ".......", ".....D."}, attackers, "taken"},
		{"Small board: an attacker and a corner take the king.", 7, attackers,
			[]string{".K.....", ".......", ".......", "..A....", ".......", ".......", ".....D."},
			[4]int{2, 3, 2, 0}, []string{"..A....", ".......", ".......", ".......", ".......", ".......", ".....D."}, attackers, "taken"},
		{"Small board: the king on the middle square falls to two attackers in a line.", 7, attackers,
			[]string{".......", ".......", "...A...", "...K...", ".....A.", ".......", ".....D."},
			[4]int{5, 4, 3, 4}, []string{".......", ".......", "...A...", ".......", "...A...", ".......", ".....D."}, attackers, "taken"},
		{"Large board: the king on the middle square stands with three attackers round him.", 9, attackers,
			[]string{".........", ".........", ".........", "....A....", "...AK....", "........A", ".........", ".........", "D........"},
			[4]int{8, 5, 4, 5}, []string{".........", ".........", ".........", "....A....", "...AK....", "....A....", ".........", ".........", "D........"}, 0, ""},
		{"Large board: the king on the middle square falls to four attackers.", 9, attackers,
			[]string{".........", ".........", ".........", "....A....", "...AK....", "....A....", ".........", ".........", "D....A..."},
			[4]int{5, 8, 5, 4}, []string{".........", ".........", ".........", "....A....", "...A.A...", "....A....", ".........", ".........", "D........"}, attackers, "taken"},
		{"Large board: next to the middle square, three attackers and the middle square take the king.", 9, attackers,
			[]string{".........", ".........", "....A....", "...AK...A", ".........", ".........", ".........", ".........", "D........"},
			[4]int{8, 3, 5, 3}, []string{".........", ".........", "....A....", "...A.A...", ".........", ".........", ".........", ".........", "D........"}, attackers, "taken"},
		{"Large board: next to the middle square, two attackers in a line do not take the king.", 9, attackers,
			[]string{".........", ".........", ".........", "...AK...A", ".........", ".........", ".........", ".........", "D........"},
			[4]int{8, 3, 5, 3}, []string{".........", ".........", ".........", "...AKA...", ".........", ".........", ".........", ".........", "D........"}, 0, ""},
		{"Large board: elsewhere two attackers take the king.", 9, attackers,
			[]string{".........", ".A.......", ".K.......", ".......A.", ".........", ".........", "......D..", ".........", "........."},
			[4]int{7, 3, 1, 3}, []string{".........", ".A.......", ".........", ".A.......", ".........", ".........", "......D..", ".........", "........."}, attackers, "taken"},
		{"A side that cannot move loses.", 7, defenders,
			[]string{".......", "AD.....", "D......", ".......", "....K..", ".......", "......."},
			[4]int{4, 4, 4, 5}, []string{".......", "AD.....", "D......", ".......", ".......", "....K..", "......."}, defenders, "stuck"},
		{"A side with no piece left loses.", 7, defenders,
			[]string{".......", ".D.....", ".A.....", "......D", ".......", ".....K.", "......."},
			[4]int{6, 3, 1, 3}, []string{".......", ".D.....", ".......", ".D.....", ".......", ".....K.", "......."}, defenders, "stuck"},
	}
	if len(cases) < 30 {
		t.Fatalf("only %d cases", len(cases))
	}
	for _, c := range cases {
		t.Run(c.rule, func(t *testing.T) {
			g := set(t, c.n, c.turn, c.rows...)
			a := mvAct(c.n, c.move[0], c.move[1], c.move[2], c.move[3])
			before, _ := g.Save()
			err := g.Act(json.RawMessage(a))
			if c.after == nil {
				if err == nil {
					t.Fatalf("the move was taken: %q", g.rows())
				}
				if after, _ := g.Save(); string(after) != string(before) {
					t.Fatal("a refused move changed the game")
				}
				return
			}
			if err != nil {
				t.Fatalf("refused: %v", err)
			}
			if got := g.rows(); strings.Join(got, "/") != strings.Join(c.after, "/") {
				t.Fatalf("board\n got %q\nwant %q", got, c.after)
			}
			if g.win != c.win || g.why != c.why {
				t.Fatalf("winner %d (%s), want %d (%s)", g.win, g.why, c.win, c.why)
			}
		})
	}
}
