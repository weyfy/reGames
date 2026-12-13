package chess

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gamespaper/kit/duo/duotest"
)

// duoScenes: the views of the two-tablet page test (testdata/tst_page.qml): white's seat at the start, black's
// seat after white's first move; then black resigns: white's seat wins, black's seat lost.
func duoScenes(t *testing.T) [][2]string {
	t.Helper()
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	seat0, _ := m.View(0)
	m.Play(`{"move":"e2e4"}`)
	seat1, _ := m.View(1)
	m.Play(`{"resign":true}`)
	won, _ := m.View(0)
	lost, _ := m.View(1)
	return [][2]string{{"duoWhite", string(seat0)}, {"duoBlack", string(seat1)},
		{"resignWon", string(won)}, {"resignLost", string(lost)}}
}

// TestQmlViews writes testdata/views.js (CHESS_WRITE_VIEWS=1) and fails when it is not the views of this build.
func TestQmlViews(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("// Written by TestQmlViews (games/chess/views_test.go). Do not edit.\n.pragma library\n\nvar views = {\n")
	for _, sc := range duoScenes(t) {
		sb.WriteString("    \"" + sc[0] + "\": " + sc[1] + ",\n")
	}
	sb.WriteString("}\n")
	path := filepath.Join("testdata", "views.js")
	if os.Getenv("CHESS_WRITE_VIEWS") == "1" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(sb.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old, err := os.ReadFile(path)
	if err != nil || string(old) != sb.String() {
		t.Fatalf("%s is not the views of this build; run CHESS_WRITE_VIEWS=1 go test -run TestQmlViews ./games/chess/", path)
	}
}
