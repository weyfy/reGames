package draughts

import (
	"context"
	"encoding/json"
	"testing"

	"gamespaper/kit"
)

func benchPerft(p *pos, d int) int {
	if d == 0 {
		return 1
	}
	n := 0
	for _, m := range p.moves() {
		q := *p
		q.do(m)
		n += benchPerft(&q, d-1)
	}
	return n
}

func benchStart(b *testing.B, rules string) pos {
	g, err := newGame(json.RawMessage(`{"mode":"two","rules":"`+rules+`"}`), kit.Rand(1, 2))
	if err != nil {
		b.Fatal(err)
	}
	return g.(*state).p
}

func BenchmarkPerft8(b *testing.B) {
	for _, r := range []string{"german", "english"} {
		b.Run(r, func(b *testing.B) {
			p := benchStart(b, r)
			for i := 0; i < b.N; i++ {
				if n := benchPerft(&p, 7); i == 0 {
					b.Logf("%s perft 7: %d", r, n)
				}
			}
		})
	}
}

func BenchmarkSearch8(b *testing.B) {
	for _, r := range []string{"german", "english"} {
		b.Run(r, func(b *testing.B) {
			p := benchStart(b, r)
			for i := 0; i < b.N; i++ {
				s := &searcher{ctx: context.Background()}
				s.negamax(&p, 8, -2*winScore, 2*winScore, 1)
				if i == 0 {
					b.Logf("%s nodes: %d", r, s.nodes)
				}
			}
		})
	}
}
