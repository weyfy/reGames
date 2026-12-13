package hallstogether

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"

	"gamespaper/games/deephalls"
	"gamespaper/kit"
)

// played is a game of two after some real play on two tablets.
func played(t *testing.T) *state {
	t.Helper()
	g := fresh("linked", 31, 1, []string{"soldier", "healer"}, []Run{})
	r := rand.New(rand.NewPCG(31, 1))
	for k := 0; k < 40 && g.Over == ""; k++ {
		randomAct(g, r)
	}
	if g.Over != "" || g.Turn == 0 {
		t.Fatal("no real play")
	}
	// Both stand and act in turn, so each check below breaks one thing only.
	for s := range g.Heroes {
		g.Heroes[s].Follow = false
		g.Heroes[s].HP = max(g.Heroes[s].HP, 1)
	}
	return g
}

// Each named check of Load refuses a save broken in its one way, and the error names the check.
func TestNamedSaveChecks(t *testing.T) {
	base := played(t)
	if _, err := load(mustSave(t, base)); err != nil {
		t.Fatal("a good save:", err)
	}
	cases := []struct {
		name   string
		break_ func(g *state)
	}{
		{"mode", func(g *state) { g.Mode = "both" }},
		{"dungeon", func(g *state) { g.Diff = 9 }},
		{"two heroes", func(g *state) { g.Heroes = g.Heroes[:1] }},
		{"two heroes", func(g *state) { g.Heroes = append(g.Heroes, g.Heroes[0]) }},
		{"hero kind", func(g *state) { g.Heroes[1].Kind = "king" }},
		{"hero place", func(g *state) { g.Heroes[0].X, g.Heroes[0].Y = 0, 0 }},
		{"hero place", func(g *state) { g.Heroes[1].X = 99 }},
		{"hero numbers", func(g *state) { g.Heroes[0].Might = 40 }},
		{"health", func(g *state) { g.Heroes[0].HP = g.Heroes[0].MaxHP + 1 }},
		{"health", func(g *state) { g.Heroes[1].HP = -1 }},
		{"pack", func(g *state) { g.Heroes[0].Pack = []string{"stone"} }},
		{"pack", func(g *state) { g.Heroes[1].Pack = make([]string, deephalls.PackMax+1) }},
		{"pack", func(g *state) { g.Heroes[1].Pack = nil }},
		{"foe on a hero", func(g *state) {
			g.Foes = append(g.Foes, Foe{Kind: 0, X: g.Heroes[1].X, Y: g.Heroes[1].Y, HP: 1, FX: -1, FY: -1})
		}},
		{"one tile", func(g *state) { g.Heroes[1].X, g.Heroes[1].Y = g.Heroes[0].X, g.Heroes[0].Y }},
		{"both fallen", func(g *state) { g.Heroes[0].HP, g.Heroes[1].HP = 0, 0 }},
		{"turn", func(g *state) { g.Seat = 2 }},
		{"turn", func(g *state) { g.Heroes[g.Seat].HP = 0 }},
		{"turn", func(g *state) { g.Heroes[g.Seat].Follow = true }},
		{"follow", func(g *state) { g.Heroes[0].Follow, g.Heroes[1].Follow = true, true }},
		{"follow", func(g *state) { g.Heroes[1-g.Seat].Follow, g.Heroes[g.Seat].HP = true, 0 }},
		{"follow", func(g *state) { g.Heroes[1-g.Seat].Follow, g.Heroes[1-g.Seat].HP = true, 0 }},
		{"hall", func(g *state) {
			g.Hall = []Run{{Seed: 1, Diff: 0, Depth: 1, Cause: "a dragon", Heroes: [2]string{"soldier", "scout"}}}
		}},
		{"hall", func(g *state) {
			g.Hall = []Run{{Seed: 1, Diff: 0, Depth: 1, Won: true, Heroes: [2]string{"soldier", "king"}}}
		}},
		{"hall", func(g *state) { g.Hall = make([]Run, deephalls.MaxHall+1) }},
		{"end", func(g *state) { g.Over = "draw" }},
		{"end", func(g *state) { g.Over, g.Cause = "loss", "" }},
		{"end", func(g *state) { g.Cause = "the long dark" }},
		{"end", func(g *state) { g.Turn = maxTicks }},
		{"end", func(g *state) { g.Over = "win" }}, // a win above the last depth
		{"end", func(g *state) {
			g.Over, g.Depth = "win", Depths // a win with the stone still lying there
			g.Items = append(g.Items, Item{Kind: "stone", X: g.Heroes[0].X, Y: g.Heroes[0].Y})
		}},
		{"again", func(g *state) { g.Again[1] = true }},
		{"salt", func(g *state) { g.Salt = -1 }},
		{"salt", func(g *state) { g.Salt = saltMax }},
		{"again", func(g *state) { g.Over, g.Cause, g.Mode, g.Again[0] = "loss", "the long dark", "two", true }},
		{"gold", func(g *state) { g.Gold = -1 }},
		{"sight", func(g *state) {
			i := g.Heroes[0].at().Index()
			g.Seen = g.Seen[:i] + "0" + g.Seen[i+1:]
		}},
		{"log", func(g *state) { g.Log = append(g.Log, line{W: 3}) }},
		// The checks of the game alone, on the shared parts.
		{"turns", func(g *state) { g.Turn = maxTicks + 1 }},
		{"lists", func(g *state) {
			for len(g.Foes) <= foeBound(g.Diff) {
				g.Foes = append(g.Foes, Foe{Kind: 0, X: 1, Y: 1, HP: 1, FX: -1, FY: -1})
			}
		}},
	}
	for _, c := range cases {
		g := base.clone()
		c.break_(g)
		data, _ := json.Marshal(g)
		_, err := load(data)
		if err == nil {
			t.Errorf("%s: a broken save loaded", c.name)
			continue
		}
		if !strings.Contains(err.Error(), c.name) {
			t.Errorf("%s: refused by another check: %v", c.name, err)
		}
	}
	// A field the save does not know is refused too.
	data := bytes.Replace(mustSave(t, base), []byte(`{`), []byte(`{"extra":1,`), 1)
	if _, err := load(data); err == nil {
		t.Error("an unknown field loaded")
	}
}

