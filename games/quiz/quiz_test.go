package quiz

import (
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"gamespaper/kit"
)

// newState starts a game with the options as JSON and a fixed seed.
func newState(t *testing.T, opts string, seed uint64) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 7))
	if err != nil {
		t.Fatalf("new %s: %v", opts, err)
	}
	return met(t, g.(*state))
}

// met sends both seats' stamps of this build on two tablets, so the round starts (meet).
func met(t testing.TB, g *state) *state {
	t.Helper()
	if g.Phase == "meet" {
		for s := range 2 {
			if err := g.ActFor(s, stampAct(bankStamp)); err != nil {
				t.Fatal(err)
			}
		}
	}
	return g
}

func stampAct(s string) json.RawMessage { return json.RawMessage(fmt.Sprintf(`{"bank":%q}`, s)) }

func act(g *state, seat int, a string) error { return g.ActFor(seat, json.RawMessage(a)) }

func pick(n int) string { return fmt.Sprintf(`{"pick":%d}`, n) }

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// refused wants an error that says want.
func refused(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("not refused; want %q", want)
	}
	if err.Error() != want {
		t.Fatalf("refused with %q; want %q", err.Error(), want)
	}
}

// wrong is a wrong place of question i.
func wrong(g *state, i int) int { return (g.right(i) + 1) % 4 }

// viewOf is the view of a seat as JSON fields.
func viewOf(t *testing.T, g *state, seat int) map[string]any {
	t.Helper()
	b, err := json.Marshal(g.ViewFor(seat))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	must(t, json.Unmarshal(b, &m))
	return m
}

// Anna alone: ten questions, a point for each right answer, the score is the result.
func TestAnnaAloneTenQuestions(t *testing.T) {
	g := newState(t, `{"mode":"alone","lang":"en","level":2}`, 1)
	if len(g.IDs) != 10 || g.Number != 1 || g.Phase != "ask" {
		t.Fatalf("start: %d questions, number %d, phase %s", len(g.IDs), g.Number, g.Phase)
	}
	for i := range 10 {
		p := g.right(i)
		if i%3 == 0 {
			p = wrong(g, i)
		}
		must(t, act(g, 0, pick(p)))
		if i < 9 {
			if g.Phase != "key" {
				t.Fatalf("question %d: phase %s after the pick", i+1, g.Phase)
			}
			must(t, act(g, 0, `{"next":true}`))
		}
	}
	if g.Phase != "end" || g.Score != [2]int{6, 0} {
		t.Fatalf("end: phase %s, score %v (want 6 right of 10)", g.Phase, g.Score)
	}
	if over, w := g.Outcome(); !over || w != -1 {
		t.Errorf("Outcome alone = %v, %d", over, w)
	}
	v := viewOf(t, g, 0)
	if v["mode"] != "" || v["result"] != "" || v["scores"].([]any)[0] != 6.0 {
		t.Errorf("end view alone: %v", v)
	}
}

// "Against the tablet" with the first choice "Alone" is the record game.
func TestTabletWithoutStrengthIsAlone(t *testing.T) {
	g := newState(t, `{"mode":"tablet","vs":0,"lang":"de","level":1}`, 2)
	if g.Mode != "alone" || g.Vs != 0 {
		t.Errorf("mode %s vs %d", g.Mode, g.Vs)
	}
	g = newState(t, `{}`, 2)
	if g.Mode != "alone" || g.Lang != "de" || g.Level != 2 {
		t.Errorf("the defaults: %s %s %d", g.Mode, g.Lang, g.Level)
	}
	g = newState(t, `{"mode":"two","vs":3}`, 2)
	if g.Vs != 0 {
		t.Errorf("two on one tablet keeps a strength: %d", g.Vs)
	}
}

func TestOptionsRefused(t *testing.T) {
	for _, o := range []string{`{"lang":"fr"}`, `{"level":0}`, `{"level":4}`, `{"mode":"tablet","vs":4}`,
		`{"mode":"tablet","vs":-1}`, `{"mode":"race"}`, `{"colour":1}`, `{"mode":"linked","vs":2,"level":2}x`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("%s is taken", o)
		}
	}
}

// Ben against the tablet: after Ben's pick the tablet picks, and the key shows both.
func TestBenAgainstTheTablet(t *testing.T) {
	g := newState(t, `{"mode":"tablet","vs":2,"lang":"en","level":3}`, 3)
	if g.Seats() != 1 {
		t.Fatalf("seats %d", g.Seats())
	}
	if err := act(g, 1, pick(0)); err == nil {
		t.Fatal("the tablet's seat takes a pick from outside")
	}
	for i := range 10 {
		v := viewOf(t, g, 0)
		if _, ok := v["other"]; ok || v["otherDone"] != false {
			t.Fatalf("question %d: the tablet's pick shows before Ben's: %v", i+1, v)
		}
		must(t, g.Act(json.RawMessage(pick(g.right(i)))))
		if g.Picks[i][1] != g.tabletPick(i) {
			t.Fatalf("question %d: the tablet picked %d, its seed says %d", i+1, g.Picks[i][1], g.tabletPick(i))
		}
		v = viewOf(t, g, 0)
		if v["other"] != float64(g.tabletPick(i)) || v["right"] != float64(g.right(i)) {
			t.Fatalf("question %d: the key %v", i+1, v)
		}
		if i < 9 {
			must(t, g.Act(json.RawMessage(`{"next":true}`)))
		}
	}
	tab := 0
	for i := range 10 {
		if g.Picks[i][1] == g.right(i) {
			tab++
		}
	}
	if g.Score != [2]int{10, tab} {
		t.Errorf("scores %v, want 10 and %d", g.Score, tab)
	}
	if over, w := g.Outcome(); !over || w != kit.Lead(10, tab) {
		t.Errorf("Outcome %v %d", over, w)
	}
}

