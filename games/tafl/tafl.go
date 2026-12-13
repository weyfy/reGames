// Package tafl is the old northern hunt game: a king with his defenders in the middle of a square board, twice as
// many attackers at the edges. Every piece moves like a rook in chess; a piece held between two foes in a line is
// taken. Two boards: the small 7 by 7 (Irish form, the king flees to a corner) and the large 9 by 9 (the form
// written down in Lapland in 1732, the king flees to any edge). Rules: rules.md and docs/board-rules.md. The tablet
// searches with negamax and alpha-beta pruning under a fixed count of positions (own code, own weights).
package tafl

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/duo"
	"gamespaper/kit/points"
)

// Def lists the game.
func Def() kit.Def {
	return duo.Def(kit.Def{ID: "tafl", Title: "Tafl", Blurb: "A king flees, twice as many attackers hunt him.",
		New: newGame, Load: load}, link)
}

const (
	levels   = 3
	maxPlies = 400 // 200 moves each: then the game is a draw
)

// Sides: 1 the attackers (they start), 2 the defenders with the king.
const (
	attackers int8 = 1
	defenders int8 = 2
)

// On the board: 0 empty, 1 an attacker, 2 a defender, 3 the king.
const (
	empty int8 = 0
	att   int8 = 1
	def   int8 = 2
	king  int8 = 3
)

// rules: what differs between the two boards.
type rules struct {
	n       int      // squares on a side
	start   []string // the start, row by row: A attacker, D defender, K king, . empty
	corners bool     // the king flees to a corner (else to any edge square); the corners are the king's alone
	// fourNear: the king on the middle square or next to it is taken only when shut in on all four sides
	// (else between two attackers like any piece).
	fourNear bool
	// fourAll: the king is taken only when shut in on four sides, wherever he stands.
	fourAll bool
	// armed: the king helps to take attackers.
	armed bool
}

// boards: the two forms as built. The balance runs (balance_test.go) chose the king's part in captures; see
// rules.md and docs/board-rules.md.
var boards = map[int]*rules{
	7: {n: 7, corners: true, armed: true, start: []string{
		"...A...",
		"...A...",
		"...D...",
		"AADKDAA",
		"...D...",
		"...A...",
		"...A...",
	}},
	9: {n: 9, fourNear: true, armed: false, start: []string{
		"...AAA...",
		"....A....",
		"....D....",
		"A...D...A",
		"AADDKDDAA",
		"A...D...A",
		"....D....",
		"....A....",
		"...AAA...",
	}},
}

// pos is a position: the board (row by row, row 0 at the top), the size, the side to move and the king's square
// (-1 once taken).
type pos struct {
	b    [81]int8
	n    int8
	turn int8
	king int8
}

func (p *pos) r() *rules { return boards[int(p.n)] }
func (p *pos) size() int { return int(p.n) * int(p.n) }
func (p *pos) mid() int  { return p.size() / 2 }
func sideOf(c int8) int8 { // the side a piece belongs to
	switch c {
	case att:
		return attackers
	case def, king:
		return defenders
	}
	return 0
}

func newPos(n int) pos {
	r := boards[n]
	p := pos{n: int8(n), turn: attackers, king: -1}
	for y, row := range r.start {
		for x, ch := range row {
			q := y*n + x
			switch ch {
			case 'A':
				p.b[q] = att
			case 'D':
				p.b[q] = def
			case 'K':
				p.b[q] = king
				p.king = int8(q)
			}
		}
	}
	return p
}

// corner tells whether q is a corner square.
func (p *pos) corner(q int) bool {
	n := int(p.n)
	x, y := q%n, q/n
	return (x == 0 || x == n-1) && (y == 0 || y == n-1)
}

// edge tells whether q is on the edge.
func (p *pos) edge(q int) bool {
	n := int(p.n)
	x, y := q%n, q/n
	return x == 0 || y == 0 || x == n-1 || y == n-1
}

