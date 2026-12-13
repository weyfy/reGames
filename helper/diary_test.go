//go:build diary

package main

// The play diary in a diary build (go test -tags diary ./helper/; ./build.sh test runs it).

import (
	"bytes"
	"context"
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

// picky is a stand-in game whose view is its New sheet's options, and which says no to a "word" act with the
// word in its answer, as a word game would.
type picky struct{ V json.RawMessage }

func (g *picky) View() any { return g.V }
func (g *picky) Act(raw json.RawMessage) error {
	var m struct {
		Word string `json:"word"`
	}
	if json.Unmarshal(raw, &m) == nil && m.Word != "" {
		return kit.Errorf("%s is not a word", m.Word)
	}
	return nil
}
func (g *picky) Save() ([]byte, error) { return g.V, nil }

func pickyDef(id string) kit.Def {
	return kit.Def{ID: id, Title: "Picky",
		New: func(opts json.RawMessage, _ *rand.Rand) (kit.Game, error) {
			var m map[string]any
			if json.Unmarshal(opts, &m) == nil && m["broken"] == true {
				return nil, kit.Errorf("Cleo's sheet does not work")
			}
			return &picky{V: append(json.RawMessage{}, opts...)}, nil
		},
		Load: func(data []byte) (kit.Game, error) { return &picky{V: append(json.RawMessage{}, data...)}, nil }}
}

type diaryRig struct {
	t   *testing.T
	dir string
	k   *typedSink
	s   *server
	at  time.Time
}

func newDiaryRig(t *testing.T, dir string) *diaryRig {
	r := &diaryRig{t: t, dir: dir, k: &typedSink{}, at: time.Date(2026, 12, 4, 20, 15, 0, 0, time.Local)}
	r.s = newServer([]kit.Def{shownDef("fourrow"), shownDef("patience"), pickyDef("words")}, dir, r.k.out)
	r.s.now = func() time.Time { return r.at }
	r.s.handle(inReady, `{}`)
	return r
}

func (r *diaryRig) wait(d time.Duration) { r.at = r.at.Add(d) }

func (r *diaryRig) send(typ uint32, body string) {
	r.t.Helper()
	r.s.handle(typ, body)
	r.s.wg.Wait()
}

// state: the diary's answer to the screen (message 107).
func (r *diaryRig) state() (built, on bool, size int64) {
	r.t.Helper()
	body, n := r.k.last(outDiary)
	if n == 0 {
		r.t.Fatal("no diary message")
	}
	var m struct {
		Built, On bool
		Bytes     int64
	}
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		r.t.Fatal(err)
	}
	return m.Built, m.On, m.Bytes
}

func (r *diaryRig) file(name string) []byte {
	r.t.Helper()
	b, err := os.ReadFile(filepath.Join(r.dir, name))
	if err != nil {
		r.t.Fatal(err)
	}
	return b
}

// lines: the diary's events, each checked as the diary reads its own file.
func (r *diaryRig) lines() []map[string]any {
	r.t.Helper()
	data := r.file(diaryFile)
	if !validDiary(data) {
		r.t.Fatalf("the diary does not read as a diary:\n%s", data)
	}
	var out []map[string]any
	for _, ln := range bytes.Split(bytes.TrimSuffix(data, []byte("\n")), []byte("\n")) {
		var m map[string]any
		if err := json.Unmarshal(ln, &m); err != nil {
			r.t.Fatal(err)
		}
		out = append(out, m)
	}
	return out
}

func kindsOf(ls []map[string]any) string {
	var ks []string
	for _, l := range ls {
		ks = append(ks, l["k"].(string))
	}
	return strings.Join(ks, " ")
}

