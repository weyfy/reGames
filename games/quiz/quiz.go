// Package quiz is Quiz: a question and four answers, one of them right. The questions are places, elements,
// numbers and old books; the facts come from a pinned snapshot of Wikidata (CC0), each checked against a second
// source before it ships (source/, bank/). A round has ten questions a person. Alone the score is a record;
// against the tablet the tablet answers the same question after the person and is right only some of the time;
// two people on one tablet take turns, a question each; on two tablets both answer the same question, and the
// key shows when both have answered. Linked through the game room (room/), a seat never sees the right answer or
// the other's pick before both have picked.
package quiz

import (
	_ "embed"
	"encoding/json"
	"math/rand/v2"
	"slices"

	"gamespaper/kit"
)

//go:embed rules.md
var Rules string

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "quiz", Title: "Quiz",
		Blurb: "Four answers, one is right: places, elements, numbers, books.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTwo, kit.WayTablets}}
}

const (
	perPerson = 10 // questions a person answers in a round
	keepPast  = 5  // Again leaves out the facts of this many earlier rounds' questions
	levels    = 3
	// The picks in a save: a choice 0..3 in the shown order, or one of these.
	notYet = -1 // not picked yet, or the seat does not answer this question
	none   = -2 // two tablets: the others went on without this seat
)

// rightChance is the tablet's chance in percent of a right pick per strength (vs 1..3), for a question of bank
// level 1; each bank level above takes away ten points.
var rightChance = [levels]int{45, 65, 85}

type state struct {
	Mode   string     `json:"mode"`   // "alone", "tablet", "two" or "linked"
	Lang   string     `json:"lang"`   // "en" or "de": the language of the quiz text
	Level  int        `json:"level"`  // the question level 1..3
	Vs     int        `json:"vs"`     // the tablet's strength 1..3 against the tablet, else 0
	Seed   uint64     `json:"seed"`   // the shown orders of the choices and the tablet's picks come from it
	IDs    []string   `json:"ids"`    // the questions of this round, in order
	Number int        `json:"number"` // the question shown, 1..len(IDs)
	Picks  [][2]int   `json:"picks"`  // per question shown so far, each seat's pick (notYet, none or 0..3)
	Next   [2]bool    `json:"next"`   // two tablets: the seat has tapped Next under the key
	Score  [2]int     `json:"score"`  // right answers per seat up to the last key
	Phase  string     `json:"phase"`  // "ask", "key" or "end"
	Past   [][]string `json:"past"`   // the questions of up to five earlier rounds, the latest last
	Again  [2]bool    `json:"again"`  // two tablets: the seat wants another round
	// Stamps: two tablets, in the phase "meet" or "apart": the bank stamp each seat sent ("" not yet), else nil
	Stamps []string `json:"stamps,omitempty"`
	rnd    *rand.Rand
}

