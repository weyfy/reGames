package goose

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gamespaper/kit/duo/duotest"
)

// scenes: the views the page test (testdata/tst_page.qml) draws, upright and on its side.
func scenes(t *testing.T) [][2]string {
	t.Helper()
	js := func(g *state) string {
		if err := g.checkCore(g.Now); err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal(g.View())
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	do := func(g *state, acts ...string) *state {
		for _, a := range acts {
			if err := g.Act(json.RawMessage(a)); err != nil {
				t.Fatal(err)
			}
		}
		return g
	}
	start := newState(t, `{"players":[{"side":"near","colour":0},{"side":"far","colour":1,"tablet":true,"level":1}],"dice":"tablet"}`)
	real := do(newState(t, people(2, First)), throwAct(4, 1), throwAct(6, 6))
	// mid: four people for the places; one waits in the well, one at the inn, one is home, one reaches the maze.
	mid := newState(t, people(4, Places))
	c := &mid.Now
	c.Pos, c.Held, c.Miss, c.Place = []int{31, 19, 63, 40}, []int{25, 0, 0, 0}, []int{0, 1, 0, 0}, []int{0, 0, 1, 0}
	c.Won, c.Turn, c.Moves = 2, 3, 30
	do(mid, throwAct(1, 1))
	// crowd: six geese, the tablet throws for three; four share the start, one waits in the well, the last throw
	// moves the sixth from 25 to 34.
	crowd := newState(t, `{"players":[{"side":"near","colour":0},{"side":"left","colour":1,"tablet":true,"level":1},`+
		`{"side":"far","colour":2},{"side":"right","colour":3,"tablet":true,"level":1},{"side":"near","colour":4},`+
		`{"side":"left","colour":5,"tablet":true,"level":1}],"dice":"tablet","finish":"places"}`)
	c = &crowd.Now
	c.Pos, c.Held, c.Moves = []int{0, 0, 31, 0, 0, 25}, []int{0, 0, 7, 0, 0, 0}, 12
	c.Turn = 5
	do(crowd)
	crowd.Players[5].Tablet = false
	do(crowd, `{"roll":[]}`)
	crowd.Players[5].Tablet = true
	// over: three geese played to the end for the places.
	over := newState(t, `{"players":[{"side":"near","colour":0},{"side":"left","colour":1,"tablet":true,"level":1},`+
		`{"side":"far","colour":2,"tablet":true,"level":1}],"finish":"places"}`)
	rnd := rand.New(rand.NewPCG(5, 5))
	for !over.Now.Over {
		do(over, throwAct(1+rnd.IntN(6), 1+rnd.IntN(6)))
	}
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Play(`{"roll":[]}`, `{"roll":[]}`, `{"roll":[]}`)
	wait, _ := m.View(1 - m.Mover())
	mover, _ := m.View(m.Mover())
	return [][2]string{
		{"start", js(start)},  // a person against the tablet, the tablet throws; the person begins
		{"real", js(real)},    // two people with real dice
		{"mid", js(mid)},      // four people: the well, the inn, a goose home, the maze
		{"crowd", js(crowd)},  // six geese, four on the start
		{"over", js(over)},    // the end of a race for the places
		{"duo", string(wait)}, // two tablets: the seat that waits
		{"duoMine", string(mover)},
	}
}

// TestQmlViews writes testdata/views.js (GOOSE_WRITE_VIEWS=1) and fails when it is not the views of this build.
func TestQmlViews(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("// Written by TestQmlViews (games/goose/views_test.go). Do not edit.\n.pragma library\n\nvar views = {\n")
	for _, sc := range scenes(t) {
		sb.WriteString("    \"" + sc[0] + "\": " + sc[1] + ",\n")
	}
	sb.WriteString("}\n")
	path := filepath.Join("testdata", "views.js")
	if os.Getenv("GOOSE_WRITE_VIEWS") == "1" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(sb.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old, err := os.ReadFile(path)
	if err != nil || string(old) != sb.String() {
		t.Fatalf("%s is not the views of this build; run GOOSE_WRITE_VIEWS=1 go test -run TestQmlViews ./games/goose/", path)
	}
}
