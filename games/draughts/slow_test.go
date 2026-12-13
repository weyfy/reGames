package draughts

// A second move generator for the large board and Turkish draughts, written straight from the rules in rules.md
// and sharing no code with the engine: its own board of letters, its own directions, copies instead of undo. It is
// slow on purpose. The perft test and the tablet's legality test compare the engine with it.

import (
	"fmt"
	"slices"
	"strings"
)

// sBoard: 'w' and 'b' men, 'W' and 'B' kings, '.' empty, ' ' a square that is never used. White starts at the
// bottom (the last row) and moves first.
type sBoard struct {
	turkish bool
	n       int
	g       [10][10]byte
	white   bool
}

type sMove struct {
	fr, fc, tr, tc int
	caps           [][2]int
}

func (m sMove) key(n int) string {
	var cs []int
	for _, c := range m.caps {
		cs = append(cs, c[0]*n+c[1])
	}
	slices.Sort(cs)
	return fmt.Sprint(m.fr*n+m.fc, "-", m.tr*n+m.tc, "x", cs)
}

func sStart(turkish bool) *sBoard {
	b := &sBoard{turkish: turkish, n: 10, white: true}
	if turkish {
		b.n = 8
	}
	for r := 0; r < b.n; r++ {
		for c := 0; c < b.n; c++ {
			b.g[r][c] = ' '
			if !b.on(r, c) {
				continue
			}
			b.g[r][c] = '.'
			switch {
			case turkish && (r == 1 || r == 2), !turkish && r <= 3:
				b.g[r][c] = 'b'
			case turkish && (r == 5 || r == 6), !turkish && r >= 6:
				b.g[r][c] = 'w'
			}
		}
	}
	return b
}

// on: the square is inside the board and used: every square in Turkish draughts, the dark ones on the large board
// (the corner square at the bottom left is dark).
func (b *sBoard) on(r, c int) bool {
	if r < 0 || c < 0 || r >= b.n || c >= b.n {
		return false
	}
	return b.turkish || (r+c)%2 == 1
}

func (b *sBoard) mine(x byte) bool {
	if b.white {
		return x == 'w' || x == 'W'
	}
	return x == 'b' || x == 'B'
}

func (b *sBoard) theirs(x byte) bool {
	if b.white {
		return x == 'b' || x == 'B'
	}
	return x == 'w' || x == 'W'
}

func (b *sBoard) empty(r, c int) bool { return b.on(r, c) && b.g[r][c] == '.' }

// ways: the directions a piece goes. fwd is -1 for white (up), +1 for black.
func (b *sBoard) ways(king, capture bool) [][2]int {
	fwd := 1
	if b.white {
		fwd = -1
	}
	if b.turkish {
		if king {
			return [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
		}
		return [][2]int{{fwd, 0}, {0, 1}, {0, -1}}
	}
	if king || capture {
		return [][2]int{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}}
	}
	return [][2]int{{fwd, 1}, {fwd, -1}}
}

func (b *sBoard) moves() []sMove {
	var all []sMove
	for r := 0; r < b.n; r++ {
		for c := 0; c < b.n; c++ {
			if b.on(r, c) && b.mine(b.g[r][c]) {
				all = append(all, b.takes(r, c)...)
			}
		}
	}
	if len(all) > 0 {
		most := 0
		for _, m := range all {
			most = max(most, len(m.caps))
		}
		seen := map[string]bool{}
		var out []sMove
		for _, m := range all {
			if k := m.key(b.n); len(m.caps) == most && !seen[k] {
				seen[k] = true
				out = append(out, m)
			}
		}
		return out
	}
	for r := 0; r < b.n; r++ {
		for c := 0; c < b.n; c++ {
			x := b.g[r][c]
			if !b.on(r, c) || !b.mine(x) {
				continue
			}
			king := x == 'W' || x == 'B'
			for _, d := range b.ways(king, false) {
				for k := 1; b.empty(r+d[0]*k, c+d[1]*k); k++ {
					all = append(all, sMove{fr: r, fc: c, tr: r + d[0]*k, tc: c + d[1]*k})
					if !king {
						break
					}
				}
			}
		}
	}
	return all
}

// takes: every complete capture line of the piece on r, c.
func (b *sBoard) takes(r, c int) []sMove {
	x := b.g[r][c]
	king := x == 'W' || x == 'B'
	w := *b
	w.g[r][c] = '.'
	var out []sMove
	var walk func(w sBoard, r, c int, from [2]int, caps [][2]int)
	walk = func(w sBoard, r, c int, from [2]int, caps [][2]int) {
		more := false
		for _, d := range w.ways(king, true) {
			if w.turkish && d[0] == -from[0] && d[1] == -from[1] && len(caps) > 0 {
				continue // Turkish: no turn back inside one capture
			}
			k := 1
			for king && w.empty(r+d[0]*k, c+d[1]*k) {
				k++
			}
			er, ec := r+d[0]*k, c+d[1]*k
			if !w.on(er, ec) || !w.theirs(w.g[er][ec]) {
				continue // the large board: a taken piece is marked 'x' and counts as neither side
			}
			for j := 1; w.empty(er+d[0]*j, ec+d[1]*j); j++ {
				lr, lc := er+d[0]*j, ec+d[1]*j
				next := w
				if w.turkish {
					next.g[er][ec] = '.' // Turkish: a taken piece leaves at once
				} else {
					next.g[er][ec] = 'x' // the large board: it stays until the turn ends
				}
				more = true
				walk(next, lr, lc, d, append(slices.Clone(caps), [2]int{er, ec}))
				if !king {
					break
				}
			}
		}
		if !more && len(caps) > 0 {
			out = append(out, sMove{fr: -1, tr: r, tc: c, caps: caps})
		}
	}
	walk(w, r, c, [2]int{0, 0}, nil)
	for i := range out {
		out[i].fr, out[i].fc = r, c
	}
	return out
}

