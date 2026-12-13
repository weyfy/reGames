package main

import (
	"bufio"
	"context"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The tests run the tool as the tablet does: each run is a child process, here of the test binary (TestMain).
func TestMain(m *testing.M) {
	if spec := os.Getenv(childEnv); spec != "" {
		os.Exit(child(spec, os.Stdout))
	}
	os.Exit(m.Run())
}

func init() {
	extra = append(extra,
		measure{name: "test-nap", what: "sleeps 1.2 s", prep: fixed(func(context.Context) (string, error) {
			time.Sleep(1200 * time.Millisecond)
			return "", nil
		})},
		// A run just past a limit it fills (a search's time): not OVER.
		measure{name: "test-fill", what: "sleeps 1.05 s", limit: time.Second, limitName: "test", fills: true,
			prep: fixed(func(context.Context) (string, error) {
				time.Sleep(1050 * time.Millisecond)
				return "", nil
			})},
		// A run that never ends by itself: it does not look at its context.
		measure{name: "test-stuck", what: "sleeps 10 min", prep: fixed(func(context.Context) (string, error) {
			time.Sleep(10 * time.Minute)
			return "", nil
		})},
	)
}

// runTable runs the tool with args and gives its lines.
func runTable(t *testing.T, args ...string) []string {
	t.Helper()
	var out, errOut strings.Builder
	if code := run(args, &out, &errOut); code != 0 {
		t.Fatalf("times %v: exit %d, %s", args, code, errOut.String())
	}
	return strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
}

// cols cuts a row of the table into its fixed columns.
func cols(t *testing.T, l string) (name, what, runs, med, worst, limit, flag string) {
	t.Helper()
	var f []string
	at := 0
	for _, n := range []int{30, 72, 4, 10, 10, 40, 16} {
		if len(l) < at+n {
			t.Fatalf("row too short: %q", l)
		}
		f = append(f, strings.TrimSpace(l[at:at+n]))
		at += n + 1
	}
	return f[0], f[1], f[2], f[3], f[4], f[5], f[6]
}

var footerLines = []*regexp.Regexp{
	regexp.MustCompile(`^memory: VmHWM of this process \d+ MB`),
	regexp.MustCompile(`^whole time: \d+\.\d s$`),
	regexp.MustCompile(`^go: go\S+, threads: GOMAXPROCS \d+`),
	regexp.MustCompile(`^machine: \S+`),
}

func checkFooter(t *testing.T, lines []string) {
	t.Helper()
	if len(lines) < 5 {
		t.Fatalf("too few lines: %q", lines)
	}
	for i, re := range footerLines {
		if l := lines[len(lines)-4+i]; !re.MatchString(l) {
			t.Errorf("footer line %d: %q", i, l)
		}
	}
}

func TestTwoCheapMeasurements(t *testing.T) {
	lines := runTable(t, "--only", "nearby-key-exchange,plakoto-l3-start", "--runs", "1")
	if len(lines) != 1+2+4 || !strings.HasPrefix(lines[0], "name ") {
		t.Fatalf("lines: %q", lines)
	}
	for i, want := range []string{"nearby-key-exchange", "plakoto-l3-start"} {
		name, what, runs, med, worst, limit, flag := cols(t, lines[1+i])
		if name != want || what == "" || runs != "1" || flag != "" {
			t.Errorf("row %q: name %q runs %q flag %q", lines[1+i], name, runs, flag)
		}
		m, err1 := strconv.ParseFloat(med, 64)
		w, err2 := strconv.ParseFloat(worst, 64)
		if err1 != nil || err2 != nil || m < 0 || w < m {
			t.Errorf("row %q: median %q worst %q", lines[1+i], med, worst)
		}
		if want == "plakoto-l3-start" && limit != "3000 plakoto.thinkLimit" || want == "nearby-key-exchange" && limit != "none" {
			t.Errorf("row %q: limit %q", lines[1+i], limit)
		}
	}
	checkFooter(t, lines)
}

func TestBudgetSkips(t *testing.T) {
	lines := runTable(t, "--only", "test-nap,nearby-key-exchange", "--runs", "1", "--budget", "1")
	if len(lines) != 1+2+4 {
		t.Fatalf("lines: %q", lines)
	}
	if name, _, runs, _, _, _, flag := cols(t, lines[1]); name != "test-nap" || runs != "1" || flag != "" {
		t.Errorf("the first measurement starts within the budget: %q", lines[1])
	}
	name, _, runs, med, _, _, flag := cols(t, lines[2])
	if name != "nearby-key-exchange" || runs != "0" || med != "-" || flag != "skipped (budget)" {
		t.Errorf("the second starts after the budget: %q (flag %q)", lines[2], flag)
	}
	checkFooter(t, lines)
}

func TestStopsALongRun(t *testing.T) {
	old := stopAfter
	stopAfter = 2 * time.Second
	t.Cleanup(func() { stopAfter = old })
	began := time.Now()
	lines := runTable(t, "--only", "test-stuck,nearby-key-exchange", "--runs", "2")
	if d := time.Since(began); d > 30*time.Second {
		t.Fatalf("the run took %v", d)
	}
	name, _, runs, med, _, _, flag := cols(t, lines[1])
	if name != "test-stuck" || runs != "0" || med != "-" || flag != "over 2 s" {
		t.Errorf("a stuck run: %q (flag %q)", lines[1], flag)
	}
	if name, _, runs, _, _, _, flag := cols(t, lines[2]); name != "nearby-key-exchange" || runs != "2" || flag != "" {
		t.Errorf("the next measurement after a stop: %q", lines[2])
	}
}

func TestListAndOnly(t *testing.T) {
	lines := runTable(t, "--list")
	var names []string
	for _, l := range lines {
		names = append(names, strings.Fields(l)[0])
	}
	for _, want := range []string{"draughts-large-l4-start", "draughts-turkish-l3-mid2", "losingchess-l4-mid", "plakoto-l3-mid",
		"neighbours-new", "beads-new", "hedge-new", "railway-new", "cages-6-hint", "wordtree-de", "wordtree-en",
		"ghost-de-strong", "ghost-en-strong", "nearby-key-exchange", "quiz-de", "quiz-en", "crosstiles-de-l3-first",
		"crosstiles-de-l3-mid", "crosstiles-de-l3-new", "crosstiles-de-l3-mid-blanks", "cages-6-hint-fresh"} {
		if !slices.Contains(names, want) {
			t.Errorf("--list lacks %s", want)
		}
	}
	seen := map[string]bool{}
	for _, n := range names {
		if seen[n] {
			t.Errorf("%s twice", n)
		}
		seen[n] = true
	}
	var out, errOut strings.Builder
	if code := run([]string{"--only", "nosuch"}, &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "nosuch") {
		t.Errorf("an unknown name: exit %d, %q", code, errOut.String())
	}
}

// games_gen.go lists the games of games.list in its order (tools/times.sh gen).
func TestGamesAreTheList(t *testing.T) {
	f, err := os.Open("../../games.list")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var want []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		id, _, _ := strings.Cut(sc.Text(), "#")
		if id = strings.TrimSpace(id); id != "" {
			want = append(want, id)
		}
	}
	var got []string
	for _, d := range games() {
		got = append(got, d.ID)
	}
	if !slices.Equal(got, want) {
		t.Errorf("games_gen.go is not games.list: run tools/times.sh gen\ngot  %v\nwant %v", got, want)
	}
}

// Every measurement's text fits its column.
func TestWhatFits(t *testing.T) {
	for _, m := range measures() {
		if len(m.name) > 30 || len(m.what) > 72 || len(m.limitText()) > 40 {
			t.Errorf("%s: a text is longer than its column", m.name)
		}
	}
}

// A limit the work fills shows as such, and a run a little past it is not OVER.
func TestFillsItsLimit(t *testing.T) {
	lines := runTable(t, "--only", "test-fill", "--runs", "1")
	if _, _, runs, _, _, limit, flag := cols(t, lines[1]); runs != "1" || limit != "1000 test (fills it)" || flag != "" {
		t.Errorf("a run just past a limit it fills: %q", lines[1])
	}
}
