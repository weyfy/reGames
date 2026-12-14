package durak

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

func init() { cards.Pause = 0 }

func mk(t *testing.T, opts string, seed uint64) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 1))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func parse(s string) []cards.Card {
	out := []cards.Card{}
	for _, f := range strings.Fields(s) {
		c, err := cards.Parse(f)
		if err != nil {
			panic(f)
		}
		out = append(out, c)
	}
	return out
}

func one(s string) cards.Card { return parse(s)[0] }

func viewOf(t *testing.T, g *state, seat int) view {
	t.Helper()
	b, err := json.Marshal(g.ViewFor(seat))
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckView(b); err != nil {
		t.Fatalf("CheckView: %v\n%s", err, b)
	}
	var v view
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// table: a game set up by hand. hands per place; stock from the bottom (the trump card first) to the top; trump
// the trump card when the stock is empty. The cards nobody holds are gone.
type table struct {
	hands []string
	stock string
	trump string
	att   int
	first bool
	mode  string
	loser int
}

func build(t *testing.T, s table) *state {
	t.Helper()
	mode := s.mode
	if mode == "" {
		mode = cards.Tablet
	}
	g := &state{Match: cards.Match{Mode: mode, Level: 2}, N: len(s.hands), Fool: -1, Loser: s.loser - 1,
		rnd: rand.New(rand.NewPCG(1, 2))}
	if s.loser == 0 {
		g.Loser = -1
	}
	var used [cards.Size]bool
	for p := range maxPlaces {
		g.Hands[p], g.Known[p] = []cards.Card{}, []cards.Card{}
	}
	for p, h := range s.hands {
		g.Hands[p] = parse(h)
		for _, c := range g.Hands[p] {
			used[c] = true
		}
	}
	g.Stock = parse(s.stock)
	for _, c := range g.Stock {
		used[c] = true
	}
	if len(g.Stock) > 0 {
		g.TrumpCard = g.Stock[0]
	} else {
		g.TrumpCard = one(s.trump)
	}
	g.Gone, g.Table = []cards.Card{}, []pair{}
	for _, c := range cards.Deck36() {
		if !used[c] {
			g.Gone = append(g.Gone, c)
		}
	}
	g.FirstBout = s.first
	g.startBout(s.att)
	if err := g.valid(); err != nil {
		t.Fatalf("the set-up is not a valid game: %v", err)
	}
	return g
}

// run plays a script of actions "p lead 6S 6H", "p beat 7S on 0", "p take", "p add 6D", "p done" and returns
// the error of the last one; an earlier error fails the test.
func run(t *testing.T, g *state, script ...string) error {
	t.Helper()
	var err error
	for i, line := range script {
		f := strings.Fields(line)
		p, _ := strconv.Atoi(f[0])
		var a action
		switch f[1] {
		case "lead":
			a.Lead = parse(strings.Join(f[2:], " "))
		case "beat":
			c := one(f[2])
			i, _ := strconv.Atoi(f[4])
			a.Beat, a.On = &c, &i
		case "take":
			a.Take = true
		case "add":
			c := one(f[2])
			a.Add = &c
		case "done":
			a.Done = true
		default:
			t.Fatalf("bad script line %q", line)
		}
		before, _ := g.Save()
		err = g.do(p, a)
		if err != nil {
			if after, _ := g.Save(); string(after) != string(before) {
				t.Fatalf("%q was refused but changed the game", line)
			}
			if i < len(script)-1 {
				t.Fatalf("%q: %v", line, err)
			}
		}
		if g.valid() != nil {
			t.Fatalf("after %q the game is not valid: %v", line, g.valid())
		}
	}
	return err
}

// TestBeats: the order of beating, card against card.
func TestBeats(t *testing.T) {
	for _, c := range []struct {
		d, a string
		t    int
		want bool
	}{
		{"7S", "6S", cards.Hearts, true},
		{"6S", "7S", cards.Hearts, false},
		{"AS", "KS", cards.Hearts, true},
		{"KS", "AS", cards.Hearts, false},
		{"6H", "AS", cards.Hearts, true},  // any trump on a plain card
		{"7H", "6H", cards.Hearts, true},  // a higher trump
		{"6H", "7H", cards.Hearts, false}, // a lower trump
		{"AS", "6H", cards.Hearts, false}, // a plain card never beats a trump
		{"AD", "6S", cards.Hearts, false}, // another plain suit
		{"TS", "9S", cards.Spades, true},
	} {
		if got := beats(one(c.d), one(c.a), c.t); got != c.want {
			t.Errorf("%s on %s, trump %d: %v, want %v", c.d, c.a, c.t, got, c.want)
		}
	}
}

// TestRules is the rule table: each case sets up a table, plays a script and checks the result.
func TestRules(t *testing.T) {
	two := table{hands: []string{"6S 6D 9C TS JH QH", "7S 8S 6C KD AD 7H"}, stock: "8H 9D TD", att: 0}
	three := table{hands: []string{"6S 8C 9C", "7S 8S 6C", "6D 9D QC"}, stock: "", trump: "AH", att: 0}
	pile := table{hands: []string{"6S 6D 6C 9C TS JH", "7S 8S KD AD 7H QH"}, stock: "8H 9D TD", att: 0}
	six := table{hands: []string{"6D 6C 6H 7S 9D 9C 9H", "7D 7C 7H 9S TD TC TH"}, stock: "AS 6S", att: 0}
	fiveFirst := six
	fiveFirst.first = true
	sixScript := []string{"0 lead 6D 6C 6H", "1 beat 7D on 0", "1 beat 7C on 1", "1 beat 7H on 2", "0 add 7S", "1 beat 9S on 3",
		"0 add 9D", "1 beat TD on 4"}
	for _, c := range []struct {
		name   string
		s      table
		script []string
		want   string // "" no error at the end; else a part of the error
		check  func(g *state) string
	}{
		{"lead one card", two, []string{"0 lead 6S"}, "", func(g *state) string {
			return want(g.Step == stepDefend && g.Turn == 1 && len(g.Table) == 1, "defend by 1")
		}},
		{"lead a pair", two, []string{"0 lead 6S 6D"}, "", func(g *state) string { return want(len(g.Table) == 2, "two cards") }},
		{"lead two ranks", two, []string{"0 lead 6S 9C"}, "several of one rank", nil},
		{"lead a card not in hand", two, []string{"0 lead 7S"}, "not in your hand", nil},
		{"lead nothing", two, []string{"0 lead"}, "one card", nil},
		{"lead out of turn", two, []string{"1 lead 7S"}, "wait for your turn", nil},
		{"the defender cannot lead", two, []string{"0 lead 6S", "1 lead 7S"}, "beat a card or take", nil},
		{"beat with a higher card of the suit", two, []string{"0 lead 6S", "1 beat 7S on 0"}, "", func(g *state) string {
			return want(g.Step == stepThrow && g.Turn == 0, "throw step for 0")
		}},
		{"beat with a lower card", table{hands: []string{"9S", "7S 8S"}, trump: "6H", att: 0}, []string{"0 lead 9S", "1 beat 7S on 0"}, "higher spade", nil},
		{"beat with a trump", two, []string{"0 lead 6S", "1 beat 7H on 0"}, "", nil},
		{"beat with another plain suit", two, []string{"0 lead 6S", "1 beat KD on 0"}, "higher spade", nil},
		{"a trump beaten by a lower trump", table{hands: []string{"9H", "7H 8S"}, trump: "6H", att: 0}, []string{"0 lead 9H", "1 beat 7H on 0"}, "higher trump", nil},
		{"a trump beaten by a plain card", table{hands: []string{"6H", "AS 8S"}, trump: "TH", att: 0}, []string{"0 lead 6H", "1 beat AS on 0"}, "higher trump", nil},
		{"a trump beaten by a higher trump", table{hands: []string{"6H", "AH 8S"}, trump: "TH", att: 0}, []string{"0 lead 6H", "1 beat AH on 0"}, "", nil},
		{"beat a card that is not in hand", two, []string{"0 lead 6S", "1 beat 9S on 0"}, "not in your hand", nil},
		{"beat a place off the table", two, []string{"0 lead 6S", "1 beat 7S on 3"}, "beaten already", nil},
		{"beat a beaten card", two, []string{"0 lead 6S 6D", "1 beat 7S on 0", "1 beat 8S on 0"}, "beaten already", nil},
		{"beat by the attacker", two, []string{"0 lead 6S", "0 beat 9C on 0"}, "wait for your turn", nil},
		{"take by the attacker", two, []string{"0 lead 6S", "0 take"}, "wait for your turn", nil},
		{"take before the lead", two, []string{"1 take"}, "wait for your turn", nil},
		{"done in the defence", two, []string{"0 lead 6S", "1 done"}, "beat a card or take", nil},
		{"add in the defence", two, []string{"0 lead 6S", "1 add 6C"}, "beat a card or take", nil},
		{"add a rank on the table", two, []string{"0 lead 6S", "1 beat 7S on 0", "0 add 6D"}, "", func(g *state) string {
			return want(g.Step == stepDefend && len(g.Table) == 2, "two attack cards, defend")
		}},
		{"add the rank of a beating card", table{hands: []string{"6S 7D", "7S 8S 9S"}, trump: "AH", att: 0},
			[]string{"0 lead 6S", "1 beat 7S on 0", "0 add 7D"}, "", nil},
		{"add a rank not on the table", two, []string{"0 lead 6S", "1 beat 7S on 0", "0 add 9C"}, "rank that lies on the table", nil},
		{"the defender cannot add", two, []string{"0 lead 6S", "1 beat 7S on 0", "1 add 6C"}, "wait for your turn", nil},
		{"all beaten and done: the cards are gone", two, []string{"0 lead 6S", "1 beat 7S on 0", "0 done"}, "", func(g *state) string {
			return want(g.Attacker == 1 && g.Defender == 0 && cards.Has(g.Gone, one("6S")) && cards.Has(g.Gone, one("7S")), "the defender attacks, cards gone")
		}},
		{"nothing to add ends the bout at once", table{hands: []string{"6S 9C", "7S 8D"}, trump: "AH", att: 0},
			[]string{"0 lead 6S", "1 beat 7S on 0"}, "", func(g *state) string {
				return want(g.Attacker == 1 && g.Step == stepLead && len(g.Gone) > 0, "beaten at once")
			}},
		{"take: the attacker adds first", two, []string{"0 lead 6S", "1 take"}, "", func(g *state) string {
			return want(g.Step == stepPile && g.Turn == 0, "pile step for 0")
		}},
		{"take: add several in a row", pile, []string{"0 lead 6S", "1 take", "0 add 6D"}, "", func(g *state) string {
			return want(g.Step == stepPile && len(g.Table) == 2, "still the pile step")
		}},
		{"take: the defender picks up all", pile, []string{"0 lead 6S", "1 take", "0 add 6D", "0 done"}, "", func(g *state) string {
			return want(cards.Has(g.Hands[1], one("6S")) && cards.Has(g.Hands[1], one("6D")) && g.Attacker == 0, "1 holds the table, 0 attacks again")
		}},
		{"take: the cards taken are known", two, []string{"0 lead 6S", "1 take", "0 done"}, "", func(g *state) string {
			return want(cards.Has(g.Known[1], one("6S")), "6S known in 1")
		}},
		{"take: nothing to add ends the bout at once", table{hands: []string{"6S 9C", "7D 8D"}, trump: "AH", att: 0},
			[]string{"0 lead 6S", "1 take"}, "", func(g *state) string {
				return want(g.Step == stepLead && len(g.Hands[1]) == 3, "taken at once")
			}},
		{"a pile add of a rank not on the table", two, []string{"0 lead 6S", "1 take", "0 add 9C"}, "rank that lies on the table", nil},
		{"the limit: never more than the defender held", table{hands: []string{"6S 6D 6C", "7S 8S"}, trump: "AH", att: 0},
			[]string{"0 lead 6S 6D 6C"}, "at most 2 attack cards", nil},
		{"the limit holds for throw-ins", table{hands: []string{"6S 6D 7D", "7S 8D 9H"}, trump: "AH", att: 0},
			[]string{"0 lead 6S", "1 beat 7S on 0", "0 add 6D", "1 beat 8D on 1", "0 add 7D"}, "", func(g *state) string {
				return want(len(g.Table) == 3 && g.Step == stepDefend, "three cards, as many as the defender held")
			}},
		{"the first bout holds five", fiveFirst, sixScript, "", func(g *state) string {
			return want(g.Attacker == 1 && cards.Has(g.Hands[0], one("9C")) && len(g.Gone) == 30, "five beaten, 9C kept")
		}},
		{"a bout holds six", six, append(sixScript, "0 add 9C", "1 beat TC on 5"), "", func(g *state) string {
			return want(g.Attacker == 1 && cards.Has(g.Hands[0], one("9H")) && len(g.Gone) == 32, "six beaten, no seventh: 9H kept")
		}},
		{"a lead over the first bout's five", table{hands: []string{"6D 6C 6H 6S", "7D 7C 7H 9S TD"}, stock: "AS 8S", att: 0, first: true},
			[]string{"0 lead 6D 6C 6H 6S"}, "", nil},
		{"a lead over the limit of four", table{hands: []string{"6D 6C 6H 6S", "7D 7C 7H"}, trump: "AS", att: 0},
			[]string{"0 lead 6D 6C 6H 6S"}, "at most 3 attack cards", nil},
		{"a pile add over the limit", table{hands: []string{"6S 6D", "7S"}, stock: "AH 7H 8H", att: 0},
			[]string{"0 lead 6S", "1 take"}, "", func(g *state) string {
				return want(len(g.Hands[1]) >= 2 && cards.Has(g.Hands[0], one("6D")), "no room for 6D")
			}},
		{"draw: the attacker first, the defender last", table{hands: []string{"6S", "7S 8D 9D 9C 9S TS"}, stock: "AH 6C 7C", att: 0},
			[]string{"0 lead 6S", "1 take"}, "", func(g *state) string {
				return want(len(g.Hands[0]) == 3 && cards.Has(g.Hands[0], one("AH")) && len(g.Stock) == 0, "0 drew all three, the trump card last")
			}},
		{"draw: the trump card is drawn last and known", table{hands: []string{"6S 9C 9S TS TC TD", "7S 8D 9D JC JS KS"}, stock: "AH 6C", att: 0},
			[]string{"0 lead 6S", "1 beat 7S on 0"}, "", func(g *state) string {
				return want(cards.Has(g.Hands[0], one("6C")) && cards.Has(g.Hands[1], one("AH")) && cards.Has(g.Known[1], one("AH")), "1 drew the trump card last")
			}},
		{"draw: the defender draws after the others", table{hands: []string{"6S 9C 9S TS TC TD", "7S 8D 9D JC JS KS", "QC QD QS KC KD AS"}, stock: "AH", att: 0},
			[]string{"0 lead 6S", "1 beat 7S on 0"}, "", func(g *state) string {
				return want(len(g.Hands[0]) == 6 && len(g.Hands[1]) == 5, "the stock ran out before the defender")
			}},
		{"three: the third adds after the attacker", three, []string{"0 lead 6S", "1 beat 8S on 0", "0 done"}, "", func(g *state) string {
			return want(g.Turn == 2 && g.Step == stepThrow, "2 may add")
		}},
		{"three: the third adds", three, []string{"0 lead 6S", "1 beat 8S on 0", "0 done", "2 add 6D"}, "", func(g *state) string {
			return want(g.Turn == 1 && g.Step == stepDefend, "1 defends again")
		}},
		{"three: after a take the next on the defender's left", three, []string{"0 lead 9C", "1 take", "2 done"}, "", func(g *state) string {
			return want(g.Attacker == 2 && g.Defender == 0, "2 attacks 0")
		}},
		{"three: out places are passed over", table{hands: []string{"6S", "7S 8S", "6D 9D"}, trump: "AH", att: 0},
			[]string{"0 lead 6S", "1 beat 7S on 0", "2 add 6D", "1 take"}, "", func(g *state) string {
				return want(g.Attacker == 2 && g.Defender == 1 && len(g.Hands[0]) == 0, "0 out, 2 attacks 1")
			}},
		{"the end: the last with cards is the fool", table{hands: []string{"6S", "7S 8D"}, trump: "AH", att: 0},
			[]string{"0 lead 6S", "1 beat 7S on 0"}, "", func(g *state) string {
				return want(g.Over && g.Fool == 1 && g.Fools[1] == 1, "1 is the fool")
			}},
		{"the end: a draw", table{hands: []string{"6S", "7S"}, trump: "AH", att: 0},
			[]string{"0 lead 6S", "1 beat 7S on 0"}, "", func(g *state) string {
				return want(g.Over && g.Fool == -1 && g.Draws == 1, "a draw")
			}},
		{"the end: a take with the stock empty", table{hands: []string{"6S", "7D 8D"}, trump: "AH", att: 0},
			[]string{"0 lead 6S", "1 take"}, "", func(g *state) string {
				return want(g.Over && g.Fool == 1, "1 is the fool")
			}},
		{"the end: the defender goes out first", table{hands: []string{"6S 9C", "7S"}, trump: "AH", att: 0},
			[]string{"0 lead 6S", "1 beat 7S on 0"}, "", func(g *state) string {
				return want(g.Over && g.Fool == 0, "0 is the fool")
			}},
		{"the person as the fool loses", table{hands: []string{"6S 9C", "7S"}, trump: "AH", att: 0},
			[]string{"0 lead 6S", "1 beat 7S on 0"}, "", func(g *state) string {
				_, w := g.Outcome()
				return want(w == 1 && g.Wins[1] == 1, "the tablet wins")
			}},
		{"two tablets: a free seat as the fool, no winner", table{hands: []string{"", "", "TC", "8S 8C"}, trump: "AH", att: 2, mode: cards.Linked},
			[]string{"2 lead TC", "3 take"}, "", func(g *state) string {
				_, w := g.Outcome()
				return want(g.Over && g.Fool == 3 && w == -1, "3 is the fool, no winner")
			}},
		{"two tablets: the other person as the fool", table{hands: []string{"6S", "", "7S 9D", ""}, trump: "AH", att: 0, mode: cards.Linked},
			[]string{"0 lead 6S", "2 beat 7S on 0"}, "", func(g *state) string {
				_, w := g.Outcome()
				return want(g.Over && g.Fool == 2 && w == 0, "seat 0 wins")
			}},
		{"the act after the end", table{hands: []string{"6S", "7S 8D"}, trump: "AH", att: 0},
			[]string{"0 lead 6S", "1 beat 7S on 0", "1 take"}, "wait for your turn", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := build(t, c.s)
			err := run(t, g, c.script...)
			switch {
			case c.want == "" && err != nil:
				t.Fatalf("got %v", err)
			case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
				t.Fatalf("got %v, want an error with %q", err, c.want)
			}
			if c.check != nil {
				if m := c.check(g); m != "" {
					t.Fatalf("not %s", m)
				}
			}
		})
	}
}