// do plays a move; a man that ends on the far row becomes a king.
func (b *sBoard) do(m sMove) *sBoard {
	w := *b
	x := w.g[m.fr][m.fc]
	w.g[m.fr][m.fc] = '.'
	for _, c := range m.caps {
		w.g[c[0]][c[1]] = '.'
	}
	if x == 'w' && m.tr == 0 {
		x = 'W'
	}
	if x == 'b' && m.tr == w.n-1 {
		x = 'B'
	}
	w.g[m.tr][m.tc] = x
	w.white = !w.white
	return &w
}

func (b *sBoard) perft(d int) int {
	if d == 0 {
		return 1
	}
	n := 0
	for _, m := range b.moves() {
		n += b.do(m).perft(d - 1)
	}
	return n
}

// sFrom copies an engine position (large board or Turkish) into the slow board.
func sFrom(p *pos) *sBoard {
	b := sStart(p.v == vTurkish)
	b.white = p.turn == 1
	for r := 0; r < b.n; r++ {
		for c := 0; c < b.n; c++ {
			if b.on(r, c) {
				b.g[r][c] = ".wbWB"[p.b[r*b.n+c]]
			}
		}
	}
	return b
}

// sKeys: the slow generator's moves as sorted keys; eKeys the same for the engine's.
func sKeys(b *sBoard) string {
	var ks []string
	for _, m := range b.moves() {
		ks = append(ks, m.key(b.n))
	}
	slices.Sort(ks)
	return strings.Join(ks, " ")
}

func eKeys(p *pos, ms []move) string {
	n := p.vt().n
	var ks []string
	for _, m := range ms {
		s := sMove{fr: int(m.path[0]) / n, fc: int(m.path[0]) % n, tr: int(m.path[len(m.path)-1]) / n,
			tc: int(m.path[len(m.path)-1]) % n}
		for _, q := range m.caps {
			s.caps = append(s.caps, [2]int{int(q) / n, int(q) % n})
		}
		ks = append(ks, s.key(n))
	}
	slices.Sort(ks)
	return strings.Join(ks, " ")
}

// sWhole: the engine's line m is a whole capture line on the slow board, by the rules alone: each jump takes one
// piece of the other side with only free squares before it (a man: right next to it), lands on a free square
// behind it (a man: right behind), never turns back on Turkish, and at the end the piece can take no more. A
// Turkish piece leaves at once; on the large board it blocks ('x') until the turn ends. It does not ask whether
// the line takes the most.
func sWhole(p *pos, m move) bool {
	b := sFrom(p)
	n := b.n
	at := func(q int8) [2]int { return [2]int{int(q) / n, int(q) % n} }
	if len(m.caps) == 0 || len(m.path) != len(m.caps)+1 {
		return false
	}
	w := *b
	r, c := at(m.path[0])[0], at(m.path[0])[1]
	x := w.g[r][c]
	if !w.mine(x) {
		return false
	}
	king := x == 'W' || x == 'B'
	w.g[r][c] = '.'
	back := [2]int{0, 0}
	// jump: the landing squares of a jump from r, c in direction d, and the piece it takes; ok false if none.
	jump := func(r, c int, d [2]int) (q [2]int, lands [][2]int) {
		k := 1
		for king && w.empty(r+d[0]*k, c+d[1]*k) {
			k++
		}
		q = [2]int{r + d[0]*k, c + d[1]*k}
		if !w.on(q[0], q[1]) || !w.theirs(w.g[q[0]][q[1]]) {
			return q, nil
		}
		for j := 1; w.empty(q[0]+d[0]*j, q[1]+d[1]*j); j++ {
			lands = append(lands, [2]int{q[0] + d[0]*j, q[1] + d[1]*j})
			if !king {
				break
			}
		}
		return q, lands
	}
	for k, cq := range m.caps {
		to, want := at(m.path[k+1]), at(cq)
		var went [2]int
		ok := false
		for _, d := range w.ways(king, true) {
			if w.turkish && k > 0 && d == back {
				continue
			}
			q, lands := jump(r, c, d)
			if q != want {
				continue
			}
			for _, l := range lands {
				if l == to {
					ok, went = true, d
				}
			}
		}
		if !ok {
			return false
		}
		if w.turkish {
			w.g[want[0]][want[1]] = '.'
		} else {
			w.g[want[0]][want[1]] = 'x'
		}
		r, c, back = to[0], to[1], [2]int{-went[0], -went[1]}
	}
	for _, d := range w.ways(king, true) {
		if w.turkish && d == back {
			continue
		}
		if _, lands := jump(r, c, d); len(lands) > 0 {
			return false // the piece could take more: the line is not whole
		}
	}
	return true
}