// The tablet's picks come from the seed: a reload gives the same picks.
func TestTabletPicksFromTheSeed(t *testing.T) {
	g := newState(t, `{"mode":"tablet","vs":1,"lang":"en","level":2}`, 4)
	b, err := g.Save()
	must(t, err)
	h, err := load(b)
	must(t, err)
	for i := range 10 {
		if g.tabletPick(i) != h.(*state).tabletPick(i) {
			t.Fatalf("question %d: the tablet picks otherwise after a load", i+1)
		}
	}
}

// The tablet is right with chance 45, 65 or 85 % minus 10 points per bank level above 1, else it picks one of
// the three wrong places evenly: within 2 points over 10,000 questions each.
func TestTabletRate(t *testing.T) {
	byLevel := [4][]string{}
	for _, q := range bank.all {
		byLevel[q.Level] = append(byLevel[q.Level], q.ID)
	}
	for vs := 1; vs <= 3; vs++ {
		for ql := 1; ql <= 3; ql++ {
			right, wrongAt := 0, [3]int{}
			n := 0
			for s := range uint64(1000) {
				g := &state{Mode: "tablet", Vs: vs, Seed: s*7919 + uint64(vs*10+ql)}
				for i := range 10 {
					g.IDs = append(g.IDs, byLevel[ql][(int(s)*10+i)%len(byLevel[ql])])
				}
				for i := range 10 {
					p, r := g.tabletPick(i), g.right(i)
					n++
					if p == r {
						right++
						continue
					}
					// the wrong place counted in the order of the three wrong places
					w := p
					if p > r {
						w--
					}
					wrongAt[w]++
				}
			}
			want := float64(rightChance[vs-1] - 10*(ql-1))
			got := 100 * float64(right) / float64(n)
			if math.Abs(got-want) > 2 {
				t.Errorf("vs %d, bank level %d: right %.1f %%, want %.0f %%", vs, ql, got, want)
			}
			for w, c := range wrongAt {
				share := 100 * float64(c) / float64(n-right)
				if math.Abs(share-100.0/3) > 2 {
					t.Errorf("vs %d, bank level %d: wrong place %d takes %.1f %% of the wrong picks", vs, ql, w, share)
				}
			}
		}
	}
}

// tabletRight is the share in percent of right picks of the tablet at strength vs over 1000 rounds of ten of ids.
func tabletRight(vs int, ids []string) float64 {
	right, n := 0, 0
	for s := range uint64(1000) {
		g := &state{Mode: "tablet", Vs: vs, Seed: s*7919 + uint64(vs)}
		for i := range 10 {
			g.IDs = append(g.IDs, ids[(int(s)*10+i)%len(ids)])
		}
		for i := range 10 {
			if g.tabletPick(i) == g.right(i) {
				right++
			}
			n++
		}
	}
	return 100 * float64(right) / float64(n)
}

// With the children's questions the tablet is right as often as its strength says, 45, 65 or 85 of 100: on the
// rows only for children (bank level 0, counted as level 1) and on those of bank level 1 alike; over the whole
// children's pool not more (its rows of bank level 2 and 3 take ten points a level away).
func TestTabletChanceForChildren(t *testing.T) {
	var only, one, all []string
	for _, q := range bank.all {
		switch {
		case !q.Child:
			continue
		case q.Level == 0:
			only = append(only, q.ID)
		case q.Level == 1:
			one = append(one, q.ID)
		}
		all = append(all, q.ID)
	}
	if len(only) < 100 || len(one) < 100 {
		t.Fatalf("children's rows: %d only for children, %d of bank level 1", len(only), len(one))
	}
	for vs := 1; vs <= 3; vs++ {
		want := float64(rightChance[vs-1])
		for _, c := range []struct {
			what string
			ids  []string
		}{{"rows only for children", only}, {"children's rows of bank level 1", one}} {
			if got := tabletRight(vs, c.ids); math.Abs(got-want) > 2 {
				t.Errorf("vs %d, %s: right %.1f %%, want %.0f %%", vs, c.what, got, want)
			}
		}
		got := tabletRight(vs, all)
		if got > want+2 {
			t.Errorf("vs %d, all children's rows: right %.1f %%, more than %.0f %%", vs, got, want)
		}
		t.Logf("vs %d: right %.1f %% over all %d children's rows", vs, got, len(all))
	}
}

