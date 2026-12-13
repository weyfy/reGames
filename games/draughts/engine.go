package draughts

// The engine: one move generator for four boards, driven by a rule table (variant). English and German play on
// the dark squares of 8 by 8, the large board on the dark squares of 10 by 10, Turkish on all 64 squares of 8 by
// 8 along rows and columns. Rules and sources: rules.md.

// A variant is the rule table of one board.
type variant struct {
	id        string // the save's "rules"
	n         int    // squares on a side
	all       bool   // every square is used (Turkish); else only the dark ones, (r+c) odd
	rows      int    // rows of men per side
	skip      int    // empty rows between the edge and the men (Turkish: 1)
	orth      bool   // pieces move along rows and columns (Turkish); else along diagonals
	manBack   bool   // a man captures backward too (the large board)
	flying    bool   // a king moves and captures at any distance
	landFar   bool   // a flying king lands on any free square behind the taken piece; else right behind it
	most      bool   // the line that takes the most pieces must be played
	kingFirst bool   // of equal lines, a king's must be played (German)
	atOnce    bool   // a taken piece leaves the board at once, and a line never turns back (Turkish)
	crownStop bool   // a man that reaches the far row in a capture is crowned and its turn ends (English, German)
	lone      bool   // a side with one piece against a king has lost (Turkish)
	quiet     int    // a draw after this many turns in a row without a capture and without a man moving
	capped    bool   // the tablet's search stops at a count of positions (nodes), not at a time
}

const (
	vEnglish = iota
	vGerman
	vLarge
	vTurkish
)

var variants = [...]variant{
	vEnglish: {id: "english", n: 8, rows: 3, crownStop: true, quiet: 80},
	vGerman:  {id: "german", n: 8, rows: 3, flying: true, most: true, kingFirst: true, crownStop: true, quiet: 80},
	vLarge: {id: "international", n: 10, rows: 4, manBack: true, flying: true, landFar: true, most: true, quiet: 50,
		capped: true},
	vTurkish: {id: "turkish", n: 8, all: true, rows: 2, skip: 1, orth: true, flying: true, landFar: true, most: true,
		atOnce: true, lone: true, quiet: 50, capped: true},
}

func variantOf(rules string) (int8, bool) {
	for i := range variants {
		if variants[i].id == rules {
			return int8(i), true
		}
	}
	return 0, false
}

// The four directions of a variant, ordered so that the opposite of direction i is 3-i.
var (
	diagDirs = [4][2]int{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}}
	orthDirs = [4][2]int{{-1, 0}, {0, -1}, {0, 1}, {1, 0}}
)

// nb[v][sq][i]: the square next to sq in direction i, or -1 off the board. Made once.
var nb [len(variants)][100][4]int8

// stepDirs[v][piece] and takeDirs[v][piece]: the directions (bit i for direction i) in which a piece (1 to 4) may
// step or capture. Made once from manMay.
var stepDirs, takeDirs [len(variants)][5]uint8

func init() {
	for vi := range variants {
		vt := &variants[vi]
		if vt.landFar && (!vt.most || vt.kingFirst || vt.crownStop) {
			panic("draughts: farCaptures keeps the longest lines, with no king first and no stop on the far row")
		}
		dirs := vt.dirs()
		for sq := 0; sq < vt.n*vt.n; sq++ {
			r, c := sq/vt.n, sq%vt.n
			for i, d := range dirs {
				rr, cc := r+d[0], c+d[1]
				nb[vi][sq][i] = -1
				if rr >= 0 && rr < vt.n && cc >= 0 && cc < vt.n {
					nb[vi][sq][i] = int8(rr*vt.n + cc)
				}
			}
		}
		for piece := int8(1); piece <= 4; piece++ {
			for i, d := range dirs {
				if isKing(piece) || vt.manMay(piece, d, false) {
					stepDirs[vi][piece] |= 1 << i
				}
				if isKing(piece) || vt.manMay(piece, d, true) {
					takeDirs[vi][piece] |= 1 << i
				}
			}
		}
	}
}

