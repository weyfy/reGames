package losingchess

import (
	"slices"
	"testing"
)

func perft(p pos, d int) int {
	if d == 0 {
		return 1
	}
	n := 0
	for _, m := range p.legal() {
		n += perft(p.play(m), d-1)
	}
	return n
}

func engineList(p pos) []string {
	var out []string
	for _, m := range p.legal() {
		out = append(out, m.uci())
	}
	slices.Sort(out)
	return out
}

// rows writes a board from its rows, the eighth row first, as on a diagram.
func rows(r ...string) string {
	b := ""
	for i := len(r) - 1; i >= 0; i-- {
		b += r[i]
	}
	return b
}

// perftPositions: the start and positions rich in captures, promotions (to a king too) and en passant.
var perftPositions = []struct {
	name, board string
	white       bool
	ep          string
	depth       int
}{
	{"start", startBoard, true, "-", 4},
	{"promotions", rows("n..qk...", ".P....P.", "........", "...p....", "....P...", "........", ".p....p.", "R...K.N."), true, "-", 4},
	{"en passant", rows("rnbqkbnr", "ppp.pppp", "........", "...pP...", "........", "........", "PPPP.PPP", "RNBQKBNR"), true, "d6", 4},
	{"open", rows("r...k..r", "pp..qppp", "..n..n..", "..bpp...", "..B.P.b.", "..NP.N..", "PPP..PPP", "R..QK..R"), false, "-", 4},
	{"endgame", rows("........", "..k.....", "........", "pP......", "......K.", "........", ".......p", "........"), true, "a6", 5},
}

// The engine's move counts equal the second generator's, move by move, to depth 4 at least.
func TestPerftAgainstSimple(t *testing.T) {
	for _, c := range perftPositions {
		p, err := parse(c.board, c.white, c.ep)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		for d := 1; d <= c.depth; d++ {
			a, b := perft(p, d), sFrom(p).perft(d)
			t.Logf("%s depth %d: engine %d, second generator %d", c.name, d, a, b)
			if a != b {
				t.Fatalf("%s depth %d: engine %d, second generator %d", c.name, d, a, b)
			}
		}
	}
}

// The start's counts: 20, 400, 8067, 153299 (known for losing chess without castling).
func TestPerftStart(t *testing.T) {
	want := []int{1, 20, 400, 8067, 153299}
	for d, n := range want {
		if got := perft(startPos(), d); got != n {
			t.Fatalf("depth %d: %d, want %d", d, got, n)
		}
	}
}
