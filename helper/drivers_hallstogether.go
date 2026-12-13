package main

import (
	"fmt"
	"math/rand/v2"
	"strings"

	"gamespaper/games/deephalls"
)

// hallstogetherDriver: the move maker of Deep halls together (games/hallstogether), pack G26. It reads only the
// view, as a person does: a careful pair (the test pair of the game's balance test, on what a seat sees): help
// a fallen partner up, strike a foe next to the hero, drink when low, give a potion to a partner under a third of
// its health, let an awake foe come, rest when hurt, stay near the partner, pick things up, walk to the nearest
// unknown edge, wait at the stairs for the partner and go down together. When the first hero is the scout, the
// scout leads: seat 0 asks the other hero to follow, and the follower takes its hero back when it stands in the
// only way. Every move it makes is one the game takes (a far walk only where the view knows a way).
//
// One tablet: the driver plays both heroes, each danger, a run it wins, a run it loses and a run with Follow.
// Random play mixes in other actions now and then (a step to any side, a far walk, a pack slot, actions out of
// place). Two tablets: seatCands plays one seat each, never Follow or Lead (each tablet plays its own hero),
// and seat 1 picks its hero first.
func hallstogetherDriver(d map[string]driver) {
	d["hallstogether"] = driver{opts: hallsOpts,
		keys: []string{"hero", "go", "down", "rest", "use", "give", "follow", "lead", "back", "again"}, max: 6000,
		over: hallsOver, cands: hallsCands}
}

// hallsOpts: the runs of the one-tablet way. The numbers are dungeons the careful pair wins (easy), loses (hard)
// and walks with Follow (the scout leads); TestHallsDriverEnds in drivers_hallstogether_test.go holds that.
var hallsOpts = []string{
	`{"mode":"two","heroes":["soldier","healer"],"diff":0,"seed":3}`,  // won
	`{"mode":"two","heroes":["healer","soldier"],"diff":1,"seed":6}`,  // won
	`{"mode":"two","heroes":["soldier","healer"],"diff":2,"seed":13}`, // lost on depth 4
	`{"mode":"two","heroes":["scout","soldier"],"diff":0,"seed":15}`,  // won, the scout leads
}

func hallsOver(v view) bool { return v["won"] == true || v["lost"] == true }

// hallsCands: the careful pair's move, and now and then other actions (random play).
func hallsCands(v view, r *rand.Rand, step int) []string {
	out := []string{}
	if m := hallsMove(v, true); m != "" {
		out = append(out, m)
	}
	if r.IntN(6) != 0 && len(out) > 0 {
		return out
	}
	w, h := num(v["w"]), num(v["h"])
	me := hallsHero(v, num(v["seat"]))
	x, y := num(me["x"]), num(me["y"])
	out = append(out, fmt.Sprintf(`{"go":[%d,%d]}`, x-1+r.IntN(3), y-1+r.IntN(3)),
		fmt.Sprintf(`{"go":[%d,%d]}`, r.IntN(w+2)-1, r.IntN(h+2)-1),
		fmt.Sprintf(`{"use":%d}`, r.IntN(deephalls.PackMax+1)), fmt.Sprintf(`{"give":%d}`, r.IntN(deephalls.PackMax+1)),
		`{"rest":true}`, `{"down":true}`, `{"follow":true}`, `{"lead":true}`, `{"back":true}`,
		`{"hero":"`+[]string{"soldier", "scout", "healer", "king"}[r.IntN(4)]+`"}`, `{"go":[1,2],"down":true}`)
	out = append(out, rare(r, 20, `{"again":true}`)...)
	return out
}

// hallsSeatCands: one tablet's seat on two tablets: the pick, then the careful pair's move on its own turns; no
// Follow, no Lead. At the end: again.
func hallsSeatCands(v view, r *rand.Rand, step int) []string {
	if hallsOver(v) {
		if v["again"] == true {
			return nil
		}
		return []string{`{"again":true}`}
	}
	if m := hallsMove(v, false); m != "" {
		return []string{m}
	}
	return nil
}

// hallsHero is the hero of a seat in the view (nil while seat 1 still picks).
func hallsHero(v view, seat int) view {
	hs := arr(v, "heroes")
	if seat < 0 || seat >= len(hs) {
		return nil
	}
	return obj(hs[seat])
}

