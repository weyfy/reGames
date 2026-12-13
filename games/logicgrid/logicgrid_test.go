package logicgrid

import (
	"encoding/json"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"gamespaper/games/numsquare"
	"gamespaper/kit"
)

var levels = []string{"easy", "medium", "hard"}

// seeds: the puzzles per level the long tests check.
const seeds = 200

func mk(t testing.TB, level string, seed uint64) *state {
	t.Helper()
	b, err := Generate(kit.Rand(seed, 23), level)
	if err != nil {
		t.Fatal(err)
	}
	return fresh(b, level, "")
}

func act(t testing.TB, g *state, a string) {
	t.Helper()
	if err := g.Act(json.RawMessage(a)); err != nil {
		t.Fatalf("%s: %v", a, err)
	}
}

func refused(t testing.TB, g *state, a string) {
	t.Helper()
	before, _ := g.Save()
	if err := g.Act(json.RawMessage(a)); err == nil {
		t.Fatalf("%s was taken", a)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("%s was refused but changed the game", a)
	}
}

func markAct(t testing.TB, g *state, i int, m int8) {
	t.Helper()
	b, _ := json.Marshal(map[string]any{"mark": map[string]int{"I": i, "M": int(m)}})
	act(t, g, string(b))
}

func viewOf(g *state) view { return g.View().(view) }

// made: the puzzles of the long tests, made once (in parallel) and shared.
type made struct {
	b     *board
	tries int
	took  time.Duration // the wall time of the call
	cpu   time.Duration // the CPU time of the thread that made it; -1 where the system does not say
}

// threadCPU: the CPU time the calling thread has used (Linux, RUSAGE_THREAD), or -1. A full ./build.sh test runs
// many test programs at once on a shared machine, so the wall time of one call says more about the others than
// about the call; the thread's own CPU time does not.
func threadCPU() time.Duration {
	const rusageThread = 1
	var ru syscall.Rusage
	if syscall.Getrusage(rusageThread, &ru) != nil {
		return -1
	}
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

var (
	madeOnce sync.Map // level -> *sync.Once
	madeAll  sync.Map // level -> []made
)

func puzzles(t testing.TB, level string) []made {
	t.Helper()
	once, _ := madeOnce.LoadOrStore(level, &sync.Once{})
	once.(*sync.Once).Do(func() {
		out := make([]made, seeds)
		var wg sync.WaitGroup
		next := make(chan int)
		for range 4 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				runtime.LockOSThread()
				defer runtime.UnlockOSThread()
				for s := range next {
					t0, c0 := time.Now(), threadCPU()
					b, tries, err := generate(kit.Rand(uint64(s+1), 23), level)
					if err != nil {
						panic(err)
					}
					cpu := threadCPU()
					if c0 < 0 || cpu < 0 {
						cpu = -1
					} else {
						cpu -= c0
					}
					out[s] = made{b, tries, time.Since(t0), cpu}
				}
			}()
		}
		for s := range seeds {
			next <- s
		}
		close(next)
		wg.Wait()
		madeAll.Store(level, out)
	})
	v, _ := madeAll.Load(level)
	return v.([]made)
}

// TestWorlds: at least 8 worlds of 4 groups of 5 words, a label of at most 8 letters, distinct words and nouns
// in a group and a world, and exactly one order group a world.
func TestWorlds(t *testing.T) {
	if len(worlds) < 8 {
		t.Fatalf("%d worlds", len(worlds))
	}
	for _, w := range worlds {
		orders, nouns := 0, map[string]bool{}
		for g, gr := range w.Groups {
			if gr.Order {
				orders++
				if g == 0 || gr.Less == "" || gr.More == "" || gr.LessBy == "" || gr.MoreBy == "" || gr.Next == "" ||
					gr.Unit == "" || gr.Units == "" {
					t.Errorf("%s: order group %d lacks a pattern", w.Name, g)
				}
			}
			if nouns[gr.Noun] {
				t.Errorf("%s: the noun %q twice", w.Name, gr.Noun)
			}
			nouns[gr.Noun] = true
			labels, phrases := map[string]bool{}, map[string]bool{}
			for _, wd := range gr.Words {
				if len(wd.Label) == 0 || len(wd.Label) > 8 {
					t.Errorf("%s: label %q", w.Name, wd.Label)
				}
				if labels[wd.Label] || phrases[wd.Phrase] {
					t.Errorf("%s: %q twice", w.Name, wd.Label)
				}
				labels[wd.Label], phrases[wd.Phrase] = true, true
			}
		}
		if orders != 1 {
			t.Errorf("%s: %d order groups", w.Name, orders)
		}
	}
}

