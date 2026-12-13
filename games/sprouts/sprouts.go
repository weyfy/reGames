// Package sprouts is Sprouts, a drawing game for two: from a few dots, the players in turn draw a line from a
// dot to a dot (or back to the same dot) and set a new dot on it. A line never crosses a line or passes through
// a dot, and no dot has more than three line ends. Who draws the last line wins. Two people at one tablet,
// against the tablet, or on two tablets through the game room (kit/duo). Own code.
//
// The paper is a grid of whole numbers (judge.go); a hand's line is thinned (thin.go) and judged; regions.go
// knows by the faces of the drawing whether a move is left, maker.go whether a line still fits.
//
// When the maker finds no line (NoRoom), it may have missed one: on a person's turn the game goes on at the
// tight distances, and the person draws a line or calls a draw. At one tablet and against the tablet the call
// ends the game as a draw. On two tablets the other player agrees or says a line fits; one call a turn: after
// "A line fits" the caller draws a line, or asks to be shown it: then the other player draws this turn's line
// for the caller, or agrees to a draw. On the tablet's own turn it tries harder (player.go, rescue); only when
// that finds no line either is the game a draw.
package sprouts

import (
	"context"
	_ "embed"
	"encoding/json"
	"math/rand/v2"
	"slices"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/cards"
	"gamespaper/kit/duo"
)

// Def lists the game.
func Def() kit.Def {
	return duo.Def(kit.Def{ID: "sprouts", Title: "Sprouts",
		Blurb: "Draw lines from dot to dot, never across. The last line wins.",
		New:   newGame, Load: load}, link)
}

// Rules is the text of rules.md, for the room's browser page.
//
//go:embed rules.md
var Rules string

// Limits of a game.
const (
	MinDots, MaxDots = 2, 5
	Levels           = 3
)

// Pause: the least time the tablet's line takes on the screen.
var Pause = cards.Pause

// kept is a line of the save: its chain as x, y pairs, the vertex of its new dot, and whether it was judged
// at the tight distances (Floor).
type kept struct {
	P []int `json:"p"`
	K int   `json:"k"`
	T bool  `json:"t,omitempty"`
}

type state struct {
	Mode   string `json:"mode"`             // "tablet" or "two"
	Level  int    `json:"level"`            // 1..Levels, only for "tablet"
	Human  int    `json:"human"`            // 1 or 2: the player's side against the tablet (1 draws first)
	Dots   int    `json:"dots"`             // the dots at the start
	Lines  []kept `json:"lines"`            // the lines, in order
	Draft  []int  `json:"draft"`            // the raw points (x, y) of the hand's line on its way
	Pieces int    `json:"pieces"`           // its pieces so far
	Pend   *kept  `json:"pend"`             // a judged line that waits for its new dot (K: where the dot is now)
	Note   string `json:"note"`             // why the last hand's line went away, or the answer to a call
	Linked bool   `json:"linked,omitempty"` // on two tablets (mode "two"): a call for a draw waits for an answer
	Call   bool   `json:"call,omitempty"`   // the side to move called a draw; the other side answers (Linked)
	Agreed bool   `json:"agreed,omitempty"` // the game ended as a draw by a call
	Fits   bool   `json:"fits,omitempty"`   // (Linked) the call of this turn was answered "A line fits": no second call
	Show   bool   `json:"show,omitempty"`   // then the caller asked to see it: the other side draws this turn's line
	Stuck  bool   `json:"stuck,omitempty"`  // against the tablet: on its turn it found no line, trying hard: a draw

	p     *pos
	st    int   // status of p (maker.go)
	ds    Dists // the distances that hold for the next line
	pend  line  // Pend, judged
	spots []int // where Pend's new dot may sit
	rnd   *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode   string `json:"mode"`
		Level  int    `json:"level"`
		Human  int    `json:"human"`
		Dots   int    `json:"dots"`
		Linked bool   `json:"linked"`
	}{Mode: "tablet", Level: 2, Human: 1, Dots: 3}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Mode: o.Mode, Level: o.Level, Human: o.Human, Dots: o.Dots, Linked: o.Linked, Lines: []kept{},
		Draft: []int{}, rnd: rnd}
	if err := g.check(); err != nil {
		return nil, err
	}
	g.p = start(g.Dots)
	g.settle()
	return g, nil
}

func (g *state) check() error {
	if (g.Mode != "tablet" && g.Mode != "two") || g.Level < 1 || g.Level > Levels || (g.Human != 1 && g.Human != 2) ||
		g.Dots < MinDots || g.Dots > MaxDots || (g.Linked && g.Mode != "two") {
		return kit.Errorf("bad settings")
	}
	return nil
}