// kingOnly: squares where only the king may stop: the middle square; on the small board also the corners.
func (p *pos) kingOnly(q int) bool { return q == p.mid() || (p.r().corners && p.corner(q)) }

// escape: the king wins on reaching q.
func (p *pos) escape(q int) bool {
	if p.r().corners {
		return p.corner(q)
	}
	return p.edge(q)
}

// dirs: up, down, left, right as index steps; step returns the square one step from q in direction d, or -1.
func (p *pos) step(q, d int) int {
	n := int(p.n)
	x, y := q%n, q/n
	switch d {
	case 0:
		y--
	case 1:
		y++
	case 2:
		x--
	default:
		x++
	}
	if x < 0 || y < 0 || x >= n || y >= n {
		return -1
	}
	return y*n + x
}

// mv is one move [from, to].
type mv struct{ f, t int8 }

// moves appends every legal move of the side to move: a piece slides like a rook over empty squares. Only the king
// stops on a king's square; the others may pass over the empty middle square.
func (p *pos) moves(out []mv) []mv {
	for q := 0; q < p.size(); q++ {
		c := p.b[q]
		if c == empty || sideOf(c) != p.turn {
			continue
		}
		for d := 0; d < 4; d++ {
			for t := p.step(q, d); t >= 0 && p.b[t] == empty; t = p.step(t, d) {
				if c == king || !p.kingOnly(t) {
					out = append(out, mv{int8(q), int8(t)})
				}
			}
		}
	}
	return out
}

// canMove tells whether the side to move has any move (faster than moves).
func (p *pos) canMove() bool {
	for q := 0; q < p.size(); q++ {
		c := p.b[q]
		if c == empty || sideOf(c) != p.turn {
			continue
		}
		for d := 0; d < 4; d++ {
			for t := p.step(q, d); t >= 0 && p.b[t] == empty; t = p.step(t, d) {
				if c == king || !p.kingOnly(t) {
					return true
				}
			}
		}
	}
	return false
}

// legal tells whether m is a legal move now (the second, simple rule check of the tests uses its own code).
func (p *pos) legal(m mv) bool {
	f, t := int(m.f), int(m.t)
	if f < 0 || t < 0 || f >= p.size() || t >= p.size() || f == t {
		return false
	}
	c := p.b[f]
	if c == empty || sideOf(c) != p.turn || p.b[t] != empty || (c != king && p.kingOnly(t)) {
		return false
	}
	n := int(p.n)
	if f%n != t%n && f/n != t/n {
		return false
	}
	for d := 0; d < 4; d++ {
		for q := p.step(f, d); q >= 0 && p.b[q] == empty; q = p.step(q, d) {
			if q == t {
				return true
			}
		}
	}
	return false
}

// foeOf tells whether square q works as a foe of a piece of side s next to it: a piece of the other side (the king
// only when he is armed), the empty middle square, and on the small board a corner.
func (p *pos) foeOf(q int, s int8) bool {
	c := p.b[q]
	if c == empty {
		return q == p.mid() || (p.r().corners && p.corner(q))
	}
	if c == king && !p.r().armed {
		return false
	}
	return sideOf(c) != s
}

// kingTaken tells whether the king at k is taken now that an attacker stands at a, next to him.
func (p *pos) kingTaken(k, a int) bool {
	r := p.r()
	four := r.fourAll
	if r.fourNear && !four {
		four = k == p.mid()
		for d := 0; d < 4; d++ {
			four = four || p.step(k, d) == p.mid()
		}
	}
	if four {
		for d := 0; d < 4; d++ {
			q := p.step(k, d)
			if q < 0 || (p.b[q] != att && q != p.mid()) {
				return false
			}
		}
		return true
	}
	// Between two: the square across the king from a.
	for d := 0; d < 4; d++ {
		if p.step(k, d) == a {
			o := p.step(k, d^1)
			return o >= 0 && p.foeOf(o, defenders)
		}
	}
	return false
}