func (vt *variant) dirs() [4][2]int {
	if vt.orth {
		return orthDirs
	}
	return diagDirs
}

// used: a piece may stand on the square.
func (vt *variant) used(sq int) bool {
	return sq >= 0 && sq < vt.n*vt.n && (vt.all || (sq/vt.n+sq%vt.n)%2 == 1)
}

// The board: square r*n+c, row 0 at the top. Player 1 starts at the bottom, moves up and moves first; player 2
// starts at the top. A man is 1 or 2 (its player), a king 3 or 4. An 8 by 8 board uses the first 64 squares.
type pos struct {
	b    [100]int8
	turn int8
	v    int8 // the variant
}

func (p *pos) vt() *variant { return &variants[p.v] }

func side(v int8) int8 {
	if v > 2 {
		return v - 2
	}
	return v
}

func isKing(v int8) bool { return v > 2 }

// dark: a dark square of the 8 by 8 board.
func dark(sq int) bool { return (sq/8+sq%8)%2 == 1 }

func newPos(vi int8) pos {
	p := pos{turn: 1, v: vi}
	vt := p.vt()
	for sq := 0; sq < vt.n*vt.n; sq++ {
		if !vt.used(sq) {
			continue
		}
		switch r := sq / vt.n; {
		case r >= vt.skip && r < vt.skip+vt.rows:
			p.b[sq] = 2
		case r >= vt.n-vt.skip-vt.rows && r < vt.n-vt.skip:
			p.b[sq] = 1
		}
	}
	return p
}

// move is one turn: the squares the piece stands on, from the start to the end, and the pieces it captures.
type move struct {
	path []int8
	caps []int8
}

// manMay: a man of piece v may go in direction d (a step, or a capture). Forward always; sideways where pieces
// move along rows (Turkish); backward only to capture on the large board.
func (vt *variant) manMay(v int8, d [2]int, capture bool) bool {
	if d[0] == 0 {
		return vt.orth
	}
	if (side(v) == 1) == (d[0] < 0) {
		return true
	}
	return capture && vt.manBack
}

// farRow: the square is on the far row of piece v's player.
func (vt *variant) farRow(v int8, sq int) bool {
	if side(v) == 1 {
		return sq < vt.n
	}
	return sq >= vt.n*(vt.n-1)
}

// moves returns the legal turns of the side to move. A capture is compulsory; where the rules say so, only the
// lines that take the most pieces count (German: of those a king's before a man's).
func (p *pos) moves() []move {
	vt := p.vt()
	size := vt.n * vt.n
	if vt.landFar {
		if caps, _ := p.farCaptures(); len(caps) > 0 {
			return caps
		}
	} else {
		var caps []move
		for sq := 0; sq < size; sq++ {
			if v := p.b[sq]; v != 0 && side(v) == p.turn {
				caps = p.captures(sq, caps, nil)
			}
		}
		if len(caps) > 0 {
			if vt.most {
				caps = p.most(caps)
			}
			return caps
		}
	}
	next := &nb[p.v]
	steps := &stepDirs[p.v]
	var out []move
	for sq := 0; sq < size; sq++ {
		v := p.b[sq]
		if v == 0 || side(v) != p.turn {
			continue
		}
		fly := isKing(v) && vt.flying
		for i, mask := 0, steps[v]; i < 4; i++ {
			if mask&(1<<i) == 0 {
				continue
			}
			for q := next[sq][i]; q >= 0 && p.b[q] == 0; q = next[q][i] {
				out = append(out, move{path: []int8{int8(sq), q}})
				if !fly {
					break
				}
			}
		}
	}
	return out
}