// TestTickCrossesItsLines: a tick crosses the open cells of its row and column in the block, and Undo takes
// those crosses back with it; a cross stays, a third tap clears the cell and leaves the crosses.
func TestTickCrossesItsLines(t *testing.T) {
	g := mk(t, "hard", 1)
	b := g.b
	c := slices.Index(g.sol, tick)
	x, y := b.ends(c)
	other := b.cell(x, el{y.G, (y.I + 1) % b.k})
	markAct(t, g, other, cross)
	markAct(t, g, c, cross)
	markAct(t, g, c, tick)
	crossed := 0
	for j := 0; j < b.k; j++ {
		for _, d := range []int{b.cell(x, el{y.G, j}), b.cell(el{x.G, j}, y)} {
			if d != c && g.Marks[d] != cross {
				t.Fatalf("cell %d of the tick's lines is not crossed", d)
			}
			if d != c {
				crossed++
			}
		}
	}
	if crossed != 2*(b.k-1) {
		t.Fatalf("%d cells in the lines", crossed)
	}
	for d, m := range g.Marks {
		x2, y2 := b.ends(d)
		inLines := x2 == x && y2.G == y.G || y2 == y && x2.G == x.G
		if !inLines && m != open {
			t.Fatalf("cell %d outside the tick's lines is marked", d)
		}
	}
	markAct(t, g, c, open)
	if g.Marks[c] != open || g.Marks[b.cell(x, el{y.G, (y.I + 2) % b.k})] != cross {
		t.Fatal("clearing a tick should leave its crosses")
	}
	act(t, g, `{"undo":true}`) // the clear
	act(t, g, `{"undo":true}`) // the tick and its crosses
	for d, m := range g.Marks {
		want := open
		if d == c || d == other {
			want = cross
		}
		if m != want {
			t.Fatalf("after undo cell %d is %d, not %d", d, m, want)
		}
	}
	act(t, g, `{"undo":true}`)
	act(t, g, `{"undo":true}`)
	if slices.ContainsFunc(g.Marks, func(m int8) bool { return m != open }) || viewOf(g).CanUndo {
		t.Fatal("undo should clear the board")
	}
	refused(t, g, `{"undo":true}`)
	refused(t, g, `{"mark":{"I":-1,"M":1}}`)
	refused(t, g, `{"mark":{"I":0,"M":3}}`)
	refused(t, g, `{"mark":{"I":0,"M":0}}`)
	refused(t, g, `{"fly":true}`)
}

// TestMistakesAreWrongTicks: a wrong tick counts, a cross on the way to a tick does not (the tap goes cross,
// then tick); hints count in the view.
func TestMistakesAreWrongTicks(t *testing.T) {
	g := mk(t, "medium", 2)
	right := slices.Index(g.sol, tick)
	markAct(t, g, right, cross)
	markAct(t, g, right, tick)
	if g.Mistakes != 0 {
		t.Fatalf("a right tick counted: %d", g.Mistakes)
	}
	wrong := slices.IndexFunc(g.Marks, func(m int8) bool { return m == open })
	for g.sol[wrong] == tick || g.Marks[wrong] != open {
		wrong++
	}
	markAct(t, g, wrong, tick)
	if g.Mistakes != 1 || viewOf(g).Mistakes != 1 {
		t.Fatalf("a wrong tick: %d mistakes", g.Mistakes)
	}
	off := viewOf(g).Off
	act(t, g, `{"hint":true}`)
	if v := viewOf(g); v.Mistakes != 2 || v.Hints != 1 || !slices.Contains(off, v.Hint) || g.Marks[v.Hint] != open {
		t.Fatalf("the hint should clear a wrong mark: %d", v.Hint)
	}
}

