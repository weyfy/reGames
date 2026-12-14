package gamebook

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The story files (docs/story-format.md): one plain text file per book and language, <book>.<lang>.story.
// The parser reads a file the way the build's checks read it (story_test.go): the same lines are passages, head
// lines, text, conditions, effects and choices, and the same faults are named, with the file and the line.
// It never panics: a fault is a line in Book.Errors.

//go:embed story/*.story
var storyFS embed.FS

// The kinds of an ending.
var endKinds = []string{"good", "open", "mixed", "bad"}

// maxNumber: the largest number the parser takes. The format names no bound; a larger number is a fault.
const maxNumber = 999999999

// Thing: a thing that can be in the pack: its id and its shown word.
type Thing struct {
	ID, Word string
}

// Count: a number of the story. Hidden counts never show; shown ones show a word per value on the sheet.
type Count struct {
	ID            string
	Lo, Hi, Start int
	Clamp, Hidden bool
	Label         string
	Words         []string
}

// Cond: one part of a condition. Kind is has, lacks, flag, no, or one of <=, >=, == (then N is the number).
type Cond struct {
	Kind, ID string
	N        int
}

// Effect: one part of an effect. Kind is take, drop, flag, unflag or count; a count's Op is its text ("+1",
// "-2", "=3"), N its number and Set whether it sets (=) rather than adds.
type Effect struct {
	Kind, ID, Op string
	N            int
	Set          bool
}

// Item: a line of a passage that is no choice: text (Cond empty: always shown), fx (effects on arrival), must
// (the writer's claim) or sign (the warning before a bad or mixed ending).
type Item struct {
	Kind string
	Line int
	Cond []Cond
	Fx   []Effect
	Text string
}

// Choice: a choice to passage To, shown when Cond holds; its effects run when it is taken.
type Choice struct {
	Line, To int
	Cond     []Cond
	Fx       []Effect
	Text     string
}

// Passage: "== N", "== N chapter C" or "== N end KIND: Title", then its items and choices.
type Passage struct {
	ID, Line   int
	Chapter    int
	HasChapter bool
	End        string // "" for a passage that is no ending
	EndTitle   string
	Items      []Item
	Choices    []Choice
}

// Book: one story file read.
type Book struct {
	Name     string            // the file's name, for the faults
	Head     map[string]string // book, lang, title, start, pack, packname: the head's text
	Things   []Thing
	Counts   []Count
	Flags    []string // as written, a flag written twice twice
	Chapters map[int]string
	Passages []*Passage // in the order of their first line
	Errors   []string

	thingAt map[string]int
	countAt map[string]int
	flagAt  map[string]int // the flags without repeats, in the order of their first line
	nflags  int
	passAt  map[int]int
	start   int
	startOK bool
	pack    int
	packOK  bool
	idsDone bool
}

func (b *Book) err(line int, format string, args ...any) {
	b.Errors = append(b.Errors, fmt.Sprintf("%s:%d: %s", b.Name, line, fmt.Sprintf(format, args...)))
}

// Passage gives the passage with this number, or nil.
func (b *Book) Passage(id int) *Passage {
	if i, ok := b.passAt[id]; ok {
		return b.Passages[i]
	}
	return nil
}

// Start: the first passage's number.
func (b *Book) Start() int { return b.start }

// The patterns of the format. \d is any decimal digit and \w any letter, digit or underscore, as the checker
// reads them.
const dg = `\p{Nd}`

