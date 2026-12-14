package starjumps

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestShotSeeds writes the saves the screenshots of docs/screenshots/starjumps*.png start from (tools/emulate.sh
// with GAMESPAPER_SEED): STARJUMPS_SEEDS=DIR writes DIR/<name>/starjumps.json. Without it the test does nothing.
// Each save is checked by Load first, so a seed is always a save the helper takes.
//   - sj-mid: starjumps.png (three people on the star, one peg tapped), the rules and the New sheet.
//   - sj-over: starjumps-end.png and starjumps-end-side.png (the tablet at level 1 wins); its New sheet on its
//     side, and the square board started from there for starjumps-side.png.
func TestShotSeeds(t *testing.T) {
	dir := os.Getenv("STARJUMPS_SEEDS")
	if dir == "" {
		t.Skip("STARJUMPS_SEEDS names the folder for the seeds")
	}
	// play lets the tablet at level 1 move for every side n times (or to the end), then gives the people back
	// their seats, as in views_test.go.
	play := func(g *state, n int) *state {
		was := make([]bool, len(g.Players))
		for s := range g.Players {
			was[s] = g.Players[s].Tablet
			if !was[s] {
				g.Players[s].Tablet, g.Players[s].Level = true, 1
			}
		}
		for i := 0; i < n && !g.over; i++ {
			g.Think()(context.Background())()
		}
		for s := range g.Players {
			if !was[s] {
				g.Players[s].Tablet, g.Players[s].Level = false, 0
			}
		}
		return g
	}
	write := func(name string, g *state) {
		t.Helper()
		b, err := g.Save()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := load(b); err != nil {
			t.Fatalf("%s: the seed does not load: %v", name, err)
		}
		env, _ := json.Marshal(map[string]any{"v": 1, "game": "starjumps", "state": json.RawMessage(b)})
		if err := os.MkdirAll(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name, "starjumps.json"), env, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("sj-mid", play(newState(t, `{"players":`+people(3)+`,"finish":"places"}`), 31))
	over := play(newState(t, `{"players":[{"side":"near","colour":0},{"side":"far","colour":1,"tablet":true,"level":1}]}`), 2*PerSide)
	if !over.over {
		t.Fatal("sj-over: the game is not over")
	}
	write("sj-over", over)
}
