package maze

import "math/rand/v2"

// The sides of a cell, as bits of its open mask: north, east, south, west.
const (
	north = 1
	east  = 2
	south = 4
	west  = 8
)

// size: the columns and rows of a maze of each level, upright (fewer columns than rows). On its side the page
// shows the same maze turned a quarter, so it is wider than high there.
type size struct{ W, H int }

var sizes = map[string]size{
	"easy":   {8, 10},
	"medium": {14, 18},
	"hard":   {20, 27},
}

// newest: in a hundred picks of the generator, how many grow the maze from the cell added last. From the last
// cell the passages run long before they branch, so the dead ends are long; from a cell picked at random they
// branch often, so the dead ends are short.
var newest = map[string]int{"easy": 0, "medium": 90, "hard": 95}

// loops: how many walls the generator takes away after the tree is grown (one per this many cells), on Strong
// only. Each opens a second way round. minLoop: a wall goes only between cells at least this many steps apart,
// so each loop is long enough to be a choice and not a hole in a wall.
const (
	loopCells = 80
	minLoop   = 12
)

// Maze is one maze: W columns, H rows; cell i is column i%W, row i/W. Open holds the open sides of each cell.
type Maze struct {
	W, H  int
	Open  []uint8
	Start int // top left
	Goal  int // the cell on the bottom row farthest from the start
}

// next: the cell beside i on side d (north, east, south or west) and whether it is inside the maze.
func (m *Maze) next(i int, d uint8) (int, bool) {
	return beside(m.W, m.H, i, d)
}

func beside(w, h, i int, d uint8) (int, bool) {
	c, r := i%w, i/w
	switch d {
	case north:
		return i - w, r > 0
	case east:
		return i + 1, c < w-1
	case south:
		return i + w, r < h-1
	}
	return i - 1, c > 0
}

func opposite(d uint8) uint8 {
	switch d {
	case north:
		return south
	case east:
		return west
	case south:
		return north
	}
	return east
}

var sides = [4]uint8{north, east, south, west}

// side: the side of i that j lies on, or 0 when j is not a side neighbour of i.
func (m *Maze) side(i, j int) uint8 {
	if i < 0 || j < 0 || i >= m.W*m.H || j >= m.W*m.H {
		return 0
	}
	for _, d := range sides {
		if k, ok := m.next(i, d); ok && k == j {
			return d
		}
	}
	return 0
}

// passes: j is a side neighbour of i and no wall stands between them.
func (m *Maze) passes(i, j int) bool {
	d := m.side(i, j)
	return d != 0 && m.Open[i]&d != 0
}

// Generate makes the maze of a level from rnd. The same source gives the same maze: the generator reads only
// rnd and the size, uses no map order and no floating point.
func Generate(rnd *rand.Rand, level string) *Maze {
	sz := sizes[level]
	m := &Maze{W: sz.W, H: sz.H}
	m.Open = grow(rnd, sz.W, sz.H, newest[level])
	if level == "hard" {
		m.addLoops(rnd, sz.W*sz.H/loopCells)
	}
	m.Goal = m.farGoal()
	return m
}

// grow carves a tree through every cell: it keeps a list of cells that may still grow, picks one (the newest,
// or one at random), opens the wall to an unvisited neighbour picked at random and adds that neighbour to the
// list; a cell with no unvisited neighbour leaves the list. Every cell is visited once, so every cell is
// reachable and there is exactly one way between any two cells. The loop ends: each turn either visits a new
// cell (w*h times at most) or takes a cell off the list (w*h times at most).
func grow(rnd *rand.Rand, w, h, newestPct int) []uint8 {
	n := w * h
	open := make([]uint8, n)
	seen := make([]bool, n)
	first := rnd.IntN(n)
	seen[first] = true
	live := []int{first}
	for len(live) > 0 {
		k := len(live) - 1
		if rnd.IntN(100) >= newestPct {
			k = rnd.IntN(len(live))
		}
		i := live[k]
		var cand [4]uint8
		c := 0
		for _, d := range sides {
			if j, ok := beside(w, h, i, d); ok && !seen[j] {
				cand[c] = d
				c++
			}
		}
		if c == 0 {
			live = append(live[:k], live[k+1:]...)
			continue
		}
		d := cand[rnd.IntN(c)]
		j, _ := beside(w, h, i, d)
		open[i] |= d
		open[j] |= opposite(d)
		seen[j] = true
		live = append(live, j)
	}
	return open
}