// captures adds every complete capture line of the piece on from: the moves under English and German rules. (The
// large and the Turkish board use farCaptures; the tests compare it with this plain way.) Unless the rules take
// them at once, the taken pieces stay on the board until the turn ends: they block the way and cannot be jumped
// twice.
// With work set, each stop of a line spends one; below 0 the search gives up and its lines are not whole.
func (p *pos) captures(from int, out []move, work *int) []move {
	if !p.canTake(from) {
		return out
	}
	vt := p.vt()
	next := &nb[p.v]
	v := p.b[from]
	king := isKing(v)
	fly := king && vt.flying
	mask := takeDirs[p.v][v]
	p.b[from] = 0 // the piece may pass its own start square
	var taken [100]bool
	path := make([]int8, 1, 16)
	path[0] = int8(from)
	caps := make([]int8, 0, 16)
	var rec func(at, last int)
	rec = func(at, last int) {
		if work != nil {
			if *work--; *work < 0 {
				return
			}
		}
		found := false
		for i := 0; i < 4; i++ {
			if mask&(1<<i) == 0 {
				continue
			}
			if vt.atOnce && last >= 0 && i == 3-last {
				continue // no turn of 180 degrees inside one capture
			}
			q := next[at][i]
			if fly {
				for q >= 0 && p.b[q] == 0 {
					q = next[q][i]
				}
			}
			if q < 0 || p.b[q] == 0 || side(p.b[q]) == side(v) || taken[q] {
				continue
			}
			l := next[q][i] // the landing square right behind the taken piece
			if l < 0 || p.b[l] != 0 {
				continue
			}
			found = true
			taken[q] = true
			cv := p.b[q]
			if vt.atOnce {
				p.b[q] = 0
			}
			caps = append(caps, q)
			for ; l >= 0 && p.b[l] == 0; l = next[l][i] {
				path = append(path, l)
				if !king && vt.crownStop && vt.farRow(v, int(l)) {
					// A man on the far row: the turn ends and it is crowned.
					out = append(out, move{append([]int8{}, path...), append([]int8{}, caps...)})
				} else {
					rec(int(l), i)
				}
				path = path[:len(path)-1]
				if !fly || !vt.landFar {
					break
				}
			}
			caps = caps[:len(caps)-1]
			p.b[q] = cv
			taken[q] = false
		}
		if !found && len(caps) > 0 {
			out = append(out, move{append([]int8{}, path...), append([]int8{}, caps...)})
		}
	}
	rec(from, -1)
	p.b[from] = v
	return out
}

// The capture lines of the large and the Turkish board. There the most pieces must be taken, and a flying king
// can reach one end over the same pieces by other stops, which is one move (same1). Built line by line, the
// orders in which a king can take a crowd of pieces run into hundreds of thousands of lines (review Y: 263,711
// on one Turkish board, for 63 moves). So the lines are counted first and built only at the best length, and
// each state of a line is gone through once:
//
//   - A state is where a line stands: its square and the pieces taken so far. What can follow depends on nothing
//     else (the taken pieces are off the board on Turkish, they block it on the large board), except that a
//     Turkish line never jumps back the way it came: so each state keeps its count per direction of the next
//     jump, and a line may go on in every direction but the one back.
//   - longest counts the most pieces a line can still take from a state, each state and direction once. A line
//     that can take every piece still on the board cannot be beaten: there the count stops, and the directions
//     it did not count yet are counted only if build asks for them.
//   - build makes only the lines that take that many. It goes on from a state in each direction once: a second
//     way into the state, going on in the same direction, ends the same ways over the same pieces, and same1
//     would drop those lines after the first way's.
//
// The list is the one the plain way gives (every line, then most, then same1), line by line, stops and order
// included (crowded_test.go). The work is the count of states and directions gone through.
//
// The count has no small bound: to prove that no line takes more, each state must be seen, and the states are
// the sets of pieces a line can take in some order (review Z: 734,135 on one Turkish board). So the count stops
// at lineCap. Then the position is capped, and the list is fallbackLines: lines found by the plain way within a
// small share of stops per piece. What a capped position gives up is named there.

// lineState: where a capture line stands.
type lineState struct {
	taken [2]uint64 // bit q: the piece on q is taken
	at    int8
}

// lineSearch: the capture lines of one piece.
type lineSearch struct {
	p          *pos
	vt         *variant
	v          int8
	fly        bool
	mask       uint8
	taken      [2]uint64
	left       int                   // the pieces of the other side not taken yet
	more       map[lineState][4]int8 // per direction of the next jump: the most a line can still take; -1: not yet
	made       map[lineState]uint8   // bit i: build went on in direction i; bit 4: the line ending here is made
	path, caps []int8
	work       int  // directions counted, directions built and lines made
	budget     int  // the work this piece may still do
	over       bool // the budget is spent: the count and the lines of this search are not to be used
}

