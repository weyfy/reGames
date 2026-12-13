package goban

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gamespaper/kit/duo/duotest"
)

// duoScenes: the views of the two-tablet page test (testdata/tst_page.qml): black's seat (Anna) places a stone,
// then white (Ben) resigns on his turn: black's seat wins, white's seat lost.
func duoScenes(t *testing.T) [][2]string {
	t.Helper()
	m := duotest.New(t, Def(), `{"mode":"linked","size":9}`)
	m.Play(`{"play":40}`)
	turn, _ := m.View(1)
	m.Play(`{"resign":true}`)
	won, _ := m.View(0)
	lost, _ := m.View(1)
	return [][2]string{{"duoWhite", string(turn)}, {"resignWon", string(won)}, {"resignLost", string(lost)}}
}

// localScenes: two people at one tablet on 9 by 9 (testdata/tst_page.qml): black and white have placed a stone and
// black is to play; black passed; both passed and the count goes; Done, and the end with the count.
func localScenes(t *testing.T) [][2]string {
	t.Helper()
	s := start(t, 9)
	var out [][2]string
	take := func(name string) {
		b, err := json.Marshal(s.View())
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, [2]string{name, string(b)})
	}
	put(t, s, [2]int{4, 4}, [2]int{3, 4})
	take("localPlay")
	put(t, s, [2]int{-1, 0})
	take("localPassed")
	put(t, s, [2]int{-1, 0})
	take("localCount")
	if err := act(s, `{"done":true}`); err != nil {
		t.Fatal(err)
	}
	take("localOver")
	return out
}

// TestQmlViews writes testdata/views.js (GOBAN_WRITE_VIEWS=1) and fails when it is not the views of this build.
func TestQmlViews(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("// Written by TestQmlViews (games/goban/views_test.go). Do not edit.\n.pragma library\n\nvar views = {\n")
	for _, sc := range append(duoScenes(t), localScenes(t)...) {
		sb.WriteString("    \"" + sc[0] + "\": " + sc[1] + ",\n")
	}
	sb.WriteString("}\n")
	path := filepath.Join("testdata", "views.js")
	if os.Getenv("GOBAN_WRITE_VIEWS") == "1" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(sb.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old, err := os.ReadFile(path)
	if err != nil || string(old) != sb.String() {
		t.Fatalf("%s is not the views of this build; run GOBAN_WRITE_VIEWS=1 go test -run TestQmlViews ./games/goban/", path)
	}
}
