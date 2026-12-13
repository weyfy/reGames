package plakoto

// The rules on one position, seen from the side to move ("me"). Index 0 is "borne off", 1 to 24 are the points
// in my numbering: I start on my 24 point and move down to 1; my home board is 1 to 6. The other side starts on
// my 1 point and moves up to my 24 point; its home board is my 19 to 24. Op holds the other side's men on my
// points. There is no bar: a man that lands on a single man of the other side pins it. Pin tells who is pinned
// on a point: PinOp, their man lies under mine; PinMe, my man lies under theirs.

// Men per side.
const Men = 15

// Who is pinned on a point.
const (
	PinNone = 0
	PinOp   = 1 // the other side's single man is pinned under mine
	PinMe   = 2 // my single man is pinned under theirs
)

// Pos is one position from the mover's side.
type Pos struct {
	Me  [25]int8 // Me[0]: borne off; Me[i]: my men on my point i, a pinned one included
	Op  [25]int8 // Op[i]: their men on my point i (1..24); Op[0]: their men borne off
	Pin [25]int8 // Pin[i]: PinNone, PinOp or PinMe
}

// Step is one man moved by one die: To 0 is off.
type Step struct {
	From, To, Die int8
}

// Start is the opening position, the same for both sides: all fifteen on the own 24 point, which is the
// other side's 1 point.
func Start() Pos {
	var p Pos
	p.Me[24] = Men
	p.Op[1] = Men
	return p
}

// Flip gives the position from the other side's view.
func (p Pos) Flip() Pos {
	var q Pos
	for i := 1; i <= 24; i++ {
		q.Me[i] = p.Op[25-i]
		q.Op[25-i] = p.Me[i]
		switch p.Pin[i] {
		case PinOp:
			q.Pin[25-i] = PinMe
		case PinMe:
			q.Pin[25-i] = PinOp
		}
	}
	q.Me[0], q.Op[0] = p.Op[0], p.Me[0]
	return q
}

// Outcome of a position: who has won, from the mover's side.
const (
	Going   = 0 // the game goes on
	IWin    = 1 // I bore off all my men, or their mother lies pinned and none of my men is left on my first point
	ILose   = 2 // the same for them
	BothMum = 3 // both mothers are pinned: a draw
)

// MyMother tells whether my mother is pinned: my last man on my first point (24) lies under theirs.
func (p *Pos) MyMother() bool { return p.Me[24] == 1 && p.Pin[24] == PinMe }

// OpMother tells whether their mother is pinned: their last man on their first point (my 1) lies under mine.
func (p *Pos) OpMother() bool { return p.Op[1] == 1 && p.Pin[1] == PinOp }

// MotherWaits tells whether a pinned mother has not yet ended the game: one side's mother lies pinned and the
// pinning side still has a man on its own first point, so its own mother may still be pinned. Play goes on until
// the second mother is pinned too (a draw), the pinning side's last man leaves its first point (the pinned
// mother's side loses, double), or the pin lifts.
func (p *Pos) MotherWaits() bool {
	mine, theirs := p.MyMother(), p.OpMother()
	return mine != theirs && (theirs && p.Me[24] > 0 || mine && p.Op[1] > 0)
}

// End gives the outcome of p and its count: 1 a single game, 2 a double one, 0 a draw or no end yet. A pinned
// mother ends the game only when the pinning side has no man left on its own first point (see MotherWaits).
func (p *Pos) End() (out, count int) {
	mine, theirs := p.MyMother(), p.OpMother()
	switch {
	case mine && theirs:
		return BothMum, 0
	case theirs && p.Me[24] == 0:
		return IWin, 2
	case mine && p.Op[1] == 0:
		return ILose, 2
	case theirs || mine:
		return Going, 0
	case p.Me[0] == Men:
		if p.Op[0] == 0 {
			return IWin, 2
		}
		return IWin, 1
	case p.Op[0] == Men:
		if p.Me[0] == 0 {
			return ILose, 2
		}
		return ILose, 1
	}
	return Going, 0
}

// Over tells whether the game has ended in p.
func (p *Pos) Over() bool {
	o, _ := p.End()
	return o != Going
}

// free is the number of my men on point i that may move: a pinned man may not.
func (p *Pos) free(i int8) int8 {
	if p.Pin[i] == PinMe {
		return p.Me[i] - 1
	}
	return p.Me[i]
}

// Home tells whether all my men are in my home board or off, so that I may bear off.
func (p *Pos) Home() bool {
	for i := 7; i <= 24; i++ {
		if p.Me[i] > 0 {
			return false
		}
	}
	return true
}

// Open tells whether I may land on my point t: not on two or more of theirs, and not where my own man lies
// pinned.
func (p *Pos) Open(t int8) bool {
	return p.Op[t] == 0 || p.Op[t] == 1 && p.Pin[t] != PinMe
}

// Can tells whether a man of mine on from can move by die d, and where to.
func (p *Pos) Can(from, d int8) (int8, bool) {
	if from < 1 || from > 24 || d < 1 || d > 6 || p.free(from) <= 0 || p.Over() {
		return 0, false
	}
	t := from - d
	if t >= 1 {
		return t, p.Open(t)
	}
	if !p.Home() {
		return 0, false
	}
	if t == 0 {
		return 0, true
	}
	// A die higher than needed bears off only from the highest point where I have a man (a pinned one counts).
	for i := from + 1; i <= 6; i++ {
		if p.Me[i] > 0 {
			return 0, false
		}
	}
	return 0, true
}

