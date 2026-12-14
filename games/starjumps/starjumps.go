// Package starjumps is the old jumping race on a star of 121 holes or a square of 16 by 16, for two to six sides
// (the star) or two or four (the square). Rules (the traditional game; rules.md):
//   - Each side starts with its pegs in its own point or corner camp; its goal is the point or camp opposite.
//   - A turn moves one peg: one step to a free neighbouring hole, or a chain of jumps. A jump goes over one
//     neighbouring peg of any side into the free hole straight behind it; the chain goes on as long as the player
//     wants, in any direction. A step and a jump never come in one turn. Nothing is taken.
//   - Star: a peg may jump through a point that is neither its start nor its goal, but may not end its turn there.
//   - A peg in its goal may move inside the goal but may not end its turn outside it.
//   - A side wins when every hole of its goal holds a peg, at least one of them its own (a foreign peg left in the
//     goal counts as filled). A side with no legal move passes.
//   - Three to six sides: play on for places, or end at the first winner (a choice of the New sheet).
//   - The app's own rule: after 300 moves per side the game ends; the sides still racing are placed by how far
//     their pegs still have to go.
//
// The tablet may play any seat; each tablet seat plays for itself (search.go).
package starjumps

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"sort"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/duo"
	"gamespaper/kit/table"
)

// Def lists the game.
func Def() kit.Def {
	return duo.Def(kit.Def{ID: "starjumps", Title: "Star jumps", Blurb: "Jump your pegs across the star into the camp opposite.",
		New: newGame, Load: load}, link)
}

// Finish rules for three sides or more.
const (
	First  = "first"  // the game ends at the first side home
	Places = "places" // the others play on for the places
)

// PerSide is the count of moves each side has before the game ends by the app's own rule.
const PerSide = 300

var rules = table.Rules{Min: 2, Max: 6, PerSide: 2}

// pos is the pegs on a board.
type pos struct {
	b     *board
	at    []int8 // per hole: the side whose peg is there, or -1
	start []int  // per side: its start zone
	goal  []int  // per side: its goal zone
}

func newPos(b *board, zones []int) pos {
	p := pos{b: b, at: make([]int8, b.n), start: append([]int(nil), zones...)}
	for i := range p.at {
		p.at[i] = -1
	}
	for s, z := range zones {
		p.goal = append(p.goal, b.goalOf(z))
		for _, h := range b.camps[z] {
			p.at[h] = int8(s)
		}
	}
	return p
}

func (p *pos) clone() pos {
	q := *p
	q.at = append([]int8(nil), p.at...)
	return q
}

// mayEnd tells whether side s may end its turn on hole to with a peg that started the turn on hole from.
func (p *pos) mayEnd(s, from, to int) bool {
	if to == from {
		return false
	}
	z := int(p.b.zone[to])
	if int(p.b.zone[from]) == p.goal[s] && z != p.goal[s] {
		return false
	}
	return p.b.shape != Star || z < 0 || z == p.start[s] || z == p.goal[s]
}

// reach lists every hole the peg on hole h may end its turn on, each with the way there (h first). The peg is
// lifted for the search: its own hole counts as free.
func (p *pos) reach(h int) (ends []int, ways [][]int) {
	s := int(p.at[h])
	if s < 0 {
		return nil, nil
	}
	b := p.b
	free := func(j int) bool { return j == h || p.at[j] < 0 }
	for _, j := range b.near[h] {
		if p.at[j] < 0 && p.mayEnd(s, h, j) {
			ends = append(ends, j)
			ways = append(ways, []int{h, j})
		}
	}
	from := map[int]int{h: -1}
	queue := []int{h}
	for k := 0; k < len(queue); k++ {
		x := queue[k]
		for d := range b.dirs {
			m := b.step[x][d]
			if m < 0 || free(m) {
				continue
			}
			l := b.step[m][d]
			if l < 0 || !free(l) {
				continue
			}
			if _, seen := from[l]; seen {
				continue
			}
			from[l] = x
			queue = append(queue, l)
			if !p.mayEnd(s, h, l) || contains(ends, l) {
				continue // not an end, or a step already reaches it
			}
			var way []int
			for at := l; at >= 0; at = from[at] {
				way = append([]int{at}, way...)
			}
			ends = append(ends, l)
			ways = append(ways, way)
		}
	}
	return ends, ways
}

