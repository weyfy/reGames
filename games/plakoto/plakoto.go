// Package plakoto is plakoto for the Games app: the old Greek tables game on the backgammon board. There is no
// hitting: a man that lands on a single man of the other side pins it (engine.go holds the rules). Against
// the tablet at three levels (ai.go), two players at one tablet, or two tablets. The tablet rolls the dice.
package plakoto

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/duo"
	"gamespaper/kit/table"
)

// Def lists the game.
func Def() kit.Def {
	return duo.Def(kit.Def{ID: "plakoto", Title: "Plakoto", Blurb: "Tables without hitting: pin a lone man, trap the mother.",
		New: newGame, Load: load}, link)
}

const (
	levels = 3
	// maxLog is the most actions one game may hold; a game that reaches it ends as a draw.
	maxLog = 4000
	// thinkLimit is the time limit of the tablet's choice.
	thinkLimit = 3 * time.Second
)

type opts struct {
	Mode  string `json:"mode"`  // tablet | two
	Side  string `json:"side"`  // tablet mode: the player's side, w | b | random
	Level int    `json:"level"` // 1..3
}

// Log entries: a roll {0, a, b} or a step {1, from, to} in board points (white's numbering: white moves from
// 24 down to 1, black from 1 up to 24; 0 is off). Load plays the whole log again from the start by the rules,
// so only a game the rules allow loads.
const (
	logRoll = 0
	logStep = 1
)

// saved is the save file's state.
type saved struct {
	Mode   string   `json:"mode"`
	Human  string   `json:"human"`
	Level  int      `json:"level"`
	Log    [][3]int `json:"log"`
	Won    int      `json:"won"`    // once over: 0 white, 1 black, -1 a draw
	Count  int      `json:"count"`  // once won: 1 a single game, 2 a double one
	Reason string   `json:"reason"` // "" while the game goes on; off, mother, away, mothers, long, resign
}

// now is the state the log leads to.
type now struct {
	b      Pos      // the board seen from white
	turn   int      // 0 white, 1 black
	dice   []int8   // this turn's roll; empty before it
	left   []int8   // the dice still to play
	done   [][2]int // this turn's steps so far, board points
	last   [][2]int // the steps of the last finished turn
	lastBy int
	pins   int // men pinned this turn
	text   string
}

type game struct {
	saved
	now
	marks []bool // marks[k]: after the first k log entries a person moves a man (undo goes back to such a place)
	rnd   *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := opts{Mode: "tablet", Side: "w", Level: 2}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if o.Side == "random" {
		o.Side = []string{"w", "b"}[rnd.IntN(2)]
	}
	g := &game{saved: saved{Mode: o.Mode, Human: o.Side, Level: o.Level}, rnd: rnd}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	if err := g.replay(); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *game) checkSettings() error {
	if g.Mode != "tablet" && g.Mode != "two" {
		return kit.Errorf("unknown mode")
	}
	if g.Mode == "two" {
		g.Human = ""
		if g.Level == 0 {
			g.Level = 2
		}
	} else if g.Human != "w" && g.Human != "b" {
		return kit.Errorf("unknown side")
	}
	if g.Level < 1 || g.Level > levels {
		return kit.Errorf("level out of range")
	}
	return nil
}

func load(data []byte) (kit.Game, error) {
	g := &game{}
	if err := kit.Decode(data, &g.saved); err != nil {
		return nil, err
	}
	// The log's entries are read into three numbers; a longer or shorter entry is refused, not cut.
	var shape struct {
		Log [][]json.RawMessage `json:"log"`
	}
	if err := json.Unmarshal(data, &shape); err != nil {
		return nil, kit.Errorf("bad log")
	}
	for _, e := range shape.Log {
		if len(e) != 3 {
			return nil, kit.Errorf("bad log")
		}
	}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	won, count, reason := g.Won, g.Count, g.Reason
	g.Won, g.Count, g.Reason = 0, 0, ""
	if err := g.replay(); err != nil {
		return nil, err
	}
	switch {
	case g.Reason != "":
		if won != g.Won || count != g.Count || reason != g.Reason {
			return nil, kit.Errorf("saved result does not fit")
		}
	case reason == "resign": // an end the rules do not see
		if won != 0 && won != 1 || count != 1 {
			return nil, kit.Errorf("saved result does not fit")
		}
		g.Won, g.Count, g.Reason = won, count, reason
		g.text = g.endText()
	case reason != "" || won != 0 || count != 0:
		return nil, kit.Errorf("saved result does not fit")
	}
	g.rnd = table.Reseed(len(g.Log))
	return g, nil
}

