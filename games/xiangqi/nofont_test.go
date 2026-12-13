package xiangqi

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// cjk: a sign of the Chinese script (or its punctuation and strokes).
func cjk(r rune) bool {
	return unicode.In(r, unicode.Han) || (r >= 0x2E80 && r <= 0x303F) || (r >= 0x31C0 && r <= 0x31EF)
}

// stripComments drops // comments (a line or its end) from QML and JS, so the words of a comment do not count.
func stripComments(src string) string {
	var b strings.Builder
	for _, line := range strings.Split(src, "\n") {
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		b.WriteString(line + "\n")
	}
	return b.String()
}

// The Characters set draws the old signs as our own strokes: the tablet may hold no font with these signs, so
// the game's files hold no such character, and the pieces draw with no text and no font at all. A font lookup
// would come from a Text, a Label, fillText or strokeText, a font property or a FontLoader.
func TestNoFontLookup(t *testing.T) {
	files, _ := filepath.Glob("*")
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil || strings.HasSuffix(f, ".png") {
			continue
		}
		for i, r := range string(b) {
			if cjk(r) {
				t.Errorf("%s holds a Chinese character at byte %d", f, i)
				break
			}
		}
	}
	textAPI := regexp.MustCompile(`\b(Text|Label|TextEdit|TextInput|FontLoader|fillText|strokeText|measureText|font|Theme\.sans|Theme\.serif)\b`)
	for _, f := range []string{"XqPiece.qml", "glyphs.js"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if m := textAPI.FindString(stripComments(string(b))); m != "" {
			t.Errorf("%s uses %s: the pieces must draw without a font", f, m)
		}
	}
}

// Every sign the pieces use has strokes, and every point of a stroke lies in the box of 100 by 100.
func TestGlyphTable(t *testing.T) {
	b, err := os.ReadFile("glyphs.js")
	if err != nil {
		t.Fatal(err)
	}
	src := stripComments(string(b))
	namesAt := strings.Index(src, "var names")
	strokesAt := strings.Index(src, "var strokes")
	if namesAt < 0 || strokesAt < 0 {
		t.Fatal("glyphs.js has no names or no strokes")
	}
	block := src[namesAt : strings.Index(src[namesAt:], "]\n]")+namesAt]
	names := regexp.MustCompile(`"([a-z-]+)"`).FindAllStringSubmatch(block, -1)
	if len(names) != 14 {
		t.Fatalf("%d names, want 7 for each side", len(names))
	}
	keys := map[string]bool{}
	for _, k := range regexp.MustCompile(`(?m)^\s*"([a-z-]+)":`).FindAllStringSubmatch(src[strokesAt:], -1) {
		keys[k[1]] = true
	}
	for _, n := range names {
		if !keys[n[1]] {
			t.Errorf("the sign %s has no strokes", n[1])
		}
	}
	for _, p := range regexp.MustCompile(`\[(-?\d+), (-?\d+)\]`).FindAllStringSubmatch(src, -1) {
		x, _ := strconv.Atoi(p[1])
		y, _ := strconv.Atoi(p[2])
		if x < 0 || x > 100 || y < 0 || y > 100 {
			t.Errorf("a point out of the box: %s", p[0])
		}
	}
	// The two sides differ in five of the seven kinds, as in the old sets.
	same := 0
	for k := 1; k <= 7; k++ {
		if names[k-1][1] == names[k+6][1] {
			same++
		}
	}
	if same != 2 {
		t.Errorf("%d kinds share their sign, want 2 (horse and chariot)", same)
	}
}