func diaryFiles(t *testing.T, dir string) []string {
	t.Helper()
	m, err := filepath.Glob(filepath.Join(dir, "_diary*"))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// The whole flow with names, a room, typed words and codes on the way: the diary keeps none of them, only its
// own fixed words and numbers.
func TestDiaryKeepsNoNamesOrText(t *testing.T) {
	dir := t.TempDir()
	r := newDiaryRig(t, dir)
	if built, on, _ := r.state(); !built || on {
		t.Fatalf("a diary build starts with the diary off: built %v on %v", built, on)
	}
	r.send(inDiary, `{"do":"on"}`)
	r.send(inDiary, `{"do":"hello","side":true}`)
	r.send(inRoom, `{"address":"Dan's room at anna-house.example:7070"}`)

	// A game against the tablet with names on the sheet, a free word, a code and a seed.
	r.send(inOpen, `{"game":"words"}`)
	r.send(inNew, `{"game":"words","opts":{"mode":"tablet","level":3,"lang":"en","short":true,"name":"Anna",`+
		`"word":"Zebrafish","code":"QX7K2P","seed":99,"side":"Ben",`+
		`"players":[{"name":"Anna","tablet":false},{"name":"Ben","tablet":true,"level":3}]}}`)
	r.wait(20 * time.Second)
	r.send(inAct, `{"game":"words","act":{"word":"Xylophone"}}`) // refused: the answer names the word
	r.send(inAct, `{"game":"words","act":{"undo":true}}`)
	r.send(inDiary, `{"do":"redraw"}`)
	r.send(inDiary, `{"do":"redraw"}`)
	r.send(inDiary, `{"do":"turn","side":false}`)
	r.send(inLeave, `{"game":"words"}`) // the Rules
	r.send(inOpen, `{"game":"words"}`)
	r.send(inDiary, `{"do":"setting","key":"cardBack","value":"stripes"}`)
	r.send(inDiary, `{"do":"setting","key":"cardBack","value":"Cleo"}`)       // not a value of the list: dropped
	r.send(inDiary, `{"do":"setting","key":"dungeonLook","value":"stripes"}`) // another setting's value: dropped
	r.send(inDiary, `{"do":"setting","key":"Anna","value":"on"}`)             // not a setting: dropped
	r.send(inNew, `{"game":"words","opts":{"broken":true,"name":"Cleo"}}`)
	r.wait(3 * time.Minute)
	r.send(inEnd, `{"game":"words","result":"win","top":5,"me":"Anna","other":"Ben"}`)
	r.send(inLeave, `{"game":"words","back":true}`)

	// A shown game: its view carries names; left in its first minute with a save.
	r.send(inOpen, `{"game":"fourrow"}`)
	r.send(inAct, `{"game":"fourrow","act":{"mode":"two","players":[{"name":"Cleo"},{"name":"Dan"}],"note":"Dan's turn"}}`)
	r.wait(30 * time.Second)
	r.send(inLeave, `{"game":"fourrow","back":true}`)
	r.s.diaryRoom("on")
	r.wait(time.Minute)
	r.s.diaryRoom("offline")
	r.wait(time.Minute)
	r.s.diaryRoom("on")
	r.s.stop()

	data := r.file(diaryFile)
	for _, word := range []string{"Anna", "Ben", "Cleo", "Dan", "Zebrafish", "Xylophone", "QX7K2P", "anna-house",
		"7070", "not a word", "sheet", "\"99\"", "seed", "name", "note", "players", `"word"`} {
		if bytes.Contains(data, []byte(word)) {
			t.Errorf("the diary holds %q:\n%s", word, data)
		}
	}
	ls := r.lines()
	if got, want := kindsOf(ls), "setting open error start setting error end start left room room room close"; got != want {
		t.Errorf("the events:\n got %s\nwant %s\n%s", got, want, data)
	}
	var start, end map[string]any
	for _, l := range ls {
		if l["k"] == "start" && l["game"] == "words" && start == nil {
			start = l
		}
		if l["k"] == "end" {
			end = l
		}
	}
	if start == nil || end == nil {
		t.Fatalf("no start or end of words:\n%s", data)
	}
	opts, _ := json.Marshal(start["opts"])
	if string(opts) != `{"lang":"en","level":3,"mode":"tablet","short":true}` {
		t.Errorf("the choices kept: %s", opts)
	}
	if s, _ := json.Marshal(start["seats"]); string(s) != `["person","tablet"]` {
		t.Errorf("the seats: %s", s)
	}
	if l, _ := json.Marshal(start["levels"]); string(l) != `[3]` {
		t.Errorf("the levels: %s", l)
	}
	for k, want := range map[string]float64{"secs": 200, "acts": 1, "refused": 1, "undos": 1, "redraws": 2, "rules": 1, "turns": 1} {
		if end[k] != want {
			t.Errorf("end %s = %v, want %v:\n%s", k, end[k], want, data)
		}
	}
	if end["result"] != "win" {
		t.Errorf("end result %v", end["result"])
	}
}

// diaryAdd takes fixed words and numbers only: a free string, a game not in this build, a wrong type or a
// number out of range drops the event.
func TestDiaryAddRefusesText(t *testing.T) {
	r := newDiaryRig(t, t.TempDir())
	r.send(inDiary, `{"do":"on"}`)
	bad := [][]dField{
		{dPick(fGame, "Anna")},
		{dPick(fGame, "chess")}, // not in this build
		{dPick(fWhat, "Ben's tablet")},
		{dPick(fApp, "1.2.3 Cleo")},
		{dPicks(fSeats, []string{"person", "Dan"})},
		{dNum(fSecs, -1)},
		{dNum(fWinner, 64)},
		{dNums(fLevels, []int64{3, 12})},
		{dFlag(fSecs, true)},
		{dNum(fGame, 3)},
		{dNum(fSecs, 1), dNum(fSecs, 2)},
		{{k: fOpts, t: 6, opts: []dOpt{{key: "name", t: 3, s: "anna"}}}},
		{{k: fOpts, t: 6, opts: []dOpt{{key: "mode", t: 3, s: "Anna Ben"}}}},
		{{k: fKeyEnd, t: 1}},
	}
	for i, fs := range bad {
		if err := r.s.diaryAdd(evError, fs...); err == nil {
			t.Errorf("event %d went in", i)
		}
	}
	if err := r.s.diaryAdd(dKind(99)); err == nil {
		t.Error("an unknown kind went in")
	}
	if err := r.s.diaryAdd(evError, dPick(fWhat, "fault"), dPick(fGame, "fourrow")); err != nil {
		t.Fatal(err)
	}
	r.s.stop()
	if got := kindsOf(r.lines()); got != "setting error close" {
		t.Fatalf("the events: %s", got)
	}
}

// Off (the default) writes nothing and makes no file; off again stops at once and drops what waits.
func TestDiaryOff(t *testing.T) {
	dir := t.TempDir()
	r := newDiaryRig(t, dir)
	r.send(inDiary, `{"do":"hello"}`)
	r.send(inOpen, `{"game":"fourrow"}`)
	r.send(inAct, `{"game":"fourrow","act":{"a":1}}`)
	r.send(inLeave, `{"game":"fourrow","back":true}`)
	if err := r.s.diaryAdd(evError, dPick(fWhat, "fault")); err != nil {
		t.Fatal(err)
	}
	r.s.stop()
	if f := diaryFiles(t, dir); len(f) != 0 {
		t.Fatalf("an off diary made %v", f)
	}

	r = newDiaryRig(t, dir)
	r.send(inDiary, `{"do":"on"}`)
	if _, on, _ := r.state(); !on {
		t.Fatal("on did not reach the helper")
	}
	r.send(inDiary, `{"do":"hello"}`)
	r.send(inOpen, `{"game":"fourrow"}`)
	r.send(inAct, `{"game":"fourrow","act":{"a":1}}`) // waits in memory: no end, leave or close yet
	if _, err := os.Stat(filepath.Join(dir, diaryFile)); !os.IsNotExist(err) {
		t.Fatalf("written before its time: %v", err)
	}
	r.send(inDiary, `{"do":"off"}`)
	if _, on, _ := r.state(); on {
		t.Fatal("off did not reach the helper")
	}
	r.send(inLeave, `{"game":"fourrow","back":true}`)
	r.s.stop()
	if f := diaryFiles(t, dir); len(f) != 0 {
		t.Fatalf("an off diary wrote %v", f)
	}

	// The switch is kept: on stays on after a restart, until off.
	r = newDiaryRig(t, dir)
	r.send(inDiary, `{"do":"on"}`)
	r.s.stop()
	r = newDiaryRig(t, dir)
	if _, on, _ := r.state(); !on {
		t.Fatal("on did not stay on")
	}
	before := r.file(diaryFile)
	r.send(inDiary, `{"do":"off"}`)
	r.send(inOpen, `{"game":"fourrow"}`)
	r.send(inLeave, `{"game":"fourrow","back":true}`)
	r.s.stop()
	if after := r.file(diaryFile); !bytes.Equal(before, after) {
		t.Fatalf("off wrote:\n%s", after[len(before):])
	}
}

// Delete removes the diary, the older file and what was put aside; the switch stays.
func TestDiaryDelete(t *testing.T) {
	dir := t.TempDir()
	r := newDiaryRig(t, dir)
	r.send(inDiary, `{"do":"on"}`)
	for _, name := range []string{diaryOld, diaryFile + ".bad", diaryFile + ".bad.2"} {
		os.WriteFile(filepath.Join(dir, name), []byte("old\n"), 0o600)
	}
	r.send(inOpen, `{"game":"fourrow"}`)
	r.send(inLeave, `{"game":"fourrow","back":true}`)
	r.send(inReady, `{}`)
	if _, _, n := r.state(); n == 0 {
		t.Fatal("the diary is empty")
	}
	r.send(inDiary, `{"do":"delete"}`)
	if _, on, n := r.state(); !on || n != 0 {
		t.Fatalf("after delete: on %v, %d bytes", on, n)
	}
	if f := diaryFiles(t, dir); len(f) != 1 || filepath.Base(f[0]) != diaryOn {
		t.Fatalf("left after delete: %v", f)
	}
}

// At 1 MB the diary moves to _diary.1.jsonl, the older one goes: never more than two files, each under 1 MB.
func TestDiarySizeLimit(t *testing.T) {
	dir := t.TempDir()
	r := newDiaryRig(t, dir)
	r.send(inDiary, `{"do":"on"}`)
	line := `{"v":1,"t":"2026-12-04T20:15:00","k":"error","what":"fault","game":"patience"}` + "\n"
	full := bytes.Repeat([]byte(line), (diaryMax-200)/len(line))
	for round := 0; round < 3; round++ {
		// The diary is nearly full: the next game's lines go to a new file.
		mark := []byte(strings.Replace(line, "20:15:00", "20:15:0"+string(rune('1'+round)), 1))
		os.WriteFile(filepath.Join(dir, diaryFile), append(append([]byte{}, mark...), full...), 0o600)
		r.send(inOpen, `{"game":"patience"}`)
		r.send(inAct, `{"game":"patience","act":{"a":1}}`)
		r.wait(time.Minute)
		r.send(inLeave, `{"game":"patience","back":true}`)
		var names []string
		for _, f := range diaryFiles(t, dir) {
			names = append(names, filepath.Base(f))
			fi, err := os.Stat(f)
			if err != nil {
				t.Fatal(err)
			}
			if strings.HasSuffix(f, "jsonl") && (fi.Size() > diaryMax || fi.Size() == 0) {
				t.Fatalf("%s holds %d bytes", f, fi.Size())
			}
		}
		if strings.Join(names, " ") != "_diary.1.jsonl _diary.jsonl _diary.on" {
			t.Fatalf("round %d: %v", round, names)
		}
		// The older file is this round's full one: the one before it went.
		if old := r.file(diaryOld); !bytes.HasPrefix(old, mark) || !validDiary(old) {
			t.Fatalf("round %d: the older file is not the full one", round)
		}
		if got := kindsOf(r.lines()); !strings.HasSuffix(got, "start left") || len(got) > len("setting start left") {
			t.Fatalf("round %d: the new file holds %s", round, got)
		}
	}
}

// Events wait in memory: a tap or a setting is written with the next end, leave or close, or after a minute.
func TestDiaryWritesOnceAMinute(t *testing.T) {
	dir := t.TempDir()
	r := newDiaryRig(t, dir)
	r.send(inDiary, `{"do":"on"}`)
	r.send(inDiary, `{"do":"hello"}`)
	r.send(inOpen, `{"game":"fourrow"}`)
	p := filepath.Join(dir, diaryFile)
	for i := 0; i < 30; i++ {
		r.send(inAct, `{"game":"fourrow","act":{"a":1}}`)
		r.send(inDiary, `{"do":"setting","key":"colour","value":"on"}`)
		r.wait(time.Second)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatal("written within the minute")
	}
	r.wait(time.Minute)
	r.send(inDiary, `{"do":"setting","key":"colour","value":"off"}`)
	if _, err := os.Stat(p); err != nil {
		t.Fatal("not written after a minute")
	}
}

// A file in the diary's place that is not a diary (another app's, a broken line, a foreign version) is put
// aside whole and a new diary starts.
func TestDiaryPutsAsideAForeignFile(t *testing.T) {
	for name, old := range map[string]string{
		"text":    "Anna's shopping list\n",
		"broken":  `{"v":1,"t":"2026-12-04T20:15:00","k":"open"}` + "\n" + `{"v":1,"t":"2026-12-04T20:`,
		"version": `{"v":2,"t":"2026-12-04T20:15:00","k":"open"}` + "\n",
		"key":     `{"v":1,"t":"2026-12-04T20:15:00","k":"open","name":"Ben"}` + "\n",
		"kind":    `{"v":1,"t":"2026-12-04T20:15:00","k":"chat"}` + "\n",
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			os.WriteFile(filepath.Join(dir, diaryFile), []byte(old), 0o600)
			r := newDiaryRig(t, dir)
			r.send(inDiary, `{"do":"on"}`)
			r.s.stop()
			if got := string(r.file(diaryFile + ".bad")); got != old {
				t.Fatalf("put aside: %q", got)
			}
			if got := kindsOf(r.lines()); got != "setting close" {
				t.Fatalf("the new diary: %s", got)
			}
		})
	}
	// A diary of its own version goes on.
	dir := t.TempDir()
	r := newDiaryRig(t, dir)
	r.send(inDiary, `{"do":"on"}`)
	r.s.stop()
	r = newDiaryRig(t, dir)
	r.s.stop()
	if got := kindsOf(r.lines()); got != "setting close close" {
		t.Fatalf("the diary did not go on: %s", got)
	}
}

