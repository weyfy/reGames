// Package goose is the old race of 63 fields in a spiral with two dice, for 2 to 6 players. It is pure luck.
//
// Rules (the traditional game; rules.md says where houses differ):
//   - Every player has one goose; all start before field 1. A turn throws two dice; the goose moves the sum.
//   - Goose fields 5, 9, 14, 18, 23, 27, 32, 36, 41, 45, 50, 54 and 59 move the same throw once more, and again
//     from the next goose field.
//   - A throw of 6 and 3 from the start goes to field 26; 5 and 4 goes to field 53.
//   - 6, the bridge: on to 12. 19, the inn: miss one turn. 31, the well, and 52, the prison: wait until another
//     goose lands there; that goose waits and the first is free. 42, the maze: back to 30. 58, death: back to
//     the start.
//   - A goose that ends on a field with another goose sends that goose to the field the mover came from.
//   - 63 needs the exact throw: the rest counts back from 63. A goose field met on the way back moves the
//     throw back once more.
//   - The app's rule: when every goose still racing waits in the well or the prison, the one that has waited
//     longest is free and throws.
//   - The first goose on 63 wins; with more than two players the others may play on for the places.
//
// The tablet may play any seat; it only throws. Real dice: a person throws for it and taps the numbers.
package goose

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"sort"
	"strings"

	"gamespaper/kit"
	"gamespaper/kit/duo"
	"gamespaper/kit/table"
)

// Def lists the game.
func Def() kit.Def {
	return duo.Def(kit.Def{ID: "goose", Title: "Goose race", Blurb: "Two dice, 63 fields: fly on the geese, mind the well and death.",
		New: newGame, Load: load}, link)
}

// Fields and their kinds.
const (
	End      = 63
	Bridge   = 6
	BridgeTo = 12
	Inn      = 19
	Well     = 31
	Maze     = 42
	MazeTo   = 30
	Prison   = 52
	Death    = 58
	maxUndo  = 80
)

// Finish rules.
const (
	First  = "first"  // the game ends at the first goose on 63
	Places = "places" // the others race on for the places
)

// Kinds of field, as the view names them.
const (
	KStart  = "start"
	KGoose  = "goose"
	KBridge = "bridge"
	KInn    = "inn"
	KWell   = "well"
	KMaze   = "maze"
	KPrison = "prison"
	KDeath  = "death"
	KEnd    = "end"
)

// Geese are the goose fields.
var Geese = []int{5, 9, 14, 18, 23, 27, 32, 36, 41, 45, 50, 54, 59}

// Kinds is the kind of each field 0..63; "" for a plain field.
var Kinds = func() []string {
	k := make([]string, End+1)
	for _, f := range Geese {
		k[f] = KGoose
	}
	k[0], k[Bridge], k[Inn], k[Well], k[Maze], k[Prison], k[Death], k[End] = KStart, KBridge, KInn, KWell, KMaze, KPrison, KDeath, KEnd
	return k
}()

// IsGoose tells whether field f is a goose field.
func IsGoose(f int) bool { return f >= 0 && f <= End && Kinds[f] == KGoose }

// waits: a goose on field f waits there for another goose.
func waits(f int) bool { return f == Well || f == Prison }

var rules = table.Rules{Min: 2, Max: 6, PerSide: 2}

// core is one position: what undo restores.
type core struct {
	Pos   []int  `json:"pos"`   // per player: 0 before the board, 1..63
	Held  []int  `json:"held"`  // per player: 0 free; k > 0: waits in the well or the prison since move k
	Miss  []int  `json:"miss"`  // per player: turns still to miss at the inn, 0 or 1
	Place []int  `json:"place"` // per player: 0 racing, else the place reached (1 wins)
	Turn  int    `json:"turn"`  // whose turn
	Dice  []int  `json:"dice"`  // the last throw, empty before the first
	Last  []int  `json:"last"`  // the last move: player, from, to; empty before the first
	Sent  []int  `json:"sent"`  // the goose the last move sent back: player, to; or empty
	Text  string `json:"text"`
	Won   int    `json:"won"` // the first goose on 63, or -1
	Over  bool   `json:"over"`
	Moves int    `json:"moves"`
}