// Apply moves one man; it pins a single man of the other side and tells so. A pin lifts when the last of my
// men leaves the point.
func (p *Pos) Apply(s Step) (pinned bool) {
	p.Me[s.From]--
	if p.Me[s.From] == 0 && p.Pin[s.From] == PinOp {
		p.Pin[s.From] = PinNone
	}
	if s.To == 0 {
		p.Me[0]++
		return false
	}
	p.Me[s.To]++
	if p.Op[s.To] == 1 && p.Pin[s.To] == PinNone {
		p.Pin[s.To] = PinOp
		return true
	}
	return false
}

// Turn gives the dice of a roll as the list to play: a double plays four times.
func Turn(a, b int8) []int8 {
	if a == b {
		return []int8{a, a, a, a}
	}
	return []int8{a, b}
}

func without(left []int8, d int8) []int8 {
	out := make([]int8, 0, len(left))
	done := false
	for _, x := range left {
		if x == d && !done {
			done = true
			continue
		}
		out = append(out, x)
	}
	return out
}

type useKey struct {
	p    Pos
	left [4]int8
}

func keyOf(p Pos, left []int8) useKey {
	k := useKey{p: p}
	copy(k.left[:], left)
	if len(left) == 2 && left[0] > left[1] {
		k.left[0], k.left[1] = left[1], left[0]
	}
	return k
}

// worth is how many dice a step counts for when n dice were left before it and rest can still be played after
// it: a step that ends the game counts for all the dice.
func worth(q *Pos, n, rest int) int {
	if q.Over() {
		return n
	}
	return 1 + rest
}

// most is the largest number of the dice in left that can still be played from p.
func most(p Pos, left []int8, memo map[useKey]int) int {
	if len(left) == 0 {
		return 0
	}
	k := keyOf(p, left)
	if n, ok := memo[k]; ok {
		return n
	}
	best := 0
	tried := [7]bool{}
	for _, d := range left {
		if tried[d] {
			continue
		}
		tried[d] = true
		for from := int8(24); from >= 1 && best < len(left); from-- {
			to, ok := p.Can(from, d)
			if !ok {
				continue
			}
			q := p
			q.Apply(Step{from, to, d})
			best = max(best, worth(&q, len(left), most(q, without(left, d), memo)))
		}
	}
	memo[k] = best
	return best
}

// Steps lists the legal next steps with the dice still to play. The rules: play as many dice as possible; when
// only one of two different dice can be played, play the higher one if it can be played. A step is legal when
// the rest of the dice can still be played to that most. A step that ends the game is always enough. No step:
// the turn is over.
func (p Pos) Steps(left []int8) []Step {
	return p.steps(left, map[useKey]int{})
}

func (p Pos) steps(left []int8, memo map[useKey]int) []Step {
	best := most(p, left, memo)
	if best == 0 {
		return nil
	}
	var out []Step
	tried := [7]bool{}
	for _, d := range left {
		if tried[d] {
			continue
		}
		tried[d] = true
		for from := int8(24); from >= 1; from-- {
			to, ok := p.Can(from, d)
			if !ok {
				continue
			}
			q := p
			q.Apply(Step{from, to, d})
			if worth(&q, len(left), most(q, without(left, d), memo)) == best {
				out = append(out, Step{from, to, d})
			}
		}
	}
	if best == 1 && len(left) == 2 && left[0] != left[1] {
		hi := max(left[0], left[1])
		var keep []Step
		for _, s := range out {
			if s.Die == hi {
				keep = append(keep, s)
			}
		}
		if len(keep) > 0 {
			out = keep
		}
	}
	return out
}

// Play is one full use of the dice: its steps and the position after.
type Play struct {
	Steps []Step
	After Pos
}

// Plays lists every legal full play of the dice in left, each final position once. With no legal step the list
// holds the one empty play.
func (p Pos) Plays(left []int8) []Play {
	memo := map[useKey]int{}
	seen := map[useKey]bool{}
	ends := map[Pos]bool{}
	var out []Play
	var walk func(q Pos, left []int8, steps []Step)
	walk = func(q Pos, left []int8, steps []Step) {
		k := keyOf(q, left)
		if seen[k] {
			return
		}
		seen[k] = true
		next := q.steps(left, memo)
		if len(next) == 0 {
			if !ends[q] {
				ends[q] = true
				out = append(out, Play{Steps: steps, After: q})
			}
			return
		}
		for _, s := range next {
			r := q
			r.Apply(s)
			walk(r, without(left, s.Die), append(append([]Step(nil), steps...), s))
		}
	}
	walk(p, left, nil)
	return out
}

// Pips gives the steps my men still have to go.
func (p *Pos) Pips() int {
	n := 0
	for i := 1; i <= 24; i++ {
		n += i * int(p.Me[i])
	}
	return n
}

// OpPips gives the steps the other side's men still have to go.
func (p *Pos) OpPips() int {
	n := 0
	for i := 1; i <= 24; i++ {
		n += (25 - i) * int(p.Op[i])
	}
	return n
}

// Contact tells whether a man of mine still has to pass one of the other side's, or a man lies pinned.
func (p *Pos) Contact() bool {
	back := 0 // my rearmost man
	for i := 24; i >= 1; i-- {
		if p.Me[i] > 0 {
			back = i
			break
		}
	}
	for i := 1; i <= back; i++ {
		if p.Op[i] > 0 {
			return true
		}
	}
	return false
}