// A diary that can not be written never stops a game: the game goes on, the failures are counted.
func TestDiaryWriteFailsGameGoesOn(t *testing.T) {
	base := t.TempDir()
	r := newDiaryRig(t, base)
	r.send(inDiary, `{"do":"on"}`)
	// The diary's file turns into something no line can be added to (a folder in its place, after the check).
	os.Mkdir(filepath.Join(base, diaryFile), 0o700)
	r.s.diary.checked = true
	r.send(inOpen, `{"game":"fourrow"}`)
	r.send(inAct, `{"game":"fourrow","act":{"won":0}}`)
	r.send(inLeave, `{"game":"fourrow","back":true}`)
	body, _ := r.k.last(outView)
	if !strings.Contains(body, `"won":0`) {
		t.Fatalf("the game did not go on: %s", body)
	}
	if r.s.diary.fails == 0 {
		t.Fatal("no failure counted")
	}
	if len(r.s.diary.pend) == 0 {
		t.Fatal("the events did not wait for the next write")
	}
}

// The New sheet's choices: the allow list, and the words only of the sheets' own lower-case form.
func TestDiaryOptsAllowList(t *testing.T) {
	f := dOptsOf(json.RawMessage(`{"level":4,"size":"big","today":true,"name":"Anna","code":"abc","lang":"De",` +
		`"rounds":2.5,"deals":-1,"mode":"x123456789012","players":[1],"opts":{"level":2},"seen":["a"]}`))
	var keys []string
	for _, o := range f.opts {
		keys = append(keys, o.key)
	}
	if got := strings.Join(keys, " "); got != "level size today" {
		t.Fatalf("kept %s", got)
	}
	if f := dOptsOf(json.RawMessage(`[1,2]`)); len(f.opts) != 0 {
		t.Fatal("a list read as choices")
	}
	// A game reads its sheet without regard to capitals, the last key wins: a key that is there twice goes.
	f = dOptsOf(json.RawMessage(`{"mode":"tablet","level":1,"side":"anna","Side":"w","clock":140395,"Clock":0,` +
		`"NoJump":true,"noJump":false}`))
	keys = nil
	for _, o := range f.opts {
		keys = append(keys, o.key)
	}
	if got := strings.Join(keys, " "); got != "level mode" {
		t.Fatalf("with keys twice in other capitals kept %s", got)
	}
}

