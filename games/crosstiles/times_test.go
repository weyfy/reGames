package crosstiles

import (
	"encoding/json"
	"testing"

	"gamespaper/kit"
)

// The door of tools/times returns what the tablet's choice returns on the same board and source.
func TestTimesTurnIsTheChoice(t *testing.T) {
	if TimesLevels != levels {
		t.Fatal("the door's level count is not the game's")
	}
	for _, turns := range []int{0, 4} {
		blanks := turns / 2
		choice, err := TimesTurn("en", 2, turns, blanks, 11)
		if err != nil {
			t.Fatal(err)
		}
		got := choice()
		gm, err := newGame(json.RawMessage(`{"mode":"tablet","level":2,"lang":"en"}`), kit.Rand(11, 1))
		if err != nil {
			t.Fatal(err)
		}
		g := gm.(*state)
		r := kit.Rand(11, 2)
		for i := 0; i < turns; i++ {
			g.apply(g.Turn, choose(g.knowFor(g.Turn), 1, r))
		}
		k := g.knowFor(g.Turn)
		for i := 0; i < blanks; i++ {
			k.Rack[i] = blankTile
		}
		if want := timesSay(choose(k, 2, kit.Rand(11, 3))); got != want {
			t.Errorf("turns %d: door %q, choice %q", turns, got, want)
		}
	}
}
