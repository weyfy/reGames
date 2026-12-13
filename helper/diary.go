//go:build diary

package main

// The play diary (docs/diary.md). Built only with the tag `diary` (DIARY=1 ./build.sh), and also then off until
// the person switches it on in Settings. It keeps on this tablet, in the app's data folder, one line of JSON per
// event in _diary.jsonl: which games were played, how long and how they ended, with counts of the taps that tell
// where a game is hard to use. It keeps no name, no typed text, no word, card or position, no code and no address:
// an event takes numbers, flags and values from fixed lists only (diaryAdd checks every field). Nothing is sent.
//
// Events wait in memory and are written at a game's end, on leaving a game, when the app closes, and otherwise at
// most once a minute. At 1 MB the file moves to _diary.1.jsonl (the older one goes). A file that does not read as
// a diary is put aside (_diary.jsonl.bad) and a new one starts. A write that fails is counted; no game waits for it.

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"gamespaper/kit"
	"gamespaper/link"
)

const diaryBuilt = true

const (
	diaryFile  = "_diary.jsonl"
	diaryOld   = "_diary.1.jsonl"
	diaryOn    = "_diary.on" // an empty file: the diary is on; no file: off
	diaryMax   = 1 << 20     // at this size the file moves to diaryOld
	diaryLine  = 2048        // the longest line
	diaryPend  = 400         // events held in memory at most (the oldest go first): 400 lines stay under 1 MB
	diaryEvery = time.Minute // the writes that no end, leave or close asks for: at most one a minute
	diaryV     = 1
	maxNum     = 1 << 40
)

var kindNames = [...]string{evOpen: "open", evClose: "close", evStart: "start", evEnd: "end", evLeft: "left",
	evError: "error", evSetting: "setting", evRoom: "room"}

// The fields: each key's name and the type it takes (1 num, 2 flag, 3 pick, 4 nums, 5 picks, 6 opts).
var keyNames = [fKeyEnd]string{fGame: "game", fApp: "app", fDiary: "diary", fSide: "side", fOpts: "opts",
	fSeats: "seats", fLevels: "levels", fLink: "link", fSecs: "secs", fActs: "acts", fReplies: "replies",
	fResult: "result", fWinner: "winner", fDraw: "draw", fResumed: "resumed", fSaved: "saved", fBy: "by",
	fRedraws: "redraws", fRules: "rules", fUndos: "undos", fRefused: "refused", fTurns: "turns",
	fWaitMs: "waitMs", fWaitMaxMs: "waitMaxMs", fWhat: "what", fKey: "key", fValue: "value", fFails: "fails",
	fDropped: "dropped"}

var keyTypes = [fKeyEnd]uint8{fGame: 3, fApp: 3, fDiary: 2, fSide: 2, fOpts: 6, fSeats: 5, fLevels: 4, fLink: 3,
	fSecs: 1, fActs: 1, fReplies: 1, fResult: 3, fWinner: 1, fDraw: 2, fResumed: 2, fSaved: 2, fBy: 3,
	fRedraws: 1, fRules: 1, fUndos: 1, fRefused: 1, fTurns: 1, fWaitMs: 1, fWaitMaxMs: 1, fWhat: 3, fKey: 3,
	fValue: 3, fFails: 1, fDropped: 1}

// diaryPicks: the fixed list of each pick field (fGame: this build's games; fApp: a version number).
var diaryPicks = map[dKey][]string{
	fSeats:  {"person", "tablet"},
	fLink:   {"one", "room"},
	fResult: {"win", "loss", "draw", "none"},
	fBy:     {"back", "new", "away", "close"},
	fWhat: {"message", "nogame", "loadsave", "readsave", "save", "new", "link", "fault", "lobbyfault", "records",
		"clock", "solo", "other", "joined", "lost", "back", "left"},
	fKey: {"colour", "smooth", "markWrong", "cardBack", "boardStyle", "refreshEvery", "faceToFace", "dungeonLook",
		"diary"},
	fValue: {"on", "off", "lattice", "stripes", "checks", "hatch", "grey", "green", "0", "4", "8", "16", "dark", "light"},
}

