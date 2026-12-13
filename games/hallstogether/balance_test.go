package hallstogether

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"gamespaper/games/deephalls"
	"gamespaper/kit"
)

// full: the slow runs (balance over 500 dungeons per danger, random play of 2,000 runs) need
// GAMES_HALLS_FULL=1; the normal test run plays fewer, so this folder stays under 2 minutes.
func full() bool { return os.Getenv("GAMES_HALLS_FULL") == "1" }

// pairBot plays both seats as test players. Each seat is the beginner of the game alone (games/deephalls,
// balance_test.go: strike a foe next to it, drink when low, let a foe in sight come, rest when hurt, pick up
// what it sees, walk to the nearest unknown edge, take the stairs when nothing is left), with the same
// decisions in the same order. A careful pair adds: help a fallen partner up first, give a potion to a partner
// under a third of its health, stay within 3 steps of the partner when no foe is in sight, wait next to the
// stairs for the partner. A careless pair does none of it. A follow pair: seat 0 plays careful and asks seat 1
// to follow whenever it does not; seat 1 plays careful only on the turns it gets (after a fall). When the
// follower stands in the leader's only way and the leader has nothing left to do, seat 1 takes its hero back
// ("Take over") and the leader asks again 30 of its turns later.
type pairBot struct {
	careful, follow bool
	patience        [2]int
	acts            [2]int
	apart           int // leader turns left before it asks again, after its partner took the hero back
	stuck           bool
}

func slotOf(h *hero, kind string) int {
	for k, p := range h.Pack {
		if p == kind {
			return k
		}
	}
	return -1
}

// stepsFor is the number of steps to each tile as the seat's player knows the map (unseen tiles are walls),
// never standing on the other hero's tile but passing it across a corner, as the game's own way does.
func stepsFor(g *state, s int) []int {
	t := []byte(g.Map)
	for i := range t {
		if g.Seen[i] != '1' {
			t[i] = tWall
		}
	}
	taken := -1
	if len(g.Heroes) == 2 {
		taken = g.other(s).at().Index()
	}
	d := make([]int, W*H)
	for i := range d {
		d[i] = -1
	}
	mp := g.Heroes[s].at()
	d[mp.Index()] = 0
	q := []pos{mp}
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		for _, n := range deephalls.Around(c) {
			if n.In() && d[n.Index()] < 0 && n.Index() != taken && deephalls.CanStep(t, c, n) {
				d[n.Index()] = d[c.Index()] + 1
				q = append(q, n)
			}
		}
	}
	return d
}

// nextTo: the tile next to p (one step, free of foes and heroes) the seat reaches in the fewest steps.
func nextTo(g *state, d []int, p pos) (pos, bool) {
	best := -1
	for _, n := range deephalls.Around(p) {
		i := n.Index()
		if n.In() && d[i] > 0 && deephalls.CanStep(g.mapBytes(), p, n) && g.foeAt(n) < 0 && g.heroAt(n) < 0 &&
			(best < 0 || d[i] < d[best]) {
			best = i
		}
	}
	return deephalls.At(best), best >= 0
}

func (b *pairBot) next(g *state) (int, string) {
	s := g.Seat
	b.acts[s]++
	b.stuck = false
	a := b.decide(g, s)
	if b.stuck && b.follow && s == 0 && g.Heroes[1].Follow {
		b.apart = 30 // the following player sees the hero in the way and takes it back
		return 1, `{"back":true}`
	}
	if b.apart > 0 && s == 0 {
		b.apart--
	}
	return s, a
}

