package bank

import (
	"crypto/sha256"
	"encoding/binary"
	"strconv"
)

// gen is the maker's only chance: numbers from sha256 of a fixed key and a counter, so a key always gives the
// same numbers, on every machine and in every Go version.
type gen struct {
	key string
	n   uint64
}

func newGen(key string) *gen { return &gen{key: key} }

func (g *gen) next() uint64 {
	h := sha256.Sum256([]byte(g.key + "|" + strconv.FormatUint(g.n, 10)))
	g.n++
	return binary.BigEndian.Uint64(h[:8])
}

// intn is a number in [0, n).
func (g *gen) intn(n int) int { return int(g.next() % uint64(n)) }

// between is a number in [lo, hi].
func (g *gen) between(lo, hi int) int { return lo + g.intn(hi-lo+1) }

// shuffle puts n things in an order drawn from the key (Fisher and Yates).
func (g *gen) shuffle(n int, swap func(i, j int)) {
	for i := n - 1; i > 0; i-- {
		swap(i, g.intn(i+1))
	}
}
