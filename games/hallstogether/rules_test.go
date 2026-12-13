package hallstogether

import (
	"encoding/json"
	"strings"
	"testing"

	"gamespaper/games/deephalls"
	"gamespaper/kit"
)

// Heroes: each seat plays a soldier, a scout or a healer; two of the same are allowed.
func TestTwoOfTheSameHero(t *testing.T) {
	for _, k := range []string{"soldier", "scout", "healer"} {
		g, err := newGame(json.RawMessage(`{"heroes":["`+k+`","`+k+`"],"seed":5}`), kit.Rand(1, 1))
		if err != nil {
			t.Fatal(k, err)
		}
		s := g.(*state)
		hk, _ := deephalls.HeroOf(k)
		for _, h := range s.Heroes {
			if h.Kind != k || h.HP != hk.HP || h.Guard != hk.Guard || len(h.Pack) != len(hk.Pack) {
				t.Fatalf("%s: %+v", k, h)
			}
		}
	}
}

// Seat 0 picks the danger and the dungeon number; bad options are refused.
func TestOptions(t *testing.T) {
	g, err := newGame(json.RawMessage(`{"heroes":["healer","soldier"],"diff":2,"seed":4711}`), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	s := g.(*state)
	if s.Diff != 2 || s.Seed != 4711 || s.Mode != "two" || s.Heroes[0].Kind != "healer" || s.Heroes[1].Kind != "soldier" {
		t.Fatalf("%+v", s)
	}
	for _, o := range []string{`{"mode":"tablet"}`, `{"heroes":["soldier"]}`, `{"heroes":["soldier","king"]}`,
		`{"heroes":["soldier","scout","healer"]}`, `{"diff":3}`, `{"diff":-1}`, `{"seed":0}`, `{"seed":1000000}`,
		`{"mode":"linked","heroes":["soldier","scout"]}`, `{"mode":"linked","heroes":[]}`, `{"x":1}`, `[1]`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("options %s passed", o)
		}
	}
}

// Turns: seat 0 acts first; after each action the turn passes; an action from the wrong seat is refused.
func TestTurnsPass(t *testing.T) {
	g := hand(t, "soldier", "scout",
		"#########",
		"#@&.....#",
		"#.......#",
		"#########")
	if g.Seat != 0 || g.FirstSeat() != 0 {
		t.Fatal("seat 0 starts")
	}
	refused(t, g, 1, goAct(at(2, 2)), "seat 1 out of turn")
	mustAct(t, g, 0, goAct(at(1, 2)))
	if g.Seat != 1 {
		t.Fatal("the turn did not pass")
	}
	refused(t, g, 0, goAct(at(2, 1)), "seat 0 out of turn")
	mustAct(t, g, 1, goAct(at(3, 1)))
	if g.Seat != 0 {
		t.Fatal("the turn did not come back")
	}
}

// The turn stays with the same seat while the other hero is fallen.
func TestTurnStaysWhileFallen(t *testing.T) {
	g := hand(t, "soldier", "scout",
		"#########",
		"#@&.....#",
		"#########")
	g.Heroes[1].HP = 0
	mustAct(t, g, 0, goAct(at(1, 1)))
	mustAct(t, g, 0, goAct(at(1, 1)))
	if g.Seat != 0 {
		t.Fatal("the turn went to a fallen hero")
	}
	refused(t, g, 1, goAct(at(3, 1)), "a fallen hero's seat")
}

// One clock: a step, a wait, a strike is one tick each; the foes act after every tick.
func TestOneClock(t *testing.T) {
	g := hand(t, "soldier", "scout",
		"################",
		"#@&...........##",
		"################")
	foe(g, 0, at(12, 1))
	mustAct(t, g, 0, goAct(at(1, 1)))
	if g.Turn != 1 || g.Foes[0].X != 11 {
		t.Fatalf("a wait: tick %d, foe at %d", g.Turn, g.Foes[0].X)
	}
	mustAct(t, g, 1, goAct(at(3, 1)))
	if g.Turn != 2 || g.Foes[0].X != 10 {
		t.Fatalf("a step: tick %d, foe at %d", g.Turn, g.Foes[0].X)
	}
}

// A far walk is many ticks; it stops when the other hero is hurt.
func TestFarWalkStopsWhenPartnerIsHurt(t *testing.T) {
	g := hand(t, "soldier", "soldier",
		"################",
		"#@.............#",
		"################",
		"#&.#############",
		"################")
	g.Seen = strings.Repeat("1", W*H)
	g.Heroes[1].Guard = 0
	g.Heroes[1].MaxHP, g.Heroes[1].HP = 99, 99
	mustAct(t, g, 0, goAct(at(14, 1)))
	if g.Heroes[0].X != 14 || g.Turn != 13 {
		t.Fatalf("a free walk of 13 steps: at %d after %d ticks", g.Heroes[0].X, g.Turn)
	}
	// A foe out of hero 0's sight strikes hero 1 (on a tile of its own, behind a wall): the walk stops.
	g.Seat = 0
	foe(g, 0, at(2, 3))
	g.Foes[0].Kind = 0
	start := g.Turn
	mustAct(t, g, 0, goAct(at(1, 1)))
	if g.Heroes[0].X == 1 {
		t.Fatal("the walk went on while the other hero was struck")
	}
	if g.Heroes[1].HP == 99 && g.Turn-start == 13 {
		t.Fatal("no strike and no stop")
	}
	if g.Heroes[1].HP < 99 && g.Turn-start > 13 {
		t.Fatal("too many ticks")
	}
}