// Anna and Ben on one tablet: Anna gets questions 1, 3, 5 ..., Ben 2, 4, 6 ...; 20 in all; each answers only
// their own, and the key shows after each answer.
func TestAnnaAndBenOnOneTablet(t *testing.T) {
	g := newState(t, `{"mode":"two","lang":"de","level":1}`, 5)
	if len(g.IDs) != 20 || g.Seats() != 1 {
		t.Fatalf("%d questions, %d seats", len(g.IDs), g.Seats())
	}
	for i := range 20 {
		turn := i % 2
		refused(t, act(g, 1-turn, pick(0)), "This question is the other player's.")
		if g.View().(view).Seat != turn {
			t.Fatalf("question %d: the view is seat %d's", i+1, g.View().(view).Seat)
		}
		p := g.right(i)
		if turn == 1 && i%4 == 1 {
			p = wrong(g, i) // Ben misses every other question
		}
		must(t, g.Act(json.RawMessage(pick(p))))
		if g.Phase == "ask" {
			t.Fatalf("question %d: no key after the answer", i+1)
		}
		if g.Picks[i][1-turn] != notYet {
			t.Fatalf("question %d: the other seat has a pick", i+1)
		}
		if i < 19 {
			must(t, g.Act(json.RawMessage(`{"next":true}`)))
		}
	}
	if g.Phase != "end" || g.Score != [2]int{10, 5} {
		t.Fatalf("end: %s %v", g.Phase, g.Score)
	}
	if over, w := g.Outcome(); !over || w != 0 {
		t.Errorf("Anna has more: Outcome %v %d", over, w)
	}
	if r := g.View().(view).Result; r != "loss" && r != "win" {
		t.Errorf("result %q", r)
	}
}

// Cleo and Dan on two tablets: the same question and order on both; the key when both have picked; Next on both.
func TestCleoAndDanOnTwoTablets(t *testing.T) {
	g := newState(t, `{"mode":"linked","lang":"en","level":2}`, 6)
	if g.Seats() != 2 {
		t.Fatalf("seats %d", g.Seats())
	}
	for i := range 10 {
		c, d := g.ViewFor(0).(view), g.ViewFor(1).(view)
		if c.Question != d.Question {
			t.Fatalf("question %d: Cleo sees %v, Dan %v", i+1, c.Question, d.Question)
		}
		must(t, act(g, 0, pick(g.right(i))))
		c, d = g.ViewFor(0).(view), g.ViewFor(1).(view)
		if g.Phase != "ask" || c.Right != nil || d.Right != nil || c.Other != nil || d.Other != nil {
			t.Fatalf("question %d: the key shows before Dan picked", i+1)
		}
		if !d.OtherDone || c.OtherDone || c.Mine != g.right(i) || d.Mine != -1 {
			t.Fatalf("question %d: after Cleo's pick: Cleo %+v, Dan %+v", i+1, c, d)
		}
		must(t, act(g, 1, pick(wrong(g, i))))
		c, d = g.ViewFor(0).(view), g.ViewFor(1).(view)
		if c.Right == nil || *c.Right != g.right(i) || *c.Other != wrong(g, i) || *d.Other != g.right(i) {
			t.Fatalf("question %d: the key: Cleo %+v, Dan %+v", i+1, c, d)
		}
		if i == 9 {
			break
		}
		must(t, act(g, 1, `{"next":true}`))
		if g.Number != i+1 || !g.ViewFor(0).(view).TheyNext {
			t.Fatalf("question %d: one Next moved on, or Cleo does not see it", i+1)
		}
		refused(t, act(g, 1, `{"next":true}`), "Waiting for the other player.")
		must(t, act(g, 0, `{"next":true}`))
		if g.Number != i+2 || g.Phase != "ask" {
			t.Fatalf("question %d: both tapped Next, number %d", i+1, g.Number)
		}
	}
	if g.Score != [2]int{10, 0} || g.Phase != "end" {
		t.Fatalf("end: %v %s", g.Score, g.Phase)
	}
	if g.ViewFor(0).(view).Result != "win" || g.ViewFor(1).(view).Result != "loss" {
		t.Error("the results per seat")
	}
	// Again on two tablets: once both want it
	must(t, act(g, 1, `{"again":true}`))
	if g.Phase != "end" || !g.ViewFor(0).(view).TheyAgain {
		t.Fatal("one Again started a round")
	}
	must(t, act(g, 0, `{"again":true}`))
	if g.Phase != "ask" || g.Number != 1 || g.Score != [2]int{} || len(g.Past) != 1 {
		t.Fatal("both wanted Again; no new round")
	}
}

// "Go on without Dan": only on two tablets, only while Dan has not picked; Dan's answer counts as none.
func TestGoOnWithoutDan(t *testing.T) {
	g := newState(t, `{"mode":"linked","lang":"en","level":2}`, 7)
	must(t, act(g, 0, pick(g.right(0))))
	must(t, act(g, 0, `{"goon":true}`))
	if g.Phase != "key" || g.Picks[0][1] != none || g.Score != [2]int{1, 0} {
		t.Fatalf("after goon: %s %v %v", g.Phase, g.Picks[0], g.Score)
	}
	if v := g.ViewFor(0).(view); *v.Other != -1 || v.OtherDone {
		t.Errorf("Dan's none shows as %d, done %v", *v.Other, v.OtherDone)
	}
	refused(t, act(g, 1, pick(0)), "You have answered this one.")
	// Dan is away: Cleo's Next alone moves on
	must(t, act(g, 0, `{"next":true}`))
	if g.Number != 2 {
		t.Fatal("Cleo waits for Dan's Next after going on without Dan")
	}
	// goon before Cleo's own pick is allowed; the key waits for Cleo
	must(t, act(g, 0, `{"goon":true}`))
	if g.Phase != "ask" {
		t.Fatal("the key shows before Cleo picked")
	}
	must(t, act(g, 0, pick(wrong(g, 1))))
	if g.Phase != "key" {
		t.Fatal("no key")
	}
	must(t, act(g, 0, `{"next":true}`))
	must(t, act(g, 1, pick(0)))
	refused(t, act(g, 0, `{"goon":true}`), "The other player has answered.")
	h := newState(t, `{"mode":"two"}`, 7)
	refused(t, act(h, 0, `{"goon":true}`), "Going on without the other player is for two tablets.")
	h = newState(t, `{"mode":"tablet","vs":1}`, 7)
	refused(t, act(h, 0, `{"goon":true}`), "Going on without the other player is for two tablets.")
}