// ways: the directions a line at a state may jump in after a jump in direction last (-1 at the start).
func (s *lineSearch) ways(last int) uint8 {
	if s.vt.atOnce && last >= 0 {
		return s.mask &^ (1 << (3 - last)) // Turkish: no turn of 180 degrees inside one capture
	}
	return s.mask
}

// jumps calls f for each jump from at in direction i: q the piece it takes, l a square it may land on, until f
// says stop. While f runs, q is taken (and off the board if the rules take at once).
func (s *lineSearch) jumps(at, i int, f func(q, l int8) (stop bool)) {
	p, next := s.p, &nb[s.p.v]
	q := next[at][i]
	if s.fly {
		for q >= 0 && p.b[q] == 0 {
			q = next[q][i]
		}
	}
	if q < 0 || p.b[q] == 0 || side(p.b[q]) == side(s.v) || s.taken[q>>6]&(1<<(q&63)) != 0 {
		return
	}
	l := next[q][i] // the landing square right behind the taken piece, then any free one beyond
	if l < 0 || p.b[l] != 0 {
		return
	}
	cv := p.b[q]
	s.taken[q>>6] |= 1 << (q & 63)
	s.left--
	if s.vt.atOnce {
		p.b[q] = 0
	}
	for ; l >= 0 && p.b[l] == 0; l = next[l][i] {
		if f(q, l) || !s.fly {
			break
		}
	}
	p.b[q] = cv
	s.left++
	s.taken[q>>6] &^= 1 << (q & 63)
}

// longest: the most pieces a line at at, after a jump in direction last, can still take.
func (s *lineSearch) longest(at, last int) int {
	k := lineState{s.taken, int8(at)}
	best := 0
	for i, ways := 0, s.ways(last); i < 4 && best < s.left && !s.over; i++ {
		if ways&(1<<i) != 0 {
			best = max(best, s.dir(k, at, i))
		}
	}
	return best
}

// dir: the most pieces a line in the state k (at at) can still take with its next jump in direction i.
func (s *lineSearch) dir(k lineState, at, i int) int {
	m, ok := s.more[k]
	if ok && m[i] >= 0 {
		return int(m[i])
	}
	if s.over || s.work >= s.budget {
		s.over = true
		return 0
	}
	s.work++
	n, all := 0, s.left
	s.jumps(at, i, func(_, l int8) bool {
		n = max(n, 1+s.longest(int(l), i))
		return n == all || s.over
	})
	m, ok = s.more[k] // the lines from here only reach states with more pieces taken, never k
	if !ok {
		m = [4]int8{-1, -1, -1, -1}
	}
	m[i] = int8(n)
	s.more[k] = m
	return n
}

// build adds the lines from at (after a jump in direction last) that take want pieces more.
func (s *lineSearch) build(at, last, want int, out []move) []move {
	if s.over || s.work >= s.budget {
		s.over = true
		return out
	}
	k := lineState{s.taken, int8(at)}
	done := s.made[k]
	if want == 0 {
		if done&(1<<4) == 0 {
			s.made[k] = done | 1<<4
			s.work++
			out = append(out, move{append([]int8{}, s.path...), append([]int8{}, s.caps...)})
		}
		return out
	}
	for i, ways := 0, s.ways(last)&^done; i < 4; i++ {
		if ways&(1<<i) == 0 || s.dir(k, at, i) != want {
			continue
		}
		s.made[k] |= 1 << i
		s.work++
		s.jumps(at, i, func(q, l int8) bool {
			if s.longest(int(l), i) == want-1 {
				s.path, s.caps = append(s.path, l), append(s.caps, q)
				out = s.build(int(l), i, want-1, out)
				s.path, s.caps = s.path[:len(s.path)-1], s.caps[:len(s.caps)-1]
			}
			return s.over
		})
	}
	return out
}

