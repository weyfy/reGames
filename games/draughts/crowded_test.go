package draughts

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

// The boards of review Y, found by hill climbs from game positions (at most 16 pieces a side on Turkish, 20 on
// 10 by 10). "first": the most work under the tablet's first depth, 16 kings on the board. "lines": the most
// capture lines of one turn. White (player 1, at the bottom) is to move; w b are men, W B kings.
var crowded = []struct {
	name string
	v    int8
	rows []string
}{
	{"turkish first", vTurkish, []string{
		".B.....W",
		"B....w..",
		"WbWW.bBW",
		".wBB.wWb",
		"......b.",
		"..WB.w..",
		"bwbWwb..",
		"WB..w...",
	}},
	{"10 by 10 first", vLarge, []string{
		".......W..",
		"W.B.b.b.B.",
		".B.b.b...W",
		"B.W.w.b...",
		".........b",
		"w.......w.",
		".W...W...b",
		"b.......w.",
		".w.w.W.w.B",
		"B.w.B.B.B.",
	}},
	{"turkish lines", vTurkish, []string{
		"..b.....",
		"...B...b",
		".B...B..",
		"...B....",
		"b...b.b.",
		"..B..b.b",
		".b..b..W",
		"..B...B.",
	}},
	{"10 by 10 lines", vLarge, []string{
		".W........",
		"W.......B.",
		".B.B.b...W",
		"........B.",
		"..........",
		"W.B.b.b.B.",
		"..........",
		"..........",
		".b.B.B.b.W",
		"........W.",
	}},
	{"turkish fuzz", vTurkish, []string{
		"..b.....",
		"...B...b",
		".B...b..",
		"...b....",
		"B.b.b.b.",
		"...B.b.b",
		".b..b..W",
		"..B.....",
	}},
	// Review Z's hill climb: 734,135 steps of the count before the cap came. Capped for white.
	{"turkish review Z", vTurkish, []string{
		"W....B..",
		"...b...B",
		".B...B..",
		"...B....",
		"B.B.B.bB",
		"...b.b..",
		".B..b...",
		"W..B..WW",
	}},
}

// capped: farCaptures reached lineCap and gave the fallback's lines (the fallback costs at least one stop).
func capped(work int) bool { return work > plainWork+1+lineCap }

// checkFallback: the lines of a capped position are whole capture lines by the rules, of one length, one per
// start, end and taken set, and there is one if a piece can take. What they need not be: the longest.
func checkFallback(t testing.TB, p pos, got []move, where string) {
	t.Helper()
	can := false
	for sq := 0; sq < p.vt().n*p.vt().n; sq++ {
		if v := p.b[sq]; v != 0 && side(v) == p.turn && p.canTake(sq) {
			can = true
		}
	}
	if can != (len(got) > 0) {
		t.Fatalf("%s: a piece can take: %v, lines: %d", where, can, len(got))
	}
	seen := map[string]bool{}
	for _, m := range got {
		if !sWhole(&p, m) {
			t.Fatalf("%s: not a whole capture line: %v/%v", where, m.path, m.caps)
		}
		taken := append([]int8{}, m.caps...)
		slices.Sort(taken)
		k := fmt.Sprint(m.path[0], m.path[len(m.path)-1], taken)
		if len(m.caps) != len(got[0].caps) || seen[k] {
			t.Fatalf("%s: lines of two lengths or twice the same: %s", where, linesText(got))
		}
		seen[k] = true
	}
}

// rowsPos sets up a board from its rows, white to move.
func rowsPos(t testing.TB, v int8, rows []string) pos {
	t.Helper()
	p := pos{turn: 1, v: v}
	vt := p.vt()
	if len(rows) != vt.n {
		t.Fatalf("%d rows on a board of %d", len(rows), vt.n)
	}
	for r, line := range rows {
		for c := 0; c < vt.n; c++ {
			x := int8(strings.IndexByte(".wbWB", line[c]))
			if x < 0 || x > 0 && !vt.used(r*vt.n+c) {
				t.Fatalf("row %d column %d: %q", r, c, line[c])
			}
			p.b[r*vt.n+c] = x
		}
	}
	return p
}