// Sight is shared: a tile one hero sees is in sight for both, and the remembered map is one.
func TestSharedSight(t *testing.T) {
	g := hand(t, "soldier", "soldier",
		"##################",
		"#@...............#",
		"##################",
		"#&...............#",
		"##################")
	g.Seen = strings.Repeat("0", W*H)
	g.look()
	v0, v1 := viewOf(g, 0), viewOf(g, 1)
	if v0.Cells[at(2, 3).Index()][1] != 'v' || v1.Cells[at(2, 1).Index()][1] != 'v' {
		t.Fatal("a tile one hero sees is not in sight for the other")
	}
	for i := range v0.Cells {
		if v0.Cells[i][:2] != v1.Cells[i][:2] {
			t.Fatal("the two seats see different maps at", deephalls.At(i))
		}
	}
	if v0.Cells[at(1, 1).Index()][2] != '@' || v0.Cells[at(1, 3).Index()][2] != '&' ||
		v1.Cells[at(1, 1).Index()][2] != '&' || v1.Cells[at(1, 3).Index()][2] != '@' {
		t.Fatal("each seat sees its own hero as @ and the other as &")
	}
}

// A scout finds traps near the scout, for both heroes.
func TestScoutFindsTrapsForBoth(t *testing.T) {
	g := hand(t, "soldier", "scout",
		"##################",
		"#@..........&.T..#",
		"##################")
	g.look()
	if g.Map[at(14, 1).Index()] != tFoundTrap {
		t.Fatal("the scout did not find the trap two tiles away")
	}
	if viewOf(g, 0).Cells[at(14, 1).Index()][0] != tFoundTrap {
		t.Fatal("the soldier's view does not show the scout's trap")
	}
	g = hand(t, "scout", "soldier",
		"##################",
		"#@..........&.T..#",
		"##################")
	g.look()
	if g.Map[at(14, 1).Index()] != tTrap {
		t.Fatal("a scout far away found a trap")
	}
	// Three steps is the reach: a trap at three is found, a trap at four is not.
	for _, c := range []struct {
		row  string
		want byte
	}{{"#@&..T.....#", tFoundTrap}, {"#@&...T....#", tTrap}} {
		g = hand(t, "soldier", "scout", "############", c.row, "############")
		g.look()
		if got := g.Map[strings.IndexByte(c.row, 'T')+W]; got != c.want {
			t.Fatalf("%s: the trap is %q, want %q", c.row, got, c.want)
		}
	}
}

// A light scroll lights the level for both heroes.
func TestLightScrollForBoth(t *testing.T) {
	g := hand(t, "scout", "soldier",
		"##################",
		"#@&..#.....T.....#",
		"##################")
	slot := -1
	for k, p := range g.Heroes[0].Pack {
		if p == "light" {
			slot = k
		}
	}
	mustAct(t, g, 0, `{"use":`+string(rune('0'+slot))+`}`)
	v := viewOf(g, 1)
	if v.Cells[at(12, 1).Index()][0] != '.' || v.Cells[at(11, 1).Index()][0] != tFoundTrap {
		t.Fatal("the light scroll did not light the level for the other seat")
	}
}

// Foes wake when they see either standing hero within notice; a fallen hero wakes none.
func TestFoesWakeForEitherHero(t *testing.T) {
	g := hand(t, "soldier", "soldier",
		"##################",
		"#@#.............&#",
		"##################")
	foe(g, 0, at(13, 1))
	g.Foes[0].Awake = false
	mustAct(t, g, 0, goAct(at(1, 1)))
	if !g.Foes[0].Awake {
		t.Fatal("a foe three tiles from hero 1 slept on")
	}
	g = hand(t, "soldier", "soldier",
		"##################",
		"#@#.............&#",
		"##################")
	foe(g, 0, at(13, 1))
	g.Foes[0].Awake = false
	g.Heroes[1].HP = 0
	mustAct(t, g, 0, goAct(at(1, 1)))
	if g.Foes[0].Awake {
		t.Fatal("a fallen hero woke a foe")
	}
}

// Foes walk towards the nearest standing hero; a tie goes to seat 0.
func TestFoesWalkToNearestHero(t *testing.T) {
	g := hand(t, "soldier", "soldier",
		"###################",
		"#@...............&#",
		"###################")
	foe(g, 0, at(12, 1))
	mustAct(t, g, 0, goAct(at(1, 1)))
	if g.Foes[0].X != 13 {
		t.Fatal("the foe did not go to the nearer hero 1:", g.Foes[0].X)
	}
	g = hand(t, "soldier", "soldier",
		"###################",
		"#@...............&#",
		"###################")
	foe(g, 0, at(9, 1))
	mustAct(t, g, 0, goAct(at(1, 1)))
	if g.Foes[0].X != 8 {
		t.Fatal("a tie did not go to seat 0:", g.Foes[0].X)
	}
	// A fallen hero is ignored: the foe walks past to the standing one.
	g = hand(t, "soldier", "soldier",
		"###################",
		"#@...............&#",
		"###################")
	foe(g, 0, at(12, 1))
	g.Heroes[1].HP = 0
	mustAct(t, g, 0, goAct(at(1, 1)))
	if g.Foes[0].X != 11 {
		t.Fatal("the foe went to the fallen hero:", g.Foes[0].X)
	}
}

// A foe next to both heroes strikes the one with less health; a tie goes to seat 0.
func TestFoeStrikesTheWeaker(t *testing.T) {
	for _, c := range []struct{ hp0, hp1, want int }{{10, 5, 1}, {5, 10, 0}, {8, 8, 0}} {
		g := hand(t, "soldier", "soldier",
			"#####",
			"#@.&#",
			"#####")
		foe(g, 0, at(2, 1))
		g.Heroes[0].HP, g.Heroes[1].HP = c.hp0, c.hp1
		g.Heroes[0].Guard, g.Heroes[1].Guard = 0, 0
		setDie(t, g, 4)
		g.foesAct()
		hurt := []bool{g.Heroes[0].HP < c.hp0, g.Heroes[1].HP < c.hp1}
		if !hurt[c.want] || hurt[1-c.want] {
			t.Fatalf("health %d and %d: the foe struck %v, want hero %d", c.hp0, c.hp1, hurt, c.want)
		}
	}
	// A fallen hero next to a foe is not struck, and the foe never stands on it.
	g := hand(t, "soldier", "soldier",
		"######",
		"#&.@.#",
		"######")
	foe(g, 0, at(2, 1))
	g.Heroes[1].HP = 0
	g.Heroes[0].Guard = 0
	for k := 0; k < 30; k++ {
		g.foesAct()
		if g.Heroes[1].HP != 0 {
			t.Fatal("a fallen hero was struck")
		}
		if g.Foes[0].X == 1 {
			t.Fatal("a foe stood on a fallen hero")
		}
		if g.Over != "" {
			break
		}
	}
}

