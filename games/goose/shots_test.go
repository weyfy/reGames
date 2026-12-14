package goose

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

// TestShotSeeds writes the saves the screenshots of docs/screenshots/goose*.png start from (tools/emulate.sh with
// GAMESPAPER_SEED): GOOSE_SEEDS=DIR writes DIR/<name>/goose.json. Without it the test does nothing. Each save is
// checked by Load first, so a seed is always a save the helper takes.
//   - goose-mid: goose.png and goose-side.png, then the rules and the New sheet (four people, real dice).
//   - goose-over: goose-end.png and goose-end-side.png (a person against two tablet geese, the places set).
func TestShotSeeds(t *testing.T) {
	dir := os.Getenv("GOOSE_SEEDS")
	if dir == "" {
		t.Skip("GOOSE_SEEDS names the folder for the seeds")
	}
	do := func(g *state, acts ...string) *state {
		t.Helper()
		for _, a := range acts {
			if err := g.Act(json.RawMessage(a)); err != nil {
				t.Fatal(err)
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
		env, _ := json.Marshal(map[string]any{"v": 1, "game": "goose", "state": json.RawMessage(b)})
		if err := os.MkdirAll(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name, "goose.json"), env, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// The scene "mid" of views_test.go: the well, the inn, a goose home, the maze.
	mid := newState(t, people(4, Places))
	c := &mid.Now
	c.Pos, c.Held, c.Miss, c.Place = []int{31, 19, 63, 40}, []int{25, 0, 0, 0}, []int{0, 1, 0, 0}, []int{0, 0, 1, 0}
	c.Won, c.Turn, c.Moves = 2, 3, 30
	write("goose-mid", do(mid, throwAct(1, 1)))
	// The scene "over": three geese played to the end for the places; the last one waits in the well.
	over := newState(t, `{"players":[{"side":"near","colour":0},{"side":"left","colour":1,"tablet":true,"level":1},`+
		`{"side":"far","colour":2,"tablet":true,"level":1}],"finish":"places"}`)
	rnd := rand.New(rand.NewPCG(5, 5))
	for !over.Now.Over {
		do(over, throwAct(1+rnd.IntN(6), 1+rnd.IntN(6)))
	}
	write("goose-over", over)
}
