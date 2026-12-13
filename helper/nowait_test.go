package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The tablets' waits for the eye (dominoes, liar's dice) and Sudoku race's wall clock are dropped only by the
// play tests (noPause). No file of the release calls NoWait or sets the values it sets: a call outside a test
// file would make the tablet play at once on the tablet too (pack T7).
func TestNoWaitOnlyInTests(t *testing.T) {
	found := 0
	for _, dir := range []string{"../games", "../helper", "../kit", "../room", "../link"} {
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return err
			}
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			for i, l := range strings.Split(string(data), "\n") {
				switch nowaitLine(l) {
				case "func":
					found++
				case "set":
					t.Errorf("%s:%d sets a test's wait outside a test file: %s", p, i+1, strings.TrimSpace(l))
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if found != 3 {
		t.Errorf("found %d NoWait functions, want 3 (dominoes, liar's dice, Sudoku race)", found)
	}
}

var (
	nowaitSet  = regexp.MustCompile(`\bNoWait\(\)|\bnoWait\s*=[^=]|\bstepPause\s*=[^=]`)
	nowaitDecl = regexp.MustCompile(`^var stepPause = [0-9]+ \* time\.Millisecond$`) // the wait's own default
)

// nowaitLine: what one line of a release file does with a test's wait. "func": a NoWait function itself; "set": a
// call of NoWait or a setting of what it sets, also on a line that starts with var (fix round 1, review BD
// finding 8); "": nothing, a comment, or the declaration of the wait with its default.
func nowaitLine(l string) string {
	l = strings.TrimSpace(l)
	switch {
	case !nowaitSet.MatchString(l) || strings.HasPrefix(l, "//") || nowaitDecl.MatchString(l):
		return ""
	case strings.HasPrefix(l, "func NoWait() {"):
		return "func"
	}
	return "set"
}

// The guard reads every line but comments and the waits' declarations: a var line that calls NoWait or sets
// the wait is caught too.
func TestNoWaitGuardLines(t *testing.T) {
	for l, want := range map[string]string{
		"var stepPause = 1200 * time.Millisecond":                                 "",
		"var noWait bool":                                                         "",
		"// NoWait() is for the play tests":                                       "",
		"func NoWait() { stepPause = 0 }":                                         "func",
		"var _ = func() bool { sudokurace.NoWait(); return true }()":              "set",
		"var stepPause = 0":                                                       "set",
		"var ready = func() int { noWait = true; return 1 }()":                    "set",
		"var _, _ = dominoes.NoWait, liarsdice.NoWait()":                          "set",
		"\tstepPause = 0":                                                         "set",
		"var stepPause = 1200 * time.Millisecond; var _ = f(func() { NoWait() })": "set",
	} {
		if got := nowaitLine(l); got != want {
			t.Errorf("%q: %q, want %q", l, got, want)
		}
	}
}
