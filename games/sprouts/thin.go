package sprouts

import "slices"

// Thinning: from a hand's raw line to the chain the judge decides on.
//
//  1. The first raw point is caught by the nearest dot with a free end within Catch (else the nearest dot
//     within Catch), the last one too (else the line is refused). The raw points near the start dot at the
//     beginning, and near the end dot at the end, go: the hand is unsure there. The line runs straight from
//     the dot to the first point outside. Near is first DotR + Line (the hand's own way round a corner close
//     to the dot stays), then Unsure, for a hand that starts off the dot or hooks as it lifts: lift takes the
//     first of the four that the judge accepts (trims); when it takes none, the last one's sentence (both at
//     Unsure). (Unsure, not Catch: with Catch, one line of the maker in nine bent within it, and the
//     straightened hand's copy crossed or came too close in a narrow place.)
//  2. Resampling: walking the rest, a raw point is kept when it lies at least Step from the last kept point.
//     A step longer than 2·Step is cut into equal parts (rounded to the grid), each from Step-1.5 to 2·Step+1.5
//     long. Near the end dot, kept points closer than Step to it go again, and the last step reaches the dot.
//  3. More than MaxPts points: refused, the line is too long.
//
// The kept chain is all the judge sees, and it is what stays on the paper: a thinned line that the judge
// accepts crosses nothing because the judge tested exactly that chain (judge.go), never the raw line.

// MaxRaw and MaxPiece bound one hand's line: its raw points, and the points of one piece sent while drawing.
const (
	MaxRaw    = 3000
	MaxPiece  = 40
	MaxPieces = 300
)

// catch: the nearest dot with a free end within Catch of q (the first of equals), else the nearest dot within
// Catch, or -1.
func (p *pos) catch(q pt) int {
	best, bd, full, fd := -1, int64(Catch*Catch)+1, -1, int64(Catch*Catch)+1
	for i, d := range p.dots {
		e := dist2(q, d)
		if p.free(i) > 0 && e < bd {
			best, bd = i, e
		}
		if e < fd {
			full, fd = i, e
		}
	}
	if best < 0 {
		return full
	}
	return best
}

// shape thins raw into a line, or gives the refusal: the raw points within ra of the start dot at the
// beginning go, and within rb of the end dot at the end.
func (p *pos) shape(raw []pt, ra, rb int64) (line, string) {
	if len(raw) == 0 {
		return line{}, rShort
	}
	if len(raw) > MaxRaw {
		return line{}, rLong
	}
	a, b := p.catch(raw[0]), p.catch(raw[len(raw)-1])
	if a < 0 {
		return line{}, rStart
	}
	if b < 0 {
		return line{}, rEnd
	}
	if r := p.room(a, b); r != "" {
		return line{}, r
	}
	A, B := p.dots[a], p.dots[b]
	i0, i1 := 0, len(raw)-1
	for i0 < len(raw) && dist2(raw[i0], A) < ra*ra {
		i0++
	}
	for i1 >= 0 && dist2(raw[i1], B) < rb*rb {
		i1--
	}
	if i0 > i1 {
		return line{}, rShort
	}
	seq := make([]pt, 0, i1-i0+3)
	seq = append(seq, A)
	seq = append(seq, raw[i0:i1+1]...)
	seq = append(seq, B)
	P := resample(seq)
	if len(P) > MaxPts {
		return line{}, rLong
	}
	return line{P: P, A: a, B: b}, ""
}

// resample lays seq out again in steps of Step to 2·Step (see the top of the file). It keeps seq's first and
// last point.
func resample(seq []pt) []pt {
	out := []pt{seq[0]}
	push := func(q pt) {
		last := out[len(out)-1]
		l2 := dist2(last, q)
		if l2 > 4*Step*Step {
			k := int64(2)
			for (2*Step*k)*(2*Step*k) < l2 {
				k++
			}
			v := q.sub(last)
			for i := int64(1); i < k; i++ {
				out = append(out, pt{last.X + int(divRound(int64(v.X)*i, k)), last.Y + int(divRound(int64(v.Y)*i, k))})
			}
		}
		out = append(out, q)
	}
	for _, q := range seq[1 : len(seq)-1] {
		if dist2(out[len(out)-1], q) >= Step*Step {
			push(q)
			if len(out) > MaxPts {
				return out
			}
		}
	}
	end := seq[len(seq)-1]
	for len(out) > 1 && dist2(out[len(out)-1], end) < Step*Step {
		out = out[:len(out)-1]
	}
	push(end)
	return out
}

// trims: the near radii at the start and the end dot that lift tries, in turn (see the top of the file).
func trims(ds Dists) [4][2]int64 {
	n := DotR + ds.Line
	return [4][2]int64{{n, n}, {n, Unsure}, {Unsure, n}, {Unsure, Unsure}}
}

// lift: the line of a hand, judged; with the spots where its new dot may sit. The first trim the judge accepts
// wins; when none does, the refusal is the last trim's (both ends at Unsure, as before the trims), with its chain.
func (p *pos) lift(raw []pt, ds Dists) (line, []int, string) {
	var last line // the last trim tried, and why the judge refused it
	why := ""
	for _, tr := range trims(ds) {
		l, r := p.shape(raw, tr[0], tr[1])
		switch r {
		case "":
		case rStart, rEnd, rFull, rLoop:
			return l, nil, r // the same for every trim
		default:
			last, why = l, r
			continue
		}
		if why != "" && slices.Equal(l.P, last.P) {
			continue // the same chain as the trim before: the same answer
		}
		if r = p.judge(&l, ds); r == "" {
			if sp := p.spots(&l, ds); len(sp) > 0 {
				return l, sp, ""
			}
			r = rNoSpot
		}
		last, why = l, r
	}
	return last, nil, why
}