// Off keeps nothing for later: what waited before Off, the time in the room while Off and a hint set while Off
// do not reach the file after On again in the same run.
func TestDiaryOffKeepsNothingForLater(t *testing.T) {
	dir := t.TempDir()
	r := newDiaryRig(t, dir)
	r.send(inDiary, `{"do":"on"}`)
	r.send(inDiary, `{"do":"hello"}`)
	r.send(inOpen, `{"game":"fourrow"}`)
	r.send(inAct, `{"game":"fourrow","act":{"a":1}}`)
	r.send(inDiary, `{"do":"off"}`)
	if n := len(r.s.diary.pend); n != 0 {
		t.Fatalf("%d events wait after Off", n)
	}
	r.s.diaryRoom("on") // with the other tablet for an hour, the diary off
	r.s.diaryHint("link")
	r.wait(time.Hour)
	r.send(inDiary, `{"do":"on"}`)
	r.wait(10 * time.Second)
	r.s.diaryRoom("offline")
	r.wait(20 * time.Second)
	r.s.diaryRoom("on")
	r.s.diaryError("Cleo's own words")
	r.s.stop()
	ls := r.lines()
	if got, want := kindsOf(ls), "setting room room error close"; got != want {
		t.Fatalf("the events:\n got %s\nwant %s\n%s", got, want, r.file(diaryFile))
	}
	if ls[1]["what"] != "lost" || ls[1]["secs"] != float64(10) || ls[2]["what"] != "back" || ls[2]["secs"] != float64(20) {
		t.Errorf("the room lines hold time from before On: %v %v", ls[1], ls[2])
	}
	if ls[3]["what"] != "other" {
		t.Errorf("a hint from the time Off named the error: %v", ls[3])
	}
}

