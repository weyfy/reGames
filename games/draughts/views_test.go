package draughts

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gamespaper/kit/duo/duotest"
)

// scenes: the views the page test (testdata/tst_page.qml) draws, upright and on its side. The four boards at the
// start (two on one tablet); "must": German rules, white must take with the man on (5,2), a king of each side
// stands by; "won": English rules, white took black's last man; "duoWhite" and "duoBlack": the two seats of a
// game on two tablets, white's at the start, black's after white's first move.
func scenes(t *testing.T) [][2]string {
	t.Helper()
	js := func(g *state) string {
		b, err := json.Marshal(g.View())
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	var out [][2]string
	for _, rules := range []string{"german", "english", "international", "turkish"} {
		out = append(out, [2]string{rules, js(newState(t, `{"mode":"two","rules":"`+rules+`"}`))})
	}
	must := setup(t, "german", 1, map[int]int8{sq(5, 2): 1, sq(4, 3): 2, sq(5, 6): 1, sq(7, 0): 3, sq(0, 7): 4, sq(2, 1): 2})
	won := setup(t, "english", 1, map[int]int8{sq(5, 2): 1, sq(4, 3): 2})
	if err := act(t, won, `{"move":[42,28]}`); err != nil {
		t.Fatal(err)
	}
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	seat0, _ := m.View(0)
	m.Play(`{"move":[42,33]}`)
	seat1, _ := m.View(1)
	return append(out, [2]string{"must", js(must)}, [2]string{"won", js(won)},
		[2]string{"duoWhite", string(seat0)}, [2]string{"duoBlack", string(seat1)})
}

// TestQmlViews writes testdata/views.js (DRAUGHTS_WRITE_VIEWS=1) and fails when it is not the views of this build.
func TestQmlViews(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("// Written by TestQmlViews (games/draughts/views_test.go). Do not edit.\n.pragma library\n\nvar views = {\n")
	for _, sc := range scenes(t) {
		sb.WriteString("    \"" + sc[0] + "\": " + sc[1] + ",\n")
	}
	sb.WriteString("}\n")
	path := filepath.Join("testdata", "views.js")
	if os.Getenv("DRAUGHTS_WRITE_VIEWS") == "1" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(sb.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old, err := os.ReadFile(path)
	if err != nil || string(old) != sb.String() {
		t.Fatalf("%s is not the views of this build; run DRAUGHTS_WRITE_VIEWS=1 go test -run TestQmlViews ./games/draughts/", path)
	}
}
