package linegrid

// The solver's engine: it marks pieces line or cross with named steps, the way a person does, in three tiers.
// The steps every line puzzle shares are here; each game adds its own (Rules.Step).
//
//   - Tier 1, single steps, each about one point: a point with two pieces of line takes no more (WhyFull); a line
//     that ends at a point with one way left goes on there (WhyOnlyWay); a point without line and with one way
//     left stays empty, since a line can not stop (WhyDeadEnd); a point the line has to pass, with exactly two
//     ways left, takes both (WhyMust); once the line is one closed loop that keeps every rule, every piece left
//     stays empty (WhyClosed).
//   - Tier 2, the whole loop: a piece that would close a loop too early gets a cross (WhyLoop): other line stays
//     outside it, or a clue is not met yet.
//   - Tier 3, what-if: line (or a cross) on a piece, followed by tiers 1 and 2 on a copy, breaks a rule, so the
//     piece takes the other mark (WhyIfLine, WhyIfCross). As in the number puzzles (numsquare.MaxIfs, MaxDepth),
//     a what-if counts only when its rule breaks within MaxDepth more marks, and a puzzle may need at most MaxIfs
//     of them.
//
// The level of a puzzle is the lowest tier that solves it.

import (
	"strconv"

	"gamespaper/games/numsquare"
)

// The shared steps. A game numbers its own from WhyGame on.
const (
	WhyFull = iota
	WhyOnlyWay
	WhyDeadEnd
	WhyMust
	WhyLoop
	WhyIfLine
	WhyIfCross
	WhyClosed
	WhyGame = 10
)

// Rules are a game's own part of the solver.
type Rules interface {
	// Step takes one step of the game's own of tier 1 or 2 with s.Set and says true; false when it has none.
	Step(s *Solver, tier int) bool
	// Broken: a rule of the game the marks break, as a what-if's own sentence without its capital and full stop
	// ("the 2 in row 1, column 3 would get three sides"); "" for none.
	Broken(s *Solver) string
	// Short: marks in which every piece is line or cross and the line is one closed loop: a rule the loop leaves
	// unmet ("the 2 in row 1, column 3 has one side"), or "" when the loop is the answer.
	Short(marks []int8) string
	// Must: the line has to pass point p: what is there ("the white bead in row 2, column 3"), or "".
	Must(p int) string
	// Reason: the hint's sentence for a step of the game's own (Why from WhyGame on).
	Reason(st Step) string
}

// If is one what-if: piece E marked Try, and after Depth more marks the rule broke as Clash says.
type If struct {
	E     int
	Try   int8
	Depth int
	Clash string
}

// Step is one mark of the solver and its reason.
type Step struct {
	E    int
	M    int8 // line or cross
	Why  int
	Tier int
	At   int    // the point, clue or line the reason is about; -1 for none
	Says string // for WhyLoop: what the early loop leaves out; for a game's step: its own words, if any
	If   If     // for WhyIfLine and WhyIfCross
}

// Solver holds the marks of one run.
type Solver struct {
	G     *Grid
	Rules Rules
	St    []int8
	Lines []int // per point: its line pieces
	Opens []int // per point: its open pieces
	steps []Step
	tier  int
	log   bool
	next  int // where the next what-if starts (round-robin)
	ifs   int // the what-ifs so far
	clash string
	done  bool // the line is one closed loop that keeps every rule (broken() sets it)
	// MaxIfs: the what-ifs a run may use; limit, marked: a what-if's bound and its marks so far.
	MaxIfs, limit, marked int
	root                  []int // cycle's scratch, shared with clones (one runs at a time)
}

// NoLimit: no bound on the what-ifs of a run (a hint from the player's marks).
const NoLimit = 1 << 30

// NewSolver starts a run from the marks st (they are copied).
func NewSolver(g *Grid, r Rules, st []int8) *Solver {
	s := &Solver{G: g, Rules: r, St: append([]int8(nil), st...), log: true, MaxIfs: numsquare.MaxIfs, limit: NoLimit,
		Lines: make([]int, g.Points), Opens: make([]int, g.Points)}
	for e, m := range s.St {
		for _, p := range g.Ends[e] {
			switch m {
			case Line:
				s.Lines[p]++
			case Open:
				s.Opens[p]++
			}
		}
	}
	return s
}

