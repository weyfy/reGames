// Package draughts is the old game of draughts (checkers) on three boards: 8 by 8 with English rules (short
// kings, any capture line) or German rules (flying kings, the most pieces must be taken); the large board of 10
// by 10 (flying kings, men capture backward, the most pieces); and Turkish draughts on all 64 squares, along rows
// and columns. One engine plays all four from a rule table (engine.go). Rules and sources: rules.md. The tablet
// searches with negamax and alpha-beta pruning (own code, search.go).
package draughts

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/duo"
)

// Def lists the game.
func Def() kit.Def {
	return duo.Def(kit.Def{ID: "draughts", Title: "Draughts", Blurb: "8 by 8, 10 by 10 or Turkish. Against the tablet, a friend or two tablets.",
		New: newGame, Load: load}, link)
}

const (
	levels   = 4
	maxPlies = 3000
	maxPath  = 24
)

// ---- the game ----

type state struct {
	Mode  string  `json:"mode"`  // "tablet" or "two"
	Level int     `json:"level"` // 1..4, only for "tablet"
	Human int     `json:"human"` // 1 or 2: the player's side against the tablet (1 moves first)
	Rules string  `json:"rules"` // "german", "english" (8 by 8), "international" (10 by 10) or "turkish"
	Plies [][]int `json:"plies"` // each turn as its path of squares
	p     pos
	legal []move
	last  move
	reps  map[string]int
	quiet int
	end   string // "", "nomove", "lone", "repeat", "quiet", "long", "kings"
	win   int8
	hint  []int
	rnd   *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode  string `json:"mode"`
		Level int    `json:"level"`
		Human int    `json:"human"`
		Rules string `json:"rules"`
	}{Mode: "tablet", Level: 2, Human: 1, Rules: "german"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Mode: o.Mode, Level: o.Level, Human: o.Human, Rules: o.Rules, Plies: [][]int{}, rnd: rnd}
	if err := g.check(); err != nil {
		return nil, err
	}
	g.reset()
	return g, nil
}

func (g *state) check() error {
	if _, ok := variantOf(g.Rules); !ok || (g.Mode != "tablet" && g.Mode != "two") || g.Level < 1 || g.Level > levels ||
		(g.Human != 1 && g.Human != 2) {
		return kit.Errorf("bad settings")
	}
	return nil
}

func (g *state) reset() {
	vi, _ := variantOf(g.Rules)
	g.p = newPos(vi)
	g.legal = g.p.moves()
	g.last = move{}
	g.reps = map[string]int{g.p.key(): 1}
	g.quiet, g.end, g.win, g.hint = 0, "", 0, nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.check(); err != nil {
		return nil, err
	}
	if len(g.Plies) > maxPlies {
		return nil, kit.Errorf("too many moves")
	}
	plies := g.Plies
	g.Plies = [][]int{}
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

func (g *state) over() bool { return g.end != "" }

func same(a []int8, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if int(a[i]) != b[i] {
			return false
		}
	}
	return true
}

// play checks and applies one turn, given as its path.
func (g *state) play(path []int) error {
	if g.over() {
		return kit.Errorf("the game is over")
	}
	if len(path) < 2 || len(path) > maxPath {
		return kit.Errorf("not a legal move")
	}
	var m *move
	for i := range g.legal {
		if same(g.legal[i].path, path) {
			m = &g.legal[i]
			break
		}
	}
	if m == nil {
		if len(g.legal) > 0 && len(g.legal[0].caps) > 0 {
			return kit.Errorf("a capture is compulsory")
		}
		return kit.Errorf("not a legal move")
	}
	man := !isKing(g.p.b[m.path[0]])
	g.p.do(*m)
	g.last = *m
	g.Plies = append(g.Plies, append([]int{}, path...))
	g.hint = nil
	if man || len(m.caps) > 0 {
		g.quiet = 0
	} else {
		g.quiet++
	}
	g.legal = g.p.moves()
	k := g.p.key()
	g.reps[k]++
	lone := g.lone()
	switch {
	case lone > 0:
		g.end, g.win = "lone", 3-lone
	case lone < 0:
		g.end = "kings"
	case len(g.legal) == 0:
		g.end, g.win = "nomove", 3-g.p.turn
	case g.reps[k] >= 3:
		g.end = "repeat"
	case g.quiet >= g.p.vt().quiet:
		g.end = "quiet"
	case len(g.Plies) >= maxPlies:
		g.end = "long"
	}
	return nil
}

// lone: under Turkish rules, the side that has one piece left against a king of the other has lost: 1 or 2.
// One king against one king: -1, a draw. Else 0.
func (g *state) lone() int8 {
	if !g.p.vt().lone {
		return 0
	}
	return lone(&g.p)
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
		// The hint ends within turnLimit (search.go), as the tablet's turn does, with the best move found by then.
		m, _ := search(context.Background(), g.p, 0, g.rnd)
		g.hint = nil
		for _, q := range m.path {
			g.hint = append(g.hint, int(q))
		}
		return nil
	case a.Move != nil:
		return g.play(a.Move)
	}
	return kit.Errorf("unknown action")
}

