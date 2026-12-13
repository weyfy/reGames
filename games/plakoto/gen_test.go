package plakoto

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"testing"
)

// toPos turns a simple board into the engine's position from white's side.
func toPos(s sBoard) Pos {
	var p Pos
	for b := 1; b <= 24; b++ {
		p.Me[b], p.Op[b] = s.n[white][b], s.n[black][b]
		switch s.pin[b] {
		case black:
			p.Pin[b] = PinOp
		case white:
			p.Pin[b] = PinMe
		}
	}
	p.Me[0], p.Op[0] = s.n[white][0], s.n[black][25]
	return p
}

// engineSide gives the engine's plays and first steps of side for the throw a, b, in board points.
func engineSide(s sBoard, side, a, b int) (map[sBoard]bool, map[sStep]bool) {
	p := toPos(s)
	if side == black {
		p = p.Flip()
	}
	left := Turn(int8(a), int8(b))
	ends, firsts := map[sBoard]bool{}, map[sStep]bool{}
	for _, pl := range p.Plays(left) {
		q := pl.After
		if side == black {
			q = q.Flip()
		}
		ends[sFrom(q)] = true
	}
	for _, st := range p.Steps(left) {
		from, to := int(st.From), int(st.To)
		if side == black {
			from = 25 - from
			to = 25 - to // 0 (off) becomes 25, black's off
		}
		firsts[sStep{from, to, int(st.Die)}] = true
	}
	return ends, firsts
}

// samplePositions: positions from random games played by the simple rules, every one in the second half of
// a game kept more often (bearing off, pins and the mother come late), up to n.
func samplePositions(n int, seed uint64) ([]sBoard, []int) {
	rnd := rand.New(rand.NewPCG(seed, 99))
	var out []sBoard
	var sides []int
	for len(out) < n {
		ps, ss := sRandomGame(rnd)
		for i := range ps {
			if rnd.IntN(4) == 0 || i > len(ps)/2 && rnd.IntN(2) == 0 {
				out, sides = append(out, ps[i]), append(sides, ss[i])
			}
		}
	}
	return out[:n], sides[:n]
}

func positions() int {
	if s := os.Getenv("POSITIONS"); s != "" {
		n, _ := strconv.Atoi(s)
		return n
	}
	if testing.Short() {
		return 2000
	}
	return 20000
}

// TestSecondGenerator: the engine and the simple rule check give the same legal plays (end positions) and
// the same legal first steps, for random positions and every one of the 21 throws, and the same end.
func TestSecondGenerator(t *testing.T) {
	n := positions()
	ps, sides := samplePositions(n, 1)
	count := map[string]int{}
	for i, s := range ps {
		for a := 1; a <= 6; a++ {
			for b := a; b <= 6; b++ {
				e1, f1 := engineSide(s, sides[i], a, b)
				e2, f2 := s.sPlays(sides[i], a, b)
				if !sameSet(e1, e2) || !sameSteps(f1, f2) {
					t.Fatalf("position %d, side %d, throw %d-%d:\n%s\nengine %d plays %v\nsimple %d plays %v",
						i, sides[i], a, b, s, len(e1), f1, len(e2), f2)
				}
				count["throws"]++
				count["plays"] += len(e1)
				if len(f1) == 0 {
					count["no move"]++
				}
			}
		}
		if q := toPos(s); q.Contact() {
			count["contact"]++
		}
		for b := 1; b <= 24; b++ {
			if s.pin[b] >= 0 {
				count["with a pin"]++
				break
			}
		}
		if s.home(sides[i]) {
			count["bearing off"]++
		}
		if q := toPos(s); q.Over() != s.done() {
			t.Fatalf("position %d: engine over %v, simple over %v:\n%s", i, q.Over(), s.done(), s)
		}
		if s.done() {
			count["over"]++
		} else if s.mother(white) || s.mother(black) {
			count["mother waits"]++
		}
	}
	t.Logf("%d positions: %v", n, count)
}

func sameSet(a, b map[sBoard]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

func sameSteps(a, b map[sStep]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

var _ = fmt.Sprint
