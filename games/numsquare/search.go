package numsquare

import "math/bits"

// Search counts the answers of a board by plain search, up to limit, for the tests: each empty cell in order
// takes each number its row and column leave; prune(board, i) false after cell i is filled cuts the branch, and
// holds(board) checks a full board. It shares no code with the solver: the tests use it to show that a puzzle
// has exactly one answer, and the games pass their own plain rule checks, not their clues.
func Search(n int, board []int8, prune func(board []int8, i int) bool, holds func(board []int8) bool, limit int) (int, []int8) {
	b := append([]int8(nil), board...)
	rows, cols := make([]uint16, n), make([]uint16, n)
	for i, v := range b {
		if v == 0 {
			continue
		}
		if (rows[i/n]|cols[i%n])&(1<<v) != 0 {
			return 0, nil
		}
		rows[i/n] |= 1 << v
		cols[i%n] |= 1 << v
	}
	count := 0
	var first []int8
	var rec func(i int)
	rec = func(i int) {
		if count >= limit {
			return
		}
		for i < n*n && board[i] != 0 {
			i++
		}
		if i == n*n {
			if holds(b) {
				if count == 0 {
					first = append([]int8(nil), b...)
				}
				count++
			}
			return
		}
		r, c := i/n, i%n
		for v := int8(1); int(v) <= n; v++ {
			if (rows[r]|cols[c])&(1<<v) != 0 {
				continue
			}
			b[i] = v
			rows[r] |= 1 << v
			cols[c] |= 1 << v
			if prune == nil || prune(b, i) {
				rec(i + 1)
			}
			rows[r] &^= 1 << v
			cols[c] &^= 1 << v
		}
		b[i] = 0
	}
	rec(0)
	return count, first
}

// SearchFit counts the answers like Search, but fills the empty cell with the fewest numbers left first: the
// numbers its row and column leave that fits(board, i, v) takes (a plain check of the rules at cell i with the
// numbers already on the board). A cell with none, or a number with no cell left in a line, ends the branch; a
// number with one cell left in a line goes there. For squares whose clues say little until their neighbours are
// filled, where the order of Search takes too long.
func SearchFit(n int, board []int8, fits func(board []int8, i int, v int8) bool, holds func(board []int8) bool, limit int) (int, []int8) {
	b := append([]int8(nil), board...)
	rows, cols := make([]uint16, n), make([]uint16, n)
	for i, v := range b {
		if v == 0 {
			continue
		}
		if (rows[i/n]|cols[i%n])&(1<<v) != 0 {
			return 0, nil
		}
		rows[i/n] |= 1 << v
		cols[i%n] |= 1 << v
	}
	count := 0
	var first []int8
	var rec func()
	try := func(i int, v int8) {
		r, c := i/n, i%n
		b[i] = v
		rows[r] |= 1 << v
		cols[c] |= 1 << v
		rec()
		rows[r] &^= 1 << v
		cols[c] &^= 1 << v
		b[i] = 0
	}
	rec = func() {
		if count >= limit {
			return
		}
		cand := make([]uint16, n*n)
		best, bestK := -1, n+1
		for i, v := range b {
			if v != 0 {
				continue
			}
			for x := int8(1); int(x) <= n; x++ {
				if (rows[i/n]|cols[i%n])&(1<<x) == 0 && fits(b, i, x) {
					cand[i] |= 1 << x
				}
			}
			if k := bits.OnesCount16(cand[i]); k < bestK {
				best, bestK = i, k
				if k == 0 {
					return
				}
			}
		}
		if best < 0 {
			if holds(b) {
				if count == 0 {
					first = append([]int8(nil), b...)
				}
				count++
			}
			return
		}
		if bestK > 1 {
			for line := 0; line < 2*n; line++ {
				k, col := line%n, line >= n
				have := rows[k]
				if col {
					have = cols[k]
				}
				for x := int8(1); int(x) <= n; x++ {
					if have&(1<<x) != 0 {
						continue
					}
					places, at := 0, -1
					for d := 0; d < n; d++ {
						i := k*n + d
						if col {
							i = d*n + k
						}
						if b[i] == 0 && cand[i]&(1<<x) != 0 {
							places, at = places+1, i
						}
					}
					if places == 0 {
						return
					}
					if places == 1 {
						try(at, x)
						return
					}
				}
			}
		}
		for x := int8(1); int(x) <= n; x++ {
			if cand[best]&(1<<x) != 0 {
				try(best, x)
			}
		}
	}
	rec()
	return count, first
}