// diarySettings: each setting the screen may report, with the values it takes (shell/Prefs.qml).
var diarySettings = map[string][]string{
	"colour": {"on", "off"}, "smooth": {"on", "off"}, "markWrong": {"on", "off"}, "faceToFace": {"on", "off"},
	"cardBack": {"lattice", "stripes", "checks"}, "boardStyle": {"hatch", "grey", "green"},
	"refreshEvery": {"0", "4", "8", "16"}, "dungeonLook": {"dark", "light"},
}

// The New sheet's choices the diary keeps: these keys only, each a number, a flag or a short lower-case word
// (tokenRx). The words come from the sheets' own buttons, and a start is noted only after the game took them.
// Every other key goes: players (read as seats instead), names, codes, seeds, words, boards, the linked game's
// own wrapping (its inner choices are read).
var optKeys = []string{"level", "size", "mode", "lang", "side", "human", "rounds", "deals", "goal", "draw",
	"clock", "pace", "dice", "first", "set", "len", "target", "places", "bots", "begins", "diff", "length",
	"role", "kind", "rules", "finish", "board", "track", "hero", "today", "short", "sure", "bonus", "fill",
	"flying", "capture", "noJump", "noNines", "own", "poverty", "ramsch", "rise", "second", "tour", "duty",
	"kontra", "bock"}

var (
	tokenRx = regexp.MustCompile(`^[a-z][a-z0-9]{0,11}$`)
	appRx   = regexp.MustCompile(`^(dev|[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3})$`)
	timeRx  = regexp.MustCompile(`^[0-9]{4}-[01][0-9]-[0-3][0-9]T[0-2][0-9]:[0-5][0-9]:[0-6][0-9]$`)
)

// errorKinds: the notices with error set, by the start of their text, as a fixed kind. The text itself never goes
// in: a notice may hold a game's own words.
var errorKinds = []struct{ start, kind string }{
	{"The screen sent a message the helper does not read", "message"},
	{"This game is not in this build", "nogame"},
	{"The saved game did not load", "loadsave"},
	{"The save file did not read", "readsave"},
	{"The game was not saved", "save"},
	{"This game ran into a fault", "fault"},
	{"Something went wrong", "lobbyfault"},
	{"The records", "records"},
	{"This result is not in the records", "records"},
	{"Tonight's sheet", "records"},
	{"This round is not on tonight's sheet", "records"},
	{"The tablet's clock is not set", "clock"},
	{"The game on this tablet", "solo"},
}

// dPlay is one game on the page: from opening it (or New) to its end or to leaving it.
type dPlay struct {
	game    string
	at      time.Time
	link    string
	resumed bool     // a saved game went on
	start   []dField // the start line, written with the first tap, the end or the leave; nil once written
	ended   bool     // the last end is written; the counts below run since then
	n       counts
}

type counts struct {
	acts, replies, redraws, rules, undos, refused, turns, waitMs, waitMaxMs int64
}

type diary struct {
	mu      sync.Mutex
	dir     string
	st      store
	games   map[string]bool
	on      bool
	pend    [][]byte
	last    time.Time // the last write; zero: none yet this run
	checked bool      // the file on disk was read and found to be a diary this run
	held    bool      // a file that is no diary could not be put aside: nothing is written this run
	fails   int64
	dropped int64
	cur     *dPlay
	ends    map[string]string // game → the end card counted last
	hint    string            // the kind of the next error notice, set where the text says too little
	side    bool
	hello   time.Time
	room    string // the lobby's last state
	roomAt  time.Time
	joined  bool
}

func newDiary(dir string, defs []kit.Def, st store) *diary {
	d := &diary{dir: dir, st: st, games: map[string]bool{}, ends: map[string]string{}}
	for _, def := range defs {
		d.games[def.ID] = true
	}
	fi, err := os.Lstat(filepath.Join(dir, diaryOn))
	d.on = err == nil && fi.Mode().IsRegular()
	return d
}

// ---- the one way in ----

