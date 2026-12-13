package seventeen

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gamespaper/kit"
)

// scenes: the views the page test (testdata/tst_page.qml) draws, upright and on its side.
func scenes(t *testing.T) [][2]string {
	t.Helper()
	view := func(g *state) string {
		b, err := json.Marshal(g.View())
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	play := func(chips int, seq string, acts ...string) string {
		g := stacked(t, chips, 10, seq)
		for _, a := range acts {
			if err := act(g, a); err != nil {
				t.Fatalf("%s %v: %v", seq, acts, err)
			}
		}
		return view(g)
	}
	g, err := newGame(json.RawMessage(`{}`), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	return [][2]string{
		{"stake", view(g.(*state))},
		{"pair", play(100, "8H TC 8S 7D")},                                        // all four buttons
		{"split", play(120, "8H TC 8S 7D 3C 9D KH", "split", "card")},             // two hands, the second in play
		{"round", play(120, "8H TC 8S 7D 3C 9D KH 4S", "split", "card", "stand")}, // the round paid
		{"many", play(100, "AH TC AS 7D AD AC 2H 2S 2D 2C 3C", "card", "card", "card", "card", "card", "card", "card")},
		{"broke", play(10, "TH 9C 6D TS KC", "card")},
	}
}

// TestQmlViews writes testdata/views.js (SEVENTEEN_WRITE_VIEWS=1) and fails when it is not the views of this build.
func TestQmlViews(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("// Written by TestQmlViews (games/seventeen/views_test.go). Do not edit.\n.pragma library\n\nvar views = {\n")
	for _, sc := range scenes(t) {
		sb.WriteString("    \"" + sc[0] + "\": " + sc[1] + ",\n")
	}
	sb.WriteString("}\n")
	path := filepath.Join("testdata", "views.js")
	if os.Getenv("SEVENTEEN_WRITE_VIEWS") == "1" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(sb.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	have, err := os.ReadFile(path)
	if err != nil || string(have) != sb.String() {
		t.Fatalf("%s is not the views of this build; write it again: SEVENTEEN_WRITE_VIEWS=1", path)
	}
}