type options struct {
	Mode  string `json:"mode"`
	Lang  string `json:"lang"`
	Level int    `json:"level"`
	Vs    int    `json:"vs"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{Mode: "alone", Lang: "de", Level: 2} // German first, as the other word games
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if o.Mode == "tablet" && o.Vs == 0 {
		o.Mode = "alone" // "Against the tablet" with the first choice "Alone": the record game
	}
	if o.Mode != "tablet" {
		o.Vs = 0
	}
	g := &state{Mode: o.Mode, Lang: o.Lang, Level: o.Level, Vs: o.Vs, Past: [][]string{}, rnd: rnd}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	if g.Mode == "linked" {
		// two tablets: no round before both have sent the stamp of their bank (meet)
		g.Phase, g.Stamps = "meet", []string{"", ""}
		return g, nil
	}
	if err := g.begin(); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *state) checkSettings() error {
	switch {
	case g.Lang != "en" && g.Lang != "de":
		return kit.Errorf("the quiz is in English or German")
	case g.Level < 1 || g.Level > levels:
		return kit.Errorf("the level is 1, 2 or 3")
	case g.Mode == "tablet" && (g.Vs < 1 || g.Vs > levels):
		return kit.Errorf("the tablet's level is 1, 2 or 3")
	case g.Mode == "tablet":
	case g.Mode == "alone" || g.Mode == "two" || g.Mode == "linked":
		if g.Vs != 0 {
			return kit.Errorf("bad settings")
		}
	default:
		return kit.Errorf("the mode is alone, against the tablet, two on one tablet or two tablets")
	}
	return nil
}

// total is the number of questions in a round: ten a person; two on one tablet answer in turn.
func (g *state) total() int {
	if g.Mode == "two" {
		return 2 * perPerson
	}
	return perPerson
}

// begin starts a round with a new seed: the facts of the last rounds' questions are left out while enough remain.
func (g *state) begin() error {
	seed := g.rnd.Uint64()
	qs, _, err := draw(bank, g.Level, g.total(), seed, recentFacts(bank, g.Past))
	if err != nil {
		return err
	}
	g.Seed, g.IDs = seed, make([]string, len(qs))
	for i, q := range qs {
		g.IDs[i] = bank.all[q].ID
	}
	g.Number, g.Picks, g.Next, g.Score, g.Phase, g.Again = 1, [][2]int{{notYet, notYet}}, [2]bool{}, [2]int{}, "ask", [2]bool{}
	g.Stamps = nil
	return nil
}

// errApart is what both tablets say when their banks differ: no round starts.
const errApart = "Both tablets need the same version of Games for the quiz."

// meet takes a seat's bank stamp before the first round on two tablets: once both have sent this build's stamp
// the round starts; a stamp of another bank ends the game in the phase "apart", where both tablets say errApart.
func (g *state) meet(seat int, stamp string) error {
	if g.Stamps[seat] != "" {
		return kit.Errorf("Waiting for the other player.")
	}
	if stamp == "" {
		return kit.Errorf("unknown action")
	}
	g.Stamps[seat] = stamp
	switch {
	case stamp != bankStamp:
		g.Phase = "apart"
	case g.Stamps[1-seat] == bankStamp:
		return g.begin()
	}
	return nil
}

// answers says which seats answer question i (0-based): alone the person; against the tablet the person and
// the tablet (seat 1); two on one tablet the seat whose turn it is; two tablets both.
func (g *state) answers(i int) [2]bool {
	switch g.Mode {
	case "alone":
		return [2]bool{true, false}
	case "two":
		return [2]bool{i%2 == 0, i%2 == 1}
	}
	return [2]bool{true, true}
}

// order is the shown order of question i's choices: order[p] is the bank's choice at place p (0 is the right
// one). It comes from the seed and the question number, so both tablets show the same order.
// A save holds the place of a pick, not its words. After an update with a new bank a pick already made can
// show another wrong answer's words, once, in the round that was under the key (review BE, Low 4). The right
// answer, its place and the score stay. A save field for the shown words could not help saves made before it,
// so there is none.
func (g *state) order(i int) [4]int {
	var o [4]int
	copy(o[:], kit.Rand(g.Seed, 1<<32|uint64(i)).Perm(4))
	return o
}

// right is the place of the right answer in question i's shown order.
func (g *state) right(i int) int {
	o := g.order(i)
	return slices.Index(o[:], 0)
}

// question is the bank's question i of the round.
func (g *state) question(i int) question { return bank.all[bank.byID[g.IDs[i]]] }

// tabletPick is the tablet's pick for question i, from the seed: right with its chance, else one of the three
// wrong places evenly.
func (g *state) tabletPick(i int) int {
	r := kit.Rand(g.Seed, 2<<32|uint64(i))
	right := g.right(i)
	if r.IntN(100) < tabletChance(g.Vs, g.question(i).Level) {
		return right
	}
	w := r.IntN(3)
	if w >= right {
		w++
	}
	return w
}

// tabletChance is the tablet's chance in percent of a right pick; a row only for children counts as level 1.
func tabletChance(vs, level int) int { return rightChance[vs-1] - 10*(max(level, 1)-1) }

func (g *state) cur() int { return g.Number - 1 }

// settle shows the key once every seat that answers the question has picked: the scores count it, and after
// the last question the round ends.
func (g *state) settle() {
	i := g.cur()
	need := g.answers(i)
	for s := range 2 {
		if need[s] && g.Picks[i][s] == notYet {
			return
		}
	}
	r := g.right(i)
	for s := range 2 {
		if need[s] && g.Picks[i][s] == r {
			g.Score[s]++
		}
	}
	g.Phase = "key"
	if g.Number == len(g.IDs) {
		g.Phase = "end"
	}
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// Seats: two players on two tablets; else one device.
func (g *state) Seats() int {
	if g.Mode == "linked" {
		return 2
	}
	return 1
}

// Outcome tells whether the round is over and who won it (kit.Ender): more right answers wins, equal is a draw.
func (g *state) Outcome() (bool, int) {
	if g.Phase != "end" {
		return false, -1
	}
	if g.Mode == "alone" {
		return true, -1
	}
	return true, kit.Lead(g.Score[0], g.Score[1])
}

// Act on one tablet: two people at one tablet act for the seat whose question it is.
func (g *state) Act(raw json.RawMessage) error {
	if g.Mode == "two" && g.Phase == "ask" {
		return g.ActFor(g.cur()%2, raw)
	}
	return g.ActFor(0, raw)
}

type action struct {
	Pick  *int    `json:"pick"`
	Next  bool    `json:"next"`
	Goon  bool    `json:"goon"`
	Again bool    `json:"again"`
	Bank  *string `json:"bank"` // two tablets, before the first round: the stamp of the tablet's bank
}

func (g *state) ActFor(seat int, raw json.RawMessage) error {
	if seat < 0 || seat > 1 || seat >= g.Seats() && g.Mode != "two" {
		return kit.Errorf("no such seat")
	}
	var a action
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	n := 0
	for _, b := range []bool{a.Pick != nil, a.Next, a.Goon, a.Again, a.Bank != nil} {
		if b {
			n++
		}
	}
	if n != 1 {
		return kit.Errorf("unknown action")
	}
	switch {
	case g.Phase == "apart":
		return kit.Errorf(errApart)
	case g.Phase == "meet" && a.Bank == nil:
		return kit.Errorf("Waiting for the other player.")
	case g.Phase == "meet":
		return g.meet(seat, *a.Bank)
	case a.Bank != nil:
		return kit.Errorf("The round has started.")
	}
	if a.Again {
		return g.again(seat)
	}
	if g.Phase == "end" {
		return kit.Errorf("The round is over.")
	}
	i, o := g.cur(), 1-seat
	switch {
	case a.Pick != nil:
		switch {
		case g.Phase != "ask":
			return kit.Errorf("You have answered this one.")
		case !g.answers(i)[seat]:
			return kit.Errorf("This question is the other player's.")
		case g.Picks[i][seat] != notYet:
			return kit.Errorf("You have answered this one.")
		case *a.Pick < 0 || *a.Pick > 3:
			return kit.Errorf("Pick one of the four answers.")
		}
		g.Picks[i][seat] = *a.Pick
		if g.Mode == "tablet" {
			g.Picks[i][1] = g.tabletPick(i)
		}
		g.settle()
	case a.Next:
		if g.Phase != "key" {
			return kit.Errorf("The answer shows first.")
		}
		if g.Mode == "linked" {
			if g.Next[seat] {
				return kit.Errorf("Waiting for the other player.")
			}
			g.Next[seat] = true
			if !g.Next[o] && g.Picks[i][o] != none {
				return nil
			}
		}
		g.Number++
		g.Picks = append(g.Picks, [2]int{notYet, notYet})
		g.Next, g.Phase = [2]bool{}, "ask"
	case a.Goon:
		switch {
		case g.Mode != "linked":
			return kit.Errorf("Going on without the other player is for two tablets.")
		case g.Phase == "key" && g.Next[o]:
			return kit.Errorf("The other player is ready.")
		case g.Phase == "key":
			// Under the key the other has not tapped Next and is gone: going on counts as both Nexts.
			g.Number++
			g.Picks = append(g.Picks, [2]int{notYet, notYet})
			g.Next, g.Phase = [2]bool{}, "ask"
		case g.Picks[i][o] != notYet:
			return kit.Errorf("The other player has answered.")
		default:
			g.Picks[i][o] = none
			g.settle()
		}
	}
	return nil
}

// again starts a new round after the end; on two tablets once both want it. The questions of this round join
// the past ones; the facts of the last five are left out.
func (g *state) again(seat int) error {
	if g.Phase != "end" {
		return kit.Errorf("The round is still on.")
	}
	g.Again[seat] = true
	if g.Mode == "linked" && !(g.Again[0] && g.Again[1]) {
		return nil
	}
	g.Past = append(g.Past, g.IDs)
	if len(g.Past) > keepPast {
		g.Past = g.Past[len(g.Past)-keepPast:]
	}
	return g.begin()
}
