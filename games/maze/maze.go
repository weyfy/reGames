// Package maze is a maze to draw through: square cells with walls, a start and a goal. The player draws a way
// from the start; the way goes from cell to cell, never through a wall, and the maze is done when the way
// reaches the goal.
//
// The page turns the line under the pen into steps from cell to cell and sends them in pieces ({"line": [...]},
// the first cell the way's end). The game checks each step: a side neighbour, no wall between, inside the maze.
// A step onto a cell of the way takes the way back to that cell; a step into a wall ends the piece there.
//
// Rules source: the traditional pen-and-paper maze. The mazes come from the game's own generator (gen.go).
package maze

import (
	"encoding/json"
	"hash/fnv"
	"math/rand/v2"
	"slices"
	"strconv"
	"time"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "maze", Title: "Maze", Blurb: "Draw a way from the start to the goal.", New: newGame, Load: load}
}

const (
	// maxPiece: the most steps in one piece of line. The page sends a piece at 16 steps.
	maxPiece = 64
	// maxUndo: the pieces Undo can take back; undoCells: the cells all of them may hold, four per cell of the
	// maze. Above either the oldest goes.
	maxUndo   = 500
	undoCells = 4
	// maxCount: the most hints a save may hold; the counter stops there, so the own save always loads.
	maxCount = 1_000_000
	// hintCells: the cells Show me marks ahead.
	hintCells = 5
)

var now = time.Now

// change is one piece Undo can take back: the way kept its first K cells and lost Gone after them.
type change struct {
	K    int   `json:"k"`
	Gone []int `json:"gone"`
}

type state struct {
	Level  string   `json:"level"`
	Day    string   `json:"day,omitempty"` // today's maze: its date
	Seed   uint64   `json:"seed"`
	Maze   string   `json:"maze"` // the open sides of each cell, one hex digit each (1 north, 2 east, 4 south, 8 west)
	Way    []int    `json:"way"`  // the cells of the way, from the start
	Undo   []change `json:"undo"`
	Hints  int      `json:"hints"`
	m      *Maze
	toGoal []int // the fewest steps from each cell to the goal
	// Until the next change of the way: the cells Show me marks ahead, the cell it marks to go back to (plus
	// one; 0: none), and the sentence under the maze.
	hint []int
	back int
	say  string
	// stroke: the last action was a piece of line that no wall ended, so a piece with "more" goes on with that
	// line. held: the line's change is the last of Undo (a line back where it began has none).
	stroke, held bool
}

