package seventeen

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// reviewZSaves: the saves of review Z that loaded (or panicked) although no play makes them (L-1, L-2).
var reviewZSaves = []struct{ name, save string }{
	{"the dealer's 21 from two cards with a hand of 3 cards, doubled", `{"chips":91,"high":100,"rounds":9,"stake":1,"play":false,"pack":["AC","8C","5D","5S","JC","JD","3S","QH","2S","7C","JS","9D","JH","KC","8S","AH","2H","QD","4H","TD","3H","TH","6D","5H","6C","3C","8H","9C","KS","4S","7S","6S","9S","2D","AD","4D","4C","QS","KD","7D","5C","QC","6H","8D","TC","7H","3D"],"dealer":["AS","TS"],"hands":[{"cards":["9H","KH","2C"],"stake":2,"doubled":true,"done":true,"result":"loss","back":0}],"at":0,"net":-2,"stacks":1}`},
	{"the dealer's 21 from two cards with a hand of 3 cards", `{"chips":2,"high":115,"rounds":20,"stake":1,"play":false,"pack":["2H","TD","4C","8D","5D","7S","5H","KD","8S","AD","9H","6S","9S","QH","JD","AS","9C","9D","6C","5C","KC","8C","3H","2S","4D","4H","JC","KH","QD","7C","QS","JS","2C","3C","5S","4S","QC","7D","TS","7H","6H","3S","AC","3D","6D","TC","JH"],"dealer":["TH","AH"],"hands":[{"cards":["KS","8H","2D"],"stake":1,"doubled":false,"done":true,"result":"loss","back":0}],"at":0,"net":-1,"stacks":0}`},
	{"a net result in play", `{"chips":2,"high":125,"rounds":18,"stake":1,"play":true,"pack":["9C","TC","AH","AS","5S","6C","7C","6H","8S","TS","3S","5H","2S","7S","4D","QH","4C","4H","6D","KH","AD","JH","AC","KC","3C","QS","5C","JD","3H","TH","7D","3D","7H","2D","KD","9S","JS","8C","KS","QD","2H","6S","9D","8H","8D","2C","TD","QC"],"dealer":["JC","9H"],"hands":[{"cards":["4S","5D"],"stake":1,"doubled":false,"done":false,"result":"","back":0}],"at":0,"net":-1,"stacks":1}`},
	{"an empty hand (L-1)", `{"chips":90,"high":100,"rounds":1,"stake":5,"play":true,"pack":["7H","3S","TH","6H","QH","8H","5H","KD","JS","JH","3D","9C","7S","AD","4D","5S","2S","5C","JC","KC","3H","2H","4S","TC","AH","JD","8D","AC","9S","6D","6C","5D","QS","KH","2C","2D","8S","9D","8C","7C","9H","KS","TS","AS","QC","4C"],"dealer":["7D","QD"],"hands":[{"cards":["4H","TD","6S","3C"],"stake":5,"doubled":false,"done":true,"result":"","back":0},{"cards":[],"stake":5,"doubled":false,"done":false,"result":"","back":0}],"at":1,"net":0,"stacks":0}`},
	{"a split round ended on the first hand", `{"chips":76,"high":100,"rounds":5,"stake":1,"play":false,"pack":["JH","7H","QS","3C","KH","2S","9S","5C","8D","TH","4D","9H","3H","7C","TS","TC","2H","AH","4C","5S","6D","AS","TD","QH","3D","6C","JS","7S","3S","6H","KD","6S","JC","JD","9D","QD","5D","7D","8H","QC","8C"],"dealer":["2C","9C","AD","AC","4H"],"hands":[{"cards":["KS","8S"],"stake":1,"doubled":false,"done":true,"result":"win","back":2},{"cards":["KC","5H","4S","2D"],"stake":1,"doubled":false,"done":true,"result":"win","back":2}],"at":0,"net":2,"stacks":0}`},
	{"a split round ended on the first hand", `{"chips":37,"high":101,"rounds":19,"stake":5,"play":false,"pack":["5H","AS","KD","4D","JH","2H","8S","JS","TH","AC","5S","3C","9D","KH","TD","7H","AD","AH","KC","6H","KS","9C","QH","QS","5D","2D","8H","6C","7D","8C","6S","2S","TC","JD","4S","2C","4H","8D","9S","JC","QD","7C","TS","QC"],"dealer":["7S","4C","9H"],"hands":[{"cards":["3H","3D","5C"],"stake":5,"doubled":false,"done":true,"result":"loss","back":0},{"cards":["3S","6D"],"stake":5,"doubled":false,"done":true,"result":"loss","back":0}],"at":0,"net":-10,"stacks":1}`},
	{"a split round ended on the first hand", `{"chips":20,"high":100,"rounds":21,"stake":5,"play":false,"pack":["3S","6H","7C","QH","9D","5C","JD","9C","KS","2S","KC","QC","7H","JS","KD","4H","3C","6D","3D","3H","AD","8S","9H","2D","5H","2H","4D","4S","AS","QD","4C","8H","JH","AH","AC","8D","9S","5D","QS","8C","KH","7S","JC"],"dealer":["TD","2C","6S"],"hands":[{"cards":["TH","5S","6C"],"stake":5,"doubled":false,"done":true,"result":"win","back":10},{"cards":["TS","7D","TC"],"stake":5,"doubled":false,"done":true,"result":"loss","back":0}],"at":0,"net":0,"stacks":0}`},
	{"a split round ended on the first hand", `{"chips":76,"high":100,"rounds":5,"stake":1,"play":false,"pack":["JH","7H","QS","3C","KH","2S","9S","5C","8D","TH","4D","9H","3H","7C","TS","TC","2H","AH","4C","5S","6D","AS","TD","QH","3D","6C","JS","7S","3S","6H","KD","6S","JC","JD","9D","QD","5D","7D","8H","QC"],"dealer":["2C","9C","AD","AC","4H"],"hands":[{"cards":["KS","8S","8C"],"stake":1,"doubled":false,"done":true,"result":"loss","back":0},{"cards":["KC","5H","4S","2D"],"stake":1,"doubled":false,"done":true,"result":"win","back":2}],"at":0,"net":0,"stacks":0}`},
	{"a split round ended on the first hand", `{"chips":72,"high":100,"rounds":18,"stake":1,"play":false,"pack":["KH","TS","3C","7S","AC","4D","9C","6D","4H","QD","7C","JC","QH","KS","JD","4C","3H","2S","2H","5H","QS","KD","3D","6S","TC","9H","9S","5D","7H","KC","JH","8H","8D","9D","8C","8S","TD","7D","AD","4S","5C","JS","3S","TH"],"dealer":["6C","6H","2C","5S"],"hands":[{"cards":["AH","2D"],"stake":1,"doubled":false,"done":true,"result":"loss","back":0},{"cards":["AS","QC"],"stake":1,"doubled":false,"done":true,"result":"win","back":2}],"at":0,"net":0,"stacks":1}`},
	{"an empty hand (L-1)", `{"chips":82,"high":116,"rounds":11,"stake":1,"play":true,"pack":["3D","TS","9D","AH","JD","5D","QH","AS","8D","6D","7S","2C","4D","9H","2H","2D","TD","QC","3S","7C","5S","KH","AC","8C","2S","3C","7D","4S","TH","6C","JC","4H","7H","KC","AD","QS","9S","QD","JH","KS","8H","8S","TC","9C","3H","4C","JS","6H"],"dealer":["5C","5H"],"hands":[{"cards":["6S","KD"],"stake":1,"doubled":false,"done":false,"result":"","back":0},{"cards":[],"stake":1,"doubled":false,"done":false,"result":"","back":0}],"at":0,"net":0,"stacks":0}`},
	{"an empty hand (L-1)", `{"chips":49,"high":100,"rounds":4,"stake":5,"play":false,"pack":["TS","TD","8D","JH","JS","9D","8C","KD","2C","4H","AD","7S","TC","4D","5D","3H","9H","9S","4S","3C","JD","AC","QD","3D","JC","AH","2D","7C","5S","2S","3S","9C","6H","6C","TH","2H","7D","KH","6D","QH","6S","5H","8S","8H","AS"],"dealer":["4C","5C","7H","KC"],"hands":[{"cards":["QS","KS","QC"],"stake":5,"doubled":false,"done":true,"result":"loss","back":0},{"cards":[],"stake":5,"doubled":false,"done":true,"result":"win","back":10}],"at":1,"net":0,"stacks":0}`},
	{"the dealer's 21 from two cards with a hand of 4 cards", `{"chips":65,"high":100,"rounds":2,"stake":10,"play":false,"pack":["6H","JD","4C","7S","AD","KD","3C","TS","TH","2H","8H","9C","5C","5S","QH","9S","7H","2S","8C","4H","7D","QC","KH","3H","TD","QS","JC","8S","9D","5D","QD","2D","8D","5H","4S","6S","AH","JH","3D","6C","KS","9H","2C","3S","AS","JS"],"dealer":["AC","TC"],"hands":[{"cards":["4D","6D","KC","7C"],"stake":10,"doubled":false,"done":true,"result":"loss","back":0}],"at":0,"net":-10,"stacks":1}`},
	{"a net result in play", `{"chips":0,"high":100,"rounds":25,"stake":10,"play":true,"pack":["QD","QC","KS","2H","7C","6S","7D","TH","6H","KC","8D","5C","4S","2C","2D","3H","3C","9H","AS","5D","JH","4D","6D","TC","7H","5S","QS","TS","8H","TD","KH","3D","9C","8S","JD","QH","4H","9D","JC","9S","2S","JS","3S","AC","5H","7S","AD"],"dealer":["8C","AH"],"hands":[{"cards":["KD","4C","6C"],"stake":10,"doubled":false,"done":false,"result":"","back":0}],"at":0,"net":-10,"stacks":0}`},
}