func contains(list []int, x int) bool {
	for _, y := range list {
		if y == x {
			return true
		}
	}
	return false
}

// canMove tells whether side s has a legal move.
func (p *pos) canMove(s int) bool {
	for h, x := range p.at {
		if int(x) == s {
			if ends, _ := p.reach(h); len(ends) > 0 {
				return true
			}
		}
	}
	return false
}

// home tells whether side s has won: every goal hole holds a peg, at least one of them its own.
func (p *pos) home(s int) bool {
	own := false
	for _, h := range p.b.camps[p.goal[s]] {
		switch int(p.at[h]) {
		case -1:
			return false
		case s:
			own = true
		}
	}
	return own
}

// cost is how far side s still has to go: the steps of its pegs to the goal's tip, and one more for each peg
// outside the goal. It is smallest exactly when the goal is full of own pegs.
func (p *pos) cost(s int) int {
	d := p.b.dist[p.goal[s]]
	c := 0
	for h, x := range p.at {
		if int(x) == s {
			c += d[h]
			if int(p.b.zone[h]) != p.goal[s] {
				c++
			}
		}
	}
	return c
}

// ---- the game ----

type state struct {
	Players []table.Player `json:"players"`
	Board   string         `json:"board"`  // star or square
	Finish  string         `json:"finish"` // first or places
	Moves   [][]int        `json:"moves"`  // every move: from, to
	p       pos
	turn    int
	done    []int   // the sides home, in order
	over    bool    // the game is over
	cap     bool    // it ended by the app's own rule (or no side could move)
	last    [][]int // per side: the way of its last move
	movers  []int   // per move: the side that made it
	passed  []int   // sides that passed since the last move
	came    []int   // sides the last move brought home
	rnd     *rand.Rand
}

