package neighbours

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"testing"
	"time"

	"gamespaper/games/numsquare"
	"gamespaper/kit"
)

// refSolver: the solver as a fresh look at every number and pair for each step, with no running counts. The
// solver (solver.go) keeps counts so a step is quick; TestSolverSteps holds that it takes the same steps.
type refSolver struct {
	b     *board
	st    []int8
	steps []step
	tier  int
	log   bool
	next  int // where the next what-if starts (round-robin)
	ifs   int // the what-ifs so far
	clash clash
	// maxIfs: the what-ifs a run may use; depth: how many more marks a what-if's clash may take (MaxDepth; a
	// hint goes deeper only where nothing within it is left); limit, marked: a what-if's bound and its marks.
	maxIfs, depth, limit, marked int
}

func newRefSolver(b *board, st []int8) *refSolver {
	return &refSolver{b: b, st: append([]int8(nil), st...), log: true, maxIfs: numsquare.MaxIfs, depth: numsquare.MaxDepth,
		limit: noLimit}
}

func (s *refSolver) clone() *refSolver {
	return &refSolver{b: s.b, st: append([]int8(nil), s.st...), limit: noLimit}
}

func (s *refSolver) set(i int, m int8, why, at, other, tier int, f ifStep) {
	s.st[i] = m
	s.tier = max(s.tier, tier)
	s.marked++
	if s.log {
		s.steps = append(s.steps, step{I: i, M: m, Why: why, At: at, Other: other, Tier: tier, If: f})
	}
}

// refPairs: the numbers whose squares overlap, by a look at every two of them (the board's index takes a window).
func refPairs(b *board) [][2]int {
	var out [][2]int
	dist := func(x int) int { return max(x, -x) }
	for x, a := range b.clues {
		for _, c := range b.clues[x+1:] {
			if dist(a/b.n-c/b.n) <= 2 && dist(a%b.n-c%b.n) <= 2 {
				out = append(out, [2]int{a, c})
			}
		}
	}
	return out
}

func (s *refSolver) tier1() bool {
	var buf [9]int
	for _, c := range s.b.clues {
		blacks, opens := refAround(s, c, &buf)
		k := int(s.b.nums[c])
		switch {
		case len(opens) == 0:
		case blacks == k:
			s.set(opens[0], ring, whyFull, c, -1, 1, ifStep{})
			return true
		case blacks+len(opens) == k:
			s.set(opens[0], black, whyNeed, c, -1, 1, ifStep{})
			return true
		}
	}
	return false
}

func (s *refSolver) tier2() bool {
	b := s.b
	var opens cells
	for i, m := range s.st {
		if m == open {
			opens.add(i)
		}
	}
	if opens.empty() {
		return false
	}
	// Per number: the open cells of its square and the black cells it still needs.
	open := make([]cells, len(b.nums))
	need := make([]int, len(b.nums))
	for _, c := range b.clues {
		open[c] = b.sq[c].and(opens)
		need[c] = int(b.nums[c])
		for _, j := range b.square[c] {
			if s.st[j] == black {
				need[c]--
			}
		}
	}
	for _, p := range refPairs(b) {
		if open[p[0]].empty() && open[p[1]].empty() {
			continue
		}
		for _, ab := range [2][2]int{{p[0], p[1]}, {p[1], p[0]}} {
			a, c := ab[0], ab[1]
			needA, needC := need[a], need[c]
			onlyA, both, onlyC := open[a].andNot(b.sq[c]), open[a].and(b.sq[c]), open[c].andNot(b.sq[a])
			nA, nB, nC := onlyA.count(), both.count(), onlyC.count()
			lo := max(0, needA-nA, needC-nC)
			hi := min(nB, needA, needC)
			if lo > hi {
				continue // the marks break a rule; broken() or a what-if finds it
			}
			// The first number's own part, then the shared part; the second number's part comes with the pair
			// the other way round.
			switch {
			case nA > 0 && needA-lo == 0:
				s.set(onlyA.first(), ring, whyPairWhite, a, c, 2, ifStep{})
				return true
			case nA > 0 && needA-hi == nA:
				s.set(onlyA.first(), black, whyPairBlack, a, c, 2, ifStep{})
				return true
			case nB > 0 && hi == 0:
				s.set(both.first(), ring, whyPairWhite, a, c, 2, ifStep{})
				return true
			case nB > 0 && lo == nB:
				s.set(both.first(), black, whyPairBlack, a, c, 2, ifStep{})
				return true
			}
		}
	}
	return false
}

