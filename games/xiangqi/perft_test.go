package xiangqi

import "testing"

func perft(p *pos, d int) int {
	if d == 0 {
		return 1
	}
	var buf [128]mv
	ms := p.moves(buf[:0])
	if d == 1 {
		return len(ms)
	}
	n := 0
	for _, m := range ms {
		q := *p
		q.do(m)
		n += perft(&q, d-1)
	}
	return n
}

// The counts of legal moves from the start at depth 1, 2 and 3 are the known ones.
func TestPerft(t *testing.T) {
	p := newPos()
	for d, want := range []int{1, 44, 1920, 79666} {
		if got := perft(&p, d); got != want {
			t.Errorf("perft %d: %d moves, want %d", d, got, want)
		}
	}
}
