package greater

import (
	"encoding/json"
	"testing"

	"gamespaper/games/numsquare"
	"gamespaper/kit"
)

// TestQmlViews writes tools/qmltest/views_greater.js (NUMSQUARE_WRITE_VIEWS=1), the views its page test draws, and
// fails when the file is not the views of this build.
func TestQmlViews(t *testing.T) {
	scenes, err := numsquare.Scenes(sizes, func(opts string, seed uint64) (numsquare.Player, *numsquare.Board, error) {
		g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 11))
		if err != nil {
			return nil, nil, err
		}
		return g.(*state), &g.(*state).Board, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := numsquare.CheckViews("greater", scenes); err != nil {
		t.Fatal(err)
	}
}
