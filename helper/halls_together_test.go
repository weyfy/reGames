package main

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"gamespaper/games/deephalls"
	"gamespaper/games/hallstogether"
	"gamespaper/kit"
	"gamespaper/link"
	"gamespaper/room"
)

// Deep halls together on two tablets at one table, in the style of TestTogetherEveningOneRequestPerTablet: a
// real room on the loopback address, two helpers, the room's open requests counted. Ben asks Anna; Anna picks
// her hero; both play with the careful pair's moves (hallsMove) on their own views. After each step the
// waiting tablet shows the partner's step. Anna's tablet sleeps (no request runs): Ben leads both heroes
// while she is away, and her screen gets nothing. She comes back: her tablet gets her seat's view, the same
// halls as Ben's, and she takes her hero back. Then Ben's hero leads with Follow me to the end of the run,
// and both tablets show the same end.
func TestTogetherHallsOneRequestPerTablet(t *testing.T) {
	defs := []kit.Def{hallstogether.Def()}
	c := startCountingWith(t, room.Config{Hold: 3 * time.Second, Games: defs})
	a, b := newSlateWith(t, c.addr, "Anna", "", defs), newSlateWith(t, c.addr, "Ben", "", defs)
	connectBoth(t, a, b)
	c.steady(t, "connected", 2)

	b.s.handle(inOpen, `{"game":"hallstogether"}`)
	b.lobby(fmt.Sprintf(`{"do":"ask","to":%d,"game":"hallstogether","opts":{"mode":"linked","heroes":["healer"],"diff":0,"seed":7},"first":"me"}`, a.me().ID))
	v := a.waitHall("the invitation", func(v link.HallView) bool { return len(v.Asks) == 1 })
	a.lobby(fmt.Sprintf(`{"do":"answer","ask":%d,"yes":true}`, v.Asks[0].ID))
	tb := []*slate{b, a}
	for _, p := range tb {
		hallsWait(p, "the table", func(v view) bool { return hallsLink(v)["state"] == "play" })
	}
	if s0, s1 := num(hallsView(b)["seat"]), num(hallsView(a)["seat"]); s0 != 0 || s1 != 1 {
		t.Fatalf("Ben has seat %d, Anna seat %d", s0, s1)
	}
	c.steady(t, "the table", 2)

	// Anna picks her hero; Ben's tablet shows it.
	if hallsView(b)["myTurn"] == true || hallsView(a)["myTurn"] != true {
		t.Fatal("seat 1 picks first, and only seat 1")
	}
	hallsAct(a, `{"hero":"scout"}`)
	hallsWait(b, "Anna's hero", func(v view) bool { return len(arr(v, "heroes")) == 2 })
	c.steady(t, "both heroes", 2)

	// Turns in alternation: after each step the waiting tablet shows it. The room paces a tablet's held view
	// requests (link/remote.go: a burst of 10, then one a second), so this part stays short.
	served := c.served.Load()
	steps := 0
	step := func() int {
		t.Helper()
		turn := -1 // the waiting tablet's view may still be on its way (the room paces them)
		for deadline := time.Now().Add(15 * time.Second); turn < 0 && time.Now().Before(deadline); time.Sleep(2 * time.Millisecond) {
			for i, p := range tb {
				if v := hallsView(p); v["myTurn"] == true && hallsLink(v)["pending"] != true {
					turn = i
				}
			}
		}
		if turn < 0 {
			t.Fatalf("step %d: nobody's turn: %.300s / %.300s", steps, js(hallsView(a)), js(hallsView(b)))
		}
		m := hallsMove(hallsView(tb[turn]), false)
		if m == "" || m == `{"again":true}` {
			t.Fatalf("step %d: the careful pair has no move: %q", steps, m)
		}
		hallsAct(tb[turn], m)
		now := hallsShared(hallsView(tb[turn]))
		hallsWait(tb[1-turn], "the partner's step", func(v view) bool { return hallsShared(v) == now })
		steps++
		return turn
	}
	for steps < 20 || hallsView(a)["myTurn"] != true {
		step()
		if steps == 10 {
			c.steady(t, "ten steps", 2)
		}
		if steps > 60 {
			t.Fatal("Anna never had the turn")
		}
	}

	// Anna's tablet sleeps on her turn: its requests die, nothing runs. Ben leads both heroes for ten steps.
	a.s.mu.Lock()
	a.s.stopHall()
	a.s.stopThinking(a.s.games["hallstogether"])
	a.s.mu.Unlock()
	c.steady(t, "Anna asleep", 1)
	_, seen := a.k.last(outView)
	hallsAct(b, `{"lead":true}`)
	if v := hallsView(b); v["myTurn"] != true || obj(arr(v, "heroes")[1])["following"] != true {
		t.Fatalf("Lead: %.300s", js(v))
	}
	for led := 0; led < 10; led++ {
		hallsAct(b, hallsMove(hallsView(b), false))
		steps++
	}
	if _, n := a.k.last(outView); n != seen {
		t.Fatalf("Anna's tablet sleeps, yet its screen got %d views", n-seen)
	}
	// She comes back: her own seat's view of the same halls, her hero following. Take over gives it back.
	a.lobby(`{"do":"wake"}`)
	bv := hallsView(b)
	back := hallsWait(a, "the halls after the sleep", func(v view) bool { return hallsShared(v) == hallsShared(bv) })
	if num(back["seat"]) != 1 || back["myTurn"] == true || obj(arr(back, "heroes")[1])["following"] != true {
		t.Fatalf("after the sleep Anna sees seat %v, her turn %v, her hero following %v", back["seat"], back["myTurn"],
			obj(arr(back, "heroes")[1])["following"])
	}
	c.steady(t, "Anna back", 2)
	hallsAct(a, `{"back":true}`)
	hallsWait(b, "Anna takes her hero back", func(v view) bool { return obj(arr(v, "heroes")[1])["following"] == false })
	for k := 0; k < 4 || hallsView(b)["myTurn"] != true; k++ {
		step()
	}

	// To the end: Ben's hero leads with Follow me (his own moves are answered at once, unpaced); Anna watches. A fall
	// ends Follow me (rules: fall); then whoever has the turn steps, and Ben asks again once both heroes stand.
	follows := 0
	for steps < 6000 {
		v := hallsView(b)
		if hallsOver(v) {
			break
		}
		if v["myTurn"] != true {
			step()
			continue
		}
		hs := arr(v, "heroes")
		if obj(hs[1])["following"] != true && obj(hs[0])["fallen"] != true && obj(hs[1])["fallen"] != true {
			hallsAct(b, `{"follow":true}`)
			if follows++; follows > 200 {
				t.Fatal("Follow me asked 200 times")
			}
			continue
		}
		m := hallsMove(v, false)
		if m == "" || m == `{"back":true}` {
			m = hallsGo(deephalls.Pos{X: num(obj(hs[0])["x"]), Y: num(obj(hs[0])["y"])}) // wait a tick
		}
		hallsAct(b, m)
		steps++
	}
	if v := hallsView(b); !hallsOver(v) {
		t.Fatalf("no end after %d steps: ticks %v, turn %v, myTurn %v, heroes %.300s, last move %s", steps, v["ticks"], v["turn"], v["myTurn"], js(v["heroes"]), hallsMove(v, false))
	}
	va, vb := hallsWait(a, "the end", hallsOver), hallsWait(b, "the end", hallsOver)
	if va["won"] != vb["won"] || va["lost"] != vb["lost"] || va["story"] != vb["story"] || va["seed"] != vb["seed"] {
		t.Fatalf("the end differs: Anna %v/%v, Ben %v/%v", va["won"], va["lost"], vb["won"], vb["lost"])
	}
	per := float64(c.served.Load()-served) / float64(steps)
	t.Logf("%d steps, won %v, Follow me %d times, %.2f requests served a step", steps, va["won"], follows, per)
	c.steady(t, "the end on both", 2)
	if per > 4 {
		t.Fatalf("%.2f requests a step", per)
	}
}

