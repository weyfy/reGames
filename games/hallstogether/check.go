package hallstogether

import (
	"encoding/json"

	"gamespaper/games/deephalls"
	"gamespaper/kit"
)

func jsonMarshal(g *state) ([]byte, error) { return json.Marshal(g) }

func load(data []byte) (kit.Game, error) {
	var g state
	if err := kit.Decode(data, &g); err != nil {
		return nil, err
	}
	if err := g.check(); err != nil {
		return nil, err
	}
	return &g, nil
}

func bad(what string) error { return kit.Errorf("bad save: %s", what) }

// check refuses a save that play could not make. First the checks of the game alone on the shared parts, with
// the clock of the game of two; then the game of two's own, each by name.
func (g *state) check() error {
	if g.Diff < 0 || g.Diff > 2 {
		return bad("dungeon") // before the knobs of the danger are read
	}
	if err := deephalls.CheckParts(deephalls.Parts{Seed: g.Seed, Diff: g.Diff, Depth: g.Depth, Turn: g.Turn,
		LevelTurn: g.LevelTurn, Rolls: g.Rolls, Map: g.Map, Seen: g.Seen, Items: g.Items, Foes: g.Foes},
		maxTicks, foeBound(g.Diff), foeMax); err != nil {
		return err
	}
	return g.checkTwo()
}

// foeBound is the most foes a level of the game of two holds: the game alone's bound and the extra foes.
func foeBound(diff int) int { return deephalls.MaxFoes + 4 + knobs[diff].ExtraFoes }

// causes are the ends of a run that play can write; "" is a win.
var causes = map[string]bool{"": true, "the long dark": true, "both heroes fell": true}

// checkTwo holds the game of two's own checks. Each error names its check; check_test.go breaks a real save in
// each way once.
func (g *state) checkTwo() error {
	if g.Mode != "two" && g.Mode != "linked" {
		return bad("mode")
	}
	// Two heroes; one only in the pick step of two tablets: no tick, depth 1, nothing done yet.
	if len(g.Heroes) != 2 {
		if len(g.Heroes) != 1 || g.Mode != "linked" || g.Turn != 0 || g.LevelTurn != 0 || g.Depth != 1 ||
			g.Rolls != 0 || g.Gold != 0 || g.Over != "" || g.Seat != 0 {
			return bad("two heroes")
		}
		// The first hero waits on the first start, standing and leading nobody: the second start must be free
		// for the pick, and the turn must be the first hero's after it.
		if h := &g.Heroes[0]; h.fallen() || h.Follow || h.at() != makeLevel(g.Seed, 1, g.Diff).starts[0] {
			return bad("two heroes")
		}
	}
	for s := range g.Heroes {
		h := &g.Heroes[s]
		k, ok := deephalls.HeroOf(h.Kind)
		if !ok {
			return bad("hero kind")
		}
		p := h.at()
		if !p.In() || !deephalls.Walkable(g.Map[p.Index()]) || g.Map[p.Index()] == tDoor {
			return bad("hero place")
		}
		if h.MaxHP < 1 || h.MaxHP > 99 || h.Might < 0 || h.Might > 9 || h.Guard < 0 || h.Guard > 12 ||
			h.Harm < 1 || h.Harm > 9 || h.Mend < 0 || h.Mend >= max(k.Mend, 1) || h.Kills < 0 || h.Kills > 100000 {
			return bad("hero numbers")
		}
		// A standing hero has 1 to its most health; a fallen one 0.
		if h.HP < 0 || h.HP > h.MaxHP {
			return bad("health")
		}
		if h.Pack == nil || len(h.Pack) > deephalls.PackMax {
			return bad("pack")
		}
		for _, it := range h.Pack {
			if !deephalls.PackKind(it) {
				return bad("pack")
			}
		}
		for _, f := range g.Foes {
			if foePos(f) == p {
				return bad("foe on a hero")
			}
		}
	}
	if g.Seat != 0 && g.Seat != 1 {
		return bad("turn")
	}
	if len(g.Heroes) == 2 {
		a, b := &g.Heroes[0], &g.Heroes[1]
		if a.at() == b.at() {
			return bad("one tile")
		}
		if a.fallen() && b.fallen() && g.Over == "" {
			return bad("both fallen")
		}
		// Follow: a standing hero follows a standing leader, one at a time, while the run is on.
		for s := range g.Heroes {
			h := &g.Heroes[s]
			if h.Follow && (h.fallen() || g.other(s).fallen() || g.other(s).Follow || g.Over != "") {
				return bad("follow")
			}
		}
		// The turn is not with a fallen or following hero, unless no hero can act.
		out := func(h *hero) bool { return h.fallen() || h.Follow }
		if out(&g.Heroes[g.Seat]) && !(out(a) && out(b)) {
			return bad("turn")
		}
	}
	// Every tile in the shared sight is on the shared map: play looks after every tick.
	for i, ok := range g.visible() {
		if ok && g.Seen[i] != '1' {
			return bad("sight")
		}
	}
	if g.Gold < 0 || g.Gold > 1000000 {
		return bad("gold")
	}
	if g.Log == nil || len(g.Log) > maxLog || g.Fresh < 0 || g.Fresh > len(g.Log) {
		return bad("log")
	}
	for _, l := range g.Log {
		if l.W < -1 || l.W > 1 || len(l.Me) > 200 || len(l.It) > 200 {
			return bad("log")
		}
	}
	if g.Hall == nil || len(g.Hall) > deephalls.MaxHall {
		return bad("hall")
	}
	for _, r := range g.Hall {
		if r.Seed < 1 || r.Seed > deephalls.MaxSeed || r.Diff < 0 || r.Diff > 2 || r.Depth < 1 || r.Depth > Depths ||
			r.Turns < 0 || r.Turns > maxTicks || r.Gold < 0 || r.Gold > 1000000 || !causes[r.Cause] || r.Won != (r.Cause == "") {
			return bad("hall")
		}
		for _, k := range r.Heroes {
			if _, ok := deephalls.HeroOf(k); !ok {
				return bad("hall")
			}
		}
	}
	switch {
	case g.Over != "" && g.Over != "win" && g.Over != "loss", !causes[g.Cause], (g.Over == "loss") != (g.Cause != ""),
		g.Over == "" && g.Turn >= maxTicks:
		return bad("end")
	}
	if g.Over == "win" {
		// A run is won on the last depth, by lifting the stone: it lies there no more.
		if g.Depth != Depths {
			return bad("end")
		}
		for _, it := range g.Items {
			if it.Kind == "stone" {
				return bad("end")
			}
		}
	}
	if g.Over == "" && (g.Again[0] || g.Again[1]) || g.Mode == "two" && (g.Again[0] || g.Again[1]) {
		return bad("again")
	}
	if g.Salt < 0 || g.Salt >= saltMax {
		return bad("salt")
	}
	return nil
}
