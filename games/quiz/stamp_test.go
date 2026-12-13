package quiz

import (
	"encoding/json"
	"maps"
	"os"
	"strings"
	"testing"

	"gamespaper/kit"
)

// olderBank is the bank of a build before the second pack: this bank without the kinds the pack brought.
func olderBank(t *testing.T) *questions {
	t.Helper()
	var keep []string
	for _, line := range strings.Split(strings.TrimSuffix(BankFile, "\n"), "\n") {
		k := strings.Split(line, "\t")[1]
		if k != "painter" && k != "animal" && k != "moon" && k != "star" && k != "planet" && k != "planetplace" {
			keep = append(keep, line)
		}
	}
	b, err := readBank(strings.Join(keep, "\n") + "\n")
	must(t, err)
	return b
}

// BB's L1, seen: two tablets, one with an older bank, in a room of this build. The room draws a round from its
// bank; the older tablet's CheckView finds no star in its bank and refuses the view, so the link ends the game in
// the middle of the round with brokenView (link/remote.go), at the first question of a kind the older bank lacks.
func TestOlderBankRefusesANewKindMidRound(t *testing.T) {
	g := &state{Mode: "linked", Lang: "en", Level: 3, Past: [][]string{}, Phase: "ask", Number: 1,
		Picks: [][2]int{{notYet, notYet}}}
	star := ""
	var rest []string
	for _, q := range bank.all {
		if !fits(3, q) {
			continue
		}
		if Kinds[q.Kind].ID == "star" && star == "" {
			star = q.ID
		} else if Kinds[q.Kind].ID == "capital" && len(rest) < 9 {
			rest = append(rest, q.ID)
		}
	}
	g.IDs = append([]string{star}, rest...)
	raw, err := json.Marshal(g.ViewFor(1))
	must(t, err)
	if err := CheckView(raw); err != nil {
		t.Fatalf("this build refuses its own view: %v", err)
	}
	defer func(b *questions) { bank = b }(bank)
	bank = olderBank(t)
	if err := CheckView(raw); err == nil {
		t.Errorf("the older bank takes a star question %s it does not hold", star)
	}
}

// Two tablets meet before the first round: each sends the stamp of its bank, and the round starts on the second
// one of this build's bank. Before it neither a pick nor Next counts; after it a stamp is refused.
func TestTwoTabletsMeetBeforeTheRound(t *testing.T) {
	g0, err := newGame(json.RawMessage(`{"mode":"linked","lang":"en","level":2}`), kit.Rand(3, 7))
	must(t, err)
	g := g0.(*state)
	saveLoads := func(when string) {
		t.Helper()
		b, err := g.Save()
		must(t, err)
		if _, err := load(b); err != nil {
			t.Fatalf("%s: the save is refused: %v\n%s", when, err, b)
		}
	}
	views := func(when string) [2]view {
		t.Helper()
		var vs [2]view
		for s := range 2 {
			raw, err := json.Marshal(g.ViewFor(s))
			must(t, err)
			if err := CheckView(raw); err != nil {
				t.Fatalf("%s: seat %d: %v\n%s", when, s, err, raw)
			}
			vs[s] = g.ViewFor(s).(view)
		}
		return vs
	}
	if g.Phase != "meet" || len(g.IDs) != 0 {
		t.Fatalf("new: phase %s, %d questions", g.Phase, len(g.IDs))
	}
	if vs := views("new"); vs[0].Bank != bankStamp || vs[0].Stamped || vs[1].Stamped || vs[0].Number != 0 {
		t.Fatalf("new: %+v", vs[0])
	}
	saveLoads("new")
	refused(t, act(g, 0, pick(0)), "Waiting for the other player.")
	refused(t, act(g, 1, `{"next":true}`), "Waiting for the other player.")
	refused(t, act(g, 0, `{"bank":""}`), "unknown action")
	must(t, g.ActFor(0, stampAct(bankStamp)))
	if vs := views("one stamp"); g.Phase != "meet" || !vs[0].Stamped || vs[1].Stamped {
		t.Fatalf("one stamp: phase %s, stamped %v %v", g.Phase, vs[0].Stamped, vs[1].Stamped)
	}
	saveLoads("one stamp")
	refused(t, g.ActFor(0, stampAct(bankStamp)), "Waiting for the other player.")
	must(t, g.ActFor(1, stampAct(bankStamp)))
	if g.Phase != "ask" || len(g.IDs) != 10 || g.Number != 1 || g.Stamps != nil {
		t.Fatalf("both stamps: phase %s, %d questions, number %d, stamps %v", g.Phase, len(g.IDs), g.Number, g.Stamps)
	}
	views("both stamps")
	saveLoads("both stamps")
	refused(t, g.ActFor(1, stampAct(bankStamp)), "The round has started.")
	// a save of a meeting that cannot be is refused: both stamps of this bank in and no round, a stamp of another
	// bank and still meeting, apart without one
	for _, bad := range [][3]string{{"meet", bankStamp, bankStamp}, {"meet", "0123456789ab", ""}, {"apart", bankStamp, ""}} {
		m := &state{Mode: "linked", Lang: "en", Level: 2, Past: [][]string{}, Phase: bad[0], Stamps: []string{bad[1], bad[2]}}
		b, err := m.Save()
		must(t, err)
		if _, err := load(b); err == nil {
			t.Errorf("a save in %s with the stamps %q and %q loads", bad[0], bad[1], bad[2])
		}
		m.Stamps[0], m.Stamps[1] = m.Stamps[1], m.Stamps[0]
		b, err = m.Save()
		must(t, err)
		if _, err := load(b); err == nil {
			t.Errorf("a save in %s with the stamps %q and %q loads", bad[0], bad[2], bad[1])
		}
	}
}