func want(ok bool, what string) string {
	if ok {
		return ""
	}
	return what
}

// TestFirstAttacker: the lowest trump attacks first; later the place on the fool's right; after a draw the
// lowest trump again; a deal without a trump in a hand is dealt again.
func TestFirstAttacker(t *testing.T) {
	g := &state{Match: cards.Match{Mode: cards.Tablet, Level: 1}, N: 3, Fool: -1, Loser: -1, rnd: rand.New(rand.NewPCG(3, 3))}
	d := parse("6S 7S 8S 9S TS JS QS KS AS 6D 7D 8D 9D TD JD QD KD AD " + // dealt in turn: 0, 1, 2
		"9H 6C 7C 8C 9C TC JC QC KC AC 6H 7H 8H TH JH QH KH AH")
	g.dealFrom(d) // trump card 9H; hearts dealt: none. No trump in any hand
	if g.firstAttacker() != -1 {
		t.Fatalf("no trump in a hand: got %d, want -1 (deal again)", g.firstAttacker())
	}
	d = parse("6S 7S 8S 9S TS JS QS KS AS 6D 7D 8D 9D TD JD QD KD 7H " + // 7H to place 2
		"9H 6C 7C 8C 9C TC JC QC KC AC 6H AD 8H TH JH QH KH AH")
	g.dealFrom(d)
	if got := g.firstAttacker(); got != 2 {
		t.Fatalf("lowest trump at place 2: got %d", got)
	}
	g.Loser = 1
	if got := g.firstAttacker(); got != 0 {
		t.Fatalf("the fool at 1 defends, so 0 attacks: got %d", got)
	}
	g.Loser = 0
	if got := g.firstAttacker(); got != 2 {
		t.Fatalf("the fool at 0 defends, so 2 attacks: got %d", got)
	}
	g.finish(-1)
	if g.Loser != -1 || g.firstAttacker() != 2 {
		t.Fatalf("after a draw the lowest trump attacks again")
	}
	h := mk(t, `{"mode":"tablet","level":1,"seats":4}`, 9)
	if h.Defender != (h.Attacker+1)%4 || len(h.Stock) != 12 || h.Stock[0] != h.TrumpCard || !h.FirstBout || h.Limit != maxFirst {
		t.Fatalf("a new game of four: %+v", h.bout())
	}
}

