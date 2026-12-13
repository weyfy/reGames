// Package hallstogether is Deep halls together: the dungeon of Deep halls for two heroes who help each other,
// on one tablet or on two.
//
// The levels, the heroes, the foes, the things, the dice and the sight are the game alone's
// (games/deephalls, shared.go). Two heroes take turns; every step, strike, wait, drink, read, give or help up
// is one tick of one clock, and the foes act after every tick. The heroes see together, share their gold,
// help a fallen partner up, give things from the pack, strike side by side and go down the stairs together.
// Either hero lifting the heart stone on depth 8 wins the run for both; when both heroes fall, it is lost.
package hallstogether

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"strings"

	"gamespaper/games/deephalls"
	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "hallstogether", Title: "Deep halls together",
		Blurb: "Two heroes, one dungeon, eight levels down.",
		New:   newGame, Load: load, CheckView: checkView,
		Ways: []string{kit.WayTwo, kit.WayTablets}}
}

type pos = deephalls.Pos

const (
	W, H     = deephalls.W, deephalls.H
	Depths   = deephalls.Depths
	maxTicks = 12000 // the run of two ends in the long dark after this many ticks (the game alone: 6000)
	restMax  = 100   // a rest lasts at most this many ticks
	maxLog   = deephalls.MaxLog
)

// The tiles of a map.
const (
	tWall      = deephalls.TileWall
	tFloor     = deephalls.TileFloor
	tDoor      = deephalls.TileDoor
	tOpen      = deephalls.TileOpen
	tStairs    = deephalls.TileStairs
	tWater     = deephalls.TileWater
	tTrap      = deephalls.TileTrap
	tFoundTrap = deephalls.TileFoundTrap
)

type Foe = deephalls.Foe
type Item = deephalls.Item

// hero is one of the two heroes; seat 0 plays the first, seat 1 the second.
type hero struct {
	Kind   string   `json:"kind"`
	HP     int      `json:"hp"` // 0: fallen
	MaxHP  int      `json:"maxHp"`
	Might  int      `json:"might"`
	Guard  int      `json:"guard"`
	Harm   int      `json:"harm"`
	Mend   int      `json:"mend"`
	X      int      `json:"x"`
	Y      int      `json:"y"`
	Pack   []string `json:"pack"`
	Follow bool     `json:"follow"` // follows the other hero: acts by itself after each tick of its leader
	Kills  int      `json:"kills"`
}

func (h *hero) at() pos                  { return pos{X: h.X, Y: h.Y} }
func (h *hero) fallen() bool             { return h.HP <= 0 }
func (h *hero) kind() deephalls.HeroKind { k, _ := deephalls.HeroOf(h.Kind); return k }

// line is one line of the log. W is the hero it is about (-1: both or none). Me is the line on the tablet of
// that hero's seat, when two tablets play ("You strike the ash moth."); It is the line for everyone else, with
// "{0}" and "{1}" for the names of the seats ("{0} strikes the ash moth."). The page puts the names in.
type line struct {
	W  int    `json:"w"`
	Me string `json:"me"`
	It string `json:"it"`
}

// Run is one line of the hall.
type Run struct {
	Seed   int       `json:"seed"`
	Won    bool      `json:"won"`
	Heroes [2]string `json:"heroes"`
	Diff   int       `json:"diff"`
	Depth  int       `json:"depth"`
	Turns  int       `json:"turns"`
	Gold   int       `json:"gold"`
	Cause  string    `json:"cause"`
}

