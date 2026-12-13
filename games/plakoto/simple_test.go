package plakoto

import (
	"fmt"
	"math/rand/v2"
	"sort"
	"strings"
)

// A second, simple rule check that shares no code with engine.go: the board in white's numbering for both
// sides, every order of the dice tried by brute force, the rules written out again from rules.md.

const white, black = 0, 1

type sBoard struct {
	n   [2][26]int8 // n[s][b]: men of side s on board point b (1..24); n[s][0]: white's borne-off, n[s][25]: black's
	pin [26]int8    // the side of the man pinned on point b, or -1
}

func sNew() sBoard {
	var s sBoard
	for i := range s.pin {
		s.pin[i] = -1
	}
	s.n[white][24] = 15
	s.n[black][1] = 15
	return s
}

func (s sBoard) off(side int) int {
	if side == white {
		return int(s.n[white][0])
	}
	return int(s.n[black][25])
}

// mother: the side's last man on its first point lies pinned (white starts on 24, black on 1).
func (s sBoard) mother(side int) bool {
	first := 24
	if side == black {
		first = 1
	}
	return s.n[side][first] == 1 && int(s.pin[first]) == side
}

// atStart: men of side still on its own first point.
func (s sBoard) atStart(side int) int {
	if side == white {
		return int(s.n[white][24])
	}
	return int(s.n[black][1])
}

// done: the game has ended. Both mothers pinned: a draw. One mother pinned: over only when the other side has no
// man left on its own first point; until then play goes on.
func (s sBoard) done() bool {
	w, b := s.mother(white), s.mother(black)
	return w && b || w && s.atStart(black) == 0 || b && s.atStart(white) == 0 || s.off(white) == 15 || s.off(black) == 15
}

// home: every man of side is in its home board (white 1..6, black 19..24) or off.
func (s sBoard) home(side int) bool {
	for b := 1; b <= 24; b++ {
		in := b <= 6
		if side == black {
			in = b >= 19
		}
		if !in && s.n[side][b] > 0 {
			return false
		}
	}
	return true
}

type sStep struct{ from, to, die int } // board points; to 0 (white) or 25 (black) is off

// step tries one man of side from board point from with die d.
func (s sBoard) step(side, from, d int) (sBoard, sStep, bool) {
	other := 1 - side
	if s.done() || from < 1 || from > 24 {
		return s, sStep{}, false
	}
	movable := s.n[side][from]
	if int(s.pin[from]) == side {
		movable--
	}
	if movable < 1 {
		return s, sStep{}, false
	}
	to := from - d
	if side == black {
		to = from + d
	}
	offPoint := 0
	if side == black {
		offPoint = 25
	}
	if to >= 1 && to <= 24 {
		if s.n[other][to] >= 2 || int(s.pin[to]) == side {
			return s, sStep{}, false
		}
	} else {
		if !s.home(side) {
			return s, sStep{}, false
		}
		if to != offPoint {
			// more than needed: no own man further from off than from
			if side == white {
				for b := from + 1; b <= 6; b++ {
					if s.n[white][b] > 0 {
						return s, sStep{}, false
					}
				}
			} else {
				for b := 19; b < from; b++ {
					if s.n[black][b] > 0 {
						return s, sStep{}, false
					}
				}
			}
		}
		to = offPoint
	}
	t := s
	t.n[side][from]--
	if t.n[side][from] == 0 && int(t.pin[from]) == other {
		t.pin[from] = -1
	}
	t.n[side][to]++
	if to != offPoint && t.n[other][to] == 1 && t.pin[to] == -1 {
		t.pin[to] = int8(other)
	}
	return t, sStep{from, to, d}, true
}

type sKey struct {
	b    sBoard
	left [4]int
}

// reach walks every order of the dice in left from b and notes each end with the number of dice used to get
// there; a step that ends the game counts as all of them.
func (s sBoard) reach(side int, left []int, used int, seen map[sKey]bool, ends map[sBoard]int) {
	k := sKey{b: s}
	copy(k.left[:], left)
	if seen[k] {
		return
	}
	seen[k] = true
	moved := false
	for i, d := range left {
		if i > 0 && d == left[i-1] {
			continue // the same die again: the same steps
		}
		rest := append(append([]int{}, left[:i]...), left[i+1:]...)
		for from := 1; from <= 24; from++ {
			t, _, ok := s.step(side, from, d)
			if !ok {
				continue
			}
			moved = true
			if t.done() {
				ends[t] = max(ends[t], used+len(left))
				continue
			}
			t.reach(side, rest, used+1, seen, ends)
		}
	}
	if !moved {
		ends[s] = max(ends[s], used)
	}
}

