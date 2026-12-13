package hallstogether

import (
	"strconv"
	"strings"

	"gamespaper/games/deephalls"
	"gamespaper/kit"
)

func (g *state) mapBytes() []byte { return []byte(g.Map) }

// goTo is a tap of seat on a tile: a step, a strike, a door, a wait, help up, or a walk to a far tile.
func (g *state) goTo(seat int, p pos) error {
	me := g.Heroes[seat].at()
	if p == me {
		if g.Map[me.Index()] == tStairs && g.atStairs() {
			return g.down(seat)
		}
		g.search(seat) // on the stairs without the partner next to them: a wait
		g.done(seat)
		g.pass(seat)
		return nil
	}
	if s := g.heroAt(p); s >= 0 {
		o := &g.Heroes[s]
		if !o.fallen() {
			return kit.Errorf("a hero stands there")
		}
		if !deephalls.Near(me, p) || !deephalls.CanStep(g.mapBytes(), me, p) {
			return kit.Errorf("step next to a fallen hero to help up")
		}
		g.helpUp(seat)
		g.done(seat)
		g.pass(seat)
		return nil
	}
	v := g.visible()
	if deephalls.Near(me, p) {
		if k := g.foeAt(p); k >= 0 {
			if !deephalls.CanStep(g.mapBytes(), me, p) {
				return kit.Errorf("you can not reach it round the corner")
			}
			g.strike(seat, k)
			g.done(seat)
			g.pass(seat)
			return nil
		}
		switch t := g.Map[p.Index()]; {
		case t == tWater:
			return kit.Errorf("the water is too deep")
		case t == tWall:
			return kit.Errorf("a wall")
		}
		if deephalls.CanStep(g.mapBytes(), me, p) {
			g.step(seat, p)
			g.pass(seat)
			return nil
		}
		// A diagonal across a corner: walk round it, as to a far tile.
	}
	if g.Seen[p.Index()] != '1' {
		return kit.Errorf("you have not seen that place yet")
	}
	if !deephalls.Walkable(g.Map[p.Index()]) {
		return kit.Errorf("there is no way to stand there")
	}
	block := []pos{g.other(seat).at()}
	for _, f := range g.Foes {
		if q := foePos(f); v[q.Index()] {
			block = append(block, q)
		}
	}
	way := deephalls.Path(g.Map, g.Seen, me, p, block)
	if way == nil {
		return kit.Errorf("you know no way there")
	}
	g.walk(seat, way, g.foesInSight(v))
	g.pass(seat)
	return nil
}

// walk follows a path step by step, a tick each. It stops as in the game alone (a foe in sight, something new,
// the hero hurt, a thing picked up; one step only with a foe in sight at the start) and also when the other
// hero is hurt or falls, or stands in the way.
func (g *state) walk(seat int, way []pos, foeInSight bool) {
	me, o := &g.Heroes[seat], g.other(seat)
	for k := 0; k < len(way) && g.Over == "" && !me.fallen(); {
		hp, ohp, items, seenBefore := me.HP, o.HP, len(me.Pack)+g.Gold, g.Seen
		next := way[k]
		if g.heroAt(next) >= 0 {
			return
		}
		if f := g.foeAt(next); f >= 0 {
			g.strike(seat, f) // something unseen stood in the way
			g.done(seat)
			return
		}
		if g.Map[next.Index()] == tDoor {
			g.step(seat, next) // opens it; the next round steps through
		} else {
			g.step(seat, next)
			k++
		}
		if foeInSight || me.HP < hp || o.HP < ohp || len(me.Pack)+g.Gold != items || g.newThing(seenBefore) {
			return
		}
		if g.foesInSight(g.visible()) {
			return
		}
	}
}

// newThing: a thing or the stairs came into view since seen.
func (g *state) newThing(seen string) bool {
	for i := range g.Seen {
		if g.Seen[i] == '1' && seen[i] != '1' && (g.Map[i] == tStairs || g.itemAt(deephalls.At(i)) >= 0) {
			return true
		}
	}
	return false
}