type state struct {
	Mode      string  `json:"mode"` // "two": one tablet; "linked": two tablets
	Seed      int     `json:"seed"`
	Diff      int     `json:"diff"`
	Depth     int     `json:"depth"`
	Turn      int     `json:"turn"` // ticks so far
	LevelTurn int     `json:"levelTurn"`
	Rolls     int     `json:"rolls"`
	Heroes    []hero  `json:"heroes"` // one while seat 1 picks its hero, then two
	Seat      int     `json:"seat"`   // whose turn it is
	Map       string  `json:"map"`
	Seen      string  `json:"seen"`
	Items     []Item  `json:"items"`
	Foes      []Foe   `json:"foes"`
	Gold      int     `json:"gold"`
	Over      string  `json:"over"` // "", "win" or "loss"
	Cause     string  `json:"cause"`
	Log       []line  `json:"log"`
	Fresh     int     `json:"fresh"`
	Again     [2]bool `json:"again"`
	Hall      []Run   `json:"hall"`
	// Salt is drawn once at the start and never shown: the number of the next dungeon is drawn from it, so
	// that no view tells it (the Hall shows every number of the runs before).
	Salt int64 `json:"salt"`
}

// saltMax bounds the salt: a whole number that every reader of the save keeps exactly.
const saltMax = 1 << 53

// ---- Options ----

