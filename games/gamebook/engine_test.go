package gamebook

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// A small book for the engine's tests: each passage tries one kind of effect or condition.
const testHead = `book: test
lang: en
title: Test
start: 1
pack: 2
name pack: Bag
thing rope: rope
thing lamp: lamp
thing bread: bread
count time 1..3 start 1 shown Time: early | noon | late
count moss 0..2 start 2 clamp shown Moss: dry | damp | wet
count pip 0..5 start 1 clamp hidden
flag seen
flag kind
chapter 1: One
chapter 2: Two
`

func testBook(t *testing.T, body string) *Book {
	t.Helper()
	b := Parse("test.en.story", []byte(testHead+body))
	b.CheckIDs()
	if len(b.Errors) > 0 {
		t.Fatalf("test book: %v", b.Errors)
	}
	return b
}

// walkTo begins and takes the choices (indexes into each passage's choices).
func walkTo(t *testing.T, b *Book, picks ...int) node {
	t.Helper()
	n, err := b.begin()
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	for _, i := range picks {
		if n, err = b.step(n, i); err != nil {
			t.Fatalf("step %d at %d: %v", i, n.p.ID, err)
		}
	}
	return n
}

func thing(b *Book, n node, id string) bool { return n.st.things[b.thingAt[id]] }
func flag(b *Book, n node, id string) bool  { return n.st.flags[b.flagAt[id]] }
func count(b *Book, n node, id string) int  { return n.st.counts[b.countAt[id]] }

const effectsBody = `== 1 chapter 1
Start.
> 2 ! take rope | Take the rope.
> 3 | Go on.
> 9 ! time +1 | Wait.
> 10 ! time =3 | Wait long.
> 11 ! moss -1 | Dry.
> 12 ! flag seen | See.

== 2
! take lamp
You have the rope and the lamp.
> 4 ! drop rope | Drop the rope.
> 5 ! take bread | Take the bread too.
> 6 ! take rope | Take the rope again.

== 3
> 7 ! drop rope | Drop a rope you do not hold.
> 8 ! time -1 | Go back in time.
> 13 ! moss -3 | Dry it out.
> 14 ! moss +5 | Soak it.

== 4
! pip +9
> 15 | On.

== 5
> 15 | On.

== 6
> 15 | On.

== 7
> 15 | On.

== 8
> 15 | On.

== 9
> 15 | On.

== 10
> 15 ! time +1 | Later still.
> 16 ! time +0 | Stay.

== 11
> 15 | On.

== 12
! unflag seen, flag kind
> 15 | On.

== 13
> 15 | On.

== 14
> 15 | On.

== 15 end good: Home
Home.

== 16 end open: Still
Still.
`

func TestEffectTake(t *testing.T) {
	b := testBook(t, effectsBody)
	n := walkTo(t, b, 0)
	if !thing(b, n, "rope") || !thing(b, n, "lamp") || thing(b, n, "bread") {
		t.Fatalf("after take rope and the arrival's take lamp: %v", n.st.things)
	}
}

func TestEffectDrop(t *testing.T) {
	b := testBook(t, effectsBody)
	n := walkTo(t, b, 0, 0)
	if thing(b, n, "rope") || !thing(b, n, "lamp") {
		t.Fatalf("after drop rope: %v", n.st.things)
	}
}

func TestEffectFlagUnflag(t *testing.T) {
	b := testBook(t, effectsBody)
	n := walkTo(t, b, 5)
	if flag(b, n, "seen") || !flag(b, n, "kind") {
		t.Fatalf("flag seen on the choice, then unflag seen and flag kind on arrival: %v", n.st.flags)
	}
}

func TestEffectCountAddSet(t *testing.T) {
	b := testBook(t, effectsBody)
	if n := walkTo(t, b, 2); count(b, n, "time") != 2 {
		t.Fatalf("time +1: %d", count(b, n, "time"))
	}
	if n := walkTo(t, b, 3); count(b, n, "time") != 3 {
		t.Fatalf("time =3: %d", count(b, n, "time"))
	}
	if n := walkTo(t, b, 4); count(b, n, "moss") != 1 {
		t.Fatalf("moss -1: %d", count(b, n, "moss"))
	}
	if n := walkTo(t, b, 3, 1); count(b, n, "time") != 3 {
		t.Fatalf("time +0: %d", count(b, n, "time"))
	}
}