type options struct {
	Players []table.Player `json:"players"`
	Board   string         `json:"board"`
	Finish  string         `json:"finish"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{Board: Star, Finish: First}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	o.Players = table.Seats(o.Players, defaults(2))
	if o.Finish == "" {
		o.Finish = First
	}
	g := &state{Players: o.Players, Board: o.Board, Finish: o.Finish, Moves: [][]int{}, rnd: rnd}
	if err := g.checkSetup(); err != nil {
		return nil, err
	}
	g.reset()
	return g, nil
}

// defaults: n people on the sides round the table in turn (the board is drawn the same way up for all).
func defaults(n int) []table.Player {
	ps := make([]table.Player, n)
	for i := range ps {
		ps[i] = table.Player{Side: table.Sides[i%4], Colour: i}
	}
	return ps
}

func (g *state) checkSetup() error {
	if err := rules.Check(g.Players); err != nil {
		return err
	}
	if g.Board != Star && g.Board != Square {
		return kit.Errorf("bad board")
	}
	if boardFor(g.Board, len(g.Players)) == nil {
		if g.Board == Star {
			return kit.Errorf("the star takes 2, 3, 4 or 6 sides")
		}
		return kit.Errorf("the square takes 2 or 4 sides")
	}
	if g.Finish != First && g.Finish != Places {
		return kit.Errorf("bad finish rule")
	}
	return nil
}

func (g *state) reset() {
	n := len(g.Players)
	g.p = newPos(boardFor(g.Board, n), zonesFor(g.Board, n))
	g.turn, g.done, g.over, g.cap = 0, []int{}, false, false
	g.last = make([][]int, n)
	g.movers, g.passed, g.came = []int{}, []int{}, []int{}
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.checkSetup(); err != nil {
		return nil, err
	}
	if g.Moves == nil || len(g.Moves) > PerSide*len(g.Players) {
		return nil, kit.Errorf("bad file")
	}
	moves := g.Moves
	g.Moves = [][]int{}
	g.reset()
	for _, m := range moves {
		if len(m) != 2 {
			return nil, kit.Errorf("bad move")
		}
		if err := g.play(m[0], m[1]); err != nil {
			return nil, err
		}
	}
	g.rnd = table.Reseed(len(g.Moves))
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// play makes the move of the side to move from hole from to hole to, then gives the turn on.
func (g *state) play(from, to int) error {
	p := &g.p
	s := g.turn
	switch {
	case g.over:
		return kit.Errorf("the game is over")
	case from < 0 || from >= p.b.n || to < 0 || to >= p.b.n:
		return kit.Errorf("not a hole of the board")
	case int(p.at[from]) != s:
		return kit.Errorf("that is not a peg of the side to move")
	}
	ends, ways := p.reach(from)
	k := -1
	for i, e := range ends {
		if e == to {
			k = i
			break
		}
	}
	if k < 0 {
		return kit.Errorf("that peg cannot go there")
	}
	p.at[to], p.at[from] = int8(s), -1
	g.last[s] = ways[k]
	g.Moves = append(g.Moves, []int{from, to})
	g.movers = append(g.movers, s)
	// The mover's side or another: a peg may fill the last hole of another side's goal (its own start).
	g.came = g.came[:0]
	for k := range len(g.Players) {
		if t := (s + k) % len(g.Players); !g.isDone(t) && p.home(t) {
			g.done = append(g.done, t)
			g.came = append(g.came, t)
		}
	}
	g.advance()
	return nil
}

// advance gives the turn to the next side that can move; sides home and sides with no move are passed by.
func (g *state) advance() {
	n := len(g.Players)
	g.passed = g.passed[:0]
	left := n - len(g.done)
	if (g.Finish == First || n == 2) && len(g.done) > 0 || left <= 1 {
		g.over = true
		return
	}
	if len(g.Moves) >= PerSide*n {
		g.over, g.cap = true, true
		return
	}
	for k := 1; k <= n; k++ {
		t := (g.turn + k) % n
		if g.isDone(t) {
			continue
		}
		if g.p.canMove(t) {
			g.turn = t
			return
		}
		if t != g.turn {
			g.passed = append(g.passed, t)
		}
	}
	g.over, g.cap = true, true // no side can move
}

func (g *state) isDone(s int) bool {
	for _, d := range g.done {
		if d == s {
			return true
		}
	}
	return false
}

// rank: the sides home in their order, then the others by what they still have to go, least first; equal ones
// keep the seat order.
func (g *state) rank() []int {
	out := append([]int{}, g.done...)
	var rest []int
	for s := range g.Players {
		if !g.isDone(s) {
			rest = append(rest, s)
		}
	}
	sort.SliceStable(rest, func(i, j int) bool { return g.p.cost(rest[i]) < g.p.cost(rest[j]) })
	return append(out, rest...)
}

// won is the first side home, or the leader when the game ended by the app's rule; -1 while it runs.
func (g *state) won() int {
	if !g.over {
		return -1
	}
	return g.rank()[0]
}

// personMoves: a person moves the side s.
func (g *state) personMoves(s int) bool { return !g.Players[s].Tablet }

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Move *[2]int `json:"move"`
		Undo bool    `json:"undo"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	switch {
	case a.Undo && a.Move == nil:
		return g.undo()
	case a.Move != nil && !a.Undo:
		if !g.over && !g.personMoves(g.turn) {
			return kit.Errorf("wait for the tablet")
		}
		return g.play(a.Move[0], a.Move[1])
	}
	return kit.Errorf("unknown action")
}

// undo takes back moves to the last turn a person made, as in chess against the tablet.
func (g *state) undo() error {
	k := len(g.Moves) - 1
	for k >= 0 && !g.personMoves(g.movers[k]) {
		k--
	}
	if k < 0 {
		return kit.Errorf("nothing to undo")
	}
	g.rebuild(k)
	return nil
}

func (g *state) canUndo() bool {
	for _, s := range g.movers {
		if g.personMoves(s) {
			return true
		}
	}
	return false
}

func (g *state) rebuild(n int) {
	moves := append([][]int{}, g.Moves[:n]...)
	g.Moves = [][]int{}
	g.reset()
	for _, m := range moves {
		g.play(m[0], m[1])
	}
}