// TestHostileSeats: what a seat may not do, through ActFor as the room sends it.
func TestHostileSeats(t *testing.T) {
	g := build(t, table{hands: []string{"6S 6D 9C TS JH QH", "7S 8S 6C KD AD 7H", "9D TD QC KC AC AS"}, stock: "8H", att: 0, mode: cards.Linked})
	// place 0 is seat 0; place 1 (N/2) is seat 1; place 2 is played by the room
	refuse := func(seat int, a, wantErr string) {
		t.Helper()
		before, _ := g.Save()
		err := g.ActFor(seat, json.RawMessage(a))
		if err == nil || !strings.Contains(err.Error(), wantErr) {
			t.Fatalf("seat %d %s: got %v, want %q", seat, a, err, wantErr)
		}
		if after, _ := g.Save(); string(after) != string(before) {
			t.Fatalf("%s changed the game", a)
		}
	}
	ok := func(seat int, a string) {
		t.Helper()
		if err := g.ActFor(seat, json.RawMessage(a)); err != nil {
			t.Fatalf("seat %d %s: %v", seat, a, err)
		}
	}
	refuse(2, `{"take":true}`, "no such seat")
	refuse(-1, `{"take":true}`, "no such seat")
	refuse(1, `{"lead":["7S"]}`, "wait for your turn") // out of turn
	refuse(0, `{"lead":["7S"]}`, "not in your hand")   // a card not in the hand
	refuse(0, `{"lead":["6S","6S"]}`, "one card, or several")
	refuse(0, `{"lead":["XX"]}`, "unknown action")
	refuse(0, `{"lead":["6S"],"take":true}`, "unknown action")
	refuse(0, `{"beat":"7S"}`, "unknown action")
	refuse(0, `{"cheat":true}`, "unknown action")
	refuse(0, `{"again":true}`, "not over")
	refuse(0, `{"take":true}`, "only the defender takes") // a take by the attacker
	ok(0, `{"lead":["6S"]}`)
	refuse(0, `{"take":true}`, "wait for your turn")  // a take by the attacker
	refuse(1, `{"beat":"KD","on":0}`, "higher spade") // a card that does not beat
	refuse(1, `{"beat":"7S","on":1}`, "beaten already")
	refuse(1, `{"beat":"7S","on":-1}`, "beaten already")
	ok(1, `{"beat":"7S","on":0}`)
	refuse(1, `{"done":true}`, "wait for your turn")
	ok(0, `{"add":"6D"}`)
	ok(1, `{"beat":"7H","on":1}`) // nobody has a six or a seven: the bout is beaten
	if g.Attacker != 1 || g.Turn != 1 {
		t.Fatalf("the defender attacks next: %+v", g.bout())
	}
	refuse(0, `{"lead":["9C"]}`, "wait for your turn")
}

