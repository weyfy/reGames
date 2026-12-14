package starjumps

import "sort"

// Board shapes.
const (
	Star   = "star"
	Square = "square"
)

// board is one board. It never changes after it is made.
//   - Star: 121 holes, a hexagon of 61 with a point of 10 on each of its six sides. Holes sit on a grid of
//     triangles; each hole touches up to six others. Zones 0..5 are the points, clockwise from the bottom: 0 bottom,
//     1 lower left, 2 upper left, 3 top, 4 upper right, 5 lower right. Each point's goal is the point opposite.
//   - Square: 16 by 16 holes; each hole touches up to eight others (across, down and slanting). Zones 0..3 are the
//     corner camps, clockwise from the bottom left: 0 bottom left, 1 top left, 2 top right, 3 bottom right. A camp
//     holds 19 holes (rows of 5, 5, 4, 3, 2) for two sides or 13 (rows of 4, 4, 3, 2) for four.
type board struct {
	shape string
	n     int
	place [][2]int // the drawing place of each hole: column in half steps, row
	dirs  [][2]int // the directions: [column, row] on the board's own grid
	step  [][]int  // step[h][d]: the hole one step from h in direction d, or -1
	near  [][]int  // the holes one step from h
	zone  []int8   // the point or camp of each hole, -1 none
	camps [][]int  // the holes of each zone
	tips  []int    // the hole of each zone farthest from the middle
	dist  [][]int  // dist[z][h]: steps from hole h to zone z's tip (ignoring pegs)
}

// The star's own grid: axial coordinates q (to the right) and r (down); a hole's third coordinate is s = -q-r.
var hexDirs = [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, -1}, {-1, 1}}

var sqDirs = [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, -1}, {1, -1}, {-1, 1}}

// Side counts each board allows, and the zones the sides start in, in the order of play (clockwise).
var starZones = map[int][]int{2: {0, 3}, 3: {0, 2, 4}, 4: {0, 1, 3, 4}, 6: {0, 1, 2, 3, 4, 5}}
var squareZones = map[int][]int{2: {0, 2}, 4: {0, 1, 2, 3}}

var (
	starBoard = newStar()
	sq19      = newSquare(19)
	sq13      = newSquare(13)
)

// boardFor is the board of a shape for n sides, or nil when the shape does not take n sides.
func boardFor(shape string, n int) *board {
	switch {
	case shape == Star && starZones[n] != nil:
		return starBoard
	case shape == Square && n == 2:
		return sq19
	case shape == Square && n == 4:
		return sq13
	}
	return nil
}

// zonesFor lists the start zone of each side.
func zonesFor(shape string, n int) []int {
	if shape == Star {
		return starZones[n]
	}
	return squareZones[n]
}

// goalOf is the goal zone of a side starting in zone z.
func (b *board) goalOf(z int) int {
	if b.shape == Star {
		return (z + 3) % 6
	}
	return (z + 2) % 4
}

func newStar() *board {
	type hole struct{ q, r int }
	var hs []hole
	for r := -8; r <= 8; r++ {
		for q := -8; q <= 8; q++ {
			s := -q - r
			if (q >= -4 && r >= -4 && s >= -4) || (q <= 4 && r <= 4 && s <= 4) {
				hs = append(hs, hole{q, r})
			}
		}
	}
	// Screen order: row by row from the top, left to right in a row.
	sort.SliceStable(hs, func(i, j int) bool {
		if hs[i].r != hs[j].r {
			return hs[i].r < hs[j].r
		}
		return hs[i].q < hs[j].q
	})
	b := &board{shape: Star, n: len(hs), dirs: hexDirs}
	index := map[[2]int]int{}
	for i, h := range hs {
		index[[2]int{h.q, h.r}] = i
		// Column in half steps: x = q + r/2, so 2x = 2q + r; shifted so the leftmost hole is column 0.
		b.place = append(b.place, [2]int{2*h.q + h.r + 12, h.r + 8})
		z := int8(-1)
		s := -h.q - h.r
		switch {
		case h.r >= 5:
			z = 0
		case h.q <= -5:
			z = 1
		case s >= 5:
			z = 2
		case h.r <= -5:
			z = 3
		case h.q >= 5:
			z = 4
		case s <= -5:
			z = 5
		}
		b.zone = append(b.zone, z)
	}
	for _, h := range hs {
		row := make([]int, len(hexDirs))
		for d, dv := range hexDirs {
			j, ok := index[[2]int{h.q + dv[0], h.r + dv[1]}]
			if !ok {
				j = -1
			}
			row[d] = j
		}
		b.step = append(b.step, row)
	}
	b.tips = []int{index[[2]int{-4, 8}], index[[2]int{-8, 4}], index[[2]int{-4, -4}],
		index[[2]int{4, -8}], index[[2]int{8, -4}], index[[2]int{4, 4}]}
	b.finish(6)
	return b
}