// The ticks of the game of two may reach 12,000; the game alone keeps its 6,000.
func TestTickLimitOfEachGame(t *testing.T) {
	g := played(t)
	g.Turn = 7000
	if _, err := load(mustSave(t, g)); err != nil {
		t.Fatal("7,000 ticks of two refused:", err)
	}
	p := deephalls.Parts{Seed: g.Seed, Diff: g.Diff, Depth: g.Depth, Turn: 7000, LevelTurn: g.LevelTurn, Map: g.Map,
		Seen: g.Seen, Items: g.Items, Foes: g.Foes}
	if deephalls.CheckParts(p, 6000, foeBound(g.Diff), foeMax) == nil {
		t.Fatal("the shared check let 7,000 ticks pass a limit of 6,000")
	}
}

// The pick step: a save in it has one hero, no tick and no progress; anything else with one hero is refused.
func TestPickStepSave(t *testing.T) {
	gm, _ := newGame(json.RawMessage(`{"mode":"linked","heroes":["scout"],"seed":12}`), kit.Rand(1, 1))
	g := gm.(*state)
	if _, err := load(mustSave(t, g)); err != nil {
		t.Fatal("a save in the pick step:", err)
	}
	for _, f := range []func(g *state){
		func(g *state) { g.Turn, g.LevelTurn = 1, 1 },
		func(g *state) { g.Depth = 2 },
		func(g *state) { g.Gold = 5 },
		func(g *state) { g.Mode = "two" },
		func(g *state) { g.Seat = 1 },
		// The first hero waits standing on the first start and follows nobody: else the save after the pick breaks.
		func(g *state) { g.Heroes[0].HP = 0 },
		func(g *state) { g.Heroes[0].Follow = true },
		func(g *state) {
			p := makeLevel(g.Seed, 1, g.Diff).starts[1]
			g.Heroes[0].X, g.Heroes[0].Y = p.X, p.Y
			g.look()
		},
	} {
		h := g.clone()
		f(h)
		data, _ := json.Marshal(h)
		if _, err := load(data); err == nil || !strings.Contains(err.Error(), "two heroes") {
			t.Errorf("a broken pick step: %v", err)
		}
	}
}

