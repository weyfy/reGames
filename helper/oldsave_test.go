package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/link"
)

// The quiz's words for a save made with older questions (games/quiz/save.go errOld).
const oldQuizWords = "This quiz was made with older questions. A new one starts."

// olderBankSaves are quiz saves that master wrote before the bank of pack G27b (review BE): two hold a question
// in the round in play that the bank no longer has.
func olderBankSaves(t *testing.T) map[string]json.RawMessage {
	t.Helper()
	b, err := os.ReadFile("../games/quiz/testdata/older-bank-saves.json")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func quizDef(t *testing.T) kit.Def {
	t.Helper()
	for _, d := range registry() {
		if d.ID == "quiz" {
			return d
		}
	}
	t.Fatal("no quiz in the registry")
	return kit.Def{}
}

// notices are the notice messages the helper sent.
func notices(t *testing.T, k *typedSink) []notice {
	t.Helper()
	k.mu.Lock()
	defer k.mu.Unlock()
	var out []notice
	for _, m := range k.msgs {
		if m.typ != outNotice {
			continue
		}
		var n notice
		if err := json.Unmarshal([]byte(m.body), &n); err != nil {
			t.Fatal(err)
		}
		out = append(out, n)
	}
	return out
}

func files(t *testing.T, dir string) []string {
	t.Helper()
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range ents {
		out = append(out, e.Name())
	}
	return out
}

// oldQuizOpened checks what the screen got after the quiz opened on an old save: the quiz's own words once, as a
// plain notice; no .bad file; a new round on the board whose save took the old one's place; and the round plays.
func oldQuizOpened(t *testing.T, s *server, k *typedSink, dir string, old []byte) {
	t.Helper()
	if ns := notices(t, k); len(ns) != 1 || ns[0] != (notice{oldQuizWords, false}) {
		t.Fatalf("notices %+v, want the quiz's words once, not as an error", ns)
	}
	for _, f := range files(t, dir) {
		if strings.Contains(f, ".bad") {
			t.Fatalf("an old save was set aside as broken: %v", files(t, dir))
		}
	}
	e := s.games["quiz"]
	if e == nil || e.g == nil || e.busy {
		t.Fatal("no new round on the board")
	}
	now, err := newStore(dir).load("quiz")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(now, old) {
		t.Fatal("the old save is still in quiz.json: the new round's first save did not take its place")
	}
	if _, err := quizDef(t).Load(now); err != nil {
		t.Fatalf("the new round's save does not load: %v", err)
	}
	seq := e.seq
	s.handle(inAct, `{"game":"quiz","act":{"pick":0}}`)
	if e.seq == seq {
		t.Fatalf("the new round took no pick; notices %+v", notices(t, k))
	}
	if ns := notices(t, k); len(ns) != 1 {
		t.Fatalf("a pick in the new round gave a notice: %+v", ns)
	}
}

// A quiz saved with older questions (review BE, Medium 2; pack T8): the helper loads it through its real path,
// shows the quiz's own words as a plain notice (error false), starts a new round that plays, and keeps no .bad
// file. Against the tablet too.
func TestQuizOldSaveIsANotice(t *testing.T) {
	saves := olderBankSaves(t)
	for _, name := range []string{"alone-hard-gone", "tablet-hard-left"} {
		t.Run(name, func(t *testing.T) {
			if _, err := quizDef(t).Load(saves[name]); err == nil {
				t.Fatal("the bank still has every question of this save: no test of an old save")
			}
			dir := t.TempDir()
			if err := newStore(dir).save("quiz", saves[name]); err != nil {
				t.Fatal(err)
			}
			k := &typedSink{}
			s := newServer(registry(), dir, k.out)
			defer s.stop()
			s.handle(inOpen, `{"game":"quiz"}`)
			s.wg.Wait()
			oldQuizOpened(t, s, k, dir, saves[name])
		})
	}
}

// A broken quiz save behaves as before pack T8, byte for byte: the helper's own words as an error notice, the
// file kept as quiz.json.bad with its bytes, and a new round.
func TestQuizBrokenSaveIsKept(t *testing.T) {
	saves := olderBankSaves(t)
	var m map[string]any
	d := json.NewDecoder(bytes.NewReader(saves["alone-middle-kept-key"]))
	d.UseNumber() // the seed is 64 bits
	if err := d.Decode(&m); err != nil {
		t.Fatal(err)
	}
	m["score"] = []int{3, 0} // a score its picks do not give
	broken, _ := json.Marshal(m)
	for name, save := range map[string][]byte{"a score not counted": broken, "no questions": []byte(`{"mode":"alone","level":1}`)} {
		t.Run(name, func(t *testing.T) {
			_, err := quizDef(t).Load(save)
			if _, ok := kit.NoticeText(err); err == nil || ok {
				t.Fatalf("the broken save loads or is a notice: %v", err)
			}
			dir := t.TempDir()
			if err := newStore(dir).save("quiz", save); err != nil {
				t.Fatal(err)
			}
			file, _ := os.ReadFile(filepath.Join(dir, "quiz.json"))
			k := &typedSink{}
			s := newServer(registry(), dir, k.out)
			defer s.stop()
			s.handle(inOpen, `{"game":"quiz"}`)
			s.wg.Wait()
			want := notice{"The saved game did not load. It is kept as quiz.json.bad.", true}
			if ns := notices(t, k); len(ns) != 1 || ns[0] != want {
				t.Fatalf("notices %+v, want %+v", ns, want)
			}
			kept, err := os.ReadFile(filepath.Join(dir, "quiz.json.bad"))
			if err != nil || !bytes.Equal(kept, file) {
				t.Fatalf("quiz.json.bad: %q %v", kept, err)
			}
			if e := s.games["quiz"]; e == nil || e.g == nil {
				t.Fatal("no new round after a broken save")
			}
		})
	}
}

// Two tablets: a seat whose together quiz has ended (play nearby comes back ended after a restart) and whose own
// quiz, kept as quiz.solo.json meanwhile, was made with older questions. Back to the list brings the own quiz
// back; opening it shows the quiz's words as a plain notice, keeps no .bad file and starts a new round.
func TestQuizOldSaveBackFromTogether(t *testing.T) {
	dir := t.TempDir()
	st := newStore(dir)
	old := olderBankSaves(t)["alone-hard-gone"]
	seat := fmt.Sprintf(`{"link":{"v":1,"game":"quiz","address":%q,"seat":0,"token":"","n":3,"intent":"host"},`+
		`"together":{"v":1,"with":2,"names":["Anna","Ben"],"signs":[0,1],"wins":[0,0]}}`, link.NearbyAddress)
	p, err := link.LoadPaired([]byte(seat), quizDef(t), link.Settings{})
	if err != nil || !p.Done() {
		t.Fatalf("the seat's save: %v", err)
	}
	if err := st.save("quiz", old); err != nil {
		t.Fatal(err)
	}
	if err := st.keepSolo("quiz"); err != nil {
		t.Fatal(err)
	}
	if err := st.save("quiz", []byte(seat)); err != nil {
		t.Fatal(err)
	}
	k := &typedSink{}
	s := newServer(registry(), dir, k.out)
	defer s.stop()
	s.handle(inReady, `{}`)
	s.handle(inOpen, `{"game":"quiz"}`)
	s.wg.Wait()
	if _, ok := s.games["quiz"].g.(*link.Paired); !ok {
		t.Fatalf("the seat's ended game is not on the board: %T", s.games["quiz"].g)
	}
	if ns := notices(t, k); len(ns) != 0 {
		t.Fatalf("notices before the own quiz came back: %+v", ns)
	}
	s.handle(inLeave, `{"game":"quiz","back":true}`)
	if st.hasSolo("quiz") {
		t.Fatal("the own quiz did not come back")
	}
	s.handle(inOpen, `{"game":"quiz"}`)
	s.wg.Wait()
	if _, ok := s.games["quiz"].g.(*link.Paired); ok {
		t.Fatal("the own quiz did not open")
	}
	oldQuizOpened(t, s, k, dir, old)
}

// A question the bank no longer has only in an earlier round (pack T8, point 2): the helper opens the save as it
// is, with no notice and no .bad file.
func TestQuizPastGoneOpens(t *testing.T) {
	saves := olderBankSaves(t)
	dir := t.TempDir()
	if err := newStore(dir).save("quiz", saves["alone-hard-past-gone"]); err != nil {
		t.Fatal(err)
	}
	k := &typedSink{}
	s := newServer(registry(), dir, k.out)
	defer s.stop()
	s.handle(inOpen, `{"game":"quiz"}`)
	s.wg.Wait()
	if ns := notices(t, k); len(ns) != 0 {
		t.Fatalf("notices %+v", ns)
	}
	var was, now struct {
		IDs    []string `json:"ids"`
		Number int      `json:"number"`
	}
	if err := json.Unmarshal(saves["alone-hard-past-gone"], &was); err != nil {
		t.Fatal(err)
	}
	b, _ := s.games["quiz"].g.Save()
	if err := json.Unmarshal(b, &now); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(now.IDs, was.IDs) || now.Number != was.Number {
		t.Fatalf("the round in play changed: %+v, was %+v", now, was)
	}
	if fs := files(t, dir); len(fs) != 1 || fs[0] != "quiz.json" {
		t.Fatalf("files %v", fs)
	}
}