// maxLines: a game of n dots ends after 3n-1 lines at most (each line uses up one free end for good).
func maxLines(n int) int { return 3*n - 1 }

// points: the x, y pairs of a save as points on the paper, or false.
func points(xy []int, most int) ([]pt, bool) {
	if len(xy)%2 != 0 || len(xy) > 2*most {
		return nil, false
	}
	out := make([]pt, len(xy)/2)
	for i := range out {
		x, y := xy[2*i], xy[2*i+1]
		if x < 0 || y < 0 || x > Grid || y > Grid {
			return nil, false
		}
		out[i] = pt{x, y}
	}
	return out, true
}

func flat(ps []pt) []int {
	out := make([]int, 0, 2*len(ps))
	for _, q := range ps {
		out = append(out, q.X, q.Y)
	}
	return out
}

// dotAt: the dot exactly at q, or -1.
func (p *pos) dotAt(q pt) int {
	return slices.Index(p.dots, q)
}

// chain: a saved line as a line of p (not judged), or false.
func (p *pos) chain(k kept) (line, bool) {
	P, ok := points(k.P, MaxPts)
	if !ok || len(P) < 2 {
		return line{}, false
	}
	a, b := p.dotAt(P[0]), p.dotAt(P[len(P)-1])
	if a < 0 || b < 0 {
		return line{}, false
	}
	return line{P: P, A: a, B: b, K: k.K}, true
}

// load reads a save. It trusts nothing: every line is judged again from the first one, at the distances that
// held then. A line marked tight was judged at Floor: the drawing before it must be tight or without room
// (status, which costs a search: only for those lines and once at the end, and memoised by the drawing, so a
// pen piece on two tablets costs no search). A line after no room is a person's line (the maker may miss a
// line; see the top of the file).
func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.check(); err != nil {
		return nil, err
	}
	if g.Lines == nil || g.Draft == nil {
		return nil, kit.Errorf("bad save")
	}
	if len(g.Lines) > maxLines(g.Dots) {
		return nil, kit.Errorf("too many lines")
	}
	p := start(g.Dots)
	for _, k := range g.Lines {
		l, ok := p.chain(k)
		if !ok || k.K < 1 {
			return nil, kit.Errorf("bad line")
		}
		if !p.moves(p.topo()) {
			return nil, kit.Errorf("a line after the end")
		}
		ds := Normal
		if k.T {
			st, _ := p.statusMemo()
			if st != Tight && st != NoRoom {
				return nil, kit.Errorf("a tight line on open paper")
			}
			ds = Floor
		}
		if r := p.judge(&l, ds); r != "" {
			return nil, kit.Errorf("a line the judge refuses")
		}
		p.add(l)
	}
	g.p = p
	g.st, g.ds = p.statusMemo()
	if g.Call && (!g.Linked || g.st != NoRoom || g.Agreed) || g.Agreed && (g.st != NoRoom || !g.humanToMove()) {
		return nil, kit.Errorf("bad call")
	}
	if g.Fits && (!g.Linked || g.st != NoRoom || g.Call || g.Agreed) || g.Show && !g.Fits {
		return nil, kit.Errorf("bad call")
	}
	// Stuck: the tablet's last tries found no line on its turn. That is at no room, or where the status found room
	// but the tablet's play found no line either (move): then the maker's first line, play's last resort, is not
	// there, which load sees again.
	if g.Stuck && (g.Mode != "tablet" || g.st == Done || g.humanToMove() || g.Agreed || g.st != NoRoom && g.p.hasLine(g.ds)) {
		return nil, kit.Errorf("bad draw")
	}
	if g.over() && (g.Pend != nil || len(g.Draft) > 0) {
		return nil, kit.Errorf("a line after the end")
	}
	if g.Call && (g.Pend != nil || len(g.Draft) > 0) {
		return nil, kit.Errorf("bad call")
	}
	if _, ok := points(g.Draft, MaxRaw); !ok || g.Pieces < 0 || g.Pieces > MaxPieces || (g.Pieces == 0) != (len(g.Draft) == 0) {
		return nil, kit.Errorf("bad draft")
	}
	if g.Pend != nil {
		l, ok := g.p.chain(*g.Pend)
		if !ok || len(g.Draft) > 0 || g.Pend.T != (g.ds == Floor) {
			return nil, kit.Errorf("bad line")
		}
		k := l.K
		l.K = 0
		if r := g.p.judge(&l, g.ds); r != "" {
			return nil, kit.Errorf("a line the judge refuses")
		}
		g.pend, g.spots = l, g.p.spots(&l, g.ds)
		if !slices.Contains(g.spots, k) {
			return nil, kit.Errorf("bad dot")
		}
		g.pend.K = k
	}
	if g.Note != "" && !slices.Contains(Notes, g.Note) {
		return nil, kit.Errorf("bad note")
	}
	if g.Note == nFits && !g.Fits {
		// The answer's sentence stands only while the answer does: nobody said it otherwise.
		return nil, kit.Errorf("bad note")
	}
	g.rnd = kit.Rand(uint64(len(g.Lines)), uint64(time.Now().UnixNano()))
	return g, nil
}

