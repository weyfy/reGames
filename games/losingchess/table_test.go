package losingchess

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"

	"gamespaper/kit"
)

// at builds a position for a case; it fails the test on a bad board.
func at(t *testing.T, white bool, ep string, r ...string) pos {
	t.Helper()
	p, err := parse(rows(r...), white, ep)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// gameAt is a game of two players that starts from p (the tests' way to reach an end quickly).
func gameAt(p pos) *game {
	return &game{saved: saved{Mode: "two", Level: 2}, pos: []pos{p}, keys: []string{p.key()}, rnd: kit.Rand(1, 2)}
}

func moveList(p pos) []string { return engineList(p) }

// The rule table: one line per rule of rules.md, on positions set for it.
func TestRuleTable(t *testing.T) {
	type check struct {
		name  string
		white bool
		ep    string
		board []string
		exact []string // the legal moves, all of them
		has   []string // moves that must be legal
		not   []string // moves that must not be legal
		count int      // the number of legal moves (0: not checked)
	}
	empty := "........"
	cases := []check{
		// The start and the moves of chess.
		{name: "the start has the 20 moves of chess", white: true, ep: "-", board: []string{"rnbqkbnr", "pppppppp", empty, empty, empty, empty, "PPPPPPPP", "RNBQKBNR"}, count: 20, has: []string{"e2e4", "g1f3", "b1c3"}},
		{name: "black's 20 moves after e2e3", white: false, ep: "-", board: []string{"rnbqkbnr", "pppppppp", empty, empty, empty, "....P...", "PPPP.PPP", "RNBQKBNR"}, count: 20},
		// A capture is compulsory.
		{name: "one capture: it is the only move", white: true, ep: "-", board: []string{"....k...", empty, empty, "...p....", "....P...", empty, empty, "....K..."}, exact: []string{"e4d5"}},
		{name: "a capture is compulsory for black too", white: false, ep: "-", board: []string{"....k...", empty, empty, "...p....", "....P...", empty, empty, "....K..."}, exact: []string{"d5e4"}},
		{name: "two captures: a free choice between them", white: true, ep: "-", board: []string{"....k...", empty, empty, "...p.p..", "....P...", empty, empty, "....K..."}, exact: []string{"e4d5", "e4f5"}},
		{name: "captures by different pieces: all of them, no quiet move", white: true, ep: "-", board: []string{"....k...", empty, "..q.....", "...p....", "....P...", empty, empty, "..R.K..."}, exact: []string{"c1c6", "e4d5"}},
		{name: "no rule of the most: a single capture beside a double chance", white: true, ep: "-", board: []string{"....k...", "........", "..n.n...", empty, "...N....", empty, empty, "....K..."}, exact: []string{"d4c6", "d4e6"}},
		{name: "a capture that gives a piece away is still a free choice", white: true, ep: "-", board: []string{"...rk...", empty, empty, "...p....", empty, empty, empty, "...QK..."}, exact: []string{"d1d5"}},
		{name: "a queen's long capture", white: true, ep: "-", board: []string{"...k...n", empty, empty, empty, empty, empty, empty, "Q...K..."}, exact: []string{"a1h8"}},
		{name: "a blocked slider has no capture through a piece", white: true, ep: "-", board: []string{"...k...n", empty, empty, empty, "...P....", empty, empty, "Q...K..."}, not: []string{"a1h8"}},
		// The king is an ordinary piece.
		{name: "the king can be taken", white: true, ep: "-", board: []string{"....k...", empty, empty, empty, empty, empty, empty, "....R..."}, exact: []string{"e1e8"}},
		{name: "the king takes like any piece", white: false, ep: "-", board: []string{empty, empty, empty, empty, empty, empty, "...k....", "...R...."}, exact: []string{"d2d1"}},
		{name: "the king may step next to an attacker: no check", white: true, ep: "-", board: []string{"....r...", empty, empty, empty, empty, empty, empty, ".K......"}, has: []string{"b1a1", "b1a2", "b1b2", "b1c2", "b1c1"}, count: 5},
		{name: "a piece in front of its king may move away (no pin)", white: true, ep: "-", board: []string{"....r...", empty, empty, empty, empty, empty, "....B...", "....K..."}, has: []string{"e2d3", "e2f3"}},
		{name: "a side without a king plays on", white: true, ep: "-", board: []string{"...q....", empty, empty, empty, empty, empty, "P.......", "........"}, exact: []string{"a2a3", "a2a4"}},
		{name: "a side with two kings moves both", white: true, ep: "-", board: []string{"k.......", empty, empty, empty, empty, empty, empty, "K......K"}, count: 6},
		// No castling.
		{name: "no castling to the king's side", white: true, ep: "-", board: []string{"....k...", empty, empty, empty, empty, empty, empty, "....K..R"}, not: []string{"e1g1", "e1h1"}},
		{name: "no castling to the queen's side", white: true, ep: "-", board: []string{"....k...", empty, empty, empty, empty, empty, empty, "R...K..."}, not: []string{"e1c1", "e1a1"}},
		{name: "no castling for black", white: false, ep: "-", board: []string{"r...k..r", empty, empty, empty, empty, empty, empty, "....K..."}, not: []string{"e8g8", "e8c8"}},
		// Promotion: a queen, rook, bishop, knight or king.
		{name: "a pawn on the last row: five pieces to choose", white: true, ep: "-", board: []string{"k.......", "....P...", empty, empty, empty, empty, empty, "........"}, has: []string{"e7e8q", "e7e8r", "e7e8b", "e7e8n", "e7e8k"}, not: []string{"e7e8", "e7e8p"}},
		{name: "a promotion with a capture: five pieces each", white: true, ep: "-", board: []string{"...n.n..", "....P...", empty, empty, empty, empty, empty, "........"}, exact: []string{"e7d8b", "e7d8k", "e7d8n", "e7d8q", "e7d8r", "e7f8b", "e7f8k", "e7f8n", "e7f8q", "e7f8r"}},
		{name: "black's pawn becomes a king on the first row", white: false, ep: "-", board: []string{empty, empty, empty, empty, empty, empty, "...p....", "........"}, exact: []string{"d2d1b", "d2d1k", "d2d1n", "d2d1q", "d2d1r"}},
		{name: "a blocked pawn on the seventh row does not promote", white: true, ep: "-", board: []string{"....n...", "....P...", empty, empty, empty, empty, empty, "K......."}, not: []string{"e7e8q", "e7e8k"}},
		// En passant stays and counts as a capture.
		{name: "en passant is a capture, so it is compulsory", white: true, ep: "d6", board: []string{"....k...", empty, empty, "...pP...", empty, empty, empty, "K......."}, exact: []string{"e5d6"}},
		{name: "en passant beside another capture: free choice", white: true, ep: "d6", board: []string{"....k...", empty, ".....n..", "...pP...", empty, empty, empty, "K......."}, exact: []string{"e5d6", "e5f6"}},
		{name: "en passant for black", white: false, ep: "e3", board: []string{"....k...", empty, empty, empty, "...pP...", empty, empty, "K......."}, exact: []string{"d4e3"}},
		{name: "no en passant without the double step just before", white: true, ep: "-", board: []string{"....k...", empty, empty, "...pP...", empty, empty, empty, "K......."}, not: []string{"e5d6"}},
	}
	if len(cases) < 25 {
		t.Fatal("cases lost")
	}
	for _, c := range cases {
		p, err := parse(rows(c.board...), c.white, c.ep)
		if err != nil || len(c.board) != 8 {
			t.Fatalf("%s: %v", c.name, err)
		}
		got := moveList(p)
		// The second generator agrees on every case.
		if s := sFrom(p).all(); !slices.Equal(got, s) {
			t.Errorf("%s: engine %v, second generator %v", c.name, got, s)
		}
		if c.exact != nil && !slices.Equal(got, c.exact) {
			t.Errorf("%s: moves %v, want %v", c.name, got, c.exact)
		}
		for _, m := range c.has {
			if !slices.Contains(got, m) {
				t.Errorf("%s: %s missing from %v", c.name, m, got)
			}
		}
		for _, m := range c.not {
			if slices.Contains(got, m) {
				t.Errorf("%s: %s is legal, should not be", c.name, m)
			}
		}
		if c.count > 0 && len(got) != c.count {
			t.Errorf("%s: %d moves %v, want %d", c.name, len(got), got, c.count)
		}
	}
}

// The ends and the draws, and what a move does to the board: one line per rule, played through the game.
func TestRuleTableGame(t *testing.T) {
	empty := "........"
	type play struct {
		name   string
		white  bool
		ep     string
		half   int
		board  []string
		moves  []string
		result string
		reason string
		square map[string]string // squares and their pieces after the moves ("" empty)
		err    string            // the last move is refused with this text
		half0  bool              // the fifty-move count is 0 after the moves
	}
	cases := []play{
		{name: "taking the last piece: the other side, now without pieces, wins", white: true, ep: "-", board: []string{"....k...", empty, empty, empty, empty, empty, empty, "....R..."}, moves: []string{"e1e8"}, result: "0-1", reason: "pieces"},
		{name: "black takes white's last piece: white wins", white: false, ep: "-", board: []string{"....r...", empty, empty, empty, empty, empty, empty, "....K..."}, moves: []string{"e8e1"}, result: "1-0", reason: "pieces"},
		{name: "black's last pawn blocked: black, without a move, wins", white: true, ep: "-", board: []string{empty, "p.......", empty, "P.......", empty, empty, empty, empty}, moves: []string{"a5a6"}, result: "0-1", reason: "blocked"},
		{name: "the side to move without a legal move wins", white: false, ep: "-", board: []string{empty, empty, empty, empty, "p.......", "........", "P.......", "........"}, moves: []string{"a4a3"}, result: "1-0", reason: "blocked"},
		{name: "a player in a lost position who gives the last piece away wins", white: true, ep: "-", board: []string{"....k...", "...r....", empty, empty, empty, empty, empty, "...Q...."}, moves: []string{"d1d7", "e8d7"}, result: "1-0", reason: "pieces"},
		{name: "a capture past a quiet chance: the quiet move is refused", white: true, ep: "-", board: []string{"....k...", empty, empty, "...p....", "....P...", empty, empty, "....K..."}, moves: []string{"e1e2"}, err: "You must take"},
		{name: "a move by the pieces of chess that is not one: refused", white: true, ep: "-", board: []string{"....k...", empty, empty, empty, empty, empty, empty, "....K..R"}, moves: []string{"e1g1"}, err: "not allowed"},
		{name: "en passant takes the pawn beside", white: true, ep: "d6", board: []string{"....k...", empty, empty, "...pP...", empty, empty, empty, "K......."}, moves: []string{"e5d6"}, square: map[string]string{"d5": "", "d6": "P", "e5": ""}},
		{name: "after a double step en passant is compulsory", white: false, ep: "-", board: []string{"....k...", "...p....", empty, "....P...", empty, empty, "P.......", "K......."}, moves: []string{"d7d5", "a2a3"}, err: "You must take"},
		{name: "en passant lasts one move only", white: false, ep: "-", board: []string{"k.......", "...p...p", empty, "....P...", empty, empty, empty, "K......R"}, moves: []string{"d7d5", "h1h7", "a8b8", "e5d6"}, err: "not allowed"},
		{name: "a pawn becomes a king and moves as one", white: true, ep: "-", board: []string{"....k...", "P.......", empty, empty, empty, empty, "...p....", empty}, moves: []string{"a7a8k", "e8e7", "a8b8"}, square: map[string]string{"b8": "K", "a8": ""}},
		{name: "a pawn becomes a knight", white: true, ep: "-", board: []string{"....k...", "P.......", empty, empty, empty, empty, "...p....", empty}, moves: []string{"a7a8n"}, square: map[string]string{"a8": "N"}},
		{name: "a pawn move without a piece is refused", white: true, ep: "-", board: []string{"....k...", "P.......", empty, empty, empty, empty, "...p....", empty}, moves: []string{"a7a8"}, err: "not allowed"},
		{name: "fifty moves each without capture or pawn move: a draw", white: true, ep: "-", half: 99, board: []string{"k.......", empty, empty, empty, empty, empty, empty, ".......K"}, moves: []string{"h1g1"}, result: "1/2-1/2", reason: "fifty"},
		{name: "sixty quiet plies are not yet a draw", white: true, ep: "-", half: 59, board: []string{"k.......", empty, empty, empty, empty, empty, empty, ".......K"}, moves: []string{"h1g1"}, result: "", reason: ""},
		{name: "ninety-nine quiet plies are not yet a draw", white: true, ep: "-", half: 98, board: []string{"k.......", empty, empty, empty, empty, empty, empty, ".......K"}, moves: []string{"h1g1"}, result: "", reason: ""},
		{name: "a pawn move resets the fifty-move count", white: true, ep: "-", half: 98, board: []string{"k.......", empty, empty, empty, empty, empty, "....P...", ".......K"}, moves: []string{"e2e3"}, result: "", reason: "", half0: true},
		{name: "a capture resets the fifty-move count", white: true, ep: "-", half: 99, board: []string{"k.......", empty, empty, empty, empty, empty, ".r......", ".K......"}, moves: []string{"b1b2"}, result: "", reason: "", half0: true},
		{name: "en passant resets the fifty-move count", white: true, ep: "d6", half: 99, board: []string{"....k...", empty, empty, "...pP...", empty, empty, empty, "K......."}, moves: []string{"e5d6"}, result: "", reason: "", half0: true},
	}
	for _, c := range cases {
		p, err := parse(rows(c.board...), c.white, c.ep)
		if err != nil || len(c.board) != 8 {
			t.Fatalf("%s: %v", c.name, err)
		}
		p.half = c.half
		g := gameAt(p)
		for _, u := range c.moves {
			if err = g.push(u); err != nil {
				break
			}
		}
		if c.err != "" {
			if err == nil || !strings.Contains(err.Error(), c.err) {
				t.Errorf("%s: error %v, want %q", c.name, err, c.err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if c.square == nil && (g.Result != c.result || g.Reason != c.reason) {
			t.Errorf("%s: result %q %q, want %q %q", c.name, g.Result, g.Reason, c.result, c.reason)
		}
		if c.half0 && g.cur().half != 0 {
			t.Errorf("%s: fifty-move count %d, want 0", c.name, g.cur().half)
		}
		for sq, want := range c.square {
			s, _ := parseSq(sq)
			if got := letter(g.cur().b[s]); got != want {
				t.Errorf("%s: %s holds %q, want %q", c.name, sq, got, want)
			}
		}
	}
}

// Three times the same position with the same side to move is a draw; the same board with the other side to
// move does not count.
func TestRuleRepetition(t *testing.T) {
	g := gameAt(startPos())
	for i, u := range []string{"g1f3", "g8f6", "f3g1", "f6g8", "g1f3", "g8f6", "f3g1"} {
		if err := g.push(u); err != nil {
			t.Fatal(err)
		}
		if g.Result != "" {
			t.Fatalf("a draw after %d moves, too soon", i+1)
		}
	}
	if err := g.push("f6g8"); err != nil {
		t.Fatal(err)
	}
	if g.Result != "1/2-1/2" || g.Reason != "repetition" {
		t.Fatalf("result %q %q, want a draw by repetition", g.Result, g.Reason)
	}
	// The same board with the other side to move does not count: a white king walks a triangle (three moves)
	// while the black king steps to and fro (two moves), so the start board comes back with either side to move.
	h := gameAt(at(t, true, "-", "...k....", empty8, empty8, empty8, empty8, empty8, empty8, "K......."))
	walk := []string{"a1a2", "a2b1", "b1a1"}
	step := []string{"d8e8", "e8d8"}
	board := func(k string) string { return k[:64] }
	sawOther := false
	for i := 0; i < 40 && h.Result == ""; i++ {
		u := walk[(i/2)%3]
		if i%2 == 1 {
			u = step[(i/2)%2]
		}
		if err := h.push(u); err != nil {
			t.Fatal(err)
		}
		same, boards := 0, 0
		last := h.keys[len(h.keys)-1]
		for _, k := range h.keys {
			if k == last {
				same++
			}
			if board(k) == board(last) {
				boards++
			}
		}
		if boards >= 3 && same < 3 {
			sawOther = true
			if h.Result != "" {
				t.Fatalf("ply %d: a draw from boards with the other side to move", i+1)
			}
		}
		if (same >= 3) != (h.Result == "1/2-1/2") {
			t.Fatalf("ply %d: %d same positions, result %q", i+1, same, h.Result)
		}
	}
	if !sawOther || h.Reason != "repetition" {
		t.Fatalf("the walk did not test the side to move (%v) or end in a draw (%q)", sawOther, h.Reason)
	}
}

// SAN and UCI in losing chess: a king promotion, en passant, a capture with the file of the piece.
func TestRuleNotation(t *testing.T) {
	p := at(t, true, "d6", "....k...", "P.......", empty8, "...pP...", empty8, empty8, empty8, "N...N...")
	cases := map[string]string{}
	for _, m := range p.legal() {
		cases[m.uci()] = p.san(m)
	}
	if cases["e5d6"] != "exd6" || len(cases) != 1 {
		t.Fatalf("en passant: %v", cases)
	}
	q := at(t, true, "-", "...nk...", empty8, empty8, empty8, empty8, ".n......", empty8, "N.N.....")
	got := map[string]string{}
	for _, m := range q.legal() {
		got[m.uci()] = q.san(m)
	}
	if got["a1b3"] != "Naxb3" || got["c1b3"] != "Ncxb3" || len(got) != 2 {
		t.Fatalf("capture: %v", got)
	}
	r := at(t, true, "-", "....k...", "P.......", empty8, empty8, empty8, empty8, empty8, "........")
	got = map[string]string{}
	for _, m := range r.legal() {
		got[m.uci()] = r.san(m)
	}
	if got["a7a8k"] != "a8=K" || got["a7a8q"] != "a8=Q" || len(got) != 5 {
		t.Fatalf("promotion: %v", got)
	}
	// The view asks for a piece once per promotion square, and offers the king in the page's list.
	g := gameAt(r)
	v := g.View().(view)
	if !slices.Equal(v.Promo, []string{"a7a8"}) || !slices.Contains(v.Legal["a7"], "a8") {
		t.Fatalf("promo %v legal %v", v.Promo, v.Legal)
	}
	if err := g.Act(json.RawMessage(`{"move":"a7a8k"}`)); err != nil || g.View().(view).Board[56] != "K" {
		t.Fatalf("a8=K: %v %v", err, g.View().(view).Board[56])
	}
}

const empty8 = "........"

// The longest game a save holds ends as a draw on its last move, the tablet's move too: no move goes past the
// limit, so the save loads again.
func TestLongGameEndsAsADraw(t *testing.T) {
	p, err := parse(rows("k.......", empty8, empty8, empty8, empty8, empty8, "....P...", ".......K"), true, "-")
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"two", "tablet"} {
		g := gameAt(p)
		g.Mode, g.Human = mode, "b"   // against the tablet: white, the tablet, is to move
		for i := range maxPlies - 1 { // a game of the longest length but one, each position its own
			g.Moves, g.sans, g.keys = append(g.Moves, "a1a1"), append(g.sans, "-"), append(g.keys, strconv.Itoa(i))
			g.pos = append(g.pos, p)
		}
		if mode == "two" {
			if err := g.push("e2e3"); err != nil {
				t.Fatal(err)
			}
		} else if think := g.Think(); think == nil {
			t.Fatal("the tablet does not think")
		} else if done := think(context.Background()); done == nil {
			t.Fatal("the tablet gives no move")
		} else {
			done()
		}
		if len(g.Moves) != maxPlies || g.Result != "1/2-1/2" || g.Reason != "long" {
			t.Errorf("%s: %d plies, result %q %q, want %d plies and a draw as too long", mode, len(g.Moves), g.Result, g.Reason, maxPlies)
		}
		if v := g.View().(view); v.Status != "Draw: the game ran too long." {
			t.Errorf("%s: the status reads %q", mode, v.Status)
		}
		if err := g.Act(json.RawMessage(`{"move":"a8a7"}`)); err == nil || len(g.Moves) != maxPlies {
			t.Errorf("%s: a move after the last one: %v, %d plies", mode, err, len(g.Moves))
		}
	}
}
