package linegrid

import (
	"encoding/json"
	"slices"
	"strconv"
	"time"

	"gamespaper/games/numsquare"
	"gamespaper/kit"
)

// Undo is one change, undone by restoring the mark of piece E. More: it belongs to the change before it (one
// drag is one undo).
type Undo struct {
	E    int  `json:"e"`
	Was  int8 `json:"was"`
	More bool `json:"more,omitempty"`
}

// Board is the player's line, the shared part of each game's state and save.
type Board struct {
	Size     int    `json:"size"`
	Level    string `json:"level"`
	Day      string `json:"day,omitempty"` // today's puzzle: its date
	Marks    []int8 `json:"marks"`         // per piece: open, line or cross; a given piece holds its given mark
	Undo     []Undo `json:"undo"`
	Checked  bool   `json:"checked"` // show wrong marks until the next change
	Mistakes int    `json:"mistakes"`
	Hints    int    `json:"hints"`
	grid     *Grid
	rules    Rules
	given    []int8 // per piece: the given mark, or open
	sol      []int8 // per piece: line or cross, the one answer
	hint     int    // the piece of the last hint plus one, until the next move
	why      string
}

// Start makes the board of a new puzzle: its grid, rules, given marks and answer.
func (b *Board) Start(n int, level, day string, g *Grid, r Rules, given, sol []int8) {
	*b = Board{Size: n, Level: level, Day: day, Marks: append([]int8(nil), given...), Undo: []Undo{}, grid: g,
		rules: r, given: given, sol: sol}
}

// Load checks a saved board against its grid, rules and given marks (the game checks its own clues and builds
// them first): every number and length, and that the puzzle has one answer at its level.
func (b *Board) Load(sizes []int, g *Grid, r Rules, given []int8) error {
	tier, ok := numsquare.Levels[b.Level]
	if !slices.Contains(sizes, b.Size) || !ok {
		return kit.Errorf("bad size or level")
	}
	if b.Day != "" {
		if _, err := time.Parse("2006-01-02", b.Day); err != nil {
			return kit.Errorf("bad day")
		}
	}
	np := g.Pieces()
	if len(b.Marks) != np || len(given) != np || len(b.Undo) > numsquare.MaxUndo ||
		b.Mistakes < 0 || b.Mistakes > numsquare.MaxCount || b.Hints < 0 || b.Hints > numsquare.MaxCount {
		return kit.Errorf("bad file")
	}
	for e, m := range b.Marks {
		if m < Open || m > Cross || given[e] != Open && m != given[e] {
			return kit.Errorf("bad piece")
		}
	}
	for _, u := range b.Undo {
		if u.E < 0 || u.E >= np || u.Was < Open || u.Was > Cross || given[u.E] != Open {
			return kit.Errorf("bad step")
		}
	}
	sol, _, got, ok := Solve(g, r, given, 3)
	if !ok || TierOf(g, r, given) != tier || got > tier {
		return kit.Errorf("the puzzle is not one of this level with one answer")
	}
	b.grid, b.rules, b.given, b.sol = g, r, given, sol
	return nil
}

// Grid, Answer, Given: the board's grid, the one answer, the given marks.
func (b *Board) Grid() *Grid     { return b.grid }
func (b *Board) Answer() []int8  { return b.sol }
func (b *Board) Given() []int8   { return b.given }
func (b *Board) HintPiece() int  { return b.hint - 1 }
func (b *Board) HintWhy() string { return b.why }

// Solved: the line pieces are the answer's (crosses are the player's help, not needed).
func (b *Board) Solved() bool {
	for e, m := range b.Marks {
		if (m == Line) != (b.sol[e] == Line) {
			return false
		}
	}
	return true
}

// Act applies one action: tap (open → line → cross → open), draw (pieces to line; it takes no line away),
// erase (line pieces to open), undo, check or hint. A refused action changes nothing: the mark of the last hint
// stays.
func (b *Board) Act(raw json.RawMessage) error {
	hint, why := b.hint, b.why
	err := b.act(raw)
	if err != nil {
		b.hint, b.why = hint, why
	}
	return err
}

// MaxDrag bounds the pieces of one drag.
const MaxDrag = 1000

