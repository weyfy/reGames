package quiz

import (
	"bytes"
	"encoding/json"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"gamespaper/kit"
)

// playTo plays a new game with the options to the given question number and phase, picking at random.
func playTo(t testing.TB, opts string, seed uint64, number int, phase string) *state {
	g0, err := newGame(json.RawMessage(opts), kit.Rand(seed, 7))
	if err != nil {
		t.Fatal(err)
	}
	g := met(t, g0.(*state))
	r := rand.New(rand.NewPCG(seed, 9))
	for g.Number < number || g.Phase != phase {
		if g.Phase == "end" {
			t.Fatalf("%s: no %s at %d", opts, phase, number)
		}
		i := g.cur()
		switch {
		case g.Phase == "key":
			for s := range g.Seats() {
				if !g.Next[s] && g.Number == g.cur()+1 && g.Phase == "key" {
					if err := g.ActFor(s, json.RawMessage(`{"next":true}`)); err != nil {
						t.Fatal(err)
					}
				}
			}
		default:
			for s := range 2 {
				if g.answers(i)[s] && g.Picks[i][s] == notYet && (s < g.Seats() || g.Mode == "two") {
					if err := g.ActFor(s, json.RawMessage(pick(r.IntN(4)))); err != nil {
						t.Fatal(err)
					}
					break
				}
			}
		}
	}
	return g
}

// saveMap is the save of g as JSON fields.
func saveMap(t *testing.T, g *state) map[string]any {
	t.Helper()
	b, err := g.Save()
	must(t, err)
	var m map[string]any
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber() // the seed is 64 bits: a float would change it
	must(t, d.Decode(&m))
	return m
}

func loadMap(m map[string]any) error {
	b, _ := json.Marshal(m)
	_, err := load(b)
	return err
}

// otherLevelID is a bank question that does not fit the level.
func otherLevelID(t *testing.T, level int) string {
	for _, q := range bank.all {
		if !fits(level, q) {
			return q.ID
		}
	}
	t.Fatal("every question fits")
	return ""
}

