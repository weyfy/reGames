package sprouts

import (
	"math/rand/v2"
	"testing"
)

// narrowGame plays one game of n dots to its end: plain lines (the middle of the free directions, as a hand
// draws) or lines with random detours. It gives the end's status and the drawings that were tight.
func narrowGame(n int, r *rand.Rand, plain bool) (st, tight, lines int) {
	p := start(n)
	for {
		var ds Dists
		st, ds = p.status()
		if st == Tight {
			tight++
		}
		if st == Done || st == NoRoom {
			return st, tight, len(p.lines)
		}
		m := p.maker(p.topo(), ds)
		vs := m.moves()
		r.Shuffle(len(vs), func(i, j int) { vs[i], vs[j] = vs[j], vs[i] })
		var ln line
		ok := false
		for _, v := range vs {
			if plain {
				ln, ok = m.plain(v)
			} else {
				ln, ok = m.any(v, r, 3)
			}
			if ok {
				break
			}
		}
		if !ok {
			ln, ok = p.someLine(p.topo(), ds)
		}
		if !ok {
			panic("status found room, the maker none")
		}
		p.add(ln)
	}
}

// TestNarrowShare: how often the paper gets tight (Floor distances) and how often a game ends with no room
// (a draw), by the number of dots. With plain lines at most one game in ten of 2 to 5 dots ends with no room;
// 6 dots are logged only (they are not offered: too many of those games end with no room).
func TestNarrowShare(t *testing.T) {
	games := 60
	if testing.Short() {
		games = 12
	}
	for _, plain := range []bool{true, false} {
		for n := 2; n <= 6; n++ {
			noRoom, tight, lines, tightGames := 0, 0, 0, 0
			for g := range games {
				st, ti, li := narrowGame(n, rand.New(rand.NewPCG(uint64(g), 7)), plain)
				if st == NoRoom {
					noRoom++
				}
				if ti > 0 {
					tightGames++
				}
				tight += ti
				lines += li
				if li > maxLines(n) {
					t.Fatalf("%d dots: %d lines", n, li)
				}
			}
			t.Logf("plain %v, %d dots: no room %d/%d, games with a tight drawing %d/%d, tight drawings %d of %d, mean lines %.1f",
				plain, n, noRoom, games, tightGames, games, tight, lines+games, float64(lines)/float64(games))
			if plain && n <= MaxDots && noRoom*10 > games {
				t.Errorf("%d dots, plain lines: %d of %d games end with no room", n, noRoom, games)
			}
		}
	}
}