var (
	rxPassage = regexp.MustCompile(`^== (` + dg + `+)(?: chapter (` + dg + `+))?(?: end ([\p{L}\p{N}_]+): (.+))?$`)
	rxHead    = regexp.MustCompile(`^(book|lang|title|start|pack): (.+)$`)
	rxPack    = regexp.MustCompile(`^name pack: (.+)$`)
	rxThing   = regexp.MustCompile(`^thing ([a-z]+): (.+)$`)
	rxCount   = regexp.MustCompile(`^count ([a-z]+) (-?` + dg + `+)\.\.(-?` + dg + `+) start (-?` + dg + `+)( clamp)? (?:(hidden)|shown ([^:]+): (.+))$`)
	rxFlag    = regexp.MustCompile(`^flag ([a-z]+)$`)
	rxChapter = regexp.MustCompile(`^chapter (` + dg + `+): (.+)$`)
	rxChoice  = regexp.MustCompile(`^> (` + dg + `+)(?: \? (.+?))?(?: ! (.+?))? \| (.+)$`)
	rxMust    = regexp.MustCompile(`^must: (.+)$`)
	rxSign    = regexp.MustCompile(`^sign: (.+)$`)
	rxCondFx  = regexp.MustCompile(`^\? (.+?) ! (.+)$`)
	rxFx      = regexp.MustCompile(`^! (.+)$`)
	rxCondTxt = regexp.MustCompile(`^\? (.+?) \| (.+)$`)
	rxCondA   = regexp.MustCompile(`^(has|lacks|flag|no) ([a-z]+)$`)
	rxCondB   = regexp.MustCompile(`^([a-z]+) (<=|>=|==) (-?` + dg + `+)$`)
	rxFxA     = regexp.MustCompile(`^(take|drop|flag|unflag) ([a-z]+)$`)
	rxFxB     = regexp.MustCompile(`^([a-z]+) ([+-]` + dg + `+|=-?` + dg + `+)$`)
)

// isSpace: white space as the checker counts it (also the separators 0x1c to 0x1f).
func isSpace(r rune) bool { return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f) }

func rstrip(s string) string { return strings.TrimRightFunc(s, isSpace) }
func strip(s string) string  { return strings.TrimFunc(s, isSpace) }

// fields splits at runs of white space.
func fields(s string) []string { return strings.FieldsFunc(s, isSpace) }

// digit: the value of a decimal digit of any script. Unicode keeps each script's digits in runs of ten from 0.
func digit(r rune) int {
	n := 0
	for unicode.Is(unicode.Nd, r-rune(n)-1) {
		n++
	}
	return n % 10
}

// number reads a whole number, as the checker's int() does: white space round it, a sign, decimal digits of any
// script, single underscores between digits. ok is false for anything else and for a number past maxNumber.
func number(s string) (int, bool) {
	s = strip(s)
	neg := false
	if strings.HasPrefix(s, "-") || strings.HasPrefix(s, "+") {
		neg = s[0] == '-'
		s = s[1:]
	}
	if s == "" {
		return 0, false
	}
	n, last := 0, '_'
	for _, r := range s {
		switch {
		case r == '_':
			if last == '_' {
				return 0, false
			}
		case unicode.Is(unicode.Nd, r):
			n = n*10 + digit(r)
			if n > maxNumber {
				return 0, false
			}
		default:
			return 0, false
		}
		last = r
	}
	if last == '_' {
		return 0, false
	}
	if neg {
		n = -n
	}
	return n, true
}