// Each check of a save, one case each: the case loads before it is spoiled and is refused after.
func TestHostileSaves(t *testing.T) {
	type c struct {
		opts   string
		number int
		phase  string
		spoil  func(m map[string]any, g *state)
	}
	set := func(k string, v any) func(map[string]any, *state) {
		return func(m map[string]any, _ *state) { m[k] = v }
	}
	picks := func(f func(p [][2]int, g *state)) func(map[string]any, *state) {
		return func(m map[string]any, g *state) {
			p := slices.Clone(g.Picks)
			f(p, g)
			m["picks"] = p
		}
	}
	const alone, tablet, two, linked = `{"mode":"alone","level":1}`, `{"mode":"tablet","vs":2,"level":3}`,
		`{"mode":"two","lang":"de"}`, `{"mode":"linked","level":2}`
	cases := map[string]c{
		"an unknown field":      {alone, 3, "ask", set("bonus", 1)},
		"a third language":      {alone, 3, "ask", set("lang", "fr")},
		"level 4":               {alone, 3, "ask", set("level", 4)},
		"an unknown mode":       {alone, 3, "ask", set("mode", "race")},
		"a strength when alone": {alone, 3, "ask", set("vs", 2)},
		"the tablet at 4":       {tablet, 3, "ask", set("vs", 4)},
		"an unknown phase":      {alone, 3, "ask", set("phase", "over")},
		"nine questions":        {alone, 3, "ask", func(m map[string]any, g *state) { m["ids"] = g.IDs[:9] }},
		"two tablets with 20":   {linked, 3, "ask", func(m map[string]any, g *state) { m["ids"] = append(g.IDs, g.IDs...) }},
		"a question twice":      {alone, 3, "ask", func(m map[string]any, g *state) { m["ids"] = append(slices.Clone(g.IDs[:9]), g.IDs[0]) }},
		"a question twice in a past round": {alone, 3, "ask", func(m map[string]any, g *state) {
			m["past"] = [][]string{{g.IDs[0], g.IDs[1], g.IDs[0]}}
		}},
		"six past rounds": {alone, 3, "ask", func(m map[string]any, g *state) {
			m["past"] = [][]string{g.IDs, g.IDs, g.IDs, g.IDs, g.IDs, g.IDs}
		}},
		"an empty past round":                   {alone, 3, "ask", set("past", [][]string{{}})},
		"no past list":                          {alone, 3, "ask", set("past", nil)},
		"number 0":                              {alone, 3, "ask", set("number", 0)},
		"number 11":                             {alone, 3, "ask", set("number", 11)},
		"fewer picks":                           {alone, 3, "ask", func(m map[string]any, g *state) { m["picks"] = g.Picks[:2] }},
		"a pick of a seat that does not answer": {alone, 3, "ask", picks(func(p [][2]int, _ *state) { p[0][1] = 2 })},
		"Anna answers Ben's question":           {two, 4, "ask", picks(func(p [][2]int, _ *state) { p[1][0] = 2 })},
		"an earlier question not answered":      {alone, 3, "ask", picks(func(p [][2]int, _ *state) { p[1][0] = notYet })},
		"none on one tablet":                    {alone, 3, "ask", picks(func(p [][2]int, _ *state) { p[1][0] = none })},
		"a fifth answer":                        {linked, 3, "ask", picks(func(p [][2]int, _ *state) { p[0][1] = 4 })},
		"a pick below none":                     {linked, 3, "ask", picks(func(p [][2]int, _ *state) { p[0][1] = -3 })},
		"the tablet picked before the person":   {tablet, 3, "ask", picks(func(p [][2]int, g *state) { p[2][1] = g.tabletPick(2) })},
		"the tablet picked another wrong one": {tablet, 6, "key", picks(func(p [][2]int, g *state) {
			for i := range p {
				if r := g.right(i); p[i][1] != r {
					for w := range 4 {
						if w != r && w != p[i][1] {
							p[i][1] = w
							return
						}
					}
				}
			}
			t.Fatal("the tablet was right six times")
		})},
		"the key before Dan picked": {linked, 3, "ask", func(m map[string]any, g *state) {
			p := slices.Clone(g.Picks)
			p[2][0] = 0
			m["picks"], m["phase"] = p, "key"
		}},
		"a question asked again after both picked": {linked, 3, "key", set("phase", "ask")},
		"a score not counted":                      {linked, 4, "key", func(m map[string]any, g *state) { m["score"] = [2]int{g.Score[0] + 1, g.Score[1]} }},
		"the end before the last question":         {alone, 4, "key", set("phase", "end")},
		"a key at the last question":               {alone, 10, "end", set("phase", "key")},
		"Next alone":                               {alone, 4, "key", set("next", [2]bool{true, false})},
		"Next on both":                             {linked, 4, "key", set("next", [2]bool{true, true})},
		"Next while asking":                        {linked, 4, "ask", set("next", [2]bool{false, true})},
		"Next after going on without Dan": {linked, 4, "key", func(m map[string]any, g *state) {
			p := slices.Clone(g.Picks)
			sc := g.Score
			if p[3][1] == g.right(3) {
				sc[1]--
			}
			p[3][1] = none
			m["picks"], m["score"], m["next"] = p, sc, [2]bool{true, false}
		}},
		"Again alone":          {alone, 10, "end", set("again", [2]bool{true, false})},
		"Again on both":        {linked, 10, "end", set("again", [2]bool{true, true})},
		"Again during a round": {linked, 4, "key", set("again", [2]bool{false, true})},
		"a number as a string": {alone, 3, "ask", set("number", "3")},
		"a seed below zero":    {alone, 3, "ask", set("seed", -1)},
	}
	for name, k := range cases {
		g := playTo(t, k.opts, 11, k.number, k.phase)
		m := saveMap(t, g)
		if err := loadMap(m); err != nil {
			t.Fatalf("%s: the save before the spoiling is refused: %v", name, err)
		}
		k.spoil(m, g)
		if err := loadMap(m); err == nil {
			t.Errorf("%s: loads", name)
		} else if _, notice := kit.NoticeText(err); err.Error() == errOld || notice {
			t.Errorf("%s: refused as old questions", name)
		}
	}
}