func TestEffectClamp(t *testing.T) {
	b := testBook(t, effectsBody)
	if n := walkTo(t, b, 1, 2); count(b, n, "moss") != 0 {
		t.Fatalf("moss -3 from 2, clamped: %d", count(b, n, "moss"))
	}
	if n := walkTo(t, b, 1, 3); count(b, n, "moss") != 2 {
		t.Fatalf("moss +5 from 2, clamped: %d", count(b, n, "moss"))
	}
	if n := walkTo(t, b, 0, 0); count(b, n, "pip") != 5 {
		t.Fatalf("hidden pip +9 from 1, clamped: %d", count(b, n, "pip"))
	}
}

// refused: the step is refused and the node stays as it was.
func refused(t *testing.T, b *Book, n node, i int, want error) {
	t.Helper()
	before := n.st.key()
	m, err := b.step(n, i)
	if err != want {
		t.Fatalf("step %d at passage %d: error %v, want %v", i, n.p.ID, err, want)
	}
	if m.p != n.p || m.st.key() != before || n.st.key() != before {
		t.Fatalf("a refused step changed the node")
	}
}

func TestRefusals(t *testing.T) {
	b := testBook(t, effectsBody)
	at2 := walkTo(t, b, 0)
	refused(t, b, at2, 1, errFault) // a full pack (two things) takes the bread
	refused(t, b, at2, 2, errFault) // the rope twice
	at3 := walkTo(t, b, 1)
	refused(t, b, at3, 0, errFault) // a drop of a rope not held
	refused(t, b, at3, 1, errFault) // time 0, outside 1..3, not clamped
	at10 := walkTo(t, b, 3)
	refused(t, b, at10, 0, errFault) // time 4
	refused(t, b, at10, 7, errStale) // no such choice
	refused(t, b, at10, -1, errStale)
	end := walkTo(t, b, 3, 1)
	refused(t, b, end, 0, errStale) // an ending takes no step
}

const condBody = `== 1 chapter 1
! take rope
> 2 ? has rope | Has.
> 2 ? lacks rope | Lacks.
> 2 ? flag seen | Flag.
> 2 ? no seen | No.
> 2 ? time <= 1 | At most one.
> 2 ? time >= 2 | At least two.
> 2 ? moss == 2 and has rope | Wet and the rope.
> 3 ! flag seen, time +1, drop rope | Change.

== 2 end good: Done
Done.

== 3
! moss -1
? has rope | You hold the rope.
? lacks rope | Your hands are empty.
Plain line one,
plain line two.

? flag seen | You saw it.
After.
> 2 ? has rope | Has.
> 2 ? lacks rope | Lacks.
> 2 ? flag seen | Flag.
> 2 ? no seen | No.
> 2 ? time <= 1 | At most one.
> 2 ? time >= 2 | At least two.
> 2 ? moss == 2 and lacks rope | Wet and no rope.
`

func shownText(b *Book, n node) []string {
	var out []string
	for _, i := range b.shown(n.p, n.st) {
		out = append(out, n.p.Choices[i].Text)
	}
	return out
}

func TestConditions(t *testing.T) {
	b := testBook(t, condBody)
	n := walkTo(t, b)
	// tested on the state after the arrival's take rope
	if got, want := shownText(b, n), []string{"Has.", "No.", "At most one.", "Wet and the rope.", "Change."}; !slices.Equal(got, want) {
		t.Fatalf("at the start: %q, want %q", got, want)
	}
	n = walkTo(t, b, 7)
	if got, want := shownText(b, n), []string{"Lacks.", "Flag.", "At least two."}; !slices.Equal(got, want) {
		t.Fatalf("after the change (moss 1 on arrival): %q, want %q", got, want)
	}
}

func TestParagraphs(t *testing.T) {
	b := testBook(t, condBody)
	n := walkTo(t, b, 7)
	got := b.paragraphs(n.p, n.st)
	want := []string{"Your hands are empty.", "Plain line one, plain line two.", "You saw it.", "After."}
	if !slices.Equal(got, want) {
		t.Fatalf("paragraphs %q, want %q", got, want)
	}
}

// Arrival effects run in order, each on the state the one before left; a later condition sees an earlier effect.
func TestArrivalOrder(t *testing.T) {
	b := testBook(t, `== 1 chapter 1
! flag seen
? flag seen ! take rope
? has rope ! time =3
? time <= 2 ! take lamp
? time == 3 | Late.
> 2 ? has rope and time == 3 | On.

== 2 end good: Done
Done.
`)
	n := walkTo(t, b)
	if !thing(b, n, "rope") || thing(b, n, "lamp") || count(b, n, "time") != 3 {
		t.Fatalf("arrival in order: things %v time %d", n.st.things, count(b, n, "time"))
	}
	if got := b.paragraphs(n.p, n.st); !slices.Equal(got, []string{"Late."}) {
		t.Fatalf("text on the state after arrival: %q", got)
	}
	if got := shownText(b, n); !slices.Equal(got, []string{"On."}) {
		t.Fatalf("choices on the state after arrival: %q", got)
	}
}

