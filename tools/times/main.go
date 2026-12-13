// Command times measures on the tablet how long the slow parts of the games take: a tablet seat's move at its top
// level, a new puzzle at its largest size, the word tree, a key exchange, the quiz's opening. It calls the games'
// own packages (the functions the helper calls) and prints one table to stdout.
//
//	times                 every measurement
//	times --list          their names
//	times --only a,b      some of them
//	times --budget 600    the whole run's limit in seconds: a measurement that would start after it is skipped
//	times --runs 3        runs per measurement (a puzzle's run i uses seed i; the sweep's new puzzles at most 2)
//
// It needs no saved game, no settings, no network and no screen. It sets its own nice value to 19 at the start.
// Each run of a measurement is a child process of this binary (it starts cold, as the app does after a start);
// a run that takes longer than 60 s is ended by its process id and the measurement shows "over 60 s".
// Build: tools/times.sh build (dist/times/times-arm64 and times-amd64).
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// childEnv names the measurement and run a child process does: "name\trun".
const childEnv = "GAMES_TIMES_CHILD"

// stopAfter is the most one run may take; the parent ends the child then. prepAfter bounds the untimed part
// before it (a position that is played to first).
var (
	stopAfter = 60 * time.Second
	prepAfter = 120 * time.Second
)

func main() {
	if spec := os.Getenv(childEnv); spec != "" {
		os.Exit(child(spec, os.Stdout))
	}
	lowPriority()
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// lowPriority sets the nice value of every thread of the process to 19; threads and children made later inherit it.
func lowPriority() {
	tasks, err := os.ReadDir("/proc/self/task")
	if err != nil {
		syscall.Setpriority(syscall.PRIO_PROCESS, 0, 19)
		return
	}
	for _, t := range tasks {
		if id, err := strconv.Atoi(t.Name()); err == nil {
			syscall.Setpriority(syscall.PRIO_PROCESS, id, 19)
		}
	}
}

// result is what one run of a child reports, as one JSON line after the line "go".
type result struct {
	Ms   float64 `json:"ms"`
	HWM  int64   `json:"hwm"` // VmHWM of the child, kB
	Note string  `json:"note"`
	Err  string  `json:"err"`
}

// child runs one run of one measurement: the untimed preparation, the line "go", the timed part, the result.
func child(spec string, out io.Writer) int {
	name, runText, _ := strings.Cut(spec, "\t")
	runNo, _ := strconv.Atoi(runText)
	m, ok := find(name)
	if !ok {
		fmt.Fprintf(out, `{"err":"no measurement %s"}`+"\n", name)
		return 2
	}
	var res result
	job, err := m.prep(runNo)
	if err == nil {
		fmt.Fprintln(out, "go")
		ctx, cancel := context.WithTimeout(context.Background(), stopAfter)
		var end time.Time
		ctx = context.WithValue(ctx, clockKey{}, &end)
		start := time.Now()
		res.Note, err = job(ctx)
		if end.IsZero() {
			end = time.Now()
		}
		res.Ms = float64(end.Sub(start).Microseconds()) / 1000
		cancel()
	}
	if err != nil {
		res.Err = err.Error()
	}
	res.HWM = vmHWM()
	b, _ := json.Marshal(res)
	fmt.Fprintln(out, string(b))
	return 0
}

// clockKey holds the end of the timed part in a job's context while the job runs (see stopClock).
type clockKey struct{}

// stopClock ends a job's timed part early: the job may check its result after it, untimed (still within stopAfter).
func stopClock(ctx context.Context) {
	if p, ok := ctx.Value(clockKey{}).(*time.Time); ok && p.IsZero() {
		*p = time.Now()
	}
}

// notMeasured starts the error of a run that can not measure (a game the common door can not drive); the table
// shows "not measured" and the rest as the note.
const notMeasured = "not measured: "

// vmHWM is the highest resident memory of this process (VmHWM of /proc/self/status) in kB, or 0.
func vmHWM() int64 {
	b, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return 0
	}
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "VmHWM:"); ok {
			n, _ := strconv.ParseInt(strings.TrimSuffix(strings.TrimSpace(v), " kB"), 10, 64)
			return n
		}
	}
	return 0
}

