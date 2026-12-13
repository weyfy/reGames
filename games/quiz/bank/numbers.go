package bank

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"gamespaper/games/quiz"
)

// perLevel is the number of questions of a numbers kind on each level.
const perLevel = 40

// numbersKind draws perLevel questions on each level from the seed of the kind and level. one makes a question
// from the draw g, or says no (a value used before); every question must then pass its second method (check.go).
func numbersKind(rep *Report, kind string, one func(level int, g *gen) (subject, right string, wrong []string, ok bool)) []Question {
	k, _ := quiz.KindOf(kind)
	forChild := k.Child != ""
	var out []Question
	for level := 1; level <= 3; level++ {
		g := newGen(fmt.Sprintf("quiz:%s:%d", kind, level))
		used := map[string]bool{}
		for i, tries := 1, 0; i <= perLevel; tries++ {
			if tries > 100000 {
				panic(kind + ": the draw runs dry")
			}
			subj, right, wrong, ok := one(level, g)
			key := valueKey(kind, subj, right, wrong)
			if !ok || used[key] {
				continue
			}
			rep.add(kind, countFacts, 1)
			if len(wrong) < 3 {
				rep.add(kind, dropWrong, 1)
				continue
			}
			used[key] = true
			id := fmt.Sprintf("%s:%d:%02d", kind, level, i)
			q := question(id, kind, id, 0, both(subj), both(right), [][2]string{both(wrong[0]), both(wrong[1]), both(wrong[2])})
			q.Level, q.Child = level, level == 1 && forChild // the first level is the children's too
			if err := checkNumbers(q); err != nil {
				rep.add(kind, dropSecond, 1)
				continue
			}
			if !accept(rep, q) {
				continue
			}
			rep.add(kind, countKept, 1)
			out = append(out, q)
			i++
		}
	}
	return out
}

// valueKey is what may come only once in a level: the right number (sum, numeral, prime), the row shown, or the
// set of four fractions (a level of small fractions has fewer largest ones than questions).
func valueKey(kind, subject, right string, wrong []string) string {
	switch kind {
	case "row":
		return subject
	case "fraction":
		c := append([]string{right}, wrong...)
		sort.Strings(c)
		return strings.Join(c, " ")
	}
	return right
}

// draw3 takes three numbers from cands (which hold no right answer): the first n in an order drawn by g.
func draw3(g *gen, cands []int, n int) []string {
	seen := map[int]bool{}
	var c []int
	for _, x := range cands {
		if !seen[x] {
			seen[x] = true
			c = append(c, x)
		}
	}
	if len(c) > n {
		c = c[:n]
	}
	g.shuffle(len(c), func(i, j int) { c[i], c[j] = c[j], c[i] })
	var out []string
	for _, x := range c {
		if len(out) == 3 {
			break
		}
		out = append(out, strconv.Itoa(x))
	}
	return out
}

// ---------------------------------------------------------------------------------------------- sum and product

func (s *snap) sums(rep *Report) []Question {
	return numbersKind(rep, "sum", func(level int, g *gen) (string, string, []string, bool) {
		var a, b int
		switch level {
		case 1:
			a, b = g.between(12, 89), g.between(12, 89)
		case 2:
			a, b = g.between(12, 99), g.between(3, 9)
		default:
			a, b = g.between(13, 99), g.between(13, 99)
		}
		if a%10 == 0 || b%10 == 0 {
			return "", "", nil, false
		}
		var v int
		var subj string
		var cands []int
		if level == 1 {
			v, subj = a+b, fmt.Sprintf("%d + %d", a, b)
			cands = []int{v + 1, v - 1, v + 10, v - 10}
		} else {
			v, subj = a*b, fmt.Sprintf("%d × %d", a, b)
			cands = []int{(a + 1) * b, (a - 1) * b, a * (b + 1), a * (b - 1), v + 10, v - 10}
		}
		var ok []int
		for _, c := range cands {
			if c > 0 && c != v {
				ok = append(ok, c)
			}
		}
		return subj, strconv.Itoa(v), draw3(g, ok, len(ok)), true
	})
}

