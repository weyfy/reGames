package losingchess

import (
	"context"
	"testing"

	"gamespaper/kit"
)

// The door of tools/times returns what the search of Think returns on the same position and source.
func TestTimesTurnIsTheSearch(t *testing.T) {
	if TimesLevels != levels || TimesNodes(levels) != Nodes[levels] {
		t.Fatal("the door's constants are not the game's")
	}
	for _, plies := range []int{0, 14} {
		turn, err := TimesTurn(2, plies, 9)
		if err != nil {
			t.Fatal(err)
		}
		got, gn := turn(context.Background())
		p, err := timesPos(2, plies, 9)
		if err != nil {
			t.Fatal(err)
		}
		m, n := search(context.Background(), p, 2, kit.Rand(9, 3))
		if got != m.uci() || got == "" || gn != n {
			t.Errorf("plies %d: door %q %d, search %q %d", plies, got, gn, m.uci(), n)
		}
	}
	if _, err := TimesTurn(levels+1, 0, 1); err == nil {
		t.Error("a level above the top taken")
	}
}