// farCaptures gives the capture lines of the side to move on a board where a flying king lands anywhere behind
// (the large and the Turkish board): the longest, one per start, end and set of taken pieces; and the work. It
// tries the plain way first; past plainWork stops it counts instead (countedLines). Both give the same lines.
// Past lineCap the count stops and the list is fallbackLines. The work is at most maxLineWork.
func (p *pos) farCaptures() ([]move, int) {
	budget := plainWork
	var all []move
	for sq := 0; sq < p.vt().n*p.vt().n && budget >= 0; sq++ {
		if v := p.b[sq]; v != 0 && side(v) == p.turn {
			all = p.captures(sq, all, &budget)
		}
	}
	if budget >= 0 {
		if len(all) == 0 {
			return nil, plainWork - budget
		}
		return same1(p.most(all)), plainWork - budget
	}
	ms, work, capped := p.countedLines()
	if !capped {
		return ms, plainWork + 1 + work
	}
	fb, fw := p.fallbackLines()
	return fb, plainWork + 1 + work + fw
}

// lineCap: the work countedLines may do for one move list, all pieces together. Game positions need a few
// hundred at most; the crowded boards of review Y (crowded_test.go) up to 322,401, and they stay under the cap.
// On this machine 400,000 steps take about 50 ms.
const lineCap = 400_000

// fallbackStops: the stops fallbackLines may visit, shared out evenly among the pieces that can take.
const fallbackStops = 2_000

// maxLineWork: the most work one call of farCaptures does, by construction: the plain way's stops and one, the
// count up to its cap, and the fallback's stops (each piece's share and one, for at most 20 pieces).
const maxLineWork = plainWork + 1 + lineCap + fallbackStops + 20

// fallbackLines: the capture lines of a capped position. Each piece that can take gets an even share of
// fallbackStops for the plain way, which lists only whole lines (the piece can take no more at the end); then
// most and same1 among the lines found. So in a capped position:
//
//   - every move offered is a whole capture line by the rules of jumping and landing, and a capture is still
//     compulsory (each piece's share is more than the longest line, so its first line is always found);
//   - "the most pieces must be taken" holds only among the lines found: a longest line the share did not reach
//     is not offered, and if every line found is shorter than the longest, the lines offered are not legal under
//     the full rule. A line found that takes every piece left is legal all the same (review Z's board: 14 of its
//     242 legal lines are offered, all 14 legal).
//
// No game position and no board of review Y reaches the cap (crowded_test.go); only boards built to cost the most
// do (review Z's climb, TestLineWorkClimb).
func (p *pos) fallbackLines() ([]move, int) {
	vt := p.vt()
	var takers []int
	for sq := 0; sq < vt.n*vt.n; sq++ {
		if v := p.b[sq]; v != 0 && side(v) == p.turn && p.canTake(sq) {
			takers = append(takers, sq)
		}
	}
	if len(takers) == 0 {
		return nil, 0
	}
	share := fallbackStops / len(takers)
	var all []move
	work := 0
	for _, sq := range takers {
		budget := share
		all = p.captures(sq, all, &budget)
		work += share - max(budget, -1)
	}
	if len(all) == 0 {
		return nil, work
	}
	return same1(p.most(all)), work
}

// plainWork: the stops the plain way may visit before farCaptures counts instead. In play a capture turn visits
// a few dozen; the plain way is the faster one there, the counted one only on crowded boards.
const plainWork = 1000

// countedLines: the lines of farCaptures, counted first and built at the best length, and the work (each step of
// a state in one direction, and each line made). capped: the work reached lineCap, and the lines are not given.
func (p *pos) countedLines() (lines []move, work int, capped bool) { return p.countedUpTo(lineCap) }