// diaryAdd adds one event. Every field is checked: its key, its type, a number's range, a value from its key's
// fixed list. A field that fails drops the whole event (the error says why). With the diary off it does nothing.
func (s *server) diaryAdd(k dKind, fs ...dField) error {
	d := s.diary
	if d == nil {
		return errNoDiary
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.add(s.clock(), false, k, fs...)
}

func (d *diary) add(now time.Time, force bool, k dKind, fs ...dField) error {
	if !d.on {
		return nil
	}
	line, err := d.line(now, k, fs)
	if err != nil {
		return err
	}
	if len(d.pend) >= diaryPend {
		d.pend = d.pend[1:]
		d.dropped++
	}
	d.pend = append(d.pend, line)
	if d.last.IsZero() {
		d.last = now // the first event of a run waits like any other
	}
	if force || now.Sub(d.last) >= diaryEvery || now.Before(d.last) {
		d.flush(now)
	}
	return nil
}

func (d *diary) line(now time.Time, k dKind, fs []dField) ([]byte, error) {
	if int(k) <= 0 || int(k) >= len(kindNames) {
		return nil, errors.New("diary: an unknown kind of event")
	}
	var b bytes.Buffer
	b.WriteString(`{"v":` + strconv.Itoa(diaryV) + `,"t":"` + now.Format("2006-01-02T15:04:05") + `","k":"` + kindNames[k] + `"`)
	var seen [fKeyEnd]bool
	for _, f := range fs {
		if f.k == 0 || f.k >= fKeyEnd || seen[f.k] {
			return nil, errors.New("diary: an unknown or repeated field")
		}
		seen[f.k] = true
		if keyTypes[f.k] != f.t {
			return nil, errors.New("diary: " + keyNames[f.k] + " takes another type")
		}
		b.WriteString(`,"` + keyNames[f.k] + `":`)
		switch f.t {
		case 1:
			if !d.okNum(f.k, f.n) {
				return nil, errors.New("diary: " + keyNames[f.k] + " out of range")
			}
			b.WriteString(strconv.FormatInt(f.n, 10))
		case 2:
			b.WriteString(strconv.FormatBool(f.b))
		case 3:
			if !d.okPick(f.k, f.s) {
				return nil, errors.New("diary: " + keyNames[f.k] + " takes no such value")
			}
			b.WriteString(`"` + f.s + `"`) // checked: letters, digits and dots only
		case 4:
			if len(f.ns) > 8 {
				return nil, errors.New("diary: " + keyNames[f.k] + " too long")
			}
			b.WriteByte('[')
			for i, n := range f.ns {
				if n < 0 || n > 9 {
					return nil, errors.New("diary: " + keyNames[f.k] + " out of range")
				}
				if i > 0 {
					b.WriteByte(',')
				}
				b.WriteString(strconv.FormatInt(n, 10))
			}
			b.WriteByte(']')
		case 5:
			if len(f.ss) > 8 {
				return nil, errors.New("diary: " + keyNames[f.k] + " too long")
			}
			b.WriteByte('[')
			for i, v := range f.ss {
				if !d.okPick(f.k, v) {
					return nil, errors.New("diary: " + keyNames[f.k] + " takes no such value")
				}
				if i > 0 {
					b.WriteByte(',')
				}
				b.WriteString(`"` + v + `"`)
			}
			b.WriteByte(']')
		case 6:
			if len(f.opts) > len(optKeys) {
				return nil, errors.New("diary: too many choices")
			}
			b.WriteByte('{')
			for i, o := range f.opts {
				if !slices.Contains(optKeys, o.key) {
					return nil, errors.New("diary: a choice the diary does not keep")
				}
				if i > 0 {
					b.WriteByte(',')
				}
				b.WriteString(`"` + o.key + `":`)
				switch {
				case o.t == 1 && o.n >= 0 && o.n <= 1_000_000:
					b.WriteString(strconv.FormatInt(o.n, 10))
				case o.t == 2:
					b.WriteString(strconv.FormatBool(o.b))
				case o.t == 3 && tokenRx.MatchString(o.s):
					b.WriteString(`"` + o.s + `"`)
				default:
					return nil, errors.New("diary: a choice of another kind")
				}
			}
			b.WriteByte('}')
		default:
			return nil, errors.New("diary: a field of no type")
		}
	}
	b.WriteString("}\n")
	if b.Len() > diaryLine {
		return nil, errors.New("diary: the event is too long")
	}
	return b.Bytes(), nil
}

func (d *diary) okNum(k dKey, n int64) bool {
	if k == fWinner {
		return n >= 0 && n < 64
	}
	return n >= 0 && n <= maxNum
}

func (d *diary) okPick(k dKey, v string) bool {
	switch k {
	case fGame:
		return gameID.MatchString(v) && d.games[v]
	case fApp:
		return appRx.MatchString(v)
	}
	return slices.Contains(diaryPicks[k], v)
}

// ---- the file ----

func (d *diary) path(name string) string { return filepath.Join(d.dir, name) }

// flush writes the waiting events in one append. It never stops a game: a failure is counted and the events wait
// for the next write (the oldest go when too many wait).
func (d *diary) flush(now time.Time) {
	d.last = now
	if len(d.pend) == 0 {
		return
	}
	// The switch is its file: taken away by hand while the app runs, the diary is off from here on.
	if fi, err := os.Lstat(d.path(diaryOn)); err != nil || !fi.Mode().IsRegular() {
		d.on, d.pend, d.cur, d.hello, d.hint, d.roomAt = false, nil, nil, time.Time{}, "", time.Time{}
		return
	}
	if !d.checked {
		d.check()
	}
	if d.held {
		d.fails++
		return
	}
	data := bytes.Join(d.pend, nil)
	p := d.path(diaryFile)
	if fi, err := os.Lstat(p); err == nil && fi.Size() > 0 && fi.Size()+int64(len(data)) > diaryMax {
		if err := os.Rename(p, d.path(diaryOld)); err != nil {
			d.fails++
			return
		}
	}
	if err := appendFile(d.dir, p, data); err != nil {
		d.fails++
		d.checked = false // a part may be written: the next write reads the file first
		return
	}
	d.pend = nil
}

func appendFile(dir, p string, data []byte) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_APPEND|os.O_CREATE|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0o600)
	if err != nil {
		return err
	}
	fi, err := f.Stat()
	if err == nil && !fi.Mode().IsRegular() {
		err = errors.New("not a plain file")
	}
	if err == nil {
		_, err = f.Write(data)
	}
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// check reads the diary once a run before the first write. A file that is not a diary of this version (another
// file in its place, a broken line, a foreign key) is put aside as _diary.jsonl.bad and a new one starts; when
// it can not be moved, nothing is written this run.
func (d *diary) check() {
	d.checked = true
	p := d.path(diaryFile)
	data, err := readDiary(p)
	if os.IsNotExist(err) {
		return
	}
	if err == nil && validDiary(data) {
		return
	}
	if _, ok := d.st.putAside(p); !ok {
		d.held = true
	}
}