// ---------------------------------------------------------------------------------------------- numerals

var numeralSigns = []struct {
	v int
	s string
}{{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"}, {100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"},
	{10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"}}

// writeNumeral writes n (1 to 3999) in the old numerals: the largest sign first, as often as it fits.
func writeNumeral(n int) string {
	var b strings.Builder
	for _, x := range numeralSigns {
		for n >= x.v {
			b.WriteString(x.s)
			n -= x.v
		}
	}
	return b.String()
}

var numeralSpan = [4][2]int{{}, {1, 40}, {41, 400}, {401, 3999}}

func (s *snap) numerals(rep *Report) []Question {
	return numbersKind(rep, "numeral", func(level int, g *gen) (string, string, []string, bool) {
		lo, hi := numeralSpan[level][0], numeralSpan[level][1]
		n := g.between(lo, hi)
		w := writeNumeral(n)
		var cands []int
		// read with two neighbouring signs swapped
		for j := 0; j+1 < len(w); j++ {
			t := w[:j] + w[j+1:j+2] + w[j:j+1] + w[j+2:]
			if t != w {
				if v, ok := readNumeral(t); ok {
					cands = append(cands, v)
				}
			}
		}
		// one step of a sign off; a step as large as the level's numbers is not offered
		for _, d := range []int{1, 5, 10, 50, 100, 500} {
			if 2*d <= hi {
				cands = append(cands, n+d, n-d)
			}
		}
		var ok []int
		for _, c := range cands {
			if c != n && c > lo/2 && c <= 2*hi && c > 0 {
				ok = append(ok, c)
			}
		}
		return w, strconv.Itoa(n), draw3(g, ok, len(ok)), true
	})
}

// ---------------------------------------------------------------------------------------------- fractions

type frac struct{ a, b int }

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// fracDen is the largest denominator per level.
var fracDen = [4]int{0, 6, 10, 12}

func (s *snap) fractions(rep *Report) []Question {
	return numbersKind(rep, "fraction", func(level int, g *gen) (string, string, []string, bool) {
		var pool []frac
		for b := 2; b <= fracDen[level]; b++ {
			for a := 1; a < b; a++ {
				if gcd(a, b) == 1 {
					pool = append(pool, frac{a, b})
				}
			}
		}
		r := pool[g.intn(len(pool))]
		var smaller []frac
		for _, f := range pool {
			if f.a*r.b < r.a*f.b {
				smaller = append(smaller, f)
			}
		}
		// the nearest below the largest first
		sort.Slice(smaller, func(i, j int) bool {
			x, y := smaller[i], smaller[j]
			if x.a*y.b != y.a*x.b {
				return x.a*y.b > y.a*x.b
			}
			return x.b < y.b
		})
		if len(smaller) < 3 {
			return "", "", nil, false
		}
		if len(smaller) > 6 {
			smaller = smaller[:6]
		}
		g.shuffle(len(smaller), func(i, j int) { smaller[i], smaller[j] = smaller[j], smaller[i] })
		wrong := smaller[:3]
		sort.Slice(wrong, func(i, j int) bool { return wrong[i].a*wrong[j].b < wrong[j].a*wrong[i].b })
		var ws []string
		for _, f := range wrong {
			ws = append(ws, fmt.Sprintf("%d/%d", f.a, f.b))
		}
		// the subject is empty: the prompt asks, the four choices are the fractions; the key holds all four
		return "", fmt.Sprintf("%d/%d", r.a, r.b), ws, true
	})
}

// ---------------------------------------------------------------------------------------------- primes

// sieve marks the primes up to n (Eratosthenes).
func sieve(n int) []bool {
	p := make([]bool, n+1)
	for i := 2; i <= n; i++ {
		p[i] = true
	}
	for i := 2; i*i <= n; i++ {
		if p[i] {
			for j := i * i; j <= n; j += i {
				p[j] = false
			}
		}
	}
	return p
}

var primeSpan = [4][2]int{{}, {2, 173}, {100, 400}, {400, 1000}}

func (s *snap) primes(rep *Report) []Question {
	isP := sieve(1100)
	return numbersKind(rep, "prime", func(level int, g *gen) (string, string, []string, bool) {
		lo, hi := primeSpan[level][0], primeSpan[level][1]
		p := g.between(lo, hi)
		if !isP[p] {
			return "", "", nil, false
		}
		clo := max(lo, 4)
		var cands []int
		for c := clo; c <= hi; c++ {
			if isP[c] || c%2 == 0 || level > 1 && c%5 == 0 {
				continue
			}
			cands = append(cands, c)
		}
		sort.SliceStable(cands, func(i, j int) bool {
			di, dj := abs(cands[i]-p), abs(cands[j]-p)
			if di != dj {
				return di < dj
			}
			return cands[i] < cands[j]
		})
		return "", strconv.Itoa(p), draw3(g, cands, 6), true
	})
}

// ---------------------------------------------------------------------------------------------- rows

// rowShown is how many terms a row shows.
const rowShown = 5

func (s *snap) rows(rep *Report) []Question {
	return numbersKind(rep, "row", func(level int, g *gen) (string, string, []string, bool) {
		t := make([]int, rowShown+1)
		switch {
		case level == 1: // arithmetic, up
			t[0] = g.between(1, 20)
			d := g.between(2, 9)
			for i := 1; i <= rowShown; i++ {
				t[i] = t[i-1] + d
			}
		case level == 2 && g.intn(2) == 0: // arithmetic, down
			t[0] = g.between(50, 99)
			d := g.between(3, 9)
			for i := 1; i <= rowShown; i++ {
				t[i] = t[i-1] - d
			}
		case level == 2: // geometric
			t[0] = g.between(1, 6)
			r := g.between(2, 3)
			for i := 1; i <= rowShown; i++ {
				t[i] = t[i-1] * r
			}
		default:
			switch g.intn(3) {
			case 0: // the steps grow by the same each time
				t[0] = g.between(1, 15)
				d, c := g.between(1, 5), g.between(2, 4)
				for i := 1; i <= rowShown; i++ {
					t[i] = t[i-1] + d + (i-1)*c
				}
			case 1: // each the sum of the two before
				t[0], t[1] = g.between(1, 9), g.between(2, 12)
				for i := 2; i <= rowShown; i++ {
					t[i] = t[i-1] + t[i-2]
				}
			default: // up one step, down another
				t[0] = g.between(5, 30)
				p := g.between(5, 15)
				q := g.between(1, p-2)
				for i := 1; i <= rowShown; i++ {
					if i%2 == 1 {
						t[i] = t[i-1] + p
					} else {
						t[i] = t[i-1] - q
					}
				}
			}
		}
		shown, next := t[:rowShown], t[rowShown]
		if next <= 0 || next > 9999 {
			return "", "", nil, false
		}
		for _, x := range shown {
			if x <= 0 {
				return "", "", nil, false
			}
		}
		fits := rowNext(shown)
		last, firstD := shown[4]-shown[3], shown[1]-shown[0]
		var cands []int
		for _, c := range []int{shown[4] + last, shown[4] + firstD, next + 1, next - 1, next + 2, next - 2,
			next + last} {
			if c > 0 && c != next && !fits[c] && !slices.Contains(shown, c) {
				cands = append(cands, c)
			}
		}
		var ws []string
		for _, x := range shown {
			ws = append(ws, strconv.Itoa(x))
		}
		return strings.Join(ws, ", ") + ", …", strconv.Itoa(next), draw3(g, cands, len(cands)), true
	})
}