// A save with a question the bank no longer has in the round in play is refused with its own words, a notice for
// the player (kit.Notice); so is a question the bank has on another level now (the levels move with the fame of
// the facts). A gone question only in a past round is dropped (TestPastGone). Two past rounds may share a
// question.
func TestOldQuestions(t *testing.T) {
	g := playTo(t, `{"mode":"alone"}`, 12, 2, "ask")
	m := saveMap(t, g)
	m["past"] = [][]string{{g.IDs[0], g.IDs[1]}, {g.IDs[1]}}
	if err := loadMap(m); err != nil {
		t.Errorf("two past rounds that share a question: %v", err)
	}
	for _, spoil := range []func(m map[string]any, g *state){
		func(m map[string]any, g *state) { m["ids"] = append(slices.Clone(g.IDs[:9]), "capital:Q999999999") },
		func(m map[string]any, g *state) { m["ids"] = append(slices.Clone(g.IDs[:9]), otherLevelID(t, 2)) },
	} {
		g := playTo(t, `{"mode":"alone"}`, 12, 2, "ask")
		m := saveMap(t, g)
		spoil(m, g)
		err := loadMap(m)
		if text, ok := kit.NoticeText(err); !ok || text != "This quiz was made with older questions. A new one starts." {
			t.Errorf("refused with %v, not with the notice for the player", err)
		}
	}
}

// round1Save is a save as the code of fix round 1 wrote it (the form is the same now): alone, for children, at the
// end of the round. Five of its questions have a reverse or a sister question in the bank (capitalof, neighbour
// the other way round, elname of the same element).
const round1Save = `{"mode":"alone","lang":"de","level":1,"vs":0,"seed":3582522853516492005,` +
	`"ids":["neighbour:Q1028:Q262:child","capital:Q40:Q1741:child","elsymbol:Q1096:child","fraction:1:08",` +
	`"row:1:33","elname:Q663:child","fraction:1:05","sum:1:33","neighbour:Q794:Q399:child","capital:Q38:Q220:child"],` +
	`"number":10,"picks":[[1,-1],[0,-1],[0,-1],[2,-1],[1,-1],[1,-1],[0,-1],[1,-1],[3,-1],[1,-1]],` +
	`"next":[false,false],"score":[1,0],"phase":"end","past":[],"again":[false,false]}`

// A save of fix round 1 loads and saves the same bytes; Again after it asks none of its facts, also not by the
// reverse or sister question, over many seeds of the next round.
func TestRound1SaveLoads(t *testing.T) {
	h, err := load([]byte(round1Save))
	must(t, err)
	b, err := h.Save()
	must(t, err)
	if string(b) != round1Save {
		t.Fatalf("the save of round 1 saves as\n%s", b)
	}
	ago := factsAgo([][]string{h.(*state).IDs})
	for s := range uint64(300) {
		h, _ := load([]byte(round1Save))
		g := h.(*state)
		g.rnd = kit.Rand(s, 7)
		must(t, act(g, 0, `{"again":true}`))
		if len(g.Past) != 1 || len(g.IDs) != perPerson {
			t.Fatalf("seed %d: past %v, %d questions", s, g.Past, len(g.IDs))
		}
		for i, id := range g.IDs {
			if ago[g.question(i).Fact] {
				t.Fatalf("seed %d: the round after the save asks %s, a fact of the saved round", s, id)
			}
		}
	}
}