func (b *Board) act(raw json.RawMessage) error {
	var a struct {
		Tap   *int  `json:"tap"`
		Draw  []int `json:"draw"`
		Erase []int `json:"erase"`
		Undo  bool  `json:"undo"`
		Check bool  `json:"check"`
		Hint  bool  `json:"hint"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	np := len(b.Marks)
	for _, e := range append(a.Draw, a.Erase...) {
		if e < 0 || e >= np {
			return kit.Errorf("no such piece")
		}
	}
	if len(a.Draw) > MaxDrag || len(a.Erase) > MaxDrag {
		return kit.Errorf("too long a drag")
	}
	b.hint, b.why = 0, ""
	switch {
	case a.Hint:
		if b.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		e, m, why := b.nextHint()
		b.set(e, m, false)
		b.Hints = min(b.Hints+1, numsquare.MaxCount)
		b.hint, b.why = e+1, why
		b.Checked = false
	case a.Undo:
		if len(b.Undo) == 0 {
			return kit.Errorf("nothing to undo")
		}
		for {
			u := b.Undo[len(b.Undo)-1]
			b.Undo = b.Undo[:len(b.Undo)-1]
			b.Marks[u.E] = u.Was
			if !u.More || len(b.Undo) == 0 {
				break
			}
		}
		b.Checked = false
	case a.Check:
		b.Checked = true
	case a.Tap != nil:
		e := *a.Tap
		if e < 0 || e >= np {
			return kit.Errorf("no such piece")
		}
		if b.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		if b.given[e] != Open {
			return kit.Errorf("that piece is given")
		}
		b.set(e, (b.Marks[e]+1)%3, false)
		b.Checked = false
	case a.Draw != nil || a.Erase != nil:
		if a.Draw != nil && a.Erase != nil {
			return kit.Errorf("draw or erase, not both")
		}
		if b.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		more := false
		for _, e := range a.Draw {
			if b.given[e] == Open && b.Marks[e] != Line {
				b.set(e, Line, more)
				more = true
			}
		}
		for _, e := range a.Erase {
			if b.given[e] == Open && b.Marks[e] == Line {
				b.set(e, Open, more)
				more = true
			}
		}
		if more {
			b.Checked = false
		}
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

// set marks piece e, with its undo; a mark the answer does not have counts as a mistake.
func (b *Board) set(e int, m int8, more bool) {
	b.Undo = append(b.Undo, Undo{E: e, Was: b.Marks[e], More: more})
	if len(b.Undo) > numsquare.MaxUndo {
		b.Undo = b.Undo[1:]
		b.Undo[0].More = false
	}
	b.Marks[e] = m
	if m != Open && m != b.sol[e] {
		b.Mistakes = min(b.Mistakes+1, numsquare.MaxCount)
	}
}

// nextHint: a wrong mark first (it goes); else the solver's first step from the right marks.
func (b *Board) nextHint() (int, int8, string) {
	right := make([]int8, len(b.Marks))
	for e, m := range b.Marks {
		if m != Open && m != b.sol[e] {
			if m == Line {
				return e, Open, "The answer has no line on this piece, so it goes."
			}
			return e, Open, "The answer has line on this piece, so the cross goes."
		}
		right[e] = m
	}
	s := NewSolver(b.grid, b.rules, right)
	s.MaxIfs = NoLimit
	s.settle(3)
	for _, st := range s.steps {
		return st.E, st.M, Reason(b.grid, b.rules, st)
	}
	// A what-if counts the marks it takes, and right marks may change the order of those marks, so one that broke
	// within MaxDepth from the givens may not from here. Then the solver's own way from the givens: its first
	// step on a piece still open here. The marks before that step are all on the board, so what it says holds.
	_, steps, _, ok := Solve(b.grid, b.rules, b.given, 3)
	for _, st := range steps {
		if ok && right[st.E] == Open {
			return st.E, st.M, Reason(b.grid, b.rules, st)
		}
	}
	// Not reached, but a hint never fails: the first piece of the answer's line not yet drawn.
	for e, m := range right {
		if b.sol[e] == Line && m != Line {
			return e, Line, "The answer has line on this piece."
		}
	}
	return 0, Open, ""
}

// View is the shared part of each game's view.
type View struct {
	Size     int    `json:"size"`
	Level    string `json:"level"`
	Day      string `json:"day"`
	Marks    []int8 `json:"marks"`
	Given    []int8 `json:"given"`  // per piece: the given mark, or open
	Branch   []int  `json:"branch"` // points with three or four pieces of line
	Wrong    []int  `json:"wrong"`  // after Check: marks that differ from the answer
	Off      []int  `json:"off"`    // the same, always (the setting "show wrong entries")
	Loop     bool   `json:"loop"`   // the line is closed
	Solved   bool   `json:"solved"`
	CanUndo  bool   `json:"canUndo"`
	Checked  bool   `json:"checked"`
	Mistakes int    `json:"mistakes"` // wrong marks and hints: the record counts them
	Hints    int    `json:"hints"`
	Hint     int    `json:"hint"` // the piece of the last hint, or -1
	Why      string `json:"why"`
	Status   string `json:"status"`
	Record   string `json:"record"` // the kind of the record: size and level, "5easy"
}

// View: the shared view. left: the game's words for what is still to do ("3 numbers left to meet."); closed:
// its words for a closed line that is not the answer.
func (b *Board) View(left, closed string) View {
	v := View{Size: b.Size, Level: b.Level, Day: b.Day, Marks: b.Marks, Given: b.given, Wrong: []int{}, Off: []int{},
		Solved: b.Solved(), CanUndo: len(b.Undo) > 0, Checked: b.Checked,
		Mistakes: min(b.Mistakes+b.Hints, numsquare.MaxCount), Hints: b.Hints, Hint: b.hint - 1, Why: b.why,
		Record: strconv.Itoa(b.Size) + b.Level}
	for e, m := range b.Marks {
		if m != Open && m != b.sol[e] {
			v.Off = append(v.Off, e)
			if b.Checked {
				v.Wrong = append(v.Wrong, e)
			}
		}
	}
	sh := b.grid.ShapeOf(b.Marks)
	v.Branch = sh.Branch
	v.Loop = sh.Loops > 0
	switch {
	case v.Solved:
		v.Status = "Solved."
	case len(sh.Branch) > 0:
		v.Status = "The " + b.grid.Word + " branches."
	case sh.Loops > 0:
		v.Status = closed
	case b.Checked && len(v.Wrong) > 0:
		v.Status = plural(len(v.Wrong), "mark is", "marks are") + " wrong."
	case b.Checked:
		v.Status = "No wrong marks so far."
	default:
		v.Status = left
	}
	return v
}

// Plural: "1 piece", "3 pieces".
func Plural(k int, one, more string) string { return plural(k, one, more) }

func plural(k int, one, more string) string {
	if k == 1 {
		return "1 " + one
	}
	return strconv.Itoa(k) + " " + more
}