type opts struct {
	Level string `json:"level"`
	Today bool   `json:"today"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := opts{Level: "easy"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if _, ok := sizes[o.Level]; !ok {
		return nil, kit.Errorf("unknown level")
	}
	g := &state{Level: o.Level, Undo: []change{}, Seed: rnd.Uint64()}
	if o.Today {
		g.Day = now().Format("2006-01-02")
		g.Seed = daySeed(g.Day, o.Level)
	}
	g.setMaze(mazeFor(g.Seed, g.Level))
	g.Maze = encode(g.m.Open)
	g.Way = []int{g.m.Start}
	return g, nil
}

// daySeed: the same maze on every tablet on one date, from the date and the level alone.
func daySeed(day, level string) uint64 {
	h := fnv.New64a()
	h.Write([]byte("maze " + day + " " + level))
	return h.Sum64()
}

// mazeFor: the maze of a seed and a level.
func mazeFor(seed uint64, level string) *Maze {
	return Generate(kit.Rand(seed, seed^0x6d617a6520736565), level)
}

func (g *state) setMaze(m *Maze) {
	g.m = m
	g.toGoal = m.distances(m.Goal)
}

func encode(open []uint8) string {
	b := make([]byte, len(open))
	for i, o := range open {
		b[i] = "0123456789abcdef"[o&15]
	}
	return string(b)
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	sz, ok := sizes[g.Level]
	if !ok {
		return nil, kit.Errorf("bad level")
	}
	if g.Day != "" {
		if _, err := time.Parse("2006-01-02", g.Day); err != nil || g.Seed != daySeed(g.Day, g.Level) {
			return nil, kit.Errorf("bad day")
		}
	}
	n := sz.W * sz.H
	if len(g.Maze) != n || len(g.Way) < 1 || len(g.Way) > n || len(g.Undo) > maxUndo || g.Hints < 0 || g.Hints > maxCount {
		return nil, kit.Errorf("bad file")
	}
	m := mazeFor(g.Seed, g.Level)
	if encode(m.Open) != g.Maze {
		return nil, kit.Errorf("the maze does not come from its seed")
	}
	g.setMaze(m)
	if !g.wayOK(g.Way, true) {
		return nil, kit.Errorf("bad way")
	}
	// Each change, from the last back, gives the way before it; each such way must be one the game can have
	// had: not done yet.
	way, cells := g.Way, 0
	for i := len(g.Undo) - 1; i >= 0; i-- {
		c := g.Undo[i]
		cells += len(c.Gone)
		if c.K < 1 || c.K > len(way) || len(c.Gone) > n || cells > undoCells*n || c.K == len(way) && len(c.Gone) == 0 {
			return nil, kit.Errorf("bad undo")
		}
		way = append(slices.Clone(way[:c.K]), c.Gone...)
		if !g.wayOK(way, false) {
			return nil, kit.Errorf("bad undo")
		}
	}
	return g, nil
}

// wayOK: the way starts at the start, each step goes to a side neighbour without a wall between, no cell comes
// twice, and the goal comes last if at all (done may only be true when the way may end at the goal).
func (g *state) wayOK(way []int, done bool) bool {
	n := g.m.W * g.m.H
	if len(way) < 1 || len(way) > n || way[0] != g.m.Start {
		return false
	}
	seen := make([]bool, n)
	for k, c := range way {
		if c < 0 || c >= n || seen[c] || k > 0 && !g.m.passes(way[k-1], c) {
			return false
		}
		if c == g.m.Goal && (!done || k != len(way)-1) {
			return false
		}
		seen[c] = true
	}
	return true
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) end() int { return g.Way[len(g.Way)-1] }

// Solved: the way reaches the goal.
func (g *state) Solved() bool { return g.end() == g.m.Goal }

// Act applies one action. A refused action changes nothing, so the marks of Show me stay: every refusal
// returns before the first change.
func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Line  []int `json:"line"`  // a piece of line: the cells under it, in order, from the way's end
		More  bool  `json:"more"`  // with line: the pen has not lifted since the piece before (one Undo for both)
		Cut   *int  `json:"cut"`   // a tap on a cell of the way: the way goes back to it
		Undo  bool  `json:"undo"`  // take back the last piece
		Clear bool  `json:"clear"` // Start again: the way goes back to the start
		Hint  bool  `json:"hint"`  // Show me
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	asked := 0
	for _, b := range []bool{a.Line != nil, a.Cut != nil, a.Undo, a.Clear, a.Hint} {
		if b {
			asked++
		}
	}
	if asked != 1 || a.More && a.Line == nil {
		return kit.Errorf("unknown action")
	}
	if g.Solved() {
		return kit.Errorf("The maze is done.")
	}
	// Only a piece of line the game took keeps the line open: any other action, also a refused one, ends it.
	on := g.stroke
	g.stroke = false
	n := g.m.W * g.m.H
	switch {
	case a.Line != nil:
		return g.line(a.Line, a.More && on)
	case a.Cut != nil:
		c := *a.Cut
		if c < 0 || c >= n {
			return kit.Errorf("no such cell")
		}
		p := slices.Index(g.Way, c)
		if p < 0 {
			return kit.Errorf("Tap a cell of your way to go back to it.")
		}
		if p == len(g.Way)-1 {
			return kit.Errorf("Your way ends here already.")
		}
		g.set(slices.Clone(g.Way[:p+1]), false)
	case a.Undo:
		if len(g.Undo) == 0 {
			return kit.Errorf("Nothing to undo.")
		}
		c := g.Undo[len(g.Undo)-1]
		g.Undo = g.Undo[:len(g.Undo)-1]
		g.Way = append(slices.Clone(g.Way[:c.K]), c.Gone...)
		g.hint, g.back, g.say = nil, 0, ""
	case a.Clear:
		if len(g.Way) == 1 {
			return kit.Errorf("Your way is empty already.")
		}
		g.set([]int{g.m.Start}, false)
	case a.Hint:
		g.hint, g.back, g.say = g.showMe()
		g.Hints = min(g.Hints+1, maxCount)
	}
	return nil
}

// line follows one piece of line. Cells outside the maze and steps to a cell that is not a side neighbour are
// refused (the page never sends them). A step into a wall ends the piece: the way keeps what came before. A
// step onto a cell of the way takes the way back to it; the goal ends the piece. more: the pen has not lifted
// since the piece before, so Undo takes both back as one line; it counts only right after a piece of line that
// no wall ended (a stroke is not kept in the save: after a load the next piece starts a new line).
func (g *state) line(cells []int, more bool) error {
	n := g.m.W * g.m.H
	if len(cells) < 2 || len(cells) > maxPiece+1 {
		return kit.Errorf("a piece of line has 2 to %d cells", maxPiece+1)
	}
	for _, c := range cells {
		if c < 0 || c >= n {
			return kit.Errorf("no such cell")
		}
	}
	if cells[0] != g.end() {
		return kit.Errorf("Draw on from the end of your way.")
	}
	for k := 1; k < len(cells); k++ {
		if g.m.side(cells[k-1], cells[k]) == 0 {
			return kit.Errorf("the line jumps over a cell")
		}
	}
	way := slices.Clone(g.Way)
	at := make([]int, n) // the place of each cell in the way, plus one
	for k, c := range way {
		at[c] = k + 1
	}
	wall := false
	for k := 1; k < len(cells); k++ {
		to := cells[k]
		if !g.m.passes(cells[k-1], to) {
			wall = true
			break
		}
		if p := at[to]; p > 0 {
			for _, c := range way[p:] {
				at[c] = 0
			}
			way = way[:p]
		} else {
			way = append(way, to)
			at[to] = len(way)
		}
		if to == g.m.Goal {
			break
		}
	}
	if slices.Equal(way, g.Way) {
		if !wall {
			return kit.Errorf("The way did not change.")
		}
		g.hint, g.back = nil, 0
	} else {
		g.set(way, more)
	}
	g.stroke = !wall
	if wall {
		g.say = "A wall stops the line here."
	}
	return nil
}

// set makes way the way; Undo can give the old one back. fold: the change joins the last one (the pieces of one
// line), so one Undo gives back the way from before the line; a line that ends where it began leaves no change.
func (g *state) set(way []int, fold bool) {
	old := g.Way
	if fold && g.held && len(g.Undo) > 0 {
		c := g.Undo[len(g.Undo)-1]
		g.Undo = g.Undo[:len(g.Undo)-1]
		old = append(slices.Clone(g.Way[:c.K]), c.Gone...)
	}
	k := 0
	for k < len(way) && k < len(old) && way[k] == old[k] {
		k++
	}
	g.held = k < len(way) || k < len(old)
	if g.held {
		g.Undo = append(g.Undo, change{K: k, Gone: slices.Clone(old[k:])})
	}
	cells := 0
	for _, c := range g.Undo {
		cells += len(c.Gone)
	}
	n := g.m.W * g.m.H
	for len(g.Undo) > maxUndo || cells > undoCells*n {
		cells -= len(g.Undo[0].Gone)
		g.Undo = g.Undo[1:]
	}
	g.held = g.held && len(g.Undo) > 0
	g.Way = way
	g.hint, g.back, g.say = nil, 0, ""
}

// shortest: a shortest way from cell e to the goal, e first. At each cell it takes a side that leads one step
// nearer (the distances fall by one each step, so it ends at the goal): the first (north, east, south, west) whose
// cell is not on the way (at: the place of each cell in the way plus one, or nil), else the first. So where a
// loop makes two ways equally short, Show me goes on into new cells and never sends the player back for nothing.
func (g *state) shortest(e int, at []int) []int {
	path := []int{e}
	for cur := e; cur != g.m.Goal; {
		to := -1
		for _, s := range sides {
			if j, ok := g.m.next(cur, s); ok && g.m.Open[cur]&s != 0 && g.toGoal[j] == g.toGoal[cur]-1 {
				if at == nil || at[j] == 0 {
					to = j
					break
				}
				if to < 0 {
					to = j
				}
			}
		}
		cur = to
		path = append(path, cur)
	}
	return path
}

// deadEnd: no way leads from the way's end to the goal without a cell of the way.
func (g *state) deadEnd() bool {
	avoid := make([]bool, g.m.W*g.m.H)
	for _, c := range g.Way {
		avoid[c] = true
	}
	return g.m.distancesAvoiding(g.end(), avoid)[g.m.Goal] < 0
}

// showMe: the hint. When a shortest way from the way's end goes on into new cells, it marks the next five of
// them. When it first goes back over the way, it marks the cell of the way it leaves the way at: the player
// goes back there. The sentence says which, and why.
func (g *state) showMe() ([]int, int, string) {
	at := make([]int, g.m.W*g.m.H)
	for k, c := range g.Way {
		at[c] = k + 1
	}
	path := g.shortest(g.end(), at)
	if at[path[1]] == 0 {
		ahead := path[1:min(len(path), 1+hintCells)]
		if ahead[len(ahead)-1] == g.m.Goal {
			return ahead, 0, "The marked cells lead to the goal."
		}
		return ahead, 0, "The marked cells, 1 to " + strconv.Itoa(len(ahead)) + ", lead on towards the goal."
	}
	t := 1
	for t+1 < len(path) && at[path[t+1]] > 0 {
		t++
	}
	b := path[t]
	back := len(g.Way) - at[b] // the cells the way loses
	steps := strconv.Itoa(back) + " steps"
	if back == 1 {
		steps = "1 step"
	}
	if g.deadEnd() {
		return nil, b + 1, "Your way runs into a dead end: go back " + steps + " to the marked cell."
	}
	return nil, b + 1, "A shorter way starts " + steps + " back, at the marked cell."
}

type view struct {
	Level    string `json:"level"`
	Day      string `json:"day"`
	Key      string `json:"key"` // names the maze: the walls paint again only when it changes
	W        int    `json:"w"`
	H        int    `json:"h"`
	Open     []int  `json:"open"` // the open sides of each cell: 1 north, 2 east, 4 south, 8 west
	Start    int    `json:"start"`
	Goal     int    `json:"goal"`
	Way      []int  `json:"way"`
	Solved   bool   `json:"solved"`
	CanUndo  bool   `json:"canUndo"`
	Steps    int    `json:"steps"`    // the steps of the way
	Shortest int    `json:"shortest"` // the steps of a shortest way from the start to the goal
	Over     int    `json:"over"`     // when done: the steps over the shortest way (the record of Strong)
	Record   string `json:"record"`   // the kind of the record: "hard" on Strong, else none
	Hints    int    `json:"hints"`
	Hint     []int  `json:"hint"` // the cells Show me marks ahead, in order
	Back     int    `json:"back"` // the cell Show me marks to go back to, or -1
	Say      string `json:"say"`  // Show me's sentence, or why the line stopped
	Status   string `json:"status"`
}

func (g *state) View() any {
	v := view{Level: g.Level, Day: g.Day, Key: g.Level + "-" + strconv.FormatUint(g.Seed, 36), W: g.m.W, H: g.m.H,
		Open: make([]int, len(g.m.Open)), Start: g.m.Start, Goal: g.m.Goal, Way: slices.Clone(g.Way),
		Solved: g.Solved(), CanUndo: len(g.Undo) > 0 && !g.Solved(), Steps: len(g.Way) - 1,
		Shortest: g.toGoal[g.m.Start], Hints: g.Hints, Hint: slices.Clone(g.hint), Back: g.back - 1, Say: g.say}
	for i, o := range g.m.Open {
		v.Open[i] = int(o)
	}
	if v.Hint == nil {
		v.Hint = []int{}
	}
	if g.Level == "hard" {
		v.Record = "hard"
	}
	switch {
	case v.Solved:
		v.Over = v.Steps - v.Shortest
		v.Status = "Done in " + strconv.Itoa(v.Steps) + " steps."
	case v.Steps == 0:
		v.Status = "Draw a way from the start to the goal."
	case v.Steps == 1:
		v.Status = "Your way: 1 step."
	default:
		v.Status = "Your way: " + strconv.Itoa(v.Steps) + " steps."
	}
	return v
}