func (s *Solver) clone() *Solver {
	return &Solver{G: s.G, Rules: s.Rules, St: append([]int8(nil), s.St...), limit: NoLimit,
		Lines: append([]int(nil), s.Lines...), Opens: append([]int(nil), s.Opens...), root: s.root}
}

// Set marks open piece e line or cross for the reason why of tier tier, about at.
func (s *Solver) Set(e int, m int8, why, tier, at int) {
	s.SetStep(Step{E: e, M: m, Why: why, Tier: tier, At: at})
}

// SetStep marks a step's piece.
func (s *Solver) SetStep(st Step) {
	e := st.E
	s.St[e] = st.M
	for _, p := range s.G.Ends[e] {
		s.Opens[p]--
		if st.M == Line {
			s.Lines[p]++
		}
	}
	s.tier = max(s.tier, st.Tier)
	s.marked++
	if s.log {
		s.steps = append(s.steps, st)
	}
}

// Steps: the run's steps so far; Tier: the highest tier it used.
func (s *Solver) Steps() []Step { return s.steps }
func (s *Solver) Tier() int     { return s.tier }

// points takes one shared single step at a point.
func (s *Solver) points() bool {
	g := s.G
	for p := 0; p < g.Points; p++ {
		if s.Opens[p] == 0 {
			continue
		}
		k := s.Lines[p]
		switch {
		case k == 2:
			s.Set(s.firstOpen(p), Cross, WhyFull, 1, p)
			return true
		case k == 1 && s.Opens[p] == 1:
			s.Set(s.firstOpen(p), Line, WhyOnlyWay, 1, p)
			return true
		case k == 0 && s.Opens[p] == 1:
			s.Set(s.firstOpen(p), Cross, WhyDeadEnd, 1, p)
			return true
		case k+s.Opens[p] == 2 && s.Rules.Must(p) != "":
			s.Set(s.firstOpen(p), Line, WhyMust, 1, p)
			return true
		}
	}
	return false
}

// closed: the line is one closed loop that keeps every rule: an open piece stays empty.
func (s *Solver) closed() bool {
	for e, m := range s.St {
		if m == Open {
			s.Set(e, Cross, WhyClosed, 1, -1)
			return true
		}
	}
	return false
}

func (s *Solver) firstOpen(p int) int {
	for _, e := range s.G.At[p] {
		if s.St[e] == Open {
			return e
		}
	}
	return -1
}

// Partners: per point at the end of a path of line (one line piece), the point at its other end; -1 elsewhere.
func (s *Solver) Partners() []int {
	g := s.G
	out := make([]int, g.Points)
	for p := range out {
		out[p] = -1
	}
	for p := 0; p < g.Points; p++ {
		if s.Lines[p] != 1 || out[p] >= 0 {
			continue
		}
		q, from := p, -1
		for {
			next := -1
			for _, e := range g.At[q] {
				if s.St[e] == Line && e != from {
					next = e
					break
				}
			}
			if next < 0 {
				break
			}
			q, from = g.Other(next, q), next
			if s.Lines[q] != 2 {
				break
			}
		}
		out[p], out[q] = q, p
	}
	return out
}

// Closed: the marks with piece e line and every other open piece crossed.
func (s *Solver) Closed(e int) []int8 {
	m := append([]int8(nil), s.St...)
	for f, x := range m {
		if x == Open {
			m[f] = Cross
		}
	}
	if e >= 0 {
		m[e] = Line
	}
	return m
}

// early: closing the loop with piece e (it joins the two ends of one path) leaves something out: what, or "".
func (s *Solver) early(e int) string {
	m := s.Closed(e)
	sh := s.G.ShapeOf(m)
	if len(sh.Loop) != sh.Count {
		return "other " + s.G.Word + " stays outside it"
	}
	return s.Rules.Short(m)
}