// step moves seat's hero to a neighbour, or opens the closed door there; it is one tick.
func (g *state) step(seat int, p pos) {
	h := &g.Heroes[seat]
	if g.Map[p.Index()] == tDoor {
		g.setTile(p, tOpen)
		g.say(seat, "You open the door.", "{h} opens a door.")
		g.done(seat)
		return
	}
	h.X, h.Y = p.X, p.Y
	switch g.Map[p.Index()] {
	case tTrap, tFoundTrap:
		g.setTile(p, tFoundTrap)
		harm := deephalls.TrapHarm(g.Depth)
		h.HP -= harm
		g.say(seat, "Spikes spring from the floor: −"+strconv.Itoa(harm)+".",
			"Spikes spring under {h}: −"+strconv.Itoa(harm)+".")
		if h.HP <= 0 {
			g.fall(seat)
			if g.Over != "" {
				return
			}
		}
	}
	if k := g.itemAt(p); k >= 0 && !h.fallen() {
		g.pickUp(seat, k)
		if g.Over != "" {
			return
		}
	}
	g.done(seat)
}

// pickUp: the hero who steps on a thing takes it; gold goes to the party's one purse.
func (g *state) pickUp(seat, k int) {
	h := &g.Heroes[seat]
	it := g.Items[k]
	switch it.Kind {
	case "gold":
		n := 5 * g.Depth
		g.Gold += n
		g.say(seat, "You find "+strconv.Itoa(n)+" gold.", "{h} finds "+strconv.Itoa(n)+" gold.")
	case "blade":
		h.Harm = min(h.Harm+1, 9)
		g.say(seat, "A sharper blade: your blow now deals "+strconv.Itoa(h.Harm)+".",
			"{h} takes a sharper blade: a blow of "+strconv.Itoa(h.Harm)+".")
	case "shield":
		h.Guard = min(h.Guard+1, 12)
		g.say(seat, "A shield: your guard is now "+strconv.Itoa(h.Guard)+".",
			"{h} takes a shield: a guard of "+strconv.Itoa(h.Guard)+".")
	case "stone":
		g.Items = append(g.Items[:k], g.Items[k+1:]...)
		g.say(seat, "You lift the heart stone. The halls fall silent.", "{h} lifts the heart stone. The halls fall silent.")
		g.end("win", "")
		return
	default:
		if len(h.Pack) >= deephalls.PackMax {
			g.say(seat, "Your pack is full: the "+deephalls.ItemName(it.Kind)+" stays here.",
				"The pack of {h} is full: the "+deephalls.ItemName(it.Kind)+" stays here.")
			return
		}
		h.Pack = append(h.Pack, it.Kind)
		g.say(seat, "You put a "+deephalls.ItemName(it.Kind)+" in your pack.",
			"{h} takes a "+deephalls.ItemName(it.Kind)+".")
	}
	g.Items = append(g.Items[:k], g.Items[k+1:]...)
}

// sideBySide: both heroes stand next to foe k and each could step onto its tile.
func (g *state) sideBySide(k int) bool {
	if len(g.Heroes) < 2 {
		return false
	}
	p, t := foePos(g.Foes[k]), g.mapBytes()
	for s := range g.Heroes {
		h := &g.Heroes[s]
		if h.fallen() || !deephalls.CanStep(t, h.at(), p) {
			return false
		}
	}
	return true
}

// strike: seat's hero strikes foe k. Side by side, the die counts one more.
func (g *state) strike(seat, k int) {
	h := &g.Heroes[seat]
	f := &g.Foes[k]
	fk := deephalls.FoeKinds()[f.Kind]
	f.Awake = true
	might := h.Might
	if g.sideBySide(k) {
		might++
	}
	hit, hard := deephalls.Hits(g.roll(6), might, fk.Guard)
	if !hit {
		g.say(seat, "You miss the "+fk.Name+".", "{h} misses the "+fk.Name+".")
		return
	}
	harm := h.Harm
	if hard {
		harm++
	}
	g.hurt(seat, k, harm, "You strike the "+fk.Name, "{h} strikes the "+fk.Name)
}

// hurt takes health from foe k and says so; a foe at zero is slain.
func (g *state) hurt(seat, k, harm int, me, it string) {
	f := &g.Foes[k]
	fk := deephalls.FoeKinds()[f.Kind]
	f.HP -= harm
	tail := ": −" + strconv.Itoa(harm) + "."
	if f.HP <= 0 {
		g.Heroes[seat].Kills++
		tail += " The " + fk.Name + " falls."
		g.Foes = append(g.Foes[:k], g.Foes[k+1:]...)
	}
	g.say(seat, me+tail, it+tail)
}