// lines splits a file into lines as the checker reads it: \r\n and \r are line ends, and so are the other line
// breaks of Unicode.
func lines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	var out []string
	var cur strings.Builder
	for _, r := range text {
		switch r {
		case '\n', '\v', '\f', 0x1c, 0x1d, 0x1e, 0x85, 0x2028, 0x2029:
			out = append(out, cur.String())
			cur.Reset()
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

// Parse reads one story file. name is the file's name for the faults.
func Parse(name string, data []byte) *Book {
	b := &Book{Name: name, Head: map[string]string{}, Chapters: map[int]string{}, thingAt: map[string]int{},
		countAt: map[string]int{}, flagAt: map[string]int{}, passAt: map[int]int{}}
	if !utf8.Valid(data) {
		b.err(1, "the file is no UTF-8 text")
		return b
	}
	if strings.HasPrefix(string(data), "\ufeff") {
		b.err(1, "the file starts with a byte order mark (an invisible sign some editors write first); save it as UTF-8 without one")
		return b
	}
	var cur *Passage
	for i, raw := range lines(string(data)) {
		n := i + 1
		line := rstrip(raw)
		if strings.HasPrefix(line, "#") {
			continue
		}
		if m := rxPassage.FindStringSubmatch(line); m != nil {
			pid, ok := number(m[1])
			if !ok {
				b.err(n, "a number past %d", maxNumber)
				cur = &Passage{} // the lines that follow go nowhere
				continue
			}
			if _, twice := b.passAt[pid]; twice {
				b.err(n, "passage %d twice", pid)
			}
			cur = &Passage{ID: pid, Line: n, End: m[3], EndTitle: m[4]}
			if m[2] != "" {
				c, ok := number(m[2])
				if !ok {
					b.err(n, "a number past %d", maxNumber)
				}
				cur.Chapter, cur.HasChapter = c, true
			}
			if cur.End != "" && !oneOf(cur.End, endKinds) {
				b.err(n, "passage %d: ending kind must be one of %s", pid, strings.Join(endKinds, ", "))
			}
			if at, twice := b.passAt[pid]; twice {
				b.Passages[at] = cur // the later one stands, at the first one's place
			} else {
				b.passAt[pid] = len(b.Passages)
				b.Passages = append(b.Passages, cur)
			}
			continue
		}
		if strings.HasPrefix(line, "==") {
			b.err(n, `a passage line reads "== N", "== N chapter C" or "== N end KIND: Title"`)
			continue
		}
		if cur == nil {
			b.headLine1(n, line)
		} else {
			b.bodyLine(n, line, cur)
		}
	}
	for _, k := range []string{"book", "lang", "title", "start", "pack"} {
		if _, ok := b.Head[k]; !ok {
			b.err(1, `head: "%s:" is missing`, k)
		}
	}
	b.startOK = true // a missing start reads as passage 0, as the checker reads it
	if s, ok := b.Head["start"]; ok {
		if b.start, b.startOK = number(s); !b.startOK {
			b.err(1, `head: "start:" is no whole number`)
		}
	}
	if s, ok := b.Head["pack"]; ok {
		if b.pack, b.packOK = number(s); !b.packOK {
			b.err(1, `head: "pack:" is no whole number`)
		}
	}
	for _, f := range b.Flags {
		if _, ok := b.flagAt[f]; !ok {
			b.flagAt[f] = b.nflags
			b.nflags++
		}
	}
	return b
}

func oneOf(s string, list []string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func (b *Book) headLine1(n int, line string) {
	if line == "" {
		return
	}
	if m := rxHead.FindStringSubmatch(line); m != nil {
		b.Head[m[1]] = m[2]
		return
	}
	if m := rxPack.FindStringSubmatch(line); m != nil {
		b.Head["packname"] = m[1]
		return
	}
	if m := rxThing.FindStringSubmatch(line); m != nil {
		if i, ok := b.thingAt[m[1]]; ok {
			b.Things[i].Word = m[2]
		} else {
			b.thingAt[m[1]] = len(b.Things)
			b.Things = append(b.Things, Thing{m[1], m[2]})
		}
		return
	}
	if m := rxCount.FindStringSubmatch(line); m != nil {
		lo, ok1 := number(m[2])
		hi, ok2 := number(m[3])
		st, ok3 := number(m[4])
		if !ok1 || !ok2 || !ok3 {
			b.err(n, "a number past %d", maxNumber)
			return
		}
		c := Count{ID: m[1], Lo: lo, Hi: hi, Start: st, Clamp: m[5] != "", Hidden: m[6] != "", Label: m[7]}
		if m[8] != "" {
			for _, w := range strings.Split(m[8], "|") {
				c.Words = append(c.Words, strip(w))
			}
		}
		if !c.Hidden && len(c.Words) != c.Hi-c.Lo+1 {
			b.err(n, "count %s: %d words for %d values", m[1], len(c.Words), c.Hi-c.Lo+1)
		}
		if !(c.Lo <= c.Start && c.Start <= c.Hi) {
			b.err(n, "count %s: the start is outside the range", m[1])
		}
		if i, ok := b.countAt[m[1]]; ok {
			b.Counts[i] = c
		} else {
			b.countAt[m[1]] = len(b.Counts)
			b.Counts = append(b.Counts, c)
		}
		return
	}
	if m := rxFlag.FindStringSubmatch(line); m != nil {
		b.Flags = append(b.Flags, m[1])
		return
	}
	if m := rxChapter.FindStringSubmatch(line); m != nil {
		c, ok := number(m[1])
		if !ok {
			b.err(n, "a number past %d", maxNumber)
			return
		}
		b.Chapters[c] = m[2]
		return
	}
	b.err(n, "head: a line this format does not know")
}

func (b *Book) bodyLine(n int, line string, cur *Passage) {
	if strings.HasPrefix(line, ">") {
		m := rxChoice.FindStringSubmatch(line)
		if m == nil {
			b.err(n, `passage %d: a choice reads "> N [? COND] [! EFFECTS] | text"`, cur.ID)
			return
		}
		to, ok := number(m[1])
		if !ok {
			b.err(n, "a number past %d", maxNumber)
			return
		}
		cur.Choices = append(cur.Choices, Choice{Line: n, To: to, Cond: b.cond(n, m[2]), Fx: b.effects(n, m[3]), Text: m[4]})
		return
	}
	if len(cur.Choices) > 0 && line != "" {
		b.err(n, "passage %d: text after the choices", cur.ID)
	}
	if m := rxMust.FindStringSubmatch(line); m != nil {
		cur.Items = append(cur.Items, Item{Kind: "must", Line: n, Cond: b.cond(n, m[1])})
		return
	}
	if m := rxSign.FindStringSubmatch(line); m != nil {
		cur.Items = append(cur.Items, Item{Kind: "sign", Line: n, Text: m[1]})
		return
	}
	if m := rxCondFx.FindStringSubmatch(line); m != nil && !strings.Contains(line, " | ") {
		cur.Items = append(cur.Items, Item{Kind: "fx", Line: n, Cond: b.cond(n, m[1]), Fx: b.effects(n, m[2])})
		return
	}
	if m := rxFx.FindStringSubmatch(line); m != nil {
		cur.Items = append(cur.Items, Item{Kind: "fx", Line: n, Fx: b.effects(n, m[1])})
		return
	}
	if m := rxCondTxt.FindStringSubmatch(line); m != nil {
		cur.Items = append(cur.Items, Item{Kind: "text", Line: n, Cond: b.cond(n, m[1]), Text: m[2]})
		return
	}
	if strings.HasPrefix(line, "?") {
		b.err(n, `passage %d: a condition line reads "? COND | text" or "? COND ! EFFECTS"`, cur.ID)
		return
	}
	cur.Items = append(cur.Items, Item{Kind: "text", Line: n, Text: line})
}

func (b *Book) cond(n int, s string) []Cond {
	var out []Cond
	if s == "" {
		return out
	}
	for _, part := range strings.Split(s, " and ") {
		part = strip(part)
		if m := rxCondA.FindStringSubmatch(part); m != nil {
			out = append(out, Cond{Kind: m[1], ID: m[2]})
			continue
		}
		if m := rxCondB.FindStringSubmatch(part); m != nil {
			if v, ok := number(m[3]); ok {
				out = append(out, Cond{Kind: m[2], ID: m[1], N: v})
				continue
			}
		}
		b.err(n, `a condition this format does not know: "%s"`, part)
	}
	return out
}

func (b *Book) effects(n int, s string) []Effect {
	var out []Effect
	if s == "" {
		return out
	}
	for _, part := range strings.Split(s, ",") {
		part = strip(part)
		if m := rxFxA.FindStringSubmatch(part); m != nil {
			out = append(out, Effect{Kind: m[1], ID: m[2]})
			continue
		}
		if m := rxFxB.FindStringSubmatch(part); m != nil {
			set := strings.HasPrefix(m[2], "=")
			if v, ok := number(strings.TrimPrefix(m[2], "=")); ok {
				out = append(out, Effect{Kind: "count", ID: m[1], Op: m[2], N: v, Set: set})
				continue
			}
		}
		b.err(n, `an effect this format does not know: "%s"`, part)
	}
	return out
}

// CheckIDs: every thing, flag and count a line names is declared, a tested flag is set somewhere, every choice
// leads to a passage, an ending has no choice and every other passage has one, a chapter has its title, and the
// start passage exists. The faults go to Errors, as the build's checks name them.
func (b *Book) CheckIDs() {
	if b.idsDone {
		return
	}
	b.idsDone = true
	setFlags := map[string]bool{}
	type test struct {
		line, pid int
		flag      string
	}
	var tested []test
	declared := func(f string) bool { _, ok := b.flagAt[f]; return ok }
	for _, p := range b.Passages {
		type list struct {
			line int
			cond []Cond
			fx   []Effect
		}
		var ls []list
		for _, it := range p.Items {
			ls = append(ls, list{it.Line, it.Cond, it.Fx})
		}
		for _, c := range p.Choices {
			ls = append(ls, list{c.Line, c.Cond, c.Fx})
		}
		for _, l := range ls {
			for _, c := range l.cond {
				switch c.Kind {
				case "has", "lacks":
					if _, ok := b.thingAt[c.ID]; !ok {
						b.err(l.line, `passage %d: condition on "%s", which is no thing of the book`, p.ID, c.ID)
					}
				case "flag", "no":
					if !declared(c.ID) {
						b.err(l.line, `passage %d: condition on "%s", which is no flag of the book`, p.ID, c.ID)
					}
					tested = append(tested, test{l.line, p.ID, c.ID})
				default:
					if _, ok := b.countAt[c.ID]; !ok {
						b.err(l.line, `passage %d: condition on "%s", which is no count of the book`, p.ID, c.ID)
					}
				}
			}
			for _, f := range l.fx {
				switch f.Kind {
				case "take", "drop":
					if _, ok := b.thingAt[f.ID]; !ok {
						b.err(l.line, `passage %d: effect on "%s", which is no thing of the book`, p.ID, f.ID)
					}
				case "flag", "unflag":
					if !declared(f.ID) {
						b.err(l.line, `passage %d: effect on "%s", which is no flag of the book`, p.ID, f.ID)
					}
					if f.Kind == "flag" {
						setFlags[f.ID] = true
					}
				case "count":
					if _, ok := b.countAt[f.ID]; !ok {
						b.err(l.line, `passage %d: effect on "%s", which is no count of the book`, p.ID, f.ID)
					}
				}
			}
		}
		for _, c := range p.Choices {
			if b.Passage(c.To) == nil {
				b.err(c.Line, "passage %d: a choice to nowhere (passage %d does not exist)", p.ID, c.To)
			}
		}
		if p.End != "" && len(p.Choices) > 0 {
			b.err(p.Line, "passage %d: an ending with choices", p.ID)
		}
		if p.End == "" && len(p.Choices) == 0 {
			b.err(p.Line, "passage %d: no choice and no ending", p.ID)
		}
		if _, ok := b.Chapters[p.Chapter]; p.HasChapter && !ok {
			b.err(p.Line, "passage %d: chapter %d has no title in the head", p.ID, p.Chapter)
		}
	}
	for _, t := range tested {
		if declared(t.flag) && !setFlags[t.flag] {
			b.err(t.line, `passage %d: condition on the flag "%s", which no passage or choice sets`, t.pid, t.flag)
		}
	}
	if b.startOK && b.Passage(b.start) == nil {
		b.err(1, "head: the start passage %d does not exist", b.start)
	}
}

// signature: the book's structure, each part as text: the head's ids and ranges; per passage its chapter, its
// ending kind, every condition, effect, sign and "must:" in order, and every choice's target, condition and
// effect. No prose. Both languages must share it (check 7), and a save's stamp is taken over it, so a fix of the
// text keeps a reader's place while a change of the way restarts the reading.
func (b *Book) signature() (string, map[int][4]string) {
	q := func(k string) string {
		if v, ok := b.Head[k]; ok {
			return fmt.Sprintf("%q", v)
		}
		return "none"
	}
	var hd strings.Builder
	fmt.Fprintf(&hd, "%s %s %s |", q("book"), q("start"), q("pack"))
	for _, t := range b.Things {
		fmt.Fprintf(&hd, " %q", t.ID)
	}
	hd.WriteString(" |")
	for _, c := range b.Counts {
		fmt.Fprintf(&hd, " %q %d %d %d %v %v %d;", c.ID, c.Lo, c.Hi, c.Start, c.Clamp, c.Hidden, len(c.Words))
	}
	hd.WriteString(" |")
	for _, f := range b.Flags {
		fmt.Fprintf(&hd, " %q", f)
	}
	hd.WriteString(" |")
	var chs []int
	for c := range b.Chapters {
		chs = append(chs, c)
	}
	sort.Ints(chs)
	for _, c := range chs {
		fmt.Fprintf(&hd, " %d", c)
	}
	conds := func(cs []Cond) string {
		var sb strings.Builder
		for _, c := range cs {
			switch c.Kind {
			case "has", "lacks", "flag", "no":
				fmt.Fprintf(&sb, "(%q %q)", c.Kind, c.ID)
			default:
				fmt.Fprintf(&sb, "(%q %q %d)", c.Kind, c.ID, c.N)
			}
		}
		return sb.String()
	}
	effs := func(fx []Effect) string {
		var sb strings.Builder
		for _, f := range fx {
			if f.Kind == "count" {
				fmt.Fprintf(&sb, "(%q %q %q)", f.Kind, f.ID, f.Op)
			} else {
				fmt.Fprintf(&sb, "(%q %q)", f.Kind, f.ID)
			}
		}
		return sb.String()
	}
	ps := map[int][4]string{}
	for _, p := range b.Passages {
		var items, ch strings.Builder
		for _, it := range p.Items {
			switch {
			case it.Kind == "fx":
				fmt.Fprintf(&items, "[effects %s %s]", conds(it.Cond), effs(it.Fx))
			case it.Kind == "must":
				fmt.Fprintf(&items, "[must %s]", conds(it.Cond))
			case it.Kind == "sign":
				items.WriteString("[sign]")
			case it.Kind == "text" && len(it.Cond) > 0:
				fmt.Fprintf(&items, "[shown if %s]", conds(it.Cond))
			}
		}
		for _, c := range p.Choices {
			fmt.Fprintf(&ch, "[choice %d %s %s]", c.To, conds(c.Cond), effs(c.Fx))
		}
		chapter := "none"
		if p.HasChapter {
			chapter = fmt.Sprint(p.Chapter)
		}
		end := "none"
		if p.End != "" {
			end = p.End
		}
		ps[p.ID] = [4]string{chapter, end, items.String(), ch.String()}
	}
	return hd.String(), ps
}

// A volume: the two files of one book, read and checked for ids. Only a book whose files read without a fault
// is offered; the build's checks (story_test.go) prove more of each.
type volume struct {
	id    string
	stamp string // a hash of the book's structure (signature): a save of another way through the book starts again
	langs map[string]*Book
}

// The languages a book is written in, both of them.
var langs = []string{"de", "en"}

var (
	volumes []*volume
	volAt   = map[string]*volume{}
)

func init() {
	volumes, volAt = readVolumes(storyFS, "story")
}

// readVolumes reads the books of a folder: a pair of files <id>.de.story and <id>.en.story with one id.
func readVolumes(fsys embed.FS, dir string) ([]*volume, map[string]*volume) {
	ents, _ := fsys.ReadDir(dir)
	files := map[string]map[string][]byte{}
	for _, e := range ents {
		name := e.Name()
		id, lang, ok := splitName(name)
		if !ok {
			continue
		}
		data, err := fsys.ReadFile(path.Join(dir, name))
		if err != nil {
			continue
		}
		if files[id] == nil {
			files[id] = map[string][]byte{}
		}
		files[id][lang] = data
	}
	ids := make([]string, 0, len(files))
	for id := range files {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var out []*volume
	at := map[string]*volume{}
	for _, id := range ids {
		if v := makeVolume(id, files[id]); v != nil {
			out = append(out, v)
			at[id] = v
		}
	}
	return out, at
}

var rxName = regexp.MustCompile(`^([a-z0-9]+(?:-[a-z0-9]+)*)\.(de|en)\.story$`)

func splitName(name string) (id, lang string, ok bool) {
	m := rxName.FindStringSubmatch(name)
	if m == nil {
		return "", "", false
	}
	return m[1], m[2], true
}

// makeVolume reads both files of a book; a book with a missing file or a fault is left out.
func makeVolume(id string, files map[string][]byte) *volume {
	v := &volume{id: id, langs: map[string]*Book{}}
	h := sha256.New()
	for _, lang := range langs {
		data, ok := files[lang]
		if !ok {
			return nil
		}
		b := Parse(id+"."+lang+".story", data)
		b.CheckIDs()
		if len(b.Errors) > 0 || b.Head["book"] != id || b.Head["lang"] != lang {
			return nil
		}
		v.langs[lang] = b
		h.Write([]byte(b.structure()))
	}
	v.stamp = hex.EncodeToString(h.Sum(nil))[:16]
	return v
}

// structure: the signature as one text, the passages in the order of their numbers.
func (b *Book) structure() string {
	head, ps := b.signature()
	ids := make([]int, 0, len(ps))
	for id := range ps {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	var sb strings.Builder
	sb.WriteString(head + "\n")
	for _, id := range ids {
		p := ps[id]
		fmt.Fprintf(&sb, "%d %s %s %s %s\n", id, p[0], p[1], p[2], p[3])
	}
	return sb.String()
}