func hallsAt(h view) deephalls.Pos { return deephalls.Pos{X: num(h["x"]), Y: num(h["y"])} }

func hallsSlot(h view, kind string) int {
	for k, p := range arr(h, "pack") {
		if p == kind {
			return k
		}
	}
	return -1
}

func hallsGo(p deephalls.Pos) string { return fmt.Sprintf(`{"go":[%d,%d]}`, p.X, p.Y) }

// hallsMove is the careful pair's move for the seat whose turn it is, as that seat's view shows the halls; ""
// when this seat does not act now. With follow, the scout as the first hero leads (one tablet only).
func hallsMove(v view, follow bool) string {
	if hallsOver(v) {
		return `{"again":true}`
	}
	seat := num(v["seat"])
	if v["picking"] == true {
		if seat == 1 {
			return `{"hero":"scout"}`
		}
		return ""
	}
	if v["myTurn"] != true {
		return ""
	}
	me, o := hallsHero(v, seat), hallsHero(v, 1-seat)
	if me == nil || o == nil || me["fallen"] == true {
		return ""
	}
	cells := arr(v, "cells")
	n := deephalls.W * deephalls.H
	if len(cells) != n {
		return ""
	}
	t, seen, thing := make([]byte, n), make([]byte, n), make([]byte, n)
	for i, c := range cells {
		cs, _ := c.(string)
		t[i], seen[i], thing[i] = deephalls.TileWall, '0', ' '
		if len(cs) == 4 && cs[0] != ' ' {
			t[i], seen[i], thing[i] = cs[0], '1', cs[2]
		}
	}
	m := string(t)
	mp, op := hallsAt(me), hallsAt(o)
	oDown, oFollows := o["fallen"] == true, o["following"] == true
	foes := []view{}
	foeAt := map[deephalls.Pos]bool{}
	for _, f := range arr(v, "foes") {
		fv := obj(f)
		foes = append(foes, fv)
		foeAt[hallsAt(fv)] = true
	}
	block := []deephalls.Pos{op}
	for p := range foeAt {
		block = append(block, p)
	}
	// d: steps to each tile as the seat knows the map, the partner and the foes in sight in the way (the game's
	// far walk takes the same ways).
	d := make([]int, n)
	for i := range d {
		d[i] = -1
	}
	d[mp.Index()] = 0
	for q := []deephalls.Pos{mp}; len(q) > 0; q = q[1:] {
		c := q[0]
		for _, nb := range deephalls.Around(c) {
			if nb.In() && d[nb.Index()] < 0 && nb != op && !foeAt[nb] && deephalls.CanStep(t, c, nb) &&
				deephalls.Walkable(t[nb.Index()]) {
				d[nb.Index()] = d[c.Index()] + 1
				q = append(q, nb)
			}
		}
	}
	reach := func(p deephalls.Pos) bool {
		return p.In() && d[p.Index()] > 0 && deephalls.Path(m, string(seen), mp, p, block) != nil
	}
	nextTo := func(p deephalls.Pos) (deephalls.Pos, bool) {
		best := deephalls.Pos{X: -1}
		for _, nb := range deephalls.Around(p) {
			if nb.In() && d[nb.Index()] > 0 && deephalls.CanStep(t, p, nb) && (best.X < 0 || d[nb.Index()] < d[best.Index()]) &&
				reach(nb) {
				best = nb
			}
		}
		return best, best.X >= 0
	}
	hp, top := num(me["hp"]), num(me["max"])
	low := hp*100 <= top*40
	var adj []view
	for _, f := range foes {
		if p := hallsAt(f); deephalls.Near(p, mp) && deephalls.CanStep(t, mp, p) {
			adj = append(adj, f)
		}
	}
	if oDown && deephalls.Near(mp, op) && deephalls.CanStep(t, mp, op) {
		return hallsGo(op) // help up
	}
	if k := hallsSlot(me, "potion"); low && k >= 0 && len(foes) > 0 {
		return fmt.Sprintf(`{"use":%d}`, k)
	}
	if len(adj) > 0 {
		best := adj[0]
		for _, f := range adj {
			if num(f["hp"]) < num(best["hp"]) {
				best = f
			}
		}
		return hallsGo(hallsAt(best))
	}
	if oDown {
		if p, ok := nextTo(op); ok {
			return hallsGo(p)
		}
	}
	if k := hallsSlot(me, "potion"); !oDown && v["beside"] == true && num(o["hp"])*3 < num(o["max"]) && k >= 0 &&
		len(arr(o, "pack")) < deephalls.PackMax {
		return fmt.Sprintf(`{"give":%d}`, k)
	}
	leads := follow && seat == 0 && me["kind"] == "scout"
	if leads && !oDown && !oFollows && me["following"] != true && !hallsTookBack(v) {
		return `{"follow":true}`
	}
	ticks := num(v["ticks"])
	if len(foes) > 0 {
		f := foes[0]
		if k := hallsSlot(me, "spark"); k >= 0 && num(f["harm"]) >= 3 {
			return fmt.Sprintf(`{"use":%d}`, k)
		}
		if f["awake"] == true && ticks%4 != 0 {
			return hallsGo(mp) // let it come
		}
		if p, ok := nextTo(hallsAt(f)); ok {
			return hallsGo(p)
		}
	}
	if hp*100 < top*70 && len(foes) == 0 && v["canRest"] == true {
		return `{"rest":true}`
	}
	if !oDown && !oFollows && len(foes) == 0 && deephalls.Dist(mp, op) > 3 {
		if p, ok := nextTo(op); ok {
			return hallsGo(p)
		}
	}
	nearest := func(ok func(i int) bool) (deephalls.Pos, bool) {
		best := -1
		for i := range t {
			if d[i] > 0 && ok(i) && (best < 0 || d[i] < d[best]) && reach(deephalls.At(i)) {
				best = i
			}
		}
		return deephalls.At(max0(best)), best >= 0
	}
	packFull := len(arr(me, "pack")) >= deephalls.PackMax
	if p, ok := nearest(func(i int) bool {
		c := thing[i]
		return strings.IndexByte("/]$*", c) >= 0 || strings.IndexByte("!?=", c) >= 0 && !packFull
	}); ok {
		return hallsGo(p)
	}
	if p, ok := nearest(func(i int) bool {
		if t[i] == deephalls.TileFoundTrap {
			return false
		}
		for _, nb := range deephalls.Around(deephalls.At(i)) {
			if nb.In() && seen[nb.Index()] != '1' {
				return true
			}
		}
		return false
	}); ok {
		return hallsGo(p)
	}
	if v["canDown"] == true {
		return `{"down":true}`
	}
	stairs := strings.IndexByte(m, deephalls.TileStairs)
	if stairs >= 0 && seen[stairs] == '1' {
		sp := deephalls.At(stairs)
		if mp == sp || deephalls.CanStep(t, mp, sp) && deephalls.Near(mp, sp) && op == sp {
			return hallsGo(mp) // wait for the partner at the stairs
		}
		if op == sp {
			if p, ok := nextTo(sp); ok {
				return hallsGo(p)
			}
		} else if reach(sp) {
			return hallsGo(sp)
		}
	}
	if k := hallsSlot(me, "light"); k >= 0 {
		return fmt.Sprintf(`{"use":%d}`, k)
	}
	// Nothing left to reach: the follower stands in the only way. On one tablet the person takes that hero back.
	if leads && oFollows && deephalls.Near(mp, op) {
		return `{"back":true}`
	}
	// Or the partner stands in it, and waits too: a step to a free side now and then, as a person makes way.
	var free []deephalls.Pos
	for _, nb := range deephalls.Around(mp) {
		if nb.In() && d[nb.Index()] == 1 {
			free = append(free, nb)
		}
	}
	if len(free) > 0 && ticks%3 == 0 {
		return hallsGo(free[ticks/3%len(free)])
	}
	return hallsGo(mp)
}

// hallsTookBack: a hero was taken back lately (a line of the log says so): the leader does not ask again at
// once, or the pair would ask and take back without end.
func hallsTookBack(v view) bool {
	for _, l := range arr(v, "log") {
		if s, _ := l.(string); strings.Contains(s, "hero back") {
			return true
		}
	}
	return false
}

func max0(i int) int { return max(0, i) }
