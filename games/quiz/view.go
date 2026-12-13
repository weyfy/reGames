package quiz

import "strconv"

// qview is the question as a seat sees it: the choices in the shown order, never which one is right.
type qview struct {
	ID      string    `json:"id"`
	Prompt  string    `json:"prompt"`
	Subject string    `json:"subject"` // "" for a kind whose prompt says it all (fraction, prime)
	Choices [4]string `json:"choices"`
}

// view is what one seat sees. Before every seat that answers has picked it holds neither the right place nor
// the other's pick; never the seed, the questions to come or the tablet's picks to come.
type view struct {
	Mode      string `json:"mode"` // "" alone, "tablet", "two" or "linked"
	Lang      string `json:"lang"`
	Level     int    `json:"level"`
	Vs        int    `json:"vs"`
	Seat      int    `json:"seat"`
	Number    int    `json:"number"`
	Total     int    `json:"total"`
	Scores    [2]int `json:"scores"` // per seat, up to the last key
	Question  qview  `json:"question"`
	Mine      int    `json:"mine"`      // my pick in the shown order, or -1; two on one tablet: the pick of the turn
	OtherDone bool   `json:"otherDone"` // two tablets: the other has picked
	Phase     string `json:"phase"`     // "ask", "key" or "end"
	Right     *int   `json:"right,omitempty"`
	Other     *int   `json:"other,omitempty"` // the other's pick (the tablet's against it), or -1
	Next      bool   `json:"next"`
	TheyNext  bool   `json:"theyNext"`
	Again     bool   `json:"again"`
	TheyAgain bool   `json:"theyAgain"`
	Result    string `json:"result"` // at the end: "win", "loss" or "draw" for this seat; alone ""
	Record    string `json:"record"` // the kind of the best score alone: language and level, "en2"
	// two tablets: the stamp of the room's bank (Stamp); the page shows errApart for another than its own
	Bank    string `json:"bank,omitempty"`
	Stamped bool   `json:"stamped,omitempty"` // two tablets, in the phase "meet": this seat has sent its stamp
}

func (g *state) View() any {
	if g.Mode == "two" {
		return g.ViewFor(g.cur() % 2)
	}
	return g.ViewFor(0)
}

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat > 1 {
		seat = 0
	}
	if g.Phase == "meet" || g.Phase == "apart" {
		return view{Mode: g.Mode, Lang: g.Lang, Level: g.Level, Seat: seat, Total: g.total(), Mine: notYet,
			Phase: g.Phase, Record: g.Lang + strconv.Itoa(g.Level), Bank: bankStamp,
			Stamped: g.Phase == "meet" && g.Stamps[seat] != ""}
	}
	o, i := 1-seat, g.cur()
	q := g.question(i)
	l := 0
	if g.Lang == "de" {
		l = 1
	}
	v := view{Mode: g.Mode, Lang: g.Lang, Level: g.Level, Vs: g.Vs, Seat: seat, Number: g.Number, Total: len(g.IDs),
		Scores: g.Score, Phase: g.Phase, Mine: pickView(g.Picks[i][seat]),
		Next: g.Next[seat], TheyNext: g.Next[o], Again: g.Again[seat], TheyAgain: g.Again[o],
		Question: qview{ID: q.ID, Prompt: Kinds[q.Kind].Prompt[l], Subject: q.Text[l][0]},
		Record:   g.Lang + strconv.Itoa(g.Level)}
	if g.Mode == "alone" {
		v.Mode = ""
	}
	for p, c := range g.order(i) {
		v.Question.Choices[p] = q.Text[l][1+c]
	}
	if g.Mode == "linked" {
		v.OtherDone = g.Picks[i][o] >= 0
		v.Bank = bankStamp
	}
	if g.Phase != "ask" {
		r, other := g.right(i), notYet
		if g.Mode == "tablet" || g.Mode == "linked" {
			other = pickView(g.Picks[i][o])
		}
		v.Right, v.Other = &r, &other
	}
	if g.Phase == "end" && g.Mode != "alone" {
		v.Result = map[int]string{-1: "draw", seat: "win", o: "loss"}[func() int { _, w := g.Outcome(); return w }()]
	}
	return v
}

// pickView shows a pick: a place 0..3, or -1 for none.
func pickView(p int) int {
	if p < 0 {
		return -1
	}
	return p
}