// TestStrikeSentence: a tap on a sentence strikes it through (saved), a second brings it back.
func TestStrikeSentence(t *testing.T) {
	g := mk(t, "easy", 3)
	act(t, g, `{"use":1}`)
	data, _ := g.Save()
	h, err := load(data)
	if err != nil {
		t.Fatal(err)
	}
	if v := h.View().(view); !v.Used[1] || v.Used[0] {
		t.Fatalf("used: %v", v.Used)
	}
	act(t, g, `{"use":1}`)
	if g.Used[1] {
		t.Fatal("a second tap should bring it back")
	}
	refused(t, g, `{"use":-1}`)
	refused(t, g, `{"use":99}`)
}

// TestSolvedAndEnd: every right tick solves it (crosses do not matter); the view then shows the answer lines,
// and every action is refused: a mark, a hint, a strike, undo and check.
func TestSolvedAndEnd(t *testing.T) {
	g := mk(t, "hard", 4)
	for i, m := range g.sol {
		if m == tick {
			if viewOf(g).Solved {
				t.Fatal("solved too soon")
			}
			markAct(t, g, i, tick)
		}
	}
	v := viewOf(g)
	if !v.Solved || v.Status != "Solved." || len(v.Answer) != g.b.k || v.Record != "4x4hard" || v.Left != 0 {
		t.Fatalf("end view: %+v", v)
	}
	for x, line := range v.Answer {
		if !strings.HasPrefix(line, capital(g.b.label(el{0, x}))+": ") || strings.Count(line, ", ") != g.b.n-2 {
			t.Fatalf("answer line %q", line)
		}
	}
	refused(t, g, `{"mark":{"I":0,"M":0}}`)
	refused(t, g, `{"hint":true}`)
	refused(t, g, `{"use":0}`)
	refused(t, g, `{"undo":true}`)
	refused(t, g, `{"check":true}`)
	if len(viewOf(mk(t, "easy", 4)).Answer) != 0 {
		t.Fatal("the answer shows before the end")
	}
}

// TestCheckAndBreaks: a wrong mark is off at once and wrong after Check; a move clears Check. Two ticks in a line
// and a cross between two ticked items break the one-each rule; a mark against a sentence breaks it.
func TestCheckAndBreaks(t *testing.T) {
	g := mk(t, "hard", 5)
	b := g.b
	wrong := slices.Index(g.sol, tick)
	markAct(t, g, wrong, cross)
	v := viewOf(g)
	if !slices.Contains(v.Off, wrong) || len(v.Wrong) != 0 {
		t.Fatalf("off %v wrong %v", v.Off, v.Wrong)
	}
	act(t, g, `{"check":true}`)
	if v = viewOf(g); !slices.Equal(v.Wrong, []int{wrong}) || len(v.Broken) == 0 && v.Status != "1 mark is wrong." {
		t.Fatalf("after check: %v %q", v.Wrong, v.Status)
	}
	act(t, g, `{"undo":true}`)
	if v = viewOf(g); v.Checked || len(v.Wrong) != 0 {
		t.Fatal("a move should clear Check")
	}
	// Two ticks in one row: put both by hand (the second tick's tap crosses nothing it does not own).
	x, y := b.ends(wrong)
	g.Marks[wrong] = tick
	g.Marks[b.cell(x, el{y.G, (y.I + 1) % b.k})] = tick
	if v = viewOf(g); len(v.Clash) != 2 || v.Status != "A mark breaks the one-each rule." {
		t.Fatalf("clash %v %q", v.Clash, v.Status)
	}
	clear(g.Marks)
	// A cross between two items ticked with the same third (review AK, L6).
	ex, ez, ey := el{0, 0}, el{1, 1}, el{2, 2}
	g.Marks[b.cell(ex, ez)], g.Marks[b.cell(ez, ey)], g.Marks[b.cell(ex, ey)] = tick, tick, cross
	if v = viewOf(g); !slices.Equal(v.Clash, []int{b.cell(ex, ey)}) || v.Status != "A mark breaks the one-each rule." {
		t.Fatalf("a cross between two ticked items: clash %v %q", v.Clash, v.Status)
	}
	clear(g.Marks)
	// A sentence made false: the first "is" or "is not" sentence gets the other mark.
	for ci, c := range b.clues {
		if c.Kind == kIs || c.Kind == kNot {
			m := cross
			if c.Kind == kNot {
				m = tick
			}
			g.Marks[b.cell(c.It[0], c.It[1])] = m
			if v = viewOf(g); !slices.Contains(v.Broken, ci) {
				t.Fatalf("sentence %d should be broken: %v", ci, v.Broken)
			}
			return
		}
	}
	t.Log("no is or is-not sentence in this puzzle")
}