// Both picked, then Dan's tablet went away before Dan's Next: Cleo's Next waits, and Go on under the key counts as
// Dan's Next and brings question 2; the round saves and loads on. Once Dan is ready, Go on is refused.
func TestGoOnUnderTheKey(t *testing.T) {
	g := newState(t, `{"mode":"linked","lang":"en","level":2}`, 9)
	must(t, act(g, 0, pick(g.right(0))))
	must(t, act(g, 1, pick(wrong(g, 0))))
	if g.Phase != "key" {
		t.Fatal("no key after both picked")
	}
	must(t, act(g, 0, `{"next":true}`))
	if g.Number != 1 || g.Phase != "key" {
		t.Fatal("Cleo's Next alone moved on while Dan had picked")
	}
	must(t, act(g, 0, `{"goon":true}`))
	if g.Number != 2 || g.Phase != "ask" || g.Next != [2]bool{} || g.Score != [2]int{1, 0} {
		t.Fatalf("after Go on under the key: question %d, %s, next %v, score %v", g.Number, g.Phase, g.Next, g.Score)
	}
	b, _ := g.Save()
	if _, err := load(b); err != nil {
		t.Fatalf("the save after Go on under the key: %v", err)
	}
	// Go on before Cleo's own Next: it counts for both
	must(t, act(g, 0, pick(0)))
	must(t, act(g, 1, pick(1)))
	must(t, act(g, 1, `{"goon":true}`))
	if g.Number != 3 || g.Phase != "ask" {
		t.Fatalf("Go on before the own Next: question %d, %s", g.Number, g.Phase)
	}
	// Dan is ready: nothing to go on without
	must(t, act(g, 0, pick(0)))
	must(t, act(g, 1, pick(1)))
	must(t, act(g, 1, `{"next":true}`))
	refused(t, act(g, 0, `{"goon":true}`), "The other player is ready.")
	must(t, act(g, 0, `{"next":true}`))
	if g.Number != 4 {
		t.Fatal("both Nexts did not move on")
	}
}

func TestRefusals(t *testing.T) {
	g := newState(t, `{"mode":"linked"}`, 8)
	refused(t, act(g, 0, `{"next":true}`), "The answer shows first.")
	refused(t, act(g, 0, pick(4)), "Pick one of the four answers.")
	refused(t, act(g, 0, pick(-1)), "Pick one of the four answers.")
	must(t, act(g, 0, pick(1)))
	refused(t, act(g, 0, pick(2)), "You have answered this one.")
	refused(t, act(g, 0, `{"next":true}`), "The answer shows first.")
	refused(t, act(g, 0, `{"again":true}`), "The round is still on.")
	for _, a := range []string{`{}`, `{"pick":1,"next":true}`, `{"jump":1}`, `{"pick":"1"}`, `nonsense`} {
		refused(t, act(g, 1, a), "unknown action")
	}
	refused(t, act(g, 2, pick(0)), "no such seat")
	refused(t, act(g, -1, pick(0)), "no such seat")
	// after the end nothing but Again
	a := newState(t, `{"mode":"alone"}`, 8)
	for i := range 10 {
		must(t, act(a, 0, pick(0)))
		if i < 9 {
			must(t, act(a, 0, `{"next":true}`))
		}
	}
	for _, x := range []string{pick(0), `{"next":true}`, `{"goon":true}`} {
		refused(t, act(a, 0, x), "The round is over.")
	}
	refused(t, act(a, 1, pick(0)), "no such seat")
}

// The shown order comes from the seed and the question number: the same on both tablets and after a load, and
// the right answer stands on each place about as often.
func TestChoiceOrder(t *testing.T) {
	var at [4]int
	differ := 0
	for s := range uint64(2000) {
		g := &state{Seed: s}
		h := &state{Seed: s}
		for i := range 10 {
			if g.order(i) != h.order(i) {
				t.Fatal("the same seed and number give two orders")
			}
			at[g.right(i)]++
		}
		if g.order(0) != g.order(1) {
			differ++
		}
	}
	for p, n := range at {
		if math.Abs(float64(n)/200-25) > 2 {
			t.Errorf("the right answer stands on place %d in %.1f %%", p, float64(n)/200)
		}
	}
	if differ < 1800 {
		t.Errorf("questions 1 and 2 share an order in %d of 2000 rounds", 2000-differ)
	}
}

