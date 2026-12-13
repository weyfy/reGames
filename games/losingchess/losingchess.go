// Package losingchess is losing chess for the Games app: whoever loses every piece, or cannot move, wins. A
// capture is compulsory and the king is an ordinary piece. Against the tablet at four levels (its own search,
// search.go), two players at one tablet, or two tablets, with undo and a save after every move.
package losingchess

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/duo"
)

// Def lists the game.
func Def() kit.Def {
	return duo.Def(kit.Def{ID: "losingchess", Title: "Losing chess", Blurb: "Chess the other way round: give away all your pieces.",
		New: newGame, Load: load}, link)
}

const maxPlies = 1200

type opts struct {
	Mode  string `json:"mode"`  // tablet | two
	Side  string `json:"side"`  // tablet mode: the player's side, w | b | random
	Level int    `json:"level"` // 1..4
}

// saved is the save file's state. Moves are UCI; Load plays them again from the start, so only legal games load.
type saved struct {
	Moves  []string `json:"moves"`
	Mode   string   `json:"mode"`
	Human  string   `json:"human"`
	Level  int      `json:"level"`
	Result string   `json:"result"` // "", 1-0, 0-1, 1/2-1/2
	Reason string   `json:"reason"` // pieces, blocked, repetition, fifty, resign, agreed
}

type game struct {
	saved
	pos  []pos // pos[i] is the position before Moves[i]; one more than Moves
	sans []string
	keys []string
	rnd  *rand.Rand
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
	g := &game{rnd: kit.Rand(uint64(time.Now().UnixNano()), 17)}
	if err := kit.Decode(data, &g.saved); err != nil {
		return nil, err
	}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	result, reason := g.Result, g.Reason
	g.Result, g.Reason = "", ""
	if err := g.replay(); err != nil {
		return nil, err
	}
	if g.Result != "" && (result != g.Result || reason != g.Reason) {
		return nil, kit.Errorf("saved result does not fit")
	}
	if g.Result == "" && result != "" { // an end the rules do not see: resign, agreed draw
		ok := map[string]bool{"resign": result != "1/2-1/2", "agreed": result == "1/2-1/2" && g.Mode == "two"}[reason]
		if !ok || (result != "1-0" && result != "0-1" && result != "1/2-1/2") {
			return nil, kit.Errorf("saved result does not fit")
		}
		g.Result, g.Reason = result, reason
	}
	return g, nil
}

// replay builds every position from the start and Moves; it refuses an illegal move or a move after the end.
func (g *game) replay() error {
	if len(g.Moves) > maxPlies {
		return kit.Errorf("game too long")
	}
	p := startPos()
	moves := g.Moves
	g.Moves, g.pos, g.sans, g.keys = nil, []pos{p}, nil, []string{p.key()}
	for _, u := range moves {
		if g.Result != "" {
			return kit.Errorf("a move after the end of the game")
		}
		if err := g.push(u); err != nil {
			return err
		}
	}
	return nil
}

func (g *game) cur() *pos { return &g.pos[len(g.pos)-1] }

// win gives the result for a win of white or black.
func win(white bool) string {
	if white {
		return "1-0"
	}
	return "0-1"
}

// push plays one move by the rules and records the end of the game.
func (g *game) push(u string) error {
	p := g.cur()
	m, ok := p.find(u)
	if !ok {
		if p.mustTake() {
			return kit.Errorf("You must take: a capture is compulsory.")
		}
		return kit.Errorf("That move is not allowed.")
	}
	san := p.san(m)
	q := p.play(m)
	g.Moves = append(g.Moves, u)
	g.sans = append(g.sans, san)
	g.pos = append(g.pos, q)
	g.keys = append(g.keys, q.key())
	g.Result, g.Reason = "", ""
	switch {
	case q.pieces(q.white) == 0:
		g.Result, g.Reason = win(q.white), "pieces"
	case len(q.legal()) == 0:
		g.Result, g.Reason = win(q.white), "blocked"
	case q.half >= 100:
		g.Result, g.Reason = "1/2-1/2", "fifty"
	default:
		n := 0
		for _, k := range g.keys {
			if k == g.keys[len(g.keys)-1] {
				n++
			}
		}
		if n >= 3 {
			g.Result, g.Reason = "1/2-1/2", "repetition"
		}
	}
	if g.Result == "" && len(g.Moves) >= maxPlies { // the last move a save holds: whoever made it, the game ends
		g.Result, g.Reason = "1/2-1/2", "long"
	}
	return nil
}

