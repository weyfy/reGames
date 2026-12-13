//go:build !race

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"gamespaper/kit"
)

// masterGameRec and masterRecFile: the records file as the build before pack T7 reads it (master's records.go,
// unchanged since 0.7.9). Its reader is strict (kit.Decode): one field it does not know sets the file aside.
type masterGameRec struct {
	Vs      map[string]*wld   `json:"vs,omitempty"`
	Won     int               `json:"won,omitempty"`
	Lost    int               `json:"lost,omitempty"`
	Rounds  int               `json:"rounds,omitempty"`
	Best    map[string]int    `json:"best,omitempty"`
	BestKey map[string]string `json:"bestKey,omitempty"`
	Kind    string            `json:"kind,omitempty"`
	Last    string            `json:"last,omitempty"`
	Top     int               `json:"top,omitempty"`
}

type masterRecFile struct {
	V     int                       `json:"v"`
	Games map[string]*masterGameRec `json:"games"`
	Days  []string                  `json:"days"`
}

const (
	marksEnd  = `{"draw":1,"moves":90,"won":true}`
	marksWin  = `{"game":"patience","result":"win"}`
	marksUndo = `{"game":"patience","act":{"undo":true}}`
	marksRedo = `{"game":"patience","act":{"draw":1,"moves":91,"won":true}}`
)

// The records file of this build reads in master's reader with its counts (fix round 1, review BD finding 4):
// the Undo mark and the last end on two tablets live in their own file, which an older build never reads.
func TestRecordsFileMastersFormat(t *testing.T) {
	dir := t.TempDir()
	r := newRecRig(t, dir, evening8)
	defer r.s.stop()
	r.end("patience", marksEnd, marksWin)
	r.s.handle(inAct, marksUndo)
	r.end("fourrow", `{"x":1}`, `{"game":"fourrow","result":"win","together":true,"me":"Anna","other":"Ben"}`)
	if g := r.s.records().rec.Games["patience"]; !g.Undone {
		t.Fatal("no Undo mark")
	}
	data, err := os.ReadFile(filepath.Join(dir, recordsFile))
	if err != nil {
		t.Fatal(err)
	}
	var m masterRecFile
	if err := kit.Decode(data, &m); err != nil {
		t.Fatalf("master's reader refuses the records file of this build: %v\n%s", err, data)
	}
	if g := m.Games["patience"]; g == nil || g.Won != 1 || g.Last != endKey([]byte(marksEnd), "win") {
		t.Fatalf("master reads other counts: %s", data)
	}
	if _, err := os.Stat(filepath.Join(dir, marksFile)); err != nil {
		t.Fatalf("no marks file: %v", err)
	}
}

// The Undo mark survives a close and open of the app: the same move after it counts no second time. A mark
// whose end is no longer the last one counted (an older build counted a new end since) is no mark.
func TestRecordsMarkSurvivesRestart(t *testing.T) {
	t.Run("restart", func(t *testing.T) {
		dir := t.TempDir()
		r := newRecRig(t, dir, evening8)
		r.end("patience", marksEnd, marksWin)
		r.s.handle(inAct, marksUndo)
		r.s.stop()
		r2 := newRecRig(t, dir, evening8)
		defer r2.s.stop()
		r2.s.handle(inOpen, `{"game":"patience"}`)
		r2.s.wg.Wait()
		r2.s.handle(inAct, marksRedo)
		r2.s.handle(inEnd, marksWin)
		if g := r2.s.records().rec.Games["patience"]; g.Won != 1 || !g.Undone {
			t.Fatalf("after a restart the same move counted again: %+v", g)
		}
	})
	t.Run("stale", func(t *testing.T) {
		dir := t.TempDir()
		r := newRecRig(t, dir, evening8)
		r.end("patience", marksEnd, marksWin)
		r.s.handle(inAct, marksUndo)
		r.s.stop()
		// An older build, between the two runs, counted another end: it writes Last and never reads the marks.
		old := `{"v":1,"games":{"patience":{"won":2,"last":"` + endKey([]byte(`{"other":1}`), "win") + `"}},"days":[]}`
		if err := writeWhole(dir, recordsFile, json.RawMessage(old)); err != nil {
			t.Fatal(err)
		}
		r2 := newRecRig(t, dir, evening8)
		defer r2.s.stop()
		r2.s.handle(inOpen, `{"game":"patience"}`)
		r2.s.wg.Wait()
		r2.s.handle(inAct, marksRedo)
		r2.s.handle(inEnd, marksWin)
		if g := r2.s.records().rec.Games["patience"]; g.Won != 3 {
			t.Fatalf("a mark of an end no longer last held back a new end: %+v", g)
		}
	})
}

// A broken or missing marks file means no mark: no notice, the records load with every count, an end counts
// as before, and the next mark writes a good file in its place.
func TestRecordsMarkFileBroken(t *testing.T) {
	end := []byte(marksEnd)
	key := endKey(end, "win")
	for name, bad := range map[string]string{
		"not json":      `{"v":1,"games":`,
		"unknown field": `{"v":1,"games":{},"more":1}`,
		"other version": `{"v":2,"games":{"patience":{"undone":"` + key + `"}}}`,
		"bad key":       `{"v":1,"games":{"patience":{"undone":"` + key + `zz"}}}`,
		"bad game":      `{"v":1,"games":{"Patience!":{"undone":"` + key + `"}}}`,
		"wrong types":   `{"v":1,"games":{"patience":{"undone":true}}}`,
		"empty":         ``,
		"directory":     "",
		"symlink":       "",
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			old := `{"v":1,"games":{"patience":{"won":4,"last":"` + key + `"}},"days":[]}`
			if err := writeWhole(dir, recordsFile, json.RawMessage(old)); err != nil {
				t.Fatal(err)
			}
			if err := newStore(dir).save("patience", end); err != nil {
				t.Fatal(err)
			}
			p := filepath.Join(dir, marksFile)
			switch name {
			case "directory":
				if err := os.Mkdir(p, 0o700); err != nil {
					t.Fatal(err)
				}
			case "symlink":
				if err := os.Symlink(filepath.Join(dir, recordsFile), p); err != nil {
					t.Fatal(err)
				}
			default:
				if err := os.WriteFile(p, []byte(bad), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			r := newRecRig(t, dir, evening8)
			defer r.s.stop()
			r.s.handle(inOpen, `{"game":"patience"}`)
			r.s.wg.Wait()
			r.s.handle(inEnd, marksWin)
			if g := r.s.records().rec.Games["patience"]; g.Won != 4 || g.Undone {
				t.Fatalf("a broken marks file changed the records: %+v", g)
			}
			r.s.handle(inAct, marksUndo)
			r.s.handle(inAct, marksRedo)
			r.s.handle(inEnd, marksWin)
			if g := r.s.records().rec.Games["patience"]; g.Won != 4 || !g.Undone {
				t.Fatalf("after a broken marks file, Undo and the same move: %+v", g)
			}
			if body, n := r.k.last(outNotice); n != 0 {
				t.Fatalf("a broken marks file gave a notice: %s", body)
			}
			if name == "directory" {
				return // nothing can take its place; the mark lives on in this run
			}
			data, err := readPlain(p)
			if err != nil {
				t.Fatalf("no good marks file in its place: %v", err)
			}
			var m markFile
			if err := kit.Decode(data, &m); err != nil || m.Games["patience"].Undone != key {
				t.Fatalf("the new marks file: %v %s", err, data)
			}
		})
	}
}