// replay plays the log from the start; it refuses a step the rules do not allow and anything after the end.
func (g *game) replay() error {
	if len(g.Log) > maxLog {
		return kit.Errorf("game too long")
	}
	log := g.Log
	g.Log = [][3]int{}
	g.now = now{b: Start(), lastBy: -1, dice: []int8{}, left: []int8{}, done: [][2]int{}, last: [][2]int{}}
	g.text = "White begins."
	g.marks = []bool{false}
	for _, e := range log {
		if err := g.do(e); err != nil {
			return err
		}
	}
	return nil
}

func (g *game) over() bool { return g.Reason != "" }

// mover is the board seen from the side to move.
func (g *game) mover() Pos {
	if g.turn == 1 {
		return g.b.Flip()
	}
	return g.b
}

func (g *game) setMover(p Pos) {
	if g.turn == 1 {
		p = p.Flip()
	}
	g.b = p
}

// spot turns side s's own point (1..24) into the board point and back; 0 (off) stays.
func spot(s, i int) int {
	if s == 1 && i >= 1 && i <= 24 {
		return 25 - i
	}
	return i
}

// person tells whether a person plays side s.
func (g *game) person(s int) bool {
	return g.Mode == "two" || (s == 0) == (g.Human == "w")
}

var names = [2]string{"White", "Black"}

// do plays one log entry by the rules.
func (g *game) do(e [3]int) error {
	if g.over() {
		return kit.Errorf("The game is over.")
	}
	if len(g.Log) >= maxLog {
		return kit.Errorf("game too long")
	}
	switch e[0] {
	case logRoll:
		if len(g.dice) != 0 {
			return kit.Errorf("Move the men first.")
		}
		if e[1] < 1 || e[1] > 6 || e[2] < 1 || e[2] > 6 {
			return kit.Errorf("bad dice")
		}
		g.Log = append(g.Log, e)
		g.dice = []int8{int8(e[1]), int8(e[2])}
		g.left = Turn(int8(e[1]), int8(e[2]))
		g.done = [][2]int{}
		if len(g.mover().Steps(g.left)) == 0 {
			g.endTurn()
		} else {
			g.text = fmt.Sprintf("%s rolled %d and %d.", names[g.turn], e[1], e[2])
		}
	case logStep:
		if len(g.left) == 0 {
			return kit.Errorf("Roll first.")
		}
		if e[1] < 1 || e[1] > 24 || e[2] < 0 || e[2] > 24 {
			return kit.Errorf("bad move")
		}
		from, to := int8(spot(g.turn, e[1])), int8(spot(g.turn, e[2]))
		p := g.mover()
		waited := p.MotherWaits() // a mother lay pinned before this step and the game went on
		var pick *Step
		for _, s := range p.Steps(g.left) {
			if s.From == from && s.To == to && (pick == nil || s.Die < pick.Die) {
				pick = &s
			}
		}
		if pick == nil {
			return kit.Errorf("That move is not allowed.")
		}
		g.Log = append(g.Log, e)
		if p.Apply(*pick) {
			g.pins++
		}
		g.setMover(p)
		g.left = without(g.left, pick.Die)
		g.done = append(g.done, [2]int{e[1], e[2]})
		if out, count := p.End(); out != Going {
			g.finish(out, count, p, waited)
		} else if len(p.Steps(g.left)) == 0 {
			g.endTurn()
		} else {
			g.text = fmt.Sprintf("%s rolled %d and %d.", names[g.turn], g.dice[0], g.dice[1])
		}
	default:
		return kit.Errorf("bad log")
	}
	if !g.over() && len(g.Log) >= maxLog {
		g.Won, g.Count, g.Reason = -1, 0, "long"
		g.text = "Draw: the game ran too long."
	}
	g.marks = append(g.marks, !g.over() && len(g.left) > 0 && g.person(g.turn))
	return nil
}