type state struct {
	Players []table.Player `json:"players"`
	Dice    string         `json:"dice"`
	Finish  string         `json:"finish"`
	Now     core           `json:"now"`
	Undo    []core         `json:"undo"`
	rnd     *rand.Rand
}

type options struct {
	Players []table.Player `json:"players"`
	Dice    string         `json:"dice"`
	Finish  string         `json:"finish"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{Dice: table.DiceReal, Finish: First}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	o.Players = table.Seats(o.Players, table.Defaults(2))
	if o.Finish == "" {
		o.Finish = First
	}
	g := &state{Players: table.Ordered(o.Players), Dice: o.Dice, Finish: o.Finish, rnd: rnd}
	if err := g.checkSetup(); err != nil {
		return nil, err
	}
	n := len(g.Players)
	g.Now = core{Pos: make([]int, n), Held: make([]int, n), Miss: make([]int, n), Place: make([]int, n),
		Dice: []int{}, Last: []int{}, Sent: []int{}, Won: -1}
	g.Undo = []core{}
	g.Now.Text = table.Name(0) + " begins."
	return g, nil
}

func (g *state) checkSetup() error {
	if err := rules.Check(g.Players); err != nil {
		return err
	}
	if err := table.CheckDice(g.Dice); err != nil {
		return err
	}
	if g.Finish != First && g.Finish != Places {
		return kit.Errorf("bad finish rule")
	}
	return nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.checkSetup(); err != nil {
		return nil, err
	}
	if len(g.Undo) > maxUndo {
		return nil, kit.Errorf("too many undo steps")
	}
	for _, c := range append([]core{g.Now}, g.Undo...) {
		if err := g.checkCore(c); err != nil {
			return nil, err
		}
	}
	if g.Undo == nil {
		g.Undo = []core{}
	}
	g.rnd = table.Reseed(g.Now.Moves)
	return g, nil
}

// checkCore tests a position from a file: every number in its range and the parts agreeing with each other.
func (g *state) checkCore(c core) error {
	n := len(g.Players)
	if len(c.Pos) != n || len(c.Held) != n || len(c.Miss) != n || len(c.Place) != n || c.Turn < 0 || c.Turn >= n ||
		c.Won < -1 || c.Won >= n || c.Moves < 0 || c.Moves > 1<<30 || len(c.Text) > 600 {
		return kit.Errorf("bad position")
	}
	if len(c.Dice) != 0 && (len(c.Dice) != 2 || c.Dice[0] < 1 || c.Dice[0] > 6 || c.Dice[1] < 1 || c.Dice[1] > 6) {
		return kit.Errorf("bad dice")
	}
	if len(c.Last) != 0 && (len(c.Last) != 3 || c.Last[0] < 0 || c.Last[0] >= n || c.Last[1] < 0 || c.Last[1] > End ||
		c.Last[2] < 0 || c.Last[2] > End) {
		return kit.Errorf("bad last move")
	}
	if len(c.Sent) != 0 && (len(c.Sent) != 2 || c.Sent[0] < 0 || c.Sent[0] >= n || c.Sent[1] < 0 || c.Sent[1] > End) {
		return kit.Errorf("bad last move")
	}
	racing, seen, taken := 0, map[int]bool{}, map[int]bool{}
	for p := range n {
		x, h, m, pl := c.Pos[p], c.Held[p], c.Miss[p], c.Place[p]
		if x < 0 || x > End || h < 0 || h > c.Moves || m < 0 || m > 1 || pl < 0 || pl > n || seen[pl] && pl > 0 {
			return kit.Errorf("bad goose")
		}
		seen[pl] = true
		// No goose stays on the bridge, the maze or death; two share only the start, the well, the prison and 63.
		if x == Bridge || x == Maze || x == Death || taken[x] && x != 0 && x != End && !waits(x) {
			return kit.Errorf("bad goose")
		}
		taken[x] = true
		if h > 0 && !waits(x) || m > 0 && x != Inn || (x == End) != (pl > 0) && !(pl == n && c.Over) {
			return kit.Errorf("bad goose")
		}
		if pl == 0 {
			racing++
		} else if pl > 0 && h+m > 0 {
			return kit.Errorf("bad goose")
		}
		if (pl == 1) != (c.Won == p) {
			return kit.Errorf("bad winner")
		}
	}
	for pl := 1; pl <= n-racing; pl++ {
		if !seen[pl] {
			return kit.Errorf("bad places")
		}
	}
	switch {
	case c.Over != (c.Won >= 0 && (g.Finish == First || racing == 0)):
		return kit.Errorf("bad end")
	case g.Finish == First && n-racing > 1:
		return kit.Errorf("bad places")
	case !c.Over && (c.Place[c.Turn] > 0 || c.Held[c.Turn] > 0):
		return kit.Errorf("bad turn")
	case g.Finish == Places && !c.Over && racing < 2:
		return kit.Errorf("bad end")
	}
	return nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) push() {
	g.Undo = append(g.Undo, copyCore(g.Now))
	if len(g.Undo) > maxUndo {
		g.Undo = g.Undo[1:]
	}
}

func copyCore(c core) core {
	d := c
	for _, s := range []*[]int{&d.Pos, &d.Held, &d.Miss, &d.Place, &d.Dice, &d.Last, &d.Sent} {
		*s = append([]int{}, (*s)...)
	}
	return d
}

func (g *state) pop() {
	g.Now = g.Undo[len(g.Undo)-1]
	g.Undo = g.Undo[:len(g.Undo)-1]
}

// Step is one stage of a move, for the sentence after the throw.
type Step struct {
	Kind string // KGoose, KBridge, KMaze, KDeath, "first", "back" (past 63 and back), "goose back"
	To   int
}

// Path is where a goose on field from goes with dice a and b, before the field it ends on acts on other
// geese: the end field and the stages on the way.
func Path(from, a, b int) (int, []Step) {
	t := a + b
	if from == 0 && (a == 6 && b == 3 || a == 3 && b == 6) {
		return 26, []Step{{"first", 26}}
	}
	if from == 0 && (a == 5 && b == 4 || a == 4 && b == 5) {
		return 53, []Step{{"first", 53}}
	}
	var way []Step
	x := from + t
	for {
		if x > End {
			x = 2*End - x
			way = append(way, Step{"back", x})
			if IsGoose(x) {
				x = max(0, x-t)
				way = append(way, Step{"goose back", x})
			}
			break
		}
		if !IsGoose(x) {
			break
		}
		way = append(way, Step{KGoose, x + t})
		x += t
	}
	switch x {
	case Bridge:
		x = BridgeTo
		way = append(way, Step{KBridge, x})
	case Maze:
		x = MazeTo
		way = append(way, Step{KMaze, x})
	case Death:
		x = 0
		way = append(way, Step{KDeath, x})
	}
	return x, way
}

// first: the field the throw reaches before goose fields and the bounce act, for the sentence.
func first(from, a, b int) int {
	if x := from + a + b; x <= End {
		return x
	}
	return End
}

// throw plays dice a and b for the player to move.
func (g *state) throw(a, b int) {
	c := &g.Now
	p := c.Turn
	n := len(g.Players)
	from := c.Pos[p]
	to, way := Path(from, a, b)
	me := table.Name(p)
	var s strings.Builder
	fmt.Fprintf(&s, "%s: %d and %d", me, a, b)
	if len(way) > 0 && way[0].Kind == "first" {
		fmt.Fprintf(&s, ", a first throw, to field %d", to)
	} else {
		r := first(from, a, b)
		if from+a+b > End {
			fmt.Fprintf(&s, " to 63, %d too many", from+a+b-End)
		} else {
			fmt.Fprintf(&s, " to field %d", r)
		}
		for _, st := range way {
			switch st.Kind {
			case KGoose:
				if st.To > End {
					fmt.Fprintf(&s, ", a goose, on to 63, %d too many", st.To-End)
				} else {
					fmt.Fprintf(&s, ", a goose, on to %d", st.To)
				}
			case "back":
				fmt.Fprintf(&s, ", back to %d", st.To)
			case "goose back":
				fmt.Fprintf(&s, ", a goose, back to %d", st.To)
			case KBridge:
				fmt.Fprintf(&s, ", the bridge, on to %d", st.To)
			case KMaze:
				fmt.Fprintf(&s, ", the maze, back to %d", st.To)
			case KDeath:
				s.WriteString(", death, back to the start")
			}
		}
	}
	c.Moves++
	c.Dice = []int{a, b}
	c.Last = []int{p, from, to}
	c.Sent = []int{}
	c.Pos[p] = to
	c.Held[p], c.Miss[p] = 0, 0
	var after []string
	switch {
	case waits(to):
		word := "the well"
		if to == Prison {
			word = "the prison"
		}
		fmt.Fprintf(&s, ", %s: waits", word)
		for q := range n {
			if q != p && c.Pos[q] == to && c.Held[q] > 0 {
				c.Held[q] = 0
				after = append(after, table.Name(q)+" is free.")
			}
		}
		c.Held[p] = c.Moves
	case to == End:
		place := 1
		for q := range n {
			if c.Place[q] > 0 {
				place++
			}
		}
		c.Place[p] = place
		if place == 1 {
			c.Won = p
			after = append(after, me+" wins.")
		} else {
			after = append(after, fmt.Sprintf("%s takes place %d.", me, place))
		}
	case to > 0:
		if to == Inn {
			c.Miss[p] = 1
			s.WriteString(", the inn: misses a turn")
		}
		for q := range n {
			if q != p && c.Pos[q] == to {
				c.Pos[q], c.Miss[q], c.Held[q] = from, 0, 0
				c.Sent = []int{q, from}
				if from == 0 {
					after = append(after, table.Name(q)+" goes back to the start.")
				} else {
					after = append(after, fmt.Sprintf("%s goes back to field %d.", table.Name(q), from))
				}
				break
			}
		}
	}
	s.WriteString(".")
	for _, x := range after {
		s.WriteString(" " + x)
	}
	racing := 0
	last := -1
	for q := range n {
		if c.Place[q] == 0 {
			racing++
			last = q
		}
	}
	switch {
	case c.Won >= 0 && g.Finish == First:
		c.Over = true
	case racing == 1:
		c.Place[last], c.Held[last], c.Miss[last] = n, 0, 0
		c.Over = true
		fmt.Fprintf(&s, " %s takes the last place.", table.Name(last))
	default:
		s.WriteString(g.next())
	}
	c.Text = s.String()
}

// next gives the turn to the next goose that can throw and says who that is. A goose at the inn misses one
// turn. When every goose still racing waits in the well or the prison, the one that has waited longest is
// free (the app's rule).
func (g *state) next() string {
	c := &g.Now
	n := len(g.Players)
	var s strings.Builder
	p := c.Turn
	for range 2 * n {
		p = (p + 1) % n
		switch {
		case c.Place[p] > 0 || c.Held[p] > 0:
			continue
		case c.Miss[p] > 0:
			c.Miss[p]--
			fmt.Fprintf(&s, " %s misses a turn at the inn.", table.Name(p))
			continue
		}
		c.Turn = p
		fmt.Fprintf(&s, " Now %s.", table.Name(p))
		return s.String()
	}
	best := -1
	for q := range n {
		if c.Place[q] == 0 && c.Held[q] > 0 && (best < 0 || c.Held[q] < c.Held[best]) {
			best = q
		}
	}
	c.Held[best] = 0
	c.Turn = best
	fmt.Fprintf(&s, " All wait: %s has waited longest, is free and throws.", table.Name(best))
	return s.String()
}

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Roll *[]int `json:"roll"` // the two dice a person threw; empty: the tablet throws
		Undo bool   `json:"undo"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	c := &g.Now
	switch {
	case a.Undo:
		if !g.canUndo() {
			return kit.Errorf("nothing to undo")
		}
		g.pop()
		for len(g.Undo) > 0 && !g.personActs(g.Now) {
			g.pop()
		}
		return nil
	case c.Over:
		return kit.Errorf("the game is over")
	case a.Roll != nil:
		if g.Players[c.Turn].Tablet && g.Dice != table.DiceReal {
			return kit.Errorf("wait for the tablet")
		}
		d := *a.Roll
		if len(d) == 0 && g.Dice == table.DiceTablet {
			d = []int{table.Roll(g.rnd), table.Roll(g.rnd)}
		} else if g.Dice == table.DiceTablet {
			return kit.Errorf("the tablet throws in this game")
		}
		if len(d) != 2 || d[0] < 1 || d[0] > 6 || d[1] < 1 || d[1] > 6 {
			return kit.Errorf("two dice, each 1 to 6")
		}
		g.push()
		g.throw(d[0], d[1])
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

// personActs: in position c a person acts (a person's turn, or any turn with real dice).
func (g *state) personActs(c core) bool {
	return !c.Over && (!g.Players[c.Turn].Tablet || g.Dice == table.DiceReal)
}

func (g *state) canUndo() bool {
	for _, c := range g.Undo {
		if g.personActs(c) {
			return true
		}
	}
	return false
}

// Think: a tablet seat throws for itself when the tablet throws, after a pause the people can follow.
func (g *state) Think() func(ctx context.Context) func() {
	c := g.Now
	if c.Over || !g.Players[c.Turn].Tablet || g.Dice == table.DiceReal {
		return nil
	}
	n := c.Moves
	return func(ctx context.Context) func() {
		if !table.Wait(ctx) {
			return nil
		}
		return func() {
			if g.Now.Moves != n || g.Now.Over {
				return
			}
			g.push()
			g.throw(table.Roll(g.rnd), table.Roll(g.rnd))
		}
	}
}

// rank orders the players: by place, then the geese still racing by field, further first; equal fields keep
// seat order.
func (g *state) rank(c core) []int {
	out := make([]int, len(g.Players))
	for p := range out {
		out[p] = p
	}
	key := func(p int) int {
		if c.Place[p] > 0 {
			return 1000 - c.Place[p]
		}
		return c.Pos[p]
	}
	sort.SliceStable(out, func(i, j int) bool { return key(out[i]) > key(out[j]) })
	return out
}

type playerView struct {
	table.Player
	At    int  `json:"at"`
	Held  bool `json:"held"`
	Miss  bool `json:"miss"`
	Place int  `json:"place"`
}

type view struct {
	Players []playerView `json:"players"`
	Fields  []string     `json:"fields"`
	Turn    int          `json:"turn"`
	Thrown  []int        `json:"thrown"`
	Roll    bool         `json:"roll"` // a person enters or taps the throw now
	Dice    string       `json:"dice"`
	Finish  string       `json:"finish"`
	Last    []int        `json:"last"`
	Sent    []int        `json:"sent"`
	Text    string       `json:"text"`
	Prompt  string       `json:"prompt"`
	Won     int          `json:"won"`
	Over    bool         `json:"over"`
	Rank    []int        `json:"rank"`
	Moves   int          `json:"moves"`
	CanUndo bool         `json:"canUndo"`
}

func (g *state) View() any {
	c := g.Now
	v := view{Fields: Kinds, Turn: c.Turn, Thrown: c.Dice, Dice: g.Dice, Finish: g.Finish, Last: c.Last, Sent: c.Sent,
		Text: c.Text, Won: c.Won, Over: c.Over, Rank: g.rank(c), Moves: c.Moves, CanUndo: g.canUndo()}
	for p, pl := range g.Players {
		v.Players = append(v.Players, playerView{Player: pl, At: c.Pos[p], Held: c.Held[p] > 0, Miss: c.Miss[p] > 0,
			Place: c.Place[p]})
	}
	me := table.Name(c.Turn)
	tab := g.Players[c.Turn].Tablet
	v.Roll = !v.Over && (!tab || g.Dice == table.DiceReal)
	switch {
	case v.Over && g.Finish == Places && len(g.Players) > 2:
		v.Prompt = table.Name(c.Won) + " wins; the places are set."
	case v.Over:
		v.Prompt = table.Name(c.Won) + " wins."
	case tab && g.Dice == table.DiceReal:
		v.Prompt = "Throw for " + me + ", tap the two numbers."
	case tab:
		v.Prompt = me + " (tablet) throws."
	case g.Dice == table.DiceTablet:
		v.Prompt = me + ": tap \"Roll\"."
	default:
		v.Prompt = me + ": throw, tap the two numbers."
	}
	return v
}