// viewCheckOf: the check of checkView that refuses each broken view of TestCheckView (the decoder's cases are not
// named: an unknown field, trailing bytes, null, not an object).
var viewCheckOf = map[string]string{
	"size": "size", "size padded": "size", "mode": "mode", "seat": "seat", "turn": "seat", "my turn": "my turn",
	"diff": "numbers", "diff name": "numbers", "depth": "numbers", "w": "numbers", "ticks": "numbers", "gold": "numbers",
	"seed in play": "end", "won and lost": "end", "cause": "end",
	"cells short": "cells", "cell letter": "cells", "cell trap": "cells", "cell unknown": "cells", "cell sight": "cells",
	"cell thing": "cells", "cell mark": "cells", "cell length": "cells", "lit length": "light", "lit letter": "light",
	"foes": "foes", "foe kind": "foes", "foe place": "foes", "many good foes": "foes",
	"one hero": "heroes", "picking": "heroes", "hero kind": "heroes", "hero place": "heroes", "hero health": "heroes",
	"hero fallen": "heroes", "hero might": "heroes", "hero pack": "heroes",
	"two letters": "heroes", "no letter": "heroes", "hero off its letter": "heroes", "both follow": "heroes",
	"a fallen follower": "heroes", "again in play": "end", "hall ticks": "hall", "hall gold": "hall",
	"letters swapped": "heroes", "own again in play": "end", "hall ticks high": "hall",
	"long status": "words", "long story": "words", "long line": "words", "many lines": "words",
	"hall rows": "hall", "hall hero": "hall", "hall cause": "hall", "many good hall rows": "hall",
	"kinds": "kinds", "many kinds": "kinds", "pack max": "pack", "no pack max": "pack",
}