// Saves of every mode and phase load and save the same bytes, and keep on playing the same.
func TestSaveRoundTrip(t *testing.T) {
	for _, o := range []string{`{"mode":"alone"}`, `{"mode":"tablet","vs":3,"lang":"de","level":1}`, `{"mode":"two"}`, `{"mode":"linked","level":3}`} {
		for _, at := range []struct {
			n     int
			phase string
		}{{1, "ask"}, {5, "key"}, {7, "ask"}} {
			g := playTo(t, o, 13, at.n, at.phase)
			b, err := g.Save()
			must(t, err)
			h, err := load(b)
			if err != nil {
				t.Fatalf("%s at %d %s: %v", o, at.n, at.phase, err)
			}
			c, _ := h.Save()
			if string(b) != string(c) {
				t.Fatalf("%s: a load changes the save", o)
			}
		}
		g := playTo(t, o, 13, len(playTo(t, o, 13, 1, "ask").IDs), "end")
		b, _ := g.Save()
		if _, err := load(b); err != nil {
			t.Fatalf("%s at the end: %v", o, err)
		}
	}
	// a pick on two tablets made while Ben was away
	g := newState(t, `{"mode":"linked"}`, 14)
	must(t, act(g, 1, `{"goon":true}`))
	must(t, act(g, 1, pick(g.right(0))))
	must(t, act(g, 1, `{"next":true}`))
	must(t, act(g, 0, `{"goon":true}`))
	b, _ := g.Save()
	if _, err := load(b); err != nil {
		t.Fatalf("a round with none in it: %v", err)
	}
}

// randomPlay plays a round at random, Next and Again among the taps, and gives every view of every seat to f.
func randomPlay(t testing.TB, opts string, seed uint64, steps int, f func(raw []byte, g *state)) {
	g0, err := newGame(json.RawMessage(opts), kit.Rand(seed, 3))
	if err != nil {
		t.Fatal(err)
	}
	g := g0.(*state)
	r := rand.New(rand.NewPCG(seed, 4))
	acts := []string{`{"next":true}`, `{"goon":true}`, `{"again":true}`, pick(0), pick(1), pick(2), pick(3),
		string(stampAct(bankStamp))}
	for range steps {
		for s := range 2 {
			if s == 1 && g.Mode != "linked" && g.Mode != "two" {
				continue // no second seat
			}
			b, err := json.Marshal(g.ViewFor(s))
			if err != nil {
				t.Fatal(err)
			}
			f(b, g)
		}
		b, _ := json.Marshal(g.View())
		f(b, g)
		_ = g.ActFor(r.IntN(2), json.RawMessage(acts[r.IntN(len(acts))]))
		if s, _ := g.Save(); s != nil {
			if _, err := load(s); err != nil {
				t.Fatalf("%s seed %d: the game's own save is refused: %v\n%s", opts, seed, err, s)
			}
		}
	}
}

// Every view the game gives passes CheckView, in every mode, through whole rounds and Again.
func TestEveryViewPassesCheckView(t *testing.T) {
	for _, o := range []string{`{"mode":"alone","level":1}`, `{"mode":"tablet","vs":1,"lang":"de"}`, `{"mode":"two","level":3}`,
		`{"mode":"linked"}`, `{"mode":"linked","lang":"de","level":1}`} {
		for seed := range uint64(30) {
			phases := map[string]bool{}
			randomPlay(t, o, seed, 300, func(raw []byte, g *state) {
				phases[g.Phase] = true
				if err := CheckView(raw); err != nil {
					t.Fatalf("%s seed %d: %v\n%s", o, seed, err, raw)
				}
			})
			want := 3
			if strings.Contains(o, "linked") {
				want = 4 // and "meet" before the first round
			}
			if seed == 0 && len(phases) != want {
				t.Errorf("%s: the random play saw only %v", o, phases)
			}
		}
	}
}

