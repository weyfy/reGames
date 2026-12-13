// Command diaryreport reads a play diary (docs/diary.md) copied from a tablet (tools/diary-read.sh) and writes a
// plain text report: per game how often it was opened, the share finished, the median time to the end, the share
// left in its first minute, refused taps and Redraw taps per hour of play, the levels chosen and the errors; then
// the ten games with the most signs of trouble. It reads the files only; it sends nothing.
//
// The file is not trusted: a line counts only when it reads like one the helper writes (ok), and no text of a line
// that fails is printed. So a damaged or made-up file cannot write to the desk's terminal.
//
//	tools/diary-report <folder or files>
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// event is one line of the diary; fields a line does not have stay zero.
type event struct {
	V         int            `json:"v"`
	T         string         `json:"t"`
	K         string         `json:"k"`
	Game      string         `json:"game"`
	App       string         `json:"app"`
	Opts      map[string]any `json:"opts"`
	Levels    []int64        `json:"levels"`
	Seats     []string       `json:"seats"`
	Link      string         `json:"link"`
	Secs      int64          `json:"secs"`
	Result    string         `json:"result"`
	By        string         `json:"by"`
	Resumed   bool           `json:"resumed"`
	Acts      int64          `json:"acts"`
	Redraws   int64          `json:"redraws"`
	Rules     int64          `json:"rules"`
	Undos     int64          `json:"undos"`
	Refused   int64          `json:"refused"`
	Turns     int64          `json:"turns"`
	WaitMs    int64          `json:"waitMs"`
	WaitMaxMs int64          `json:"waitMaxMs"`
	What      string         `json:"what"`
	Key       string         `json:"key"`
	Value     string         `json:"value"`
	Fails     int64          `json:"fails"`
	Dropped   int64          `json:"dropped"`
}

// What a line of the helper holds (helper/diary.go): a time, a kind of the list, numbers from 0 to 2^40, and
// short words of letters and digits. Every text the report prints has passed wordRx or appRx.
const (
	maxLine = 2048
	maxNum  = 1 << 40
)

var (
	timeRx = regexp.MustCompile(`^[0-9]{4}-[01][0-9]-[0-3][0-9]T[0-2][0-9]:[0-5][0-9]:[0-6][0-9]$`)
	appRx  = regexp.MustCompile(`^(dev|[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3})$`)
	wordRx = regexp.MustCompile(`^[A-Za-z0-9]{1,24}$`)
	kinds  = map[string]bool{"open": true, "close": true, "start": true, "end": true, "left": true, "error": true,
		"setting": true, "room": true}
)

func (e *event) ok() bool {
	if e.V != 1 || !kinds[e.K] || !timeRx.MatchString(e.T) || (e.App != "" && !appRx.MatchString(e.App)) {
		return false
	}
	for _, w := range []string{e.Game, e.Link, e.Result, e.By, e.What, e.Key, e.Value} {
		if w != "" && !wordRx.MatchString(w) {
			return false
		}
	}
	for _, w := range e.Seats {
		if !wordRx.MatchString(w) {
			return false
		}
	}
	for _, n := range []int64{e.Secs, e.Acts, e.Redraws, e.Rules, e.Undos, e.Refused, e.Turns, e.WaitMs, e.WaitMaxMs,
		e.Fails, e.Dropped} {
		if n < 0 || n > maxNum {
			return false
		}
	}
	for _, n := range e.Levels {
		if n < 0 || n > maxNum {
			return false
		}
	}
	return len(e.Seats) <= 16 && len(e.Levels) <= 16
}

type game struct {
	id                                     string
	opens, ends, lefts, early              int
	endSecs                                []int64
	playSecs                               int64
	acts, refused, redraws, undos, rules   int64
	turns, waitMs, waitMax                 int64
	levels                                 map[string]int // "3" from the sheet's level, "tablet 3" from a tablet seat
	errors                                 map[string]int
	wins, losses, draws, noResult, vsTable int
}

type report struct {
	files                []string
	lines, bad           int
	first, last          string
	apps                 map[string]int
	appOpens, closes     int
	fails, dropped       int64
	settings, room, errs map[string]int
	games                map[string]*game
}

func main() {
	if len(os.Args) < 2 || strings.HasPrefix(os.Args[1], "-") {
		fmt.Fprintln(os.Stderr, "usage: tools/diary-report <folder with _diary.jsonl | diary files ...>")
		os.Exit(2)
	}
	files, err := diaryFiles(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "diary-report:", err)
		os.Exit(1)
	}
	r, err := read(files)
	if err != nil {
		fmt.Fprintln(os.Stderr, "diary-report:", err)
		os.Exit(1)
	}
	r.write(os.Stdout)
}

