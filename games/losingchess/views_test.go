package losingchess

import (
	"encoding/json"
	"os"
	"path/filepath"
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
	start := newG(t, `{}`)
	must := newG(t, `{"mode":"two"}`)
	act(t, must, `{"move":"e2e4"}`)
	act(t, must, `{"move":"d7d5"}`)
	// White's pawn must take the rook and becomes a piece, a king too.
	promo := gameAt(at(t, true, "-", "r.......", ".P......", "........", "........", "........", "........", "......p.", "........"))
	// The queen must take black's last piece; then black, with nothing left, wins.
	over := gameAt(at(t, true, "-", "r.......", "........", "........", "........", "........", "........", "........", "Q......."))
	act(t, over, `{"move":"a1a8"}`)
	black := newG(t, `{"mode":"tablet","side":"b","level":1}`)
	think(t, black)
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Play(`{"move":"e2e4"}`)
	seat1, _ := m.View(1)
	m.Play(`{"resign":true}`) // black resigns on its turn: white's seat wins, black's seat lost
	won, _ := m.View(0)
	lost, _ := m.View(1)
	return [][2]string{
		{"start", js(start)},   // white against the tablet
		{"must", js(must)},     // two on one tablet: white must take
		{"promo", js(promo)},   // a capture that promotes
		{"over", js(over)},     // black has no piece left and wins
		{"black", js(black)},   // black against the tablet: the board turned
		{"duo", string(seat1)}, // black's seat on two tablets, its turn
		{"resignWon", string(won)},
		{"resignLost", string(lost)},
	}
}

// TestQmlViews writes testdata/views.js (LOSINGCHESS_WRITE_VIEWS=1) and fails when it is not the views of this build.
func TestQmlViews(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("// Written by TestQmlViews (games/losingchess/views_test.go). Do not edit.\n.pragma library\n\nvar views = {\n")
	for _, sc := range scenes(t) {
		sb.WriteString("    \"" + sc[0] + "\": " + sc[1] + ",\n")
	}
	sb.WriteString("}\n")
	path := filepath.Join("testdata", "views.js")
	if os.Getenv("LOSINGCHESS_WRITE_VIEWS") == "1" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(sb.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old, err := os.ReadFile(path)
	if err != nil || string(old) != sb.String() {
		t.Fatalf("%s is not the views of this build; run LOSINGCHESS_WRITE_VIEWS=1 go test -run TestQmlViews ./games/losingchess/", path)
	}
}