// Each lie in a view CheckView must catch.
func TestCheckViewCatchesLies(t *testing.T) {
	g := playTo(t, `{"mode":"linked","lang":"en","level":2}`, 15, 3, "key")
	b, _ := json.Marshal(g.ViewFor(1))
	if err := CheckView(b); err != nil {
		t.Fatal(err)
	}
	q := g.question(2)
	r := g.right(2)
	otherID := ""
	for _, x := range bank.all {
		if x.Kind == q.Kind && x.ID != q.ID && fits(2, x) {
			otherID = x.ID
			break
		}
	}
	lies := map[string]func(v map[string]any){
		"an unknown field":           func(v map[string]any) { v["hint"] = 1 },
		"a question not in the bank": func(v map[string]any) { qs(v)["id"] = "capital:Q999999999" },
		"another question's id":      func(v map[string]any) { qs(v)["id"] = otherID },
		"a wrong subject":            func(v map[string]any) { qs(v)["subject"] = "Atlantis" },
		"the other language's subject": func(v map[string]any) {
			qs(v)["subject"] = q.Text[1][0] + map[bool]string{true: "x", false: ""}[q.Text[1][0] == q.Text[0][0]]
		},
		"a wrong prompt": func(v map[string]any) { qs(v)["prompt"] = "Which one?" },
		"a fifth choice": func(v map[string]any) { qs(v)["choices"].([]any)[3] = "Atlantis" },
		"a choice twice": func(v map[string]any) { c := qs(v)["choices"].([]any); c[(r+1)%4] = c[r] },
		"a wrong key":    func(v map[string]any) { v["right"] = (r + 1) % 4 },
		"a question of another level": func(v map[string]any) {
			for _, x := range bank.all {
				if !fits(2, x) {
					v["question"] = map[string]any{"id": x.ID, "prompt": Kinds[x.Kind].Prompt[0], "subject": x.Text[0][0],
						"choices": x.Text[0][1:]}
					v["right"] = 0
					return
				}
			}
		},
		"a key off the board":         func(v map[string]any) { v["right"] = 4 },
		"a key while asking":          func(v map[string]any) { v["phase"] = "ask" },
		"no key under the key":        func(v map[string]any) { delete(v, "right") },
		"the other's pick at 5":       func(v map[string]any) { v["other"] = 5 },
		"my pick at 7":                func(v map[string]any) { v["mine"] = 7 },
		"number 11 of 10":             func(v map[string]any) { v["number"] = 11 },
		"20 questions on two tablets": func(v map[string]any) { v["total"] = 20 },
		"a score of 11":               func(v map[string]any) { v["scores"] = []int{11, 0} },
		"a score above the number":    func(v map[string]any) { v["scores"] = []int{0, 4} },
		"seat 2":                      func(v map[string]any) { v["seat"] = 2 },
		"level 4":                     func(v map[string]any) { v["level"] = 4 },
		"a third language":            func(v map[string]any) { v["lang"] = "fr" },
		"a mode word":                 func(v map[string]any) { v["mode"] = "alone" },
		"a result in the round":       func(v map[string]any) { v["result"] = "win" },
		"Again in the round":          func(v map[string]any) { v["theyAgain"] = true },
		"another record kind":         func(v map[string]any) { v["record"] = "de2" },
		"the end at 3 of 10":          func(v map[string]any) { v["phase"] = "end" },
	}
	for name, lie := range lies {
		var v map[string]any
		must(t, json.Unmarshal(b, &v))
		lie(v)
		x, _ := json.Marshal(v)
		if CheckView(x) == nil {
			t.Errorf("%s: passes", name)
		}
	}
	// the lies of the other modes and of the end
	one := func(opts string, n int, phase string, seat int, lie func(v map[string]any)) {
		t.Helper()
		g := playTo(t, opts, 16, n, phase)
		var v map[string]any
		b, _ := json.Marshal(g.ViewFor(seat))
		must(t, CheckView(b))
		must(t, json.Unmarshal(b, &v))
		lie(v)
		x, _ := json.Marshal(v)
		if CheckView(x) == nil {
			t.Errorf("%s %d %s: passes: %s", opts, n, phase, x)
		}
	}
	one(`{"mode":"alone"}`, 2, "key", 0, func(v map[string]any) { v["other"] = 1 })
	one(`{"mode":"alone"}`, 2, "key", 0, func(v map[string]any) { v["otherDone"] = true })
	one(`{"mode":"alone"}`, 2, "ask", 0, func(v map[string]any) { v["mine"] = 1 })
	one(`{"mode":"alone"}`, 2, "ask", 0, func(v map[string]any) { v["seat"] = 1 })
	one(`{"mode":"alone"}`, 10, "end", 0, func(v map[string]any) { v["result"] = "win" })
	one(`{"mode":"tablet","vs":2}`, 2, "key", 0, func(v map[string]any) { v["vs"] = 0 })
	one(`{"mode":"two"}`, 4, "key", 1, func(v map[string]any) { v["total"] = 10 })
	one(`{"mode":"two"}`, 4, "key", 1, func(v map[string]any) { v["next"] = true })
	one(`{"mode":"linked"}`, 10, "end", 0, func(v map[string]any) {
		v["result"] = map[string]string{"win": "loss", "loss": "draw", "draw": "win"}[v["result"].(string)]
	})
	one(`{"mode":"linked"}`, 10, "end", 0, func(v map[string]any) { v["theyNext"] = true })
}

