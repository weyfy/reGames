package losingchess

// A second move generator for losing chess, written straight from rules.md and sharing no code with the engine:
// its own board of letters in rows and columns, its own directions, copies instead of a made move. It is slow
// on purpose. The perft test and the tablet's legality test compare the engine with it.

import (
	"slices"
	"strings"
)

// sBoard: rows 0 (white's first row) to 7, columns a to h; 'P' white pawn, 'k' black king, '.' empty.
type sBoard struct {
	g      [8][8]byte
	white  bool
	epR    int // the square a pawn may take en passant; -1 none
	epC    int
	quiets int // plies since a capture or a pawn move
}

func sFrom(p pos) *sBoard {
	b := &sBoard{white: p.white, epR: -1, epC: -1, quiets: p.half}
	for s := range 64 {
		b.g[s/8][s%8] = ".PNBRQK"[abs(p.b[s])]
		if p.b[s] < 0 {
			b.g[s/8][s%8] += 'a' - 'A'
		}
	}
	if p.ep >= 0 {
		b.epR, b.epC = int(p.ep)/8, int(p.ep)%8
	}
	return b
}

func sStart() *sBoard {
	b := &sBoard{white: true, epR: -1, epC: -1}
	rows := []string{"RNBQKBNR", "PPPPPPPP", "........", "........", "........", "........", "pppppppp", "rnbqkbnr"}
	for r, row := range rows {
		copy(b.g[r][:], row)
	}
	return b
}

func (b *sBoard) own(x byte) bool {
	if x == '.' {
		return false
	}
	return (x >= 'A' && x <= 'Z') == b.white
}

func (b *sBoard) foe(x byte) bool { return x != '.' && !b.own(x) }

func inside(r, c int) bool { return r >= 0 && r < 8 && c >= 0 && c < 8 }

func name(r, c int) string { return string(rune('a'+c)) + string(rune('1'+r)) }

// sMove is a move as text: "e2e4", "a7a8k".
type sMove struct {
	text    string
	capture bool
}

// all lists every move by the movement of the pieces, then keeps the captures if there is one.
func (b *sBoard) all() []string {
	var list []sMove
	up := 1
	if !b.white {
		up = -1
	}
	add := func(r, c, r2, c2 int, capture bool) {
		list = append(list, sMove{name(r, c) + name(r2, c2), capture})
	}
	for r := range 8 {
		for c := range 8 {
			x := b.g[r][c]
			if !b.own(x) {
				continue
			}
			switch strings.ToUpper(string(x)) {
			case "P":
				pawnTo := func(r2, c2 int, capture bool) {
					if r2 == 0 || r2 == 7 {
						for _, k := range "qrbnk" {
							list = append(list, sMove{name(r, c) + name(r2, c2) + string(k), capture})
						}
						return
					}
					add(r, c, r2, c2, capture)
				}
				if inside(r+up, c) && b.g[r+up][c] == '.' {
					pawnTo(r+up, c, false)
					start := (up == 1 && r == 1) || (up == -1 && r == 6)
					if start && b.g[r+2*up][c] == '.' {
						add(r, c, r+2*up, c, false)
					}
				}
				for _, dc := range []int{-1, 1} {
					r2, c2 := r+up, c+dc
					if !inside(r2, c2) {
						continue
					}
					if b.foe(b.g[r2][c2]) || (r2 == b.epR && c2 == b.epC) {
						pawnTo(r2, c2, true)
					}
				}
			case "N":
				for _, d := range [][2]int{{2, 1}, {2, -1}, {-2, 1}, {-2, -1}, {1, 2}, {1, -2}, {-1, 2}, {-1, -2}} {
					r2, c2 := r+d[0], c+d[1]
					if inside(r2, c2) && !b.own(b.g[r2][c2]) {
						add(r, c, r2, c2, b.foe(b.g[r2][c2]))
					}
				}
			case "K":
				for dr := -1; dr <= 1; dr++ {
					for dc := -1; dc <= 1; dc++ {
						r2, c2 := r+dr, c+dc
						if (dr != 0 || dc != 0) && inside(r2, c2) && !b.own(b.g[r2][c2]) {
							add(r, c, r2, c2, b.foe(b.g[r2][c2]))
						}
					}
				}
			default: // B, R, Q slide
				var dirs [][2]int
				k := strings.ToUpper(string(x))
				if k != "B" {
					dirs = append(dirs, [2]int{1, 0}, [2]int{-1, 0}, [2]int{0, 1}, [2]int{0, -1})
				}
				if k != "R" {
					dirs = append(dirs, [2]int{1, 1}, [2]int{1, -1}, [2]int{-1, 1}, [2]int{-1, -1})
				}
				for _, d := range dirs {
					for i := 1; ; i++ {
						r2, c2 := r+i*d[0], c+i*d[1]
						if !inside(r2, c2) || b.own(b.g[r2][c2]) {
							break
						}
						add(r, c, r2, c2, b.foe(b.g[r2][c2]))
						if b.g[r2][c2] != '.' {
							break
						}
					}
				}
			}
		}
	}
	var caps, quiet []string
	for _, m := range list {
		if m.capture {
			caps = append(caps, m.text)
		} else {
			quiet = append(quiet, m.text)
		}
	}
	if len(caps) > 0 {
		quiet = caps
	}
	slices.Sort(quiet)
	return quiet
}

// after plays a move given as text on a copy.
func (b *sBoard) after(m string) *sBoard {
	n := *b
	c1, r1, c2, r2 := int(m[0]-'a'), int(m[1]-'1'), int(m[2]-'a'), int(m[3]-'1')
	x := n.g[r1][c1]
	pawn := x == 'P' || x == 'p'
	n.quiets++
	if pawn || n.g[r2][c2] != '.' {
		n.quiets = 0
	}
	if pawn && c1 != c2 && n.g[r2][c2] == '.' { // en passant: the taken pawn stands beside, on the mover's row
		n.g[r1][c2] = '.'
	}
	n.epR, n.epC = -1, -1
	if pawn && (r2-r1 == 2 || r1-r2 == 2) {
		n.epR, n.epC = (r1+r2)/2, c1
	}
	n.g[r2][c2], n.g[r1][c1] = x, '.'
	if len(m) == 5 {
		k := strings.ToUpper(m[4:])[0]
		if !n.white {
			k += 'a' - 'A'
		}
		n.g[r2][c2] = k
	}
	n.white = !n.white
	return &n
}

// won: the side to move has no piece or no move.
func (b *sBoard) won() bool {
	for r := range 8 {
		for c := range 8 {
			if b.own(b.g[r][c]) {
				return len(b.all()) == 0
			}
		}
	}
	return true
}

func (b *sBoard) perft(d int) int {
	if d == 0 {
		return 1
	}
	n := 0
	for _, m := range b.all() {
		n += b.after(m).perft(d - 1)
	}
	return n
}