// undo takes back the last turn; against the tablet, back to the player's own turn.
func (g *state) undo() error {
	if len(g.Plies) == 0 {
		return kit.Errorf("nothing to undo")
	}
	g.rebuild(len(g.Plies) - 1)
	for g.Mode == "tablet" && len(g.Plies) > 0 && !g.humanToMove() {
		g.rebuild(len(g.Plies) - 1)
	}
	return nil
}

func (g *state) rebuild(n int) {
	plies := g.Plies[:n]
	g.Plies = [][]int{}
	g.reset()
	for _, pl := range plies {
		g.play(pl)
	}
}

// Think: the tablet's turn.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.over() || g.humanToMove() {
		return nil
	}
	p, lv, seed, n := g.p, g.Level, g.rnd.Uint64(), len(g.Plies)
	return func(ctx context.Context) func() {
		start := time.Now()
		m, _ := search(ctx, p, lv, kit.Rand(seed, 1))
		if m.path == nil || ctx.Err() != nil {
			return nil
		}
		if d := 600*time.Millisecond - time.Since(start); d > 0 {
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
			path := make([]int, len(m.path))
			for i, q := range m.path {
				path[i] = int(q)
			}
			g.play(path)
		}
	}
}

// ---- the view ----

type view struct {
	Cells   []int8    `json:"cells"` // n*n squares, row by row
	Size    int       `json:"size"`  // squares on a side: 8 or 10
	Turn    int8      `json:"turn"`
	Rules   string    `json:"rules"`
	Moves   [][]int   `json:"moves"`   // the legal turns as paths
	Capture bool      `json:"capture"` // a capture is compulsory now
	Last    []int     `json:"last"`    // the last turn's path, [] at the start
	Caught  []int     `json:"caught"`  // the squares of the pieces it captured
	Hint    []int     `json:"hint"`
	Count   [2][2]int `json:"count"` // men and kings of players 1 and 2
	Mode    string    `json:"mode"`
	Level   int       `json:"level"`
	Human   int       `json:"human"`
	Over    bool      `json:"over"`
	Winner  int8      `json:"winner"`
	End     string    `json:"end"`
	CanUndo bool      `json:"canUndo"`
	Status  string    `json:"status"`
}

func ints(a []int8) []int {
	out := make([]int, len(a))
	for i, q := range a {
		out[i] = int(q)
	}
	return out
}

func (g *state) View() any {
	p := &g.p
	n := p.vt().n
	v := view{Cells: p.b[:n*n], Size: n, Turn: p.turn, Rules: g.Rules, Moves: [][]int{}, Last: ints(g.last.path),
		Caught: ints(g.last.caps), Hint: []int{}, Mode: g.Mode, Level: g.Level, Human: g.Human, Over: g.over(),
		Winner: g.win, End: g.end, CanUndo: len(g.Plies) > 0}
	if g.hint != nil {
		v.Hint = g.hint
	}
	for s := int8(1); s <= 2; s++ {
		m, k := p.count(s)
		v.Count[s-1] = [2]int{m, k}
	}
	if !v.Over {
		for _, m := range g.legal {
			v.Moves = append(v.Moves, ints(m.path))
		}
		v.Capture = len(g.legal) > 0 && len(g.legal[0].caps) > 0
	}
	v.Status = g.status()
	return v
}

// name: in two-player games "{1}" or "{2}"; the page puts in the colour's name.
func (g *state) name(s int8) string {
	if g.Mode == "tablet" {
		if int(s) == g.Human {
			return "You"
		}
		return "The tablet"
	}
	return [3]string{"", "{1}", "{2}"}[s]
}

func (g *state) status() string {
	switch g.end {
	case "nomove", "lone":
		lost := 3 - g.win
		m, k := g.p.count(lost)
		why := "no move left."
		switch {
		case g.end == "lone":
			why = "one piece left against a king."
		case m+k == 0:
			why = "no pieces left."
		}
		if g.Mode == "tablet" {
			if int(g.win) == g.Human {
				return "You win: the tablet has " + why
			}
			return "The tablet wins: you have " + why
		}
		return g.name(g.win) + " wins: " + g.name(lost) + " has " + why
	case "repeat":
		return "Draw: the same position came three times."
	case "kings":
		return "Draw: one king against one king."
	case "quiet":
		return "Draw: " + strconv.Itoa(g.p.vt().quiet/2) + " moves each without a capture or a man moving."
	case "long":
		return "Draw: the game is too long."
	}
	if g.Mode == "tablet" && !g.humanToMove() {
		return "The tablet thinks."
	}
	who := g.name(g.p.turn) + " to move"
	if g.Mode == "tablet" {
		who = "Your turn"
	}
	if len(g.legal) > 0 && len(g.legal[0].caps) > 0 {
		if g.p.vt().most && len(g.legal[0].caps) > 1 {
			return who + ": a capture is compulsory, and the one that takes the most."
		}
		return who + ": a capture is compulsory."
	}
	return who + "."
}