func qs(v map[string]any) map[string]any { return v["question"].(map[string]any) }

// FuzzLoad: no input panics; what loads saves to a save that loads again, and its views pass CheckView.
func FuzzLoad(f *testing.F) {
	for i, o := range []string{`{"mode":"alone"}`, `{"mode":"tablet","vs":3}`, `{"mode":"two","lang":"de"}`, `{"mode":"linked","level":1}`} {
		for _, at := range []struct {
			n     int
			phase string
		}{{1, "ask"}, {3, "key"}} {
			b, _ := playTo(f, o, uint64(i), at.n, at.phase).Save()
			f.Add(b)
		}
	}
	f.Add([]byte(`{}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		g, err := load(data)
		if err != nil {
			return
		}
		b, err := g.Save()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := load(b); err != nil {
			t.Fatalf("a loaded save does not load again: %v", err)
		}
		s := g.(*state)
		for seat := range 2 {
			if seat == 1 && s.Mode != "linked" && s.Mode != "two" {
				continue
			}
			v, _ := json.Marshal(s.ViewFor(seat))
			if err := CheckView(v); err != nil {
				t.Fatalf("seat %d: %v\n%s", seat, err, v)
			}
		}
		for _, a := range []string{pick(0), `{"next":true}`, `{"goon":true}`, `{"again":true}`} {
			_ = s.ActFor(0, json.RawMessage(a))
		}
	})
}

// FuzzCheckView: no input panics.
func FuzzCheckView(f *testing.F) {
	for i, o := range []string{`{"mode":"alone"}`, `{"mode":"tablet","vs":3}`, `{"mode":"two","lang":"de"}`, `{"mode":"linked","level":1}`} {
		g := playTo(f, o, uint64(i), 3, "key")
		for seat := range 2 {
			b, _ := json.Marshal(g.ViewFor(seat))
			f.Add(b)
		}
	}
	f.Add([]byte(`{"question":{"id":"x"}}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		_ = CheckView(json.RawMessage(data))
	})
}