// diaryFiles: a folder gives its _diary.1.jsonl (the older) and _diary.jsonl, in that order; files go as named.
func diaryFiles(args []string) ([]string, error) {
	var out []string
	for _, a := range args {
		fi, err := os.Stat(a)
		if err != nil {
			return nil, err
		}
		if !fi.IsDir() {
			out = append(out, a)
			continue
		}
		for _, name := range []string{"_diary.1.jsonl", "_diary.jsonl"} {
			if _, err := os.Stat(filepath.Join(a, name)); err == nil {
				out = append(out, filepath.Join(a, name))
			}
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no diary file in %s", strings.Join(args, " "))
	}
	return out, nil
}

func read(files []string) (*report, error) {
	r := &report{files: files, apps: map[string]int{}, settings: map[string]int{}, room: map[string]int{},
		errs: map[string]int{}, games: map[string]*game{}}
	for _, f := range files {
		h, err := os.Open(f)
		if err != nil {
			return nil, err
		}
		err = r.readFrom(h)
		h.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %v", f, err)
		}
	}
	return r, nil
}

func (r *report) readFrom(in io.Reader) error {
	rd := bufio.NewReaderSize(in, 2*maxLine)
	long := false // inside a line longer than the reader holds: it counts once, as one that did not read
	for {
		ln, err := rd.ReadSlice('\n')
		if err == bufio.ErrBufferFull {
			long = true
			continue
		}
		if err != nil && err != io.EOF {
			return err
		}
		if long || len(strings.TrimSpace(string(ln))) > 0 {
			r.lines++
			var e event
			if long || len(ln) > maxLine+1 || json.Unmarshal(ln, &e) != nil || !e.ok() {
				r.bad++
			} else {
				r.add(e)
			}
		}
		long = false
		if err == io.EOF {
			return nil
		}
	}
}

func (r *report) game(id string) *game {
	g := r.games[id]
	if g == nil {
		g = &game{id: id, levels: map[string]int{}, errors: map[string]int{}}
		r.games[id] = g
	}
	return g
}

func (r *report) add(e event) {
	if r.first == "" || e.T < r.first {
		r.first = e.T
	}
	if e.T > r.last {
		r.last = e.T
	}
	switch e.K {
	case "open":
		r.appOpens++
		r.apps[e.App]++
	case "close":
		r.closes++
		r.fails += e.Fails
		r.dropped += e.Dropped
	case "setting":
		r.settings[e.Key+" "+e.Value]++
	case "room":
		r.room[e.What]++
	case "error":
		r.errs[e.What]++
		if e.Game != "" {
			r.game(e.Game).errors[e.What]++
		}
	case "start":
		if e.Game == "" {
			return
		}
		g := r.game(e.Game)
		g.opens++
		if l, ok := e.Opts["level"].(float64); ok && l >= 0 && l <= 1_000_000 && l == math.Trunc(l) {
			g.levels[strconv.Itoa(int(l))]++
		}
		for _, l := range e.Levels {
			g.levels["tablet "+strconv.FormatInt(l, 10)]++
		}
	case "end", "left":
		if e.Game == "" {
			return
		}
		g := r.game(e.Game)
		g.playSecs += e.Secs
		g.acts += e.Acts
		g.refused += e.Refused
		g.redraws += e.Redraws
		g.undos += e.Undos
		g.rules += e.Rules
		g.turns += e.Turns
		g.waitMs += e.WaitMs
		g.waitMax = max(g.waitMax, e.WaitMaxMs)
		if e.K == "end" {
			g.ends++
			g.endSecs = append(g.endSecs, e.Secs)
			switch e.Result {
			case "win":
				g.wins++
			case "loss":
				g.losses++
			case "draw":
				g.draws++
			default:
				g.noResult++
			}
			return
		}
		g.lefts++
		if e.Secs < 60 {
			g.early++
		}
	}
}

// trouble: the signs that a game is hard to use, summed. Each early leave and each error counts 1, any other
// leave before the end 1/2, a Redraw tap 1/5, a refused tap 1/10, an Undo 1/20.
func (g *game) trouble() float64 {
	errs := 0
	for _, n := range g.errors {
		errs += n
	}
	return float64(g.early) + float64(errs) + float64(g.lefts-g.early)/2 + float64(g.redraws)/5 +
		float64(g.refused)/10 + float64(g.undos)/20
}

func (g *game) hours() float64 { return float64(g.playSecs) / 3600 }

func perHour(n int64, h float64) string {
	if h <= 0 {
		return "-"
	}
	return strconv.FormatFloat(float64(n)/h, 'f', 1, 64)
}

func share(n, of int) string {
	if of <= 0 {
		return "-"
	}
	return strconv.Itoa(int(math.Round(100*float64(min(n, of))/float64(of)))) + "%"
}