// A choice's effects run when it is taken, before the next passage's arrival.
func TestChoiceEffectsBeforeArrival(t *testing.T) {
	b := testBook(t, `== 1 chapter 1
> 2 ! take rope | On.

== 2
? has rope ! flag seen
> 3 ? flag seen | On.

== 3 end good: Done
Done.
`)
	if n := walkTo(t, b, 0); !flag(b, n, "seen") {
		t.Fatal("the arrival did not see the choice's take")
	}
}

// The trial book in testdata/ parses with its shape: 33 passages, the chapter at 27, the bad ending 13.
func TestParseTrial(t *testing.T) {
	de, en := trial(t) // testdata/: the trial stays when story/ holds the final book
	for lang, text := range map[string]string{"de": de, "en": en} {
		b := Parse("over-the-pass."+lang+".story", []byte(text))
		b.CheckIDs()
		if len(b.Errors) > 0 {
			t.Fatalf("%s: %q", lang, b.Errors)
		}
		if len(b.Passages) != 33 || len(b.Things) != 4 || len(b.Counts) != 3 || len(b.Flags) != 11 || b.start != 1 || b.pack != 3 {
			t.Fatalf("%s: %d passages, %d things, %d counts, %d flags", lang, len(b.Passages), len(b.Things), len(b.Counts), len(b.Flags))
		}
		if p := b.Passage(27); p == nil || !p.HasChapter || p.Chapter != 2 {
			t.Fatalf("%s: passage 27 opens chapter 2", lang)
		}
		if p := b.Passage(13); p == nil || p.End != "bad" {
			t.Fatalf("%s: passage 13 is a bad ending", lang)
		}
	}
}

// Faults of the parser name the file and the line. h: the last line of the test head.
func TestParseFaults(t *testing.T) {
	h := strings.Count(testHead, "\n")
	at := func(line int, msg string) string { return fmt.Sprintf("x.en.story:%d: %s", line, msg) }
	cases := []struct{ text, want string }{
		{"book: x\n", at(1, `head: "lang:" is missing`)},
		{testHead + "== 1\nok\n== x\n", at(h+3, `a passage line reads "== N", "== N chapter C" or "== N end KIND: Title"`)},
		{testHead + "== 1\n> 2 to two\n", at(h+2, `passage 1: a choice reads "> N [? COND] [! EFFECTS] | text"`)},
		{testHead + "== 1\n> 2 | Two.\nmore\n", at(h+3, `passage 1: text after the choices`)},
		{testHead + "== 1\n? maybe\n", at(h+2, `passage 1: a condition line reads "? COND | text" or "? COND ! EFFECTS"`)},
		{testHead + "== 1\n! take rope,\n", at(h+2, `an effect this format does not know: ""`)},
		{testHead + "== 1\n? time < 3 | x\n", at(h+2, `a condition this format does not know: "time < 3"`)},
		{testHead + "== 1 end sad: Sad\n", at(h+1, `passage 1: ending kind must be one of good, open, mixed, bad`)},
		{testHead + "== 1\n== 1\n", at(h+2, `passage 1 twice`)},
		{"count c 1..3 start 1 shown C: a | b\n", at(1, `count c: 2 words for 3 values`)},
		{"count c 1..3 start 4 hidden\n", at(1, `count c: the start is outside the range`)},
		{"colour: red\n", at(1, `head: a line this format does not know`)},
		{"start: one\n", at(1, `head: "start:" is no whole number`)},
		{"pack: 9999999999\n", at(1, `head: "pack:" is no whole number`)},
		{"book: x\n\xff\n", at(1, `the file is no UTF-8 text`)},
	}
	for _, c := range cases {
		b := Parse("x.en.story", []byte(c.text))
		b.CheckIDs()
		if !slices.Contains(b.Errors, c.want) {
			t.Errorf("%q: errors %q, want %q", c.text, b.Errors, c.want)
		}
	}
}

// A file that starts with a byte order mark gets one plain error that names it, and no other.
func TestParseByteOrderMark(t *testing.T) {
	want := []string{"x.en.story:1: the file starts with a byte order mark (an invisible sign some editors write first); save it as UTF-8 without one"}
	for _, text := range []string{"\ufeffbook: x\n", "\ufeff" + testHead + "== 1 chapter 1\n> 2 | a\n== 2 end good: G\n"} {
		b := Parse("x.en.story", []byte(text))
		b.CheckIDs()
		if !slices.Equal(b.Errors, want) {
			t.Errorf("%q: errors %q, want %q", text[:12], b.Errors, want)
		}
	}
	// the same book without the mark reads
	if b := Parse("x.en.story", []byte(testHead+"== 1 chapter 1\n> 2 | a\n== 2 end good: G\n")); len(b.Errors) > 0 {
		t.Fatalf("without the mark: %q", b.Errors)
	}
}