// do plays m and returns the squares of the pieces it took (at most four; the king counts as one).
func (p *pos) do(m mv) (took [4]int8, nt int) {
	f, t := int(m.f), int(m.t)
	c := p.b[f]
	p.b[f], p.b[t] = empty, c
	if c == king {
		p.king = int8(t)
	}
	s := sideOf(c)
	// A piece takes only on its own move: the piece that moved and a friend or a foe square hold a foe between them.
	if c != king || p.r().armed {
		for d := 0; d < 4; d++ {
			a := p.step(t, d)
			if a < 0 || p.b[a] == empty || sideOf(p.b[a]) == s {
				continue
			}
			if p.b[a] == king {
				if p.kingTaken(a, t) {
					p.b[a] = empty
					p.king = -1
					took[nt] = int8(a)
					nt++
				}
				continue
			}
			if o := p.step(a, d); o >= 0 && p.foeOf(o, sideOf(p.b[a])) {
				p.b[a] = empty
				took[nt] = int8(a)
				nt++
			}
		}
	}
	p.turn = 3 - p.turn
	return
}

// done tells the winner of a position: 1 the attackers, 2 the defenders, 0 while the game runs. The king on his
// escape square wins, the king taken loses, and a side that cannot move loses.
func (p *pos) done() int8 {
	if p.king < 0 {
		return attackers
	}
	if p.escape(int(p.king)) {
		return defenders
	}
	if !p.canMove() {
		return 3 - p.turn
	}
	return 0
}

// count gives the attackers and the defenders (with the king) on the board.
func (p *pos) count() (a, d int) {
	for q := 0; q < p.size(); q++ {
		switch p.b[q] {
		case att:
			a++
		case def, king:
			d++
		}
	}
	return
}

// ---- the game ----

type state struct {
	Mode  string        `json:"mode"`  // "tablet" or "two"
	Level int           `json:"level"` // 1..3, only for "tablet"
	Human int           `json:"human"` // 1 the attackers, 2 the defenders: the player's side against the tablet
	Size  int           `json:"size"`  // 7 or 9
	Plies []points.Move `json:"plies"` // [from, to]
	p     pos
	win   int8 // 1 the attackers, 2 the defenders
	why   string
	draw  string
	seen  map[pos]int
	last  []int // the last move: from, to
	took  []int // the pieces the last move took
	hint  mv
	rnd   *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode  string `json:"mode"`
		Level int    `json:"level"`
		Human int    `json:"human"`
		Size  int    `json:"size"`
	}{Mode: "tablet", Level: 2, Human: 2, Size: 7}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Mode: o.Mode, Level: o.Level, Human: o.Human, Size: o.Size, Plies: []points.Move{}, rnd: rnd}
	if err := g.check(); err != nil {
		return nil, err
	}
	g.reset()
	return g, nil
}

func (g *state) check() error {
	if (g.Mode != "tablet" && g.Mode != "two") || g.Level < 1 || g.Level > levels || (g.Human != 1 && g.Human != 2) ||
		(g.Size != 7 && g.Size != 9) {
		return kit.Errorf("bad settings")
	}
	return nil
}

func (g *state) reset() {
	g.p = newPos(g.Size)
	g.win, g.why, g.draw = 0, "", ""
	g.seen = map[pos]int{g.p: 1}
	g.last, g.took = []int{}, []int{}
	g.hint = mv{-1, -1}
}

// load replays a save from the start: the file holds the settings and the moves, never a board, so every
// position on the screen comes from the start by legal moves.
func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.check(); err != nil {
		return nil, err
	}
	if g.Plies == nil || len(g.Plies) > maxPlies {
		return nil, kit.Errorf("bad file")
	}
	plies := g.Plies
	g.Plies = []points.Move{}
	g.reset()
	for _, pl := range plies {
		if err := g.play(pl); err != nil {
			return nil, err
		}
	}
	g.rnd = kit.Rand(uint64(len(g.Plies)), uint64(time.Now().UnixNano()))
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) over() bool { return g.win != 0 || g.draw != "" }