func TestOutcomeDrawAndWin(t *testing.T) {
	g := newState(t, `{"mode":"linked"}`, 9)
	for i := range 10 {
		must(t, act(g, 0, pick(g.right(i))))
		p := g.right(i)
		if i == 4 {
			p = wrong(g, i)
		}
		must(t, act(g, 1, pick(p)))
		if over, _ := g.Outcome(); over != (i == 9) {
			t.Fatalf("question %d: over %v", i+1, over)
		}
		if i < 9 {
			must(t, act(g, 0, `{"next":true}`))
			must(t, act(g, 1, `{"next":true}`))
		}
	}
	if over, w := g.Outcome(); !over || w != 0 {
		t.Errorf("10 to 9: Outcome %v %d", over, w)
	}
	g.Score = [2]int{7, 7}
	if _, w := g.Outcome(); w != -1 {
		t.Errorf("7 to 7: winner %d", w)
	}
	if g.ViewFor(1).(view).Result != "draw" {
		t.Error("7 to 7 is no draw in the view")
	}
}

// The draw over 2,000 seeded rounds per level: no question twice, no kind twice in a row, only questions of the
// level, and each category within 5 points of an even share.
func TestDraw(t *testing.T) {
	for _, n := range []int{10, 20} {
		for level := 1; level <= 3; level++ {
			count, first := map[string]int{}, map[string]int{} // first: the category of question 1
			byKind := map[int]int{}
			all, most := 0, 0
			for s := range uint64(2000) {
				qs, tries, err := draw(bank, level, n, s, nil)
				if err != nil {
					t.Fatalf("level %d seed %d: %v", level, s, err)
				}
				most = max(most, tries)
				if len(qs) != n {
					t.Fatalf("level %d seed %d: %d questions", level, s, len(qs))
				}
				seen := map[int]bool{}
				for i, q := range qs {
					x := bank.all[q]
					k := Kinds[x.Kind]
					if seen[q] {
						t.Fatalf("level %d seed %d: %s twice", level, s, x.ID)
					}
					seen[q] = true
					if i > 0 && bank.all[qs[i-1]].Kind == x.Kind {
						t.Fatalf("level %d seed %d: %s twice in a row", level, s, k.ID)
					}
					if !fits(level, x) {
						t.Fatalf("level %d: %s of bank level %d", level, x.ID, x.Level)
					}
					count[k.Category]++
					byKind[x.Kind]++
					all++
				}
				first[Kinds[bank.all[qs[0]].Kind].Category]++
			}
			for c := range count { // without the shuffle of the places, question 1 is always of one category
				if first[c] < 2000/len(count)/2 {
					t.Errorf("%d questions, level %d: question 1 is %d times of %s in 2000 seeds; %v", n, level,
						first[c], c, first)
				}
			}
			// the shares: for children the elements have one place in five; the rest share evenly, a category of
			// fewer than smallCategory questions on the level with half a share
			pool, size := bank.pool(level), map[string]int{}
			for k, qs := range pool {
				size[Kinds[k].Category] += len(qs)
			}
			left, weight, weights := 100.0, map[string]float64{}, 0.0
			for c := range count {
				if level == 1 && c == CatElements {
					left -= 100.0 / childElements
					continue
				}
				weight[c] = 1
				if size[c] < smallCategory {
					weight[c] = 0.5
				}
				weights += weight[c]
			}
			for c, k := range count {
				even := left * weight[c] / weights
				if level == 1 && c == CatElements {
					even = 100.0 / childElements
				}
				share := 100 * float64(k) / float64(all)
				if math.Abs(share-even) > 5 {
					t.Errorf("%d questions, level %d: %s has %.1f %%, even is %.1f %%", n, level, c, share, even)
				}
			}
			// inside a category a kind of fewer than smallKind questions on the level has half a share of the
			// category's places (the rule "not the kind before" evens them a little)
			kw, kws := map[int]float64{}, map[string]float64{}
			for k, qs := range pool {
				if len(qs) == 0 {
					continue
				}
				kw[k] = 1
				if len(qs) < smallKind {
					kw[k] = 0.5
				}
				kws[Kinds[k].Category] += kw[k]
			}
			for k := range kw {
				c := Kinds[k].Category
				even := 100 * kw[k] / kws[c]
				share := 100 * float64(byKind[k]) / float64(count[c])
				if math.Abs(share-even) > 6 {
					t.Errorf("%d questions, level %d: %s has %.1f %% of %s, even is %.1f %% (%d questions)", n,
						level, Kinds[k].ID, share, c, even, len(pool[k]))
				}
			}
			want := len(Categories)
			if level == 1 {
				want-- // no old books or paintings for a child
			}
			if len(count) != want {
				t.Errorf("level %d: categories %v", level, count)
			}
			if most > drawTries/4 {
				t.Errorf("%d questions, level %d: a draw took %d tries of %d", n, level, most, drawTries)
			}
			t.Logf("%d questions, level %d: at most %d tries; %v", n, level, most, count)
		}
	}
}

