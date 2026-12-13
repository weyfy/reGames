package losingchess

import (
	"errors"
	"strings"
)

// The laws of losing chess (rules.md): the board, the start and the moves of chess; a capture is compulsory;
// the king is an ordinary piece (no check, no mate, no castling); a pawn on the last row becomes a queen,
// rook, bishop, knight or king; en passant stays and counts as a capture. The side to move with no piece or
// no legal move wins. The package keeps its own board: the chess game and its engine stay as they are.

// Pieces: positive white, negative black, 0 empty.
const (
	pawn   int8 = 1
	knight int8 = 2
	bishop int8 = 3
	rook   int8 = 4
	queen  int8 = 5
	king   int8 = 6
)

// pos is one position. Squares: 0 = a1, 7 = h1, 56 = a8, 63 = h8.
type pos struct {
	b     [64]int8
	white bool // white to move
	ep    int8 // the square a pawn may take en passant, -1 none
	half  int  // plies since the last capture or pawn move
}

// move from one square to another; promo is the piece a pawn becomes, 0 otherwise.
type move struct {
	from, to, promo int8
}

const startBoard = "RNBQKBNRPPPPPPPP................................pppppppprnbqkbnr"

func startPos() pos {
	var p pos
	for s := range 64 {
		p.b[s] = pieceOf(startBoard[s])
	}
	p.white, p.ep = true, -1
	return p
}

const letters = ".PNBRQK"

func pieceOf(c byte) int8 {
	if c == '.' {
		return 0
	}
	up := c &^ 0x20
	k := int8(strings.IndexByte(letters, up))
	if c >= 'a' {
		return -k
	}
	return k
}

// letter gives "P", "n", "" for empty.
func letter(v int8) string {
	switch {
	case v > 0:
		return letters[v : v+1]
	case v < 0:
		return strings.ToLower(letters[-v : -v+1])
	}
	return ""
}

func sqName(s int8) string { return string(rune('a'+s&7)) + string(rune('1'+s>>3)) }

func parseSq(t string) (int8, bool) {
	if len(t) != 2 || t[0] < 'a' || t[0] > 'h' || t[1] < '1' || t[1] > '8' {
		return 0, false
	}
	return int8(t[1]-'1')*8 + int8(t[0]-'a'), true
}

// uci gives "e2e4" or "e7e8k".
func (m move) uci() string {
	s := sqName(m.from) + sqName(m.to)
	if m.promo != 0 {
		s += letters[m.promo : m.promo+1]
		s = s[:4] + strings.ToLower(s[4:])
	}
	return s
}

var (
	knightD = [8][2]int8{{1, 2}, {2, 1}, {2, -1}, {1, -2}, {-1, -2}, {-2, -1}, {-2, 1}, {-1, 2}}
	kingD   = [8][2]int8{{1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}, {0, -1}, {1, -1}}
	rookD   = [4][2]int8{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	bishopD = [4][2]int8{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}}
	queenD  = [8][2]int8{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}}
	promos  = [5]int8{queen, rook, bishop, knight, king}
)

func step(s int8, d [2]int8) (int8, bool) {
	f, r := s&7+d[0], s>>3+d[1]
	if f < 0 || f > 7 || r < 0 || r > 7 {
		return 0, false
	}
	return r*8 + f, true
}

func (p *pos) mine(v int8) bool   { return v != 0 && (v > 0) == p.white }
func (p *pos) theirs(v int8) bool { return v != 0 && (v > 0) != p.white }

// gen lists the moves of the side to move. With caps it lists captures only (en passant included); else it
// lists the quiet moves only.
func (p *pos) gen(out []move, caps bool) []move {
	sign := int8(1)
	if !p.white {
		sign = -1
	}
	for s := int8(0); s < 64; s++ {
		v := p.b[s]
		if !p.mine(v) {
			continue
		}
		a := v * sign
		if a == pawn {
			last := s>>3 == 6 && sign == 1 || s>>3 == 1 && sign == -1
			add := func(to int8) {
				if last {
					for _, pr := range promos {
						out = append(out, move{s, to, pr})
					}
				} else {
					out = append(out, move{s, to, 0})
				}
			}
			if caps {
				for _, df := range [2]int8{-1, 1} {
					if t, ok := step(s, [2]int8{df, sign}); ok && (p.theirs(p.b[t]) || t == p.ep) {
						add(t)
					}
				}
				continue
			}
			if t := s + 8*sign; p.b[t] == 0 {
				add(t)
				home := s>>3 == 1 && sign == 1 || s>>3 == 6 && sign == -1
				if t2 := t + 8*sign; home && p.b[t2] == 0 {
					out = append(out, move{s, t2, 0})
				}
			}
			continue
		}
		var ds [][2]int8
		slide := true
		switch a {
		case knight:
			ds, slide = knightD[:], false
		case king:
			ds, slide = kingD[:], false
		case bishop:
			ds = bishopD[:]
		case rook:
			ds = rookD[:]
		default:
			ds = queenD[:]
		}
		for _, d := range ds {
			for t, ok := step(s, d); ok; t, ok = step(t, d) {
				x := p.b[t]
				if p.mine(x) {
					break
				}
				if x != 0 {
					if caps {
						out = append(out, move{s, t, 0})
					}
					break
				}
				if !caps {
					out = append(out, move{s, t, 0})
				}
				if !slide {
					break
				}
			}
		}
	}
	return out
}