// closing: what closing a loop through piece e does, in words: "close a loop", or for a loop through the
// outside point (railway) "connect the gates".
func (s *Solver) closing(loop []int) string {
	if s.G.Outside >= 0 {
		for _, e := range loop {
			if s.G.IsExtra(e) {
				return "connect the gates"
			}
		}
	}
	return "close a loop"
}

// loops takes one step of tier 2: a piece that would close a loop too early gets a cross.
func (s *Solver) loops() bool {
	part := s.Partners()
	for e, m := range s.St {
		if m != Open {
			continue
		}
		a, b := s.G.Ends[e][0], s.G.Ends[e][1]
		if part[a] != b {
			continue
		}
		if why := s.early(e); why != "" {
			c := s.closing(s.G.ShapeOf(s.Closed(e)).Loop)
			s.SetStep(Step{E: e, M: Cross, Why: WhyLoop, Tier: 2, At: -1, Says: why, If: If{E: e, Try: Line, Clash: c}})
			return true
		}
	}
	return false
}

// broken: the marks break a rule (s.clash says which).
func (s *Solver) broken() bool {
	g := s.G
	for p := 0; p < g.Points; p++ {
		k := s.Lines[p]
		switch {
		case k > 2:
			s.clash = "the " + s.pointWords(p) + " would have three pieces of " + g.Word
			return true
		case k == 1 && s.Opens[p] == 0:
			s.clash = "the " + g.Word + " would stop at the " + s.pointWords(p)
			return true
		case k+s.Opens[p] < 2:
			if must := s.Rules.Must(p); must != "" {
				s.clash = "the " + g.Word + " could no longer pass " + must
				return true
			}
		}
	}
	if c := s.Rules.Broken(s); c != "" {
		s.clash = c
		return true
	}
	s.done = false
	if !s.cycle() {
		return false
	}
	sh := g.ShapeOf(s.St)
	if sh.Loops > 0 {
		c := "the " + g.Word + " would " + s.closing(sh.Loop)
		if len(sh.Loop) != sh.Count || sh.Loops > 1 {
			s.clash = c + " with other " + g.Word + " outside it"
			return true
		}
		if short := s.Rules.Short(s.Closed(-1)); short != "" {
			s.clash = c + " while " + short
			return true
		}
		s.done = true
	}
	return false
}

// cycle: the line pieces close a ring. broken asks after every mark; ShapeOf, which says more, is slower, so it
// runs only then.
func (s *Solver) cycle() bool {
	if len(s.root) != s.G.Points {
		s.root = make([]int, s.G.Points)
	}
	root := s.root
	for p := range root {
		root[p] = p
	}
	find := func(p int) int {
		for root[p] != p {
			root[p] = root[root[p]]
			p = root[p]
		}
		return p
	}
	for e, m := range s.St {
		if m == Line {
			a, b := find(s.G.Ends[e][0]), find(s.G.Ends[e][1])
			if a == b {
				return true
			}
			root[a] = b
		}
	}
	return false
}

func (s *Solver) pointWords(p int) string {
	if s.G.Noun == "dot" {
		return "dot at " + s.G.Where(p)
	}
	return "cell in " + s.G.Where(p)
}

// try is the what-if "piece e takes mark m": its clash within limit more marks, or false.
func (s *Solver) try(e int, m int8, limit int) (If, bool) {
	c := s.clone()
	c.log = false
	c.SetStep(Step{E: e, M: m})
	c.marked = 0
	c.limit = limit
	if c.settle(2) {
		return If{}, false
	}
	return If{E: e, Try: m, Depth: c.marked, Clash: c.clash}, true
}

// tier3 takes one what-if step: the first, from where the last one left off, whose rule breaks within MaxDepth
// more marks; at most MaxIfs in a run.
func (s *Solver) tier3() bool {
	if s.ifs >= s.MaxIfs {
		return false
	}
	n := len(s.St)
	for k := range s.St {
		e := (s.next + k) % n
		if s.St[e] != Open {
			continue
		}
		for _, try := range []int8{Line, Cross} {
			if f, ok := s.try(e, try, numsquare.MaxDepth); ok {
				s.next = e
				s.ifs++
				if try == Line {
					s.SetStep(Step{E: e, M: Cross, Why: WhyIfLine, Tier: 3, At: -1, If: f})
				} else {
					s.SetStep(Step{E: e, M: Line, Why: WhyIfCross, Tier: 3, At: -1, If: f})
				}
				return true
			}
		}
	}
	return false
}

