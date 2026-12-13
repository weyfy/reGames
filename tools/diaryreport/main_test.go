package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The report of a made-up diary of two evenings (testdata/tablet): the older file first, every count as worked
// out by hand, a line that is no event counted and skipped.
func TestReportOfAMadeUpDiary(t *testing.T) {
	files, err := diaryFiles([]string{"testdata/tablet"})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 || filepath.Base(files[0]) != "_diary.1.jsonl" {
		t.Fatalf("the files: %v", files)
	}
	r, err := read(files)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	r.write(&b)
	out := b.String()
	t.Log("\n" + out)
	for _, want := range []string{
		"Lines: 20 (1 did not read)",
		"From 2026-12-01 19:00:00 to 2026-12-02 19:10:00",
		"the app opened 2 times (versions: 0.7.9 ×2), closed 2 times",
		"Errors: save ×1",
		"Settings changed: colour off ×1",
		"Game room: joined ×1",
		"The diary itself: 1 writes failed, 0 events dropped",
		// sudoku: 3 begun, none finished, 2 left in the first minute; 1270 s of play: 11 refused, 6 Redraw.
		"sudoku              3       0%         -        67%     31.2    17.0      5      2",
		// chess: 2 begun, both finished, median of 20 and 30 minutes; 3000 s: 10 refused, 6 Redraw.
		"chess               2     100%  25.0 min         0%     12.0     7.2      1      1",
		"ludo                1     100%  15.0 min         0%      0.0     0.0      0      0",
		"chess: won 1, lost 1, drawn 0, no one result 0; levels: 3 ×1, 4 ×1, tablet 3 ×1, tablet 4 ×1; errors: -; turns 1; waited for the tablet 150 s in all, 7.4 s at most",
		"sudoku: won 0, lost 0, drawn 0, no one result 0; levels: 1 ×1, 2 ×1; errors: save ×1",
		// sudoku: 2 early + 1 error + 1 later/2 + 6/5 + 11/10 + 5/20 = 6.05; chess: 6/5 + 10/10 + 1/20 = 2.25.
		" 1. sudoku           6.05  (left early 2, left later 1, errors 1, Redraw 6, refused 11, Undo 5)",
		" 2. chess            2.25  (left early 0, left later 0, errors 0, Redraw 6, refused 10, Undo 1)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the report lacks %q", want)
		}
	}
	if strings.Contains(out, " 3. ludo") {
		t.Error("a game without signs of trouble is in the ten")
	}
}