// tryLoad: load, with a panic caught and given as an error.
func tryLoad(b []byte) (err error, panicked bool) {
	defer func() {
		if p := recover(); p != nil {
			err, panicked = fmt.Errorf("panic: %v", p), true
		}
	}()
	_, err = load(b)
	return err, false
}

// TestReviewZSaves: review Z's saves are refused, none panics.
func TestReviewZSaves(t *testing.T) {
	for _, s := range reviewZSaves {
		if err, panicked := tryLoad([]byte(s.save)); err == nil || panicked {
			t.Errorf("%s: loaded or panicked (%v)\n%s", s.name, err, s.save)
		}
	}
}

// replays: the round of a save is one that play makes. It stacks a pack with the save's cards in the order the
// rules draw them (the person's first card, the dealer's first, the person's second, the dealer's second; after a
// split the second hand's first card is the pair's second, and each hand draws its second card: the first hand's,
// then the second's; then the person's draws hand by hand, then the dealer's) and plays the only turns that make
// those hands: a split for two hands, a card (a double for a doubled hand) until the hand has its cards, a stand
// for a hand that stood. The replay's round must be the save's: hands, dealer, hand in play, play and net.
func replays(s *state) bool {
	if len(s.Hands) < 1 || len(s.Hands) > 2 || len(s.Dealer) < 2 {
		return false
	}
	split := len(s.Hands) == 2
	var seq []cards.Card
	for _, h := range s.Hands {
		if len(h.Cards) < 2 {
			return false
		}
	}
	h0, d := s.Hands[0].Cards, s.Dealer
	if split {
		h1 := s.Hands[1].Cards
		seq = append(seq, h0[0], d[0], h1[0], d[1], h0[1], h1[1])
		seq = append(seq, h0[2:]...)
		seq = append(seq, h1[2:]...)
	} else {
		seq = append(seq, h0[0], d[0], h0[1], d[1])
		seq = append(seq, h0[2:]...)
	}
	seq = append(seq, d[2:]...)
	pack := []cards.Card{}
	for _, c := range cards.Deck52() {
		if !cards.Has(seq, c) {
			pack = append(pack, c)
		}
	}
	for i := len(seq) - 1; i >= 0; i-- {
		pack = append(pack, seq[i])
	}
	if cards.Check(cards.Deck52(), true, pack) != nil {
		return false
	}
	stake := s.Hands[0].Stake
	if s.Hands[0].Doubled {
		stake /= 2
	}
	if !okStake(stake) {
		return false
	}
	g := &state{Chips: 1000, High: 1000, Stake: stake, rnd: kit.Rand(3, 4)}
	g.begin(pack)
	do := func(a string) { g.Act(json.RawMessage(a)) }
	if split {
		if !g.canSplit() {
			return false
		}
		do(`{"split":true}`)
	}
	for i, h := range s.Hands {
		for g.Play && g.At == i && len(g.Hands[i].Cards) < len(h.Cards) {
			before := len(g.Hands[i].Cards)
			if h.Doubled {
				do(`{"double":true}`)
			} else {
				do(`{"card":true}`)
			}
			if len(g.Hands[i].Cards) == before {
				return false
			}
		}
		if g.Play && g.At == i && h.Done && (!s.Play || i < s.At) {
			do(`{"stand":true}`)
		}
	}
	type round struct {
		Hands  []hand
		Dealer []cards.Card
		At     int
		Play   bool
		Net    int
	}
	a, _ := json.Marshal(round{g.Hands, g.Dealer, g.At, g.Play, g.Net})
	b, _ := json.Marshal(round{s.Hands, s.Dealer, s.At, s.Play, s.Net})
	return string(a) == string(b)
}

