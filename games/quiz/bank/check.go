package bank

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

// The second methods: each numbers question is checked from its text by a method apart from the one that made
// it. The maker drops a question that fails; the test runs them over the whole bank.

// checkNumbers checks one question of a numbers kind (others pass). Text[0] and Text[1] must be equal.
func checkNumbers(q Question) error {
	if q.Text[0] != q.Text[1] {
		return fmt.Errorf("%s: the languages differ", q.ID)
	}
	t := q.Text[0]
	subj, right, wrong := t[0], t[1], t[2:]
	switch q.Kind {
	case "sum":
		return checkWith(q.ID, right, wrong, func() (int, error) { return countSum(subj) })
	case "numeral":
		return checkWith(q.ID, right, wrong, func() (int, error) {
			v, ok := readNumeral(subj)
			if !ok {
				return 0, fmt.Errorf("%q is no numeral", subj)
			}
			return v, nil
		})
	case "fraction":
		return checkFractions(q.ID, right, wrong)
	case "prime":
		return checkPrimes(q.ID, right, wrong)
	case "row":
		return checkRow(q.ID, subj, right, wrong)
	}
	return nil
}

// checkWith compares the right answer with the value the method gives, and every wrong one with it too.
func checkWith(id, right string, wrong []string, method func() (int, error)) error {
	v, err := method()
	if err != nil {
		return fmt.Errorf("%s: %v", id, err)
	}
	if right != strconv.Itoa(v) {
		return fmt.Errorf("%s: the right answer %s, the second method %d", id, right, v)
	}
	for _, w := range wrong {
		if w == right {
			return fmt.Errorf("%s: a wrong answer is right", id)
		}
	}
	return nil
}

// countSum reads "a + b" and adds digit by digit with a carry; reads "a × b" and adds a, b times.
func countSum(subj string) (int, error) {
	f := strings.Fields(subj)
	if len(f) != 3 {
		return 0, fmt.Errorf("%q is no sum", subj)
	}
	switch f[1] {
	case "+":
		x, y := f[0], f[2]
		for len(x) < len(y) {
			x = "0" + x
		}
		for len(y) < len(x) {
			y = "0" + y
		}
		out, carry := "", 0
		for i := len(x) - 1; i >= 0; i-- {
			if x[i] < '0' || x[i] > '9' || y[i] < '0' || y[i] > '9' {
				return 0, fmt.Errorf("%q is no sum", subj)
			}
			d := int(x[i]-'0') + int(y[i]-'0') + carry
			out = string(rune('0'+d%10)) + out
			carry = d / 10
		}
		if carry > 0 {
			out = "1" + out
		}
		return strconv.Atoi(out)
	case "×":
		a, err1 := strconv.Atoi(f[0])
		b, err2 := strconv.Atoi(f[2])
		if err1 != nil || err2 != nil || b < 0 || b > 1000 {
			return 0, fmt.Errorf("%q is no product", subj)
		}
		t := 0
		for range b {
			t += a
		}
		return t, nil
	}
	return 0, fmt.Errorf("%q: no sign", subj)
}

// readNumeral reads the old numerals on its own: it adds each sign, and takes away a sign that stands before a
// larger one. It refuses what the writer would not write.
func readNumeral(s string) (int, bool) {
	vals := map[byte]int{'I': 1, 'V': 5, 'X': 10, 'L': 50, 'C': 100, 'D': 500, 'M': 1000}
	t := 0
	for i := 0; i < len(s); i++ {
		v, ok := vals[s[i]]
		if !ok {
			return 0, false
		}
		if i+1 < len(s) && vals[s[i+1]] > v {
			t -= v
		} else {
			t += v
		}
	}
	return t, s != "" && t > 0
}

func parseFrac(s string) (*big.Rat, int, int, error) {
	a, b, ok := strings.Cut(s, "/")
	x, err1 := strconv.Atoi(a)
	y, err2 := strconv.Atoi(b)
	if !ok || err1 != nil || err2 != nil || y <= 0 || x <= 0 {
		return nil, 0, 0, fmt.Errorf("%q is no fraction", s)
	}
	return big.NewRat(int64(x), int64(y)), x, y, nil
}

