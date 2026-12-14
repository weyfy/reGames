package gin

import (
	"encoding/json"
	"errors"

	"gamespaper/kit/cards"
)

// view: what one seat's screen shows. Before a knock: the own hand (in its best grouping), the pile's top card,
// counts of the stock and the other hand. After a knock both hands lie open with their melds; never the stock or
// the card laid face down.
type view struct {
	cards.Common
	Goal      int          `json:"goal"`
	Step      string       `json:"step"`
	Top       []cards.Card `json:"top"` // the pile's top card, 0 or 1
	PileCount int          `json:"pileCount"`
	Taken     []cards.Card `json:"taken"` // the card I took from the pile this turn: it stays (0 or 1)
	StockOnly bool         `json:"stockOnly"`
	Melds     [][]int      `json:"melds"` // my best grouping: the places in Hand of each meld
	Rest      int          `json:"rest"`  // the count of my rest
	After     []int        `json:"after"` // in my discard step: per card of Hand the rest after laying it; -1: it stays
	CanTake   bool         `json:"canTake"`
	CanDraw   bool         `json:"canDraw"`
	CanPass   bool         `json:"canPass"`
	CanKnock  bool         `json:"canKnock"` // some card may be laid face down with a rest of 10 or less
	CanGin    bool         `json:"canGin"`
	Dealer    bool         `json:"dealer"` // I dealt this hand
	Ready     bool         `json:"ready"`  // the hand is counted and I tapped Next
	TheyReady bool         `json:"theyReady"`
	Open      *open        `json:"open"`   // after a knock
	Fits      [][]int      `json:"fits"`   // in my lay-off step: per card of Open.Dead[0], the knocker's melds it fits
	Points    [2]int       `json:"points"` // mine, theirs
	Won       [2]int       `json:"won"`
	Totals    [2]int       `json:"totals"` // at the end
	Sheet     []sheetRow   `json:"sheet"`
	Last      string       `json:"last"` // what the other did last
	Mine      string       `json:"mine"`
	Games     int          `json:"games"`
}

// open: both hands after a knock, mine first: the melds (the knocker's with the cards laid off), the rests.
type open struct {
	ByMe  bool              `json:"byMe"` // I knocked
	Gin   bool              `json:"gin"`
	Melds [2][][]cards.Card `json:"melds"`
	Dead  [2][]cards.Card   `json:"dead"`
	Laid  []cards.Card      `json:"laid"`
	Rest  [2]int            `json:"rest"`
}

// sheetRow: one hand on the sheet, from my side.
type sheetRow struct {
	Kind   string `json:"kind"`
	Who    string `json:"who"`   // "me", "them", "" for a void hand
	Knock  string `json:"knock"` // "me", "them", ""
	Points int    `json:"points"`
	Rest   [2]int `json:"rest"` // mine, theirs
}

func side(p, me int) string {
	switch p {
	case -1:
		return ""
	case me:
		return "me"
	}
	return "them"
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat >= g.Seats() {
		seat = 0
	}
	me, o := seat, 1-seat
	hand, melds := sortHand(g.Hands[me])
	// After a hand both seats tap Next: a seat that has not is the one to act (the bar's "to play" mark).
	myTurn := g.Turn == me || g.Step == stepScore && !g.Ready[me]
	v := view{
		Common: g.Common(seat, g.Over, g.Winner, myTurn, hand, len(g.Hands[o]), len(g.Stock)),
		Goal:   g.Goal, Step: g.Step, Top: []cards.Card{}, PileCount: len(g.Pile), Taken: append([]cards.Card{}, g.Taken...),
		StockOnly: g.StockOnly && g.Turn == me, Melds: [][]int{}, Rest: rest(g.Hands[me]), After: []int{}, Fits: [][]int{},
		Dealer: g.Dealer == me, Points: [2]int{g.Points[me], g.Points[o]}, Won: [2]int{g.Won[me], g.Won[o]},
		Sheet: []sheetRow{}, Last: g.Last[o], Mine: g.Last[me], Games: g.Games,
		Ready: g.Ready[me], TheyReady: g.Ready[o],
	}
	if g.Over {
		v.Totals = [2]int{g.Totals[me], g.Totals[o]}
	}
	at := 0
	for _, m := range melds {
		idx := []int{}
		for range m {
			idx = append(idx, at)
			at++
		}
		v.Melds = append(v.Melds, idx)
	}
	if len(g.Pile) > 0 {
		v.Top = append(v.Top, g.Pile[len(g.Pile)-1])
	}
	if g.Turn != me {
		v.Taken = []cards.Card{}
	}
	for _, x := range g.Sheet {
		r := sheetRow{Kind: x.Kind, Who: side(x.Winner, me), Knock: side(x.Knocker, me), Points: x.Points, Rest: [2]int{x.Rest[me], x.Rest[o]}}
		v.Sheet = append(v.Sheet, r)
	}
	if v.MyTurn {
		switch g.Step {
		case stepFirst:
			v.CanTake, v.CanPass = true, true
		case stepDraw:
			v.CanTake, v.CanDraw = !g.StockOnly, true
		case stepDiscard:
			for _, c := range hand {
				r := -1
				if !cards.Has(g.Taken, c) {
					left := append([]cards.Card{}, g.Hands[me]...)
					cards.Remove(&left, c)
					r = rest(left)
					v.CanKnock = v.CanKnock || r <= maxKnock
					v.CanGin = v.CanGin || r == 0
				}
				v.After = append(v.After, r)
			}
		}
	}
	if g.Knocker >= 0 {
		k := g.Knocker
		v.Shown = append([]cards.Card{}, g.Hands[o]...)
		v.Open = &open{ByMe: k == me, Gin: len(g.Dead[k]) == 0, Laid: append([]cards.Card{}, g.Laid...),
			Melds: [2][][]cards.Card{g.Melds[me], g.Melds[o]}, Dead: [2][]cards.Card{g.Dead[me], g.Dead[o]},
			Rest: [2]int{sum(g.Dead[me]), sum(g.Dead[o])}}
		if g.Step == stepLayoff && v.MyTurn {
			fits := g.layoffs()
			for _, c := range g.Dead[me] {
				v.Fits = append(v.Fits, append([]int{}, fits[c]...))
			}
		}
	}
	v.Status = g.status(me, v)
	return v
}