// The file is not trusted: a line with signs for the terminal, a line of 200,000 bytes, a number below zero or
// beyond 2^40, a kind or a time that is none are counted as "did not read"; the lines around them count, and the
// report holds no byte below a space but its line ends.
func TestReportOfADamagedDiary(t *testing.T) {
	good := `{"v":1,"t":"2026-12-02T18:01:00","k":"start","game":"chess","opts":{"level":4}}` + "\n" +
		`{"v":1,"t":"2026-12-02T18:31:00","k":"end","game":"chess","secs":1800,"result":"win"}` + "\n"
	bad := []string{
		`{"v":1,"t":"2026-12-02T18:00:00","k":"open","app":"\u001b]0;owned\u0007"}`,
		`{"v":1,"t":"2026-12-02T18:00:00","k":"start","game":"\u001b[2Jchess"}`,
		`{"v":1,"t":"\u001b[1A\u001b[2K","k":"open","app":"0.7.9"}`,
		`{"v":1,"t":"2026-12-02T18:00:00","k":"error","what":"\u001bP+q\u001b\\","game":"chess"}`,
		`{"v":1,"t":"2026-12-02T18:00:00","k":"setting","key":"colour","value":"off\ron"}`,
		`{"v":1,"t":"2026-12-02T18:00:00","k":"room","what":"joined two"}`,
		`{"v":1,"t":"2026-12-02T18:00:00","k":"end","game":"chess","secs":9223372036854775807}`,
		`{"v":1,"t":"2026-12-02T18:00:00","k":"left","game":"chess","secs":-5}`,
		`{"v":1,"t":"2026-12-02T18:00:00","k":"end","game":"chess","secs":1,"refused":1099511627777}`,
		`{"v":1,"t":"2026-12-02T18:00:00","k":"start","game":"chess","levels":[-1]}`,
		`{"v":1,"t":"2026-12-02T18:00:00","k":"chat","game":"chess"}`,
		`{"v":2,"t":"2026-12-02T18:00:00","k":"open","app":"0.7.9"}`,
		`{"v":1,"t":"yesterday","k":"open","app":"0.7.9"}`,
		`{"v":1,"t":"2026-12-02T18:00:00","k":"start","game":"` + strings.Repeat("a", 200000) + `"}`,
		`not a line`,
	}
	r := &report{apps: map[string]int{}, settings: map[string]int{}, room: map[string]int{}, errs: map[string]int{},
		games: map[string]*game{}}
	// The long line last too, without a line end: the reader must not stop there either.
	in := strings.Join(bad, "\n") + "\n" + good + bad[13]
	if err := r.readFrom(strings.NewReader(in)); err != nil {
		t.Fatal(err)
	}
	if r.lines != len(bad)+3 || r.bad != len(bad)+1 {
		t.Fatalf("%d lines, %d did not read; want %d and %d", r.lines, r.bad, len(bad)+3, len(bad)+1)
	}
	var b bytes.Buffer
	r.write(&b)
	out := b.String()
	for _, c := range out {
		if c < ' ' && c != '\n' || c == 0x7f {
			t.Fatalf("the report holds the sign %#x:\n%q", c, out)
		}
	}
	for _, want := range []string{"Play: 0.5 hours in 1 games", "chess               1     100%  30.0 min",
		"Errors: -", "Settings changed: -", "Game room: -", "levels: 4 ×1"} {
		if !strings.Contains(out, want) {
			t.Errorf("the report lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "-0.") || strings.Contains(out, "-1 s") || strings.Contains(out, "owned") {
		t.Errorf("the report took a bad line:\n%s", out)
	}
}

func TestNoDiaryFile(t *testing.T) {
	if _, err := diaryFiles([]string{t.TempDir()}); err == nil {
		t.Fatal("an empty folder read as a diary")
	}
}

// tools/diary-read.sh copies the two diary files and nothing else, says when there is none, and takes no
// alias that is not one. ssh is a stand-in here that runs the command on a made-up data folder.
func TestDiaryRead(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	script, _ := filepath.Abs("../diary-read.sh")
	tablet := t.TempDir()
	bin := t.TempDir()
	data := filepath.Join(tablet, "gamespaper")
	os.MkdirAll(data, 0o700)
	// The stand-in: the last argument is the command; the tablet's data folder is the made-up one.
	shim := "#!/bin/bash\ncmd=${@: -1}\nexec bash -c \"${cmd//\\/home\\/root\\/.local\\/share\\/gamespaper/" + strings.ReplaceAll(data, "/", "\\/") + "}\"\n"
	if err := os.WriteFile(filepath.Join(bin, "ssh"), []byte(shim), 0o755); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (string, error) {
		c := exec.Command("bash", append([]string{script}, args...)...)
		c.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"))
		out, err := c.CombinedOutput()
		return string(out), err
	}
	dest := filepath.Join(t.TempDir(), "copy")
	if out, err := run("tablet", dest); err != nil || !strings.Contains(out, "No diary on tablet") {
		t.Fatalf("no diary: %v %s", err, out)
	}
	for name, body := range map[string]string{"_diary.jsonl": "new\n", "_diary.1.jsonl": "old\n", "fourrow.json": "{}",
		"records.json": "{}", "room.json": "{}", "_diary.jsonl.bad": "x"} {
		os.WriteFile(filepath.Join(data, name), []byte(body), 0o600)
	}
	if out, err := run("tablet", dest); err != nil || !strings.Contains(out, "copied _diary.jsonl: 4 bytes") {
		t.Fatalf("copy: %v %s", err, out)
	}
	got, _ := os.ReadDir(dest)
	var names []string
	for _, e := range got {
		names = append(names, e.Name())
	}
	if strings.Join(names, " ") != "_diary.1.jsonl _diary.jsonl" {
		t.Fatalf("copied: %v", names)
	}
	if out, err := run("tablet;rm -rf x", dest); err == nil {
		t.Fatalf("a bad alias went through: %s", out)
	}
}
