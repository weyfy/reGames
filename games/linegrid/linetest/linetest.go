// Package linetest checks a line puzzle's hint sentence against the board, for the tests of hedge, beads and
// railway: the shared sentences here (games/linegrid/solver.go), each game's own in its tests. It reads the
// sentence, not the solver's step: what the sentence says must hold on the board as it stands.
package linetest

import (
	"regexp"
	"strconv"
	"strings"

	"gamespaper/games/linegrid"
	"gamespaper/games/numsquare"
)

// Count is a game's plain search (no code shared with the solver): the answers that keep every piece fixed
// marks line or cross where it is not open, up to limit.
type Count func(fixed []int8, limit int) int

// Checker reads the shared sentences of one game.
type Checker struct {
	g                                     *linegrid.Grid
	full, only, dead, must, loop, f, done *regexp.Regexp
}

// New: the checker for the grid's words.
func New(g *linegrid.Grid) *Checker {
	w, nn := regexp.QuoteMeta(g.Word), regexp.QuoteMeta(g.Noun)
	cw := regexp.QuoteMeta(linegrid.Cap(g.Word))
	end := `(left|right|top|bottom)`
	return &Checker{g: g,
		full: regexp.MustCompile(`^The ` + nn + ` at its ` + end + ` end already has two pieces of ` + w + `, so this piece stays empty\.$`),
		only: regexp.MustCompile(`^The ` + w + ` that ends at its ` + end + ` end has no other way to go on, so this piece is ` + w + `\.$`),
		dead: regexp.MustCompile(`^The ` + nn + ` at its ` + end + ` end has no other way left, and the ` + w + ` can not stop there\. So this piece stays empty\.$`),
		must: regexp.MustCompile(`^The ` + w + ` has to pass (.+ in row (\d+), column (\d+)), and only two ways are left there\. So this piece is ` + w + `\.$`),
		loop: regexp.MustCompile(`^` + cw + ` here would (close a loop|connect the gates) while (.+)\. So this piece stays empty\.$`),
		done: regexp.MustCompile(`^The ` + w + ` (is already one closed loop|already connects the gates), so this piece stays empty\.$`),
		f: regexp.MustCompile(`^Try (` + w + ` on this piece|this piece empty)(|, and 1 more mark follows|, and (\d+) more marks follow)\. ([A-Z].+)\. So it (stays empty|is ` +
			w + `)\.$`),
	}
}