// hallsView is the last view of Deep halls together on p's screen, with its link band.
func hallsView(p *slate) view {
	p.k.mu.Lock()
	defer p.k.mu.Unlock()
	for i := len(p.k.msgs) - 1; i >= 0; i-- {
		if p.k.msgs[i].typ != outView {
			continue
		}
		var m struct {
			Game string `json:"game"`
			View view   `json:"view"`
		}
		if json.Unmarshal([]byte(p.k.msgs[i].body), &m) == nil && m.Game == "hallstogether" && m.View != nil {
			return m.View
		}
	}
	return view{}
}

func hallsLink(v view) view { return obj(v["link"]) }

func hallsWait(p *slate, what string, ok func(view) bool) view {
	p.t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if v := hallsView(p); ok(v) {
			return v
		}
		time.Sleep(2 * time.Millisecond)
	}
	p.t.Fatalf("the screen never showed %s: %.400s", what, js(hallsView(p)))
	return nil
}

func hallsAct(p *slate, a string) {
	p.t.Helper()
	p.s.handle(inAct, `{"game":"hallstogether","act":`+a+`}`)
	hallsWait(p, "the move taken "+a, func(v view) bool { return hallsLink(v)["pending"] != true })
}

// hallsShared: what both seats see alike: the clock, the depth, the gold, the heroes, the foes, the end.
func hallsShared(v view) string {
	return js([]any{v["ticks"], v["depth"], v["gold"], v["heroes"], v["foes"], v["turn"], v["won"], v["lost"]})
}
