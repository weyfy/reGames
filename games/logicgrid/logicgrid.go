// Package logicgrid is the logic grid puzzle: a few groups of the same size (animals, huts, foods, ages), each
// animal with exactly one item of every other group. True sentences fix one answer. The grid is a staircase of
// blocks, one block per pair of groups: a cross says "not", a tick says "yes". The puzzle is solved when every
// tick stands and is right.
//
// Every puzzle has exactly one answer (a plain search counts them), and logic alone finds it: the generator keeps
// a puzzle only when the solver (solver.go) marks every cell with named steps. The level is the highest tier it
// needs.
//
// Rules source: a traditional puzzle kind; own worlds, sentences, generator and solver.
package logicgrid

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
	return kit.Def{ID: "logicgrid", Title: "Logic grid", Blurb: "True sentences fix who has what. Tick and cross the grid.",
		New: newGame, Load: load}
}

// shapes: the groups and the items of a group at each level. 4 groups of 5 would need 15 cells across, under a
// finger's width on this screen, so the largest is 4 of 4.
var shapes = map[string][2]int{"easy": {3, 3}, "medium": {3, 4}, "hard": {4, 4}}

// maxClues: the most sentences a puzzle of the level may have; they fit beside or under the grid (on two pages
// at Strong). The generator keeps none with more, and a save with more does not load.
var maxClues = map[string]int{"easy": 7, "medium": 10, "hard": 12}

// kindsAt: the sentence patterns of a level; Gentle has no order sentence harder than before or after.
var kindsAt = map[string][]int{
	"easy":   {kIs, kNot, kEither, kLess, kMore},
	"medium": {kIs, kNot, kEither, kPair, kLess, kMore, kExact, kNext},
	"hard":   {kIs, kNot, kEither, kPair, kLess, kMore, kExact, kNext},
}

// change is one cell's mark before a move; a move with its automatic crosses is one undo step.
type change struct {
	I   int  `json:"i"`
	Was int8 `json:"was"`
}

type state struct {
	Level    string     `json:"level"`
	Day      string     `json:"day,omitempty"`
	World    int        `json:"world"`
	Groups   []int      `json:"groups"`  // the world's group at each position; 0 first
	Words    [][]int    `json:"words"`   // per position: the world's words
	Answer   [][]int    `json:"answer"`  // per position after the first: the item of each key item
	Clues    []clue     `json:"clues"`   // the sentences
	Used     []bool     `json:"used"`    // sentences the player struck through
	Marks    []int8     `json:"marks"`   // per cell: open, cross or tick
	Undo     [][]change `json:"undo"`    // per move: the cells it changed
	Checked  bool       `json:"checked"` // Check was pressed since the last move
	Mistakes int        `json:"mistakes"`
	Hints    int        `json:"hints"`
	b        *board
	sol      []int8
	hint     int // the cell of the last hint plus one, until the next move
	why      string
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
	sh, ok := shapes[o.Level]
	if !ok {
		return nil, kit.Errorf("unknown level")
	}
	day := ""
	if o.Today {
		day, rnd = numsquare.Today("logicgrid", sh[0]*10+sh[1], o.Level)
	}
	b, err := Generate(rnd, o.Level)
	for k := 1; o.Today && err == errNoPuzzle && k < todayMakes; k++ {
		b, err = Generate(rnd, o.Level) // on from the same stream, so every tablet gets the same
	}
	if err != nil {
		return nil, err
	}
	return fresh(b, o.Level, day), nil
}