// Saves that master's code wrote (the first pack's bank; testdata/master-saves.json: alone for children and with
// a past round, linked with one pick, two tablets at the key, two at the end) load with this bank, save as the
// same fields, keep their questions, and play on to the end with every view passing CheckView; two tablets that
// load the linked save and get the same taps agree.
func TestMasterSavesLoad(t *testing.T) {
	data, err := os.ReadFile("testdata/master-saves.json")
	must(t, err)
	var saves map[string]json.RawMessage
	must(t, json.Unmarshal(data, &saves))
	if len(saves) != 5 {
		t.Fatalf("%d saves of master, want 5", len(saves))
	}
	fields := func(b []byte) any {
		var v any
		d := json.NewDecoder(bytes.NewReader(b))
		d.UseNumber()
		must(t, d.Decode(&v))
		return v
	}
	for name, raw := range saves {
		h, err := load(raw)
		if err != nil {
			t.Fatalf("%s: master's save is refused: %v", name, err)
		}
		g := h.(*state)
		b, err := g.Save()
		must(t, err)
		if !reflect.DeepEqual(fields(b), fields(raw)) {
			t.Fatalf("%s: master's save saves as\n%s", name, b)
		}
		ids := slices.Clone(g.IDs)
		r := rand.New(rand.NewPCG(uint64(len(name)), 5))
		seats := 1 // a second seat views only on two tablets and in turns on one
		if g.Mode == "linked" || g.Mode == "two" {
			seats = 2
		}
		for step := 0; g.Phase != "end" && step < 400; step++ {
			for s := range seats {
				v, err := json.Marshal(g.ViewFor(s))
				must(t, err)
				if err := CheckView(v); err != nil {
					t.Fatalf("%s step %d: %v", name, step, err)
				}
			}
			a := pick(r.IntN(4))
			if g.Phase == "key" {
				a = `{"next":true}`
			}
			_ = g.ActFor(r.IntN(2), json.RawMessage(a))
		}
		if g.Phase != "end" {
			t.Fatalf("%s: the round does not end", name)
		}
		if !slices.Equal(g.IDs, ids) {
			t.Fatalf("%s: the round in play changed its questions", name)
		}
	}
	// two tablets: the same save and the same taps give the same game
	var both [2][]byte
	for i := range both {
		h, err := load(saves["linked-ask-one-pick"])
		must(t, err)
		g := h.(*state)
		g.rnd = kit.Rand(21, 7)
		for _, a := range []string{pick(1), pick(2), `{"next":true}`, `{"goon":true}`, pick(0)} {
			_ = act(g, 0, a)
			_ = act(g, 1, a)
		}
		both[i], err = g.Save()
		must(t, err)
	}
	if !bytes.Equal(both[0], both[1]) {
		t.Fatalf("two tablets with master's save disagree:\n%s\n%s", both[0], both[1])
	}
}

// olderBankSaves are saves that master wrote before the bank of pack G27b (review BE): alone-hard-past-gone has a
// question the bank no longer has only in its past round; alone-hard-gone and tablet-hard-left have one in the
// round in play.
func olderBankSaves(t *testing.T) map[string]json.RawMessage {
	t.Helper()
	data, err := os.ReadFile("testdata/older-bank-saves.json")
	must(t, err)
	var saves map[string]json.RawMessage
	must(t, json.Unmarshal(data, &saves))
	return saves
}

// A question the bank no longer has only in an earlier round (review BE, Low 3; pack T8): the save loads, the
// round in play keeps its questions, picks, score and place, the gone question leaves the past (a round left
// empty goes), the save after it loads again, and the round plays to its end and Again starts the next. A gone
// question in the round in play still gives the quiz's words for the player.
func TestPastGone(t *testing.T) {
	saves := olderBankSaves(t)
	var was state
	must(t, json.Unmarshal(saves["alone-hard-past-gone"], &was))
	gone := 0
	for _, r := range was.Past {
		for _, id := range r {
			if _, ok := bank.byID[id]; !ok {
				gone++
			}
		}
	}
	for _, id := range was.IDs {
		if _, ok := bank.byID[id]; !ok {
			t.Fatalf("the round in play has a gone question %s: no test of the past alone", id)
		}
	}
	if gone == 0 {
		t.Fatal("the past has no gone question: no test")
	}
	h, err := load(saves["alone-hard-past-gone"])
	if err != nil {
		t.Fatalf("a gone question only in the past turns the save down: %v", err)
	}
	g := h.(*state)
	if !slices.Equal(g.IDs, was.IDs) || !slices.Equal(g.Picks, was.Picks) || g.Score != was.Score ||
		g.Number != was.Number || g.Phase != was.Phase || g.Seed != was.Seed {
		t.Fatalf("the round in play changed: %+v", g)
	}
	kept := 0
	for _, r := range g.Past {
		for _, id := range r {
			if _, ok := bank.byID[id]; !ok {
				t.Fatalf("the gone question %s stays in the past", id)
			}
			kept++
		}
	}
	all := 0
	for _, r := range was.Past {
		all += len(r)
	}
	if kept != all-gone {
		t.Fatalf("the past kept %d questions, want %d (each known one)", kept, all-gone)
	}
	b, err := g.Save()
	must(t, err)
	_, err = load(b)
	must(t, err)
	r := rand.New(rand.NewPCG(3, 5))
	for step := 0; g.Phase != "end" && step < 100; step++ {
		a := pick(r.IntN(4))
		if g.Phase == "key" {
			a = `{"next":true}`
		}
		must(t, act(g, 0, a))
	}
	if g.Phase != "end" || !slices.Equal(g.IDs, was.IDs) {
		t.Fatalf("the round does not play to its end with its questions: %s", g.Phase)
	}
	must(t, act(g, 0, `{"again":true}`))
	if g.Phase != "ask" || len(g.IDs) != perPerson {
		t.Fatalf("Again after the loaded round: %s, %d questions", g.Phase, len(g.IDs))
	}
	// a past round of gone questions only goes; the past stays a list, not null
	m := saveMap(t, playTo(t, `{"mode":"alone"}`, 12, 2, "ask"))
	m["past"] = [][]string{{"elname:Q0"}}
	b, _ = json.Marshal(m)
	h, err = load(b)
	must(t, err)
	if p := h.(*state).Past; p == nil || len(p) != 0 {
		t.Fatalf("a past round of gone questions only: %v", p)
	}
	// a gone question in the round in play
	for _, name := range []string{"alone-hard-gone", "tablet-hard-left"} {
		_, err := load(saves[name])
		if text, ok := kit.NoticeText(err); !ok || text != errOld {
			t.Errorf("%s: %v, want the quiz's words for the player", name, err)
		}
	}
}