// Check: a shared sentence for mark m on piece e, against the marks before the hint. known: the sentence is one
// of the shared kinds; err: what does not hold (empty when it all holds). must: the game's Must words for a
// point. A loop or what-if sentence holds when the plain search finds no answer with the other mark on e.
func (c *Checker) Check(before []int8, e int, m int8, why string, must func(p int) string, count Count) (known bool, err string) {
	g := c.g
	lines, opens := func(p int) int { return countOf(g, before, p, linegrid.Line) }, func(p int) int { return countOf(g, before, p, linegrid.Open) }
	at := func(word string) int {
		for _, p := range g.Ends[e] {
			if g.EndWord(e, p) == word {
				return p
			}
		}
		return -1
	}
	other := linegrid.Line
	if m == linegrid.Line {
		other = linegrid.Cross
	}
	none := func() string {
		fixed := append([]int8(nil), before...)
		fixed[e] = other
		if count(fixed, 1) != 0 {
			return "the other mark still has an answer"
		}
		return ""
	}
	if before[e] != linegrid.Open {
		return true, "the piece was not open"
	}
	if long := Long(why); long != "" {
		return true, "a sentence of more than 20 words: " + long
	}
	switch {
	case c.full.MatchString(why):
		p := at(c.full.FindStringSubmatch(why)[1])
		if p < 0 || lines(p) != 2 || m != linegrid.Cross {
			return true, "the end has not two pieces"
		}
	case c.only.MatchString(why):
		p := at(c.only.FindStringSubmatch(why)[1])
		if p < 0 || lines(p) != 1 || opens(p) != 1 || m != linegrid.Line {
			return true, "the end has another way"
		}
	case c.dead.MatchString(why):
		p := at(c.dead.FindStringSubmatch(why)[1])
		if p < 0 || lines(p) != 0 || opens(p) != 1 || m != linegrid.Cross {
			return true, "the end has another way or a line"
		}
	case c.must.MatchString(why):
		s := c.must.FindStringSubmatch(why)
		r, _ := strconv.Atoi(s[2])
		col, _ := strconv.Atoi(s[3])
		p := (r-1)*g.C + col - 1
		if p < 0 || p >= g.R*g.C || g.Ends[e][0] != p && g.Ends[e][1] != p || must(p) != s[1] ||
			lines(p)+opens(p) != 2 || m != linegrid.Line {
			return true, "the point is not a must with two ways"
		}
	case c.done.MatchString(why):
		if m != linegrid.Cross || !g.OneLoop(before) {
			return true, "the line is not one closed loop"
		}
		return true, none()
	case c.loop.MatchString(why):
		if m != linegrid.Cross {
			return true, "a loop step that draws"
		}
		// The piece joins the two ends of one path.
		fixed := append([]int8(nil), before...)
		fixed[e] = linegrid.Line
		sh := g.ShapeOf(fixed)
		on := false
		for _, f := range sh.Loop {
			on = on || f == e
		}
		if !on {
			return true, "the piece closes no loop"
		}
		return true, none()
	case c.f.MatchString(why):
		s := c.f.FindStringSubmatch(why)
		tried, so := g.Word+" on this piece", "stays empty"
		if m == linegrid.Line {
			tried, so = "this piece empty", "is "+g.Word
		}
		d := 0
		if s[3] != "" {
			d, _ = strconv.Atoi(s[3])
		}
		if s[1] != tried || s[5] != so || d > numsquare.MaxDepth {
			return true, "the what-if tries the wrong mark"
		}
		return true, none()
	default:
		return false, ""
	}
	return true, ""
}

// Long: the first sentence of a hint with more than 20 words, or "".
func Long(why string) string {
	for _, s := range strings.Split(why, ". ") {
		if len(strings.Fields(s)) > 20 {
			return s
		}
	}
	return ""
}

func countOf(g *linegrid.Grid, marks []int8, p int, m int8) int {
	k := 0
	for _, e := range g.At[p] {
		if marks[e] == m {
			k++
		}
	}
	return k
}