// The switch is its file, and the screen hears what is true: an Off whose file stays is still On, an On whose
// file can not be made is still Off, a link in the file's place is no switch.
func TestDiarySwitchSaysWhatIsTrue(t *testing.T) {
	dir := t.TempDir()
	r := newDiaryRig(t, dir)
	r.send(inDiary, `{"do":"on"}`)
	// The file can not be removed: a folder with something in it stands in its place.
	os.Remove(filepath.Join(dir, diaryOn))
	os.MkdirAll(filepath.Join(dir, diaryOn, "x"), 0o700)
	r.send(inDiary, `{"do":"off"}`)
	if _, on, _ := r.state(); !on {
		t.Fatal("Off said off while its file stays")
	}
	os.RemoveAll(filepath.Join(dir, diaryOn))
	r.send(inDiary, `{"do":"off"}`)
	if _, on, _ := r.state(); on {
		t.Fatal("Off did not switch off")
	}

	// On where no file can be made.
	base := t.TempDir()
	os.WriteFile(filepath.Join(base, "plain-file"), nil, 0o600)
	r = newDiaryRig(t, base)
	r.s.diary.dir = filepath.Join(base, "plain-file", "sub")
	r.send(inDiary, `{"do":"on"}`)
	if _, on, _ := r.state(); on || r.s.diary.fails == 0 {
		t.Fatalf("On said on without its file (fails %d)", r.s.diary.fails)
	}

	// A link in the switch's place: off at the start, and On does not go through it.
	dir = t.TempDir()
	target := filepath.Join(t.TempDir(), "elsewhere")
	os.WriteFile(target, []byte("Anna's file\n"), 0o600)
	if err := os.Symlink(target, filepath.Join(dir, diaryOn)); err != nil {
		t.Skip("no links here")
	}
	r = newDiaryRig(t, dir)
	if _, on, _ := r.state(); on {
		t.Fatal("a link switched the diary on")
	}
	r.send(inDiary, `{"do":"on"}`)
	if _, on, _ := r.state(); on {
		t.Fatal("On went through a link")
	}
}