// play plays one move [from, to].
func (g *state) play(pl points.Move) error {
	p := &g.p
	if g.over() {
		return kit.Errorf("the game is over")
	}
	n := p.size()
	if pl[0] < 0 || pl[1] < 0 || pl[0] >= n || pl[1] >= n {
		return kit.Errorf("not a square of the board")
	}
	m := mv{int8(pl[0]), int8(pl[1])}
	if !p.legal(m) {
		c := p.b[pl[0]]
		switch {
		case c == empty:
			return kit.Errorf("there is no piece on that square")
		case sideOf(c) != p.turn:
			return kit.Errorf("that piece is not yours")
		case p.b[pl[1]] != empty:
			return kit.Errorf("that square is taken")
		case c != king && p.kingOnly(pl[1]):
			return kit.Errorf("only the king may stop there")
		}
		return kit.Errorf("a piece moves in a straight line over empty squares")
	}
	took, nt := p.do(m)
	g.Plies = append(g.Plies, pl)
	g.last = []int{pl[0], pl[1]}
	g.took = []int{}
	for _, q := range took[:nt] {
		g.took = append(g.took, int(q))
	}
	g.hint = mv{-1, -1}
	g.win = p.done()
	switch {
	case g.win == attackers && p.king < 0:
		g.why = "taken"
	case g.win == defenders && p.king >= 0 && p.escape(int(p.king)):
		g.why = "escaped"
	case g.win != 0:
		g.why = "stuck"
	}
	g.seen[*p]++
	if g.win == 0 && g.seen[*p] >= 3 {
		g.draw = "repeat"
	}
	if g.win == 0 && g.draw == "" && len(g.Plies) >= maxPlies {
		g.draw = "long"
	}
	return nil
}