// Walk counts the answers by plain search, up to limit: closed lines on an r by c grid of points. It walks the
// points in reading order and decides, at each point, the piece to its right and the piece below it: a point
// ends with no piece of line or with two. gates: points with one more piece, to the outside; the two are joined
// there, so the line through them is a loop too. A closed loop must hold every piece drawn so far, and no piece
// may follow it. check(i, on): the game's check once point i is done (on: line per piece, linegrid numbering);
// key(i, on): what of the pieces drawn so far the game's later checks still read. Two ways to reach the same
// point with the same frontier (the pieces that cross from done points to the rest, and how they join), the
// same key and the same closed state have the same number of ways to finish, so it counts that once. It shares
// no code with the solver, only the grid's numbering of pieces.
func Walk(r, c int, fixed []int8, gates []int, limit int, check func(i int, on []bool) bool, key func(i int, on []bool) string) int {
	across := func(y, x int) int { return y*(c-1) + x }
	down := func(y, x int) int { return r*(c-1) + y*c + x }
	on := make([]bool, r*(c-1)+(r-1)*c)
	parent := make([]int, r*c)
	pieces := make([]int, r*c) // per group root: its pieces
	for i := range parent {
		parent[i] = i
	}
	root := func(p int) int {
		for parent[p] != p {
			p = parent[p]
		}
		return p
	}
	extra := make([]int, r*c)
	total := 0
	if len(gates) == 2 {
		extra[gates[0]]++
		extra[gates[1]]++
		parent[gates[0]] = gates[1]
		pieces[gates[1]], total = 1, 1 // the way round outside counts as one piece
	}
	closed := false
	memo := map[string]int{}
	var rec func(i int) int
	rec = func(i int) int {
		if i == r*c {
			if closed {
				return 1
			}
			return 0
		}
		// The key: the point, closed, the frontier with the groups of its pieces, the open gates' groups, the
		// game's part.
		var b strings.Builder
		b.WriteString(strconv.Itoa(i))
		if closed {
			b.WriteString("c")
		}
		label := map[int]int{}
		lab := func(p int) {
			x, ok := label[root(p)]
			if !ok {
				x = len(label)
				label[root(p)] = x
			}
			b.WriteString("," + strconv.Itoa(x))
		}
		for j := max(0, i-c); j < i; j++ {
			if y := j / c; y < r-1 && on[down(y, j%c)] {
				lab(j)
			} else {
				b.WriteString(",.")
			}
		}
		if i%c > 0 && on[across(i/c, i%c-1)] {
			lab(i)
		}
		for _, p := range gates {
			if p >= i {
				b.WriteString(";g")
				lab(p)
			}
		}
		b.WriteString("|" + key(i, on))
		k := b.String()
		if v, ok := memo[k]; ok {
			return v
		}
		y, x := i/c, i%c
		in := extra[i]
		if x > 0 && on[across(y, x-1)] {
			in++
		}
		if y > 0 && on[down(y-1, x)] {
			in++
		}
		var choices [][2]bool
		switch in {
		case 2:
			choices = [][2]bool{{false, false}}
		case 1:
			choices = [][2]bool{{true, false}, {false, true}}
		case 0:
			choices = [][2]bool{{false, false}, {true, true}}
		}
		sum := 0
		for _, ch := range choices {
			if sum >= limit {
				break
			}
			right, below := ch[0], ch[1]
			if right && x == c-1 || below && y == r-1 || closed && (right || below) {
				continue
			}
			ok := true
			var added []int
			for kk, want := range []bool{right, below} {
				if kk == 0 && x == c-1 || kk == 1 && y == r-1 {
					continue
				}
				e := across(y, x)
				if kk == 1 {
					e = down(y, x)
				}
				if want && fixed[e] == linegrid.Cross || !want && fixed[e] == linegrid.Line {
					ok = false
				}
				if want {
					added = append(added, e)
				}
			}
			if !ok {
				continue
			}
			type undo struct {
				merged         bool
				a, b, piecesOf int
			}
			var undos []undo
			wasClosed := closed
			for _, e := range added {
				on[e] = true
				total++
				a, bb := e/(c-1)*c+e%(c-1), e/(c-1)*c+e%(c-1)+1
				if e >= r*(c-1) {
					a, bb = e-r*(c-1), e-r*(c-1)+c
				}
				ra, rb := root(a), root(bb)
				if ra == rb {
					undos = append(undos, undo{false, ra, ra, pieces[ra]})
					pieces[ra]++
					if pieces[ra] != total {
						ok = false // the loop leaves other line outside
					}
					closed = true
				} else {
					undos = append(undos, undo{true, ra, rb, pieces[rb]})
					parent[ra] = rb
					pieces[rb] += pieces[ra] + 1
				}
			}
			if ok && check(i, on) {
				sum += rec(i + 1)
			}
			for kk := len(undos) - 1; kk >= 0; kk-- {
				u := undos[kk]
				if u.merged {
					parent[u.a] = u.a
				}
				pieces[u.b] = u.piecesOf
			}
			for _, e := range added {
				on[e] = false
				total--
			}
			closed = wasClosed
		}
		sum = min(sum, limit)
		memo[k] = sum
		return sum
	}
	return rec(0)
}
