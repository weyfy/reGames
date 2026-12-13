package quiz

import (
	"encoding/binary"
	"os"
	"slices"
	"testing"
)

// cmapHas reads the Unicode BMP subtable (format 4) of a TrueType font and tells whether a character has a
// glyph in it.
func cmapHas(t *testing.T, path string) func(rune) bool {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	u16 := func(o int) int { return int(binary.BigEndian.Uint16(b[o:])) }
	u32 := func(o int) int { return int(binary.BigEndian.Uint32(b[o:])) }
	cm := -1
	for i := range u16(4) {
		rec := 12 + 16*i
		if string(b[rec:rec+4]) == "cmap" {
			cm = u32(rec + 8)
		}
	}
	if cm < 0 {
		t.Fatalf("%s: no cmap", path)
	}
	sub := -1
	for i := range u16(cm + 2) {
		rec := cm + 4 + 8*i
		if pid, eid := u16(rec), u16(rec+2); (pid == 3 && eid == 1) || pid == 0 {
			if o := cm + u32(rec+4); u16(o) == 4 {
				sub = o
				break
			}
		}
	}
	if sub < 0 {
		t.Fatalf("%s: no cmap format 4", path)
	}
	segs := u16(sub+6) / 2
	ends, starts := sub+14, sub+16+2*segs
	deltas, offs := starts+2*segs, starts+4*segs
	return func(r rune) bool {
		c := int(r)
		if c > 0xffff {
			return false
		}
		for i := range segs {
			if c > u16(ends+2*i) {
				continue
			}
			if c < u16(starts+2*i) {
				return false
			}
			ro := u16(offs + 2*i)
			if ro == 0 {
				return (c+u16(deltas+2*i))&0xffff != 0
			}
			g := u16(offs + 2*i + ro + 2*(c-u16(starts+2*i)))
			return g != 0 && (g+u16(deltas+2*i))&0xffff != 0
		}
		return false
	}
}

// Every character the quiz shows (the bank and the prompts, both languages) has a glyph in the shipped fonts,
// regular and bold (the key's line is bold).
func TestGlyphs(t *testing.T) {
	chars := map[rune]bool{}
	for _, q := range bank.all {
		for _, l := range q.Text {
			for _, s := range l {
				for _, r := range s {
					chars[r] = true
				}
			}
		}
	}
	for _, k := range Kinds {
		for _, p := range k.Prompt {
			for _, r := range p {
				chars[r] = true
			}
		}
	}
	var all []rune
	for r := range chars {
		all = append(all, r)
	}
	slices.Sort(all)
	if len(all) < 60 {
		t.Fatalf("only %d characters read", len(all))
	}
	for _, f := range []string{"Inter-Regular.ttf", "Inter-Bold.ttf"} {
		has := cmapHas(t, "../../shell/fonts/"+f)
		// the reader itself: letters it must find, characters no such font has
		for _, r := range "aZ?äßő" {
			if !has(r) {
				t.Fatalf("%s: the reader misses %q", f, r)
			}
		}
		for _, r := range "中क\U0001F600" {
			if has(r) {
				t.Fatalf("%s: the reader finds %q", f, r)
			}
		}
		for _, r := range all {
			if !has(r) {
				t.Errorf("%s: no glyph for %q (U+%04X)", f, r, r)
			}
		}
	}
	t.Logf("%d characters", len(all))
}