// played is the text of the turn just played.
func (g *game) played() string {
	me := names[g.turn]
	switch {
	case len(g.done) == 0:
		return fmt.Sprintf("%s rolled %d and %d: no move.", me, g.dice[0], g.dice[1])
	case g.pins > 0:
		return fmt.Sprintf("%s played %d and %d and pinned.", me, g.dice[0], g.dice[1])
	}
	return fmt.Sprintf("%s played %d and %d.", me, g.dice[0], g.dice[1])
}

// endTurn closes the turn: the next side rolls.
func (g *game) endTurn() {
	text := g.played()
	g.last, g.lastBy = g.done, g.turn
	g.done, g.left, g.dice, g.pins = [][2]int{}, []int8{}, []int8{}, 0
	g.turn = 1 - g.turn
	g.text = text + " Now " + names[g.turn] + "."
}

// finish ends the game on an end of the rules, seen from the side that just moved (p is its view). waited: a
// mother lay pinned before the step and play went on; then the end is "away", the pinning side's last man has
// left its first point.
func (g *game) finish(out, count int, p Pos, waited bool) {
	text := g.played()
	g.last, g.lastBy = g.done, g.turn
	g.done, g.left, g.dice, g.pins = [][2]int{}, []int8{}, []int8{}, 0
	me, them := g.turn, 1-g.turn
	switch out {
	case BothMum:
		g.Won, g.Count, g.Reason = -1, 0, "mothers"
	case IWin:
		g.Won, g.Count = me, count
	case ILose:
		g.Won, g.Count = them, count
	}
	if out != BothMum {
		g.Reason = "off"
		if p.MyMother() || p.OpMother() {
			g.Reason = "mother"
			if waited {
				g.Reason = "away"
			}
		}
	}
	g.text = text + " " + g.endText()
}

// endText says who won and why.
func (g *game) endText() string {
	w := ""
	if g.Won >= 0 {
		w = names[g.Won]
	}
	l := ""
	if g.Won >= 0 {
		l = names[1-g.Won]
	}
	switch g.Reason {
	case "mothers":
		return "Draw: both mothers are pinned."
	case "long":
		return "Draw: the game ran too long."
	case "resign":
		return l + " resigned. " + w + " wins."
	case "mother":
		return w + " wins twice: " + l + "'s mother is pinned."
	case "away":
		return w + " wins twice: " + l + "'s mother is still pinned and " + w + "'s last man has left its first point."
	case "off":
		if g.Count == 2 {
			return w + " wins twice: " + l + " bore off no man."
		}
		return w + " wins: all men borne off."
	}
	return ""
}

type action struct {
	Roll   bool  `json:"roll,omitempty"`
	Move   []int `json:"move,omitempty"` // from, to: board points 1..24, 0 off
	Undo   bool  `json:"undo,omitempty"`
	Resign bool  `json:"resign,omitempty"`
}