// fresh: a new game of a made board.
func fresh(b *board, level, day string) *state {
	g := &state{Level: level, Day: day, Groups: b.groups, Words: b.words, Answer: b.has[1:], Clues: b.clues, Used: make([]bool, len(b.clues)),
		Marks: make([]int8, b.ncell), Undo: [][]change{}, b: b, sol: b.answer()}
	for w := range worlds {
		if &worlds[w] == b.w {
			g.World = w
		}
	}
	return g
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	sh, ok := shapes[g.Level]
	if !ok {
		return nil, kit.Errorf("bad level")
	}
	n, k := sh[0], sh[1]
	if g.Day != "" {
		if _, err := time.Parse("2006-01-02", g.Day); err != nil {
			return nil, kit.Errorf("bad day")
		}
	}
	if g.World < 0 || g.World >= len(worlds) || len(g.Groups) != n || len(g.Words) != n || len(g.Answer) != n-1 {
		return nil, kit.Errorf("bad world")
	}
	w := &worlds[g.World]
	hasOrder := false
	for p, wg := range g.Groups {
		if wg < 0 || wg >= len(w.Groups) || (p == 0) != (wg == 0) || p > 0 && wg <= g.Groups[p-1] {
			return nil, kit.Errorf("bad group")
		}
		hasOrder = hasOrder || w.Groups[wg].Order
		if len(g.Words[p]) != k {
			return nil, kit.Errorf("bad words")
		}
		for i, x := range g.Words[p] {
			if x < 0 || x >= len(w.Groups[wg].Words) || i > 0 && x <= g.Words[p][i-1] {
				return nil, kit.Errorf("bad word")
			}
		}
	}
	if !hasOrder {
		return nil, kit.Errorf("bad group")
	}
	has := [][]int{make([]int, k)}
	for x := range has[0] {
		has[0][x] = x
	}
	for _, row := range g.Answer {
		if len(row) != k {
			return nil, kit.Errorf("bad answer")
		}
		seen := make([]bool, k)
		for _, i := range row {
			if i < 0 || i >= k || seen[i] {
				return nil, kit.Errorf("bad answer")
			}
			seen[i] = true
		}
		has = append(has, row)
	}
	if len(g.Clues) == 0 || len(g.Clues) > maxClues[g.Level] || len(g.Used) != len(g.Clues) {
		return nil, kit.Errorf("bad sentences")
	}
	b := newBoard(g.World, g.Groups, g.Words, has, g.Clues)
	who := whoOf(has)
	for _, c := range g.Clues {
		if !slices.Contains(kindsAt[g.Level], c.Kind) || !b.valid(c) {
			return nil, kit.Errorf("no such sentence")
		}
		if !b.holds(c, has, who) {
			return nil, kit.Errorf("a sentence is false")
		}
	}
	if len(g.Marks) != b.ncell || len(g.Undo) > numsquare.MaxUndo || g.Mistakes < 0 ||
		g.Mistakes > numsquare.MaxCount || g.Hints < 0 || g.Hints > numsquare.MaxCount {
		return nil, kit.Errorf("bad file")
	}
	for _, m := range g.Marks {
		if m < open || m > tick {
			return nil, kit.Errorf("bad mark")
		}
	}
	for _, u := range g.Undo {
		if len(u) == 0 || len(u) > 2*k-1 {
			return nil, kit.Errorf("bad step")
		}
		for _, c := range u {
			if c.I < 0 || c.I >= b.ncell || c.Was < open || c.Was > tick {
				return nil, kit.Errorf("bad step")
			}
		}
	}
	if b.count(2) != 1 {
		return nil, kit.Errorf("the puzzle has not one answer")
	}
	if tierOf(b) != numsquare.Levels[g.Level] {
		return nil, kit.Errorf("the puzzle is not one of this level")
	}
	g.b, g.sol = b, b.answer()
	return g, nil
}

