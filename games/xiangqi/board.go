package xiangqi

// The rules of the board: 9 files by 10 ranks of points, numbered row by row from the top (Black's back rank,
// row 0) to the bottom (Red's back rank, row 9): point = row*9 + file. Red sits below the river (rows 5 to 9) and
// moves first.

const (
	files   = 9
	ranks   = 10
	nPoints = files * ranks
)

// Sides: 1 Red (below, first), 2 Black (above).
const (
	red   int8 = 1
	black int8 = 2
)

// Kinds of piece. On the board a red piece is its kind, a black piece its kind + 8; 0 is an empty point.
const (
	general  int8 = 1
	advisor  int8 = 2
	elephant int8 = 3
	horse    int8 = 4
	chariot  int8 = 5
	cannon   int8 = 6
	soldier  int8 = 7
)

func sideOf(c int8) int8 {
	switch {
	case c == 0:
		return 0
	case c < 8:
		return red
	}
	return black
}

func kindOf(c int8) int8 { return c & 7 }

func pieceOf(side, kind int8) int8 {
	if side == black {
		return kind + 8
	}
	return kind
}

// The start, row 0 (Black) to row 9 (Red): G general, A advisor, E elephant, H horse, R chariot, C cannon,
// S soldier; upper case Red, lower case Black.
var startRows = []string{
	"rheagaehr",
	".........",
	".c.....c.",
	"s.s.s.s.s",
	".........",
	".........",
	"S.S.S.S.S",
	".C.....C.",
	".........",
	"RHEAGAEHR",
}

var letters = map[byte]int8{'g': general, 'a': advisor, 'e': elephant, 'h': horse, 'r': chariot, 'c': cannon, 's': soldier}

type mv struct{ f, t int8 }

var noMove = mv{-1, -1}

type pos struct {
	b    [nPoints]int8
	turn int8
	gen  [3]int8 // where each side's general stands
	hash uint64  // the position with the side to move, for repeats
}

// ---- tables, built once ----

type step struct{ via, to int8 } // a move that is blocked when `via` holds a piece

var (
	rays     [nPoints][4][]int8 // the four straight lines from a point: up, down, left, right
	horseTo  [nPoints][]step    // a horse's moves: via is the point next to it on the first step
	horseAt  [nPoints][]step    // where a horse stands that reaches this point (to), and its blocking point (via)
	eleTo    [3][nPoints][]step // an elephant's moves on its own half: via is the eye between
	advTo    [3][nPoints][]int8
	genTo    [3][nPoints][]int8
	solTo    [3][nPoints][]int8
	solAt    [3][nPoints][]int8 // where a soldier of that side stands that reaches this point
	palace   [3][nPoints]bool
	ownHalf  [3][nPoints]bool
	zobrist  [nPoints][16]uint64
	zobBlack uint64
)

func at(x, y int) int8 {
	if x < 0 || x >= files || y < 0 || y >= ranks {
		return -1
	}
	return int8(y*files + x)
}

func xy(q int8) (int, int) { return int(q) % files, int(q) / files }