func readDiary(p string) ([]byte, error) {
	f, err := os.OpenFile(p, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		if errors.Is(err, syscall.ELOOP) {
			return nil, errors.New("not a plain file")
		}
		return nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, errors.New("not a plain file")
	}
	data, err := io.ReadAll(io.LimitReader(f, diaryMax+1))
	if err != nil {
		return nil, err
	}
	if len(data) > diaryMax {
		return nil, errors.New("too large")
	}
	return data, nil
}

// validDiary: every line is a whole event of this version with known keys.
func validDiary(data []byte) bool {
	if len(data) == 0 {
		return true
	}
	if data[len(data)-1] != '\n' {
		return false
	}
	for _, ln := range bytes.Split(data[:len(data)-1], []byte("\n")) {
		if !validLine(ln) {
			return false
		}
	}
	return true
}

func validLine(ln []byte) bool {
	if len(ln) == 0 || len(ln) > diaryLine {
		return false
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(ln, &m) != nil {
		return false
	}
	var v int
	var t, k string
	if json.Unmarshal(m["v"], &v) != nil || v != diaryV || json.Unmarshal(m["t"], &t) != nil || !timeRx.MatchString(t) ||
		json.Unmarshal(m["k"], &k) != nil || !slices.Contains(kindNames[:], k) || k == "" {
		return false
	}
	for key := range m {
		if key != "v" && key != "t" && key != "k" && !slices.Contains(keyNames[:], key) {
			return false
		}
	}
	return true
}

func (d *diary) bytes() int64 {
	var n int64
	for _, name := range []string{diaryFile, diaryOld} {
		if fi, err := os.Lstat(d.path(name)); err == nil && fi.Mode().IsRegular() {
			n += fi.Size()
		}
	}
	return n
}

// remove deletes the diary: both files and what was put aside. The switch stays as it is.
func (d *diary) remove() {
	d.pend, d.checked, d.cur = nil, false, nil
	ok := true
	for _, name := range []string{diaryFile, diaryOld, diaryFile + ".bad", diaryFile + ".bad.2"} {
		if err := os.Remove(d.path(name)); err != nil && !os.IsNotExist(err) {
			ok = false
		}
	}
	if ok {
		d.held = false
	} else {
		d.fails++
	}
}

func (d *diary) setOn(on bool, now time.Time) {
	p := d.path(diaryOn)
	if on {
		if d.on {
			return
		}
		// On is true only with its file there: without it the next start would be Off while the screen says On.
		if err := os.MkdirAll(d.dir, 0o700); err != nil {
			d.fails++
			return
		}
		f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0o600)
		if err != nil {
			d.fails++
			return
		}
		f.Close()
		d.on, d.roomAt, d.hint = true, now, "" // the room's seconds count from here, not from the time Off
		d.add(now, false, evSetting, dPick(fKey, "diary"), dPick(fValue, "on"))
		return
	}
	// Off stops at once: the waiting events go unwritten, the game on the page is forgotten.
	// What waits goes in any case. The diary is off only with its file gone: a file that cannot be removed
	// would switch it on again at the next start, so the screen is told that it is still on.
	d.pend, d.cur = nil, nil
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		d.fails++
		return
	}
	d.on, d.hello, d.hint, d.roomAt = false, time.Time{}, "", time.Time{}
}