// playedSaves: the saves of random play, legal turns and not, from many seeds.
func playedSaves(seeds int) [][]byte {
	var out [][]byte
	for seed := range uint64(seeds) {
		g := &state{Chips: start, High: start, Stake: 10, Pack: []cards.Card{}, Dealer: []cards.Card{},
			Hands: []hand{}, rnd: kit.Rand(seed, 19)}
		r := rand.New(rand.NewPCG(seed, 23))
		for range 200 {
			g.Act(json.RawMessage(randomAct(r)))
			b, _ := g.Save()
			out = append(out, b)
		}
	}
	return out
}

// mutate: one to three changes of a played save's round. Cards move between the pack, the hands and the
// dealer (the pack stays whole), a hand is emptied, Done, Play, Doubled or the hand in play change, the net is set.
// The results and payouts then follow the counts, as a save made with care would.
func mutate(g *state, r *rand.Rand) {
	top := func() (cards.Card, bool) {
		if len(g.Pack) == 0 {
			var none cards.Card
			return none, false
		}
		c := g.Pack[len(g.Pack)-1]
		g.Pack = g.Pack[:len(g.Pack)-1]
		return c, true
	}
	for range 1 + r.IntN(3) {
		h := &g.Hands[r.IntN(len(g.Hands))]
		switch r.IntN(11) {
		case 0, 1:
			if c, ok := top(); ok {
				h.Cards = append(h.Cards, c)
			}
		case 2:
			if n := len(h.Cards); n > 0 {
				g.Pack = append(g.Pack, h.Cards[n-1])
				h.Cards = h.Cards[:n-1]
			}
		case 3:
			if c, ok := top(); ok {
				g.Dealer = append(g.Dealer, c)
			}
		case 4:
			h.Done = !h.Done
		case 5:
			g.Play = !g.Play
		case 6:
			g.At = r.IntN(len(g.Hands))
		case 7:
			if len(h.Cards) > 0 && len(g.Pack) > 0 {
				i, j := r.IntN(len(h.Cards)), r.IntN(len(g.Pack))
				h.Cards[i], g.Pack[j] = g.Pack[j], h.Cards[i]
			}
		case 8:
			h.Doubled = !h.Doubled
			if h.Doubled {
				h.Stake *= 2
			} else {
				h.Stake /= 2
			}
		case 9:
			g.Pack = append(g.Pack, h.Cards...)
			h.Cards = []cards.Card{}
		case 10:
			g.Net = r.IntN(21) - 10
		}
	}
	if g.Play {
		for i := range g.Hands {
			g.Hands[i].Result, g.Hands[i].Back = "", 0
		}
		return
	}
	if g.Chips > 0 && g.Stake > g.Chips {
		g.Stake = fitStake(g.Chips)
	}
	g.Net = 0
	for i := range g.Hands {
		h := &g.Hands[i]
		if len(h.Cards) == 0 {
			continue
		}
		h.Result = result(g, *h)
		h.Back = payBack(h.Result, h.Stake)
		g.Net += h.Back - h.Stake
	}
}