// CheckView takes the views of real play and refuses a view broken in each of its checks.
func TestCheckView(t *testing.T) {
	g := played(t)
	good := string(viewJSON(t, g, 1))
	if err := checkView(json.RawMessage(good)); err != nil {
		t.Fatal("a good view:", err)
	}
	set := func(f func(v map[string]any)) string {
		var v map[string]any
		json.Unmarshal([]byte(good), &v)
		f(v)
		b, _ := json.Marshal(v)
		return string(b)
	}
	cell := func(i int, c string) func(v map[string]any) {
		return func(v map[string]any) { v["cells"].([]any)[i] = c }
	}
	hero := func(k string, x any) func(v map[string]any) {
		return func(v map[string]any) { v["heroes"].([]any)[0].(map[string]any)[k] = x }
	}
	bad := map[string]string{
		"size":          strings.Repeat(" ", maxView+1),
		"unknown field": strings.Replace(good, `{`, `{"extra":1,`, 1),
		"trailing":      good + " x",
		"mode":          set(func(v map[string]any) { v["mode"] = "solo" }),
		"seat":          set(func(v map[string]any) { v["seat"] = 2 }),
		"turn":          set(func(v map[string]any) { v["turn"] = -1 }),
		"my turn":       set(func(v map[string]any) { v["myTurn"] = v["myTurn"] != true }),
		"diff":          set(func(v map[string]any) { v["diff"] = 3 }),
		"diff name":     set(func(v map[string]any) { v["diffName"] = "deadly" }),
		"depth":         set(func(v map[string]any) { v["depth"] = 9 }),
		"w":             set(func(v map[string]any) { v["w"] = 20 }),
		"ticks":         set(func(v map[string]any) { v["ticks"] = maxTicks + 1 }),
		"gold":          set(func(v map[string]any) { v["gold"] = -5 }),
		"seed in play":  set(func(v map[string]any) { v["seed"] = 31 }),
		"won and lost":  set(func(v map[string]any) { v["won"], v["lost"] = true, true }),
		"cause":         set(func(v map[string]any) { v["cause"] = "a dragon" }),
		"cells short":   set(func(v map[string]any) { v["cells"] = v["cells"].([]any)[1:] }),
		"cell letter":   set(cell(0, "Z r ")),
		"cell trap":     set(cell(0, "Tv  ")),
		"cell unknown":  set(cell(0, " v  ")),
		"cell sight":    set(cell(0, "#q  ")),
		"cell thing":    set(cell(0, "#r% ")),
		"cell mark":     set(cell(0, "#r y")),
		"cell length":   set(cell(0, "#r")),
		"lit length":    set(func(v map[string]any) { v["lit"] = "0" }),
		"lit letter":    set(func(v map[string]any) { v["lit"] = "9" + v["lit"].(string)[1:] }),
		"foes":          set(func(v map[string]any) { v["foes"] = make([]any, foeBound(1)+1) }),
		"foe kind": set(func(v map[string]any) {
			v["foes"] = []any{map[string]any{"kind": "dragon", "name": "dragon", "x": 1, "y": 1, "hp": 1, "max": 1, "fromX": -1, "fromY": -1}}
		}),
		"foe place": set(func(v map[string]any) {
			v["foes"] = []any{map[string]any{"kind": "mite", "name": "cellar mite", "x": 99, "y": 1, "hp": 1, "max": 1, "fromX": -1, "fromY": -1}}
		}),
		"one hero":    set(func(v map[string]any) { v["heroes"] = v["heroes"].([]any)[:1] }),
		"picking":     set(func(v map[string]any) { v["picking"], v["myTurn"] = true, v["seat"] == 1.0 }),
		"hero kind":   set(hero("kind", "king")),
		"hero place":  set(hero("x", -1)),
		"hero health": set(hero("hp", 99)),
		"hero fallen": set(hero("fallen", true)),
		"hero might":  set(hero("might", 10)),
		"hero pack":   set(hero("pack", []string{"stone"})),
		"two letters": set(cell(0, "#r@ ")),
		"no letter": set(func(v map[string]any) {
			for i, c := range v["cells"].([]any) {
				if c := c.(string); c[2] == '&' {
					v["cells"].([]any)[i] = c[:2] + " " + c[3:]
				}
			}
		}),
		"hero off its letter": set(func(v map[string]any) {
			h := v["heroes"].([]any)[0].(map[string]any)
			h["x"] = h["x"].(float64) + 1
		}),
		"both follow": set(func(v map[string]any) {
			for _, h := range v["heroes"].([]any) {
				h.(map[string]any)["following"] = true
			}
		}),
		"a fallen follower": set(func(v map[string]any) {
			h := v["heroes"].([]any)[0].(map[string]any)
			h["hp"], h["fallen"], h["following"] = 0, true, true
		}),
		"again in play":     set(func(v map[string]any) { v["otherAgain"] = true }),
		"own again in play": set(func(v map[string]any) { v["again"] = true }),
		"letters swapped": set(func(v map[string]any) {
			for i, c := range v["cells"].([]any) {
				if c := c.(string); c[2] == '&' || c[2] == '@' {
					v["cells"].([]any)[i] = c[:2] + string("@&"[strings.IndexByte("&@", c[2])]) + c[3:]
				}
			}
		}),
		"hall ticks high": set(func(v map[string]any) {
			v["hall"] = []any{map[string]any{"seed": 1, "won": true, "heroes": []string{"soldier", "scout"}, "diff": 0, "depth": 8, "turns": maxTicks + 1}}
		}),
		"hall ticks": set(func(v map[string]any) {
			v["hall"] = []any{map[string]any{"seed": 1, "won": true, "heroes": []string{"soldier", "scout"}, "diff": 0, "depth": 8, "turns": -5}}
		}),
		"hall gold": set(func(v map[string]any) {
			v["hall"] = []any{map[string]any{"seed": 1, "won": true, "heroes": []string{"soldier", "scout"}, "diff": 0, "depth": 8, "gold": -1}}
		}),
		"long status": set(func(v map[string]any) { v["status"] = strings.Repeat("a", 401) }),
		"long story":  set(func(v map[string]any) { v["story"] = strings.Repeat("a", 601) }),
		"long line":   set(func(v map[string]any) { v["log"] = []string{strings.Repeat("a", 301)} }),
		"many lines":  set(func(v map[string]any) { v["log"] = make([]string, maxLog+1) }),
		"hall rows":   set(func(v map[string]any) { v["hall"] = make([]any, deephalls.MaxHall+1) }),
		"hall hero": set(func(v map[string]any) {
			v["hall"] = []any{map[string]any{"seed": 1, "won": true, "heroes": []string{"king", "scout"}, "diff": 0, "depth": 8}}
		}),
		"hall cause": set(func(v map[string]any) {
			v["hall"] = []any{map[string]any{"seed": 1, "heroes": []string{"soldier", "scout"}, "diff": 0, "depth": 1, "cause": "a dragon"}}
		}),
		"kinds": set(func(v map[string]any) { v["kinds"] = []any{map[string]any{"id": "king"}} }),
		"many kinds": set(func(v map[string]any) {
			v["kinds"] = []any{map[string]any{"id": "soldier"}, map[string]any{"id": "scout"}, map[string]any{"id": "healer"}, map[string]any{"id": "soldier"}}
		}),
		"many good foes": set(func(v map[string]any) {
			k := deephalls.FoeKinds()[0]
			var fs []any
			for range foeBound(1) + 1 {
				fs = append(fs, map[string]any{"kind": k.ID, "name": k.Name, "x": 1, "y": 1, "hp": 1, "max": 1, "fromX": -1, "fromY": -1})
			}
			v["foes"] = fs
		}),
		"many good hall rows": set(func(v map[string]any) {
			var rs []any
			for range deephalls.MaxHall + 1 {
				rs = append(rs, map[string]any{"seed": 1, "won": true, "heroes": []string{"soldier", "scout"}, "diff": 0, "depth": 8})
			}
			v["hall"] = rs
		}),
		"pack max":     set(func(v map[string]any) { v["packMax"] = deephalls.PackMax + 1 }),
		"no pack max":  set(func(v map[string]any) { delete(v, "packMax") }),
		"size padded":  good + strings.Repeat(" ", maxView),
		"null":         `null`,
		"not a object": `[1]`,
	}
	for name, b := range bad {
		if b == good {
			t.Fatalf("%s did not change the view", name)
		}
		err := checkView(json.RawMessage(b))
		if err == nil {
			t.Errorf("%s: a broken view passes", name)
			continue
		}
		// The check of that name refuses it, not a later one (each guard fails its own case without it).
		if w, ok := viewCheckOf[name]; ok && !strings.HasSuffix(err.Error(), "bad view: "+w) {
			t.Errorf("%s: refused by %v, want the check %q", name, err, w)
		}
	}
}