// ---- the screen ----

type diaryMsg struct {
	Do    string `json:"do"`
	Side  bool   `json:"side"`
	Key   string `json:"key"`
	Value string `json:"value"`
}

// diaryReady tells the screen that this build has a diary and whether it is on (Settings show its line).
func (s *server) diaryReady() {
	d := s.diary
	if d == nil {
		return
	}
	d.mu.Lock()
	m := map[string]any{"built": true, "on": d.on, "bytes": d.bytes()}
	d.mu.Unlock()
	s.out(outDiary, m)
}

// diaryMsg handles message 9: the switch, delete, and what only the screen knows.
func (s *server) diaryMsg(body string) {
	d := s.diary
	if d == nil {
		return
	}
	var m diaryMsg
	if kit.Decode([]byte(body), &m) != nil {
		return
	}
	now := s.clock()
	d.mu.Lock()
	answer := false
	switch m.Do {
	case "on":
		d.setOn(true, now)
		answer = true
	case "off":
		d.setOn(false, now)
		answer = true
	case "delete":
		d.remove()
		answer = true
	case "hello":
		if d.on {
			d.side, d.hello = m.Side, now
			d.add(now, false, evOpen, dPick(fApp, appVersion), dFlag(fDiary, true), dFlag(fSide, m.Side))
		}
	case "redraw":
		if d.cur != nil {
			d.cur.n.redraws++
		}
	case "turn":
		d.side = m.Side
		if d.cur != nil {
			d.cur.n.turns++
		}
	case "setting":
		if slices.Contains(diarySettings[m.Key], m.Value) {
			d.add(now, false, evSetting, dPick(fKey, m.Key), dPick(fValue, m.Value))
		}
	}
	d.mu.Unlock()
	if answer {
		s.diaryReady()
	}
}

// diaryOut notes each error notice as its fixed kind, then sends it on.
func (s *server) diaryOut(out func(uint32, any)) func(uint32, any) {
	return func(typ uint32, v any) {
		if n, ok := v.(notice); ok && typ == outNotice && n.Error {
			s.diaryError(n.Text)
		}
		out(typ, v)
	}
}

// diaryHint names the kind of the next error notice where its text is a game's or the room's own.
func (s *server) diaryHint(kind string) {
	if d := s.diary; d != nil {
		d.mu.Lock()
		if d.on {
			d.hint = kind
		}
		d.mu.Unlock()
	}
}

func (s *server) diaryError(text string) {
	d := s.diary
	if d == nil {
		return
	}
	now := s.clock()
	d.mu.Lock()
	defer d.mu.Unlock()
	kind := d.hint
	d.hint = ""
	if kind == "" {
		kind = "other"
		for _, e := range errorKinds {
			if len(text) >= len(e.start) && text[:len(e.start)] == e.start {
				kind = e.kind
				break
			}
		}
	}
	fs := []dField{dPick(fWhat, kind)}
	if d.cur != nil {
		fs = append(fs, dPick(fGame, d.cur.game))
	}
	d.add(now, false, evError, fs...)
}