// A link in the diary's place is put aside and never written through.
func TestDiaryNeverWritesThroughALink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(t.TempDir(), "elsewhere")
	os.WriteFile(target, []byte("Anna's file\n"), 0o600)
	if err := os.Symlink(target, filepath.Join(dir, diaryFile)); err != nil {
		t.Skip("no links here")
	}
	r := newDiaryRig(t, dir)
	r.send(inDiary, `{"do":"on"}`)
	r.s.stop()
	if got, _ := os.ReadFile(target); string(got) != "Anna's file\n" {
		t.Fatalf("written through the link: %q", got)
	}
	if fi, err := os.Lstat(filepath.Join(dir, diaryFile)); err != nil || !fi.Mode().IsRegular() {
		t.Fatalf("no new diary beside the link: %v", err)
	}
	// And without the check before it: the append itself refuses a link.
	link := filepath.Join(dir, "link.jsonl")
	os.Symlink(target, link)
	if err := appendFile(dir, link, []byte("x\n")); err == nil {
		t.Fatal("the append followed a link")
	}
	if got, _ := os.ReadFile(target); string(got) != "Anna's file\n" {
		t.Fatalf("written through the link: %q", got)
	}
}

// A second helper on the same folder stops with the first one's Off: before each write the switch file is read.
func TestDiaryOffReachesASecondHelper(t *testing.T) {
	dir := t.TempDir()
	a := newDiaryRig(t, dir)
	a.send(inDiary, `{"do":"on"}`)
	b := newDiaryRig(t, dir)
	if _, on, _ := b.state(); !on {
		t.Fatal("the second helper did not read the switch")
	}
	a.send(inDiary, `{"do":"off"}`)
	b.send(inOpen, `{"game":"fourrow"}`)
	b.send(inLeave, `{"game":"fourrow","back":true}`)
	b.s.stop()
	a.s.stop()
	if f := diaryFiles(t, dir); len(f) != 0 {
		t.Fatalf("written after Off: %v", f)
	}
	b.send(inReady, `{}`)
	if _, on, _ := b.state(); on {
		t.Fatal("the second helper still says on")
	}
}