// A view of a room of the build before packMax (testdata/view-base.json, a real view of that build) is refused,
// so the tablet ends the game with the sentence that names the cause (link's brokenView), not a page that hides
// Give with no reason. The same view with packMax passes: packMax is all that is missing.
func TestCheckViewOldBuild(t *testing.T) {
	old, err := os.ReadFile("testdata/view-base.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := checkView(old); err == nil || !strings.HasSuffix(err.Error(), "bad view: pack") {
		t.Fatalf("a view of the build before packMax: %v, want the check %q", err, "pack")
	}
	var v map[string]any
	if err := json.Unmarshal(old, &v); err != nil {
		t.Fatal(err)
	}
	v["packMax"] = deephalls.PackMax
	b, _ := json.Marshal(v)
	if err := checkView(b); err != nil {
		t.Fatalf("the same view with packMax: %v", err)
	}
}

// Beside is the game's word for "one step apart". The page's check holds what a view can tell without the
// map: never beside when the tiles do not touch, always beside in one row or one column.
func TestCheckViewBeside(t *testing.T) {
	flip := func(g *state) error {
		t.Helper()
		var v map[string]any
		good := viewJSON(t, g, 0)
		if err := checkView(good); err != nil {
			t.Fatal("a good view:", err)
		}
		json.Unmarshal(good, &v)
		v["beside"] = v["beside"] != true
		b, _ := json.Marshal(v)
		return checkView(b)
	}
	for _, c := range []struct {
		what string
		rows []string
		bad  bool
	}{
		{"in one row, said apart", []string{"######", "#@&..#", "######"}, true},
		{"in one column, said apart", []string{"####", "#@.#", "#&.#", "####"}, true},
		{"two tiles apart, said beside", []string{"######", "#@.&.#", "######"}, true},
		{"round a corner, said beside: the map decides", []string{"#####", "#@#.#", "#.&.#", "#####"}, false},
		{"an open diagonal, said apart: the map decides", []string{"#####", "#@..#", "#.&.#", "#####"}, false},
	} {
		err := flip(hand(t, "soldier", "scout", c.rows...))
		if c.bad && (err == nil || !strings.HasSuffix(err.Error(), "bad view: heroes")) {
			t.Errorf("%s: %v", c.what, err)
		}
		if !c.bad && err != nil {
			t.Errorf("%s: refused: %v", c.what, err)
		}
	}
}