// ---- the games ----

func linkOf(e *entry) string {
	if e != nil {
		switch e.g.(type) {
		case *link.Remote, *link.Paired:
			return "room"
		}
	}
	return "one"
}

// diaryBegin: the page opens a game (its save, the one in memory, or a new one on the way).
func (s *server) diaryBegin(id string, e *entry) {
	d := s.diary
	if d == nil {
		return
	}
	now := s.clock()
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.on || d.cur != nil && d.cur.game == id {
		return // the same game goes on (back from Rules)
	}
	d.close(now, "away")
	d.cur = newPlay(id, now, linkOf(e), e != nil && e.g != nil)
}

// diaryStart: a new game is made (New, the defaults of a first open, a linked game, a table the lobby made).
func (s *server) diaryStart(id string, e *entry, opts json.RawMessage) {
	d := s.diary
	if d == nil {
		return
	}
	now := s.clock()
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.on || !d.games[id] {
		return
	}
	p := d.cur
	// A play goes on into the new game while no tap of it was taken: the defaults game made on opening, or a
	// saved game not played this time, gives way to the New sheet's game without a line. A game played and
	// not ended gets its "left" line (by "new").
	if p == nil || p.game != id || p.ended || p.n.acts > 0 {
		by := "new"
		if p != nil && p.game != id {
			by = "away"
		}
		d.close(now, by)
		p = newPlay(id, now, "one", false)
		d.cur = p
	}
	p.resumed, p.link = false, linkOf(e)
	fs := []dField{dPick(fGame, id)}
	inner := opts
	if link.Wants(opts) {
		var w struct {
			Opts json.RawMessage `json:"opts"`
		}
		json.Unmarshal(opts, &w)
		inner = w.Opts
	}
	if o := dOptsOf(inner); len(o.opts) > 0 {
		fs = append(fs, o)
	}
	if e != nil && e.g != nil {
		seats, levels := seatsOf(viewMap(e.g))
		if len(seats) > 0 {
			fs = append(fs, dPicks(fSeats, seats))
		}
		if len(levels) > 0 {
			fs = append(fs, dNums(fLevels, levels))
		}
	}
	fs = append(fs, dPick(fLink, p.link), dFlag(fResumed, false))
	p.start = fs
}

// diaryAct: a tap the page sent; err is the game's no.
func (s *server) diaryAct(id string, act json.RawMessage, err error) {
	d := s.diary
	if d == nil {
		return
	}
	now := s.clock()
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.on || !d.games[id] {
		return
	}
	if d.cur == nil || d.cur.game != id {
		d.close(now, "away")
		d.cur = newPlay(id, now, "one", true)
	}
	p := d.cur
	var m map[string]json.RawMessage
	if json.Unmarshal(act, &m) == nil && string(bytes.TrimSpace(m["undo"])) == "true" {
		p.n.undos++
	}
	if err != nil {
		p.n.refused++
		return
	}
	p.n.acts++
	d.writeStart(now, d.cur)
}

// diaryReply: the tablet seat or the other tablet moved; waited is how long the page waited for it.
func (s *server) diaryReply(id string, waited time.Duration) {
	d := s.diary
	if d == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	p := d.cur
	if !d.on || p == nil || p.game != id {
		return
	}
	p.n.replies++
	if p.link == "one" && waited > 0 {
		ms := waited.Milliseconds()
		p.n.waitMs += ms
		p.n.waitMaxMs = max(p.n.waitMaxMs, ms)
	}
}

// diaryLeave: message 5. Back to the list ends the play; without back the Rules opened over the game.
func (s *server) diaryLeave(id string, back bool) {
	d := s.diary
	if d == nil {
		return
	}
	now := s.clock()
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.on || d.cur == nil || d.cur.game != id {
		return
	}
	if !back {
		d.cur.n.rules++
		return
	}
	d.close(now, "back")
}

