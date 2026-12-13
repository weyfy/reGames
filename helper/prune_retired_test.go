package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// tools/prune-retired.sh keeps the newest old installs of one app and deletes the older ones; install.sh
// sends it to the tablet after a good install. Every other name in the folder stays.
func TestPruneRetiredKeepsTheNewest(t *testing.T) {
	script, err := filepath.Abs("../tools/prune-retired.sh")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	folders := []string{
		"gamespaper-2026-12-01-0900", "gamespaper-2026-12-09-2340", "gamespaper-2026-12-09-0100",
		"gamespaper-2025-01-01-0000", "gamespaper-2026-12-10-0005",
		// Not old installs of this app, so they stay:
		"gamespaper-old", "gamespaper-2026-12-09-234", "gamespaper-2026-12-09-2340x", "gamespaper2-2026-12-09-2340",
		"otherapp-2026-11-13-1200", "notes-460b067-2026-11-13", "a name with spaces",
	}
	for _, f := range folders {
		if err := os.MkdirAll(filepath.Join(dir, f, "backend"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, f, "backend", "entry"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// A file and a link with an old install's name stay too, and so does what the link points at.
	if err := os.WriteFile(filepath.Join(dir, "gamespaper-2024-01-01-0000"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "keep.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "gamespaper-2024-02-02-0000")); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (string, error) {
		out, err := exec.Command("sh", append([]string{script}, args...)...).CombinedOutput()
		return string(out), err
	}
	names := func() string {
		es, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		var ns []string
		for _, e := range es {
			ns = append(ns, e.Name())
		}
		sort.Strings(ns)
		return strings.Join(ns, "\n")
	}
	before := names()

	// Wrong arguments delete nothing.
	for _, bad := range [][]string{
		{dir, "gamespaper"}, {dir, "gamespaper", "0"}, {dir, "gamespaper", "two"}, {dir, "gamespaper", "-1"},
		{dir, "", "2"}, {dir, "games*", "2"}, {dir, "../x", "2"}, {dir, "games paper", "2"},
	} {
		if out, err := run(bad...); err == nil {
			t.Errorf("prune-retired.sh %q: no error, output %q", bad[1:], out)
		}
		if got := names(); got != before {
			t.Fatalf("prune-retired.sh %q changed the folder:\n%s", bad[1:], got)
		}
	}
	// A folder that does not exist is no error.
	if out, err := run(filepath.Join(dir, "none"), "gamespaper", "2"); err != nil {
		t.Errorf("missing folder: %v, %s", err, out)
	}

	out, err := run(dir, "gamespaper", "2")
	if err != nil {
		t.Fatalf("prune-retired.sh: %v\n%s", err, out)
	}
	gone := []string{"gamespaper-2026-12-01-0900", "gamespaper-2026-12-09-0100", "gamespaper-2025-01-01-0000"}
	want := before
	for _, g := range gone {
		want = strings.Replace(want, g+"\n", "", 1)
		if !strings.Contains(out, "deleted the old install "+filepath.Join(dir, g)+"\n") {
			t.Errorf("the output does not name %s:\n%s", g, out)
		}
	}
	if got := names(); got != want {
		t.Errorf("after the run:\n%s\nwant:\n%s", got, want)
	}
	if n := strings.Count(out, "\n"); n != len(gone) {
		t.Errorf("%d output lines, want %d:\n%s", n, len(gone), out)
	}
	if _, err := os.Stat(filepath.Join(outside, "keep.txt")); err != nil {
		t.Errorf("the link's target lost its file: %v", err)
	}
	// A second run finds nothing to delete.
	if out, err := run(dir, "gamespaper", "2"); err != nil || out != "" {
		t.Errorf("second run: %v, output %q", err, out)
	}
	// The count 1 keeps only the newest.
	if _, err := run(dir, "gamespaper", "1"); err != nil {
		t.Fatal(err)
	}
	if got := names(); strings.Contains(got, "gamespaper-2026-12-09-2340\n") || !strings.Contains(got, "gamespaper-2026-12-10-0005\n") {
		t.Errorf("after keep 1:\n%s", got)
	}
}