func (g *state) search(seat int) {
	found := false
	for _, q := range deephalls.Around(g.Heroes[seat].at()) {
		if q.In() && g.Map[q.Index()] == tTrap {
			g.setTile(q, tFoundTrap)
			found = true
		}
	}
	if found {
		g.say(seat, "You search and find a trap.", "{h} searches and finds a trap.")
	} else {
		g.say(seat, "You wait and search. Nothing.", "{h} waits.")
	}
}

// helpUp: seat's hero helps the fallen partner up: a third of its most health, at least 3; a healer gives half.
func (g *state) helpUp(seat int) {
	o := g.other(seat)
	hp := o.MaxHP / 3
	if g.Heroes[seat].kind().ID == "healer" {
		hp = o.MaxHP / 2
	}
	o.HP, o.Mend = max(3, hp), 0
	g.say(seat, "You help {p} up: health "+strconv.Itoa(o.HP)+".", "{h} helps {p} up: health "+strconv.Itoa(o.HP)+".")
}

// atStairs: the heroes may go down: one on the stairs, the other on them or next to them, both standing.
// beside: the two heroes stand one step apart, as for help up and the stairs: not a diagonal round a wall's
// corner or through a doorway. Give asks for it; the view tells it (the page and the tablet's own player read it).
func (g *state) beside() bool {
	if len(g.Heroes) != 2 {
		return false
	}
	a, b := g.Heroes[0].at(), g.Heroes[1].at()
	return deephalls.Near(a, b) && deephalls.CanStep(g.mapBytes(), a, b)
}

func (g *state) atStairs() bool {
	on := -1
	for s := range g.Heroes {
		if g.Map[g.Heroes[s].at().Index()] == tStairs {
			on = s
		}
	}
	if on < 0 || len(g.Heroes) < 2 {
		return false
	}
	a, b := &g.Heroes[on], g.other(on)
	// Next to them is one step away, as for help up and side by side: not a diagonal round a corner.
	return !a.fallen() && !b.fallen() && deephalls.CanStep(g.mapBytes(), b.at(), a.at())
}

// down: both heroes go down, heal in full and gain 2 most health. It takes no tick, as in the game alone.
func (g *state) down(seat int) error {
	if !g.atStairs() {
		on := false
		for s := range g.Heroes {
			on = on || g.Map[g.Heroes[s].at().Index()] == tStairs
		}
		if !on {
			return kit.Errorf("there are no stairs here")
		}
		return kit.Errorf("both heroes must stand at the stairs")
	}
	if g.Depth >= Depths {
		return kit.Errorf("there are no stairs here") // no level lies under the last: only a made save has stairs there
	}
	g.enter(g.Depth + 1)
	for s := range g.Heroes {
		h := &g.Heroes[s]
		h.MaxHP = min(99, h.MaxHP+deephalls.DownHP)
		h.HP, h.Mend = h.MaxHP, 0
	}
	g.say(-1, "", "Both heroes go down to depth "+strconv.Itoa(g.Depth)+" of "+strconv.Itoa(Depths)+", rested and tougher.")
	if g.Depth == Depths {
		g.say(-1, "", "The heart stone lies somewhere on this depth.")
	}
	g.pass(seat)
	return nil
}

// rest: the party rests, a tick at a time, up to 100 ticks: only with no foe in sight and no hero fallen.
func (g *state) rest(seat int) error {
	if g.foesInSight(g.visible()) {
		return kit.Errorf("not with a foe in sight")
	}
	if g.anyFallen() {
		return kit.Errorf("not while a hero lies fallen")
	}
	full := true
	for s := range g.Heroes {
		full = full && g.Heroes[s].HP >= g.Heroes[s].MaxHP
	}
	if full {
		return kit.Errorf("both heroes are rested already")
	}
	start := g.Turn
	for g.Over == "" && g.Turn-start < restMax {
		hp := []int{g.Heroes[0].HP, g.Heroes[1].HP}
		g.tick()
		if g.Heroes[0].HP < hp[0] || g.Heroes[1].HP < hp[1] || g.anyFallen() || g.foesInSight(g.visible()) {
			g.say(-1, "", "Something stirs. The heroes stop resting.")
			g.pass(seat)
			return nil
		}
		if g.Heroes[0].HP >= g.Heroes[0].MaxHP && g.Heroes[1].HP >= g.Heroes[1].MaxHP {
			break
		}
	}
	if g.Over == "" {
		g.say(-1, "", "The heroes rest for "+deephalls.Plural(g.Turn-start, "tick", "ticks")+".")
	}
	g.pass(seat)
	return nil
}