// status: one line of what to do now.
func (g *state) status(me int, v view) string {
	they := "The tablet"
	if g.Mode == cards.Linked {
		they = "The other player"
	}
	switch {
	case g.Over:
		if g.Winner == me {
			return "You reach " + itoa(g.Goal) + " first."
		}
		if g.Winner < 0 {
			return "The game ran long: a draw."
		}
		return they + " reaches " + itoa(g.Goal) + " first."
	case g.Step == stepScore && g.Ready[me]:
		return "Waiting for the other player to tap Next."
	case g.Step == stepScore:
		return "The hand is over. Tap Next for the next hand."
	case !v.MyTurn && g.Step == stepLayoff:
		return they + " lays off onto your melds."
	case !v.MyTurn:
		return they + " is playing."
	case g.Step == stepFirst:
		return "Take the open card, or pass."
	case g.Step == stepDraw && g.StockOnly:
		return "Both passed: draw from the stock."
	case g.Step == stepDraw:
		return "Draw from the stock or the pile."
	case g.Step == stepDiscard && v.CanGin:
		return "Lay a card on the pile, or go gin."
	case g.Step == stepDiscard && v.CanKnock:
		return "Lay a card on the pile, or knock."
	case g.Step == stepDiscard:
		return "Lay a card on the pile."
	}
	return "Lay off loose cards on the melds, then Done."
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// CheckView tests a view that came from a game room: every field in its range.
func CheckView(b json.RawMessage) error {
	var v view
	if err := cards.DecodeView(b, &v); err != nil {
		return err
	}
	if err := v.CheckCommon(levels); err != nil {
		return err
	}
	bad := errors.New("bad view")
	// Rest is the own hand's: eleven cards in the discard step, ten points each at most.
	if v.Goal != 50 && v.Goal != 100 && v.Goal != 150 || len(v.Top) > 1 || len(v.Taken) > 1 || v.PileCount < 0 ||
		v.PileCount > cards.Size || v.Rest < 0 || v.Rest > 10*(dealt+1) || len(v.Sheet) > maxHands || v.Games < 0 || v.Games > maxGames {
		return bad
	}
	switch v.Step {
	case stepFirst, stepDraw, stepDiscard, stepLayoff, stepScore:
	default:
		return bad
	}
	if cards.CheckList(v.Top, 1) != nil || cards.CheckList(v.Taken, 1) != nil || len(v.Hand) > dealt+1 ||
		len(v.After) != 0 && len(v.After) != len(v.Hand) || len(v.Melds) > 4 {
		return bad
	}
	for _, r := range v.After {
		if r < -1 || r > 100 {
			return bad
		}
	}
	for _, m := range v.Melds {
		if len(m) < 3 || cards.CheckIndexes(m, len(v.Hand)) != nil {
			return bad
		}
	}
	for p := range 2 {
		if v.Points[p] < 0 || v.Points[p] > 1_000_000 || v.Won[p] < 0 || v.Won[p] > maxHands || v.Totals[p] < 0 || v.Totals[p] > 10_000_000 {
			return bad
		}
	}
	for _, x := range v.Sheet {
		if !oneOf(x.Kind, kindKnock, kindGin, kindUnder, kindVoid) || !oneOf(x.Who, "me", "them", "") ||
			!oneOf(x.Knock, "me", "them", "") || x.Points < 0 || x.Points > 200 || x.Rest[0] < 0 || x.Rest[1] < 0 ||
			x.Rest[0] > 100 || x.Rest[1] > 100 {
			return bad
		}
	}
	if o := v.Open; o != nil {
		if cards.CheckList(o.Laid, dealt) != nil || o.Rest[0] < 0 || o.Rest[1] < 0 || o.Rest[0] > 100 || o.Rest[1] > 100 {
			return bad
		}
		for p := range 2 {
			if len(o.Melds[p]) > 4 || cards.CheckList(o.Dead[p], dealt) != nil {
				return bad
			}
			for _, m := range o.Melds[p] {
				if cards.CheckList(m, 13) != nil {
					return bad
				}
			}
		}
	}
	if len(v.Fits) > dealt {
		return bad
	}
	for _, f := range v.Fits {
		if len(f) > 4 || cards.CheckIndexes(f, 4) != nil {
			return bad
		}
	}
	for _, s := range []string{v.Last, v.Mine} {
		if len(s) > 80 || cards.CheckText(s) != nil {
			return bad
		}
	}
	return nil
}

func oneOf(s string, xs ...string) bool {
	for _, x := range xs {
		if s == x {
			return true
		}
	}
	return false
}