func (s *refSolver) broken() bool {
	var buf [9]int
	for _, c := range s.b.clues {
		blacks, opens := refAround(s, c, &buf)
		k := int(s.b.nums[c])
		if blacks > k {
			s.clash = clash{clashOver, c}
			return true
		}
		if blacks+len(opens) < k {
			s.clash = clash{clashUnder, c}
			return true
		}
	}
	return false
}

func (s *refSolver) try(i int, m int8, limit int) (ifStep, bool) {
	c := s.clone()
	c.st[i] = m
	c.limit = limit
	if c.settle(2) {
		return ifStep{}, false
	}
	return ifStep{i: i, depth: c.marked, try: m, c: c.clash}, true
}

func (s *refSolver) tier3() bool {
	if s.ifs >= s.maxIfs {
		return false
	}
	all := len(s.st)
	for k := range all {
		i := (s.next + k) % all
		if s.st[i] != open {
			continue
		}
		for _, try := range []int8{black, ring} {
			if f, ok := s.try(i, try, s.depth); ok {
				s.next = i
				s.ifs++
				if try == black {
					s.set(i, ring, whyIfBlack, i, -1, 3, f)
				} else {
					s.set(i, black, whyIfWhite, i, -1, 3, f)
				}
				return true
			}
		}
	}
	return false
}

func (s *refSolver) settle(maxTier int) bool {
	for {
		if s.marked > s.limit {
			return true
		}
		if s.broken() {
			return false
		}
		switch {
		case s.tier1():
		case maxTier >= 2 && s.tier2():
		case maxTier >= 3 && s.tier3():
		default:
			return true
		}
	}
}

func refAround(s *refSolver, c int, buf *[9]int) (blacks int, opens []int) {
	opens = buf[:0]
	for _, j := range s.b.square[c] {
		switch s.st[j] {
		case black:
			blacks++
		case open:
			opens = append(opens, j)
		}
	}
	return blacks, opens
}