// checkFractions: the right one is larger than each wrong one, by cross-multiplying and by exact fractions.
func checkFractions(id, right string, wrong []string) error {
	r, ra, rb, err := parseFrac(right)
	if err != nil {
		return fmt.Errorf("%s: %v", id, err)
	}
	for _, w := range wrong {
		f, wa, wb, err := parseFrac(w)
		if err != nil {
			return fmt.Errorf("%s: %v", id, err)
		}
		if !(ra*wb > wa*rb) || r.Cmp(f) <= 0 {
			return fmt.Errorf("%s: %s is not larger than %s", id, right, w)
		}
	}
	return nil
}

// isPrime by trial division (the maker uses a sieve).
func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	for d := 2; d*d <= n; d++ {
		if n%d == 0 {
			return false
		}
	}
	return true
}

// checkPrimes: the right one is a prime and no wrong one is, by trial division and by a sieve.
func checkPrimes(id, right string, wrong []string) error {
	sv := sieve(10000)
	for i, t := range append([]string{right}, wrong...) {
		n, err := strconv.Atoi(t)
		if err != nil || n < 0 || n > 10000 {
			return fmt.Errorf("%s: %q", id, t)
		}
		if isPrime(n) != (i == 0) || sv[n] != (i == 0) {
			return fmt.Errorf("%s: %d", id, n)
		}
	}
	return nil
}

// rowNext tries every row rule of the maker on the shown terms and gives the next term of each rule that fits.
func rowNext(t []int) map[int]bool {
	out := map[int]bool{}
	n := len(t)
	if n < 4 {
		return out
	}
	d := make([]int, n-1)
	for i := range d {
		d[i] = t[i+1] - t[i]
	}
	same := func(xs []int) bool {
		for _, x := range xs {
			if x != xs[0] {
				return false
			}
		}
		return true
	}
	if same(d) { // the same step
		out[t[n-1]+d[0]] = true
	}
	if t[0] != 0 { // the same factor (t[i+1]/t[i] = t[1]/t[0])
		ok := true
		for i := 0; i+1 < n; i++ {
			if t[i+1]*t[0] != t[i]*t[1] {
				ok = false
			}
		}
		if ok && (t[n-1]*t[1])%t[0] == 0 {
			out[t[n-1]*t[1]/t[0]] = true
		}
	}
	dd := make([]int, n-2)
	for i := range dd {
		dd[i] = d[i+1] - d[i]
	}
	if same(dd) { // the step grows by the same
		out[t[n-1]+d[n-2]+dd[0]] = true
	}
	fib := true
	for i := 2; i < n; i++ {
		if t[i] != t[i-1]+t[i-2] {
			fib = false
		}
	}
	if fib { // the sum of the two before
		out[t[n-1]+t[n-2]] = true
	}
	alt := true
	for i := 2; i < len(d); i++ {
		if d[i] != d[i-2] {
			alt = false
		}
	}
	if alt { // two steps in turn
		out[t[n-1]+d[len(d)-2]] = true
	}
	return out
}

// checkRow: exactly one choice, the right one, continues a rule that fits the shown terms.
func checkRow(id, subj, right string, wrong []string) error {
	var t []int
	for _, f := range strings.Split(strings.TrimSuffix(subj, ", …"), ", ") {
		n, err := strconv.Atoi(f)
		if err != nil {
			return fmt.Errorf("%s: %q is no row", id, subj)
		}
		t = append(t, n)
	}
	fits := rowNext(t)
	for i, c := range append([]string{right}, wrong...) {
		n, err := strconv.Atoi(c)
		if err != nil {
			return fmt.Errorf("%s: %q", id, c)
		}
		if fits[n] != (i == 0) {
			return fmt.Errorf("%s: the choice %d", id, n)
		}
	}
	return nil
}
