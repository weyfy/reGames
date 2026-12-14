package gamebook

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// The engine: a reader's state (the things in the pack, the flags, the counts) and the steps from passage to
// passage. Arrival effects run in order, each on the state the one before it left; the text and the choices are
// tested on the state after them; a choice's effects run when it is taken, before the next passage. A clamped
// count stays in its range; any other fault (a count out of range, a full pack, a thing taken twice, a thing
// dropped that is not there) refuses the step. The build's checks walk the same steps and name each fault.

type state struct {
	things []bool // by the book's Things
	flags  []bool // by the book's flags without repeats
	counts []int  // by the book's Counts
}

func (b *Book) startState() state {
	s := state{things: make([]bool, len(b.Things)), flags: make([]bool, b.nflags), counts: make([]int, len(b.Counts))}
	for i, c := range b.Counts {
		s.counts[i] = c.Start
	}
	return s
}

func (s state) clone() state {
	return state{things: append([]bool(nil), s.things...), flags: append([]bool(nil), s.flags...),
		counts: append([]int(nil), s.counts...)}
}

// key: the state as a string, for maps.
func (s state) key() string {
	var sb strings.Builder
	bit := func(x bool) byte {
		if x {
			return '1'
		}
		return '0'
	}
	for _, x := range s.things {
		sb.WriteByte(bit(x))
	}
	sb.WriteByte('|')
	for _, x := range s.flags {
		sb.WriteByte(bit(x))
	}
	for _, c := range s.counts {
		sb.WriteByte('|')
		sb.WriteString(strconv.Itoa(c))
	}
	return sb.String()
}

func (b *Book) held(s state) int {
	n := 0
	for _, x := range s.things {
		if x {
			n++
		}
	}
	return n
}

// holds: every part of the condition is true in s.
func (b *Book) holds(cond []Cond, s state) bool {
	for _, c := range cond {
		switch c.Kind {
		case "has", "lacks":
			i, ok := b.thingAt[c.ID]
			in := ok && s.things[i]
			if in != (c.Kind == "has") {
				return false
			}
		case "flag", "no":
			i, ok := b.flagAt[c.ID]
			on := ok && s.flags[i]
			if on != (c.Kind == "flag") {
				return false
			}
		default:
			i, ok := b.countAt[c.ID]
			if !ok {
				continue
			}
			v := s.counts[i]
			if (c.Kind == "<=" && !(v <= c.N)) || (c.Kind == ">=" && !(v >= c.N)) || (c.Kind == "==" && v != c.N) {
				return false
			}
		}
	}
	return true
}

// apply runs the effects on a copy of s. Each fault is told to fault (where names the line) and the step goes
// on as the checks read it: a take adds the thing, a drop takes it away, a count out of range is held at its
// edge. The engine refuses a step with a fault (step); the checks name every fault of every way.
func (b *Book) apply(fx []Effect, s state, where string, fault func(string)) state {
	if len(fx) == 0 {
		return s
	}
	s = s.clone()
	for _, f := range fx {
		switch f.Kind {
		case "take":
			i, ok := b.thingAt[f.ID]
			if !ok {
				continue
			}
			if s.things[i] {
				fault(fmt.Sprintf("%s: takes the %s, which the pack already holds", where, f.ID))
			} else if b.held(s) >= b.pack {
				fault(fmt.Sprintf("%s: takes the %s into a full pack (%d things)", where, f.ID, b.pack))
			}
			s.things[i] = true
		case "drop":
			i, ok := b.thingAt[f.ID]
			if !ok {
				continue
			}
			if !s.things[i] {
				fault(fmt.Sprintf("%s: drops the %s, which the pack does not hold", where, f.ID))
			}
			s.things[i] = false
		case "flag", "unflag":
			if i, ok := b.flagAt[f.ID]; ok {
				s.flags[i] = f.Kind == "flag"
			}
		case "count":
			i, ok := b.countAt[f.ID]
			if !ok {
				continue
			}
			c := b.Counts[i]
			v := f.N
			if !f.Set {
				v = s.counts[i] + f.N
			}
			if v < c.Lo || v > c.Hi {
				if !c.Clamp {
					fault(fmt.Sprintf("%s: %s becomes %d, outside %d..%d", where, f.ID, v, c.Lo, c.Hi))
				}
				v = min(max(v, c.Lo), c.Hi)
			}
			s.counts[i] = v
		}
	}
	return s
}

// arrive runs a passage's arrival effects on s, top to bottom, each when its condition holds.
func (b *Book) arrive(p *Passage, s state, fault func(string)) state {
	for _, it := range p.Items {
		if it.Kind == "fx" && b.holds(it.Cond, s) {
			s = b.apply(it.Fx, s, fmt.Sprintf("passage %d (line %d)", p.ID, it.Line), fault)
		}
	}
	return s
}

// shown: the indexes of the passage's choices whose condition holds in s (and whose passage exists).
func (b *Book) shown(p *Passage, s state) []int {
	var out []int
	for i, c := range p.Choices {
		if b.holds(c.Cond, s) && b.Passage(c.To) != nil {
			out = append(out, i)
		}
	}
	return out
}

// paragraphs: the text shown in s. Plain lines join into a paragraph until an empty line; a line with a
// condition is a paragraph of its own when the condition holds.
func (b *Book) paragraphs(p *Passage, s state) []string {
	out := []string{}
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			out = append(out, strings.Join(cur, " "))
			cur = nil
		}
	}
	for _, it := range p.Items {
		if it.Kind != "text" {
			continue
		}
		if strip(it.Text) == "" {
			flush()
			continue
		}
		if len(it.Cond) > 0 {
			if b.holds(it.Cond, s) {
				flush()
				out = append(out, it.Text)
			}
			continue
		}
		cur = append(cur, it.Text)
	}
	flush()
	return out
}

// A node: a passage and the state after its arrival effects. It is what a page shows.
type node struct {
	p  *Passage
	st state
}

var errFault = errors.New("fault")

// faults turns the first fault into an error.
type faults struct{ err error }

func (f *faults) add(string) { f.err = errFault }

// begin: the start passage, entered with the start state.
func (b *Book) begin() (node, error) {
	p := b.Passage(b.start)
	if p == nil {
		return node{}, errFault
	}
	var f faults
	st := b.arrive(p, b.startState(), f.add)
	return node{p, st}, f.err
}

// step takes choice i (an index into the passage's choices) at n. A choice not shown, an ending, or a fault of
// the book on the way is refused (errStale or errFault); n stays as it was.
func (b *Book) step(n node, i int) (node, error) {
	if n.p.End != "" || i < 0 || i >= len(n.p.Choices) {
		return n, errStale
	}
	c := n.p.Choices[i]
	to := b.Passage(c.To)
	if to == nil || !b.holds(c.Cond, n.st) {
		return n, errStale
	}
	var f faults
	st := b.apply(c.Fx, n.st, "", f.add)
	st = b.arrive(to, st, f.add)
	if f.err != nil {
		return n, f.err
	}
	return node{to, st}, nil
}

var errStale = errors.New("stale")