// Fallen: health 0; the hero stays on its tile with its pack; both fallen is a loss.
func TestFallenAndBothFall(t *testing.T) {
	g := hand(t, "soldier", "healer",
		"#######",
		"#@&...#",
		"#######")
	foe(g, 0, at(3, 1))
	g.Heroes[1].HP = 1
	g.Heroes[1].Guard = 0
	setDie(t, g, 6)
	mustAct(t, g, 0, goAct(at(1, 1)))
	h := g.Heroes[1]
	if !h.fallen() || h.X != 2 || len(h.Pack) != 2 || g.Over != "" {
		t.Fatalf("hero 1 did not fall in place with its pack: %+v", h)
	}
	if !strings.Contains(strings.Join(linesAbout(g, 1), " "), "{1} falls.") {
		t.Fatal("no line of the fall:", g.Log)
	}
	if g.Seat != 0 {
		t.Fatal("the turn went to the fallen hero")
	}
	g2 := hand(t, "soldier", "healer",
		"#######",
		"#@.&..#",
		"#######")
	foe(g2, 0, at(2, 1))
	g2.Heroes[1].HP = 0
	g2.Heroes[0].HP, g2.Heroes[0].Guard = 1, 0
	setDie(t, g2, 6)
	mustAct(t, g2, 0, goAct(at(1, 1)))
	if g2.Over != "loss" || g2.Cause != "both heroes fell" {
		t.Fatalf("both fallen: over %q cause %q", g2.Over, g2.Cause)
	}
	if over, w := g2.Outcome(); !over || w != -1 {
		t.Fatal("the outcome of a loss is over, no winner")
	}
}

// Help up: a step onto the fallen partner next to you, one tick: a third of the most health, at least 3; a
// healer helps up with half. There is no limit.
func TestHelpUp(t *testing.T) {
	for _, c := range []struct {
		helper string
		max    int
		want   int
	}{{"soldier", 22, 7}, {"scout", 6, 3}, {"healer", 22, 11}} {
		g := hand(t, c.helper, "soldier",
			"#######",
			"#@&...#",
			"#######")
		for n := 0; n < 3; n++ {
			g.Seat = 0
			g.Heroes[1].HP, g.Heroes[1].MaxHP = 0, c.max
			tick := g.Turn
			mustAct(t, g, 0, goAct(at(2, 1)))
			if g.Heroes[1].HP != c.want || g.Turn != tick+1 || g.Heroes[0].X != 1 {
				t.Fatalf("%s helps up hero of %d: health %d after %d ticks", c.helper, c.max, g.Heroes[1].HP, g.Turn-tick)
			}
			if g.Seat != 1 {
				t.Fatal("the hero helped up does not get the next turn")
			}
		}
	}
	g := hand(t, "soldier", "soldier",
		"#######",
		"#@.&..#",
		"#######")
	g.Heroes[1].HP = 0
	g.Seen = strings.Repeat("1", W*H)
	refused(t, g, 0, goAct(at(3, 1)), "help up from two tiles away")
	g.Heroes[1].HP = 5
	refused(t, g, 0, goAct(at(3, 1)), "a step onto a standing hero")
}

// Give: a thing from the pack to the partner next to you, with room in its pack; one tick.
func TestGive(t *testing.T) {
	g := hand(t, "healer", "soldier",
		"#######",
		"#@&...#",
		"#######")
	if !viewOf(g, 0).Beside || !viewOf(g, 1).Beside {
		t.Fatal("the view does not say that the heroes stand next to each other")
	}
	mustAct(t, g, 0, `{"give":0}`)
	if len(g.Heroes[0].Pack) != 1 || len(g.Heroes[1].Pack) != 2 || g.Heroes[1].Pack[1] != "potion" || g.Turn != 1 {
		t.Fatalf("give: %v %v tick %d", g.Heroes[0].Pack, g.Heroes[1].Pack, g.Turn)
	}
	g.Seat = 0
	refused(t, g, 0, `{"give":1}`, "an empty slot")
	g.Heroes[1].Pack = []string{"potion", "potion", "potion", "potion", "potion", "potion", "potion", "potion"}
	refused(t, g, 0, `{"give":0}`, "a full pack")
	g.Heroes[1].Pack = []string{}
	g.Heroes[1].HP = 0
	refused(t, g, 0, `{"give":0}`, "a fallen partner")
	g.Heroes[1].HP = 5
	g.Heroes[1].X = 4
	refused(t, g, 0, `{"give":0}`, "a partner two tiles away")
	if viewOf(g, 0).Beside {
		t.Fatal("the view says next to each other, two tiles apart")
	}
	// Next to is one step away: not across a wall's corner, for give as for help up.
	g = hand(t, "healer", "soldier",
		"#####",
		"#@#.#",
		"#.&.#",
		"#####")
	refused(t, g, 0, `{"give":0}`, "a gift round a corner")
	// The view says so too: the page rests Give there and the tablet's own player does not try it.
	if viewOf(g, 0).Beside || viewOf(g, 1).Beside {
		t.Fatal("the view says next to each other round a corner")
	}
	g.Heroes[1].HP = 0
	refused(t, g, 0, goAct(at(2, 2)), "help up round a corner")
	g.Heroes[1].HP = 5
	mustAct(t, g, 0, goAct(at(1, 2)))
	mustAct(t, g, 1, goAct(at(2, 2)))
	if !viewOf(g, 0).Beside {
		t.Fatal("the view does not say next to each other on the next tile")
	}
	mustAct(t, g, 0, `{"give":0}`)
	if len(g.Heroes[1].Pack) != 2 {
		t.Fatal("a gift from the next tile did not arrive")
	}
	// A diagonal over open floor is one step.
	g = hand(t, "healer", "soldier",
		"#####",
		"#@..#",
		"#.&.#",
		"#####")
	if !viewOf(g, 0).Beside {
		t.Fatal("the view does not say next to each other on an open diagonal")
	}
	mustAct(t, g, 0, `{"give":0}`)
	// While seat 1 picks its hero nobody stands next to anybody.
	if p := fresh("linked", 7, 0, []string{"healer"}, []Run{}); viewOf(p, 0).Beside {
		t.Fatal("one hero stands next to nobody")
	}
}

