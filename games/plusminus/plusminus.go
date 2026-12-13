// Package plusminus is the plus and minus puzzle: a board cut into pieces of two cells. Each piece is a magnet,
// a plus on one cell and a minus on the other, or stays empty. Two equal signs never touch at a side. The numbers
// at the edges say how many pluses and how many minuses each row and each column holds; the higher levels leave
// some of them out.
//
// Every puzzle has exactly one answer, and logic alone finds it: the generator keeps a puzzle only when the
// solver (solver.go) settles every piece with named steps. The level is the highest tier it needs.
//
// Rules source: a traditional puzzle kind; own generator and solver.
package plusminus

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"slices"
	"strconv"
	"time"

	"gamespaper/games/numsquare"
	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "plusminus", Title: "Plus and minus", Blurb: "Place magnets so equal signs never touch; edges count them.", New: newGame, Load: load}
}

// Sizes the game makes, by width: 6 is 6 by 5, 8 is 8 by 7 (columns by rows). 10 by 9 would make a cell
// smaller than sudoku's; 8 by 7 keeps it as large.
var sizes = []int{6, 8}

func dims(size int) (w, h int) { return size, size - 1 }

// undo is one change, undone by restoring the mark of piece P.
type undo struct {
	P   int  `json:"p"`
	Was int8 `json:"mark"`
}

type state struct {
	Size     int      `json:"size"`
	Level    string   `json:"level"`
	Day      string   `json:"day,omitempty"`
	Pieces   [][2]int `json:"pieces"` // the two cells of each piece, the first left of or above the second
	Counts   []int8   `json:"counts"` // per line (the rows, then the columns) its pluses, then its minuses; -1 left out
	Marks    []int8   `json:"marks"`  // per piece: open, plus first, minus first, or empty
	Undo     []undo   `json:"undo"`
	Checked  bool     `json:"checked"`
	Mistakes int      `json:"mistakes"`
	Hints    int      `json:"hints"`
	b        *board
	sol      []int8 // the way of each piece
	hint     int    // the piece of the last hint plus one, until the next move
	why      string
}