// hasLine: the maker finds a line with the distances ds (someLine, play's last resort).
func (p *pos) hasLine(ds Dists) bool {
	_, ok := p.someLine(p.topo(), ds)
	return ok
}

// settle works out the status of the drawing.
func (g *state) settle() { g.st, g.ds = g.p.statusMemo() }

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// over: no move is left, a call for a draw ended the game, or the tablet found no line on its turn (Stuck).
func (g *state) over() bool { return g.st == Done || g.Agreed || g.Stuck }

// canCall: the side to move may call a draw now: one call a turn.
func (g *state) canCall() bool {
	return !g.over() && g.st == NoRoom && g.humanToMove() && !g.Call && !g.Fits && g.Pend == nil
}

// turn: the side that draws now, 0 (it drew first) or 1.
func (g *state) turn() int { return len(g.Lines) % 2 }

// winner: the side that drew the last line, -1 while the game runs or after a draw.
func (g *state) winner() int {
	if g.st != Done || len(g.Lines) == 0 {
		return -1
	}
	return (len(g.Lines) - 1) % 2
}

func (g *state) humanToMove() bool { return g.Mode == "two" || g.turn()+1 == g.Human }

// Act: {"pen":[x,y,…]} a piece of the hand's line (at most MaxPiece points), with "start":true on the first
// piece of a stroke (an unfinished line left before goes); {"lift":true} the hand is up: the judge decides;
// {"done":[x,y]} the new dot sits there, on a spot of the judged line; {"draw":true} call a draw (canCall);
// {"agree":true} or {"fits":true} the other side's answer to a call on two tablets; after "A line fits"
// {"show":true}: the caller asks to see the line (the other side then draws it, or agrees); {"undo":true}.
func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Pen   []int `json:"pen"`
		Start bool  `json:"start"`
		Lift  bool  `json:"lift"`
		Done  []int `json:"done"`
		Draw  bool  `json:"draw"`
		Agree bool  `json:"agree"`
		Fits  bool  `json:"fits"`
		Show  bool  `json:"show"`
		Undo  bool  `json:"undo"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	n := 0
	for _, b := range []bool{a.Pen != nil, a.Lift, a.Done != nil, a.Draw, a.Agree, a.Fits, a.Show, a.Undo} {
		if b {
			n++
		}
	}
	if n != 1 || (a.Start && a.Pen == nil) {
		return kit.Errorf("unknown action")
	}
	if a.Undo {
		return g.undo()
	}
	if g.over() {
		return kit.Errorf("the game is over")
	}
	if !g.humanToMove() {
		return kit.Errorf("wait for the tablet")
	}
	if a.Agree && g.Show {
		// Asked to show the line, the other side agrees to a draw instead; its line on the way goes.
		g.Fits, g.Show, g.Agreed = false, false, true
		g.Draft, g.Pieces, g.Note = []int{}, 0, ""
		g.Pend, g.pend, g.spots = nil, line{}, nil
		return nil
	}
	if a.Agree || a.Fits {
		if !g.Call {
			return kit.Errorf("no draw was called")
		}
		g.Call, g.Agreed = false, a.Agree
		if a.Fits {
			g.Note, g.Fits = nFits, true
		}
		return nil
	}
	// While a call or an ask waits, the side to act is the one who answers (duo.go): the refusal speaks to it.
	if g.Call {
		return kit.Errorf("agree, or say a line fits")
	}
	if g.Show && (a.Draw || a.Show) {
		return kit.Errorf("draw the line, or agree to a draw")
	}
	switch {
	case a.Draw && g.Fits:
		return kit.Errorf(nOneCall)
	case a.Show:
		switch {
		case !g.Fits:
			return kit.Errorf("nobody says a line fits")
		case g.Pend != nil:
			return kit.Errorf("set the new dot first")
		}
		g.Show = true
		g.Draft, g.Pieces, g.Note = []int{}, 0, ""
	case a.Draw:
		if !g.canCall() {
			return kit.Errorf("the tablet still finds a line")
		}
		g.Draft, g.Pieces, g.Note = []int{}, 0, ""
		if g.Linked {
			g.Call = true
		} else {
			g.Agreed = true
		}
	case a.Pen != nil:
		if g.Pend != nil {
			return kit.Errorf("set the new dot first")
		}
		q, ok := points(a.Pen, MaxPiece)
		if !ok || len(q) == 0 {
			return kit.Errorf("bad piece")
		}
		if a.Start {
			g.Draft, g.Pieces = []int{}, 0
		}
		if g.Pieces >= MaxPieces || len(g.Draft)/2+len(q) > MaxRaw {
			return kit.Errorf("the line is too long")
		}
		g.Draft = append(g.Draft, a.Pen...)
		g.Pieces++
		g.Note = ""
	case a.Lift:
		if len(g.Draft) == 0 {
			return kit.Errorf("draw a line first")
		}
		raw, _ := points(g.Draft, MaxRaw)
		g.Draft, g.Pieces = []int{}, 0
		l, sp, r := g.p.lift(raw, g.ds)
		if r != "" {
			g.Note = r
			return nil
		}
		l.K = middle(sp, len(l.P))
		g.pend, g.spots, g.Note = l, sp, ""
		g.Pend = &kept{P: flat(l.P), K: l.K, T: g.ds == Floor}
	case a.Done != nil:
		if g.Pend == nil {
			return kit.Errorf("draw a line first")
		}
		q, ok := points(a.Done, 1)
		if !ok || len(q) != 1 {
			return kit.Errorf("put the new dot on the line")
		}
		k := slices.IndexFunc(g.spots, func(k int) bool { return g.pend.P[k] == q[0] })
		if k < 0 {
			return kit.Errorf("put the new dot on the line")
		}
		g.pend.K = g.spots[k]
		g.Pend.K = g.pend.K
		g.put(g.pend, *g.Pend)
	}
	return nil
}

// put draws a judged line with its new dot.
func (g *state) put(l line, k kept) {
	g.p.add(l)
	g.Lines = append(g.Lines, k)
	g.Pend, g.pend, g.spots = nil, line{}, nil
	g.Fits, g.Show = false, false
	g.settle()
}

// undo takes back the hand's line on its way, a judged line without its dot, or the last line (against the
// tablet: back to the player's own turn). A draw by a call goes with that line. (Not on two tablets: duo.go.)
func (g *state) undo() error {
	g.Call = false
	switch {
	case g.Pend != nil:
		g.Pend, g.pend, g.spots = nil, line{}, nil
	case len(g.Draft) > 0:
		g.Draft, g.Pieces = []int{}, 0
	case len(g.Lines) > 0:
		g.Lines = g.Lines[:len(g.Lines)-1]
		for g.Mode == "tablet" && len(g.Lines) > 0 && (len(g.Lines)%2)+1 != g.Human {
			g.Lines = g.Lines[:len(g.Lines)-1]
		}
		g.Agreed, g.Stuck = false, false
		g.replay()
	default:
		return kit.Errorf("nothing to undo")
	}
	g.Note = ""
	return nil
}

// replay draws the saved lines again (they were judged when they came).
func (g *state) replay() {
	p := start(g.Dots)
	for _, k := range g.Lines {
		l, _ := p.chain(k)
		p.add(l)
	}
	g.p = p
	g.settle()
}

// Think: the tablet's line.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.over() || g.humanToMove() {
		return nil
	}
	p, st, ds, lv, seed, n := g.p.clone(), g.st, g.ds, g.Level, g.rnd.Uint64(), len(g.Lines)
	return func(ctx context.Context) func() {
		begin := time.Now()
		l, ok := move(ctx, p, st, ds, lv, kit.Rand(seed, 1), begin)
		// No line, even on paper the status found room on (move): the turn is a draw, never nothing, so the
		// helper does not ask again for the same turn.
		if ctx.Err() != nil {
			return nil
		}
		if d := Pause - time.Since(begin); d > 0 {
			select {
			case <-time.After(d):
			case <-ctx.Done():
				return nil
			}
		}
		return func() {
			if len(g.Lines) == n && !g.over() && g.Pend == nil {
				g.Draft, g.Pieces, g.Note = []int{}, 0, ""
				if !ok {
					g.Stuck = true
					return
				}
				g.put(l, kept{P: flat(l.P), K: l.K, T: ds == Floor})
			}
		}
	}
}

type view struct {
	Mode    string  `json:"mode"`
	Level   int     `json:"level"`
	Human   int     `json:"human"`
	Dots    int     `json:"dots"`
	Grid    int     `json:"grid"`
	Pts     []int   `json:"pts"`    // x, y and free ends of each dot
	Lines   [][]int `json:"lines"`  // the chains, x, y pairs
	Last    int     `json:"last"`   // the new dot of the last line, or -1
	Pend    []int   `json:"pend"`   // the judged line waiting for its dot, or []
	Spots   []int   `json:"spots"`  // its vertices where the new dot may sit
	K       int     `json:"k"`      // where its new dot is now
	Turn    int     `json:"turn"`   // the side to draw (0 drew first); -1 once over
	Winner  int     `json:"winner"` // the side that drew the last line; -1 while running or after no room
	Over    bool    `json:"over"`
	NoRoom  bool    `json:"noRoom"`  // the tablet finds no line, even at the tight distances
	Draw    bool    `json:"draw"`    // the game ended as a draw
	Tight   bool    `json:"tight"`   // the tablet finds no line at the normal distances: lines may come closer
	CanCall bool    `json:"canCall"` // the side to move may call a draw
	Called  bool    `json:"called"`  // a draw is called: the other side answers (two tablets)
	Fits    bool    `json:"fits"`    // the call was answered "A line fits": no second call; the caller draws or asks
	Show    bool    `json:"show"`    // the caller asked to see the line: the other side draws it, or agrees
	Left    int     `json:"left"`    // lines left at most
	Drawing bool    `json:"drawing"` // a hand's line is on its way
	Drawn   int     `json:"drawn"`   // its pieces so far (the page's post sees each one arrive)
	Note    string  `json:"note"`
	CanUndo bool    `json:"canUndo"`
	Status  string  `json:"status"`
}

func (g *state) View() any {
	v := view{Mode: g.Mode, Level: g.Level, Human: g.Human, Dots: g.Dots, Grid: Grid, Lines: [][]int{}, Last: -1,
		Pend: []int{}, Spots: []int{}, Turn: g.turn(), Winner: g.winner(), Over: g.over(), NoRoom: g.st == NoRoom,
		Tight: g.st == Tight, CanCall: g.canCall(), Called: g.Call, Fits: g.Fits, Show: g.Show, Left: maxLines(g.Dots) - len(g.Lines),
		Drawing: len(g.Draft) > 0, Drawn: g.Pieces, Note: g.Note,
		CanUndo: g.Pend != nil || len(g.Draft) > 0 || len(g.Lines) > 0}
	v.Draw = v.Over && v.Winner < 0
	for d, q := range g.p.dots {
		v.Pts = append(v.Pts, q.X, q.Y, g.p.free(d))
	}
	for _, k := range g.Lines {
		v.Lines = append(v.Lines, k.P)
	}
	if len(g.Lines) > 0 {
		v.Last = len(g.p.dots) - 1
	}
	if g.Pend != nil {
		v.Pend, v.Spots, v.K = g.Pend.P, g.spots, g.Pend.K
	}
	if v.Over {
		v.Turn = -1
	}
	v.Status = g.status(v)
	return v
}

func (g *state) status(v view) string {
	name := func(side int) string {
		if g.Mode == "tablet" {
			if side+1 == g.Human {
				return "You"
			}
			return "The tablet"
		}
		return [2]string{"Player 1", "Player 2"}[side]
	}
	switch {
	case g.Agreed && g.Linked:
		return name(1-g.turn()) + " agreed: a draw."
	case g.Agreed:
		return name(g.turn()) + " called a draw. The game is a draw."
	case v.Draw:
		return "The tablet finds no line for its turn: a draw."
	case v.Over && g.Mode == "tablet" && v.Winner+1 == g.Human:
		return "You drew the last line: you win."
	case v.Over:
		return name(v.Winner) + " drew the last line and wins."
	case g.Mode == "tablet" && !g.humanToMove():
		return "The tablet draws."
	case g.Pend != nil:
		return "Slide the new dot along the line, then tap Done."
	case g.Call:
		return name(g.turn()) + " calls a draw. " + name(1-g.turn()) + ": agree, or say a line fits."
	case g.Show:
		return name(g.turn()) + " asks to see the line. " + name(1-g.turn()) + ": draw it, or agree to a draw."
	case g.Fits:
		return name(1-g.turn()) + " says a line fits. " + name(g.turn()) + ": draw a line, or ask to see it."
	case v.NoRoom && g.Mode == "tablet":
		return "The tablet finds no line: draw one if you see it, or call a draw."
	case v.NoRoom:
		return name(v.Turn) + ": the tablet finds no line; draw one if you see it, or call a draw."
	case g.Mode == "tablet":
		return "Your turn: draw a line from a dot to a dot."
	}
	return name(v.Turn) + ": draw a line from a dot to a dot."
}