// A round asks a fact once: an element by its name, number or symbol; a capital either way round; a border in
// either order; a fraction value. Over many seeds, every level, ten and twenty questions; the same seed draws
// the same round (both tablets draw it alone).
func TestDrawAsksAFactOnce(t *testing.T) {
	shared := map[string]map[string]bool{} // fact -> its kinds, where a fact has more than one question
	byFact := map[string][]string{}
	for _, q := range bank.all {
		byFact[q.Fact] = append(byFact[q.Fact], q.ID)
	}
	for f, ids := range byFact {
		if len(ids) > 1 {
			kind, _, _ := strings.Cut(f, ":")
			if shared[kind] == nil {
				shared[kind] = map[string]bool{}
			}
			shared[kind][f] = true
		}
	}
	for _, k := range []string{"element", "capital", "border", "fraction"} {
		if len(shared[k]) == 0 {
			t.Errorf("no %s fact with more than one question: the keys do not join them", k)
		}
	}
	if f := bank.all[bank.byID["neighbour:Q142:Q183"]].Fact; f != bank.all[bank.byID["neighbour:Q183:Q142"]].Fact {
		t.Errorf("a border in either order: %s", f)
	}
	for _, n := range []int{10, 20} {
		for level := 1; level <= 3; level++ {
			for s := range uint64(3000) {
				qs, _, err := draw(bank, level, n, s, nil)
				must(t, err)
				again, _, _ := draw(bank, level, n, s, nil)
				if !slices.Equal(qs, again) {
					t.Fatalf("level %d seed %d: the same seed drew another round", level, s)
				}
				seen := map[string]string{}
				for _, q := range qs {
					x := bank.all[q]
					if id, ok := seen[x.Fact]; ok {
						t.Fatalf("%d questions, level %d, seed %d: %s and %s ask one fact", n, level, s, id, x.ID)
					}
					seen[x.Fact] = x.ID
				}
			}
		}
	}
}

// Level 1 (For children) is the rows with the child mark; level 2 bank levels 1 and 2; level 3 bank levels 2 and
// 3. A row only for children is in no other level.
func TestLevelsDrawTheirRows(t *testing.T) {
	for level, want := range map[int]func(question) bool{
		1: func(q question) bool { return q.Child },
		2: func(q question) bool { return q.Level == 1 || q.Level == 2 },
		3: func(q question) bool { return q.Level == 2 || q.Level == 3 },
	} {
		p := bank.pool(level)
		for _, q := range bank.all {
			in := false
			for _, i := range p[q.Kind] {
				in = in || bank.all[i].ID == q.ID
			}
			if in != want(q) {
				t.Fatalf("level %d: %s (bank level %d, child %v) in the pool: %v", level, q.ID, q.Level, q.Child, in)
			}
			if q.Level == 0 && (!q.Child || !strings.HasSuffix(q.ID, ":child")) {
				t.Fatalf("%s: a row only for children must say so", q.ID)
			}
		}
	}
	if len(bank.pool(1)[kindIndex(t, "author")]) != 0 || len(bank.pool(1)[kindIndex(t, "prime")]) != 0 {
		t.Error("old books or primes for a child")
	}
	if len(bank.pool(1)[kindIndex(t, "continent")]) < 150 {
		t.Error("the continents are not all a child's")
	}
}

func kindIndex(t *testing.T, id string) int {
	for i, k := range Kinds {
		if k.ID == id {
			return i
		}
	}
	t.Fatalf("no kind %s", id)
	return -1
}

// The children's questions: no atomic numbers; element names and symbols only of the everyday elements, their
// wrong answers everyday elements too; every kind of a child's round has questions; the pool sizes by kind.
func TestChildrensQuestions(t *testing.T) {
	p := bank.pool(1)
	sizes := map[string]int{}
	for k, qs := range p {
		sizes[Kinds[k].ID] = len(qs)
		if (len(qs) > 0) != (Kinds[k].Child != "") {
			t.Errorf("%s: %d questions for children, its Child says %q", Kinds[k].ID, len(qs), Kinds[k].Child)
		}
	}
	t.Logf("questions for children by kind: %v", sizes)
	if sizes["elnumber"] != 0 || sizes["author"] != 0 || sizes["prime"] != 0 {
		t.Errorf("atomic numbers, old books or primes for children: %v", sizes)
	}
	for _, kind := range []string{"elname", "elsymbol"} {
		qs := p[kindIndex(t, kind)]
		everyday := map[string]bool{}
		for _, i := range qs {
			everyday[bank.all[i].Text[0][1]] = true
		}
		if len(qs) != 20 || len(everyday) != 20 {
			t.Errorf("%s: %d rows for children of %d elements, want the 20 everyday ones", kind, len(qs), len(everyday))
		}
		for _, i := range qs {
			q := bank.all[i]
			for _, w := range q.Text[0][2:] {
				if !everyday[w] {
					t.Errorf("%s: the wrong answer %s is no everyday element", q.ID, w)
				}
			}
		}
	}
	if sizes["continent"] < 150 {
		t.Error("the continents are not a child's")
	}
}