// TestSeventhCard: a bout never holds a seventh attack card: when six lie on the table and the defender takes,
// nobody may add, also not by an action sent out of turn.
func TestSeventhCard(t *testing.T) {
	g := build(t, table{hands: []string{"6D 6C 6H 7S 9D 9C 9H", "7D 7C 7H 9S TD TC TH"}, stock: "AS 6S", att: 0})
	if err := run(t, g, "0 lead 6D 6C 6H", "1 beat 7D on 0", "1 beat 7C on 1", "1 beat 7H on 2", "0 add 7S", "1 beat 9S on 3",
		"0 add 9D", "1 beat TD on 4", "0 add 9C", "1 take"); err != nil {
		t.Fatal(err)
	}
	if g.Step == stepPile || !cards.Has(g.Hands[0], one("9H")) || len(g.Hands[1]) != 13 {
		t.Fatalf("six cards lay on the table: the take must end the bout: %+v", g.bout())
	}
	if err := g.do(0, action{Add: ptr(one("9H"))}); err == nil {
		t.Fatal("a seventh attack card was taken")
	}
}

func ptr[T any](x T) *T { return &x }

// TestHostileSaves: a save is hostile input: each broken save is refused, and a good one loads back the same.
func TestHostileSaves(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":2,"seats":3}`, 4)
	r := rand.New(rand.NewPCG(4, 4))
	for range 7 {
		p := g.Turn
		if err := g.do(p, decide(g.knowFor(p), 2, r)); err != nil {
			t.Fatal(err)
		}
	}
	good, _ := g.Save()
	h, err := load(good)
	if err != nil {
		t.Fatalf("a good save: %v", err)
	}
	if again, _ := h.Save(); string(again) != string(good) {
		t.Fatal("a save loads back different")
	}
	var base map[string]any
	if err := json.Unmarshal(good, &base); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		edit func(m map[string]any)
	}{
		{"five places", func(m map[string]any) { m["n"] = 5 }},
		{"one place", func(m map[string]any) { m["n"] = 1 }},
		{"a card twice", func(m map[string]any) { m["gone"] = append(m["gone"].([]any), m["stock"].([]any)[1]) }},
		{"a card missing", func(m map[string]any) { m["stock"] = m["stock"].([]any)[1:] }},
		{"a card not in the deck", func(m map[string]any) { m["stock"].([]any)[1] = "2S" }},
		{"no such card", func(m map[string]any) { m["stock"].([]any)[1] = "ZZ" }},
		{"another trump card", func(m map[string]any) { m["trumpCard"] = m["stock"].([]any)[1] }},
		{"a hand at an empty place", func(m map[string]any) {
			hs := m["hands"].([]any)
			hs[3] = []any{hs[0].([]any)[0]}
			hs[0] = hs[0].([]any)[1:]
		}},
		{"a turn off the table", func(m map[string]any) { m["turn"] = 7 }},
		{"a negative turn", func(m map[string]any) { m["turn"] = -1 }},
		{"the attacker defends", func(m map[string]any) { m["defender"] = m["attacker"] }},
		{"a limit of seven", func(m map[string]any) { m["limit"] = 7 }},
		{"a limit of zero", func(m map[string]any) { m["limit"] = 0 }},
		{"an unknown step", func(m map[string]any) { m["step"] = "pass" }},
		{"negative fools", func(m map[string]any) { m["fools"] = []any{-1, 0, 0, 0} }},
		{"fools without games", func(m map[string]any) { m["fools"] = []any{3, 0, 0, 0} }},
		{"a fool off the table", func(m map[string]any) { m["loser"] = 9 }},
		{"a known card not in hand", func(m map[string]any) {
			k := m["known"].([]any)
			k[1] = []any{m["stock"].([]any)[1]}
		}},
		{"over in the middle", func(m map[string]any) { m["over"] = true }},
		{"a long word", func(m map[string]any) { m["last"] = []any{strings.Repeat("x", 400), "", "", ""} }},
		{"an unknown field", func(m map[string]any) { m["cheat"] = true }},
		{"a bad level", func(m map[string]any) { m["level"] = 9 }},
		{"a bad mode", func(m map[string]any) { m["mode"] = "same" }},
		{"too many moves", func(m map[string]any) { m["moves"] = maxMoves + 1 }},
		{"a table of seven", func(m map[string]any) {
			tb := []any{}
			for range 7 {
				tb = append(tb, map[string]any{"a": "6S", "b": "AS", "beaten": false})
			}
			m["table"] = tb
		}},
		{"a beat that does not beat", func(m map[string]any) {
			m["table"] = []any{map[string]any{"a": "AS", "b": "6S", "beaten": true}}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var m map[string]any
			json.Unmarshal(good, &m)
			c.edit(m)
			b, _ := json.Marshal(m)
			if _, err := load(b); err == nil {
				t.Fatalf("a hostile save loaded:\n%s", b)
			}
		})
	}
	for _, b := range []string{``, `null`, `[]`, `{}`, `{"n":2}`, string(good) + `x`} {
		if _, err := load([]byte(b)); err == nil {
			t.Fatalf("%q loaded", b)
		}
	}
}
