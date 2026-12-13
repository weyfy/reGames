package maze

import (
	"slices"
	"testing"
	"time"
)

var allLevels = []string{"easy", "medium", "hard"}

// seedsPerLevel: the mazes each generator test makes of each level.
const seedsPerLevel = 500

func mazeOf(level string, seed uint64) *Maze { return mazeFor(seed, level) }

// edges: the open passages of a maze, each once.
func edges(m *Maze) int {
	n := 0
	for i, o := range m.Open {
		for _, d := range []uint8{east, south} {
			if o&d != 0 {
				if _, ok := m.next(i, d); !ok {
					return -1 // a passage out of the maze
				}
				n++
			}
		}
	}
	return n
}

// Every cell is reachable; the walls agree from both sides; no passage leads out of the maze. Gentle and Fair
// are trees (cells - 1 passages and all reachable: exactly one way between any two cells); Strong has loops.
func TestMazeShape(t *testing.T) {
	for _, lv := range allLevels {
		sz := sizes[lv]
		n := sz.W * sz.H
		for s := uint64(0); s < seedsPerLevel; s++ {
			m := mazeOf(lv, s)
			if m.W != sz.W || m.H != sz.H || len(m.Open) != n {
				t.Fatalf("%s %d: size %dx%d", lv, s, m.W, m.H)
			}
			for i, o := range m.Open {
				for _, d := range sides {
					j, ok := m.next(i, d)
					if o&d != 0 && (!ok || m.Open[j]&opposite(d) == 0) {
						t.Fatalf("%s %d: cell %d side %d open on one side only or out of the maze", lv, s, i, d)
					}
				}
			}
			for i, x := range m.distances(m.Start) {
				if x < 0 {
					t.Fatalf("%s %d: cell %d can not be reached", lv, s, i)
				}
			}
			e := edges(m)
			if lv == "hard" {
				if loops := e - (n - 1); loops < 1 || loops > n/loopCells {
					t.Fatalf("%s %d: %d loops", lv, s, loops)
				}
			} else if e != n-1 {
				t.Fatalf("%s %d: %d passages for %d cells: not one way between two cells", lv, s, e, n)
			}
		}
	}
}

// The same seed gives the same maze, a different seed (almost always) another.
func TestSameSeedSameMaze(t *testing.T) {
	for _, lv := range allLevels {
		same := 0
		for s := uint64(0); s < seedsPerLevel; s++ {
			a, b := mazeOf(lv, s), mazeOf(lv, s)
			if !slices.Equal(a.Open, b.Open) || a.Goal != b.Goal {
				t.Fatalf("%s %d: two mazes from one seed", lv, s)
			}
			if slices.Equal(a.Open, mazeOf(lv, s+1000).Open) {
				same++
			}
		}
		if same > 0 {
			t.Fatalf("%s: %d seeds gave the maze of another seed", lv, same)
		}
	}
}

// wayBound: the fewest steps from the start to the goal on each level; farGoal keeps it (see there).
func wayBound(level string) int { return sizes[level].W + sizes[level].H - 2 }

// The goal is far: the shortest way from the start is at least as long as the bound of the level. The goal lies
// on the bottom row. Measured over the seeds: the shortest, the mean, the longest.
func TestGoalIsFar(t *testing.T) {
	for _, lv := range allLevels {
		lo, hi, sum := 1<<30, 0, 0
		for s := uint64(0); s < seedsPerLevel; s++ {
			m := mazeOf(lv, s)
			if m.Goal/m.W != m.H-1 {
				t.Fatalf("%s %d: the goal %d is not on the bottom row", lv, s, m.Goal)
			}
			d := m.distances(m.Start)[m.Goal]
			if d < wayBound(lv) {
				t.Fatalf("%s %d: the way to the goal is %d steps, under %d", lv, s, d, wayBound(lv))
			}
			lo, hi, sum = min(lo, d), max(hi, d), sum+d
		}
		t.Logf("%s %dx%d: shortest way %d to %d steps, mean %d (bound %d)", lv, sizes[lv].W, sizes[lv].H, lo, hi,
			sum/seedsPerLevel, wayBound(lv))
	}
}