// use: seat's hero uses the thing in pack slot n.
func (g *state) use(seat, n int) error {
	h := &g.Heroes[seat]
	if n >= len(h.Pack) {
		return kit.Errorf("that pack slot is empty")
	}
	switch kind := h.Pack[n]; kind {
	case "potion":
		if h.HP >= h.MaxHP {
			return kit.Errorf("your health is full")
		}
		h.HP = min(h.MaxHP, h.HP+deephalls.PotionHP+h.kind().PotionBonus)
		g.say(seat, "You drink a healing draught. Health "+strconv.Itoa(h.HP)+" of "+strconv.Itoa(h.MaxHP)+".",
			"{h} drinks a healing draught.")
	case "spark":
		v := g.visible()
		best := -1
		for k, f := range g.Foes {
			if v[foePos(f).Index()] && (best < 0 || deephalls.Dist(h.at(), foePos(f)) < deephalls.Dist(h.at(), foePos(g.Foes[best]))) {
				best = k
			}
		}
		if best < 0 {
			return kit.Errorf("no foe in sight for the spark")
		}
		g.Foes[best].Awake = true
		name := deephalls.FoeKinds()[g.Foes[best].Kind].Name
		g.hurt(seat, best, deephalls.SparkHarm, "A spark strikes the "+name, "The spark of {h} strikes the "+name)
	case "light":
		m := []byte(g.Map)
		for i := range m {
			if m[i] == tTrap {
				m[i] = tFoundTrap
			}
		}
		g.Map = string(m)
		g.Seen = strings.Repeat("1", W*H)
		g.say(seat, "The light scroll shows you both the whole level and its traps.",
			"The light scroll of {h} shows the whole level and its traps.")
	}
	h.Pack = append(h.Pack[:n], h.Pack[n+1:]...)
	g.done(seat)
	g.pass(seat)
	return nil
}

// give: seat's hero hands the thing in pack slot n to the partner standing next to it.
func (g *state) give(seat, n int) error {
	h, o := &g.Heroes[seat], g.other(seat)
	if n >= len(h.Pack) {
		return kit.Errorf("that pack slot is empty")
	}
	if o.fallen() {
		return kit.Errorf("a fallen hero takes nothing")
	}
	if !g.beside() {
		return kit.Errorf("stand next to the other hero to give")
	}
	if len(o.Pack) >= deephalls.PackMax {
		return kit.Errorf("that pack is full")
	}
	kind := h.Pack[n]
	h.Pack = append(h.Pack[:n], h.Pack[n+1:]...)
	o.Pack = append(o.Pack, kind)
	g.say(seat, "You give {p} a "+deephalls.ItemName(kind)+".", "{h} gives {p} a "+deephalls.ItemName(kind)+".")
	g.done(seat)
	g.pass(seat)
	return nil
}

// followerActs: the following hero strikes the adjacent foe with the least health, else steps towards its
// leader, else waits.
func (g *state) followerActs(s int) {
	h, lead := &g.Heroes[s], g.other(s)
	me, t, v := h.at(), g.mapBytes(), g.visible()
	best := -1
	for k, f := range g.Foes {
		p := foePos(f)
		if v[p.Index()] && deephalls.CanStep(t, me, p) && (best < 0 || f.HP < g.Foes[best].HP) {
			best = k
		}
	}
	if best >= 0 {
		g.strike(s, best)
		return
	}
	// Next to its leader means one step away: a diagonal round a corner is not next to it.
	if !deephalls.Near(me, lead.at()) || !deephalls.CanStep(t, me, lead.at()) {
		var block []pos
		for _, f := range g.Foes {
			if q := foePos(f); v[q.Index()] {
				block = append(block, q)
			}
		}
		if way := deephalls.Path(g.Map, g.Seen, me, lead.at(), block); len(way) > 1 {
			next := way[0]
			if g.foeAt(next) < 0 && g.heroAt(next) < 0 {
				g.followStep(s, next)
				return
			}
		}
	}
	g.search(s)
}

// followStep is a step of the following hero: as a step, without its own tick (the caller ticks).
func (g *state) followStep(s int, p pos) {
	h := &g.Heroes[s]
	if g.Map[p.Index()] == tDoor {
		g.setTile(p, tOpen)
		g.say(s, "Your hero opens a door.", "{h} opens a door.")
		return
	}
	h.X, h.Y = p.X, p.Y
	switch g.Map[p.Index()] {
	case tTrap, tFoundTrap:
		g.setTile(p, tFoundTrap)
		harm := deephalls.TrapHarm(g.Depth)
		h.HP -= harm
		g.say(s, "Spikes spring from the floor: −"+strconv.Itoa(harm)+".", "Spikes spring under {h}: −"+strconv.Itoa(harm)+".")
		if h.HP <= 0 {
			g.fall(s)
			return
		}
	}
	if k := g.itemAt(p); k >= 0 {
		g.pickUp(s, k)
	}
}

