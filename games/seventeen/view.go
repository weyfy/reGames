package seventeen

import (
	"strconv"

	"gamespaper/kit/cards"
)

// view is what the screen draws. The dealer's face-down card is "" until the person's turn ends; the pack is
// never in the view.
type view struct {
	Phase       string     `json:"phase"` // "play": the person's turn; "stake": between rounds; "broke": 0 chips
	Chips       int        `json:"chips"`
	High        int        `json:"high"`
	Rounds      int        `json:"rounds"`
	Stake       int        `json:"stake"`
	Stakes      []int      `json:"stakes"`  // the four stakes
	StakeOk     []bool     `json:"stakeOk"` // which of them the stack can pay now
	Dealer      []string   `json:"dealer"`  // two letters each; "" is the face-down card
	DealerCount int        `json:"dealerCount"`
	DealerSoft  bool       `json:"dealerSoft"`
	Hands       []handView `json:"hands"`
	At          int        `json:"at"`
	Card        bool       `json:"card"`
	Stand       bool       `json:"stand"`
	Double      bool       `json:"double"`
	Split       bool       `json:"split"`
	Net         int        `json:"net"`
	Status      string     `json:"status"`
}

type handView struct {
	Cards   []string `json:"cards"`
	Count   int      `json:"count"`
	Soft    bool     `json:"soft"`
	Stake   int      `json:"stake"`
	Doubled bool     `json:"doubled"`
	Result  string   `json:"result"`
	Back    int      `json:"back"`
	Now     bool     `json:"now"` // the hand in play
}

func faces(cs []cards.Card) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.String()
	}
	return out
}

func (g *state) View() any {
	v := view{Phase: "stake", Chips: g.Chips, High: g.High, Rounds: g.Rounds, Stake: g.Stake,
		Stakes: append([]int{}, stakes...), StakeOk: make([]bool, len(stakes)), Hands: []handView{}, At: g.At,
		Card: g.canCard(), Stand: g.canStand(), Double: g.canDouble(), Split: g.canSplit(), Net: g.Net}
	switch {
	case g.Play:
		v.Phase = "play"
	case g.Chips == 0:
		v.Phase = "broke"
	}
	for i, s := range stakes {
		v.StakeOk[i] = !g.Play && s <= g.Chips
	}
	shown := g.Dealer
	v.Dealer = faces(g.Dealer)
	if g.Play {
		shown = g.Dealer[:1]
		v.Dealer[1] = ""
	}
	v.DealerCount, v.DealerSoft = count(shown)
	for i, h := range g.Hands {
		hv := handView{Cards: faces(h.Cards), Stake: h.Stake, Doubled: h.Doubled, Result: h.Result, Back: h.Back,
			Now: g.Play && i == g.At}
		hv.Count, hv.Soft = count(h.Cards)
		v.Hands = append(v.Hands, hv)
	}
	v.Status = g.status()
	return v
}

func chips(n int) string {
	if n == 1 {
		return "1 chip"
	}
	return strconv.Itoa(n) + " chips"
}

// status: one plain line for the bar.
func (g *state) status() string {
	switch {
	case g.Play:
		h := g.Hands[g.At]
		n, _ := count(h.Cards)
		s := "Your count is " + strconv.Itoa(n) + "."
		if len(g.Hands) == 2 {
			s = "Hand " + strconv.Itoa(g.At+1) + ": your count is " + strconv.Itoa(n) + "."
		}
		return s + " Card or stand?"
	case g.Chips == 0:
		return "No chips left. New stack gives 100 chips."
	case len(g.Hands) == 0:
		return "Choose a stake, then deal."
	}
	d, _ := count(g.Dealer)
	s := "The dealer has " + strconv.Itoa(d) + ". "
	switch {
	case dealerNatural(g.Dealer):
		s = "The dealer has 21 from two cards. "
	case d > 21:
		s = "The dealer is over 21. "
	}
	if len(g.Hands) == 1 && g.natural(g.Hands[0]) && !dealerNatural(g.Dealer) {
		s = "21 from two cards! "
	}
	switch {
	case g.Net > 0:
		return s + "You win " + chips(g.Net) + "."
	case g.Net < 0:
		return s + "You lose " + chips(-g.Net) + "."
	}
	return s + "The stake comes back."
}