// sPlays gives the legal full plays: the set of end positions and the set of first steps, by the rules:
// as many dice as possible; with only one of two different dice playable, the higher when it can be.
func (s sBoard) sPlays(side, a, b int) (ends map[sBoard]bool, firsts map[sStep]bool) {
	dice := []int{min(a, b), max(a, b)}
	if a == b {
		dice = []int{a, a, a, a}
	}
	type first struct {
		st   sStep
		most int
		ends map[sBoard]int
	}
	var fs []first
	for i, d := range dice {
		if i > 0 && d == dice[i-1] {
			continue
		}
		rest := append(append([]int{}, dice[:i]...), dice[i+1:]...)
		for from := 1; from <= 24; from++ {
			t, st, ok := s.step(side, from, d)
			if !ok {
				continue
			}
			f := first{st: st, ends: map[sBoard]int{}}
			if t.done() {
				f.ends[t] = len(dice)
			} else {
				t.reach(side, rest, 1, map[sKey]bool{}, f.ends)
			}
			for _, u := range f.ends {
				f.most = max(f.most, u)
			}
			fs = append(fs, f)
		}
	}
	ends, firsts = map[sBoard]bool{}, map[sStep]bool{}
	if len(fs) == 0 {
		ends[s] = true
		return ends, firsts
	}
	most := 0
	for _, f := range fs {
		most = max(most, f.most)
	}
	var keep []first
	for _, f := range fs {
		if f.most == most {
			keep = append(keep, f)
		}
	}
	if most == 1 && a != b {
		var high []first
		for _, f := range keep {
			if f.st.die == max(a, b) {
				high = append(high, f)
			}
		}
		if len(high) > 0 {
			keep = high
		}
	}
	for _, f := range keep {
		firsts[f.st] = true
		for e, u := range f.ends {
			if u == most {
				ends[e] = true
			}
		}
	}
	return ends, firsts
}

func (s sBoard) String() string {
	var b strings.Builder
	for p := 1; p <= 24; p++ {
		fmt.Fprintf(&b, "%d:%d/%d/%d ", p, s.n[white][p], s.n[black][p], s.pin[p])
	}
	fmt.Fprintf(&b, "off %d/%d", s.n[white][0], s.n[black][25])
	return b.String()
}

// sFrom turns an engine position (white's view) into the simple board.
func sFrom(p Pos) sBoard {
	var s sBoard
	for i := range s.pin {
		s.pin[i] = -1
	}
	for b := 1; b <= 24; b++ {
		s.n[white][b] = p.Me[b]
		s.n[black][b] = p.Op[b]
		switch p.Pin[b] {
		case PinOp:
			s.pin[b] = black
		case PinMe:
			s.pin[b] = white
		}
	}
	s.n[white][0], s.n[black][25] = p.Me[0], p.Op[0]
	return s
}

// sRandomGame plays a random game with the simple rules and returns every position on the way with the side
// to move.
func sRandomGame(rnd *rand.Rand) (out []sBoard, sides []int) {
	s, side := sNew(), white
	for n := 0; n < 600 && !s.done(); n++ {
		out, sides = append(out, s), append(sides, side)
		a, b := rnd.IntN(6)+1, rnd.IntN(6)+1
		ends, _ := s.sPlays(side, a, b)
		keys := make([]string, 0, len(ends))
		for k := range ends {
			keys = append(keys, k.String())
		}
		sort.Strings(keys)
		s = sParse(keys[rnd.IntN(len(keys))])
		side = 1 - side
	}
	return out, sides
}

// sParse reads String back.
func sParse(k string) sBoard {
	var s sBoard
	for i := range s.pin {
		s.pin[i] = -1
	}
	f := strings.Fields(k)
	for p := 1; p <= 24; p++ {
		var q int
		fmt.Sscanf(f[p-1], "%d:%d/%d/%d", &q, &s.n[white][p], &s.n[black][p], &s.pin[p])
	}
	fmt.Sscanf(f[25], "%d/%d", &s.n[white][0], &s.n[black][25])
	return s
}