// A child's round: two elements in ten, four in twenty, the places, the numbers and the animals evenly, the sky
// (the sixteen planet rows, a small category) at least once and never more than one of those; no old books;
// thirty rounds of Again in a row never run dry and never ask a question of the five rounds before.
func TestChildrensRounds(t *testing.T) {
	for _, opts := range []string{`{"mode":"alone","level":1}`, `{"mode":"two","level":1}`, `{"mode":"linked","level":1}`} {
		for seed := range uint64(4) {
			g := newState(t, opts, 100+seed)
			for r := range 30 { // what the rounds before asked: TestAgainAsksNoFactOfFiveRounds
				cats := map[string]int{}
				for i, id := range g.IDs {
					q := g.question(i)
					if !q.Child {
						t.Fatalf("%s: %s is not a child's", opts, id)
					}
					cats[Kinds[q.Kind].Category]++
				}
				n := len(g.IDs)
				full := []int{cats[CatPlaces], cats[CatNumbers], cats[CatAnimals]}
				if cats[CatElements] != n/5 || cats[CatWorks] != 0 || slices.Max(full)-slices.Min(full) > 1 ||
					cats[CatSky] < 1 || cats[CatSky] > slices.Min(full) {
					t.Fatalf("%s seed %d round %d: %v in %d questions", opts, seed, r+1, cats, n)
				}
				g.Phase = "end"
				must(t, act(g, 0, `{"again":true}`))
				if g.Mode == "linked" {
					must(t, act(g, 1, `{"again":true}`))
				}
				if g.Phase != "ask" || len(g.IDs) != n {
					t.Fatalf("%s seed %d: round %d did not start", opts, seed, r+2)
				}
			}
		}
	}
}

// Inside a category a kind with fewer than smallKind questions on the level is drawn half as often as the others:
// of two big kinds and a small one, the small one gets a fifth, each big one two fifths (without the rule a third
// each). Without a small kind the draw is the plain one, as before the rule.
func TestSmallKindHalfShare(t *testing.T) {
	pool := [][]int{make([]int, smallKind), make([]int, 40), make([]int, smallKind-1)}
	count := map[int]int{}
	for s := range uint64(30000) {
		count[pickKind([]int{0, 1, 2}, pool, kit.Rand(s, 1))]++
	}
	for k, want := range map[int]float64{0: 40, 1: 40, 2: 20} {
		share := 100 * float64(count[k]) / 30000
		if math.Abs(share-want) > 1.5 {
			t.Errorf("kind %d (%d questions) has %.1f %% of the picks, want %.0f %%", k, len(pool[k]), share, want)
		}
	}
	for s := range uint64(200) {
		r, plain := kit.Rand(s, 1), kit.Rand(s, 1)
		if got, want := pickKind([]int{0, 1}, pool, r), []int{0, 1}[plain.IntN(2)]; got != want {
			t.Fatalf("seed %d: two big kinds drew %d, the plain draw %d", s, got, want)
		}
	}
}

// smallBank is a bank of three questions per kind, all on bank level 1.
func smallBank(t *testing.T) *questions {
	var b strings.Builder
	for _, k := range Kinds {
		for i := range 3 {
			id := k.ID + ":" + strconv.Itoa(i)
			fmt.Fprintf(&b, "%s\t%s\t1\ts%d\tr\tw1\tw2\tw3\ts%d\tr\tw1\tw2\tw3\n", id, k.ID, i, i)
		}
	}
	q, err := readBank(b.String())
	must(t, err)
	for i := range q.all {
		q.all[i].Fact = q.all[i].ID // each its own fact: these tests are of the kinds and the recent rounds
	}
	return q
}

// The questions of the last rounds are left out while their kind has others left; when a kind has none left,
// they come back. This bound never bites on the real bank (TestAgainLeavesOutFiveRounds), so it is tested here.
func TestDrawLeavesOutRecentWhileEnoughRemain(t *testing.T) {
	b := smallBank(t)
	recent := map[string]bool{}
	for _, k := range Kinds {
		recent[k.ID+":0"] = true // one of three: two remain
	}
	for _, k := range []string{"capital", "elname", "sum"} {
		recent[k+":1"], recent[k+":2"] = true, true // all three
	}
	back := 0
	for s := range uint64(300) {
		qs, _, err := draw(b, 2, 10, s, recent)
		must(t, err)
		before := map[string]bool{}
		for _, q := range qs {
			id := b.all[q].ID
			k, _, _ := strings.Cut(id, ":")
			full := k == "capital" || k == "elname" || k == "sum"
			if recent[id] && !full && !(before[k+":1"] && before[k+":2"]) {
				t.Fatalf("seed %d: %s comes back while its kind has others left", s, id)
			}
			if full {
				back++
			}
			before[id] = true
		}
	}
	if back == 0 {
		t.Error("a kind whose questions are all recent is never drawn")
	}
}

// factsAgo is the facts the rounds of past asked, from the bank.
func factsAgo(past [][]string) map[string]bool {
	ago := map[string]bool{}
	for _, x := range past {
		for _, id := range x {
			ago[bank.all[bank.byID[id]].Fact] = true
		}
	}
	return ago
}

