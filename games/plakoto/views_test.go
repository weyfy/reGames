package plakoto

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gamespaper/kit/duo/duotest"
)

// scenes: the views the page test (testdata/tst_page.qml) draws, upright and on its side.
func scenes(t *testing.T) [][2]string {
	t.Helper()
	js := func(g *game) string {
		b, err := json.Marshal(g.View())
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	// until plays a game of two on one tablet with random steps until ok holds for the view.
	until := func(seed uint64, ok func(v view) bool) string {
		g := newG(t, `{"mode":"two"}`)
		rnd := rand.New(rand.NewPCG(seed, 7))
		for i := 0; i < 4000; i++ {
			if v := vw(g); ok(v) {
				return js(g)
			}
			if g.over() {
				break
			}
			person(t, g, rnd)
		}
		t.Fatalf("seed %d: no such view", seed)
		return ""
	}
	fresh := func(v view) bool { return len(v.Moves) > 0 && len(v.Used) > 0 && !slices.Contains(v.Used, true) }
	pinned := func(v view) bool {
		for _, p := range v.Points {
			if p.Pin >= 0 && fresh(v) {
				return true
			}
		}
		return false
	}
	bearing := func(v view) bool {
		for _, m := range v.Moves {
			if m[1] == 0 {
				return fresh(v)
			}
		}
		return false
	}
	start := newG(t, `{}`)
	rolled := newG(t, `{"mode":"two"}`)
	must(t, rolled, `{"roll":true}`)
	black := newG(t, `{"mode":"tablet","side":"b","level":1}`)
	for vw(black).Turn == 0 {
		think(t, black)
	}
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Play(`{"roll":true}`)
	b, _ := m.View(0)
	var dv map[string]json.RawMessage
	_ = json.Unmarshal(b, &dv)
	m.Play(pick(dv, rand.New(rand.NewPCG(1, 1))))
	seat1, _ := m.View(1)
	m.Play(`{"resign":true}`) // white, still on its turn, resigns: black's seat wins, white's seat lost
	won, _ := m.View(1)
	lost, _ := m.View(0)
	return [][2]string{
		{"start", js(start)},   // white rolls against the tablet
		{"rolled", js(rolled)}, // two on one tablet: the dice and the men that may move
		{"pinned", until(3, pinned)},
		{"bearoff", until(5, bearing)},
		{"over", until(8, func(v view) bool { return v.Over })},
		// A pinned mother that has not yet ended the game: the sign by the name and the line that says what ends it.
		{"waits", until(2, func(v view) bool { return v.Waits != "" && fresh(v) })},
		{"black", js(black)},   // black against the tablet: the board turned, the tablet's turn marked
		{"duo", string(seat1)}, // black's seat on two tablets while white moves
		{"resignWon", string(won)},
		{"resignLost", string(lost)},
	}
}

// TestQmlViews writes testdata/views.js (PLAKOTO_WRITE_VIEWS=1) and fails when it is not the views of this build.
func TestQmlViews(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("// Written by TestQmlViews (games/plakoto/views_test.go). Do not edit.\n.pragma library\n\nvar views = {\n")
	for _, sc := range scenes(t) {
		sb.WriteString("    \"" + sc[0] + "\": " + sc[1] + ",\n")
	}
	sb.WriteString("}\n")
	path := filepath.Join("testdata", "views.js")
	if os.Getenv("PLAKOTO_WRITE_VIEWS") == "1" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(sb.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old, err := os.ReadFile(path)
	if err != nil || string(old) != sb.String() {
		t.Fatalf("%s is not the views of this build; run PLAKOTO_WRITE_VIEWS=1 go test -run TestQmlViews ./games/plakoto/", path)
	}
}
