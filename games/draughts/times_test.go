package draughts

import (
	"context"
	"testing"

	"gamespaper/kit"
)

// The door of tools/times returns what the search of Think returns on the same position and source.
func TestTimesTurnIsTheSearch(t *testing.T) {
	if TimesLimit != turnLimit || TimesLevels != levels {
		t.Fatal("the door's constants are not the game's")
	}
	for _, rules := range []string{"german", "turkish", "international"} {
		turn, err := TimesTurn(rules, 2, 12, 5)
		if err != nil {
			t.Fatal(err)
		}
		got, gn := turn(context.Background())
		p, err := timesPos(rules, 2, 12, 5)
		if err != nil {
			t.Fatal(err)
		}
		m, n := search(context.Background(), p, 2, kit.Rand(5, 1))
		if got != timesPath(m) || got == "" || gn != n {
			t.Errorf("%s: door %q %d, search %q %d", rules, got, gn, timesPath(m), n)
		}
	}
	if _, err := TimesTurn("nosuch", 2, 0, 1); err == nil {
		t.Error("unknown rules taken")
	}
}

func TestTimesBudgetIsTheBudget(t *testing.T) {
	if TimesBudget() != budget[levels] || TimesBudget() <= 0 {
		t.Errorf("TimesBudget %v, budget[levels] %v", TimesBudget(), budget[levels])
	}
}