// whoOf: who[g][i], the key item of item i of group g.
func whoOf(has [][]int) [][]int {
	who := make([][]int, len(has))
	for g, row := range has {
		who[g] = make([]int, len(row))
		for x, i := range row {
			who[g][i] = x
		}
	}
	return who
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// Solved: every tick of the answer stands, and no other.
func (g *state) Solved() bool {
	for i, m := range g.Marks {
		if (m == tick) != (g.sol[i] == tick) {
			return false
		}
	}
	return true
}

type cellMark struct{ I, M int }

// Act applies one action: mark (M: 0 open, 1 cross, 2 tick; a tick crosses the open cells of its row and column
// in the block), use (strike a sentence through, or bring it back), undo, check or hint. A refused action changes
// nothing: the mark of the last hint stays. A solved puzzle takes no action.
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
		Set   *cellMark `json:"mark"`
		Use   *int      `json:"use"`
		Undo  bool      `json:"undo"`
		Check bool      `json:"check"`
		Hint  bool      `json:"hint"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	if g.Solved() {
		return kit.Errorf("the puzzle is solved")
	}
	g.hint, g.why = 0, ""
	switch {
	case a.Hint:
		i, m, why := g.nextHint()
		g.put(i, m)
		g.Hints = min(g.Hints+1, numsquare.MaxCount)
		g.hint, g.why = i+1, why
		g.Checked = false
	case a.Use != nil:
		u := *a.Use
		if u < 0 || u >= len(g.Used) {
			return kit.Errorf("no such sentence")
		}
		g.Used[u] = !g.Used[u]
	case a.Undo:
		if len(g.Undo) == 0 {
			return kit.Errorf("nothing to undo")
		}
		u := g.Undo[len(g.Undo)-1]
		g.Undo = g.Undo[:len(g.Undo)-1]
		for x := len(u) - 1; x >= 0; x-- {
			g.Marks[u[x].I] = u[x].Was
		}
		g.Checked = false
	case a.Check:
		g.Checked = true
	case a.Set != nil:
		p := a.Set
		if p.I < 0 || p.I >= len(g.Marks) || p.M < int(open) || p.M > int(tick) {
			return kit.Errorf("no such cell or mark")
		}
		if int(g.Marks[p.I]) == p.M {
			return kit.Errorf("the cell holds that already")
		}
		g.put(p.I, int8(p.M))
		if int8(p.M) == tick && g.sol[p.I] != tick {
			g.Mistakes = min(g.Mistakes+1, numsquare.MaxCount)
		}
		g.Checked = false
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

// put marks a cell as one undo step; a tick crosses the open cells of its row and column in the block.
func (g *state) put(i int, m int8) {
	u := []change{{I: i, Was: g.Marks[i]}}
	g.Marks[i] = m
	if m == tick {
		x, y := g.b.ends(i)
		for j := 0; j < g.b.k; j++ {
			for _, c := range [2]int{g.b.cell(x, el{y.G, j}), g.b.cell(el{x.G, j}, y)} {
				if g.Marks[c] == open {
					u = append(u, change{I: c, Was: open})
					g.Marks[c] = cross
				}
			}
		}
	}
	g.Undo = append(g.Undo, u)
	if len(g.Undo) > numsquare.MaxUndo {
		g.Undo = g.Undo[1:]
	}
}

// nextHint: a wrong mark first (it goes); else the solver's first step from the marks.
func (g *state) nextHint() (int, int8, string) {
	b := g.b
	for i, m := range g.Marks {
		if m != open && m != g.sol[i] {
			what := "cross"
			if m == tick {
				what = "tick"
			}
			return i, open, "The answer says " + b.claim(i, g.sol[i]) + ". So this " + what + " goes."
		}
	}
	if st, ok := hintStep(b, g.Marks, hintDepths); ok {
		return st.I, st.M, reason(b, st)
	}
	// Not reached in the tests; if it were, the hint says plainly that it shows the answer.
	for i, m := range g.sol {
		if g.Marks[i] != m {
			return i, m, "No short step shows this cell from here. The answer says " + b.claim(i, m) + "."
		}
	}
	return 0, open, ""
}

// hintDepths: how deep a hint's what-if may go, in turn. A short one is easier to follow, so the shortest of at most
// 3 more marks comes first when there is one. The what-ifs of a hint start at the first cell, not where the grading
// run's left off, so they can reach marks where none within MaxDepth is left; then one may go deeper.
var hintDepths = []int{1, 2, 3, numsquare.MaxDepth, noLimit}

// hintStep: the first step from the marks, with what-ifs to each depth in turn; false when none is left.
func hintStep(b *board, marks []int8, depths []int) (step, bool) {
	for _, depth := range depths {
		s := newSolver(b, marks)
		s.maxIfs, s.depth, s.limit = noLimit, depth, 0 // stop after the first step
		s.settle(3)
		for _, st := range s.steps {
			return st, true
		}
	}
	return step{}, false
}

type view struct {
	Level    string   `json:"level"`
	Day      string   `json:"day"`
	World    string   `json:"world"`
	Groups   int      `json:"groups"`
	K        int      `json:"k"`
	Rows     []string `json:"rows"`   // the words at the left, top to bottom
	Cols     []string `json:"cols"`   // the words at the top, left to right
	At       []int    `json:"at"`     // per cell: its row and its column on the screen
	Marks    []int8   `json:"marks"`  // per cell: 0 open, 1 cross, 2 tick
	Clues    []string `json:"clues"`  // the sentences
	Used     []bool   `json:"used"`   // struck through
	Broken   []int    `json:"broken"` // sentences the marks make false
	Clash    []int    `json:"clash"`  // cells that break the one-each rule
	Wrong    []int    `json:"wrong"`  // after Check: marks that differ from the answer
	Off      []int    `json:"off"`    // the same, always (the setting "show wrong entries")
	Answer   []string `json:"answer"` // once solved: one line per key item
	Left     int      `json:"left"`   // ticks still to place
	Solved   bool     `json:"solved"`
	CanUndo  bool     `json:"canUndo"`
	Checked  bool     `json:"checked"`
	Mistakes int      `json:"mistakes"` // wrong ticks and hints: the record counts them
	Hints    int      `json:"hints"`
	Hint     int      `json:"hint"` // the cell of the last hint, or -1
	Why      string   `json:"why"`
	Status   string   `json:"status"`
	Record   string   `json:"record"` // the kind of the record: groups, size and level, "3x3easy"
}

// place: a cell's row and column on the screen. The columns hold groups 1 to n-1; the rows group 0, then groups
// n-1 down to 2, so the blocks form a staircase.
func (b *board) place(c int) (int, int) {
	x, y := b.ends(c)
	if x.G == 0 {
		return x.I, (y.G-1)*b.k + y.I
	}
	return (b.n-y.G)*b.k + y.I, (x.G-1)*b.k + x.I
}

func (g *state) View() any {
	b := g.b
	n, k := b.n, b.k
	v := view{Level: g.Level, Day: g.Day, World: b.w.Name, Groups: n, K: k, Marks: g.Marks, Used: g.Used,
		Broken: []int{}, Clash: []int{}, Wrong: []int{}, Off: []int{}, Answer: []string{}, Solved: g.Solved(),
		CanUndo: len(g.Undo) > 0, Checked: g.Checked, Mistakes: min(g.Mistakes+g.Hints, numsquare.MaxCount),
		Hints: g.Hints, Hint: g.hint - 1, Why: g.why,
		Record: strconv.Itoa(n) + "x" + strconv.Itoa(k) + g.Level}
	for r := 0; r < n-1; r++ {
		rg := 0
		if r > 0 {
			rg = n - r
		}
		for t := 0; t < k; t++ {
			v.Rows = append(v.Rows, b.label(el{rg, t}))
			v.Cols = append(v.Cols, b.label(el{r + 1, t}))
		}
	}
	for c := 0; c < b.ncell; c++ {
		r, col := b.place(c)
		v.At = append(v.At, r, col)
	}
	for _, c := range b.clues {
		v.Clues = append(v.Clues, b.sentence(c))
	}
	s := &solver{b: b, st: g.Marks}
	for ci, c := range b.clues {
		if !s.can(c) {
			v.Broken = append(v.Broken, ci)
		}
	}
	v.Clash = clashCells(s)
	for i, m := range g.Marks {
		if m != open && m != g.sol[i] {
			v.Off = append(v.Off, i)
			if g.Checked {
				v.Wrong = append(v.Wrong, i)
			}
		}
		if g.sol[i] == tick && m != tick {
			v.Left++
		}
	}
	if v.Solved {
		v.Answer = b.answerLines()
	}
	switch {
	case v.Solved:
		v.Status = "Solved."
	case len(v.Clash) > 0:
		v.Status = "A mark breaks the one-each rule."
	case len(v.Broken) > 0:
		v.Status = "Sentence " + strconv.Itoa(v.Broken[0]+1) + " can no longer be true."
	case g.Checked && len(v.Wrong) > 0:
		v.Status = plural(len(v.Wrong), "mark is", "marks are") + " wrong."
	case g.Checked:
		v.Status = "No wrong marks so far."
	default:
		v.Status = plural(v.Left, "tick", "ticks") + " still to place."
	}
	return v
}

// clashCells: the cells that break the one-each rule: two ticks in a line, a line of crosses only, or a cross
// between two items ticked with the same third.
func clashCells(s *solver) []int {
	b := s.b
	bad := make([]bool, b.ncell)
	for _, ln := range b.lines {
		ticks, crosses := 0, 0
		for _, c := range ln.cells {
			switch s.st[c] {
			case tick:
				ticks++
			case cross:
				crosses++
			}
		}
		for _, c := range ln.cells {
			if ticks > 1 && s.st[c] == tick || crosses == len(ln.cells) {
				bad[c] = true
			}
		}
	}
	for c := 0; c < b.ncell; c++ {
		if s.st[c] != tick {
			continue
		}
		x, z := b.ends(c)
		for h := 0; h < b.n; h++ {
			if h == x.G || h == z.G {
				continue
			}
			for j := 0; j < b.k; j++ {
				y := el{h, j}
				if s.at(z, y) == tick && s.at(x, y) == cross {
					bad[b.cell(x, y)] = true
				}
			}
		}
	}
	out := []int{}
	for c, x := range bad {
		if x {
			out = append(out, c)
		}
	}
	return out
}

// maxTries bounds the puzzles a maker tries before it gives up (TRIES_MEASURE=1 in logicgrid_test.go measures the
// tries); tests set it lower.
var maxTries = 400

// todayMakes: today's puzzle comes from the date alone, so a fresh try on New would give up again; instead the
// maker goes on from the same random stream up to this many times. Every tablet goes the same way.
const todayMakes = 3

// errNoPuzzle: the maker reached maxTries. The page shows it, and New starts a fresh try.
var errNoPuzzle = errors.New("could not make a puzzle, try again")

// Generate makes a puzzle of the level.
func Generate(rnd *rand.Rand, level string) (*board, error) {
	b, _, err := generate(rnd, level)
	return b, err
}

// generate draws puzzles (gen1) until one needs exactly the level's tier and has at most maxClues sentences. It
// also says how many it drew.
func generate(rnd *rand.Rand, level string) (*board, int, error) {
	want := numsquare.Levels[level]
	for tries := 1; tries <= maxTries; tries++ {
		b := gen1(rnd, level)
		if b == nil || !thin(b, rnd, want) || len(b.clues) > maxClues[level] || tierOf(b) != want {
			continue
		}
		return b, tries, nil
	}
	return nil, maxTries, errNoPuzzle
}

// weights: how often each pattern is drawn while the sentences are added.
var weights = [kindCount]int{kIs: 2, kNot: 3, kEither: 3, kPair: 3, kLess: 2, kMore: 2, kExact: 2, kNext: 2}

// maxAdd bounds the sentences gen1 adds before the answer is the only one.
const maxAdd = 40

// gen1: a world, its groups and words, a random answer, and true sentences of the level's patterns added at
// random until the plain search finds one answer; nil when maxAdd sentences do not get there.
func gen1(rnd *rand.Rand, level string) *board {
	sh := shapes[level]
	n, k := sh[0], sh[1]
	w := rnd.IntN(len(worlds))
	wd := &worlds[w]
	groups := []int{0}
	var others []int
	for g := 1; g < len(wd.Groups); g++ {
		if wd.Groups[g].Order {
			groups = append(groups, g)
		} else {
			others = append(others, g)
		}
	}
	rnd.Shuffle(len(others), func(i, j int) { others[i], others[j] = others[j], others[i] })
	groups = append(groups, others[:n-2]...)
	slices.Sort(groups)
	wordsOf := make([][]int, n)
	has := make([][]int, n)
	for p, wg := range groups {
		if wd.Groups[wg].Order {
			start := rnd.IntN(len(wd.Groups[wg].Words) - k + 1)
			for i := 0; i < k; i++ {
				wordsOf[p] = append(wordsOf[p], start+i)
			}
		} else {
			wordsOf[p] = rnd.Perm(len(wd.Groups[wg].Words))[:k]
			slices.Sort(wordsOf[p])
		}
		has[p] = rnd.Perm(k)
	}
	for x := range has[0] {
		has[0][x] = x
	}
	b := newBoard(w, groups, wordsOf, has, nil)
	cands := b.candidates(rnd, level)
	for len(b.clues) < maxAdd {
		total := 0
		for kind, cs := range cands {
			if len(cs) > 0 {
				total += weights[kind]
			}
		}
		if total == 0 {
			return nil
		}
		r := rnd.IntN(total)
		kind := 0
		for ; kind < kindCount; kind++ {
			if len(cands[kind]) > 0 {
				if r < weights[kind] {
					break
				}
				r -= weights[kind]
			}
		}
		cs := cands[kind]
		i := rnd.IntN(len(cs))
		b.clues = append(b.clues, cs[i])
		cs[i] = cs[len(cs)-1]
		cands[kind] = cs[:len(cs)-1]
		if len(b.clues) >= 3 && b.count(2) == 1 {
			return b
		}
	}
	return nil
}

// candidates: every true sentence of the level's patterns, by pattern.
func (b *board) candidates(rnd *rand.Rand, level string) [kindCount][]clue {
	var out [kindCount][]clue
	n, k := b.n, b.k
	allowed := func(kind int) bool { return slices.Contains(kindsAt[level], kind) }
	item := func(g, x int) el { return el{g, b.has[g][x]} }
	for g := 0; g < n; g++ {
		for h := g + 1; h < n; h++ {
			for x := 0; x < k; x++ {
				for y := 0; y < k; y++ {
					a, c := item(g, x), item(h, y)
					if g != 0 && rnd.IntN(2) == 0 {
						a, c = c, a
					}
					kind := kNot
					if x == y {
						kind = kIs
					}
					out[kind] = append(out[kind], clue{Kind: kind, It: []el{a, c}})
				}
			}
		}
	}
	for g := 0; g < n; g++ {
		for h := 0; h < n; h++ {
			if g == h {
				continue
			}
			for x := 0; x < k; x++ {
				for y := 0; y < k; y++ {
					if y == x {
						continue
					}
					y1, y2 := item(h, x), item(h, y)
					if rnd.IntN(2) == 0 {
						y1, y2 = y2, y1
					}
					out[kEither] = append(out[kEither], clue{Kind: kEither, It: []el{item(g, x), y1, y2}})
				}
			}
		}
	}
	if allowed(kPair) {
		for x1 := 0; x1 < k; x1++ {
			for x2 := 0; x2 < k; x2++ {
				if x1 == x2 {
					continue
				}
				for ga := 1; ga < n; ga++ {
					for gb := 1; gb < n; gb++ {
						if ga == gb && x1 > x2 {
							continue // the same sentence with the other order of A and B
						}
						xs := []el{{0, x1}, {0, x2}}
						if rnd.IntN(2) == 0 {
							xs[0], xs[1] = xs[1], xs[0]
						}
						out[kPair] = append(out[kPair], clue{Kind: kPair, It: []el{xs[0], xs[1], item(ga, x1), item(gb, x2)}})
					}
				}
			}
		}
	}
	for gx := 0; gx < n; gx++ {
		for gy := 0; gy < n; gy++ {
			if gx == b.order || gy == b.order {
				continue
			}
			for x := 0; x < k; x++ {
				for y := 0; y < k; y++ {
					if x == y {
						continue
					}
					X, Y := item(gx, x), item(gy, y)
					d := b.val(b.has[b.order][x]) - b.val(b.has[b.order][y])
					kind := kLess
					if d > 0 {
						kind = kMore
					}
					if allowed(kind) {
						out[kind] = append(out[kind], clue{Kind: kind, It: []el{X, Y}})
					}
					if allowed(kExact) {
						out[kExact] = append(out[kExact], clue{Kind: kExact, It: []el{X, Y}, D: d})
					}
					if allowed(kNext) && (d == 1 || d == -1) {
						out[kNext] = append(out[kNext], clue{Kind: kNext, It: []el{X, Y}})
					}
				}
			}
		}
	}
	return out
}

// thin takes away sentences, in random order, while the tiers still solve the puzzle: first while the lowest tier
// does, then the next, up to the level's (the low tiers are quick, so the slow what-ifs only judge the last
// sentences); false when the puzzle with every sentence is not solved at the level's tier.
func thin(b *board, rnd *rand.Rand, want int) bool {
	if _, _, _, ok := solve(b, want); !ok {
		return false
	}
	for t := 1; t <= want; t++ {
		if _, _, _, ok := solve(b, t); !ok {
			continue
		}
		all := b.clues
		keep := make([]bool, len(all))
		for i := range keep {
			keep[i] = true
		}
		for _, i := range rnd.Perm(len(all)) {
			keep[i] = false
			b.clues = pick(all, keep)
			if _, _, _, ok := solve(b, t); !ok {
				keep[i] = true
			}
		}
		b.clues = pick(all, keep)
	}
	return true
}

func pick(all []clue, keep []bool) []clue {
	out := make([]clue, 0, len(all))
	for i, c := range all {
		if keep[i] {
			out = append(out, c)
		}
	}
	return out
}