// Settle takes steps up to maxTier until none is left, or until it marked more than its limit; false when the
// marks break a rule on the way.
func (s *Solver) Settle(maxTier int) bool { return s.settle(maxTier) }

func (s *Solver) settle(maxTier int) bool {
	for {
		if s.marked > s.limit {
			return true
		}
		if s.broken() {
			return false
		}
		switch {
		case s.done && s.closed():
		case s.points():
		case s.Rules.Step(s, 1):
		case maxTier >= 2 && (s.Rules.Step(s, 2) || s.loops()):
		case maxTier >= 3 && s.tier3():
		default:
			return true
		}
	}
}

// Full: no piece is open.
func (s *Solver) Full() bool {
	for _, m := range s.St {
		if m == Open {
			return false
		}
	}
	return true
}

// Solve: the one answer from the marks start (the givens), with the steps and the highest tier used; ok false
// when the tiers up to maxTier do not finish it, or it breaks a rule.
func Solve(g *Grid, r Rules, start []int8, maxTier int) (sol []int8, steps []Step, tier int, ok bool) {
	s := NewSolver(g, r, start)
	if !s.settle(maxTier) || !s.Full() || !g.OneLoop(s.St) || r.Short(s.St) != "" {
		return nil, nil, 0, false
	}
	return s.St, s.steps, s.tier, true
}

// TierOf: the lowest tier that solves the puzzle, 0 for none.
func TierOf(g *Grid, r Rules, start []int8) int {
	for t := 1; t <= 3; t++ {
		if _, _, _, ok := Solve(g, r, start, t); ok {
			return t
		}
	}
	return 0
}

// Reason: the hint's sentence for a step.
func Reason(g *Grid, r Rules, st Step) string {
	w := g.Word
	end := func() string { return "The " + g.Noun + " at its " + g.EndWord(st.E, st.At) + " end" }
	switch st.Why {
	case WhyFull:
		return end() + " already has two pieces of " + w + ", so this piece stays empty."
	case WhyOnlyWay:
		return "The " + w + " that ends at its " + g.EndWord(st.E, st.At) + " end has no other way to go on, so this piece is " + w + "."
	case WhyDeadEnd:
		return end() + " has no other way left, and the " + w + " can not stop there. So this piece stays empty."
	case WhyMust:
		return "The " + w + " has to pass " + r.Must(st.At) + ", and only two ways are left there. So this piece is " + w + "."
	case WhyClosed:
		if g.Outside >= 0 {
			return "The " + w + " already connects the gates, so this piece stays empty."
		}
		return "The " + w + " is already one closed loop, so this piece stays empty."
	case WhyLoop:
		return Cap(w) + " here would " + st.If.Clash + " while " + st.Says + ". So this piece stays empty."
	case WhyIfLine, WhyIfCross:
		f, try, so := st.If, "Try "+w+" on this piece", "So it stays empty."
		if st.Why == WhyIfCross {
			try, so = "Try this piece empty", "So it is "+w+"."
		}
		return try + Follow(f.Depth) + ". " + Cap(f.Clash) + ". " + so
	}
	return r.Reason(st)
}

// Cap: the word with a capital first letter.
func Cap(s string) string {
	if s == "" || s[0] < 'a' || s[0] > 'z' {
		return s
	}
	return string(s[0]-'a'+'A') + s[1:]
}

// Follow: how soon a what-if broke, as the end of its "Try" sentence: "" (at once), ", and 1 more mark follows",
// ", and 3 more marks follow". The clash is a sentence of its own, so no sentence passes 20 words.
func Follow(depth int) string {
	switch depth {
	case 0:
		return ""
	case 1:
		return ", and 1 more mark follows"
	}
	return ", and " + strconv.Itoa(depth) + " more marks follow"
}
