package seventeen

import (
	"encoding/json"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// stacked: a round dealt from a pack whose first cards are seq, in the order they are drawn: the person's
// first card, the dealer's first, the person's second, the dealer's second (face down), then the draws.
func stacked(t *testing.T, chips, stake int, seq string) *state {
	t.Helper()
	var top []cards.Card
	for _, f := range strings.Fields(seq) {
		c, err := cards.Parse(f)
		if err != nil {
			t.Fatalf("card %q: %v", f, err)
		}
		top = append(top, c)
	}
	pack := []cards.Card{}
	for _, c := range cards.Deck52() {
		if !cards.Has(top, c) {
			pack = append(pack, c)
		}
	}
	for i := len(top) - 1; i >= 0; i-- {
		pack = append(pack, top[i])
	}
	if err := cards.Check(cards.Deck52(), true, pack); err != nil {
		t.Fatalf("seq %q: %v", seq, err)
	}
	g := &state{Chips: chips, High: max(start, chips), Stake: stake, rnd: kit.Rand(1, 2)}
	g.begin(pack)
	return g
}

func act(g *state, a string) error {
	m := map[string]string{"card": `{"card":true}`, "stand": `{"stand":true}`, "double": `{"double":true}`,
		"split": `{"split":true}`, "again": `{"again":true}`, "deal1": `{"deal":1}`, "deal10": `{"deal":10}`,
		"deal7": `{"deal":7}`, "deal25": `{"deal":25}`}
	return g.Act(json.RawMessage(m[a]))
}

func results(g *state) string {
	var r []string
	for _, h := range g.Hands {
		r = append(r, h.Result)
	}
	return strings.Join(r, ",")
}

// TestCounts: soft and hard counts of the cards.
func TestCounts(t *testing.T) {
	cases := []struct {
		cs   string
		n    int
		soft bool
	}{
		{"AS 6H", 17, true},     // an ace and a six: soft 17
		{"AS 6H TD", 17, false}, // the ace falls back to 1: hard 17
		{"AS AH", 12, true},     // two aces: 12, one of them 11
		{"AS AH 9C", 21, true},  // soft 21 from three cards
		{"AS KH", 21, true},     // ace and a picture
		{"KS QH 2C", 22, false}, // pictures count 10: over 21
		{"AS AH AD AC 7S", 21, true},
		{"5S 6H AC", 12, false}, // an ace as 11 would make 22
		{"TS 5H AC 5D", 21, false},
		{"JS QH", 20, false},
		{"2S 3H", 5, false},
	}
	for _, c := range cases {
		var cs []cards.Card
		for _, f := range strings.Fields(c.cs) {
			x, _ := cards.Parse(f)
			cs = append(cs, x)
		}
		if n, soft := count(cs); n != c.n || soft != c.soft {
			t.Errorf("%s: count %d soft %v, want %d %v", c.cs, n, soft, c.n, c.soft)
		}
	}
}

// TestRuleTable: whole rounds from stacked packs, one rule per case.
func TestRuleTable(t *testing.T) {
	cases := []struct {
		name   string
		chips  int
		stake  int
		seq    string // person, dealer, person, dealer face down, then the draws
		acts   string
		bad    string // an action that must be refused at the end
		net    int
		res    string
		dealer int // the dealer's count at the end; 0: not checked
		dCards int // the dealer's cards at the end; 0: not checked
	}{
		// The dealer's rule: draw to 16, stand on every 17.
		{name: "dealer draws on 16", stake: 10, seq: "TS TH 9S 6D 5C", acts: "stand", net: -10, res: "loss", dealer: 21, dCards: 3},
		{name: "dealer stands on hard 17", stake: 10, seq: "TS TH 8S 7D", acts: "stand", net: 10, res: "win", dealer: 17, dCards: 2},
		{name: "dealer stands on soft 17", stake: 10, seq: "TS AH 7S 6D", acts: "stand", net: 0, res: "push", dealer: 17, dCards: 2},
		{name: "dealer draws on soft 16", stake: 10, seq: "TS AH 7S 5D 2C", acts: "stand", net: -10, res: "loss", dealer: 18, dCards: 3},
		{name: "dealer soft 16 turns hard and draws on", stake: 10, seq: "TS AH 8S 5D TC AC", acts: "stand", net: 10, res: "win", dealer: 17, dCards: 4},
		{name: "dealer over 21", stake: 10, seq: "TS TH 2S 6D 9C", acts: "stand", net: 10, res: "win", dealer: 25, dCards: 3},
		{name: "dealer draws many", stake: 10, seq: "TS 2H 8S 3D 2C 2D 4S 5C", acts: "stand", net: 0, res: "push", dealer: 18, dCards: 6},
		{name: "dealer does not draw when the person is over", stake: 10, seq: "TS TH 6S 2D 9C", acts: "card", net: -10, res: "loss", dealer: 12, dCards: 2},
		// Payouts.
		{name: "win pays 1 for 1", stake: 5, seq: "TS TH 9S 8D", acts: "stand", net: 5, res: "win"},
		{name: "loss takes the stake", stake: 25, seq: "TS TH 7S 8D", acts: "stand", net: -25, res: "loss"},
		{name: "equal count returns the stake", stake: 25, seq: "TS TH 8S 8D", acts: "stand", net: 0, res: "push"},
		{name: "21 from two cards pays 3 to 2", stake: 10, seq: "AS TH KS 8D", net: 15, res: "natural", dCards: 2},
		{name: "3 to 2 of 5 rounds up", stake: 5, seq: "AS TH KS 8D", net: 8, res: "natural"},
		{name: "3 to 2 of 1 rounds up", stake: 1, seq: "AS TH KS 8D", net: 2, res: "natural"},
		{name: "3 to 2 of 25 rounds up", stake: 25, seq: "KS 9H AS 8D", net: 38, res: "natural"},
		{name: "both 21 from two cards: even", stake: 10, seq: "AS AH KS KD", net: 0, res: "push", dCards: 2},
		{name: "dealer 21 from two cards ends the round", stake: 10, seq: "TS AH KS QD", bad: "card", net: -10, res: "loss", dCards: 2},
		{name: "dealer 21 with a ten up", stake: 10, seq: "TS KH 9S AD", bad: "stand", net: -10, res: "loss"},
		{name: "21 from three cards is not 3 to 2", stake: 10, seq: "5S TH 6S 9D TC", acts: "card", net: 10, res: "win", dealer: 19},
		{name: "21 from three cards stands by itself", stake: 10, seq: "5S TH 6S 7D TC", acts: "card", bad: "stand", net: 10, res: "win", dealer: 17},
		// Card and stand.
		{name: "card over 21 loses", stake: 10, seq: "TS TH 5S 7D 8C", acts: "card", bad: "card", net: -10, res: "loss"},
		{name: "two cards then stand", stake: 10, seq: "2S TH 3S 8D 4C 9C", acts: "card card stand", net: 0, res: "push", dealer: 18},
		// Double.
		{name: "double wins twice", stake: 10, seq: "6S TH 5S 7D TC", acts: "double", net: 20, res: "win", dealer: 17},
		{name: "double loses twice", stake: 10, seq: "6S TH 5S 8D 2C", acts: "double", net: -20, res: "loss", dealer: 18},
		{name: "double takes exactly one card", stake: 10, seq: "2S TH 3S 8D 2C", acts: "double", bad: "card", net: -20, res: "loss"},
		{name: "double over 21", stake: 10, seq: "TS TH 2S 7D KC", acts: "double", net: -20, res: "loss", dCards: 2},
		{name: "no double after a card", stake: 10, seq: "2S TH 3S 7D 2C", acts: "card", bad: "double"},
		{name: "no double without the chips", chips: 15, stake: 10, seq: "6S TH 5S 7D", bad: "double"},
		{name: "double with just enough chips", chips: 20, stake: 10, seq: "6S TH 5S 7D TC", acts: "double", net: 20, res: "win"},
		// Split.
		{name: "split a pair into two hands", stake: 10, seq: "8S TH 8D 7D TC 3C", acts: "split stand stand", net: 0, res: "win,loss", dealer: 17},
		{name: "split: both win", stake: 10, seq: "8S 6H 8D TD TC TS 9C", acts: "split stand stand", net: 20, res: "win,win", dealer: 25},
		{name: "split: card on each hand", stake: 10, seq: "8S TH 8D 8C 2C 3C TS 9S", acts: "split card stand card stand", net: 20, res: "win,win", dealer: 18},
		{name: "split two pictures of one rank", stake: 10, seq: "KS 9H KD 9D 9C 7C", acts: "split stand stand", net: 0, res: "win,loss", dealer: 18},
		{name: "no split of two ranks worth 10", stake: 10, seq: "KS 9H QD 9D", bad: "split"},
		{name: "split only once", stake: 10, seq: "8S TH 8D 7D 8C", acts: "split", bad: "split"},
		{name: "no double after a split", stake: 10, seq: "5S TH 5D 7D 6C", acts: "split", bad: "double"},
		{name: "no split without the chips", chips: 15, stake: 10, seq: "8S TH 8D 7D", bad: "split"},
		{name: "split aces get one card each", stake: 10, seq: "AS TH AD 7D 5C 5H", acts: "split", bad: "card", net: -20, res: "loss,loss", dealer: 17},
		{name: "21 from two cards after a split counts 21", stake: 10, seq: "AS TH AD 9D KC 7C", acts: "split", net: 0, res: "win,loss", dealer: 19},
		{name: "21 after a split against the dealer's 21", stake: 10, seq: "AS TH AD 6D KC 7C 5S", acts: "split", net: -10, res: "push,loss", dealer: 21},
		{name: "split hand reaching 21 stands by itself", stake: 10, seq: "TS 9H TD 8D AC", acts: "split stand", net: 20, res: "win,win", dealer: 17},
		// Stakes and the stack.
		{name: "no new round while one runs", stake: 10, seq: "TS TH 7S 8D", bad: "deal10"},
		{name: "a stake that is not offered", stake: 10, seq: "TS TH 7S 8D", acts: "stand", bad: "deal7"},
		{name: "a stake above the stack", chips: 20, stake: 10, seq: "TS TH 7S 8D", acts: "stand", bad: "deal25"},
		{name: "no new stack while chips are left", stake: 10, seq: "TS TH 7S 8D", acts: "stand", bad: "again"},
		{name: "no card between rounds", stake: 10, seq: "TS TH 8S 8D", acts: "stand", bad: "card"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			chips := c.chips
			if chips == 0 {
				chips = 100
			}
			g := stacked(t, chips, c.stake, c.seq)
			for _, a := range strings.Fields(c.acts) {
				if err := act(g, a); err != nil {
					t.Fatalf("%s: %v", a, err)
				}
			}
			if c.bad != "" {
				before, _ := g.Save()
				if err := act(g, c.bad); err == nil {
					t.Fatalf("%s was taken", c.bad)
				}
				if after, _ := g.Save(); string(after) != string(before) {
					t.Fatalf("a refused %s changed the game", c.bad)
				}
			}
			if c.res != "" {
				if g.Play {
					t.Fatalf("the round still runs")
				}
				if r := results(g); r != c.res {
					t.Errorf("results %s, want %s", r, c.res)
				}
				if g.Net != c.net || g.Chips != chips+c.net {
					t.Errorf("net %d, chips %d; want %d, %d", g.Net, g.Chips, c.net, chips+c.net)
				}
			}
			if d, _ := count(g.Dealer); c.dealer > 0 && d != c.dealer {
				t.Errorf("dealer %d, want %d (%v)", d, c.dealer, g.Dealer)
			}
			if c.dCards > 0 && len(g.Dealer) != c.dCards {
				t.Errorf("dealer has %d cards, want %d", len(g.Dealer), c.dCards)
			}
			if c.res != "" || c.bad != "" {
				// Every state the table reaches is one a save may hold.
				b, _ := g.Save()
				if _, err := load(b); err != nil {
					t.Fatalf("its save does not load: %v\n%s", err, b)
				}
			}
		})
	}
}