// outcome of one run, as the parent sees it.
type outcome struct {
	res     result
	stopped bool // over stopAfter: ended by its process id
	prepped bool // the timed part had begun ("go")
}

// runChild starts one run of m as a child process of this binary and waits for it, at most stopAfter after "go".
func runChild(name string, runNo int) outcome {
	self, err := os.Executable()
	if err != nil {
		return outcome{res: result{Err: err.Error()}}
	}
	cmd := exec.Command(self)
	cmd.Env = append(os.Environ(), childEnv+"="+name+"\t"+strconv.Itoa(runNo))
	var errOut strings.Builder
	cmd.Stderr = &errOut
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return outcome{res: result{Err: err.Error()}}
	}
	if err := cmd.Start(); err != nil {
		return outcome{res: result{Err: err.Error()}}
	}
	lines := make(chan string)
	go func() {
		sc := bufio.NewScanner(pipe)
		sc.Buffer(make([]byte, 64*1024), 1<<20)
		for sc.Scan() {
			lines <- sc.Text()
		}
		close(lines)
	}()
	var o outcome
	got := false
	timer := time.NewTimer(prepAfter)
	defer timer.Stop()
wait:
	for {
		select {
		case l, ok := <-lines:
			if !ok {
				break wait
			}
			if l == "go" {
				o.prepped = true
				timer.Reset(stopAfter)
				continue
			}
			if json.Unmarshal([]byte(l), &o.res) == nil {
				got = true
			}
		case <-timer.C:
			cmd.Process.Kill() // only this child: its own process id
			o.stopped = true
			for range lines {
			}
			break wait
		}
	}
	werr := cmd.Wait()
	if !got && !o.stopped {
		msg := strings.TrimSpace(errOut.String())
		if i := strings.IndexByte(msg, '\n'); i > 0 {
			msg = msg[:i]
		}
		if msg == "" && werr != nil {
			msg = werr.Error()
		}
		o.res.Err = "the run ended without a result: " + msg
	}
	return o
}

// row is one line of the table.
type row struct {
	name, what, limit, flag, note string
	runs                          int
	median, worst                 float64
	timed                         bool
	hwm                           int64
}

