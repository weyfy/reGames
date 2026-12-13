package bridges

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gamespaper/kit"
)

// scenes: the views the page test (testdata/tst_page.qml) draws: a fresh puzzle, the same with one bridge, and
// the same solved.
func scenes(t *testing.T) [][2]string {
	t.Helper()
	js := func(s *state) string {
		b, err := json.Marshal(s.View())
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	g, err := newGame(json.RawMessage(`{"size":"small"}`), kit.Rand(4, 4))
	if err != nil {
		t.Fatal(err)
	}
	s := g.(*state)
	fresh := js(s)
	if err := play(t, s, s.Sol[0].A, s.Sol[0].B); err != nil {
		t.Fatal(err)
	}
	one := js(s)
	for i, l := range s.Sol {
		for c := 0; c < l.C; c++ {
			if i == 0 && c == 0 {
				continue
			}
			if err := play(t, s, l.A, l.B); err != nil {
				t.Fatal(err)
			}
		}
	}
	if v := s.View().(view); !v.Solved {
		t.Fatalf("not solved: %s", v.Status)
	}
	return [][2]string{{"fresh", fresh}, {"oneBridge", one}, {"solved", js(s)}}
}

// TestQmlViews writes testdata/views.js (BRIDGES_WRITE_VIEWS=1) and fails when it is not the views of this build.
func TestQmlViews(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("// Written by TestQmlViews (games/bridges/views_test.go). Do not edit.\n.pragma library\n\nvar views = {\n")
	for _, sc := range scenes(t) {
		sb.WriteString("    \"" + sc[0] + "\": " + sc[1] + ",\n")
	}
	sb.WriteString("}\n")
	path := filepath.Join("testdata", "views.js")
	if os.Getenv("BRIDGES_WRITE_VIEWS") == "1" {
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
		t.Fatalf("%s is not the views of this build; write it again: BRIDGES_WRITE_VIEWS=1", path)
	}
}