// TestGenerate proves both solvers over 200 puzzles per level: the plain search finds exactly one answer, the
// grading solver finds it with the level's tier and not with the tier below, every sentence is true and of the
// level's patterns, and a call stays under 2 s: its wall time, or where a busy machine stretches that, the CPU time
// of its thread. TRIES_MEASURE=1 logs the times, tries and sentences.
func TestGenerate(t *testing.T) {
	for _, level := range levels {
		t.Run(level, func(t *testing.T) {
			want := numsquare.Levels[level]
			var times, cpus []time.Duration
			var tries, clues []int
			for s, p := range puzzles(t, level) {
				b := p.b
				if n := b.count(3); n != 1 {
					t.Fatalf("seed %d: %d answers", s+1, n)
				}
				sol, _, tier, ok := solve(b, want)
				if !ok || tier != want || !slices.Equal(sol, b.answer()) {
					t.Fatalf("seed %d: tier %d ok %v", s+1, tier, ok)
				}
				if want > 1 {
					if _, _, _, ok := solve(b, want-1); ok {
						t.Fatalf("seed %d: the tier below solves it", s+1)
					}
				}
				if len(b.clues) > maxClues[level] {
					t.Fatalf("seed %d: %d sentences", s+1, len(b.clues))
				}
				who := whoOf(b.has)
				for _, c := range b.clues {
					if !b.valid(c) || !slices.Contains(kindsAt[level], c.Kind) || !b.holds(c, b.has, who) {
						t.Fatalf("seed %d: sentence %+v", s+1, c)
					}
				}
				if p.took > 2*time.Second && (p.cpu < 0 || p.cpu > 2*time.Second) {
					t.Errorf("seed %d took %v (CPU time of its thread %v)", s+1, p.took, p.cpu)
				}
				times, tries, clues = append(times, p.took), append(tries, p.tries), append(clues, len(b.clues))
				cpus = append(cpus, p.cpu)
			}
			slices.Sort(times)
			slices.Sort(cpus)
			slices.Sort(tries)
			slices.Sort(clues)
			if os.Getenv("TRIES_MEASURE") == "1" {
				t.Logf("%s: time median %v, 90%% %v, max %v (CPU time of the thread: max %v); "+
					"tries median %d, max %d; sentences %d to %d, median %d",
					level, times[seeds/2], times[seeds*9/10], times[seeds-1], cpus[seeds-1], tries[seeds/2], tries[seeds-1],
					clues[0], clues[seeds-1], clues[seeds/2])
			}
		})
	}
}

// TestEverySentenceNeeded: over 200 puzzles per level, taking away any one sentence gives more than one answer
// or needs a harder step; the log says how often each.
func TestEverySentenceNeeded(t *testing.T) {
	for _, level := range levels {
		t.Run(level, func(t *testing.T) {
			want := numsquare.Levels[level]
			more, harder := 0, 0
			for s, p := range puzzles(t, level) {
				all := p.b.clues
				for i := range all {
					b := *p.b
					b.clues = slices.Delete(slices.Clone(all), i, i+1)
					switch {
					case b.count(2) > 1:
						more++
					case func() bool { _, _, _, ok := solve(&b, want); return !ok }():
						harder++
					default:
						t.Fatalf("seed %d: sentence %d is not needed", s+1, i+1)
					}
				}
			}
			t.Logf("%s: without one sentence, %d times more than one answer, %d times a harder step", level, more, harder)
		})
	}
}