// Side by side: both heroes next to the same foe, each able to step on it: each strike adds 1 to the die.
func TestSideBySide(t *testing.T) {
	// The beetle's guard is 5; the soldier's might 2. A die of 3 misses alone and hits side by side.
	try := func(rows ...string) bool {
		g := hand(t, "soldier", "soldier", rows...)
		foe(g, 4, at(2, 2))
		setDie(t, g, 3)
		mustAct(t, g, 0, goAct(at(2, 2)))
		return len(g.Foes) == 0 || g.Foes[0].HP < foeMax(4, 0)
	}
	if try("#######",
		"#@....#",
		"#.....#",
		"#.....#",
		"#...&.#",
		"#######") {
		t.Fatal("a die of 3 hit alone")
	}
	if !try("#######",
		"#@....#",
		"#.....#",
		"#.&...#",
		"#######") {
		t.Fatal("a die of 3 missed side by side")
	}
	// Hero 1 next to the foe but round a corner it can not cut: no help.
	if try("#######",
		"#@....#",
		"#..####",
		"###&..#",
		"#######") {
		t.Fatal("a hero who can not step onto the foe helped")
	}
	// A fallen hero next to the foe does not help.
	g := hand(t, "soldier", "soldier",
		"#######",
		"#@....#",
		"#.....#",
		"#.&...#",
		"#######")
	g.Heroes[1].HP = 0
	foe(g, 4, at(2, 2))
	setDie(t, g, 3)
	mustAct(t, g, 0, goAct(at(2, 2)))
	if g.Foes[0].HP < foeMax(4, 0) {
		t.Fatal("a fallen hero helped")
	}
}

// Down: one hero on the stairs, the other on them or next to them, both standing. Both go down, heal in full
// and gain 2 most health.
func TestDownTogether(t *testing.T) {
	g := hand(t, "soldier", "scout",
		"##########",
		"#@>.....&#",
		"##########")
	mustAct(t, g, 0, goAct(at(2, 1)))
	mustAct(t, g, 1, goAct(at(8, 1)))
	if g.Heroes[0].X != 2 {
		t.Fatal("no step onto the stairs")
	}
	refused(t, g, 0, `{"down":true}`, "the other hero far from the stairs")
	// A tap on the hero on the stairs without the partner is a wait.
	mustAct(t, g, 0, goAct(at(2, 1)))
	if g.Depth != 1 {
		t.Fatal("a tap on the stairs went down alone")
	}
	g.Heroes[1].X = 3
	g.Heroes[1].HP = 0
	g.Seat = 0
	refused(t, g, 0, `{"down":true}`, "a fallen partner next to the stairs")
	g.Heroes[1].HP = 4
	g.Heroes[0].HP = 2
	refused(t, g, 1, `{"down":true}`, "seat 1 out of turn")
	mustAct(t, g, 0, `{"down":true}`)
	if g.Depth != 2 || g.Heroes[0].HP != 24 || g.Heroes[0].MaxHP != 24 || g.Heroes[1].HP != 18 || g.Heroes[1].MaxHP != 18 {
		t.Fatalf("down: depth %d, %+v", g.Depth, g.Heroes)
	}
	lv := makeLevel(g.Seed, 2, g.Diff)
	if g.Heroes[0].at() != lv.starts[0] || g.Heroes[1].at() != lv.starts[1] {
		t.Fatal("the heroes are not at the two starts")
	}
	// The partner on the stairs and this hero next to them works too, from either seat.
	g = hand(t, "soldier", "scout",
		"##########",
		"#@>&.....#",
		"##########")
	g.Map = strings.Replace(g.Map, "#.>.", "#..>", 1)
	g.Heroes[1].X = 3
	g.setTile(at(2, 1), tFloor)
	g.setTile(at(3, 1), tStairs)
	g.Heroes[0].X = 2
	mustAct(t, g, 0, `{"down":true}`)
	if g.Depth != 2 {
		t.Fatal("down with the partner on the stairs failed")
	}
}

// Gold is shared; the hero who steps on a thing takes it.
func TestGoldSharedThingsTaken(t *testing.T) {
	g := hand(t, "soldier", "scout",
		"########",
		"#@.&...#",
		"########")
	mustAct(t, g, 0, goAct(at(2, 1)))
	g.Items = []Item{{Kind: "gold", X: 5, Y: 1}, {Kind: "potion", X: 4, Y: 1}}
	mustAct(t, g, 1, goAct(at(4, 1)))
	if g.Gold != 0 {
		t.Fatal("gold from nowhere")
	}
	if len(g.Heroes[1].Pack) != 3 || len(g.Heroes[0].Pack) != 1 {
		t.Fatal("the potion did not go to the hero who stepped on it")
	}
	mustAct(t, g, 0, goAct(at(2, 1)))
	mustAct(t, g, 1, goAct(at(5, 1)))
	if g.Gold != 5 {
		t.Fatal("the party's gold is", g.Gold)
	}
	if viewOf(g, 0).Gold != 5 || viewOf(g, 1).Gold != 5 {
		t.Fatal("both seats see one purse")
	}
}