// On the crowded boards every level holds its node cap, with one node more for each move of the turn at most
// (the first depth gives each move a share of the cap and scores it when the share is spent), and plays a legal
// move. Before the shares, level 1 (cap 2,000) searched 87,763 nodes on the Turkish board and 176,731 on 10 by 10.
func TestNodeCapCrowded(t *testing.T) {
	for _, c := range crowded {
		p := rowsPos(t, c.v, c.rows)
		ms := p.moves()
		// The legal turns by the slow generator; in a capped position the engine's own list (its lines are checked
		// as whole lines).
		var legal string
		if _, work := p.farCaptures(); capped(work) {
			legal = " " + eKeys(&p, ms) + " "
		} else {
			legal = " " + sKeys(sFrom(&p)) + " "
		}
		for _, lv := range []int{1, 4, 0, 2, 3} {
			searched := 0
			for seed := uint64(0); seed < 4; seed++ {
				m, n := search(context.Background(), p, lv, kit.Rand(seed, 7))
				if n > Nodes[lv]+len(ms) {
					t.Fatalf("%s, level %d: %d nodes, cap %d + %d moves", c.name, lv, n, Nodes[lv], len(ms))
				}
				if k := eKeys(&p, []move{m}); m.path == nil || !strings.Contains(legal, " "+k+" ") ||
					len(m.caps) > 0 && !sWhole(&p, m) {
					t.Fatalf("%s, level %d: the tablet played %s", c.name, lv, k)
				}
				if n > 0 {
					searched++
				}
			}
			if searched == 0 {
				t.Fatalf("%s, level %d: no seed searched", c.name, lv)
			}
		}
	}
}

// wantLines: the capture lines of the side to move as the plain way builds them: every line of every piece, then
// the longest, then one line per start, end and set of taken pieces. The engine must give the same list, in the
// same order, with the same stops.
func wantLines(p pos) []move {
	var all []move
	for sq := 0; sq < p.vt().n*p.vt().n; sq++ {
		if v := p.b[sq]; v != 0 && side(v) == p.turn {
			all = p.captures(sq, all, nil)
		}
	}
	if len(all) == 0 {
		return nil
	}
	return same1(p.most(all))
}

func linesText(ms []move) string {
	var b strings.Builder
	for _, m := range ms {
		fmt.Fprintf(&b, "%v/%v ", m.path, m.caps)
	}
	return b.String()
}

// One move list costs at most maxLineWork (engine.go), on the worst boards of review Y and Z. Uncapped, the list is
// the plain way's, line for line. Before the cap there was no bound: review Y's Turkish board cost the plain way
// 419,312 stops for 263,711 lines, hill climbs from review Y's boards reached 267,145 steps of the count and
// FuzzLineWork 322,401 ("turkish fuzz"), review Z's climb 734,135 ("turkish review Z", 89 ms there). Review Y's
// boards stay under the cap, both sides to move; review Z's is capped for white.
func TestLineWorkBounded(t *testing.T) {
	for _, c := range crowded {
		p := rowsPos(t, c.v, c.rows)
		for _, turn := range []int8{1, 2} {
			p.turn = turn
			start := time.Now()
			got, work := p.farCaptures()
			took := time.Since(start)
			t.Logf("%s, side %d: %d lines, work %d, %v, capped %v", c.name, turn, len(got), work, took, capped(work))
			if work > maxLineWork {
				t.Fatalf("%s, side %d: work %d, at most %d", c.name, turn, work, maxLineWork)
			}
			if c.name == "turkish review Z" && turn == 1 {
				if !capped(work) {
					t.Fatalf("%s, side %d: not capped (work %d)", c.name, turn, work)
				}
				checkFallback(t, p, got, c.name)
				// What the cap gives up here: the lines counted to the end against the fallback's.
				full, fullWork, _ := p.countedUpTo(1 << 40)
				legal := 0
				for _, m := range got {
					if strings.Contains(" "+eKeys(&p, full)+" ", " "+eKeys(&p, []move{m})+" ") {
						legal++
					}
				}
				t.Logf("%s: counted to the end, %d lines of %d pieces in %d steps; the fallback gave %d lines of %d pieces, %d of them legal",
					c.name, len(full), len(full[0].caps), fullWork, len(got), len(got[0].caps), legal)
				continue
			}
			if capped(work) {
				t.Fatalf("%s, side %d: capped (work %d): review Y's boards stay under the cap", c.name, turn, work)
			}
			if g, w := linesText(got), linesText(wantLines(p)); g != w {
				t.Fatalf("%s, side %d:\nengine %s\nplain  %s", c.name, turn, g, w)
			}
		}
	}
}

// randomBoard: pieces of both sides on random squares, a quarter of them kings, no man on its own far row.
func randomBoard(v int8, r interface{ IntN(int) int }) pos {
	p := pos{turn: 1 + int8(r.IntN(2)), v: v}
	vt := p.vt()
	pieces := 4 + r.IntN(vt.n*2)
	for range pieces {
		sq := r.IntN(vt.n * vt.n)
		if !vt.used(sq) || p.b[sq] != 0 {
			continue
		}
		x := int8(1 + r.IntN(2))
		if r.IntN(4) == 0 || x == 1 && sq/vt.n == 0 || x == 2 && sq/vt.n == vt.n-1 {
			x += 2
		}
		p.b[sq] = x
	}
	return p
}