func init() {
	var dx = [4]int{0, 0, -1, 1}
	var dy = [4]int{-1, 1, 0, 0}
	seed := uint64(0x9e3779b97f4a7c15)
	next := func() uint64 { // splitmix64: a fixed own sequence, the same on every run
		seed += 0x9e3779b97f4a7c15
		z := seed
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		return z ^ (z >> 31)
	}
	for q := 0; q < nPoints; q++ {
		for c := 0; c < 16; c++ {
			zobrist[q][c] = next()
		}
	}
	zobBlack = next()
	for q := int8(0); q < nPoints; q++ {
		x, y := xy(q)
		palace[red][q] = x >= 3 && x <= 5 && y >= 7
		palace[black][q] = x >= 3 && x <= 5 && y <= 2
		ownHalf[red][q] = y >= 5
		ownHalf[black][q] = y <= 4
	}
	for q := int8(0); q < nPoints; q++ {
		x, y := xy(q)
		for d := 0; d < 4; d++ {
			for k := 1; ; k++ {
				t := at(x+k*dx[d], y+k*dy[d])
				if t < 0 {
					break
				}
				rays[q][d] = append(rays[q][d], t)
			}
		}
		// The horse: one step straight, then one slanted step outwards.
		for _, h := range [][4]int{{0, -1, -1, -2}, {0, -1, 1, -2}, {0, 1, -1, 2}, {0, 1, 1, 2}, {-1, 0, -2, -1}, {-1, 0, -2, 1}, {1, 0, 2, -1}, {1, 0, 2, 1}} {
			via, to := at(x+h[0], y+h[1]), at(x+h[2], y+h[3])
			if via >= 0 && to >= 0 {
				horseTo[q] = append(horseTo[q], step{via, to})
				horseAt[to] = append(horseAt[to], step{via, q})
			}
		}
		for _, s := range []int8{red, black} {
			fwd := -1
			if s == black {
				fwd = 1
			}
			for _, e := range [][2]int{{-2, -2}, {2, -2}, {-2, 2}, {2, 2}} {
				to := at(x+e[0], y+e[1])
				if to >= 0 && ownHalf[s][q] && ownHalf[s][to] {
					eleTo[s][q] = append(eleTo[s][q], step{at(x+e[0]/2, y+e[1]/2), to})
				}
			}
			for _, a := range [][2]int{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
				if to := at(x+a[0], y+a[1]); to >= 0 && palace[s][q] && palace[s][to] {
					advTo[s][q] = append(advTo[s][q], to)
				}
			}
			for d := 0; d < 4; d++ {
				if to := at(x+dx[d], y+dy[d]); to >= 0 && palace[s][q] && palace[s][to] {
					genTo[s][q] = append(genTo[s][q], to)
				}
			}
			if to := at(x, y+fwd); to >= 0 {
				solTo[s][q] = append(solTo[s][q], to)
			}
			if !ownHalf[s][q] {
				for _, sx := range []int{-1, 1} {
					if to := at(x+sx, y); to >= 0 {
						solTo[s][q] = append(solTo[s][q], to)
					}
				}
			}
			for _, to := range solTo[s][q] {
				solAt[s][to] = append(solAt[s][to], q)
			}
		}
	}
}

func newPos() pos {
	var p pos
	for y, row := range startRows {
		for x := 0; x < files; x++ {
			ch := row[x]
			if ch == '.' {
				continue
			}
			k := letters[ch|0x20]
			s := black
			if ch < 'a' {
				s = red
			}
			p.b[y*files+x] = pieceOf(s, k)
		}
	}
	p.turn = red
	p.rehash()
	return p
}

// rehash sets the generals' points and the hash from the board.
func (p *pos) rehash() {
	p.gen = [3]int8{-1, -1, -1}
	p.hash = 0
	for q := 0; q < nPoints; q++ {
		c := p.b[q]
		if c == 0 {
			continue
		}
		p.hash ^= zobrist[q][c]
		if kindOf(c) == general {
			p.gen[sideOf(c)] = int8(q)
		}
	}
	if p.turn == black {
		p.hash ^= zobBlack
	}
}

// attacked: the general of side s stands on q; is it in check (or facing the other general on an open file)?
func (p *pos) attacked(q int8, s int8) bool {
	o := 3 - s
	oc, oh, oca, og := pieceOf(o, chariot), pieceOf(o, horse), pieceOf(o, cannon), pieceOf(o, general)
	for d := 0; d < 4; d++ {
		screen := false
		for _, t := range rays[q][d] {
			c := p.b[t]
			if c == 0 {
				continue
			}
			if !screen {
				if c == oc || (c == og && d < 2) {
					return true
				}
				screen = true
				continue
			}
			if c == oca {
				return true
			}
			break
		}
	}
	for _, h := range horseAt[q] {
		if p.b[h.to] == oh && p.b[h.via] == 0 {
			return true
		}
	}
	os := pieceOf(o, soldier)
	for _, t := range solAt[o][q] {
		if p.b[t] == os {
			return true
		}
	}
	return false
}

// inCheck: the side to move is in check.
func (p *pos) inCheck() bool { return p.gen[p.turn] >= 0 && p.attacked(p.gen[p.turn], p.turn) }