// Rest is a party action: only with no foe in sight and no hero fallen; at most 100 ticks.
func TestRest(t *testing.T) {
	g := hand(t, "soldier", "soldier",
		"##########",
		"#@&......#",
		"##########")
	refused(t, g, 0, `{"rest":true}`, "a rest at full health")
	g.Heroes[0].HP, g.Heroes[0].MaxHP = 1, 99
	g.Heroes[1].HP = 3
	mustAct(t, g, 0, `{"rest":true}`)
	if g.Turn != restMax || g.Heroes[1].HP == 3 {
		t.Fatalf("a long rest: %d ticks", g.Turn)
	}
	g.Seat = 0
	g.Heroes[1].HP = 0
	refused(t, g, 0, `{"rest":true}`, "a rest beside a fallen hero")
	if viewOf(g, 0).CanRest {
		t.Fatal("the page offers Rest beside a fallen hero")
	}
	g.Heroes[1].HP = 3
	if !viewOf(g, 0).CanRest {
		t.Fatal("the page offers no Rest to two hurt heroes with no foe in sight")
	}
	g.Heroes[1].HP = 3
	foe(g, 0, at(6, 1))
	refused(t, g, 0, `{"rest":true}`, "a rest with a foe in sight")
	g.Foes = []Foe{}
	g.Heroes[0].HP, g.Heroes[0].MaxHP = 21, 22
	g.Heroes[1].HP = g.Heroes[1].MaxHP
	tick := g.Turn
	mustAct(t, g, 0, `{"rest":true}`)
	if g.Turn-tick >= restMax || g.Heroes[0].HP != 22 || g.Over != "" {
		t.Fatalf("a rest stops when both are whole: %d ticks", g.Turn-tick)
	}
	// A rest of one tick says one tick; of two, two ticks.
	for n, want := range map[int]string{1: "The heroes rest for 1 tick.", 2: "The heroes rest for 2 ticks."} {
		g.Seat = 0
		g.Heroes[0].HP, g.Heroes[0].Mend = 21, g.Heroes[0].kind().Mend-n
		g.LevelTurn = 1
		mustAct(t, g, 0, `{"rest":true}`)
		if st := viewOf(g, 0).Status; st != want {
			t.Fatalf("a rest of %d: %q", n, st)
		}
	}
}

// Either hero lifting the heart stone wins the run for both.
func TestWinForBoth(t *testing.T) {
	g := hand(t, "soldier", "scout",
		"########",
		"#@..&..#",
		"########")
	g.Depth = Depths
	g.Items = []Item{{Kind: "stone", X: 5, Y: 1}}
	mustAct(t, g, 0, goAct(at(1, 1)))
	mustAct(t, g, 1, goAct(at(5, 1)))
	if g.Over != "win" {
		t.Fatal("no win")
	}
	for s := 0; s < 2; s++ {
		v := viewOf(g, s)
		if !v.Won || v.Lost || v.Seed != 1 || !strings.Contains(v.Story, "heart stone") {
			t.Fatalf("seat %d: %+v", s, v.Story)
		}
	}
	if over, w := g.Outcome(); !over || w != -1 {
		t.Fatal("a win of two is over with no winner seat")
	}
	// One foe is a foe, not "1 foes"; one tick is a tick.
	for kills, want := range map[int]string{0: "slew 0 foes and", 1: "slew 1 foe and", 2: "slew 2 foes and"} {
		g.Heroes[0].Kills, g.Heroes[1].Kills = kills, 0
		if s := viewOf(g, 0).Story; !strings.Contains(s, want) {
			t.Fatalf("%d foes slain: %s", kills, s)
		}
	}
	turn := g.Turn
	for ticks, want := range map[int]string{1: " after 1 tick. Together", 2: " after 2 ticks. Together"} {
		g.Turn = ticks
		if s := viewOf(g, 0).Story; !strings.Contains(s, want) {
			t.Fatalf("%d ticks: %s", ticks, s)
		}
		g.Over, g.Cause = "loss", "the long dark"
		if s := viewOf(g, 0).Story; !strings.Contains(s, strings.Replace(want, ". Together", ". Cause: the long dark. Together", 1)) {
			t.Fatalf("%d ticks, lost: %s", ticks, s)
		}
		g.Over, g.Cause = "win", ""
	}
	g.Turn = turn
	if len(g.Hall) != 1 || !g.Hall[0].Won || g.Hall[0].Heroes != [2]string{"soldier", "scout"} {
		t.Fatal("the hall", g.Hall)
	}
}

// After 12,000 ticks the run ends: the long dark.
func TestTickLimit(t *testing.T) {
	g := hand(t, "soldier", "scout",
		"########",
		"#@..&..#",
		"########")
	g.Turn = maxTicks - 2
	mustAct(t, g, 0, goAct(at(1, 1)))
	if g.Over != "" {
		t.Fatal("ended a tick early")
	}
	mustAct(t, g, 1, goAct(at(4, 1)))
	if g.Over != "loss" || g.Cause != "the long dark" || g.Turn != maxTicks {
		t.Fatalf("tick %d: over %q cause %q", g.Turn, g.Over, g.Cause)
	}
	// A rest stops at the limit too.
	g = hand(t, "soldier", "scout",
		"########",
		"#@..&..#",
		"########")
	g.Turn = maxTicks - 5
	g.Heroes[0].HP = 1
	mustAct(t, g, 0, `{"rest":true}`)
	if g.Over != "loss" || g.Turn != maxTicks {
		t.Fatalf("a rest over the limit: tick %d", g.Turn)
	}
}

// Follow: on its turn a seat asks the other hero to follow; the turn stays; the follower acts after each of
// its leader's ticks; Take over takes it back without a tick. Lead does the same from the waiting seat.
func TestFollowLeadBack(t *testing.T) {
	g := hand(t, "soldier", "scout",
		"################",
		"#@..&..........#",
		"#..............#",
		"################")
	g.Seen = strings.Repeat("1", W*H)
	refused(t, g, 0, `{"back":true}`, "take over without a follower")
	refused(t, g, 0, `{"lead":true}`, "lead on its own turn")
	mustAct(t, g, 0, `{"follow":true}`)
	if !g.Heroes[1].Follow || g.Seat != 0 || g.Turn != 0 {
		t.Fatal("follow: the hero does not follow or a tick passed")
	}
	refused(t, g, 0, `{"follow":true}`, "follow twice")
	mustAct(t, g, 0, goAct(at(10, 1)))
	if g.Seat != 0 || g.Heroes[1].X < 8 {
		t.Fatalf("the follower did not keep up: at %d, leader at %d", g.Heroes[1].X, g.Heroes[0].X)
	}
	tick := g.Turn
	mustAct(t, g, 1, `{"back":true}`)
	if g.Heroes[1].Follow || g.Turn != tick {
		t.Fatal("take over: still following, or a tick passed")
	}
	mustAct(t, g, 0, goAct(at(11, 1)))
	if g.Seat != 1 {
		t.Fatal("after take over the turns alternate again")
	}
	// Lead from the waiting seat: the turn comes to it at once.
	mustAct(t, g, 0, `{"lead":true}`)
	if g.Seat != 0 || !g.Heroes[1].Follow {
		t.Fatal("lead: the turn did not come to the leader")
	}
	// Follow is refused with a fallen partner.
	g.Heroes[1].Follow = false
	g.Heroes[1].HP = 0
	refused(t, g, 0, `{"follow":true}`, "follow with a fallen partner")
	g.Seat = 1
	refused(t, g, 0, `{"lead":true}`, "lead a fallen partner")
}