// diaryEnd: an end card shows (message 6). The same end card again (a finished game opened again) counts once.
func (s *server) diaryEnd(id string, v map[string]any, pl played, key string, together, fresh bool) {
	d := s.diary
	if d == nil || !fresh {
		return // !fresh: the records counted this end before (a finished game opened again)
	}
	now := s.clock()
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.on || !d.games[id] || d.ends[id] == key {
		return
	}
	d.ends[id] = key
	if d.cur == nil || d.cur.game != id {
		d.close(now, "away")
		d.cur = newPlay(id, now, "one", true)
	}
	if together {
		d.cur.link = "room"
	}
	d.writeStart(now, d.cur)
	p := d.cur
	result := pl.result
	if pl.shared || result != "win" && result != "loss" && result != "draw" {
		result = "none" // two people at this tablet: the card's word is not one person's
	}
	fs := []dField{dPick(fGame, id), dNum(fSecs, secs(now, p.at)), dPick(fResult, result)}
	w, draw := winnerOf(v)
	if w >= 0 {
		fs = append(fs, dNum(fWinner, int64(w)))
	}
	if draw || pl.result == "draw" {
		fs = append(fs, dFlag(fDraw, true))
	}
	if seats, _ := seatsOf(v); len(seats) > 0 {
		fs = append(fs, dPicks(fSeats, seats))
	}
	fs = append(fs, dPick(fLink, p.link), dFlag(fResumed, p.resumed))
	fs = append(fs, p.n.fields()...)
	d.add(now, true, evEnd, fs...)
	p.ended, p.at, p.resumed, p.n = true, now, false, counts{}
}

// diaryRoom: the lobby's state as the screen gets it; joined, lost, back and left with their seconds.
func (s *server) diaryRoom(state string) {
	d := s.diary
	if d == nil {
		return
	}
	now := s.clock()
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.on { // Off keeps no times: only where the room stands, so a later On starts its seconds fresh
		d.room, d.roomAt, d.joined = state, time.Time{}, state == "on"
		return
	}
	if state == d.room {
		return
	}
	prev, since := d.room, d.roomAt
	d.room, d.roomAt = state, now
	what := ""
	switch {
	case state == "on" && !d.joined:
		what, d.joined = "joined", true
	case state == "on":
		what = "back"
	case prev == "on" && (state == "off" || state == "noroom"):
		what, d.joined = "left", false
	case prev == "on":
		what = "lost"
	case state == "off" || state == "noroom":
		d.joined = false
	}
	if what != "" && !since.IsZero() {
		d.add(now, false, evRoom, dPick(fWhat, what), dNum(fSecs, secs(now, since)))
	}
}

// diaryClose: the app closes. The game on the page is left, the close noted, everything written.
func (s *server) diaryClose() {
	d := s.diary
	if d == nil {
		return
	}
	now := s.clock()
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.on {
		return
	}
	d.close(now, "close")
	fs := []dField{dPick(fApp, appVersion), dFlag(fSide, d.side)}
	if !d.hello.IsZero() {
		fs = append(fs, dNum(fSecs, secs(now, d.hello)))
	}
	fs = append(fs, dNum(fFails, d.fails), dNum(fDropped, d.dropped))
	d.add(now, true, evClose, fs...)
}

// close ends the play on the page: a game left before its end (or after an end, with taps since) gets a line.
func (d *diary) close(now time.Time, by string) {
	p := d.cur
	d.cur = nil
	if p == nil || p.ended && p.n.acts == 0 {
		return
	}
	d.writeStart(now, p)
	fs := []dField{dPick(fGame, p.game), dNum(fSecs, secs(now, p.at)), dFlag(fSaved, d.st.has(p.game)),
		dPick(fBy, by), dPick(fLink, p.link), dFlag(fResumed, p.resumed)}
	fs = append(fs, p.n.fields()...)
	d.add(now, true, evLeft, fs...)
}

// newPlay: a saved game going on gets its start line now (written with its first tap, end or leave); a new
// game gets it from diaryStart, with the New sheet's choices.
func newPlay(id string, now time.Time, lk string, resumed bool) *dPlay {
	p := &dPlay{game: id, at: now, link: lk, resumed: resumed}
	if resumed {
		p.start = []dField{dPick(fGame, id), dPick(fLink, lk), dFlag(fResumed, true)}
	}
	return p
}

// writeStart writes the play's start line once, before its first tap, end or leave.
func (d *diary) writeStart(now time.Time, p *dPlay) {
	if p != nil && p.start != nil {
		fs := p.start
		p.start = nil
		d.add(now, false, evStart, fs...)
	}
}