// A view never holds what neither hero has seen or may know: secrets lists what it finds.
func secrets(g *state, seat int, raw []byte) []string {
	var out []string
	if bytes.Contains(raw, []byte(`"salt"`)) {
		out = append(out, "the salt")
	}
	if bytes.Contains(raw, []byte(`"rolls"`)) {
		out = append(out, "the dice")
	}
	v := g.ViewFor(seat).(view) // the struct behind raw
	if g.Over == "" && (v.Seed != 0 || !bytes.Contains(raw, []byte(`"seed":0,`))) {
		out = append(out, "the dungeon number")
	}
	vis := g.visible()
	for i, c := range v.Cells {
		if g.Seen[i] != '1' && c != "    " {
			out = append(out, fmt.Sprintf("the unseen tile %v", deephalls.At(i)))
		}
		if c[0] == tTrap {
			out = append(out, "a trap nobody found")
		}
		if c[1] == 'v' && !vis[i] {
			out = append(out, "a tile out of sight shown in sight")
		}
	}
	n := 0
	for _, f := range g.Foes {
		i := foePos(f).Index()
		if !vis[i] {
			if c := v.Cells[i][2]; c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
				out = append(out, "a foe out of sight")
			}
			continue
		}
		n++
	}
	if n != len(v.Foes) {
		out = append(out, "a foe out of sight in the list")
	}
	if bytes.Contains(raw, []byte(`"me"`)) || bytes.Contains(raw, []byte(`"it"`)) {
		out = append(out, "the log's raw lines")
	}
	return out
}

// randomAct plays one random action for a seat that may act: mostly steps, sometimes the rest.
func randomAct(g *state, r *rand.Rand) {
	for try := 0; try < 30; try++ {
		seat := g.Seat
		if r.IntN(10) == 0 {
			seat = r.IntN(2)
		}
		var a string
		if len(g.Heroes) < 2 {
			seat, a = 1, `{"hero":"`+deephalls.Heroes()[r.IntN(3)].ID+`"}`
		} else if g.Over != "" {
			a = `{"again":true}`
		} else {
			me := g.Heroes[seat].at()
			switch k := r.IntN(40); {
			case k < 24:
				a = goAct(pos{X: me.X + r.IntN(3) - 1, Y: me.Y + r.IntN(3) - 1})
			case k < 28:
				p := deephalls.At(r.IntN(W * H))
				if g.Seen[p.Index()] == '1' {
					a = goAct(p)
				}
			case k < 30:
				a = fmt.Sprintf(`{"use":%d}`, r.IntN(3))
			case k < 31:
				a = fmt.Sprintf(`{"give":%d}`, r.IntN(2))
			case k < 33:
				a = `{"rest":true}`
			case k < 35:
				a = `{"down":true}`
			case k < 36:
				a = `{"follow":true}`
			case k < 37:
				a = `{"lead":true}`
			case k < 38:
				a = `{"back":true}`
			default:
				a = goAct(g.other(seat).at())
			}
		}
		if a == "" {
			continue
		}
		before, _ := g.Save()
		if g.ActFor(seat, json.RawMessage(a)) == nil {
			return
		}
		if after, _ := g.Save(); !bytes.Equal(before, after) {
			panic("a refused " + a + " changed the game")
		}
	}
}