type opts struct {
	Size  int    `json:"size"`
	Level string `json:"level"`
	Today bool   `json:"today"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := opts{Size: 6, Level: "easy"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if !slices.Contains(sizes, o.Size) {
		return nil, kit.Errorf("the size is 6 or 8")
	}
	if _, ok := numsquare.Levels[o.Level]; !ok {
		return nil, kit.Errorf("unknown level")
	}
	day := ""
	if o.Today {
		day, rnd = numsquare.Today("plusminus", o.Size, o.Level)
	}
	p, err := Generate(rnd, o.Size, o.Level)
	for k := 1; o.Today && err == errNoPuzzle && k < todayMakes; k++ {
		p, err = Generate(rnd, o.Size, o.Level) // on from the same stream, so every tablet gets the same
	}
	if err != nil {
		return nil, err
	}
	return &state{Size: o.Size, Level: o.Level, Day: day, Pieces: p.b.pieces, Counts: p.b.counts,
		Marks: make([]int8, len(p.b.pieces)), Undo: []undo{}, b: p.b, sol: p.sol}, nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	tier, ok := numsquare.Levels[g.Level]
	if !slices.Contains(sizes, g.Size) || !ok {
		return nil, kit.Errorf("bad size or level")
	}
	w, h := dims(g.Size)
	if g.Day != "" {
		if _, err := time.Parse("2006-01-02", g.Day); err != nil {
			return nil, kit.Errorf("bad day")
		}
	}
	if len(g.Pieces) != w*h/2 || len(g.Counts) != 2*(w+h) || len(g.Marks) != len(g.Pieces) ||
		len(g.Undo) > numsquare.MaxUndo ||
		g.Mistakes < 0 || g.Mistakes > numsquare.MaxCount || g.Hints < 0 || g.Hints > numsquare.MaxCount {
		return nil, kit.Errorf("bad file")
	}
	// A piece of other than two cells would decode into two without a word: count them in the file itself.
	var raw struct {
		Pieces [][]json.RawMessage `json:"pieces"`
	}
	if err := json.Unmarshal(data, &raw); err != nil || len(raw.Pieces) != len(g.Pieces) {
		return nil, kit.Errorf("bad file")
	}
	for _, pc := range raw.Pieces {
		if len(pc) != 2 {
			return nil, kit.Errorf("bad piece")
		}
	}
	// Every cell in exactly one piece of two cells side by side, the first left of or above the second.
	seen := make([]bool, w*h)
	for _, pc := range g.Pieces {
		a, c := pc[0], pc[1]
		if a < 0 || c >= w*h || !(c == a+1 && a%w < w-1 || c == a+w) || seen[a] || seen[c] {
			return nil, kit.Errorf("bad piece")
		}
		seen[a], seen[c] = true, true
	}
	for l := range w + h {
		long := w
		if l >= h {
			long = h
		}
		for s := range 2 {
			if k := g.Counts[2*l+s]; k < hidden || int(k) > long {
				return nil, kit.Errorf("bad number")
			}
		}
	}
	for _, m := range g.Marks {
		if m < open || m > empty {
			return nil, kit.Errorf("bad mark")
		}
	}
	for _, u := range g.Undo {
		if u.P < 0 || u.P >= len(g.Pieces) || u.Was < open || u.Was > empty {
			return nil, kit.Errorf("bad step")
		}
	}
	g.b = newBoard(w, h, g.Pieces, g.Counts)
	sol, _, got, ok := solve(g.b, 3)
	if !ok || tierOf(g.b) != tier || got > tier {
		return nil, kit.Errorf("the puzzle is not one of this level with one answer")
	}
	g.sol = sol
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// Answer: the way of each piece, the one answer.
func (g *state) Answer() []int8 { return g.sol }

// Solved: the magnets are the answer's, turned its way; an empty piece needs no cross.
func (g *state) Solved() bool {
	for p, m := range g.Marks {
		if m == empty {
			m = open
		}
		if want := g.sol[p]; m != want && !(m == open && want == empty) {
			return false
		}
	}
	return true
}

type pieceMark struct{ P, M int }

// Act applies one action: mark (M: 0 open, 1 plus first, 2 minus first, 3 empty), undo, check or hint. A refused
// action changes nothing: the mark of the last hint stays.
func (g *state) Act(raw json.RawMessage) error {
	hint, why := g.hint, g.why
	err := g.act(raw)
	if err != nil {
		g.hint, g.why = hint, why
	}
	return err
}

func (g *state) act(raw json.RawMessage) error {
	var a struct {
		Set   *pieceMark `json:"mark"`
		Undo  bool       `json:"undo"`
		Check bool       `json:"check"`
		Hint  bool       `json:"hint"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	g.hint, g.why = 0, ""
	switch {
	case a.Hint:
		if g.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		p, m, why := g.nextHint()
		g.push(p)
		g.Marks[p] = m
		g.Hints = min(g.Hints+1, numsquare.MaxCount)
		g.hint, g.why = p+1, why
		g.Checked = false
	case a.Undo:
		if len(g.Undo) == 0 {
			return kit.Errorf("nothing to undo")
		}
		u := g.Undo[len(g.Undo)-1]
		g.Undo = g.Undo[:len(g.Undo)-1]
		g.Marks[u.P] = u.Was
		g.Checked = false
	case a.Check:
		g.Checked = true
	case a.Set != nil:
		p := a.Set
		if p.P < 0 || p.P >= len(g.Pieces) || p.M < int(open) || p.M > int(empty) {
			return kit.Errorf("no such piece or mark")
		}
		if g.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		if int(g.Marks[p.P]) == p.M {
			return kit.Errorf("the piece holds that already")
		}
		g.push(p.P)
		g.Marks[p.P] = int8(p.M)
		if p.M != int(open) && int8(p.M) != g.sol[p.P] {
			g.Mistakes = min(g.Mistakes+1, numsquare.MaxCount)
		}
		g.Checked = false
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

func (g *state) push(p int) {
	g.Undo = append(g.Undo, undo{P: p, Was: g.Marks[p]})
	if len(g.Undo) > numsquare.MaxUndo {
		g.Undo = g.Undo[1:]
	}
}

// nextHint: a wrong mark first (it goes); else the solver's first step from the right marks.
func (g *state) nextHint() (int, int8, string) {
	right := make([]int8, len(g.Marks))
	for p, m := range g.Marks {
		if m != open && m != g.sol[p] {
			if m == empty {
				return p, open, "This piece is a magnet in the answer, so the cross goes."
			}
			return p, open, "This piece is not " + g.b.wayName(p, m) + " in the answer, so the mark goes."
		}
		right[p] = m
	}
	// The what-ifs of a hint start at the first piece, not where the grading run's left off, so they can reach a
	// board where none within MaxDepth is left; then one may go deeper, and its sentence says how deep.
	for _, depth := range []int{numsquare.MaxDepth, noLimit} {
		s := newSolver(g.b, right)
		s.maxIfs, s.depth, s.limit = noLimit, depth, 0 // stop after the first mark
		s.settle(3)
		for _, st := range s.steps {
			return st.P, st.M, reason(g.b, st)
		}
	}
	// Not reached in the tests; if it were, the hint says plainly that it shows the answer.
	for p, m := range g.sol {
		if right[p] != m {
			return p, m, "No short step shows this piece from here; this is its way in the answer."
		}
	}
	return 0, open, ""
}

type view struct {
	Size     int      `json:"size"`
	W        int      `json:"w"`
	H        int      `json:"h"`
	Level    string   `json:"level"`
	Day      string   `json:"day"`
	Pieces   [][2]int `json:"pieces"`
	Counts   []int8   `json:"counts"` // per line, rows then columns: pluses, minuses; -1 left out
	Marks    []int8   `json:"marks"`  // per piece
	Met      []int    `json:"met"`    // numbers (line*2 + sign) the line meets
	Broken   []int    `json:"broken"` // numbers with too many signs in their line, or no room left for them
	Clash    []int    `json:"clash"`  // pieces with a sign beside an equal sign
	Wrong    []int    `json:"wrong"`  // after Check: pieces whose mark differs from the answer
	Off      []int    `json:"off"`    // the same, always (the setting "show wrong entries")
	Left     int      `json:"left"`   // numbers not met yet
	Solved   bool     `json:"solved"`
	CanUndo  bool     `json:"canUndo"`
	Checked  bool     `json:"checked"`
	Mistakes int      `json:"mistakes"` // wrong marks and hints: the record counts them
	Hints    int      `json:"hints"`
	Hint     int      `json:"hint"` // the piece of the last hint, or -1
	Why      string   `json:"why"`
	Status   string   `json:"status"`
	Record   string   `json:"record"` // the kind of the record: size and level, "6easy"
}

func (g *state) View() any {
	b := g.b
	v := view{Size: g.Size, W: b.w, H: b.h, Level: g.Level, Day: g.Day, Pieces: g.Pieces, Counts: g.Counts,
		Marks: g.Marks, Met: []int{}, Broken: []int{}, Clash: []int{}, Wrong: []int{}, Off: []int{},
		Solved: g.Solved(), CanUndo: len(g.Undo) > 0, Checked: g.Checked,
		Mistakes: min(g.Mistakes+g.Hints, numsquare.MaxCount), Hints: g.Hints, Hint: g.hint - 1, Why: g.why,
		Record: strconv.Itoa(g.Size) + g.Level}
	// The player's crosses take a piece out of a line's room, as the solver's do.
	s := &solver{b: b, st: g.Marks}
	over, known := false, 0
	for l := range b.lines {
		have, room := s.tally(l)
		for sg := range 2 {
			k := int(b.counts[2*l+sg])
			if k < 0 {
				continue
			}
			known++
			switch {
			case have[sg] > k:
				v.Broken = append(v.Broken, 2*l+sg)
				over = true
			case have[sg]+room < k:
				v.Broken = append(v.Broken, 2*l+sg)
			case have[sg] == k:
				v.Met = append(v.Met, 2*l+sg)
			}
		}
	}
	for p, pc := range b.pieces {
		for _, i := range pc {
			if _, bad := s.touchClash(i); bad && !slices.Contains(v.Clash, p) {
				v.Clash = append(v.Clash, p)
			}
		}
	}
	v.Left = known - len(v.Met)
	for p, m := range g.Marks {
		if m != open && m != g.sol[p] {
			v.Off = append(v.Off, p)
			if g.Checked {
				v.Wrong = append(v.Wrong, p)
			}
		}
	}
	switch {
	case v.Solved:
		v.Status = "Solved."
	case len(v.Clash) > 0:
		v.Status = "Two equal signs touch."
	case over:
		v.Status = "A line has too many signs."
	case g.Checked && len(v.Wrong) > 0:
		v.Status = plural(len(v.Wrong), "mark is", "marks are") + " wrong."
	case g.Checked:
		v.Status = "No wrong marks so far."
	default:
		v.Status = plural(v.Left, "number", "numbers") + " still to meet."
	}
	return v
}

func plural(k int, one, more string) string {
	if k == 1 {
		return "1 " + one
	}
	return strconv.Itoa(k) + " " + more
}

// puzzle: the board, and the answer's way per piece.
type puzzle struct {
	b   *board
	sol []int8
}

// maxTries bounds the puzzles a maker tries before it gives up (TRIES_MEASURE=1 in plusminus_test.go measures
// the tries); tests set it lower.
var maxTries = 2_000

// todayMakes: today's puzzle comes from the date alone, so a fresh try on New would give up again; instead the
// maker goes on from the same random stream up to this many times. Every tablet goes the same way.
const todayMakes = 3

// errNoPuzzle: the maker reached maxTries. The page shows it, and New starts a fresh try.
var errNoPuzzle = errors.New("could not make a puzzle, try again")

// Generate makes a puzzle of the level.
func Generate(rnd *rand.Rand, size int, level string) (*puzzle, error) {
	p, _, err := generate(rnd, size, level)
	return p, err
}

// generate draws puzzles (gen1) until one needs exactly the level's tier: the level's tier solves it and the
// tier below does not. Gentle shows every number; the higher levels leave out what their tier can spare. It also
// says how many puzzles it drew.
func generate(rnd *rand.Rand, size int, level string) (*puzzle, int, error) {
	want := numsquare.Levels[level]
	w, h := dims(size)
	for tries := 1; tries <= maxTries; tries++ {
		b, ways := gen1(rnd, w, h)
		if !thin(b, rnd, want) || tierOf(b) != want {
			continue
		}
		sol, _, _, _ := solve(b, want)
		if !slices.Equal(sol, ways) {
			continue // the solver is sound, so not reached; the tests count the answers
		}
		return &puzzle{b: b, sol: sol}, tries, nil
	}
	return nil, maxTries, errNoPuzzle
}

// gen1: a random cut into pieces, random magnets on them (between half and three quarters of the pieces, none
// beside an equal sign), and every number.
func gen1(rnd *rand.Rand, w, h int) (*board, []int8) {
	// All pieces across, then many random turns of two side by side in a square of four.
	partner := make([]int, w*h)
	for i := range partner {
		partner[i] = i ^ 1
	}
	for range 6 * w * h {
		i := rnd.IntN(w*h - w)
		if i%w == w-1 {
			continue
		}
		a, c, d, e := i, i+1, i+w, i+w+1
		switch {
		case partner[a] == c && partner[d] == e:
			partner[a], partner[d], partner[c], partner[e] = d, a, e, c
		case partner[a] == d && partner[c] == e:
			partner[a], partner[c], partner[d], partner[e] = c, a, e, d
		}
	}
	var pieces [][2]int
	for i, j := range partner {
		if i < j {
			pieces = append(pieces, [2]int{i, j})
		}
	}
	counts := make([]int8, 2*(w+h))
	b := newBoard(w, h, pieces, counts)
	s := &solver{b: b, st: make([]int8, len(pieces))}
	share := 0.5 + 0.25*rnd.Float64()
	for _, p := range rnd.Perm(len(pieces)) {
		s.st[p] = empty
		if rnd.Float64() >= share {
			continue
		}
		first, second := pm, mp
		if rnd.IntN(2) == 1 {
			first, second = mp, pm
		}
		for _, way := range []int8{first, second} {
			s.st[p] = way
			if _, bad := s.touchClash(pieces[p][0]); !bad {
				if _, bad := s.touchClash(pieces[p][1]); !bad {
					break
				}
			}
			s.st[p] = empty
		}
	}
	for l := range b.lines {
		have, _ := s.tally(l)
		counts[2*l], counts[2*l+1] = int8(have[plus]), int8(have[minus])
	}
	return b, s.st
}

// thin leaves numbers out, in random order, while the tiers still solve the puzzle: first while tier 2 does, then
// the level's (the low tier is quick, so the slow what-ifs only judge the last numbers). Gentle keeps every number.
// False when the puzzle with every number is not solved at the level's tier.
func thin(b *board, rnd *rand.Rand, want int) bool {
	if _, _, _, ok := solve(b, want); !ok {
		return false
	}
	for t := 2; t <= want; t++ {
		if _, _, _, ok := solve(b, t); !ok {
			continue
		}
		for _, x := range rnd.Perm(len(b.counts)) {
			k := b.counts[x]
			if k == hidden {
				continue
			}
			b.counts[x] = hidden
			if _, _, _, ok := solve(b, t); !ok {
				b.counts[x] = k
			}
		}
	}
	return true
}