// Again leaves out the facts of the last five rounds: over many seeds, every level and every way to play, 30
// rounds of Again ask no fact of the five rounds before, except at a place where the fall-back brought one back
// (its kind had no other question left). The seed and the past rounds of the save draw the round again, the
// same (so both tablets draw it). How often the fall-back was used goes to the log.
func TestAgainAsksNoFactOfFiveRounds(t *testing.T) {
	type cell struct {
		rounds, backRounds, backPlaces, repeats int
		what                                    map[string]int
	}
	stats := map[string]*cell{}
	for level := 1; level <= levels; level++ {
		for _, mode := range []string{`"alone"`, `"tablet","vs":2`, `"two"`, `"linked"`} {
			opts := fmt.Sprintf(`{"mode":%s,"level":%d}`, mode, level)
			for seed := range uint64(12) {
				g := newState(t, opts, 300+seed)
				var rounds [][]string
				for r := range 30 {
					ago := factsAgo(rounds[max(0, r-keepPast):])
					qs, back, _, err := drawBack(bank, g.Level, g.total(), g.Seed, recentFacts(bank, g.Past))
					must(t, err)
					key := fmt.Sprintf("level %d, %d questions", level, len(g.IDs))
					c := stats[key]
					if c == nil {
						c = &cell{what: map[string]int{}}
						stats[key] = c
					}
					c.rounds++
					if len(back) > 0 {
						c.backRounds++
						c.backPlaces += len(back)
					}
					if len(qs) != len(g.IDs) {
						t.Fatalf("%s seed %d round %d: the seed and the past draw %d questions, not %d", opts, seed,
							r+1, len(qs), len(g.IDs))
					}
					for i, q := range qs {
						x := bank.all[q]
						if x.ID != g.IDs[i] {
							t.Fatalf("%s seed %d round %d: the seed and the past draw %s, the round has %s", opts,
								seed, r+1, x.ID, g.IDs[i])
						}
						if ago[x.Fact] {
							if !slices.Contains(back, i) {
								t.Fatalf("%s seed %d round %d: %s asks %s of the five rounds before, without the "+
									"fall-back", opts, seed, r+1, x.ID, x.Fact)
							}
							c.repeats++
							c.what[Kinds[x.Kind].ID]++
						}
					}
					rounds = append(rounds, g.IDs)
					g.Phase = "end"
					must(t, act(g, 0, `{"again":true}`))
					if g.Mode == "linked" {
						must(t, act(g, 1, `{"again":true}`))
					}
				}
			}
		}
	}
	for _, key := range slices.Sorted(maps.Keys(stats)) {
		c := stats[key]
		t.Logf("%s: %d rounds, the fall-back in %d of them at %d places, %d facts of the five rounds before "+
			"asked again (by kind %v)", key, c.rounds, c.backRounds, c.backPlaces, c.repeats, c.what)
	}
}

// Again leaves out the facts of the last five rounds, kept in the save as question ids, except at a place where
// the fall-back brought one back. After a load the next seed comes from the clock, so each run draws other rounds.
func TestAgainLeavesOutFiveRounds(t *testing.T) {
	g := newState(t, `{"mode":"alone","level":1}`, 10)
	var rounds [][]string
	for r := range 8 {
		rounds = append(rounds, g.IDs)
		if r >= 1 {
			ago := factsAgo(rounds[max(0, r-5):r])
			qs, back, _, err := drawBack(bank, g.Level, g.total(), g.Seed, recentFacts(bank, g.Past))
			must(t, err)
			for i, id := range g.IDs {
				if i >= len(qs) || bank.all[qs[i]].ID != id {
					t.Fatalf("round %d: the seed and the past do not draw the round again", r+1)
				}
				if ago[g.question(i).Fact] && !slices.Contains(back, i) {
					t.Fatalf("round %d asks %s, a fact of the last five rounds, without the fall-back", r+1, id)
				}
			}
		}
		for i := range 10 {
			must(t, act(g, 0, pick(0)))
			if i < 9 {
				must(t, act(g, 0, `{"next":true}`))
			}
		}
		b, err := g.Save()
		must(t, err)
		h, err := load(b)
		must(t, err)
		g = h.(*state)
		must(t, act(g, 0, `{"again":true}`))
		if len(g.Past) != min(r+1, 5) {
			t.Fatalf("after round %d the save keeps %d rounds", r+1, len(g.Past))
		}
	}
}

// games/quiz imports no network package: the questions are in the app.
func TestNoNetworkImport(t *testing.T) {
	n := 0
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		n++
		for _, im := range f.Imports {
			path, _ := strconv.Unquote(im.Path.Value)
			if path == "net" || strings.HasPrefix(path, "net/") || path == "crypto/tls" || path == "os/exec" ||
				path == "syscall" || path == "plugin" {
				t.Errorf("%s imports %s", p, path)
			}
		}
		return nil
	})
	must(t, err)
	if n < 10 {
		t.Errorf("only %d Go files read", n)
	}
}

// A category with fewer than smallCategory questions on a level has half a share of the round's places: over many
// seeds a small one of three gets a fifth of the places, the two others two fifths each (without the half share:
// a third each).
func TestSmallCategoryHalfShare(t *testing.T) {
	rest := []string{CatPlaces, CatWorks, CatSky}
	for _, n := range []int{10, 20} {
		count := map[string]int{}
		for s := range uint64(2000) {
			slots := categorySlots(map[string]int{}, rest, map[string]bool{CatSky: true}, n, kit.Rand(s, 1))
			if len(slots) != n {
				t.Fatalf("%d places for %d questions", len(slots), n)
			}
			for _, c := range slots {
				count[c]++
			}
		}
		for c, want := range map[string]float64{CatPlaces: 40, CatWorks: 40, CatSky: 20} {
			share := 100 * float64(count[c]) / float64(2000*n)
			if math.Abs(share-want) > 3 {
				t.Errorf("%d questions: %s has %.1f %% of the places, want %.0f %%", n, c, share, want)
			}
		}
	}
}