func (n counts) fields() []dField {
	return []dField{dNum(fActs, n.acts), dNum(fReplies, n.replies), dNum(fRedraws, n.redraws), dNum(fRules, n.rules),
		dNum(fUndos, n.undos), dNum(fRefused, n.refused), dNum(fTurns, n.turns), dNum(fWaitMs, n.waitMs),
		dNum(fWaitMaxMs, n.waitMaxMs)}
}

func secs(now, at time.Time) int64 {
	s := int64(now.Sub(at) / time.Second)
	return min(max(s, 0), maxNum)
}

// ---- reading a game ----

// dOptsOf keeps the New sheet's choices of the allow list: numbers, flags and short lower-case words.
func dOptsOf(raw json.RawMessage) dField {
	f := dField{k: fOpts, t: 6}
	var m map[string]json.RawMessage
	if len(raw) == 0 || len(raw) > kit.MaxSave || json.Unmarshal(raw, &m) != nil {
		return f
	}
	// A game reads its sheet without regard to capitals and the last one wins: a key that is there twice in
	// that sense may hold a value the game threw away, so it is left out.
	seen := map[string]int{}
	for key := range m {
		seen[strings.ToLower(key)]++
	}
	for _, key := range optKeys {
		v, ok := m[key]
		if !ok || seen[strings.ToLower(key)] != 1 {
			continue
		}
		var x any
		if json.Unmarshal(v, &x) != nil {
			continue
		}
		switch t := x.(type) {
		case float64:
			if t >= 0 && t <= 1_000_000 && t == math.Trunc(t) {
				f.opts = append(f.opts, dOpt{key: key, t: 1, n: int64(t)})
			}
		case bool:
			f.opts = append(f.opts, dOpt{key: key, t: 2, b: t})
		case string:
			if tokenRx.MatchString(t) {
				f.opts = append(f.opts, dOpt{key: key, t: 3, s: t})
			}
		}
	}
	return f
}

func viewMap(g kit.Game) map[string]any {
	var v map[string]any
	if b, err := json.Marshal(g.View()); err == nil {
		json.Unmarshal(b, &v)
	}
	return v
}

// seatsOf reads the seats from a view: each "person" or "tablet", and the tablet seats' levels.
func seatsOf(v map[string]any) (seats []string, levels []int64) {
	if ps, ok := v["players"].([]any); ok && len(ps) > 0 && len(ps) <= 8 {
		for _, x := range ps {
			q, _ := x.(map[string]any)
			if t, _ := q["tablet"].(bool); !t {
				seats = append(seats, "person")
				continue
			}
			seats = append(seats, "tablet")
			if l, ok := toInt(q["level"]); ok && l >= 1 && l <= 9 {
				levels = append(levels, int64(l))
			}
		}
		return seats, levels
	}
	mode, _ := v["mode"].(string)
	switch mode {
	case "tablet":
		l, ok := toInt(v["level"])
		if !ok {
			l, ok = toInt(v["pace"])
		}
		if ok && l >= 1 && l <= 9 {
			levels = []int64{int64(l)}
		}
		return []string{"person", "tablet"}, levels
	case "two", "same", "here", "linked", "room":
		return []string{"person", "person"}, nil
	case "", "alone":
		return []string{"person"}, nil
	}
	return nil, nil
}

// winnerOf: the seat that won, as the views say it (won, a place 1, a ranking), or a draw.
func winnerOf(v map[string]any) (seat int, draw bool) {
	if tie, _ := v["tie"].(bool); tie {
		return -1, true
	}
	if ps, ok := v["players"].([]any); ok {
		first := -1
		for i, x := range ps {
			q, _ := x.(map[string]any)
			if pl, ok := toInt(q["place"]); ok && pl == 1 {
				if first >= 0 {
					return -1, true
				}
				first = i
			}
		}
		if first >= 0 {
			return first, false
		}
	}
	if w, ok := toInt(v["won"]); ok {
		if w < 0 {
			over, _ := v["over"].(bool)
			return -1, over
		}
		return w, false
	}
	if r, ok := v["rank"].([]any); ok && len(r) > 0 {
		if w, ok := toInt(r[0]); ok && w >= 0 {
			return w, false
		}
	}
	return -1, false
}