// pseudo lists the moves of the side to move by the pieces' own rules, without the check rule. caps: captures only.
func (p *pos) pseudo(out []mv, caps bool) []mv {
	s := p.turn
	add := func(f, t int8) {
		c := p.b[t]
		if c != 0 && sideOf(c) == s {
			return
		}
		if caps && c == 0 {
			return
		}
		out = append(out, mv{f, t})
	}
	for f := int8(0); f < nPoints; f++ {
		c := p.b[f]
		if c == 0 || sideOf(c) != s {
			continue
		}
		switch kindOf(c) {
		case general:
			for _, t := range genTo[s][f] {
				add(f, t)
			}
		case advisor:
			for _, t := range advTo[s][f] {
				add(f, t)
			}
		case elephant:
			for _, e := range eleTo[s][f] {
				if p.b[e.via] == 0 {
					add(f, e.to)
				}
			}
		case horse:
			for _, h := range horseTo[f] {
				if p.b[h.via] == 0 {
					add(f, h.to)
				}
			}
		case chariot:
			for d := 0; d < 4; d++ {
				for _, t := range rays[f][d] {
					if p.b[t] != 0 {
						add(f, t)
						break
					}
					if !caps {
						out = append(out, mv{f, t})
					}
				}
			}
		case cannon:
			for d := 0; d < 4; d++ {
				screen := false
				for _, t := range rays[f][d] {
					if !screen {
						if p.b[t] != 0 {
							screen = true
						} else if !caps {
							out = append(out, mv{f, t})
						}
						continue
					}
					if p.b[t] != 0 {
						if sideOf(p.b[t]) != s {
							out = append(out, mv{f, t})
						}
						break
					}
				}
			}
		case soldier:
			for _, t := range solTo[s][f] {
				add(f, t)
			}
		}
	}
	return out
}

// do plays a move by the pieces' rules and returns the piece taken (0 for none).
func (p *pos) do(m mv) int8 {
	c, took := p.b[m.f], p.b[m.t]
	if took != 0 {
		p.hash ^= zobrist[m.t][took]
		if kindOf(took) == general {
			p.gen[sideOf(took)] = -1
		}
	}
	p.hash ^= zobrist[m.f][c] ^ zobrist[m.t][c] ^ zobBlack
	p.b[m.f], p.b[m.t] = 0, c
	if kindOf(c) == general {
		p.gen[sideOf(c)] = m.t
	}
	p.turn = 3 - p.turn
	return took
}

// safe: after the move the mover's general is not in check and does not face the other general.
func (p *pos) safe(m mv) bool {
	q := *p
	q.do(m)
	s := p.turn
	return q.gen[s] >= 0 && !q.attacked(q.gen[s], s)
}

// moves lists the legal moves of the side to move.
func (p *pos) moves(out []mv) []mv {
	all := p.pseudo(out[:0], false)
	n := 0
	for _, m := range all {
		if p.safe(m) {
			all[n] = m
			n++
		}
	}
	return all[:n]
}

// captures lists the legal captures of the side to move.
func (p *pos) captures(out []mv) []mv {
	all := p.pseudo(out[:0], true)
	n := 0
	for _, m := range all {
		if p.safe(m) {
			all[n] = m
			n++
		}
	}
	return all[:n]
}

func (p *pos) legal(m mv) bool {
	if m.f < 0 || m.t < 0 || m.f >= nPoints || m.t >= nPoints {
		return false
	}
	if c := p.b[m.f]; c == 0 || sideOf(c) != p.turn {
		return false
	}
	var buf [128]mv
	for _, x := range p.pseudo(buf[:0], false) {
		if x == m {
			return p.safe(m)
		}
	}
	return false
}

func (p *pos) hasMove() bool {
	var buf [128]mv
	for _, m := range p.pseudo(buf[:0], false) {
		if p.safe(m) {
			return true
		}
	}
	return false
}

// count gives the pieces of each kind of a side.
func (p *pos) count(s int8) (n [8]int) {
	for q := 0; q < nPoints; q++ {
		if c := p.b[q]; c != 0 && sideOf(c) == s {
			n[kindOf(c)]++
		}
	}
	return
}