// deadEndStats: over the seeds, the mean dead end (in tenths of a step), the longest, and the share (in
// percent) of dead ends of six steps or more.
func deadEndStats(lv string) (mean10, longest, long4 int) {
	total, count, long := 0, 0, 0
	for s := uint64(0); s < seedsPerLevel; s++ {
		for _, n := range mazeOf(lv, s).deadEnds() {
			total += n
			count++
			longest = max(longest, n)
			if n >= 6 {
				long++
			}
		}
	}
	return total * 10 / count, longest, long * 100 / count
}

// The dead ends: short on Gentle, longer on Fair. The bounds are the measured values with room (500 mazes:
// Gentle 4.4 steps on the mean, 32% six or more; Fair 14.1, 64%; Strong 20.5, 74%).
func TestDeadEnds(t *testing.T) {
	type bound struct{ meanLo, meanHi, long4Lo, long4Hi int }
	bounds := map[string]bound{"easy": {30, 60, 15, 45}, "medium": {100, 180, 50, 80}, "hard": {150, 260, 60, 88}}
	got := map[string]int{}
	for _, lv := range allLevels {
		mean10, longest, long4 := deadEndStats(lv)
		got[lv] = mean10
		t.Logf("%s: dead ends %d.%d steps on the mean, longest %d, %d%% six steps or more", lv, mean10/10, mean10%10, longest, long4)
		b := bounds[lv]
		if mean10 < b.meanLo || mean10 > b.meanHi || long4 < b.long4Lo || long4 > b.long4Hi {
			t.Errorf("%s: mean %d tenths, %d%% long: outside %v", lv, mean10, long4, b)
		}
	}
	if got["easy"] >= got["medium"] {
		t.Errorf("the dead ends of Gentle (%d) are not shorter than Fair's (%d)", got["easy"], got["medium"])
	}
}

// TestGeneratorTime: a guard against a generator that hangs, no more: a maze of each level in 5 s at most. Alone on
// this machine the slowest took 0.9 ms (2026-12-12); a wall clock says little on a busy machine, so the bound is wide.
func TestGeneratorTime(t *testing.T) {
	for _, lv := range allLevels {
		worst := time.Duration(0)
		start := time.Now()
		for s := uint64(0); s < 50; s++ {
			t0 := time.Now()
			mazeOf(lv, s)
			worst = max(worst, time.Since(t0))
		}
		t.Logf("%s: %v per maze on the mean, %v the slowest", lv, time.Since(start)/50, worst)
		if worst > 5*time.Second {
			t.Errorf("%s: a maze took %v", lv, worst)
		}
	}
}

// Every ring of Strong is long: with any one open side closed, its two cells are either cut off from each other
// (no ring went through it) or at least minLoop steps apart. So no wall taken away opens a short cut round a
// corner, and each maze has rings.
func TestLoopsAreLong(t *testing.T) {
	short := 1 << 30
	for s := uint64(0); s < 60; s++ {
		m := mazeOf("hard", s)
		rings := 0
		for i := range m.Open {
			for _, d := range []uint8{east, south} {
				j, ok := m.next(i, d)
				if !ok || m.Open[i]&d == 0 {
					continue
				}
				m.Open[i] &^= d
				m.Open[j] &^= opposite(d)
				far := m.distances(i)[j]
				m.Open[i] |= d
				m.Open[j] |= opposite(d)
				if far < 0 {
					continue
				}
				rings++
				short = min(short, far)
				if far < minLoop {
					t.Fatalf("seed %d: cells %d and %d are %d steps apart without the side between them", s, i, j, far)
				}
			}
		}
		if rings == 0 {
			t.Fatalf("seed %d: no ring", s)
		}
	}
	t.Logf("the shortest ring over 60 mazes: %d cells", short+1)
}