// TestSaveMutations: at least 200,000 distinct saves made from played ones by mutate (20,000 under -short).
// load never panics, and it loads a save exactly when the replay makes its round: no legal save is refused, no
// impossible round loads.
func TestSaveMutations(t *testing.T) {
	want := 200_000
	if testing.Short() {
		want = 20_000
	}
	played := playedSaves(300)
	for _, b := range played {
		if _, err := load(b); err != nil {
			t.Fatalf("a played save is refused: %v\n%s", err, b)
		}
	}
	r := rand.New(rand.NewPCG(17, 29))
	seen := map[string]bool{}
	loaded, refused := 0, 0
	for tries := 0; len(seen) < want && tries < 50*want; tries++ {
		var g state
		if err := json.Unmarshal(played[r.IntN(len(played))], &g); err != nil {
			t.Fatal(err)
		}
		if len(g.Hands) == 0 {
			continue
		}
		mutate(&g, r)
		b, _ := json.Marshal(&g)
		if seen[string(b)] {
			continue
		}
		seen[string(b)] = true
		err, panicked := tryLoad(b)
		if panicked {
			t.Fatalf("load panics (%v):\n%s", err, b)
		}
		var s state
		json.Unmarshal(b, &s)
		ok := replays(&s)
		switch {
		case ok && err != nil:
			t.Fatalf("a save play makes is refused (%v):\n%s", err, b)
		case !ok && err == nil:
			t.Fatalf("a round no play makes loads:\n%s", b)
		case ok:
			loaded++
		default:
			refused++
		}
	}
	if len(seen) < want {
		t.Fatalf("only %d distinct saves", len(seen))
	}
	t.Logf("%d distinct saves: %d load (play makes them), %d refused", len(seen), loaded, refused)
}
