package starjumps

import (
	"context"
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
		b, err := json.Marshal(g.View())
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	// play lets the tablet at level 1 move for every side n times (or to the end), then gives the people back
	// their seats: a game in the middle with a line for each side.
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
	start := newState(t, `{"players":[{"side":"near","colour":0},{"side":"far","colour":1,"tablet":true,"level":2}]}`)
	mid := play(newState(t, `{"players":`+people(3)+`,"finish":"places"}`), 31)
	six := play(newState(t, `{"players":[{"side":"near","colour":0},{"side":"left","colour":1,"tablet":true,"level":3},`+
		`{"side":"far","colour":2},{"side":"right","colour":3,"tablet":true,"level":1},{"side":"near","colour":4},`+
		`{"side":"left","colour":5,"tablet":true,"level":2}],"finish":"places"}`), 42)
	square := play(newState(t, `{"board":"square","players":`+people(4)+`}`), 40)
	square2 := newState(t, `{"board":"square","players":[{"side":"near","colour":0},{"side":"far","colour":1,"tablet":true,"level":1}]}`)
	over := play(newState(t, `{"players":[{"side":"near","colour":0},{"side":"far","colour":1,"tablet":true,"level":1}]}`), 2*PerSide)
	if !over.over {
		t.Fatal("the scene over did not end")
	}
	// Six sides, one person, at the end: the fullest end card and bands.
	sixOver := play(newState(t, `{"players":[{"side":"near","colour":0},{"side":"left","colour":1,"tablet":true,"level":1},`+
		`{"side":"far","colour":2,"tablet":true,"level":1},{"side":"right","colour":3,"tablet":true,"level":1},`+
		`{"side":"near","colour":4,"tablet":true,"level":1},{"side":"left","colour":5,"tablet":true,"level":1}]}`), 6*PerSide)
	if !sixOver.over {
		t.Fatal("the scene sixOver did not end")
	}
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	b, _ := m.View(m.Mover())
	var dv map[string]json.RawMessage
	_ = json.Unmarshal(b, &dv)
	m.Play(pick(dv, rand.New(rand.NewPCG(1, 1))))
	b, _ = m.View(m.Mover())
	_ = json.Unmarshal(b, &dv)
	m.Play(pick(dv, rand.New(rand.NewPCG(2, 1))))
	wait, _ := m.View(1 - m.Mover())
	mover, _ := m.View(m.Mover())
	return [][2]string{
		{"start", js(start)},     // a person against the tablet on the star, the person begins
		{"mid", js(mid)},         // three people in the middle of a game: the lines of the other sides
		{"six", js(six)},         // six sides, three of them the tablet
		{"square", js(square)},   // four people on the square
		{"square2", js(square2)}, // two sides on the square, the tablet in the far corner
		{"over", js(over)},       // the end against the tablet
		{"sixOver", js(sixOver)}, // the end of six sides
		{"duo", string(wait)},    // two tablets: the seat that waits
		{"duoMine", string(mover)},
	}
}

// TestQmlViews writes testdata/views.js (STARJUMPS_WRITE_VIEWS=1) and fails when it is not the views of this build.
func TestQmlViews(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("// Written by TestQmlViews (games/starjumps/views_test.go). Do not edit.\n.pragma library\n\nvar views = {\n")
	for _, sc := range scenes(t) {
		sb.WriteString("    \"" + sc[0] + "\": " + sc[1] + ",\n")
	}
	sb.WriteString("}\n")
	path := filepath.Join("testdata", "views.js")
	if os.Getenv("STARJUMPS_WRITE_VIEWS") == "1" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(sb.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old, err := os.ReadFile(path)
	if err != nil || string(old) != sb.String() {
		t.Fatalf("%s is not the views of this build; run STARJUMPS_WRITE_VIEWS=1 go test -run TestQmlViews ./games/starjumps/", path)
	}
}