// legal lists the legal moves: the captures when there is one, else the quiet moves.
func (p *pos) legal() []move {
	if m := p.gen(nil, true); len(m) > 0 {
		return m
	}
	return p.gen(nil, false)
}

// mustTake: the side to move has a capture, so it must take.
func (p *pos) mustTake() bool { return len(p.gen(make([]move, 0, 16), true)) > 0 }

// isCapture: the move takes a piece (en passant too).
func (p *pos) isCapture(m move) bool {
	return p.b[m.to] != 0 || (m.to == p.ep && (p.b[m.from] == pawn || p.b[m.from] == -pawn) && m.from&7 != m.to&7)
}

// play gives the position after a move; the move must be legal.
func (p pos) play(m move) pos {
	v := p.b[m.from]
	q := p
	q.half++
	q.ep = -1
	if p.b[m.to] != 0 {
		q.half = 0
	}
	if v == pawn || v == -pawn {
		q.half = 0
		if m.to == p.ep && m.from&7 != m.to&7 {
			q.b[m.to-8*sign(v)] = 0
		}
		if d := m.to - m.from; d == 16 || d == -16 {
			q.ep = (m.from + m.to) / 2
		}
	}
	q.b[m.to] = v
	q.b[m.from] = 0
	if m.promo != 0 {
		q.b[m.to] = m.promo * sign(v)
	}
	q.white = !p.white
	return q
}

func sign(v int8) int8 {
	if v < 0 {
		return -1
	}
	return 1
}

// pieces counts the pieces of one side.
func (p *pos) pieces(white bool) int {
	n := 0
	for _, v := range p.b {
		if v != 0 && (v > 0) == white {
			n++
		}
	}
	return n
}

// over: the side to move has no piece or no legal move, and so has won.
func (p *pos) over() bool { return p.pieces(p.white) == 0 || len(p.legal()) == 0 }

// key is the position for the repetition rule: the board, the side to move, and an en passant square only
// when a pawn can take there.
func (p *pos) key() string {
	var b [66]byte
	for s, v := range p.b {
		b[s] = letters[abs(v)]
		if v < 0 {
			b[s] |= 0x20
		}
	}
	b[64] = 'b'
	if p.white {
		b[64] = 'w'
	}
	b[65] = '-'
	if p.ep >= 0 {
		for _, m := range p.gen(nil, true) {
			if m.to == p.ep && p.b[m.to] == 0 {
				b[65] = byte('a' + p.ep&7)
				break
			}
		}
	}
	return string(b[:])
}

func abs(v int8) int8 {
	if v < 0 {
		return -v
	}
	return v
}

// find reads a UCI move and gives it when it is legal.
func (p *pos) find(u string) (move, bool) {
	if len(u) != 4 && len(u) != 5 {
		return move{}, false
	}
	for _, m := range p.legal() {
		if m.uci() == u {
			return m, true
		}
	}
	return move{}, false
}

// san writes a legal move in the short notation: "Nxe5", "exd6", "e8=K". There is no check sign.
func (p *pos) san(m move) string {
	v := abs(p.b[m.from])
	capture := p.isCapture(m)
	var b strings.Builder
	if v == pawn {
		if capture {
			b.WriteByte('a' + byte(m.from&7))
			b.WriteByte('x')
		}
		b.WriteString(sqName(m.to))
		if m.promo != 0 {
			b.WriteString("=" + letters[m.promo:m.promo+1])
		}
		return b.String()
	}
	b.WriteString(letters[v : v+1])
	sameFile, sameRank, other := false, false, false
	for _, o := range p.legal() {
		if o.to == m.to && o.from != m.from && abs(p.b[o.from]) == v {
			other = true
			sameFile = sameFile || o.from&7 == m.from&7
			sameRank = sameRank || o.from>>3 == m.from>>3
		}
	}
	if other {
		switch {
		case !sameFile:
			b.WriteByte('a' + byte(m.from&7))
		case !sameRank:
			b.WriteByte('1' + byte(m.from>>3))
		default:
			b.WriteString(sqName(m.from))
		}
	}
	if capture {
		b.WriteByte('x')
	}
	b.WriteString(sqName(m.to))
	return b.String()
}

// parse reads a board of 64 letters (a1 first, '.' empty), the side to move and an en passant square ("-"):
// the tests' way to set a position. Any number of pieces is allowed; a pawn may not stand on the first or
// last row.
func parse(board string, white bool, ep string) (pos, error) {
	var p pos
	if len(board) != 64 {
		return p, errors.New("a board needs 64 squares")
	}
	for s := range 64 {
		c := board[s]
		if c != '.' && !strings.ContainsRune("PNBRQKpnbrqk", rune(c)) {
			return p, errors.New("bad square")
		}
		p.b[s] = pieceOf(c)
		if abs(p.b[s]) == pawn && (s < 8 || s >= 56) {
			return p, errors.New("a pawn on the first or last row")
		}
	}
	p.white, p.ep = white, -1
	if ep != "-" {
		s, ok := parseSq(ep)
		if !ok {
			return p, errors.New("bad en passant square")
		}
		p.ep = s
	}
	return p, nil
}