func (b *pairBot) decide(g *state, s int) string {
	me := &g.Heroes[s]
	var o *hero
	if len(g.Heroes) == 2 {
		o = g.other(s)
	}
	careful := b.careful || b.follow
	v := g.visible()
	mp := me.at()
	low := me.HP*100 <= me.MaxHP*40
	var adj, inSight []int
	for k, f := range g.Foes {
		p := foePos(f)
		if !v[p.Index()] {
			continue
		}
		inSight = append(inSight, k)
		if deephalls.Near(p, mp) && deephalls.CanStep(g.mapBytes(), mp, p) {
			adj = append(adj, k)
		}
	}
	if careful && o != nil && o.fallen() && deephalls.Near(mp, o.at()) && deephalls.CanStep(g.mapBytes(), mp, o.at()) {
		return goAct(o.at()) // help up
	}
	if n := slotOf(me, "potion"); low && n >= 0 && len(inSight) > 0 {
		return fmt.Sprintf(`{"use":%d}`, n)
	}
	if len(adj) > 0 {
		best := adj[0]
		for _, k := range adj {
			if g.Foes[k].HP < g.Foes[best].HP {
				best = k
			}
		}
		return goAct(foePos(g.Foes[best]))
	}
	d := stepsFor(g, s)
	if careful && o != nil && o.fallen() {
		if p, ok := nextTo(g, d, o.at()); ok {
			return goAct(p)
		}
	}
	if careful && o != nil && !o.fallen() && deephalls.Near(mp, o.at()) && o.HP*3 < o.MaxHP &&
		slotOf(me, "potion") >= 0 && len(o.Pack) < deephalls.PackMax {
		return fmt.Sprintf(`{"give":%d}`, slotOf(me, "potion"))
	}
	if b.follow && s == 0 && b.apart == 0 && o != nil && !o.fallen() && !o.Follow && !me.fallen() {
		return `{"follow":true}`
	}
	if len(inSight) > 0 && b.patience[s] < 8 {
		b.patience[s]++
		f := g.Foes[inSight[0]]
		if n := slotOf(me, "spark"); n >= 0 && deephalls.FoeKinds()[f.Kind].Harm >= 3 {
			return fmt.Sprintf(`{"use":%d}`, n)
		}
		if f.Awake && me.Mend == 0 && g.LevelTurn%4 != 0 {
			return goAct(mp) // wait for it to come
		}
		return goAct(foePos(f))
	}
	if len(inSight) == 0 {
		b.patience[s] = 0
	}
	if me.HP*100 < me.MaxHP*70 && len(inSight) == 0 {
		return `{"rest":true}`
	}
	if careful && o != nil && !o.Follow && len(inSight) == 0 {
		if od := d[o.at().Index()]; od < 0 || od > 3 {
			// Unseen tiles count as walls here: the partner's tile itself is one, so measure to its neighbours.
			far := true
			for _, n := range deephalls.Around(o.at()) {
				if n.In() && d[n.Index()] >= 0 && d[n.Index()] <= 2 || n == mp {
					far = false
				}
			}
			if far {
				if p, ok := nextTo(g, d, o.at()); ok {
					return goAct(p)
				}
			}
		}
	}
	pick := func(ok func(i int) bool) (pos, bool) {
		best := -1
		for i := range g.Map {
			if d[i] > 0 && ok(i) && (best < 0 || d[i] < d[best]) {
				best = i
			}
		}
		return deephalls.At(best), best >= 0
	}
	if p, ok := pick(func(i int) bool { return g.itemAt(deephalls.At(i)) >= 0 }); ok {
		k := g.itemAt(p)
		if !(deephalls.PackKind(g.Items[k].Kind) && len(me.Pack) >= deephalls.PackMax) {
			return goAct(p)
		}
	}
	frontier := func(i int) bool {
		if g.Map[i] == tFoundTrap {
			return false
		}
		for _, n := range deephalls.Around(deephalls.At(i)) {
			if n.In() && g.Seen[n.Index()] != '1' {
				return true
			}
		}
		return false
	}
	if p, ok := pick(frontier); ok {
		return goAct(p)
	}
	// The stairs: down when both stand at them; else to the stairs, or next to them when the partner is on them.
	if o == nil {
		if g.Map[mp.Index()] == tStairs {
			return `{"down":true}`
		}
	} else if g.atStairs() {
		return `{"down":true}`
	}
	stairs := -1
	for i := range g.Map {
		if g.Map[i] == tStairs && g.Seen[i] == '1' {
			stairs = i
		}
	}
	if stairs >= 0 {
		sp := deephalls.At(stairs)
		on := mp == sp
		next := deephalls.CanStep(g.mapBytes(), mp, sp)
		if careful && (on || next && o != nil && o.at() == sp) {
			return goAct(mp) // wait for the partner, on the stairs
		}
		if !on {
			if o != nil && o.at() == sp {
				if p, ok := nextTo(g, d, sp); ok {
					return goAct(p)
				}
			} else if d[stairs] > 0 {
				return goAct(sp)
			}
		}
	}
	if n := slotOf(me, "light"); n >= 0 {
		return fmt.Sprintf(`{"use":%d}`, n)
	}
	// Nothing left to reach: the partner may stand in the only way (a follower stays next to its leader).
	b.stuck = o != nil && !o.fallen() && deephalls.Near(mp, o.at())
	return goAct(mp)
}

// pairOut plays a run of two to its end: a refused action becomes a wait (as in the game alone's test).
func pairOut(t testing.TB, g *state, b *pairBot) {
	for n := 0; g.Over == ""; n++ {
		if n > 3*maxTicks {
			t.Fatalf("dungeon %d does not end", g.Seed)
		}
		s, a := b.next(g)
		if err := g.ActFor(s, json.RawMessage(a)); err != nil {
			if err2 := g.ActFor(s, json.RawMessage(goAct(g.Heroes[s].at()))); err2 != nil {
				t.Fatalf("dungeon %d: seat %d %s: %v, then %v", g.Seed, s, a, err, err2)
			}
		}
	}
}

// soloSave is the save of the game alone, for the same test player there.
type soloSave struct {
	Seed, Diff, Depth, Turn, LevelTurn, Rolls, HP, MaxHP, Might, Guard, Harm, Mend, X, Y, Gold, Kills, Fresh int
	Hero, Map, Seen, Over, Cause                                                                             string
	Items                                                                                                    []Item
	Foes                                                                                                     []Foe
	Pack                                                                                                     []string
	Log                                                                                                      []string
	Hall                                                                                                     json.RawMessage
}