func TestParseIDFaults(t *testing.T) {
	cases := []struct{ body, want string }{
		{"== 1\n> 5 | Five.\n", "passage 1: a choice to nowhere (passage 5 does not exist)"},
		{"== 1\n> 2 ? has map | x\n== 2 end good: G\n", `passage 1: condition on "map", which is no thing of the book`},
		{"== 1\n> 2 ? flag owl | x\n== 2 end good: G\n", `passage 1: condition on "owl", which is no flag of the book`},
		{"== 1\n> 2 ? flag kind | x\n== 2 end good: G\n", `passage 1: condition on the flag "kind", which no passage or choice sets`},
		{"== 1\n> 2 ? gold >= 1 | x\n== 2 end good: G\n", `passage 1: condition on "gold", which is no count of the book`},
		{"== 1\n! gold +1\n> 2 | x\n== 2 end good: G\n", `passage 1: effect on "gold", which is no count of the book`},
		{"== 1\n! take map\n> 2 | x\n== 2 end good: G\n", `passage 1: effect on "map", which is no thing of the book`},
		{"== 1\n! flag owl\n> 2 | x\n== 2 end good: G\n", `passage 1: effect on "owl", which is no flag of the book`},
		{"== 1\nno way on\n", "passage 1: no choice and no ending"},
		{"== 1\n> 2 | x\n== 2 end good: G\n> 1 | back\n", "passage 2: an ending with choices"},
		{"== 1 chapter 7\n> 2 | x\n== 2 end good: G\n", "passage 1: chapter 7 has no title in the head"},
		{"== 2 end good: G\n", "head: the start passage 1 does not exist"},
	}
	for _, c := range cases {
		b := Parse("x.en.story", []byte(testHead+c.body))
		b.CheckIDs()
		found := false
		for _, e := range b.Errors {
			found = found || strings.HasSuffix(e, ": "+c.want)
		}
		if !found {
			t.Errorf("%q: errors %q, want %q", c.body, b.Errors, c.want)
		}
	}
}

// The checker's reading of numbers and lines: digits of any script, underscores, CR line ends.
func TestParseReading(t *testing.T) {
	b := Parse("x.en.story", []byte(strings.ReplaceAll(testHead, "start: 1", "start: ١")+"== ١ chapter 1\r\n> 2 | x\r== 2 end good: G\u0085"))
	b.CheckIDs()
	if len(b.Errors) > 0 || b.start != 1 || b.Passage(1) == nil || b.Passage(2) == nil {
		t.Fatalf("errors %q start %d", b.Errors, b.start)
	}
	for in, want := range map[string]int{"12": 12, " +7 ": 7, "-3": -3, "1_000": 1000, "٩": 9, "\U0001D7D9": 1} {
		if got, ok := number(in); !ok || got != want {
			t.Errorf("number(%q) = %d %v, want %d", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "_1", "1_", "1__0", "- 1", "x", "1.0", "1000000000"} {
		if _, ok := number(in); ok {
			t.Errorf("number(%q) read", in)
		}
	}
}

// A count's "==" holds at that number alone: moss == 1 is false at moss 2 (a mutant that reads it as ">=" would
// show it), and a choice to a passage the book lacks is never shown, even in a book whose ids were not checked.
func TestConditionEdges(t *testing.T) {
	b := testBook(t, `== 1 chapter 1
Wet.
> 2 ? moss == 1 | One.
> 2 ? moss == 2 | Two.
> 3 ! moss -1 | Dry.

== 2 end good: Done
Done.

== 3
Damp.
> 2 ? moss == 1 | One.
> 2 ? moss == 2 | Two.
`)
	if got, want := shownText(b, walkTo(t, b)), []string{"Two.", "Dry."}; !slices.Equal(got, want) {
		t.Fatalf("at moss 2: %q, want %q", got, want)
	}
	if got, want := shownText(b, walkTo(t, b, 2)), []string{"One."}; !slices.Equal(got, want) {
		t.Fatalf("at moss 1: %q, want %q", got, want)
	}

	raw := Parse("test.en.story", []byte(testHead+"== 1 chapter 1\nA.\n> 2 | There.\n> 99 | Nowhere.\n\n== 2 end good: Done\nDone.\n"))
	n, err := raw.begin()
	if err != nil {
		t.Fatal(err)
	}
	if got := raw.shown(n.p, n.st); !slices.Equal(got, []int{0}) {
		t.Fatalf("a choice to a missing passage is shown: %v", got)
	}
}
