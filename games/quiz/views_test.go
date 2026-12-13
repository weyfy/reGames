package quiz

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"gamespaper/games/numsquare"
)

// pack2Kinds are the second pack's kinds: the page test shows the longest subject and choice of each too.
var pack2Kinds = []string{"animal", "planet", "planetplace", "moon", "star", "painter"}

// longest is the ids of the n questions with the longest subject (choice false) or the longest of the four
// choices (choice true) in language l, longest first, ties by id; of one kind, or of all ("").
func longest(l int, choice bool, n int, kind string) []string {
	size := func(q question) int {
		if !choice {
			return utf8.RuneCountInString(q.Text[l][0])
		}
		m := 0
		for _, s := range q.Text[l][1:] {
			m = max(m, utf8.RuneCountInString(s))
		}
		return m
	}
	qs := slices.DeleteFunc(slices.Clone(bank.all), func(q question) bool { return kind != "" && Kinds[q.Kind].ID != kind })
	slices.SortFunc(qs, func(a, b question) int {
		return cmp.Or(cmp.Compare(size(b), size(a)), cmp.Compare(a.ID, b.ID))
	})
	var ids []string
	for _, q := range qs[:min(n, len(qs))] {
		ids = append(ids, q.ID)
	}
	return ids
}

// levelFor is a game level whose draw holds question q.
func levelFor(q question) int {
	switch q.Level {
	case 0:
		return 1
	case 1:
		return 2
	}
	return q.Level
}