// Random play on one and on two tablets: every save of real play loads to the same views, every view passes
// CheckView, no view holds a secret, no refused action changes the game.
func TestRandomPlay(t *testing.T) {
	runs, steps := 150, 300 // GAMES_HALLS_FULL=1: 2,000 runs (about four minutes)
	if full() {
		runs = 2000
	} else if testing.Short() {
		runs = 100
	}
	ends := 0
	for n := 0; n < runs; n++ {
		mode := []string{"two", "linked"}[n%2]
		opts := fmt.Sprintf(`{"mode":%q,"heroes":["%s","%s"],"diff":%d,"seed":%d}`, mode, deephalls.Heroes()[n%3].ID,
			deephalls.Heroes()[(n/3)%3].ID, n%3, n+1)
		if mode == "linked" {
			opts = fmt.Sprintf(`{"mode":"linked","heroes":["%s"],"diff":%d,"seed":%d}`, deephalls.Heroes()[n%3].ID, n%3, n+1)
		}
		gm, err := newGame(json.RawMessage(opts), kit.Rand(uint64(n), 1))
		if err != nil {
			t.Fatal(opts, err)
		}
		g := gm.(*state)
		r := rand.New(rand.NewPCG(uint64(n), 7))
		// Some runs end early to see the end and the next run: a weak pair goes deep fast.
		if n%5 == 0 {
			g.Heroes[0].HP = 1
		}
		for k := 0; k < steps; k++ {
			was := g.Over
			randomAct(g, r)
			if was != "" && g.Over == "" {
				ends++
			}
			for s := 0; s < 2; s++ {
				raw := viewJSON(t, g, s)
				if err := checkView(raw); err != nil {
					t.Fatalf("run %d step %d: seat %d's view fails its check: %v\n%s", n, k, s, err, raw)
				}
				if l := secrets(g, s, raw); len(l) > 0 {
					t.Fatalf("run %d step %d: seat %d sees %v", n, k, s, l)
				}
			}
			// Every save loads and saves to the same bytes; now and then both views are compared too.
			if k%20 == 0 {
				g = saveLoad(t, g)
				continue
			}
			data := mustSave(t, g)
			h, err := load(data)
			if err != nil {
				t.Fatalf("run %d step %d: a save of real play did not load: %v\n%s", n, k, err, data)
			}
			if !bytes.Equal(mustSave(t, h.(*state)), data) {
				t.Fatalf("run %d step %d: save and load changed the game", n, k)
			}
			g = h.(*state)
		}
	}
	if ends == 0 {
		t.Fatal("no run ended and began again")
	}
}

// Every byte of a save flipped: Load refuses it or loads a game whose views pass CheckView; never a panic.
func TestByteFlips(t *testing.T) {
	g := played(t)
	data := mustSave(t, g)
	loaded := 0
	for i := range data {
		for _, b := range []byte{'0', '9', '"', '-', 'x', '}'} {
			if data[i] == b {
				continue
			}
			d := bytes.Clone(data)
			d[i] = b
			h, err := load(d)
			if err != nil {
				continue
			}
			loaded++
			for s := 0; s < 2; s++ {
				if err := checkView(viewJSON(t, h.(*state), s)); err != nil {
					t.Fatalf("byte %d to %q: a loaded save gives a bad view: %v", i, b, err)
				}
			}
			mustAct(t, h.(*state), h.(*state).Seat, goAct(h.(*state).Heroes[h.(*state).Seat].at()))
		}
	}
	t.Logf("%d flipped saves loaded", loaded)
}

// Same number, same dungeon: both seats see the same tiles; the dungeon of two has the walls of the game alone.
func TestSameDungeonBothSeats(t *testing.T) {
	g := played(t)
	v0, v1 := viewOf(g, 0), viewOf(g, 1)
	for i := range v0.Cells {
		a, b := v0.Cells[i], v1.Cells[i]
		if a[:2] != b[:2] || a[3] != b[3] {
			t.Fatal("the seats see different tiles at", deephalls.At(i))
		}
		if a[2] != b[2] && !(a[2] == '@' && b[2] == '&' || a[2] == '&' && b[2] == '@') {
			t.Fatal("the seats see different things at", deephalls.At(i))
		}
	}
	solo := deephalls.MakeLevel(g.Seed, g.Depth, g.Diff)
	for i, c := range v0.Cells {
		if c[0] != ' ' && (c[0] == tWall) != (solo.Tiles[i] == tWall) {
			t.Fatal("a wall the game alone does not have at", deephalls.At(i))
		}
	}
}

func FuzzLoad(f *testing.F) {
	g := fresh("linked", 31, 1, []string{"soldier", "healer"}, []Run{})
	b, _ := g.Save()
	f.Add(b)
	f.Add([]byte(`{}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		h, err := load(data)
		if err != nil {
			return
		}
		for s := 0; s < 2; s++ {
			if err := checkView(viewJSON(t, h.(*state), s)); err != nil {
				t.Fatalf("a loaded save gives a bad view: %v", err)
			}
		}
	})
}

func FuzzCheckView(f *testing.F) {
	g := fresh("linked", 31, 1, []string{"soldier", "healer"}, []Run{})
	b, _ := json.Marshal(g.ViewFor(1))
	f.Add(b)
	f.Fuzz(func(t *testing.T, data []byte) {
		_ = checkView(json.RawMessage(data))
	})
}