func (g *state) humanToMove() bool { return g.Mode == "two" || int(g.p.turn) == g.Human }

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Move []int `json:"move"`
		Undo bool  `json:"undo"`
		Hint bool  `json:"hint"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	if !a.Undo && !g.over() && !g.humanToMove() {
		return kit.Errorf("wait for the tablet")
	}
	switch {
	case a.Undo:
		return g.undo()
	case a.Hint:
		if g.over() {
			return kit.Errorf("the game is over")
		}
		g.hint = bestMove(context.Background(), g.p, 0, g.seen, kit.Rand(uint64(len(g.Plies)), 9))
		return nil
	case len(a.Move) == 2:
		return g.play(points.Move{a.Move[0], a.Move[1]})
	}
	return kit.Errorf("unknown action")
}

// undo takes back the last move; against the tablet, back to the player's own turn (as chess does).
func (g *state) undo() error {
	if len(g.Plies) == 0 {
		return kit.Errorf("nothing to undo")
	}
	n := len(g.Plies) - 1
	if g.Mode == "tablet" {
		for n > 0 && n%2 != g.Human-1 {
			n--
		}
		// The tablet opened the game and nothing of the player's is left: back to the start, the tablet moves again.
	}
	plies := append([]points.Move{}, g.Plies[:n]...)
	g.Plies = []points.Move{}
	g.reset()
	for _, pl := range plies {
		g.play(pl)
	}
	return nil
}

// Think: the tablet's move.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.over() || g.humanToMove() {
		return nil
	}
	p, lv, seed, n := g.p, g.Level, g.rnd.Uint64(), len(g.Plies)
	seen := make(map[pos]int, len(g.seen))
	for k, c := range g.seen {
		seen[k] = c
	}
	return func(ctx context.Context) func() {
		start := time.Now()
		m := bestMove(ctx, p, lv, seen, kit.Rand(seed, 1))
		if m.f < 0 || ctx.Err() != nil {
			return nil
		}
		if d := pause - time.Since(start); d > 0 {
			select {
			case <-time.After(d):
			case <-ctx.Done():
				return nil
			}
		}
		return func() {
			if len(g.Plies) != n || g.over() {
				return
			}
			g.play(points.Move{int(m.f), int(m.t)})
		}
	}
}

// pause: the shortest time before the tablet answers, so the player sees the own move first.
var pause = 500 * time.Millisecond

// ---- the view ----

type view struct {
	Size    int      `json:"size"`
	Cells   []int8   `json:"cells"` // 0 empty, 1 an attacker, 2 a defender, 3 the king
	Turn    int8     `json:"turn"`  // 1 the attackers, 2 the defenders
	Moves   [][2]int `json:"moves"` // legal moves [from, to] now
	Last    []int    `json:"last"`  // the last move: from, to
	Took    []int    `json:"took"`  // the pieces the last move took
	Hint    []int    `json:"hint"`  // a move [from, to], or []
	Special []int    `json:"special"`
	Escape  string   `json:"escape"` // "corner" or "edge"
	Att     int      `json:"att"`    // attackers on the board
	Def     int      `json:"def"`    // defenders on the board, without the king
	Mode    string   `json:"mode"`
	Level   int      `json:"level"`
	Human   int      `json:"human"`
	Over    bool     `json:"over"`
	Winner  int8     `json:"winner"` // 1 the attackers, 2 the defenders, 0 none or a draw
	Draw    bool     `json:"draw"`
	Why     string   `json:"why"` // escaped, taken, stuck, repeat, long
	CanUndo bool     `json:"canUndo"`
	Status  string   `json:"status"`
}

func (g *state) View() any {
	p := &g.p
	a, d := p.count()
	if p.king >= 0 {
		d--
	}
	v := view{Size: g.Size, Cells: append([]int8{}, p.b[:p.size()]...), Turn: p.turn, Moves: [][2]int{},
		Last: append([]int{}, g.last...), Took: append([]int{}, g.took...), Hint: []int{}, Special: []int{},
		Escape: "edge", Att: a, Def: d, Mode: g.Mode, Level: g.Level, Human: g.Human, Over: g.over(),
		Winner: g.win, Draw: g.draw != "", Why: g.why, CanUndo: len(g.Plies) > 0}
	if p.r().corners {
		v.Escape = "corner"
	}
	if v.Draw {
		v.Why = g.draw
	}
	for q := 0; q < p.size(); q++ {
		if p.kingOnly(q) {
			v.Special = append(v.Special, q)
		}
	}
	if !v.Over {
		for _, m := range p.moves(nil) {
			v.Moves = append(v.Moves, [2]int{int(m.f), int(m.t)})
		}
	}
	if g.hint.f >= 0 {
		v.Hint = []int{int(g.hint.f), int(g.hint.t)}
	}
	v.Status = g.status()
	return v
}

func (g *state) status() string {
	p := &g.p
	switch {
	case g.draw == "repeat":
		return "A draw: the same position came back a third time."
	case g.draw == "long":
		return "A draw: 200 moves each and no end."
	case g.win != 0:
		why := map[string]string{
			"taken":   "The king is shut in.",
			"escaped": "The king escaped.",
			"stuck":   "No move is left.",
		}[g.why]
		return g.winWord() + " " + why
	case g.Mode == "tablet" && !g.humanToMove():
		return "The tablet thinks."
	}
	who := "Your turn: "
	if g.Mode == "two" {
		who = [3]string{"", "Attackers: ", "Defenders: "}[p.turn]
	}
	if p.turn == attackers {
		return who + "move one attacker in a straight line."
	}
	return who + "move the king or a defender in a straight line."
}

func (g *state) winWord() string {
	if g.Mode == "tablet" {
		if int(g.win) == g.Human {
			return "You win."
		}
		return "The tablet wins."
	}
	return [3]string{"", "The attackers win.", "The defenders win."}[g.win]
}