func run(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("times", flag.ContinueOnError)
	fs.SetOutput(errOut)
	list := fs.Bool("list", false, "name the measurements")
	only := fs.String("only", "", "run only these measurements (names, comma separated)")
	budget := fs.Float64("budget", 600, "the whole run's limit in seconds")
	runs := fs.Int("runs", 3, "runs per measurement")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 || *runs < 1 || *budget < 0 {
		fmt.Fprintln(errOut, "usage: times [--list] [--only a,b] [--budget SECONDS] [--runs N]")
		return 2
	}
	all := measures()
	if *list {
		for _, m := range all {
			fmt.Fprintf(out, "%-30s %s\n", m.name, m.what)
		}
		return 0
	}
	todo := all
	if *only != "" {
		todo = nil
		for _, n := range strings.Split(*only, ",") {
			m, ok := find(strings.TrimSpace(n))
			if !ok {
				fmt.Fprintf(errOut, "no measurement %q (see --list)\n", n)
				return 2
			}
			todo = append(todo, m)
		}
	}
	began := time.Now()
	limit := time.Duration(*budget * float64(time.Second))
	header(out)
	var top row
	for _, m := range todo {
		r := row{name: m.name, what: m.what, limit: m.limitText()}
		if time.Since(began) >= limit {
			r.flag = "skipped (budget)"
			line(out, r)
			continue
		}
		var ms []float64
		var notes []string
		n := *runs
		if m.runs > 0 {
			n = min(n, m.runs)
		}
		for i := 1; i <= n; i++ {
			o := runChild(m.name, i)
			r.hwm = max(r.hwm, o.res.HWM)
			if o.stopped {
				r.flag = "over " + secs(stopAfter)
				if !o.prepped {
					r.flag = "error: its preparation took over " + secs(prepAfter)
				}
				break
			}
			if why, ok := strings.CutPrefix(o.res.Err, notMeasured); ok {
				r.flag, notes, ms = "not measured", []string{why}, nil
				break
			}
			if o.res.Err != "" {
				r.flag = "error: " + o.res.Err
				break
			}
			ms = append(ms, o.res.Ms)
			if o.res.Note != "" && !slices.Contains(notes, o.res.Note) {
				notes = append(notes, o.res.Note)
			}
		}
		r.runs = len(ms)
		if len(ms) > 0 {
			sort.Float64s(ms)
			r.median, r.worst, r.timed = ms[len(ms)/2], ms[len(ms)-1], true
			if len(ms)%2 == 0 {
				r.median = (ms[len(ms)/2-1] + ms[len(ms)/2]) / 2
			}
		}
		over := m.limit
		if m.fills {
			over += m.limit / 10
		}
		if r.flag == "" && m.limit > 0 && r.worst > float64(over.Milliseconds()) {
			r.flag = "OVER"
		}
		if len(notes) > 3 {
			notes = append(notes[:3], "…")
		}
		r.note = strings.Join(notes, "; ")
		line(out, r)
		if r.hwm > top.hwm {
			top = r
		}
	}
	footer(out, top, time.Since(began))
	return 0
}

func secs(d time.Duration) string { return strconv.Itoa(int(d/time.Second)) + " s" }

const rowFormat = "%-30s %-72s %4s %10s %10s %-40s %-16s %s\n"

func header(out io.Writer) {
	fmt.Fprintf(out, rowFormat, "name", "what", "runs", "median ms", "worst ms", "limit ms (constant)", "flag", "note")
}

func line(out io.Writer, r row) {
	med, worst := "-", "-"
	if r.timed {
		med, worst = fmt.Sprintf("%.1f", r.median), fmt.Sprintf("%.1f", r.worst)
	}
	fmt.Fprintf(out, rowFormat, r.name, r.what, strconv.Itoa(r.runs), med, worst, r.limit, r.flag, r.note)
}

func footer(out io.Writer, top row, whole time.Duration) {
	fmt.Fprintf(out, "memory: VmHWM of this process %d MB", vmHWM()/1024)
	if top.hwm > 0 {
		fmt.Fprintf(out, "; highest of a measurement's process %d MB (%s)", top.hwm/1024, top.name)
	}
	fmt.Fprintln(out)
	fmt.Fprintf(out, "whole time: %.1f s\n", whole.Seconds())
	fmt.Fprintf(out, "go: %s, threads: GOMAXPROCS %d (the default, as the helper)\n", runtime.Version(), runtime.GOMAXPROCS(0))
	fmt.Fprintf(out, "machine: %s\n", machine())
}

// machine is uname -m and the first "model name" or "Hardware" line of /proc/cpuinfo, if one exists.
func machine() string {
	var u syscall.Utsname
	m := runtime.GOARCH
	if syscall.Uname(&u) == nil {
		var b []byte
		for _, c := range u.Machine {
			if c == 0 {
				break
			}
			b = append(b, byte(c))
		}
		m = string(b)
	}
	if data, err := os.ReadFile("/proc/cpuinfo"); err == nil {
		for _, l := range strings.Split(string(data), "\n") {
			k, v, ok := strings.Cut(l, ":")
			k = strings.TrimSpace(k)
			if ok && (k == "model name" || k == "Hardware") {
				return m + ", " + strings.TrimSpace(v)
			}
		}
	}
	return m
}

var errNoMove = errors.New("no move")