// addLoops takes away up to k walls, each between two cells at least minLoop steps apart. It tries the inner
// walls in an order drawn from rnd, each once.
func (m *Maze) addLoops(rnd *rand.Rand, k int) {
	type wall struct {
		i int
		d uint8
	}
	var walls []wall
	for i := range m.Open {
		for _, d := range []uint8{east, south} {
			if _, ok := m.next(i, d); ok && m.Open[i]&d == 0 {
				walls = append(walls, wall{i, d})
			}
		}
	}
	for x := len(walls) - 1; x > 0; x-- {
		y := rnd.IntN(x + 1)
		walls[x], walls[y] = walls[y], walls[x]
	}
	for _, wl := range walls {
		if k == 0 {
			return
		}
		j, _ := m.next(wl.i, wl.d)
		if m.distances(wl.i)[j] < minLoop {
			continue
		}
		m.Open[wl.i] |= wl.d
		m.Open[j] |= opposite(wl.d)
		k--
	}
}

// distances: the fewest steps from cell from to every cell (-1 where no way leads).
func (m *Maze) distances(from int) []int {
	return m.distancesAvoiding(from, nil)
}

// distancesAvoiding: as distances, but no way passes a cell marked in avoid (from itself may be marked).
func (m *Maze) distancesAvoiding(from int, avoid []bool) []int {
	d := make([]int, m.W*m.H)
	for i := range d {
		d[i] = -1
	}
	d[from] = 0
	queue := []int{from}
	for len(queue) > 0 {
		i := queue[0]
		queue = queue[1:]
		for _, s := range sides {
			if m.Open[i]&s == 0 {
				continue
			}
			j, ok := m.next(i, s)
			if !ok || d[j] >= 0 || avoid != nil && avoid[j] {
				continue
			}
			d[j] = d[i] + 1
			queue = append(queue, j)
		}
	}
	return d
}

// farGoal: the cell on the bottom row with the longest shortest way from the start (the first such cell on a
// tie). The bottom right corner is one of them and needs at least w+h-2 steps, so the goal does too.
func (m *Maze) farGoal() int {
	d := m.distances(m.Start)
	best := -1
	for i := range d {
		if i/m.W != m.H-1 {
			continue
		}
		if best < 0 || d[i] > d[best] {
			best = i
		}
	}
	return best
}

// deadEnds: the length of each dead end, in steps: from a cell with one opening (not the start, not the goal)
// back to the nearest cell of a shortest way from the start to the goal. That is how far a wrong turn leads
// before it ends.
func (m *Maze) deadEnds() []int {
	ds, dg := m.distances(m.Start), m.distances(m.Goal)
	far := ds[m.Goal]
	d := make([]int, len(m.Open))
	var queue []int
	for i := range d {
		d[i] = -1
		if ds[i]+dg[i] == far {
			d[i] = 0
			queue = append(queue, i)
		}
	}
	for len(queue) > 0 {
		i := queue[0]
		queue = queue[1:]
		for _, s := range sides {
			if j, ok := m.next(i, s); ok && m.Open[i]&s != 0 && d[j] < 0 {
				d[j] = d[i] + 1
				queue = append(queue, j)
			}
		}
	}
	var out []int
	for i, o := range m.Open {
		if ones(o) == 1 && i != m.Start && i != m.Goal {
			out = append(out, d[i])
		}
	}
	return out
}

func ones(o uint8) int {
	n := 0
	for ; o != 0; o &= o - 1 {
		n++
	}
	return n
}