func (g *game) pop() {
	n := len(g.Moves) - 1
	g.Moves, g.sans, g.pos, g.keys = g.Moves[:n], g.sans[:n], g.pos[:n+1], g.keys[:n+1]
	g.Result, g.Reason = "", ""
}

type action struct {
	Move   string `json:"move,omitempty"`
	Undo   bool   `json:"undo,omitempty"`
	Resign bool   `json:"resign,omitempty"`
	Draw   bool   `json:"draw,omitempty"`
}

func (g *game) humanToMove() bool {
	return g.Mode == "two" || (g.cur().white == (g.Human == "w"))
}

func (g *game) Act(raw json.RawMessage) error {
	var a action
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	switch {
	case a.Move != "":
		if g.Result != "" {
			return kit.Errorf("The game is over. Undo a move or start a new game.")
		}
		if !g.humanToMove() {
			return kit.Errorf("The tablet is to move.")
		}
		if len(g.Moves) >= maxPlies {
			return kit.Errorf("game too long")
		}
		return g.push(a.Move)
	case a.Undo:
		return g.undo()
	case a.Resign:
		if g.Result != "" {
			return kit.Errorf("The game is over.")
		}
		loser := g.cur().white
		if g.Mode == "tablet" {
			loser = g.Human == "w"
		}
		g.Result, g.Reason = win(!loser), "resign"
	case a.Draw:
		if g.Result != "" || g.Mode != "two" {
			return kit.Errorf("A draw needs two players.")
		}
		g.Result, g.Reason = "1/2-1/2", "agreed"
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

func (g *game) undo() error {
	if len(g.Moves) == 0 {
		return kit.Errorf("Nothing to undo.")
	}
	if g.Mode == "two" {
		g.pop()
		return nil
	}
	// Against the tablet: back to the player's turn, at least one of the player's moves undone.
	humanWhite := g.Human == "w"
	n := len(g.Moves)
	for n > 0 {
		n--
		if g.pos[n].white == humanWhite {
			break
		}
	}
	if g.pos[n].white != humanWhite {
		return kit.Errorf("Nothing of yours to undo.")
	}
	for len(g.Moves) > n {
		g.pop()
	}
	return nil
}

func (g *game) Save() ([]byte, error) { return json.Marshal(g.saved) }

// Think: the tablet's move, when it is the tablet's turn.
func (g *game) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.Result != "" || g.humanToMove() {
		return nil
	}
	p, lv, seed := *g.cur(), g.Level, g.rnd.Uint64()
	return func(ctx context.Context) func() {
		start := time.Now()
		m, _ := search(ctx, p, lv, kit.Rand(seed, 3))
		if m == (move{}) || ctx.Err() != nil {
			return nil
		}
		// A short pause: the player sees the own move drawn before the answer.
		if d := 400*time.Millisecond - time.Since(start); d > 0 {
			select {
			case <-time.After(d):
			case <-ctx.Done():
				return nil
			}
		}
		return func() {
			if g.Result == "" {
				g.push(m.uci())
			}
		}
	}
}

// The view: what the screen draws. The chess board (../chess/Board.qml) reads board, legal, last and check.
type view struct {
	Board   [64]string          `json:"board"` // a1 first; "P" white pawn, "n" black knight, "" empty
	White   bool                `json:"white"` // white to move
	Mode    string              `json:"mode"`
	Human   string              `json:"human"`
	Level   int                 `json:"level"`
	Legal   map[string][]string `json:"legal"` // from square -> target squares
	Promo   []string            `json:"promo"` // "e7e8": these moves ask for a piece
	Must    bool                `json:"must"`  // the side to move has a capture and must take
	Last    []string            `json:"last"`  // the last move's two squares
	Check   string              `json:"check"` // always empty: there is no check
	Moves   []string            `json:"moves"` // SAN
	Result  string              `json:"result"`
	Reason  string              `json:"reason"` // the end: resign, pieces, …; "" while the game runs
	Status  string              `json:"status"`
	Left    [2]int              `json:"left"`   // pieces on the board: white, black
	TakenW  string              `json:"takenW"` // white pieces that are off the board
	TakenB  string              `json:"takenB"` // black pieces that are off the board
	CanUndo bool                `json:"canUndo"`
}

var reasons = map[string]string{"pieces": "No pieces left", "blocked": "No move left",
	"repetition": "Draw: the same position three times", "fifty": "Draw: fifty moves without a capture or pawn move",
	"resign": "Resigned", "agreed": "Draw agreed", "long": "Draw: the game ran too long"}

func (g *game) View() any {
	p := g.cur()
	v := view{White: p.white, Mode: g.Mode, Human: g.Human, Level: g.Level, Legal: map[string][]string{},
		Moves: g.sans, Result: g.Result, Reason: g.Reason, Promo: []string{}, Last: []string{}}
	if v.Moves == nil {
		v.Moves = []string{}
	}
	for s := range p.b {
		v.Board[s] = letter(p.b[s])
	}
	v.Must = g.Result == "" && p.mustTake()
	if g.Result == "" && g.humanToMove() {
		for _, m := range p.legal() {
			f, t := sqName(m.from), sqName(m.to)
			if m.promo != 0 {
				if m.promo != queen {
					continue
				}
				v.Promo = append(v.Promo, f+t)
			}
			v.Legal[f] = append(v.Legal[f], t)
		}
	}
	if n := len(g.Moves); n > 0 {
		v.Last = []string{g.Moves[n-1][:2], g.Moves[n-1][2:4]}
	}
	side := map[bool]string{true: "White", false: "Black"}
	switch {
	case g.Result == "1/2-1/2":
		v.Status = reasons[g.Reason] + "."
	case g.Result != "" && g.Reason == "resign":
		v.Status = side[g.Result != "1-0"] + " resigned. " + side[g.Result == "1-0"] + " wins."
	case g.Result != "":
		v.Status = side[g.Result == "1-0"] + " wins: " + map[string]string{"pieces": "no pieces left", "blocked": "no move left"}[g.Reason] + "."
	case g.Mode == "tablet" && !g.humanToMove():
		v.Status = "The tablet thinks."
	case g.Mode == "tablet":
		v.Status = "Your move."
		if v.Must {
			v.Status = "You must take."
		}
	default:
		v.Status = side[p.white] + " to move."
		if v.Must {
			v.Status = side[p.white] + " must take."
		}
	}
	// Taken pieces: the start set minus what is on the board (promotions can make this uneven; never negative).
	count := map[int8]int{}
	for _, x := range p.b {
		count[x]++
	}
	v.Left = [2]int{p.pieces(true), p.pieces(false)}
	full := map[int8]int{king: 1, queen: 1, rook: 2, bishop: 2, knight: 2, pawn: 8}
	var tw, tb strings.Builder
	for _, k := range []int8{king, queen, rook, bishop, knight, pawn} {
		for i := count[k]; i < full[k]; i++ {
			tw.WriteString(letter(k))
		}
		for i := count[-k]; i < full[k]; i++ {
			tb.WriteString(letter(-k))
		}
	}
	v.TakenW, v.TakenB = tw.String(), tb.String()
	v.CanUndo = len(g.Moves) > 0 && (g.Mode == "two" || slices.ContainsFunc(g.pos[:len(g.Moves)], func(q pos) bool { return q.white == (g.Human == "w") }))
	return v
}