func median(xs []int64) string {
	if len(xs) == 0 {
		return "-"
	}
	s := append([]int64{}, xs...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	m := float64(s[len(s)/2])
	if len(s)%2 == 0 {
		m = float64(s[len(s)/2-1]+s[len(s)/2]) / 2
	}
	if m < 60 {
		return strconv.Itoa(int(m)) + " s"
	}
	return strconv.FormatFloat(m/60, 'f', 1, 64) + " min"
}

// counted: "a 3, b 1", the most first, then by name.
func counted(m map[string]int) string {
	if len(m) == 0 {
		return "-"
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if m[keys[i]] != m[keys[j]] {
			return m[keys[i]] > m[keys[j]]
		}
		return keys[i] < keys[j]
	})
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = k + " ×" + strconv.Itoa(m[k])
	}
	return strings.Join(parts, ", ")
}

func (r *report) write(w io.Writer) {
	fmt.Fprintln(w, "Play diary report")
	fmt.Fprintf(w, "Files: %s\n", strings.Join(r.files, ", "))
	fmt.Fprintf(w, "Lines: %d (%d did not read)\n", r.lines, r.bad)
	if r.first != "" {
		fmt.Fprintf(w, "From %s to %s\n", strings.Replace(r.first, "T", " ", 1), strings.Replace(r.last, "T", " ", 1))
	}
	var secs int64
	for _, g := range r.games {
		secs += g.playSecs
	}
	fmt.Fprintf(w, "Play: %.1f hours in %d games; the app opened %d times (versions: %s), closed %d times\n",
		float64(secs)/3600, len(r.games), r.appOpens, counted(r.apps), r.closes)
	fmt.Fprintf(w, "Errors: %s\n", counted(r.errs))
	fmt.Fprintf(w, "Settings changed: %s\n", counted(r.settings))
	fmt.Fprintf(w, "Game room: %s\n", counted(r.room))
	if r.fails > 0 || r.dropped > 0 {
		fmt.Fprintf(w, "The diary itself: %d writes failed, %d events dropped\n", r.fails, r.dropped)
	}

	ids := make([]string, 0, len(r.games))
	for id := range r.games {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		a, b := r.games[ids[i]], r.games[ids[j]]
		if a.opens != b.opens {
			return a.opens > b.opens
		}
		return a.id < b.id
	})
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Per game (most opened first). Opened: games begun; finished and left in the first minute: shares of them;")
	fmt.Fprintln(w, "time: the median time to the end; refused and Redraw: per hour of play.")
	fmt.Fprintf(w, "%-14s %6s %8s %9s %10s %8s %7s %6s %6s\n", "game", "opened", "finished", "time", "left <1min",
		"refused", "Redraw", "Undo", "Rules")
	for _, id := range ids {
		g := r.games[id]
		h := g.hours()
		fmt.Fprintf(w, "%-14s %6d %8s %9s %10s %8s %7s %6d %6d\n", id, g.opens, share(g.ends, g.opens), median(g.endSecs),
			share(g.early, g.opens), perHour(g.refused, h), perHour(g.redraws, h), g.undos, g.rules)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Per game: results, levels chosen (the sheet's level; \"tablet N\": a tablet seat's level), errors")
	for _, id := range ids {
		g := r.games[id]
		wait := ""
		if g.waitMax > 0 {
			wait = fmt.Sprintf("; waited for the tablet %.0f s in all, %.1f s at most", float64(g.waitMs)/1000, float64(g.waitMax)/1000)
		}
		fmt.Fprintf(w, "%s: won %d, lost %d, drawn %d, no one result %d; levels: %s; errors: %s; turns %d%s\n",
			id, g.wins, g.losses, g.draws, g.noResult, counted(g.levels), counted(g.errors), g.turns, wait)
	}

	sort.SliceStable(ids, func(i, j int) bool { return r.games[ids[i]].trouble() > r.games[ids[j]].trouble() })
	fmt.Fprintln(w)
	fmt.Fprintln(w, "The ten games with the most signs of trouble (early leave or error 1, other leave 1/2, Redraw 1/5,")
	fmt.Fprintln(w, "refused tap 1/10, Undo 1/20):")
	for i, id := range ids {
		g := r.games[id]
		if i == 10 || g.trouble() == 0 {
			break
		}
		errs := 0
		for _, n := range g.errors {
			errs += n
		}
		fmt.Fprintf(w, "%2d. %-14s %6.2f  (left early %d, left later %d, errors %d, Redraw %d, refused %d, Undo %d)\n",
			i+1, id, g.trouble(), g.early, g.lefts-g.early, errs, g.redraws, g.refused, g.undos)
	}
}