func (g *game) Act(raw json.RawMessage) error {
	var a action
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	switch {
	case a.Undo:
		return g.undo()
	case g.over():
		return kit.Errorf("The game is over.")
	case a.Roll:
		if !g.person(g.turn) {
			return kit.Errorf("The tablet is to move.")
		}
		if len(g.dice) != 0 {
			return kit.Errorf("Move the men first.")
		}
		return g.do([3]int{logRoll, table.Roll(g.rnd), table.Roll(g.rnd)})
	case a.Move != nil:
		if !g.person(g.turn) {
			return kit.Errorf("The tablet is to move.")
		}
		if len(a.Move) != 2 {
			return kit.Errorf("bad move")
		}
		return g.do([3]int{logStep, a.Move[0], a.Move[1]})
	case a.Resign:
		loser := g.turn
		if g.Mode == "tablet" {
			loser = map[string]int{"w": 0, "b": 1}[g.Human]
		}
		g.Won, g.Count, g.Reason = 1-loser, 1, "resign"
		g.text = g.endText()
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

// undo goes back to the last place before now where a person moved a man: it takes back at least one step.
func (g *game) undo() error {
	k := g.undoTo()
	if k < 0 {
		return kit.Errorf("Nothing to undo.")
	}
	g.Log = g.Log[:k]
	g.Won, g.Count, g.Reason = 0, 0, ""
	return g.replay()
}

func (g *game) undoTo() int {
	for k := len(g.Log) - 1; k >= 0; k-- {
		if g.marks[k] {
			return k
		}
	}
	return -1
}

func (g *game) Save() ([]byte, error) { return json.Marshal(g.saved) }

// Think: the tablet rolls when it is its turn, and then plays its whole roll at once, each after a pause the
// people can follow. The choice has a time limit and stops when the player leaves the game.
func (g *game) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.over() || g.person(g.turn) {
		return nil
	}
	n := len(g.Log)
	if len(g.dice) == 0 {
		return func(ctx context.Context) func() {
			if !table.Wait(ctx) {
				return nil
			}
			return func() {
				if len(g.Log) == n && !g.over() && len(g.dice) == 0 {
					g.do([3]int{logRoll, table.Roll(g.rnd), table.Roll(g.rnd)})
				}
			}
		}
	}
	p, left, level, turn := g.mover(), append([]int8{}, g.left...), g.Level, g.turn
	rnd := rand.New(rand.NewPCG(g.rnd.Uint64(), g.rnd.Uint64()))
	return func(ctx context.Context) func() {
		if !table.Wait(ctx) {
			return nil
		}
		tctx, cancel := context.WithTimeout(ctx, thinkLimit)
		play := Choose(tctx, p, left, level, rnd)
		cancel()
		if ctx.Err() != nil {
			return nil
		}
		return func() {
			if len(g.Log) != n || g.over() {
				return
			}
			for _, s := range play.Steps {
				if g.over() || g.turn != turn || len(g.left) == 0 {
					break
				}
				if g.do([3]int{logStep, spot(turn, int(s.From)), spot(turn, int(s.To))}) != nil {
					break
				}
			}
		}
	}
}

type sideView struct {
	Off    int  `json:"off"`
	Pips   int  `json:"pips"`
	Start  int  `json:"start"`  // men still on the side's first point
	Pinned int  `json:"pinned"` // men of the side pinned now
	Mother bool `json:"mother"` // the side's mother stands alone on its first point
	// MotherPinned: the side's mother lies pinned and the game goes on, because the pinning side still has a man
	// on its own first point.
	MotherPinned bool `json:"motherPinned"`
}

type pointView struct {
	N   int `json:"n"`   // men of the side on top
	Who int `json:"who"` // that side, or -1
	Pin int `json:"pin"` // the side of the man pinned underneath, or -1
}

type view struct {
	Sides   [2]sideView `json:"sides"`
	Points  []pointView `json:"points"` // board points 1..24 at 0..23
	Turn    int         `json:"turn"`
	Mode    string      `json:"mode"`
	Human   string      `json:"human"`
	Level   int         `json:"level"`
	Faces   []int       `json:"faces"` // the dice of this turn: two, or four for a double
	Used    []bool      `json:"used"`  // which of them are played
	Roll    bool        `json:"roll"`  // a person taps the roll now
	Moves   [][2]int    `json:"moves"` // the legal steps of a person now: from, to (board points, 0 off)
	Last    [][2]int    `json:"last"`  // this turn's steps, or else the last turn's
	LastBy  int         `json:"lastBy"`
	Status  string      `json:"status"`
	Prompt  string      `json:"prompt"`
	Over    bool        `json:"over"`
	Won     int         `json:"won"`
	Count   int         `json:"count"`
	Reason  string      `json:"reason"`
	CanUndo bool        `json:"canUndo"`
	Waits   string      `json:"waits"` // while a pinned mother has not yet ended the game: what ends it
}

func (g *game) View() any {
	v := view{Turn: g.turn, Mode: g.Mode, Human: g.Human, Level: g.Level, Status: g.text, Over: g.over(),
		Won: g.Won, Count: g.Count, Reason: g.Reason, CanUndo: g.undoTo() >= 0,
		Faces: []int{}, Used: []bool{}, Moves: [][2]int{}, Last: [][2]int{}}
	for s := 0; s < 2; s++ {
		q := g.b
		if s == 1 {
			q = q.Flip()
		}
		sv := sideView{Off: int(q.Me[0]), Pips: q.Pips(), Start: int(q.Me[24]), Mother: q.Me[24] == 1,
			MotherPinned: !v.Over && q.MyMother() && q.MotherWaits()}
		for i := 1; i <= 24; i++ {
			if q.Pin[i] == PinMe {
				sv.Pinned++
			}
		}
		v.Sides[s] = sv
		if sv.MotherPinned {
			w, l := names[1-s], names[s]
			// At most 20 words a sentence, plain enough for a child (review AB, N5).
			v.Waits = l + "'s mother is pinned. " + w + " wins twice when " + w + "'s last man leaves its first point. If " +
				w + "'s mother is pinned too, it is a draw."
		}
	}
	for b := 1; b <= 24; b++ {
		pt := pointView{Who: -1, Pin: -1}
		w, k := int(g.b.Me[b]), int(g.b.Op[b])
		switch g.b.Pin[b] {
		case PinOp: // a black man under white
			pt = pointView{N: w, Who: 0, Pin: 1}
		case PinMe: // a white man under black
			pt = pointView{N: k, Who: 1, Pin: 0}
		default:
			if w > 0 {
				pt = pointView{N: w, Who: 0, Pin: -1}
			} else if k > 0 {
				pt = pointView{N: k, Who: 1, Pin: -1}
			}
		}
		v.Points = append(v.Points, pt)
	}
	if len(g.dice) == 2 {
		for _, f := range Turn(g.dice[0], g.dice[1]) {
			v.Faces = append(v.Faces, int(f))
		}
		rest := append([]int8{}, g.left...)
		for _, f := range v.Faces {
			k := -1
			for i, x := range rest {
				if int(x) == f {
					k = i
					break
				}
			}
			v.Used = append(v.Used, k < 0)
			if k >= 0 {
				rest = append(rest[:k], rest[k+1:]...)
			}
		}
	}
	v.Last, v.LastBy = g.done, g.turn
	if len(g.done) == 0 {
		v.Last, v.LastBy = g.last, g.lastBy
	}
	if v.Last == nil {
		v.Last = [][2]int{}
	}
	me := names[g.turn]
	mine := !v.Over && g.person(g.turn)
	v.Roll = mine && len(g.dice) == 0
	if mine && len(g.left) > 0 {
		for _, s := range g.mover().Steps(g.left) {
			m := [2]int{spot(g.turn, int(s.From)), spot(g.turn, int(s.To))}
			seen := false
			for _, x := range v.Moves {
				seen = seen || x == m
			}
			if !seen {
				v.Moves = append(v.Moves, m)
			}
		}
	}
	switch {
	case v.Over:
		v.Prompt = g.endText()
	case !mine && len(g.dice) == 0:
		v.Prompt = me + " (tablet) rolls."
	case !mine:
		v.Prompt = me + " (tablet) moves."
	case len(g.dice) == 0:
		v.Prompt = me + ": tap Roll."
	default:
		v.Prompt = "Tap a ringed man, then a ring where it goes."
	}
	return v
}

// link: the game on two devices through the game room (kit/duo). White is side 0 and moves first. Each seat
// rolls and moves on its own turn; a player may resign on their own turn. There is no undo on two devices.
var link = duo.Entry{
	Two: func(opts json.RawMessage) (json.RawMessage, error) {
		var o struct {
			Mode string `json:"mode"`
		}
		if err := kit.Decode(opts, &o); err != nil || o.Mode != "linked" {
			return nil, kit.Errorf("bad options")
		}
		return json.RawMessage(`{"mode":"two"}`), nil
	},
	Turn: func(g kit.Game) int {
		s := g.(*game)
		if s.over() {
			return -1
		}
		return s.turn
	},
	Winner: func(g kit.Game) int {
		s := g.(*game)
		if !s.over() {
			return -1
		}
		return s.Won
	},
	Acts: []string{"roll", "move", "resign"},
}