// TestFreshStack: at 0 chips the game says so and only a new stack of 100 goes on.
func TestFreshStack(t *testing.T) {
	g := stacked(t, 10, 10, "TS TH 7S 8D")
	if err := act(g, "stand"); err != nil {
		t.Fatal(err)
	}
	v := g.View().(view)
	if g.Chips != 0 || v.Phase != "broke" || !strings.Contains(v.Status, "No chips left") {
		t.Fatalf("chips %d phase %s status %q", g.Chips, v.Phase, v.Status)
	}
	for _, ok := range v.StakeOk {
		if ok {
			t.Fatal("a stake is offered at 0 chips")
		}
	}
	if err := act(g, "deal1"); err == nil {
		t.Fatal("a deal at 0 chips")
	}
	if err := act(g, "again"); err != nil {
		t.Fatal(err)
	}
	if g.Chips != start || g.High != start || g.Rounds != 0 || len(g.Hands) != 0 || g.Stacks != 1 {
		t.Fatalf("after a new stack: %+v", g)
	}
	if v := g.View().(view); v.Phase != "stake" {
		t.Fatalf("phase %s", v.Phase)
	}
}

// TestStakeFits: after a round the stake is one the stack can pay.
func TestStakeFits(t *testing.T) {
	g := stacked(t, 30, 25, "TS TH 7S 8D")
	act(g, "stand")
	if g.Chips != 5 || g.Stake != 5 {
		t.Fatalf("chips %d stake %d", g.Chips, g.Stake)
	}
}

// TestDealerCardHidden: the face-down card is not in the view while the person plays.
func TestDealerCardHidden(t *testing.T) {
	g := stacked(t, 100, 10, "TS TH 7S 8D")
	b, _ := json.Marshal(g.View())
	if strings.Contains(string(b), `"8D"`) || !strings.Contains(string(b), `"TH"`) {
		t.Fatalf("view %s", b)
	}
	if v := g.View().(view); v.DealerCount != 10 || v.Dealer[1] != "" {
		t.Fatalf("dealer %v count %d", v.Dealer, v.DealerCount)
	}
	if h := cards.Leaks(b, g.Pack); len(h) > 0 {
		t.Fatalf("the view names cards of the pack: %v", h)
	}
	act(g, "stand")
	b, _ = json.Marshal(g.View())
	if !strings.Contains(string(b), `"8D"`) {
		t.Fatalf("after stand the card stays hidden: %s", b)
	}
}