// The following hero strikes the adjacent foe with the least health, else steps towards its leader, else waits.
func TestFollowerActs(t *testing.T) {
	g := hand(t, "soldier", "soldier",
		"##########",
		"#@.&.....#",
		"##########")
	g.Seen = strings.Repeat("1", W*H)
	mustAct(t, g, 0, `{"follow":true}`)
	g.Foes = []Foe{{Kind: 0, X: 4, Y: 1, HP: 1, Awake: false, FX: -1, FY: -1}}
	setDie(t, g, 6)
	mustAct(t, g, 0, goAct(at(1, 1)))
	if len(g.Foes) != 0 {
		t.Fatal("the follower did not strike the foe next to it")
	}
	g2 := hand(t, "soldier", "soldier",
		"##########",
		"#@...&...#",
		"##########")
	g2.Seen = strings.Repeat("1", W*H)
	mustAct(t, g2, 0, `{"follow":true}`)
	mustAct(t, g2, 0, goAct(at(1, 1)))
	if g2.Heroes[1].X != 4 {
		t.Fatal("the follower did not step towards its leader:", g2.Heroes[1].X)
	}
	for k := 0; k < 5; k++ {
		mustAct(t, g2, 0, goAct(at(1, 1)))
	}
	if g2.Heroes[1].X != 2 {
		t.Fatal("the follower did not stop next to its leader:", g2.Heroes[1].X)
	}
}

// Follow ends when the following hero or its leader falls.
func TestFollowEndsWhenAHeroFalls(t *testing.T) {
	g := hand(t, "soldier", "soldier",
		"##########",
		"#@&......#",
		"##########")
	mustAct(t, g, 0, `{"follow":true}`)
	g.fall(0)
	if g.Heroes[1].Follow {
		t.Fatal("still following a fallen leader")
	}
	g = hand(t, "soldier", "soldier",
		"##########",
		"#@&......#",
		"##########")
	mustAct(t, g, 0, `{"follow":true}`)
	g.fall(1)
	if g.Heroes[1].Follow {
		t.Fatal("a fallen hero still follows")
	}
}

// Again: both seats ask after the end; the same heroes, the next dungeon, the same danger; 999999 wraps to 1.
func TestAgain(t *testing.T) {
	g := hand(t, "healer", "scout",
		"########",
		"#@..&..#",
		"########")
	g.Diff = 2
	refused(t, g, 0, `{"again":true}`, "again before the end")
	g.Seed = deephalls.MaxSeed
	g.end("loss", "the long dark")
	refused(t, g, 1, goAct(at(4, 1)), "a move after the end")
	mustAct(t, g, 1, `{"again":true}`)
	if g.Over == "" || !viewOf(g, 0).OtherAsk || !viewOf(g, 1).Again {
		t.Fatal("one ask started the run on two tablets")
	}
	mustAct(t, g, 0, `{"again":true}`)
	if g.Over != "" || g.Seed < 1 || g.Seed > deephalls.MaxSeed || g.Diff != 2 || g.Heroes[0].Kind != "healer" ||
		g.Heroes[1].Kind != "scout" || len(g.Hall) != 1 || g.Again != [2]bool{} {
		t.Fatalf("again: seed %d diff %d heroes %+v hall %d", g.Seed, g.Diff, g.Heroes, len(g.Hall))
	}
	// On one tablet one ask starts it.
	g.Mode = "two"
	g.end("loss", "the long dark")
	if err := g.Act(json.RawMessage(`{"again":true}`)); err != nil || g.Over != "" {
		t.Fatal("again on one tablet", err)
	}
	// The next dungeon is drawn from the salt: the Hall shows the numbers of the runs before, the view hides
	// the number of the run that is on, and each new run has a new salt.
	seen := map[int]bool{}
	for n := 0; n < 200; n++ {
		last, salt := g.Seed, g.Salt
		g.end("loss", "the long dark")
		if err := g.Act(json.RawMessage(`{"again":true}`)); err != nil {
			t.Fatal(err)
		}
		if g.Seed < 1 || g.Seed > deephalls.MaxSeed {
			t.Fatalf("run %d: dungeon %d after dungeon %d", n, g.Seed, last)
		}
		if g.Salt == salt || g.Salt < 0 || g.Salt >= saltMax {
			t.Fatalf("run %d: the salt %d after the salt %d", n, g.Salt, salt)
		}
		// The number comes from the new salt, out of all the dungeons there are.
		if g.Seed != pickSeed(g.Salt, deephalls.MaxSeed) {
			t.Fatalf("run %d: dungeon %d, the salt draws %d", n, g.Seed, pickSeed(g.Salt, deephalls.MaxSeed))
		}
		if viewOf(g, 0).Seed != 0 || g.Hall[0].Seed != last {
			t.Fatal("the view tells the number of the run that is on, or the Hall lost the last one")
		}
		seen[g.Seed] = true
	}
	if len(seen) < 190 {
		t.Fatalf("200 new runs gave only %d different dungeons", len(seen))
	}
}