// No more than 400 events wait in memory: the oldest go and are counted.
func TestDiaryWaitingEventsHaveALimit(t *testing.T) {
	r := newDiaryRig(t, t.TempDir())
	r.send(inDiary, `{"do":"on"}`)
	d := r.s.diary
	for i := 0; i < 500; i++ {
		if err := d.add(r.at, false, evError, dPick(fWhat, "fault")); err != nil {
			t.Fatal(err)
		}
	}
	if len(d.pend) != diaryPend || d.dropped != 101 {
		t.Fatalf("%d wait, %d dropped", len(d.pend), d.dropped)
	}
}

// Two people at one tablet: the end card's word is not one person's, the diary keeps "none".
func TestDiarySharedTabletKeepsNoResult(t *testing.T) {
	for view, want := range map[string]string{`{"mode":"two","won":0}`: "none", `{"mode":"tablet","level":2,"won":0}`: "win"} {
		r := newDiaryRig(t, t.TempDir())
		r.send(inDiary, `{"do":"on"}`)
		r.send(inOpen, `{"game":"fourrow"}`)
		r.send(inAct, `{"game":"fourrow","act":`+view+`}`)
		r.send(inEnd, `{"game":"fourrow","result":"win"}`)
		r.s.stop()
		got := ""
		for _, l := range r.lines() {
			if l["k"] == "end" {
				got, _ = l["result"].(string)
			}
		}
		if got != want {
			t.Errorf("%s: result %q, want %q\n%s", view, got, want, r.file(diaryFile))
		}
	}
}

// The views' seats and winners.
func TestDiarySeatsAndWinner(t *testing.T) {
	for _, c := range []struct {
		view   string
		seats  string
		levels string
		winner int
		draw   bool
	}{
		{`{"players":[{"name":"Anna"},{"tablet":true,"level":4}],"won":1}`, "person tablet", "4", 1, false},
		{`{"mode":"tablet","level":2,"won":0}`, "person tablet", "2", 0, false},
		{`{"mode":"two","won":-1,"over":true}`, "person person", "", -1, true},
		{`{"players":[{"place":2},{"place":1},{"place":3}]}`, "person person person", "", 1, false},
		{`{"mode":"alone"}`, "person", "", -1, false},
		{`{"tie":true}`, "person", "", -1, true}, // a view that says no more: one person
		{`{"rank":[2,0,1]}`, "person", "", 2, false},
	} {
		var v map[string]any
		json.Unmarshal([]byte(c.view), &v)
		seats, levels := seatsOf(v)
		var ls []string
		for _, l := range levels {
			ls = append(ls, string(rune('0'+l)))
		}
		w, draw := winnerOf(v)
		if strings.Join(seats, " ") != c.seats || strings.Join(ls, " ") != c.levels || w != c.winner || draw != c.draw {
			t.Errorf("%s: seats %v levels %v winner %d draw %v", c.view, seats, levels, w, draw)
		}
	}
}