// TestQmlViews writes tools/qmltest/views_quiz.js (NUMSQUARE_WRITE_VIEWS=1), the views its page test draws, and
// fails when the file is not the views of this build. Each view passes CheckView. The scenes: "alone" (German,
// question 3), "waiting" (two tablets, my pick in, the other's not), "answered" (two tablets, the other's pick in,
// mine not), "key" (two tablets, my pick wrong), "key-next" (the same after my Next), "key-they-next" (the same
// key after the other's Next, mine not yet), "meet" (two tablets before the round, my stamp sent), "apart" (two
// tablets of different banks), "other-bank" (a question from a room of another bank), "tablet" (against the
// tablet, the key), "two" (two on one tablet, question 4), "two-key-right" (the same question's key, Player 2's
// pick right), the four ends and "end-two-draw" (two on one tablet, equal points); then "long-<lang>-subject-<n>"
// and "long-<lang>-choice-<n>": the five longest subjects and the five longest choices of each language, and
// "long-<lang>-subject-<kind>" and "long-<lang>-choice-<kind>" the longest of each kind of the second pack, at the
// key on two tablets, my pick wrong and the other's on the longest choice, so the key's two lines say the long
// texts too.
func TestQmlViews(t *testing.T) {
	var scenes [][2]string
	// add keeps the view a tablet shows: on two tablets the seat's, else View (two on one tablet: the turn's).
	add := func(name string, g *state, seat int) {
		t.Helper()
		v := g.View()
		if g.Mode == "linked" {
			v = g.ViewFor(seat)
		}
		b, err := json.Marshal(v)
		must(t, err)
		if err := CheckView(b); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		scenes = append(scenes, [2]string{name, string(b)})
	}
	add("alone", playTo(t, `{"mode":"alone","lang":"de","level":2}`, 3, 3, "ask"), 0)
	g := playTo(t, `{"mode":"linked","lang":"en","level":2}`, 4, 2, "ask")
	must(t, act(g, 0, pick(1)))
	add("waiting", g, 0)
	g = playTo(t, `{"mode":"linked","lang":"en","level":2}`, 4, 2, "ask")
	must(t, act(g, 1, pick(1)))
	add("answered", g, 0)
	must(t, act(g, 0, pick(wrong(g, g.cur()))))
	add("key", g, 0)
	must(t, act(g, 0, `{"next":true}`))
	add("key-next", g, 0)
	g = playTo(t, `{"mode":"linked","lang":"en","level":2}`, 4, 2, "ask")
	must(t, act(g, 1, pick(1)))
	must(t, act(g, 0, pick(wrong(g, g.cur()))))
	must(t, act(g, 1, `{"next":true}`))
	add("key-they-next", g, 0)
	m := &state{Mode: "linked", Lang: "en", Level: 2, Past: [][]string{}, Phase: "meet", Stamps: []string{bankStamp, ""}}
	add("meet", m, 0)
	m = &state{Mode: "linked", Lang: "en", Level: 2, Past: [][]string{}, Phase: "meet", Stamps: []string{"", ""}}
	must(t, act(m, 1, `{"bank":"0123456789ab"}`))
	add("apart", m, 0)
	// a room of another bank: its view names a question; the page shows the sentence instead
	ob, err := json.Marshal(playTo(t, `{"mode":"linked","lang":"en","level":2}`, 4, 2, "ask").ViewFor(0))
	must(t, err)
	ob = []byte(strings.Replace(string(ob), `"bank":"`+bankStamp+`"`, `"bank":"0123456789ab"`, 1))
	must(t, CheckView(ob))
	scenes = append(scenes, [2]string{"other-bank", string(ob)})
	g = playTo(t, `{"mode":"tablet","vs":2,"lang":"en","level":3}`, 5, 4, "key")
	add("tablet", g, 0)
	g = playTo(t, `{"mode":"two","lang":"en","level":1}`, 6, 4, "ask")
	add("two", g, 0)
	// two on one tablet, the key of Player 2's question, a right pick
	g = playTo(t, `{"mode":"two","lang":"en","level":1}`, 6, 4, "ask")
	if g.cur()%2 != 1 {
		t.Fatalf("question 4 is seat %d's", g.cur()%2)
	}
	must(t, act(g, 1, pick(g.right(g.cur()))))
	add("two-key-right", g, 0)
	add("end-alone", playTo(t, `{"mode":"alone","lang":"en","level":1}`, 7, 10, "end"), 0)
	add("end-tablet", playTo(t, `{"mode":"tablet","vs":3,"lang":"en","level":2}`, 8, 10, "end"), 0)
	add("end-two", playTo(t, `{"mode":"two","lang":"de","level":2}`, 9, 20, "end"), 0)
	add("end-linked", playTo(t, `{"mode":"linked","lang":"en","level":2}`, 10, 10, "end"), 0)
	// two on one tablet, a draw: the first seed from 11 on whose round ends in equal points
	for seed := uint64(11); ; seed++ {
		if seed > 200 {
			t.Fatal("no draw in 190 seeds")
		}
		if g := playTo(t, `{"mode":"two","lang":"en","level":2}`, seed, 20, "end"); g.Score[0] == g.Score[1] {
			add("end-two-draw", g, 0)
			break
		}
	}

	for l, lang := range Langs {
		for _, choice := range []bool{false, true} {
			what := map[bool]string{false: "subject", true: "choice"}[choice]
			var long [][2]string // scene name, question id
			for n, id := range longest(l, choice, 5, "") {
				long = append(long, [2]string{fmt.Sprintf("long-%s-%s-%d", lang, what, n+1), id})
			}
			for _, k := range pack2Kinds {
				for _, id := range longest(l, choice, 1, k) {
					long = append(long, [2]string{fmt.Sprintf("long-%s-%s-%s", lang, what, k), id})
				}
			}
			for n, sc := range long {
				id := sc[1]
				q := bank.all[bank.byID[id]]
				g := newState(t, fmt.Sprintf(`{"mode":"linked","lang":%q,"level":%d}`, lang, levelFor(q)), uint64(10+n))
				g.IDs[0] = id
				long, pos := 0, 0
				for p, c := range g.order(0) {
					if s := utf8.RuneCountInString(q.Text[l][1+c]); s > long {
						long, pos = s, p
					}
				}
				mine := wrong(g, 0)
				if mine == pos {
					mine = (mine + 1) % 4
					if mine == g.right(0) {
						mine = (mine + 1) % 4
					}
				}
				must(t, act(g, 1, pick(pos)))
				must(t, act(g, 0, pick(mine)))
				add(sc[0], g, 0)
			}
		}
	}
	if err := numsquare.CheckViews("quiz", scenes); err != nil {
		t.Fatal(err)
	}
}