// ---- Foes ----

// foesAct: each awake foe strikes a standing hero next to it (the one with less health; a tie goes to seat 0)
// or steps towards the nearest standing hero; a sleeping foe wakes when it sees a standing hero within notice.
func (g *state) foesAct() {
	t := g.mapBytes()
	kinds := deephalls.FoeKinds()
	var sight [2][]bool
	var d [2][]int // the steps to each standing hero, made when an awake foe first needs them
	standing := func(s int) bool { return s < len(g.Heroes) && !g.Heroes[s].fallen() }
	for s := range g.Heroes {
		if standing(s) {
			sight[s] = g.sightOf(s)
		}
	}
	for k := 0; k < len(g.Foes) && g.Over == ""; k++ {
		f := &g.Foes[k]
		fk := kinds[f.Kind]
		p := foePos(*f)
		if !f.Awake {
			for s := range g.Heroes {
				if !standing(s) {
					continue
				}
				if sight[s][p.Index()] && deephalls.Dist(p, g.Heroes[s].at()) <= deephalls.Notice {
					f.Awake = true
					g.say(-1, "", deephalls.Upper(deephalls.AName(fk.Name))+" wakes.")
					break
				}
			}
			continue
		}
		if fk.Slow && g.Turn%2 == 1 {
			continue
		}
		target := -1
		for s := range g.Heroes {
			if standing(s) && deephalls.Near(p, g.Heroes[s].at()) && deephalls.CanStep(t, p, g.Heroes[s].at()) &&
				(target < 0 || g.Heroes[s].HP < g.Heroes[target].HP) {
				target = s
			}
		}
		if target >= 0 && (!fk.Erratic || g.roll(3) > 1) {
			g.foeStrikes(k, target)
			continue
		}
		free := func(n pos) bool {
			return n.In() && deephalls.CanStep(t, p, n) && g.heroAt(n) < 0 && g.foeAt(n) < 0 && t[n.Index()] != tWater
		}
		var to pos
		moved := false
		if fk.Erratic && g.roll(2) == 1 {
			ns := deephalls.Around(p)
			n := ns[g.roll(8)-1]
			if free(n) && t[n.Index()] != tDoor {
				to, moved = n, true
			}
		} else {
			// The nearest standing hero by steps; a tie goes to seat 0.
			var dist []int
			for s := range g.Heroes {
				if !standing(s) {
					continue
				}
				if d[s] == nil {
					d[s] = deephalls.Steps(t, g.Heroes[s].at(), true)
				}
				if d[s][p.Index()] > 0 && (dist == nil || d[s][p.Index()] < dist[p.Index()]) {
					dist = d[s]
				}
			}
			if dist != nil {
				for _, n := range deephalls.Around(p) {
					if free(n) && dist[n.Index()] >= 0 && dist[n.Index()] < dist[p.Index()] && (!moved || dist[n.Index()] < dist[to.Index()]) {
						to, moved = n, true
					}
				}
			}
		}
		if !moved {
			continue
		}
		if t[to.Index()] == tDoor {
			t[to.Index()] = tOpen
			g.Map = string(t)
			continue
		}
		f.X, f.Y = to.X, to.Y
	}
}

func (g *state) foeStrikes(k, s int) {
	f := g.Foes[k]
	fk := deephalls.FoeKinds()[f.Kind]
	h := &g.Heroes[s]
	hit, hard := deephalls.Hits(g.roll(6), fk.Might, h.Guard)
	if !hit {
		g.say(s, "The "+fk.Name+" misses you.", "The "+fk.Name+" misses {h}.")
		return
	}
	harm := deephalls.FoeHarm(f.Kind, g.Diff)
	if hard {
		harm++
	}
	h.HP -= harm
	g.say(s, "The "+fk.Name+" "+fk.Attack+" you: −"+strconv.Itoa(harm)+".",
		"The "+fk.Name+" "+fk.Attack+" {h}: −"+strconv.Itoa(harm)+".")
	if h.HP <= 0 {
		g.fall(s)
	}
}