// The number of the next dungeon can not be worked out from a view: two tables that differ only in the salt
// show the same on both tablets at the end of a run, and then play different dungeons. (Drawn from the last
// run's number and ticks, which the Hall shows, the next number could be computed off the tablet.)
func TestNextDungeonIsHidden(t *testing.T) {
	differ := 0
	for n := int64(0); n < 20; n++ {
		var views [2]string
		var seeds [2]int
		for k := range views {
			g := fresh("linked", 31, 1, []string{"soldier", "healer"}, []Run{})
			g.Salt = 1000*n + int64(k)
			g.end("loss", "the long dark")
			views[k] = string(viewJSON(t, g, 0)) + string(viewJSON(t, g, 1))
			if strings.Contains(views[k], "salt") {
				t.Fatal("a view holds the salt")
			}
			mustAct(t, g, 0, `{"again":true}`)
			mustAct(t, g, 1, `{"again":true}`)
			seeds[k] = g.Seed
			if got := saveLoad(t, g); got.Salt != g.Salt {
				t.Fatalf("the save lost the salt: %d, was %d", got.Salt, g.Salt)
			}
		}
		if views[0] != views[1] {
			t.Fatal("the salt changes a view")
		}
		if seeds[0] != seeds[1] {
			differ++
		}
	}
	if differ < 19 {
		t.Fatalf("only %d of 20 pairs of salts gave different dungeons", differ)
	}
	// A new game draws its salt, also when the dungeon number is asked for.
	salts := map[int64]bool{}
	for n := uint64(1); n <= 20; n++ {
		gm, err := newGame(json.RawMessage(`{"mode":"two","heroes":["soldier","scout"],"seed":77}`), kit.Rand(n, n))
		if err != nil {
			t.Fatal(err)
		}
		g := gm.(*state)
		if g.Seed != 77 || g.Salt < 0 || g.Salt >= saltMax {
			t.Fatalf("a new game: dungeon %d, salt %d", g.Seed, g.Salt)
		}
		salts[g.Salt] = true
	}
	if len(salts) < 20 {
		t.Fatalf("20 new games drew only %d different salts", len(salts))
	}
}

// A salt of 0 (a save from before the salt) still hides the next dungeon: two tables that differ only in the
// count of dice rolled on the last level, which no view holds, show the same on both tablets at the end of a
// run and then play different dungeons.
func TestNextDungeonHiddenFromSaltZero(t *testing.T) {
	differ := 0
	for n := 0; n < 20; n++ {
		var views [2]string
		var seeds [2]int
		for k := range views {
			g := fresh("linked", 31+n, 1, []string{"soldier", "healer"}, []Run{})
			g.Salt = 0
			g.Rolls = 40 + 7*n + k
			g.end("loss", "the long dark")
			views[k] = string(viewJSON(t, g, 0)) + string(viewJSON(t, g, 1))
			mustAct(t, g, 0, `{"again":true}`)
			mustAct(t, g, 1, `{"again":true}`)
			seeds[k] = g.Seed
			if g.Seed != pickSeed(g.Salt, deephalls.MaxSeed) {
				t.Fatalf("dungeon %d, the salt draws %d", g.Seed, pickSeed(g.Salt, deephalls.MaxSeed))
			}
		}
		if views[0] != views[1] {
			t.Fatal("the roll count changes a view")
		}
		if seeds[0] != seeds[1] {
			differ++
		}
	}
	if differ < 19 {
		t.Fatalf("only %d of 20 pairs of roll counts gave different dungeons", differ)
	}
	// Each input reaches the salt on its own: the roll count's high bits too, and a roll count that a dungeon
	// number or a tick count could mimic does not give the same salt.
	// The roll count is split in two: its low eleven bits go into one half of the seed, the rest into the other.
	// 1 sits in the low part, 2048 in the high part; the two give two salts.
	if nextSalt(0, 31, 500, 1<<11) == nextSalt(0, 31, 500, 1) {
		t.Error("the roll counts 1 and 2048 share a salt")
	}
	// A roll count's high part does not land on the ticks: 1 tick and 0 rolls is not 0 ticks and 2^20 rolls.
	if nextSalt(0, 31, 1, 0) == nextSalt(0, 31, 0, 1<<20) {
		t.Error("1 tick with 0 rolls and 0 ticks with 2^20 rolls share a salt")
	}
	base := nextSalt(0, 31, 500, 0)
	for _, c := range []struct {
		seed, ticks, rolls int
	}{{31, 500, 1}, {31, 500, 1 << 11}, {31, 500, 1 << 29}, {31, 500, 1 << 30}, {32, 500, 0}, {31, 501, 0}} {
		if nextSalt(0, c.seed, c.ticks, c.rolls) == base {
			t.Fatalf("seed %d ticks %d rolls %d give the salt of seed 31 ticks 500 rolls 0", c.seed, c.ticks, c.rolls)
		}
	}
}

// A dungeon number is 1 to the highest, never 0: with one number to draw from it is 1, with three all three come.
func TestPickSeed(t *testing.T) {
	seen := map[int]bool{}
	for salt := int64(0); salt < 300; salt++ {
		if n := pickSeed(salt, 1); n != 1 {
			t.Fatalf("salt %d: number %d of 1", salt, n)
		}
		n := pickSeed(salt, 3)
		if n < 1 || n > 3 {
			t.Fatalf("salt %d: number %d of 3", salt, n)
		}
		seen[n] = true
	}
	if len(seen) != 3 {
		t.Fatalf("300 salts drew only %v of 1, 2, 3", seen)
	}
}

