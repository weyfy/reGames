//go:build !diary

package main

// A build without the tag `diary`: no diary (go test ./helper/; the released build).

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"gamespaper/kit"
)

// The functions do nothing, the screen hears nothing of a diary (Settings show no line), no file is made, and
// a message 9 changes nothing.
func TestNoDiaryInAPlainBuild(t *testing.T) {
	dir := t.TempDir()
	k := &typedSink{}
	s := newServer([]kit.Def{shownDef("fourrow")}, dir, k.out)
	at := time.Date(2026, 12, 4, 20, 15, 0, 0, time.Local)
	s.now = func() time.Time { return at }
	if s.diary != nil {
		t.Fatal("a plain build has a diary")
	}
	s.handle(inReady, `{}`)
	for _, m := range []string{`{"do":"on"}`, `{"do":"hello","side":true}`, `{"do":"redraw"}`, `{"do":"delete"}`} {
		s.handle(inDiary, m)
	}
	s.handle(inOpen, `{"game":"fourrow"}`)
	s.wg.Wait()
	s.handle(inAct, `{"game":"fourrow","act":{"won":0}}`)
	s.handle(inEnd, `{"game":"fourrow","result":"win","top":5}`)
	s.handle(inLeave, `{"game":"fourrow","back":true}`)
	if err := s.diaryAdd(evError, dPick(fWhat, "fault")); err != errNoDiary || err.Error() != "no diary in this build" {
		t.Fatalf("diaryAdd says %v", err)
	}
	s.stop()
	if _, n := k.last(outDiary); n != 0 {
		t.Fatal("a plain build told the screen of a diary")
	}
	if m, _ := filepath.Glob(filepath.Join(dir, "_diary*")); len(m) != 0 {
		t.Fatalf("a plain build made %v", m)
	}
	if _, err := os.Stat(filepath.Join(dir, "fourrow.json")); err != nil {
		t.Fatal("the game was not saved: the plain build's games stopped")
	}
	if diaryBuilt {
		t.Fatal("diaryBuilt in a plain build")
	}
}