// Saves that master's build c8ff4b00 wrote with today's bank (testdata/master-build-saves.json, pack T8: alone in
// both languages, under the key, at the end and with a past round, against the tablet, two on one tablet, two
// tablets after one stamp, with one pick and at the end) load without a notice, save as the same bytes, and play
// on: a round to its end, then Again.
func TestMasterBuildSavesLoad(t *testing.T) {
	data, err := os.ReadFile("testdata/master-build-saves.json")
	must(t, err)
	var file struct {
		Build, Stamp string
		Saves        map[string]json.RawMessage
	}
	must(t, json.Unmarshal(data, &file))
	if file.Build != "c8ff4b00" || file.Stamp != bankStamp || len(file.Saves) != 9 {
		t.Fatalf("build %s, stamp %s (this bank %s), %d saves; want c8ff4b00, this bank, 9", file.Build, file.Stamp,
			bankStamp, len(file.Saves))
	}
	for name, raw := range file.Saves {
		var compact bytes.Buffer
		must(t, json.Compact(&compact, raw))
		h, err := load(raw)
		if err != nil {
			t.Fatalf("%s: master's save is refused: %v", name, err)
		}
		g := h.(*state)
		b, err := g.Save()
		must(t, err)
		if !bytes.Equal(b, compact.Bytes()) {
			t.Fatalf("%s: master's save saves as\n%s\nnot\n%s", name, b, compact.Bytes())
		}
		ids := slices.Clone(g.IDs)
		r := rand.New(rand.NewPCG(uint64(len(name)), 11))
		for step := 0; g.Phase != "end" && step < 400; step++ {
			for s := range 2 {
				if s == 1 && g.Mode != "linked" && g.Mode != "two" {
					break
				}
				v, err := json.Marshal(g.ViewFor(s))
				must(t, err)
				if err := CheckView(v); err != nil {
					t.Fatalf("%s step %d: %v", name, step, err)
				}
			}
			a := pick(r.IntN(4))
			switch g.Phase {
			case "key":
				a = `{"next":true}`
			case "meet":
				a = `{"bank":"` + bankStamp + `"}`
			}
			_ = g.ActFor(r.IntN(2), json.RawMessage(a))
		}
		if g.Phase != "end" || !slices.Equal(g.IDs, ids) && !strings.HasPrefix(name, "linked-meet") {
			t.Fatalf("%s: phase %s; the round in play kept its questions: %v", name, g.Phase, slices.Equal(g.IDs, ids))
		}
		for s := range 2 {
			_ = g.ActFor(s, json.RawMessage(`{"again":true}`))
		}
		if g.Phase != "ask" || g.Number != 1 {
			t.Fatalf("%s: Again gives phase %s, question %d", name, g.Phase, g.Number)
		}
	}
}