// Think: a tablet seat's move, found under its level's count of positions, shown after the seats' pause.
func (g *state) Think() func(ctx context.Context) func() {
	if g.over || g.personMoves(g.turn) {
		return nil
	}
	p, s, lv, seed, n := g.p.clone(), g.turn, g.Players[g.turn].Level, g.rnd.Uint64(), len(g.Moves)
	return func(ctx context.Context) func() {
		start := time.Now()
		m, _ := bestMove(ctx, &p, s, lv, kit.Rand(seed, 3))
		if m[0] < 0 || ctx.Err() != nil {
			return nil
		}
		if d := table.Pause - time.Since(start); d > 0 {
			select {
			case <-time.After(d):
			case <-ctx.Done():
				return nil
			}
		}
		return func() {
			if len(g.Moves) != n || g.over {
				return
			}
			g.play(m[0], m[1])
		}
	}
}

// ---- the view ----

type playerView struct {
	table.Player
	Start int  `json:"start"` // the start zone
	Goal  int  `json:"goal"`  // the goal zone
	Home  bool `json:"home"`  // all its pegs are home
	Place int  `json:"place"` // 1, 2, …: the place at the end; 0 while the game runs
	Left  int  `json:"left"`  // steps its pegs still have to go
}

type view struct {
	Shape   string           `json:"shape"`
	Places  [][2]int         `json:"places"` // per hole: column in half steps, row
	Zones   []int8           `json:"zones"`  // per hole: its point or camp, -1 none
	Pegs    []int8           `json:"pegs"`   // per hole: the side whose peg is there, -1 empty
	Players []playerView     `json:"players"`
	Turn    int              `json:"turn"`
	Mine    bool             `json:"mine"`   // a person moves now
	Reach   map[string][]int `json:"reach"`  // the side to move: per peg (hole), where it may end, when a person moves
	Last    [][]int          `json:"last"`   // per side: the way of its last move
	LastBy  int              `json:"lastBy"` // the side that moved last, -1 none
	Finish  string           `json:"finish"`
	Moves   int              `json:"moves"`
	Text    string           `json:"text"`
	Over    bool             `json:"over"`
	Cap     bool             `json:"cap"`
	Won     int              `json:"won"`
	Rank    []int            `json:"rank"`
	CanUndo bool             `json:"canUndo"`
}

func (g *state) View() any {
	p := &g.p
	v := view{Shape: g.Board, Places: p.b.place, Zones: p.b.zone, Pegs: append([]int8(nil), p.at...), Turn: g.turn,
		Last: make([][]int, len(g.Players)), LastBy: -1, Finish: g.Finish, Moves: len(g.Moves), Over: g.over,
		Cap: g.cap, Won: g.won(), Rank: []int{}, CanUndo: g.canUndo(), Reach: map[string][]int{}}
	for s, w := range g.last {
		v.Last[s] = append([]int{}, w...)
	}
	if k := len(g.movers); k > 0 {
		v.LastBy = g.movers[k-1]
	}
	if g.over {
		v.Rank = g.rank()
	}
	for s, pl := range g.Players {
		pv := playerView{Player: pl, Start: p.start[s], Goal: p.goal[s], Home: g.isDone(s), Left: p.cost(s)}
		for i, r := range v.Rank {
			if r == s {
				pv.Place = i + 1
			}
		}
		v.Players = append(v.Players, pv)
	}
	v.Mine = !g.over && g.personMoves(g.turn)
	if v.Mine {
		for h, x := range p.at {
			if int(x) == g.turn {
				if ends, _ := p.reach(h); len(ends) > 0 {
					v.Reach[fmt.Sprint(h)] = ends
				}
			}
		}
	}
	v.Text = g.text()
	return v
}

// text is the line under the board: what just happened and who moves.
func (g *state) text() string {
	me := table.Name(g.turn)
	var t string
	for _, s := range g.came {
		t += table.Name(s) + " is home. "
	}
	for _, s := range g.passed {
		t += table.Name(s) + " cannot move and passes. "
	}
	switch {
	case g.over && g.cap && len(g.Moves) >= PerSide*len(g.Players):
		return t + fmt.Sprintf("%d moves each: the game ends. %s leads.", PerSide, table.Name(g.won()))
	case g.over && g.cap:
		return t + "No side can move: the game ends. " + table.Name(g.won()) + " leads."
	case g.over:
		return t + table.Name(g.won()) + " wins."
	case g.Players[g.turn].Tablet:
		return t + me + " (tablet) moves."
	case len(g.Moves) == 0:
		return t + me + " begins: tap a peg, then where it goes."
	}
	return t + me + ": tap a peg, then where it goes."
}