// What one hour of play costs: bytes written and writes, for the report.
func TestDiaryCostOfAnHour(t *testing.T) {
	dir := t.TempDir()
	r := newDiaryRig(t, dir)
	r.send(inDiary, `{"do":"on"}`)
	r.send(inDiary, `{"do":"hello"}`)
	writes := 0
	p := filepath.Join(dir, diaryFile)
	size := func() int64 {
		fi, err := os.Stat(p)
		if err != nil {
			return 0
		}
		return fi.Size()
	}
	last := size()
	// An hour of games of six minutes: a tap every ten seconds, a Redraw a minute, each game to its end.
	for game := 0; game < 10; game++ {
		r.send(inOpen, `{"game":"fourrow"}`)
		r.send(inNew, `{"game":"fourrow","opts":{"mode":"tablet","level":3}}`)
		for tap := 0; tap < 36; tap++ {
			r.wait(10 * time.Second)
			r.send(inAct, `{"game":"fourrow","act":{"mode":"tablet","level":3,"tap":`+string(rune('0'+tap%10))+`}}`)
			if tap%6 == 0 {
				r.send(inDiary, `{"do":"redraw"}`)
			}
			if n := size(); n != last {
				writes++
				last = n
			}
		}
		r.send(inAct, `{"game":"fourrow","act":{"mode":"tablet","level":3,"won":0}}`)
		r.send(inEnd, `{"game":"fourrow","result":"win","top":5}`)
		r.send(inLeave, `{"game":"fourrow","back":true}`)
		if n := size(); n != last {
			writes++
			last = n
		}
	}
	t.Logf("an hour of play: %d bytes, %d writes", size(), writes)
	if size() > 8000 || writes > 25 {
		t.Fatalf("an hour costs %d bytes in %d writes", size(), writes)
	}
}

// waiter is a stand-in game against the tablet: each tap of the person is answered by the tablet's move, which
// takes the time the test sets.
type waiter struct {
	due   bool
	think func()
}

func (g *waiter) View() any                     { return map[string]any{"mode": "tablet", "level": 2} }
func (g *waiter) Act(raw json.RawMessage) error { g.due = true; return nil }
func (g *waiter) Save() ([]byte, error)         { return []byte(`{}`), nil }
func (g *waiter) Think() func(context.Context) func() {
	if !g.due {
		return nil
	}
	return func(context.Context) func() {
		g.think()
		return func() { g.due = false }
	}
}

// The tablet's moves are counted, and the time the person waited for them: summed and the longest.
func TestDiaryCountsTheTabletsWait(t *testing.T) {
	dir := t.TempDir()
	r := &diaryRig{t: t, dir: dir, k: &typedSink{}, at: time.Date(2026, 12, 4, 20, 15, 0, 0, time.Local)}
	think := time.Duration(0)
	def := kit.Def{ID: "fourrow", Title: "Four",
		New: func(json.RawMessage, *rand.Rand) (kit.Game, error) {
			return &waiter{think: func() { r.at = r.at.Add(think) }}, nil
		},
		Load: func([]byte) (kit.Game, error) { return &waiter{think: func() { r.at = r.at.Add(think) }}, nil }}
	r.s = newServer([]kit.Def{def}, dir, r.k.out)
	r.s.now = func() time.Time { return r.at }
	r.send(inDiary, `{"do":"on"}`)
	r.send(inOpen, `{"game":"fourrow"}`)
	for _, ms := range []int{1500, 300, 4200} {
		think = time.Duration(ms) * time.Millisecond
		r.send(inAct, `{"game":"fourrow","act":{}}`)
	}
	r.send(inLeave, `{"game":"fourrow","back":true}`)
	ls := r.lines()
	left := ls[len(ls)-1]
	if left["k"] != "left" || left["acts"] != 3.0 || left["replies"] != 3.0 || left["waitMs"] != 6000.0 ||
		left["waitMaxMs"] != 4200.0 {
		t.Fatalf("the waits: %v", left)
	}
	if l, _ := json.Marshal(ls[len(ls)-2]["levels"]); string(l) != "[2]" {
		t.Fatalf("the start: %v", ls[len(ls)-2])
	}
}