// Two tablets: seat 0 sends its own hero; seat 1 picks its hero once; nothing else happens before.
func TestPickStep(t *testing.T) {
	gm, err := newGame(json.RawMessage(`{"mode":"linked","heroes":["soldier"],"diff":1,"seed":77}`), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	g := gm.(*state)
	if len(g.Heroes) != 1 || g.Seats() != 2 {
		t.Fatal("two tablets start with one hero")
	}
	v0, v1 := viewOf(g, 0), viewOf(g, 1)
	if !v0.Picking || !v1.Picking {
		t.Fatal("the views do not show the pick step")
	}
	for _, a := range []string{goAct(g.Heroes[0].at()), `{"rest":true}`, `{"follow":true}`, `{"again":true}`, `{"down":true}`} {
		refused(t, g, 0, a, "an action in the pick step")
		refused(t, g, 1, a, "an action in the pick step")
	}
	refused(t, g, 0, `{"hero":"scout"}`, "a hero from seat 0")
	refused(t, g, 1, `{"hero":"king"}`, "an unknown hero")
	mustAct(t, g, 1, `{"hero":"scout"}`)
	if len(g.Heroes) != 2 || g.Heroes[1].Kind != "scout" || g.Turn != 0 || g.Seat != 0 {
		t.Fatal("the pick")
	}
	if g.Heroes[1].at() != makeLevel(77, 1, 1).starts[1] {
		t.Fatal("the second hero is not on the second start")
	}
	refused(t, g, 1, `{"hero":"healer"}`, "a second pick")
	// The level does not depend on the heroes.
	h := fresh("two", 77, 1, []string{"healer", "healer"}, []Run{})
	if h.Map != g.Map || len(h.Foes) != len(g.Foes) {
		t.Fatal("the level changed with the heroes")
	}
}

// Every action has exactly one key; anything else is refused and changes nothing.
func TestBadActions(t *testing.T) {
	g := hand(t, "soldier", "scout",
		"########",
		"#@..&..#",
		"########")
	for _, a := range []string{`{}`, ``, `null`, `[1]`, `"rest"`, `{"go":[1,1],"rest":true}`, `{"jump":true}`,
		`{"go":[-1,0]}`, `{"go":[18,1]}`, `{"go":[1,20]}`, `{"go":[1]}`, `{"go":[1,2,3]}`, `{"go":[1.5,1]}`,
		`{"use":-1}`, `{"use":8}`, `{"use":"potion"}`, `{"give":99}`, `{"down":false}`, `{"rest":1}`,
		`{"follow":false}`, `{"hero":""}`, `{"hero":"scout"}`, `{"again":{"seed":1}}`, `{"rest":true}{}`,
		`{"use":3}`, `{"go":[99999999999999999999,1]}`} {
		refused(t, g, 0, a, "a bad action")
	}
	if err := g.ActFor(2, json.RawMessage(`{"rest":true}`)); err == nil {
		t.Fatal("seat 2 acted")
	}
}

// On one tablet Act acts for the seat whose turn it is, and Take over for the following hero.
func TestOneTablet(t *testing.T) {
	g := hand(t, "soldier", "scout",
		"########",
		"#@..&..#",
		"########")
	g.Mode = "two"
	if g.Seats() != 1 {
		t.Fatal("one tablet has one seat for the room")
	}
	if err := g.Act(json.RawMessage(goAct(at(2, 1)))); err != nil || g.Heroes[0].X != 2 {
		t.Fatal("seat 0's step", err)
	}
	if err := g.Act(json.RawMessage(goAct(at(5, 1)))); err != nil || g.Heroes[1].X != 5 {
		t.Fatal("seat 1's step", err)
	}
	if err := g.Act(json.RawMessage(`{"follow":true}`)); err != nil || !g.Heroes[1].Follow {
		t.Fatal("follow", err)
	}
	if err := g.Act(json.RawMessage(`{"back":true}`)); err != nil || g.Heroes[1].Follow {
		t.Fatal("take over on one tablet", err)
	}
	if v := g.View().(view); v.Seat != g.Seat || !strings.Contains(strings.Join(v.Log, " "), "{1}") {
		t.Fatal("one tablet's view names the seats:", v.Log)
	}
}

// Words: on two tablets a seat reads "You" for its own hero and the other seat's name mark for the other.
func TestWordsPerSeat(t *testing.T) {
	g := hand(t, "soldier", "scout",
		"########",
		"#@..&..#",
		"########")
	mustAct(t, g, 0, goAct(at(1, 1)))
	v0, v1 := viewOf(g, 0), viewOf(g, 1)
	if !strings.Contains(v0.Status, "You wait") || !strings.Contains(v1.Status, "{0} waits") {
		t.Fatalf("status %q and %q", v0.Status, v1.Status)
	}
	g.fall(1)
	v0, v1 = viewOf(g, 0), viewOf(g, 1)
	if !strings.Contains(v0.Status, "{1} falls. You can help {1} up.") || !strings.Contains(v1.Status, "You fall. {0} can help you up.") {
		t.Fatalf("status %q and %q", v0.Status, v1.Status)
	}
	// The last hero falls too: nobody is left to help up, and no line says so.
	g.fall(0)
	v0, v1 = viewOf(g, 0), viewOf(g, 1)
	if l0, l1 := v0.Log[len(v0.Log)-1], v1.Log[len(v1.Log)-1]; g.Over != "loss" || l0 != "You fall too." || l1 != "{0} falls too." {
		t.Fatalf("the last fall: %q and %q, over %q", l0, l1, g.Over)
	}
	for _, l := range append(v0.Log, v1.Log...) {
		for _, w := range []string{"they", "They", "other player"} {
			if strings.Contains(l, w) {
				t.Fatalf("a line says %q: %s", w, l)
			}
		}
	}
}

// A follower diagonal to its leader round a corner is not next to it: it steps round, so both can go down.
func TestFollowerRoundACorner(t *testing.T) {
	g := hand(t, "soldier", "soldier",
		"######",
		"#&...#",
		"##@..#",
		"######")
	g.setTile(at(2, 2), tStairs)
	g.Seen = strings.Repeat("1", W*H)
	if deephalls.CanStep(g.mapBytes(), g.Heroes[1].at(), g.Heroes[0].at()) {
		t.Fatal("the picture has no corner")
	}
	refused(t, g, 0, `{"down":true}`, "the partner round a corner from the stairs")
	mustAct(t, g, 0, `{"follow":true}`)
	mustAct(t, g, 0, goAct(at(2, 2)))
	if !g.atStairs() {
		t.Fatalf("the follower stayed round the corner at %v", g.Heroes[1].at())
	}
	mustAct(t, g, 0, `{"down":true}`)
	if g.Depth != 2 {
		t.Fatal("no way down")
	}
}