// newSquare makes the 16 by 16 board with camps of 19 or 13 holes in its corners.
func newSquare(camp int) *board {
	const w = 16
	b := &board{shape: Square, n: w * w, dirs: sqDirs}
	rows := []int{5, 5, 4, 3, 2}
	if camp == 13 {
		rows = []int{4, 4, 3, 2}
	}
	// inCamp: the hole k rows and m columns in from a corner belongs to its camp.
	inCamp := func(k, m int) bool { return k < len(rows) && m < rows[k] }
	for r := 0; r < w; r++ {
		for c := 0; c < w; c++ {
			b.place = append(b.place, [2]int{2 * c, r})
			z := int8(-1)
			switch {
			case inCamp(w-1-r, c):
				z = 0 // bottom left
			case inCamp(r, c):
				z = 1 // top left
			case inCamp(r, w-1-c):
				z = 2 // top right
			case inCamp(w-1-r, w-1-c):
				z = 3 // bottom right
			}
			b.zone = append(b.zone, z)
		}
	}
	for h := 0; h < b.n; h++ {
		c, r := h%w, h/w
		row := make([]int, len(sqDirs))
		for d, dv := range sqDirs {
			c2, r2 := c+dv[0], r+dv[1]
			row[d] = -1
			if c2 >= 0 && c2 < w && r2 >= 0 && r2 < w {
				row[d] = r2*w + c2
			}
		}
		b.step = append(b.step, row)
	}
	b.tips = []int{(w - 1) * w, 0, w - 1, w*w - 1}
	b.finish(4)
	return b
}

// finish fills the neighbour lists, the camps and the distances to each tip.
func (b *board) finish(zones int) {
	b.near = make([][]int, b.n)
	for h := 0; h < b.n; h++ {
		for _, j := range b.step[h] {
			if j >= 0 {
				b.near[h] = append(b.near[h], j)
			}
		}
	}
	b.camps = make([][]int, zones)
	for h, z := range b.zone {
		if z >= 0 {
			b.camps[z] = append(b.camps[z], h)
		}
	}
	b.dist = make([][]int, zones)
	for z := 0; z < zones; z++ {
		d := make([]int, b.n)
		for i := range d {
			d[i] = -1
		}
		if b.shape == Square {
			// On the square a slanting step counts as one, but a peg's way to a camp is better read in rows and
			// columns: the 19 and 13 camps are exactly the holes nearest the tip that way (the two far corners of
			// the camp's last row aside).
			tc, tr := b.tips[z]%16, b.tips[z]/16
			for h := 0; h < b.n; h++ {
				d[h] = abs(h%16-tc) + abs(h/16-tr)
			}
		} else {
			d[b.tips[z]] = 0
			queue := []int{b.tips[z]}
			for k := 0; k < len(queue); k++ {
				for _, j := range b.near[queue[k]] {
					if d[j] < 0 {
						d[j] = d[queue[k]] + 1
						queue = append(queue, j)
					}
				}
			}
		}
		b.dist[z] = d
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
