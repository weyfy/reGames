// Package xiangqi is the traditional Chinese chess on 9 by 10 points with the river and the two palaces. Rules:
// rules.md and docs/board-rules.md. The tablet searches with alpha-beta under a fixed count of positions, with its
// own piece values and point tables (search.go).
package xiangqi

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
	return duo.Def(kit.Def{ID: "xiangqi", Title: "Xiangqi", Blurb: "Chinese chess", New: newGame, Load: load}, link)
}

const (
	levels = 3
	// quiet: sixty moves of each side without a capture end the game in a draw.
	quiet = 120
	// maxPlies: no game is longer. At most 30 pieces can be taken, and 120 plies after each capture end it.
	maxPlies = 31 * quiet
)

type state struct {
	Mode  string        `json:"mode"`  // "tablet" or "two"
	Level int           `json:"level"` // 1..3, only for "tablet"
	Human int           `json:"human"` // 1 Red, 2 Black: the player's side against the tablet
	Plies []points.Move `json:"plies"` // [from, to]
	p     pos
	hist  []uint64 // the position before each ply and after the last: hist[i] is the position before ply i
	check []bool   // check[i]: ply i gave check
	calm  int      // plies since the last capture
	win   int8     // 1 Red, 2 Black
	why   string   // mate, stuck, chase (checked through a repeat)
	draw  string   // repeat, quiet
	last  []int
	took  int // the point where the last move took a piece, or -1
	hint  mv
	rnd   *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode  string `json:"mode"`
		Level int    `json:"level"`
		Human int    `json:"human"`
	}{Mode: "tablet", Level: 2, Human: 1}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Mode: o.Mode, Level: o.Level, Human: o.Human, Plies: []points.Move{}, rnd: rnd}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	g.reset()
	return g, nil
}

func (g *state) checkSettings() error {
	if (g.Mode != "tablet" && g.Mode != "two") || g.Level < 1 || g.Level > levels || (g.Human != 1 && g.Human != 2) {
		return kit.Errorf("bad settings")
	}
	return nil
}

func (g *state) reset() {
	g.p = newPos()
	g.hist = []uint64{g.p.hash}
	g.check = []bool{}
	g.calm = 0
	g.win, g.why, g.draw = 0, "", ""
	g.last, g.took = []int{}, -1
	g.hint = noMove
}

