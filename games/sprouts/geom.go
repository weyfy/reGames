package sprouts

// Whole-number plane geometry. Every decision of the judge, the regions and the line maker is made here with
// int64 products of grid numbers (at most 4·10^15, far inside int64): no float anywhere.

type pt struct{ X, Y int }

func (a pt) sub(b pt) pt { return pt{a.X - b.X, a.Y - b.Y} }
func (a pt) add(b pt) pt { return pt{a.X + b.X, a.Y + b.Y} }

func cross(a, b pt) int64 { return int64(a.X)*int64(b.Y) - int64(a.Y)*int64(b.X) }
func dot(a, b pt) int64   { return int64(a.X)*int64(b.X) + int64(a.Y)*int64(b.Y) }
func len2(a pt) int64     { return dot(a, a) }
func dist2(a, b pt) int64 { return len2(a.sub(b)) }

// orient: the side of c from the line a→b: 1 left, -1 right, 0 on it.
func orient(a, b, c pt) int {
	v := cross(b.sub(a), c.sub(a))
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}

// within: c lies on the segment ab (ends included); c is on the line ab already.
func within(a, b, c pt) bool {
	return min(a.X, b.X) <= c.X && c.X <= max(a.X, b.X) && min(a.Y, b.Y) <= c.Y && c.Y <= max(a.Y, b.Y)
}

// meets: the closed segments ab and cd have a point in common.
func meets(a, b, c, d pt) bool {
	o1, o2, o3, o4 := orient(a, b, c), orient(a, b, d), orient(c, d, a), orient(c, d, b)
	if o1*o2 < 0 && o3*o4 < 0 {
		return true
	}
	return o1 == 0 && within(a, b, c) || o2 == 0 && within(a, b, d) || o3 == 0 && within(c, d, a) || o4 == 0 && within(c, d, b)
}

// farPS: the distance of p from the segment ab is at least √r2.
func farPS(p, a, b pt, r2 int64) bool {
	ab, ap := b.sub(a), p.sub(a)
	t, l := dot(ap, ab), len2(ab)
	switch {
	case l == 0 || t <= 0:
		return len2(ap) >= r2
	case t >= l:
		return dist2(p, b) >= r2
	}
	c := cross(ab, ap)
	// c²/l ≥ r2, with c² up to 4·10^12·... kept exact: compare c·c ≥ r2·l, both below 2^62 on this grid.
	return c*c >= r2*l
}

// farSS: the segments ab and cd keep a distance of at least √r2 (r2 > 0).
func farSS(a, b, c, d pt, r2 int64) bool {
	return !meets(a, b, c, d) && farPS(a, c, d, r2) && farPS(b, c, d, r2) && farPS(c, a, b, r2) && farPS(d, a, b, r2)
}

// wide: the angle between the directions u and w (from one point) is at least the angle whose sine squared is
// num/1000 (an angle below 90°).
func wide(u, w pt, num int64) bool {
	if dot(u, w) <= 0 {
		return true
	}
	c := cross(u, w)
	return c*c*1000 >= num*len2(u)*len2(w)
}

// box is a bounding box, grown by a margin for the quick test of two segments.
type box struct{ x0, y0, x1, y1 int }

func segBox(a, b pt, m int) box {
	return box{min(a.X, b.X) - m, min(a.Y, b.Y) - m, max(a.X, b.X) + m, max(a.Y, b.Y) + m}
}

func (b box) hits(o box) bool { return b.x0 <= o.x1 && o.x0 <= b.x1 && b.y0 <= o.y1 && o.y0 <= b.y1 }

// half: 0 for a direction in the upper half plane (y < 0 on the screen counts as up: any fixed choice works),
// 1 for the lower; with cross it orders directions around a point by angle.
func half(v pt) int {
	if v.Y < 0 || v.Y == 0 && v.X > 0 {
		return 0
	}
	return 1
}

// angLess orders the directions u, w around a point by their angle: one full turn, the same everywhere (the
// regions walk the dots' lines in this order).
func angLess(u, w pt) bool {
	hu, hw := half(u), half(w)
	if hu != hw {
		return hu < hw
	}
	return cross(u, w) < 0
}

// isqrt: the whole square root (floor) of n ≥ 0.
func isqrt(n int64) int64 {
	if n <= 0 {
		return 0
	}
	x := int64(1) << ((bitLen(uint64(n)) + 1) / 2)
	for {
		y := (x + n/x) / 2
		if y >= x {
			return x
		}
		x = y
	}
}

func bitLen(n uint64) int {
	b := 0
	for n > 0 {
		n >>= 1
		b++
	}
	return b
}

// divRound: a/b rounded to the nearest whole number, halves away from zero (b > 0).
func divRound(a, b int64) int64 {
	if a >= 0 {
		return (a + b/2) / b
	}
	return -((-a + b/2) / b)
}