// Two tablets of different banks: the stamp of another bank ends the meeting in "apart", where both tablets say
// errApart and no round starts, whichever seat sends it and when.
func TestTwoBanksNoRound(t *testing.T) {
	for _, order := range [][2]string{{bankStamp, "0123456789ab"}, {"0123456789ab", ""}} {
		g := &state{Mode: "linked", Lang: "de", Level: 3, Past: [][]string{}, Phase: "meet", Stamps: []string{"", ""}}
		for s, st := range order {
			if st != "" {
				must(t, g.ActFor(s, stampAct(st)))
			}
		}
		if g.Phase != "apart" || len(g.IDs) != 0 {
			t.Fatalf("%v: phase %s, %d questions", order, g.Phase, len(g.IDs))
		}
		for s := range 2 {
			raw, err := json.Marshal(g.ViewFor(s))
			must(t, err)
			must(t, CheckView(raw))
			if v := g.ViewFor(s).(view); v.Phase != "apart" || v.Stamped {
				t.Errorf("%v: seat %d sees %+v", order, s, v)
			}
			for _, a := range []string{pick(1), `{"next":true}`, `{"goon":true}`, `{"again":true}`, string(stampAct(bankStamp))} {
				refused(t, act(g, s, a), errApart)
			}
		}
		if over, _ := g.Outcome(); over {
			t.Errorf("%v: apart is an outcome", order)
		}
		b, _ := g.Save()
		if _, err := load(b); err != nil {
			t.Errorf("%v: the save is refused: %v", order, err)
		}
	}
}

// A tablet takes a view of another bank's room (or of a room before the stamp) without looking at its question,
// as the page then shows errApart alone; a view before the round holds nothing of a question.
func TestCheckViewOfTheMeeting(t *testing.T) {
	g := playTo(t, `{"mode":"linked","lang":"en","level":2}`, 15, 3, "key")
	raw, _ := json.Marshal(g.ViewFor(0))
	var v map[string]any
	must(t, json.Unmarshal(raw, &v))
	for name, b := range map[string]any{"another bank": "0123456789ab", "a room before the stamp": nil} {
		w := maps.Clone(v)
		w["bank"] = b
		if b == nil {
			delete(w, "bank")
		}
		w["question"] = map[string]any{"id": "star:Q0:Q0", "prompt": "?", "subject": "?", "choices": []string{"a", "b", "c", "d"}}
		x, _ := json.Marshal(w)
		if err := CheckView(x); err != nil {
			t.Errorf("%s: refused: %v", name, err)
		}
	}
	lies := map[string]func(v map[string]any){
		"stamped in the round": func(v map[string]any) { v["stamped"] = true },
	}
	m := &state{Mode: "linked", Lang: "en", Level: 2, Past: [][]string{}, Phase: "meet", Stamps: []string{bankStamp, ""}}
	mraw, _ := json.Marshal(m.ViewFor(0))
	must(t, CheckView(mraw))
	meetLies := map[string]func(v map[string]any){
		"a number before the round": func(v map[string]any) { v["number"] = 1 },
		"a question":                func(v map[string]any) { qs(v)["id"] = g.IDs[0] },
		"a pick":                    func(v map[string]any) { v["mine"] = 0 },
		"a key":                     func(v map[string]any) { v["right"] = 0 },
		"a score":                   func(v map[string]any) { v["scores"] = []int{1, 0} },
		"a result":                  func(v map[string]any) { v["result"] = "win" },
		"20 questions":              func(v map[string]any) { v["total"] = 20 },
		"stamped while apart":       func(v map[string]any) { v["phase"] = "apart" },
		"two on one tablet":         func(v map[string]any) { v["mode"] = "two"; delete(v, "bank") },
	}
	for _, c := range []struct {
		raw  []byte
		lies map[string]func(v map[string]any)
	}{{raw, lies}, {mraw, meetLies}} {
		for name, lie := range c.lies {
			var w map[string]any
			must(t, json.Unmarshal(c.raw, &w))
			lie(w)
			x, _ := json.Marshal(w)
			if CheckView(x) == nil {
				t.Errorf("%s: passes: %s", name, x)
			}
		}
	}
	// a stamp outside two tablets
	a := playTo(t, `{"mode":"alone","lang":"en","level":2}`, 15, 2, "ask")
	araw, _ := json.Marshal(a.ViewFor(0))
	must(t, json.Unmarshal(araw, &v))
	v["bank"] = bankStamp
	x, _ := json.Marshal(v)
	if CheckView(x) == nil {
		t.Errorf("a stamp alone: passes")
	}
}

// The stamp changes with a text of the bank and with a prompt, and Page.qml holds this build's.
func TestBankStamp(t *testing.T) {
	if Stamp(BankFile) != bankStamp || len(bankStamp) != 12 {
		t.Fatalf("stamp %q", bankStamp)
	}
	if Stamp(strings.Replace(BankFile, "\t", "\tx", 1)) == bankStamp {
		t.Errorf("a changed bank keeps the stamp")
	}
	k := Kinds[0].Prompt
	Kinds[0].Prompt[1] += "x"
	other := Stamp(BankFile)
	Kinds[0].Prompt = k
	if other == bankStamp {
		t.Errorf("a changed prompt keeps the stamp")
	}
	page, err := os.ReadFile("Page.qml")
	must(t, err)
	if want := `readonly property string bankStamp: "` + bankStamp + `"`; !strings.Contains(string(page), want) {
		t.Errorf("Page.qml does not hold %s: run tools/quiz-bank.sh write", want)
	}
}