// TestSentenceCountsFit: the cap on sentences (what fits beside the grid) and maxAdd never bite: no thinned puzzle
// has more sentences than its level's cap, and gen1 always gets to one answer within maxAdd sentences.
func TestSentenceCountsFit(t *testing.T) {
	for _, level := range levels {
		over := 0
		for s := range 100 {
			rnd := kit.Rand(uint64(s+1), 5)
			b := gen1(rnd, level)
			if b == nil {
				t.Fatalf("%s seed %d: gen1 gave up (maxAdd bit)", level, s+1)
			}
			if len(b.clues) > maxAdd {
				t.Fatalf("%s seed %d: %d sentences added", level, s+1, len(b.clues))
			}
			if thin(b, rnd, numsquare.Levels[level]) && len(b.clues) > maxClues[level] {
				over++
			}
		}
		t.Logf("%s: %d of 100 thinned puzzles over the cap of %d", level, over, maxClues[level])
		if over > 0 {
			t.Errorf("%s: the cap bites %d times in 100", level, over)
		}
	}
}

// TestGiveUp: when maxTries bites, New says so and the page shows the error; today's puzzle goes on from the
// same stream, so it still comes, the same on every tablet.
func TestGiveUp(t *testing.T) {
	defer func(m int) { maxTries = m }(maxTries)
	maxTries = 1
	failed := false
	for s := uint64(1); s < 200 && !failed; s++ {
		_, err := newGame(json.RawMessage(`{"level":"hard"}`), kit.Rand(s, 1))
		if err != nil {
			if err.Error() != "could not make a puzzle, try again" {
				t.Fatalf("the error says %q", err)
			}
			failed = true
		}
	}
	if !failed {
		t.Fatal("one try never failed at Strong")
	}
	maxTries = 400
	defer func(f func() time.Time) { numsquare.Now = f }(numsquare.Now)
	numsquare.Now = func() time.Time { return time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC) }
	a, err := newGame(json.RawMessage(`{"level":"hard","today":true}`), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	b, err := newGame(json.RawMessage(`{"level":"hard","today":true}`), kit.Rand(9, 9))
	if err != nil {
		t.Fatal(err)
	}
	sa, _ := a.Save()
	sb, _ := b.Save()
	if string(sa) != string(sb) || a.(*state).Day != "2026-12-11" {
		t.Fatal("today's puzzle differs between two tablets")
	}
}

// TestBounds: the undo list keeps the last MaxUndo moves; the counters stop at MaxCount and the save still loads.
func TestBounds(t *testing.T) {
	g := mk(t, "easy", 6)
	c := slices.Index(g.sol, cross)
	for k := 0; k < numsquare.MaxUndo+10; k++ {
		markAct(t, g, c, int8(1-k%2)) // cross, clear, cross, ...
	}
	if len(g.Undo) != numsquare.MaxUndo {
		t.Fatalf("%d undo steps", len(g.Undo))
	}
	g.Hints, g.Mistakes = numsquare.MaxCount, numsquare.MaxCount
	act(t, g, `{"hint":true}`)
	if g.Hints != numsquare.MaxCount {
		t.Fatal("hints passed the bound")
	}
	data, _ := g.Save()
	if _, err := load(data); err != nil {
		t.Fatal(err)
	}
}

// TestSaveLoads: a game in play saves and loads to the same view.
func TestSaveLoads(t *testing.T) {
	for _, level := range levels {
		g := mk(t, level, 7)
		markAct(t, g, slices.Index(g.sol, tick), tick)
		act(t, g, `{"use":0}`)
		data, _ := g.Save()
		h, err := load(data)
		if err != nil {
			t.Fatal(level, err)
		}
		a, _ := json.Marshal(g.View())
		b, _ := json.Marshal(h.View())
		if string(a) != string(b) {
			t.Fatalf("%s: the loaded view differs", level)
		}
	}
}