type options struct {
	Mode   string   `json:"mode"`
	Heroes []string `json:"heroes"`
	Diff   *int     `json:"diff"`
	Seed   *int     `json:"seed"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	var o options
	if err := kit.Decode(raw, &o); err != nil {
		return nil, kit.Errorf("bad options: %v", err)
	}
	if o.Mode == "" {
		o.Mode = "two"
	}
	if o.Mode != "two" && o.Mode != "linked" {
		return nil, kit.Errorf("the mode is one tablet or two tablets")
	}
	if o.Heroes == nil {
		o.Heroes = []string{"soldier", "scout"}
		if o.Mode == "linked" {
			o.Heroes = o.Heroes[:1]
		}
	}
	if o.Mode == "two" && len(o.Heroes) != 2 {
		return nil, kit.Errorf("two heroes on one tablet")
	}
	if o.Mode == "linked" && len(o.Heroes) != 1 {
		return nil, kit.Errorf("on two tablets each tablet picks its own hero")
	}
	for _, h := range o.Heroes {
		if _, ok := deephalls.HeroOf(h); !ok {
			return nil, kit.Errorf("no such hero")
		}
	}
	diff := 0
	if o.Diff != nil {
		diff = *o.Diff
	}
	if diff < 0 || diff > 2 {
		return nil, kit.Errorf("the danger is 0, 1 or 2")
	}
	var seed int
	if o.Seed == nil {
		seed = 1 + rnd.IntN(deephalls.MaxSeed)
	} else if seed = *o.Seed; seed < 1 || seed > deephalls.MaxSeed {
		return nil, kit.Errorf("a dungeon number is 1 to %d", deephalls.MaxSeed)
	}
	g := fresh(o.Mode, seed, diff, o.Heroes, []Run{})
	g.Salt = rnd.Int64N(saltMax)
	return g, nil
}

func newHero(kind string) hero {
	k, _ := deephalls.HeroOf(kind)
	return hero{Kind: kind, HP: k.HP, MaxHP: k.HP, Might: k.Might, Guard: k.Guard, Harm: k.Harm,
		Pack: append([]string{}, k.Pack...)}
}

func fresh(mode string, seed, diff int, kinds []string, hall []Run) *state {
	g := &state{Mode: mode, Seed: seed, Diff: diff, Log: []line{}, Hall: hall}
	for _, k := range kinds {
		g.Heroes = append(g.Heroes, newHero(k))
	}
	g.enter(1)
	g.say(-1, "", "Two heroes enter the deep halls. Find the stairs down, together.")
	return g
}

// enter makes the level of a depth and puts the heroes at its two starts.
func (g *state) enter(depth int) {
	lv := makeLevel(g.Seed, depth, g.Diff)
	g.Depth, g.LevelTurn, g.Rolls = depth, 0, 0
	g.Map = string(lv.tiles)
	g.Seen = strings.Repeat("0", W*H)
	g.Items = lv.items
	g.Foes = lv.foes
	for s := range g.Heroes {
		p := lv.starts[s]
		g.Heroes[s].X, g.Heroes[s].Y = p.X, p.Y
	}
	g.look()
}

// pick is seat 1's hero on two tablets: the second hero comes onto the second start.
func (g *state) pick(kind string) {
	g.Heroes = append(g.Heroes, newHero(kind))
	p := makeLevel(g.Seed, g.Depth, g.Diff).starts[1]
	g.Heroes[1].X, g.Heroes[1].Y = p.X, p.Y
	g.look()
	g.say(1, "You play the "+strings.ToLower(g.Heroes[1].kind().Name)+".",
		"{1} plays the "+strings.ToLower(g.Heroes[1].kind().Name)+".")
}

// ---- Words ----

// say adds a line about hero w: me for w's own tablet, it for the others; "{h}" in both is hero w's seat and
// "{p}" the other seat.
func (g *state) say(w int, me, it string) {
	if w >= 0 {
		h, p := "{"+strconv.Itoa(w)+"}", "{"+strconv.Itoa(1-w)+"}"
		me = strings.ReplaceAll(strings.ReplaceAll(me, "{h}", h), "{p}", p)
		it = strings.ReplaceAll(strings.ReplaceAll(it, "{h}", h), "{p}", p)
	} else {
		me = it
	}
	g.Log = append(g.Log, line{W: w, Me: me, It: it})
	if g.Fresh < maxLog {
		g.Fresh++
	}
	if len(g.Log) > maxLog {
		g.Log = g.Log[len(g.Log)-maxLog:]
	}
}

// ---- Dice ----

// roll is one die of n sides, from the dungeon number, the depth and the count of rolls: a save and a load roll
// the same dice. The stream is the game of two's own.
func (g *state) roll(n int) int {
	r := kit.Rand(uint64(g.Seed)<<4|uint64(g.Depth), uint64(g.Rolls)+1+0x6475<<32)
	g.Rolls++
	return 1 + r.IntN(n)
}

// ---- Places ----

func (g *state) other(s int) *hero { return &g.Heroes[1-s] }

func (g *state) heroAt(p pos) int {
	for s := range g.Heroes {
		if g.Heroes[s].at() == p {
			return s
		}
	}
	return -1
}

func (g *state) foeAt(p pos) int {
	for k, f := range g.Foes {
		if f.X == p.X && f.Y == p.Y {
			return k
		}
	}
	return -1
}

func (g *state) itemAt(p pos) int {
	for k, it := range g.Items {
		if it.X == p.X && it.Y == p.Y {
			return k
		}
	}
	return -1
}

func (g *state) setTile(p pos, t byte) {
	m := []byte(g.Map)
	m[p.Index()] = t
	g.Map = string(m)
}

func foePos(f Foe) pos { return pos{X: f.X, Y: f.Y} }

// ---- Sight ----

// sightOf is what hero s sees now.
func (g *state) sightOf(s int) []bool {
	h := &g.Heroes[s]
	return deephalls.Sight(g.Map, h.at(), h.kind().Sight)
}

// visible is the shared sight: a tile is in sight when either hero sees it.
func (g *state) visible() []bool {
	v := g.sightOf(0)
	for s := 1; s < len(g.Heroes); s++ {
		for i, ok := range g.sightOf(s) {
			v[i] = v[i] || ok
		}
	}
	return v
}

// look adds what the heroes see to the shared map; a scout spots the traps near the scout, for both.
func (g *state) look() []bool {
	v := g.visible()
	seen, m := []byte(g.Seen), []byte(g.Map)
	for i, ok := range v {
		if !ok {
			continue
		}
		seen[i] = '1'
		if m[i] != tTrap {
			continue
		}
		for s := range g.Heroes {
			h := &g.Heroes[s]
			if h.kind().SeesTraps && deephalls.Dist(deephalls.At(i), h.at()) <= 3 && g.sightOf(s)[i] {
				m[i] = tFoundTrap
				g.say(s, "You spot a trap.", "{h} spots a trap.")
				break
			}
		}
	}
	g.Seen, g.Map = string(seen), string(m)
	return v
}

func (g *state) foesInSight(v []bool) bool {
	for _, f := range g.Foes {
		if v[foePos(f).Index()] {
			return true
		}
	}
	return false
}

func (g *state) anyFallen() bool {
	for s := range g.Heroes {
		if g.Heroes[s].fallen() {
			return true
		}
	}
	return false
}

// ---- Actions ----

// The keys of an action; exactly one per action.
var actionKeys = []string{"hero", "go", "down", "rest", "use", "give", "follow", "lead", "back", "again"}

// readAction reads exactly one key and its value: a hero kind, a tile, a pack slot or true.
func readAction(raw json.RawMessage) (key string, p pos, n int, kind string, err error) {
	var m map[string]json.RawMessage
	if err := kit.Decode(raw, &m); err != nil {
		return "", p, 0, "", kit.Errorf("bad action: %v", err)
	}
	if len(m) != 1 {
		return "", p, 0, "", kit.Errorf("one action at a time")
	}
	for k, v := range m {
		key = k
		switch k {
		case "hero":
			if err := kit.Decode(v, &kind); err != nil || kind == "" {
				return "", p, 0, "", kit.Errorf("a hero is a name")
			}
		case "go":
			var xy []int
			if err := kit.Decode(v, &xy); err != nil || len(xy) != 2 {
				return "", p, 0, "", kit.Errorf("a tile is two numbers")
			}
			p = pos{X: xy[0], Y: xy[1]}
			if !p.In() {
				return "", p, 0, "", kit.Errorf("that is off the map")
			}
		case "use", "give":
			if err := kit.Decode(v, &n); err != nil {
				return "", p, 0, "", kit.Errorf("a pack slot is a number")
			}
			if n < 0 || n >= deephalls.PackMax {
				return "", p, 0, "", kit.Errorf("no such pack slot")
			}
		case "down", "rest", "follow", "lead", "back", "again":
			var b bool
			if err := kit.Decode(v, &b); err != nil || !b {
				return "", p, 0, "", kit.Errorf("bad action")
			}
		default:
			return "", p, 0, "", kit.Errorf("no such action")
		}
	}
	return key, p, n, kind, nil
}

// Act is the action on one tablet: it acts for the seat whose turn it is; Take over for the following hero.
func (g *state) Act(raw json.RawMessage) error {
	seat := g.Seat
	if g.Mode == "two" && len(g.Heroes) == 2 {
		if key, _, _, _, err := readAction(raw); err == nil && key == "back" {
			for s := range g.Heroes {
				if g.Heroes[s].Follow {
					seat = s
				}
			}
		}
	}
	return g.ActFor(seat, raw)
}

func (g *state) ActFor(seat int, raw json.RawMessage) error {
	if seat != 0 && seat != 1 {
		return kit.Errorf("no such seat")
	}
	key, p, n, kind, err := readAction(raw)
	if err != nil {
		return err
	}
	if g.Over != "" {
		if key != "again" {
			return kit.Errorf("this run is over: start a new one")
		}
		return g.again(seat)
	}
	if key == "again" {
		return kit.Errorf("the run is not over yet")
	}
	if len(g.Heroes) < 2 {
		if key != "hero" {
			return kit.Errorf("the second hero is not picked yet")
		}
		if seat != 1 {
			return kit.Errorf("the second tablet picks the second hero")
		}
		if _, ok := deephalls.HeroOf(kind); !ok {
			return kit.Errorf("no such hero")
		}
		c := g.clone()
		c.Fresh = 0
		c.pick(kind)
		*g = *c
		return nil
	}
	if key == "hero" {
		return kit.Errorf("both heroes are picked")
	}
	switch key {
	case "lead", "back":
	default:
		if seat != g.Seat {
			return kit.Errorf("it is not your turn")
		}
	}
	c := g.clone()
	c.Fresh = 0
	for k := range c.Foes {
		c.Foes[k].FX, c.Foes[k].FY = c.Foes[k].X, c.Foes[k].Y
	}
	switch key {
	case "go":
		err = c.goTo(seat, p)
	case "down":
		err = c.down(seat)
	case "rest":
		err = c.rest(seat)
	case "use":
		err = c.use(seat, n)
	case "give":
		err = c.give(seat, n)
	case "follow":
		err = c.follow(seat, false)
	case "lead":
		err = c.follow(seat, true)
	case "back":
		err = c.back(seat)
	}
	if err != nil {
		return err
	}
	*g = *c
	return nil
}

func (g *state) clone() *state {
	c := *g
	c.Heroes = make([]hero, len(g.Heroes))
	for s, h := range g.Heroes {
		h.Pack = append([]string{}, h.Pack...)
		c.Heroes[s] = h
	}
	c.Items = append([]Item{}, g.Items...)
	c.Foes = append([]Foe{}, g.Foes...)
	c.Log = append([]line{}, g.Log...)
	c.Hall = append([]Run{}, g.Hall...)
	return &c
}

// again: a new run with the same heroes, a new dungeon number and the same danger. On two tablets both
// seats ask; on one tablet one ask starts it.
func (g *state) again(seat int) error {
	g.Again[seat] = true
	if g.Mode == "linked" && !(g.Again[0] && g.Again[1]) {
		return nil
	}
	// The next dungeon is drawn from the hidden salt, not counted on and not drawn from what the Hall shows:
	// the Hall holds the last run's number and ticks, and a number made of those would tell the map of the
	// run that is on. Each new run draws a new salt from the old one.
	salt := nextSalt(g.Salt, g.Seed, g.Turn, g.Rolls)
	kinds := []string{g.Heroes[0].Kind, g.Heroes[len(g.Heroes)-1].Kind}
	*g = *fresh(g.Mode, pickSeed(salt, deephalls.MaxSeed), g.Diff, kinds, append([]Run{}, g.Hall...))
	g.Salt = salt
	return nil
}

// nextSalt is the salt of the run after one with this salt, dungeon number, ticks and count of dice rolled on
// the last level. The roll count is in no view, so even a salt of 0 (a save from before the salt) does not let
// the next number be worked out from what the Hall shows. Each input has its own bits: the salt the low 53 of
// the first word, the low 11 bits of the rolls (at most 2^30, as Load checks) above it; the ticks (at most
// 12,000) the low 20 bits of the second word, the dungeon number (below 2^20) the next 20, the rest of the
// rolls the top 24.
func nextSalt(salt int64, seed, ticks, rolls int) int64 {
	r := uint64(rolls)
	return kit.Rand(uint64(salt)|r<<53, uint64(seed)<<20|uint64(ticks)|r>>11<<40).Int64N(saltMax)
}

// pickSeed draws a dungeon number 1..n from a salt.
func pickSeed(salt int64, n int) int { return 1 + kit.Rand(uint64(salt), 0x6475<<32).IntN(n) }

// pass ends seat's action: the turn goes to the other seat, unless that hero is fallen or follows.
func (g *state) pass(seat int) {
	if g.Over != "" {
		return
	}
	me, o := &g.Heroes[seat], g.other(seat)
	switch {
	case me.fallen():
		g.Seat = 1 - seat
	case o.fallen() || o.Follow:
		g.Seat = seat
	default:
		g.Seat = 1 - seat
	}
}

// ---- Follow ----

// follow: the other hero follows seat's hero. From the waiting seat (lead) the turn comes to seat at once.
func (g *state) follow(seat int, lead bool) error {
	me, o := &g.Heroes[seat], g.other(seat)
	if me.fallen() {
		return kit.Errorf("a fallen hero leads nobody")
	}
	if me.Follow {
		return kit.Errorf("you follow: take over first")
	}
	if o.fallen() {
		return kit.Errorf("a fallen hero can not follow")
	}
	if o.Follow {
		return kit.Errorf("that hero follows you already")
	}
	if lead && seat == g.Seat {
		return kit.Errorf("it is your turn: use Follow me")
	}
	if !lead && seat != g.Seat {
		return kit.Errorf("it is not your turn")
	}
	o.Follow = true
	g.Seat = seat
	if lead {
		g.say(seat, "You lead both heroes.", "{h} leads both heroes.")
	} else {
		g.say(1-seat, "Your hero follows {p}.", "{h} follows {p}.")
	}
	return nil
}

// back: the following seat takes its hero back; no tick passes.
func (g *state) back(seat int) error {
	me := &g.Heroes[seat]
	if !me.Follow {
		return kit.Errorf("your hero does not follow")
	}
	me.Follow = false
	g.say(seat, "You take your hero back.", "{h} takes the hero back.")
	return nil
}

// ---- One tick ----

// done ends a tick of seat's hero: the clock ticks, then a hero who follows seat's hero acts by itself, one
// tick of its own.
func (g *state) done(seat int) {
	g.tick()
	o := g.other(seat)
	if g.Over == "" && o.Follow && !o.fallen() && !g.Heroes[seat].fallen() {
		g.followerActs(1 - seat)
		g.tick()
	}
}

// tick is one tick of the clock: the foes act, the heroes see and mend, a wandering foe may come.
func (g *state) tick() {
	if g.Over != "" {
		return
	}
	g.Turn++
	g.LevelTurn++
	g.foesAct()
	v := g.look() // also when the foes ended the run: the last sight goes on the map
	if g.Over != "" {
		return
	}
	inSight := g.foesInSight(v)
	for s := range g.Heroes {
		h := &g.Heroes[s]
		if h.fallen() {
			continue
		}
		if !inSight && h.HP < h.MaxHP {
			h.Mend++
			if h.Mend >= h.kind().Mend {
				h.HP++
				h.Mend = 0
			}
		} else {
			h.Mend = 0
		}
	}
	k := knobs[g.Diff]
	if g.LevelTurn%k.WanderEach == 0 && len(g.Foes) < deephalls.WanderMax {
		g.wander(v)
	}
	if g.Turn >= maxTicks {
		g.end("loss", "the long dark")
	}
}

// wander brings one awake foe onto a floor tile out of sight, far from both heroes.
func (g *state) wander(v []bool) {
	var free []pos
	for i := range g.Map {
		p := deephalls.At(i)
		if g.Map[i] != tFloor || v[i] || g.foeAt(p) >= 0 || g.itemAt(p) >= 0 || g.heroAt(p) >= 0 {
			continue
		}
		far := true
		for s := range g.Heroes {
			far = far && deephalls.Dist(p, g.Heroes[s].at()) >= 6
		}
		if far {
			free = append(free, p)
		}
	}
	if len(free) == 0 {
		return
	}
	p := free[g.roll(len(free))-1]
	kind := deephalls.PickFoe(kit.Rand(uint64(g.Seed), uint64(g.Turn)+0x6475<<32), g.Depth)
	g.Foes = append(g.Foes, deephalls.NewFoe(kind, p, g.Diff, true))
}

// fall: hero s fell. Follow ends; when both heroes are down the run is lost.
func (g *state) fall(s int) {
	h := &g.Heroes[s]
	h.HP, h.Follow, h.Mend = 0, false, 0
	g.other(s).Follow = false
	if g.other(s).fallen() {
		g.say(s, "You fall too.", "{h} falls too.") // nobody is left to help up
		g.end("loss", "both heroes fell")
		return
	}
	g.say(s, "You fall. {p} can help you up.", "{h} falls. {p} can help {h} up.")
}

func (g *state) end(over, cause string) {
	g.Over, g.Cause = over, cause
	// The last look: a run can end in the middle of a step (the stone lifted, the last hero on a trap), before
	// the tick that looks. Without it the hero stands in sight that is not on the map: such a save is refused
	// ("sight"), and so are both views. It says nothing: the line of the end stays the last one.
	log, n := g.Log, g.Fresh
	g.look()
	g.Log, g.Fresh = log, n
	for s := range g.Heroes {
		g.Heroes[s].Follow = false
	}
	r := Run{Seed: g.Seed, Won: over == "win", Diff: g.Diff, Depth: g.Depth, Turns: g.Turn, Gold: g.Gold, Cause: cause}
	for s := range g.Heroes {
		r.Heroes[s] = g.Heroes[s].Kind
	}
	g.Hall = append([]Run{r}, g.Hall...)
	if len(g.Hall) > deephalls.MaxHall {
		g.Hall = g.Hall[:deephalls.MaxHall]
	}
}