// The line search gives the same moves as the plain way, path by path and in the same order, in the positions
// of random games and on random boards full of kings (the saves and the taps match exact paths).
func TestLinesSameAsPlain(t *testing.T) {
	for _, v := range []int8{vLarge, vTurkish} {
		rnd := kit.Rand(11, uint64(v))
		checked, most := 0, 0
		check := func(p pos, where string) {
			want := linesText(wantLines(p))
			got, work := p.farCaptures()
			counted, _, cut := p.countedLines()
			if cut || capped(work) {
				t.Fatalf("%s %s: capped", variants[v].id, where)
			}
			if g, c := linesText(got), linesText(counted); g != want || c != want {
				t.Fatalf("%s %s:\nmoves   %s\ncounted %s\nplain   %s", variants[v].id, where, g, c, want)
			}
			if len(got) > 0 {
				checked++
				most = max(most, work)
			}
		}
		for game := 0; game < 40; game++ {
			p := newPos(v)
			for ply := 0; ply < 300; ply++ {
				check(p, fmt.Sprintf("game %d ply %d", game, ply))
				ms := p.moves()
				if len(ms) == 0 || v == vTurkish && lone(&p) != 0 {
					break
				}
				p.do(ms[rnd.IntN(len(ms))])
			}
		}
		for i := range 4000 {
			check(randomBoard(v, rnd), fmt.Sprintf("board %d", i))
		}
		t.Logf("%s: %d positions with captures, at most %d work in one", variants[v].id, checked, most)
	}
}

// boardBytes and bytesBoard: a board as bytes for FuzzLineWork. The first byte holds the board (bit 0: Turkish)
// and the side to move (bit 1); then a square and a piece (1 to 4: w b W B) for each piece. At most as many
// pieces a side as the game starts with; a man on its own far row is a king.
func boardBytes(p pos) []byte {
	b := []byte{byte(p.turn-1) << 1}
	if p.v == vTurkish {
		b[0] |= 1
	}
	for sq := 0; sq < p.vt().n*p.vt().n; sq++ {
		if p.b[sq] != 0 {
			b = append(b, byte(sq), byte(p.b[sq]-1))
		}
	}
	return b
}

func bytesBoard(data []byte) (pos, bool) {
	if len(data) == 0 {
		return pos{}, false
	}
	p := pos{v: vLarge, turn: 1 + int8(data[0]>>1&1)}
	if data[0]&1 == 1 {
		p.v = vTurkish
	}
	vt := p.vt()
	most := map[int8]int{vLarge: 20, vTurkish: 16}[p.v]
	var have [3]int
	for i := 1; i+1 < len(data); i += 2 {
		sq := int(data[i]) % (vt.n * vt.n)
		x := int8(1 + data[i+1]%4)
		if !vt.used(sq) || p.b[sq] != 0 || have[side(x)] == most {
			continue
		}
		if x == 1 && sq/vt.n == 0 || x == 2 && sq/vt.n == vt.n-1 {
			x += 2
		}
		p.b[sq] = x
		have[side(x)]++
	}
	return p, true
}

// FuzzLineWork looks for boards on which one move list takes more work than maxLineWork. Each list has lines of
// one length, one per start, end and taken set; uncapped, when the plain way ends within 50,000 stops, the lists
// agree; capped, the lines are whole lines (checkFallback).
func FuzzLineWork(f *testing.F) {
	for _, c := range crowded {
		p := rowsPos(f, c.v, c.rows)
		f.Add(boardBytes(p))
		p.turn = 2
		f.Add(boardBytes(p))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		p, ok := bytesBoard(data)
		if !ok {
			return
		}
		got, work := p.farCaptures()
		if work > maxLineWork {
			t.Fatalf("work %d, at most %d: %x", work, maxLineWork, boardBytes(p))
		}
		if capped(work) {
			checkFallback(t, p, got, fmt.Sprintf("%x", boardBytes(p)))
			return
		}
		seen := map[string]bool{}
		for _, m := range got {
			taken := append([]int8{}, m.caps...)
			slices.Sort(taken)
			k := fmt.Sprint(m.path[0], m.path[len(m.path)-1], taken)
			if len(m.caps) != len(got[0].caps) || seen[k] {
				t.Fatalf("lines of two lengths or twice the same: %s", linesText(got))
			}
			seen[k] = true
		}
		budget := 50_000
		var all []move
		for sq := 0; sq < p.vt().n*p.vt().n; sq++ {
			if v := p.b[sq]; v != 0 && side(v) == p.turn {
				all = p.captures(sq, all, &budget)
			}
		}
		if budget < 0 {
			return
		}
		var want []move
		if len(all) > 0 {
			want = same1(p.most(all))
		}
		if g, w := linesText(got), linesText(want); g != w {
			t.Fatalf("%x:\nmoves %s\nplain %s", boardBytes(p), g, w)
		}
	})
}