// load replays a save from the start. The file holds the settings and the moves, never a board: every position
// comes from the start by legal moves, so a save cannot hold a third general, a piece outside its area or a board
// of another size.
func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.checkSettings(); err != nil {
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

// play plays one move [from, to] and applies the end rules.
func (g *state) play(pl points.Move) error {
	p := &g.p
	if g.over() {
		return kit.Errorf("the game is over")
	}
	if pl[0] < 0 || pl[1] < 0 || pl[0] >= nPoints || pl[1] >= nPoints {
		return kit.Errorf("not a point of the board")
	}
	m := mv{int8(pl[0]), int8(pl[1])}
	if !p.legal(m) {
		c := p.b[pl[0]]
		switch {
		case c == 0:
			return kit.Errorf("there is no piece on that point")
		case sideOf(c) != p.turn:
			return kit.Errorf("that piece is not yours")
		case p.b[pl[1]] != 0 && sideOf(p.b[pl[1]]) == p.turn:
			return kit.Errorf("your own piece stands there")
		}
		var buf [128]mv
		for _, x := range p.pseudo(buf[:0], false) {
			if x == m {
				return kit.Errorf("that move leaves your general in check")
			}
		}
		return kit.Errorf("that piece cannot move there")
	}
	took := p.do(m)
	g.Plies = append(g.Plies, pl)
	g.last = []int{pl[0], pl[1]}
	g.took = -1
	if took != 0 {
		g.took = pl[1]
		g.calm = 0
	} else {
		g.calm++
	}
	g.hint = noMove
	g.check = append(g.check, p.inCheck())
	g.hist = append(g.hist, p.hash)
	g.settle()
	return nil
}

// settle applies the end rules after a move.
func (g *state) settle() {
	p := &g.p
	if !p.hasMove() {
		// No legal move loses, in check (mate) or not.
		g.win = 3 - p.turn
		g.why = "stuck"
		if p.inCheck() {
			g.why = "mate"
		}
		return
	}
	if r := repeatResult(g.hist, g.check); r != 0 {
		if r < 0 {
			g.draw = "repeat"
		} else {
			g.win, g.why = r, "chase"
		}
		return
	}
	if g.calm >= quiet {
		g.draw = "quiet"
	}
}

// repeatResult: the last position in hist came three times (same side to move, as the hash holds the side). Then the
// side that gave check with each of its moves since the first of the three loses, and the other side wins: it
// returns the winner. With no such side (or both) the game is a draw: -1. 0 when there is no third time.
// hist[i] is the position before ply i, so ply i leads from hist[i] to hist[i+1]; check[i] tells whether it checked.
func repeatResult(hist []uint64, check []bool) int8 {
	n := len(hist) - 1
	now, times, first := hist[n], 1, -1
	for i := n - 2; i >= 0; i -= 2 { // the same side to move: every second position
		if hist[i] == now {
			times++
			first = i
		}
	}
	if times < 3 {
		return 0
	}
	// The plies of the repeat: first .. n-1. Ply i is by the side to move in hist[i]; the last ply (n-1) is by the
	// side not to move now. In the slice the plies of one side alternate.
	allCheck := [2]bool{true, true} // [0] the side that made ply n-1, [1] the other
	for i := first; i < n; i++ {
		k := (n - 1 - i) % 2
		if !check[i] {
			allCheck[k] = false
		}
	}
	if allCheck[0] == allCheck[1] {
		return -1
	}
	toMove := sideAfter(n) // the side to move now; the other side made the last ply
	if allCheck[0] {
		return toMove // the side that made the last move checked all through: it loses, the side to move wins
	}
	return 3 - toMove
}

// sideAfter: the side to move after n plies from the start (Red moves first).
func sideAfter(n int) int8 {
	if n%2 == 0 {
		return red
	}
	return black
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
		g.hint = bestMove(context.Background(), g.p, 0, g.hist, g.check, g.calm, kit.Rand(uint64(len(g.Plies)), 9))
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
	p, lv, seed, n, calm := g.p, g.Level, g.rnd.Uint64(), len(g.Plies), g.calm
	hist := append([]uint64{}, g.hist...)
	check := append([]bool{}, g.check...)
	return func(ctx context.Context) func() {
		start := time.Now()
		m := bestMove(ctx, p, lv, hist, check, calm, kit.Rand(seed, 1))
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
	Cells   []int8   `json:"cells"` // 90 points, row 0 at Black's side: 0 empty, 1-7 Red, 9-15 Black (kind + 8)
	Turn    int8     `json:"turn"`  // 1 Red, 2 Black
	Moves   [][2]int `json:"moves"` // the legal moves [from, to] now
	Last    []int    `json:"last"`  // the last move: from, to
	Took    int      `json:"took"`  // the point where the last move took a piece, or -1
	Check   int      `json:"check"` // the point of the general in check, or -1
	Hint    []int    `json:"hint"`
	Lost    [3][]int `json:"lost"` // [side]: the kinds that side has lost
	Mode    string   `json:"mode"`
	Level   int      `json:"level"`
	Human   int      `json:"human"`
	Over    bool     `json:"over"`
	Winner  int8     `json:"winner"` // 1 Red, 2 Black, 0 none or a draw
	Draw    bool     `json:"draw"`
	Why     string   `json:"why"` // mate, stuck, chase, repeat, quiet
	CanUndo bool     `json:"canUndo"`
	Calm    int      `json:"calm"` // plies since the last capture
	Status  string   `json:"status"`
}

var fullSet = [8]int{0, 1, 2, 2, 2, 2, 2, 5}

func (g *state) View() any {
	p := &g.p
	v := view{Cells: append([]int8{}, p.b[:]...), Turn: p.turn, Moves: [][2]int{}, Last: append([]int{}, g.last...),
		Took: g.took, Check: -1, Hint: []int{}, Lost: [3][]int{{}, {}, {}}, Mode: g.Mode, Level: g.Level,
		Human: g.Human, Over: g.over(), Winner: g.win, Draw: g.draw != "", Why: g.why, CanUndo: len(g.Plies) > 0,
		Calm: g.calm}
	if v.Draw {
		v.Why = g.draw
	}
	if p.inCheck() {
		v.Check = int(p.gen[p.turn])
	}
	for _, s := range []int8{red, black} {
		n := p.count(s)
		for k := advisor; k <= soldier; k++ {
			for i := n[k]; i < fullSet[k]; i++ {
				v.Lost[s] = append(v.Lost[s], int(k))
			}
		}
	}
	if !v.Over {
		var buf [128]mv
		for _, m := range p.moves(buf[:0]) {
			v.Moves = append(v.Moves, [2]int{int(m.f), int(m.t)})
		}
	}
	if g.hint.f >= 0 {
		v.Hint = []int{int(g.hint.f), int(g.hint.t)}
	}
	v.Status = g.status()
	return v
}

var sideNames = [3]string{"", "Red", "Black"}

func (g *state) status() string {
	p := &g.p
	switch {
	case g.draw == "repeat":
		return "A draw: the same position came back a third time."
	case g.draw == "quiet":
		return "A draw: 60 moves each without a capture."
	case g.win != 0:
		why := map[string]string{
			"mate":  "Checkmate.",
			"stuck": "No move is left.",
			"chase": "The same position came back a third time, and " + sideNames[3-g.win] + " gave check with every move.",
		}[g.why]
		return g.winWord() + " " + why
	}
	s := ""
	if p.inCheck() {
		s = "Check. "
	}
	switch {
	case g.Mode == "tablet" && !g.humanToMove():
		return s + "The tablet thinks."
	case g.Mode == "two":
		return s + sideNames[p.turn] + " to move."
	}
	return s + "Your turn: tap a piece, then a marked point."
}

func (g *state) winWord() string {
	if g.Mode == "tablet" {
		if int(g.win) == g.Human {
			return "You win."
		}
		return "The tablet wins."
	}
	return sideNames[g.win] + " wins."
}