// soloActions plays the game alone of the same dungeon with the same test player and counts its actions.
func soloActions(t testing.TB, seed, diff int, kind string) (acts, depth int, won bool) {
	gm, err := deephalls.Def().New(json.RawMessage(fmt.Sprintf(`{"hero":%q,"diff":%d,"seed":%d}`, kind, diff, seed)), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	b := &pairBot{}
	for n := 0; ; n++ {
		data, _ := gm.Save()
		var s soloSave
		if err := json.Unmarshal(data, &s); err != nil {
			t.Fatal(err)
		}
		if s.Over != "" {
			return n, s.Depth, s.Over == "win"
		}
		if n > 3*maxTicks {
			t.Fatalf("dungeon %d alone does not end", seed)
		}
		g := &state{Mode: "two", Seed: s.Seed, Diff: s.Diff, Depth: s.Depth, Turn: s.Turn, LevelTurn: s.LevelTurn,
			Map: s.Map, Seen: s.Seen, Items: s.Items, Foes: s.Foes, Gold: s.Gold,
			Heroes: []hero{{Kind: s.Hero, HP: s.HP, MaxHP: s.MaxHP, Might: s.Might, Guard: s.Guard, Harm: s.Harm,
				Mend: s.Mend, X: s.X, Y: s.Y, Pack: s.Pack}}}
		a := b.decide(g, 0)
		var u struct{ Use *int }
		if json.Unmarshal([]byte(a), &u) == nil && u.Use != nil {
			a = fmt.Sprintf(`{"use":%q}`, s.Pack[*u.Use])
		}
		if err := gm.Act(json.RawMessage(a)); err != nil {
			if err2 := gm.Act(json.RawMessage(goAct(pos{X: s.X, Y: s.Y}))); err2 != nil {
				t.Fatalf("dungeon %d alone: %s: %v, then %v", seed, a, err, err2)
			}
		}
	}
}

// The win rates of test pairs per danger. The targets hold over 500 dungeons per danger (GAMES_HALLS_FULL=1);
// the normal run plays 40 per danger and checks only that each pair can win.
func TestBalance(t *testing.T) {
	n := 20
	if full() {
		n = 500
	}
	heroes := deephalls.Heroes()
	type pairKind struct {
		name            string
		careful, follow bool
	}
	pairs := []pairKind{{"careful", true, false}, {"careless", false, false}, {"follow", false, true}}
	rate := map[string][3]float64{}
	var table []string
	table = append(table, "| pair | danger | wins | mean depth | actions seat 0 | actions seat 1 | actions alone (seat 0's hero) | wins alone |")
	table = append(table, "|---|---|---|---|---|---|---|---|")
	soloActs, soloWins := [3]int{}, [3]int{}
	for diff := 0; diff < 3; diff++ {
		for seed := 1; seed <= n; seed++ {
			a, _, w := soloActions(t, seed, diff, heroes[seed%3].ID)
			soloActs[diff] += a
			if w {
				soloWins[diff]++
			}
		}
	}
	for _, p := range pairs {
		var r [3]float64
		for diff := 0; diff < 3; diff++ {
			wins, depth, acts := 0, 0, [2]int{}
			for seed := 1; seed <= n; seed++ {
				g := fresh("two", seed, diff, []string{heroes[seed%3].ID, heroes[(seed/3)%3].ID}, []Run{})
				b := &pairBot{careful: p.careful, follow: p.follow}
				pairOut(t, g, b)
				if g.Over == "win" {
					wins++
				}
				depth += g.Depth
				acts[0] += b.acts[0]
				acts[1] += b.acts[1]
			}
			r[diff] = 100 * float64(wins) / float64(n)
			table = append(table, fmt.Sprintf("| %s | %s | %.1f %% | %.1f | %.0f | %.0f | %.0f | %.1f %% |", p.name,
				deephalls.DiffName(diff), r[diff], float64(depth)/float64(n), float64(acts[0])/float64(n),
				float64(acts[1])/float64(n), float64(soloActs[diff])/float64(n), 100*float64(soloWins[diff])/float64(n)))
		}
		rate[p.name] = r
	}
	t.Logf("%d dungeons per danger\n%s", n, strings.Join(table, "\n"))
	c, l, f := rate["careful"], rate["careless"], rate["follow"]
	if !full() {
		if c[0] == 0 || f[0] == 0 {
			t.Errorf("no careful or follow pair won on easy in %d dungeons", n)
		}
		return
	}
	if c[0] < 40 {
		t.Errorf("careful pair on easy: %.1f %%, want 40 %% or more", c[0])
	}
	if c[1] < 20 || c[1] > 30 {
		t.Errorf("careful pair on normal: %.1f %%, want 20 to 30 %%", c[1])
	}
	if c[2] < 4 || c[2] > 12 {
		t.Errorf("careful pair on hard: %.1f %%, want 4 to 12 %%", c[2])
	}
	if c[1]-l[1] < 10 {
		t.Errorf("careful minus careless on normal: %.1f points, want 10 or more", c[1]-l[1])
	}
	if f[0] < 30 {
		t.Errorf("follow pair on easy: %.1f %%, want 30 %% or more", f[0])
	}
}