// countedUpTo is countedLines with the cap given (the tests count past lineCap to name what a capped list gives up).
func (p *pos) countedUpTo(limit int) (lines []move, work int, capped bool) {
	vt := p.vt()
	var out []move
	var s *lineSearch
	best := 0
	for sq := 0; sq < vt.n*vt.n; sq++ {
		v := p.b[sq]
		if v == 0 || side(v) != p.turn || !p.canTake(sq) {
			continue
		}
		if s == nil {
			s = &lineSearch{p: p, vt: vt, more: map[lineState][4]int8{}, made: map[lineState]uint8{},
				path: make([]int8, 0, 16), caps: make([]int8, 0, 16)}
		} else {
			clear(s.more)
			clear(s.made)
		}
		s.v, s.fly, s.mask, s.work = v, isKing(v) && vt.flying, takeDirs[p.v][v], 0
		s.budget = limit - work
		men, kings := p.count(3 - p.turn)
		s.left = men + kings
		s.path = append(s.path[:0], int8(sq))
		p.b[sq] = 0 // the piece may pass its own start square
		if n := s.longest(sq, -1); n >= best {
			if n > best {
				best, out = n, out[:0]
			}
			out = s.build(sq, -1, n, out)
		}
		p.b[sq] = v
		work += s.work
		if s.over {
			return nil, work, true
		}
	}
	if len(out) == 0 {
		return nil, work, false
	}
	return same1(out), work, false
}

// canTake: the piece on from has a first capture. Most pieces have none, and this look costs no memory.
func (p *pos) canTake(from int) bool {
	next := &nb[p.v]
	v := p.b[from]
	fly := isKing(v) && p.vt().flying
	mask := takeDirs[p.v][v]
	for i := 0; i < 4; i++ {
		if mask&(1<<i) == 0 {
			continue
		}
		q := next[from][i]
		if fly {
			for q >= 0 && p.b[q] == 0 {
				q = next[q][i]
			}
		}
		if q < 0 || p.b[q] == 0 || side(p.b[q]) == side(v) {
			continue
		}
		if l := next[q][i]; l >= 0 && p.b[l] == 0 {
			return true
		}
	}
	return false
}

// most keeps the lines that take the most pieces; under German rules, of those a king's if a king can take as many.
func (p *pos) most(ms []move) []move {
	kf := p.vt().kingFirst
	best, king := 0, false
	for _, m := range ms {
		n, k := len(m.caps), kf && isKing(p.b[m.path[0]])
		if n > best || n == best && k && !king {
			best, king = n, k
		}
	}
	out := ms[:0]
	for _, m := range ms {
		if len(m.caps) == best && (!king || isKing(p.b[m.path[0]])) {
			out = append(out, m)
		}
	}
	return out
}

// same1 keeps one line of each set of lines with the same start, the same end and the same taken pieces: a
// flying king may reach the same end by other stops, and that is the same move.
func same1(ms []move) []move {
	out := ms[:0]
	for _, m := range ms {
		dup := false
		for _, o := range out {
			if o.path[0] == m.path[0] && o.path[len(o.path)-1] == m.path[len(m.path)-1] && sameSet(o.caps, m.caps) {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, m)
		}
	}
	return out
}

func sameSet(a, b []int8) bool {
	if len(a) != len(b) {
		return false
	}
	var in [100]bool
	for _, q := range a {
		in[q] = true
	}
	for _, q := range b {
		if !in[q] {
			return false
		}
	}
	return true
}

// do plays a legal move. A man that ends its turn on the far row is crowned.
func (p *pos) do(m move) {
	vt := p.vt()
	v := p.b[m.path[0]]
	p.b[m.path[0]] = 0
	for _, q := range m.caps {
		p.b[q] = 0
	}
	to := int(m.path[len(m.path)-1])
	if !isKing(v) && vt.farRow(v, to) {
		v += 2
	}
	p.b[to] = v
	p.turn = 3 - p.turn
}

func (p *pos) key() string {
	n := p.vt().n * p.vt().n
	k := make([]byte, n+1)
	for i := 0; i < n; i++ {
		k[i] = byte(p.b[i])
	}
	k[n] = byte(p.turn)
	return string(k)
}

func (p *pos) count(s int8) (men, kings int) {
	n := p.vt().n * p.vt().n
	for _, v := range p.b[:n] {
		switch {
		case v == s:
			men++
		case v == s+2:
			kings++
		}
	}
	return
}