// TestSolverSteps: the solver and the fresh look take the same steps in the same order, with the same tier, what-ifs
// and clash, on boards of every size: random answers, their numbers thinned at random to several densities, from no
// marks and from some of the answer's marks (as a hint starts), to every tier, with the game's bounds and with the
// hint's (no bound on what-ifs, deeper).
func TestSolverSteps(t *testing.T) {
	runs, done, withIfs, broke := 0, 0, 0, 0
	var again solver // one solver for every board, as thin and tierOf use it
	reused, reusedDone := 0, 0
	for _, n := range []int{5, 8, 9} {
		for seed := uint64(1); seed <= 120; seed++ {
			rnd := kit.Rand(seed, 777)
			nums, blacks := gen1(rnd, n)
			keep := []float64{1, 0.7, 0.5, 0.4, 0.3}[seed%5]
			b := newBoard(n, nums)
			for i := range nums { // one number at a time, as thin takes them: the index is made again each time
				if rnd.Float64() > keep {
					b.nums[i] = none
					b.index()
				}
			}
			start := make([]int8, n*n)
			if seed%3 == 0 {
				for i := range start {
					if rnd.Float64() < 0.3 {
						start[i] = ring
						if blacks[i] {
							start[i] = black
						}
					}
				}
			}
			if seed%7 == 0 { // a wrong mark too: the clash comes at once or soon
				start[rand.New(rand.NewPCG(seed, 1)).IntN(n*n)] = black
			}
			for tier := 1; tier <= 3; tier++ {
				// The solver used again says what a fresh look from no marks says, with the same marks.
				r0 := newRefSolver(b, make([]int8, n*n))
				want := r0.settle(tier) && !slicesHas(r0.st, open)
				if got := again.solves(b, tier); got != want || !reflect.DeepEqual(again.st, r0.st) {
					t.Fatalf("%d seed %d tier %d: the solver used again says %v with marks %v, the fresh look %v with %v", n, seed, tier, got, again.st, want, r0.st)
				}
				reused++
				if want {
					reusedDone++
				}
				for _, deep := range []bool{false, true} {
					s, r := newSolver(b, start), newRefSolver(b, start)
					if deep {
						s.maxIfs, s.depth = noLimit, numsquare.MaxDepth+3
						r.maxIfs, r.depth = noLimit, numsquare.MaxDepth+3
					}
					okS, okR := s.settle(tier), r.settle(tier)
					at := fmt.Sprintf("%d seed %d tier %d deep %v", n, seed, tier, deep)
					if okS != okR || s.tier != r.tier || s.ifs != r.ifs || s.clash != r.clash || !reflect.DeepEqual(s.st, r.st) {
						t.Fatalf("%s: ok %v %v, tier %d %d, ifs %d %d, clash %v %v", at, okS, okR, s.tier, r.tier, s.ifs, r.ifs, s.clash, r.clash)
					}
					if !reflect.DeepEqual(s.steps, r.steps) {
						for k := range min(len(s.steps), len(r.steps)) {
							if s.steps[k] != r.steps[k] {
								t.Fatalf("%s: step %d: %+v, the fresh look %+v", at, k, s.steps[k], r.steps[k])
							}
						}
						t.Fatalf("%s: %d steps, the fresh look %d", at, len(s.steps), len(r.steps))
					}
					runs++
					if okR && s.full() {
						done++
					}
					if r.ifs > 0 {
						withIfs++
					}
					if !okR {
						broke++
					}
				}
			}
		}
	}
	t.Logf("%d runs alike: %d finished, %d with what-ifs, %d broke a rule", runs, done, withIfs, broke)
	if done == 0 || withIfs == 0 || broke == 0 {
		t.Fatal("the runs miss a case")
	}
	t.Logf("one solver used again %d times: %d finished", reused, reusedDone)
	if reusedDone == 0 || reusedDone == reused {
		t.Fatal("the solver used again misses a case")
	}
}

func slicesHas(x []int8, m int8) bool {
	for _, v := range x {
		if v == m {
			return true
		}
	}
	return false
}

// TestSolverQuicker: on boards of 9 thinned as the maker thins them, the solver's solves (running counts, no steps,
// one solver used again) take less than an eighth of the time of the fresh look, measured in turn in one process,
// so a busy machine slows both. Measured 2026-12-12: 17.9 times quicker; a solver that looks at every pair again
// for each step is 4.2 times quicker and fails here. The wall clock of TestGeneratorTime would not say so.
func TestSolverQuicker(t *testing.T) {
	const n = 9
	var again solver
	var quick, slow time.Duration
	boards := 0
	for seed := uint64(1); seed <= 60; seed++ {
		rnd := kit.Rand(seed, 778)
		nums, _ := gen1(rnd, n)
		b := newBoard(n, nums)
		keep := []float64{0.7, 0.5, 0.4}[seed%3]
		for i := range nums {
			if rnd.Float64() > keep {
				b.nums[i] = none
			}
		}
		b.index()
		boards++
		for range 8 {
			t0 := time.Now()
			got := again.solves(b, 3)
			t1 := time.Now()
			r := newRefSolver(b, make([]int8, n*n))
			want := r.settle(3) && !slicesHas(r.st, open)
			slow += time.Since(t1)
			quick += t1.Sub(t0)
			if got != want {
				t.Fatalf("seed %d: the solver says %v, the fresh look %v", seed, got, want)
			}
		}
	}
	t.Logf("%d boards of %d, 8 solves each: the solver %v, the fresh look %v, %.1f times", boards, n, quick, slow, float64(slow)/float64(quick))
	if 8*quick > slow {
		t.Fatalf("the solver took %v, the fresh look %v: less than 8 times quicker", quick, slow)
	}
}
