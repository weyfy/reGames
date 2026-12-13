package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"gamespaper/link"
	"gamespaper/link/nearby"
)

// Play nearby (docs/nearby.md) between two helpers in this process, over the stand-in radio: no game room on
// the network, no TCP port.

func (p *slate) near() nearbyView {
	b, _ := p.k.last(outNearby)
	var v nearbyView
	json.Unmarshal([]byte(b), &v)
	return v
}

func (p *slate) waitNear(what string, ok func(nearbyView) bool) nearbyView {
	p.t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if v := p.near(); ok(v) {
			return v
		}
		time.Sleep(5 * time.Millisecond)
	}
	p.t.Fatalf("the Play nearby card never showed %s: %+v", what, p.near())
	return nearbyView{}
}

// ownListeners names the TCP sockets of this process that listen: the inodes of its open sockets
// (/proc/self/fd) that /proc/self/net/tcp and tcp6 show in the listen state, each with its local address. The
// files list the sockets of the whole network namespace, so a listener of another program, or of another test
// binary of the same run, is not this process's and is not counted (pack T7: a listener of another package that
// closed during the test gave -1).
func ownListeners(t *testing.T) map[string]string {
	t.Helper()
	mine := map[string]bool{}
	fds, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Skipf("no /proc/self/fd: %v", err)
	}
	for _, fd := range fds {
		if l, err := os.Readlink("/proc/self/fd/" + fd.Name()); err == nil && strings.HasPrefix(l, "socket:[") {
			mine[strings.TrimSuffix(strings.TrimPrefix(l, "socket:["), "]")] = true
		}
	}
	out := map[string]string{}
	for _, f := range []string{"/proc/self/net/tcp", "/proc/self/net/tcp6"} {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		for _, l := range strings.Split(string(b), "\n")[1:] {
			if fs := strings.Fields(l); len(fs) > 9 && fs[3] == "0A" && mine[fs[9]] {
				out[fs[9]] = fs[1]
			}
		}
	}
	return out
}

// newListeners lists this process's listeners that were not open at before.
func newListeners(t *testing.T, before map[string]string) []string {
	t.Helper()
	var out []string
	for ino, addr := range ownListeners(t) {
		if _, ok := before[ino]; !ok {
			out = append(out, addr)
		}
	}
	return out
}

func nearbyPair(t *testing.T) (*nearby.Air, *slate, *slate) {
	t.Helper()
	air := nearby.NewAir()
	a, b := newSlate(t, "", "Anna", ""), newSlate(t, "", "Ben", "")
	a.s.radio, b.s.radio = air.Radio(1), air.Radio(2)
	a.s.nearCode = "482913"
	a.s.nearSearch, b.s.nearSearch = 500*time.Millisecond, 500*time.Millisecond
	for _, p := range []*slate{a, b} {
		p.s.handle(inReady, `{}`)
	}
	return air, a, b
}

func meet(t *testing.T, a, b *slate) {
	t.Helper()
	a.s.handle(inNearby, `{"do":"show"}`)
	if v := a.waitNear("the code", func(v nearbyView) bool { return v.State == "showing" }); v.Code != "482913" || v.Text != nearShowText {
		t.Fatalf("Anna's card %+v", v)
	}
	b.s.handle(inNearby, `{"do":"type","code":"482913"}`)
	b.waitNear("joined", func(v nearbyView) bool { return v.State == "joined" })
	a.waitNear("here", func(v nearbyView) bool { return v.State == "here" && v.Code == "" })
	for _, p := range []*slate{a, b} {
		p.waitHall("both", func(v link.HallView) bool { return v.State == "on" && len(v.People) == 2 })
	}
}

func TestNearbyEvening(t *testing.T) {
	before := ownListeners(t)
	air, a, b := nearbyPair(t)
	if v := a.near(); v.State != "off" {
		t.Fatalf("before a tap: %+v", v)
	}
	if air.Adverts() != 0 || air.Listeners() != 0 {
		t.Fatal("something of play nearby runs before a tap")
	}
	meet(t, a, b)
	if l := newListeners(t, before); len(l) != 0 {
		t.Fatalf("play nearby opened TCP listeners: %v", l)
	}
	if set := a.s.hall.Settings(); set.Address != link.NearbyAddress || set.Label != link.NearbyLabel {
		t.Fatalf("Anna's lobby settings %+v", set)
	}

	// Ben opens Sea battle, picks Two tablets and asks Anna; a whole round, then Again.
	b.s.handle(inOpen, `{"game":"seabattle"}`)
	b.lobby(fmt.Sprintf(`{"do":"ask","to":%d,"game":"seabattle","opts":{"mode":"linked"},"first":"me"}`, a.me().ID))
	v := a.waitHall("the invitation", func(v link.HallView) bool { return len(v.Asks) == 1 })
	if v.Asks[0].Name != "Ben" || v.Asks[0].Game != "seabattle" {
		t.Fatalf("Anna's card %+v", v.Asks[0])
	}
	a.lobby(fmt.Sprintf(`{"do":"answer","ask":%d,"yes":true}`, v.Asks[0].ID))
	for _, p := range []*slate{a, b} {
		p.wait("the table", func(v togView) bool { return v.Link.Together && v.Link.State == "play" })
	}
	playRound(t, []*slate{a, b})
	for _, p := range []*slate{a, b} {
		p.wait("the round counted", func(v togView) bool { return len(v.Link.Wins) == 2 && v.Link.Wins[0]+v.Link.Wins[1] == 1 })
	}
	a.lobby(`{"do":"again","game":"seabattle"}`)
	b.lobby(`{"do":"again","game":"seabattle"}`)
	for _, p := range []*slate{a, b} {
		p.wait("the next round", func(v togView) bool { return v.Phase == "place" && v.Link.Together && v.Link.State == "play" })
	}

	// Ben stops: his session ends, his lobby goes back to its own settings.
	b.s.handle(inLeave, `{"game":"seabattle"}`)
	b.s.handle(inNearby, `{"do":"stop"}`)
	b.waitNear("off", func(v nearbyView) bool { return v.State == "off" })
	if set := b.s.hall.Settings(); set.Address != "" || set.Near != nil {
		t.Fatalf("Ben's lobby after Stop %+v", set)
	}
	// Anna stops: nothing of play nearby is left.
	a.s.handle(inLeave, `{"game":"seabattle"}`)
	a.s.handle(inNearby, `{"do":"stop"}`)
	a.waitNear("off", func(v nearbyView) bool { return v.State == "off" })
	waitAir(t, air)
	if l := newListeners(t, before); len(l) != 0 {
		t.Fatalf("after Stop TCP listeners are left: %v", l)
	}
}

func waitAir(t *testing.T, air *nearby.Air) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second) // a guard: alone the air is empty in milliseconds
	for air.Adverts() != 0 || air.Listeners() != 0 {
		if time.Now().After(deadline) {
			t.Fatalf("left in the air: %d adverts, %d listeners", air.Adverts(), air.Listeners())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// The app closes (the helper stops) in the middle of a session: the advert and the listener end.
func TestNearbyEndsWithTheHelper(t *testing.T) {
	air, a, b := nearbyPair(t)
	meet(t, a, b)
	a.s.stop()
	b.s.stop()
	waitAir(t, air)
}

// The guest taps Stop, or its app closes: within 5 s Anna's card says "The other tablet left." (no stale "is
// here"), and Show a code gives a new code.
func TestNearbyGuestLeaves(t *testing.T) {
	for _, how := range []string{"stop", "app"} {
		t.Run(how, func(t *testing.T) {
			air, a, b := nearbyPair(t)
			meet(t, a, b)
			t0 := time.Now()
			if how == "stop" {
				b.s.handle(inNearby, `{"do":"stop"}`)
			} else {
				b.s.stop()
			}
			v := a.waitNear("the other tablet left", func(v nearbyView) bool { return v.State != "here" })
			if v.State != "off" || v.Text != nearLeftText || !v.Error {
				t.Fatalf("Anna's card after Ben left: %+v", v)
			}
			if d := time.Since(t0); d > 20*time.Second { // a guard: the card comes on the closed channel, no timer
				t.Fatalf("Anna's card took %v", d)
			}
			a.s.nearCode = ""
			a.s.handle(inNearby, `{"do":"show"}`)
			if v := a.waitNear("a new code", func(v nearbyView) bool { return v.State == "showing" }); v.Code == "" || v.Code == "482913" {
				t.Fatalf("Show a code again: %+v", v)
			}
			a.s.handle(inNearby, `{"do":"stop"}`)
			a.waitNear("off", func(v nearbyView) bool { return v.State == "off" })
			waitAir(t, air)
		})
	}
}

// roomWords: during play nearby no line of a game room on the network shows: not on the card, not in the
// lobby, not in a game (docs/nearby.md, the table of sentences).
var roomWords = regexp.MustCompile(`(?i)trying again|game room|does not answer|in the room|the room`)

func noRoomWords(t *testing.T, p *slate) {
	t.Helper()
	p.k.mu.Lock()
	msgs := append([]typedMsg{}, p.k.msgs...)
	p.k.mu.Unlock()
	for _, m := range msgs {
		var lines []string
		trying := false
		switch m.typ {
		case outNearby:
			var v nearbyView
			json.Unmarshal([]byte(m.body), &v)
			lines = []string{v.Text}
		case outLobby:
			var v struct {
				State, Text, Note, Near string
				Trying                  bool
			}
			json.Unmarshal([]byte(m.body), &v)
			if v.State == "noroom" || v.State == "off" {
				lines, trying = []string{v.Near}, false // the network lobby is back, not connected
				break
			}
			lines, trying = []string{v.Text, v.Note, v.Near}, v.Trying
		case outView:
			var v struct {
				View struct {
					Link struct {
						Text, Hint, Note string
						Trying           bool
					} `json:"link"`
				} `json:"view"`
			}
			json.Unmarshal([]byte(m.body), &v)
			lines, trying = []string{v.View.Link.Text, v.View.Link.Hint, v.View.Link.Note}, v.View.Link.Trying
		}
		for _, l := range lines {
			if roomWords.MatchString(l) {
				t.Fatalf("a line of a game room during play nearby: %q", l)
			}
		}
		if trying {
			t.Fatalf("\"Trying again\" during play nearby: %s", m.body)
		}
	}
}

// sit: Ben asks Anna for Sea battle through the lobby of play nearby; both sit at the table.
func sit(t *testing.T, a, b *slate) {
	t.Helper()
	b.s.handle(inOpen, `{"game":"seabattle"}`)
	b.lobby(fmt.Sprintf(`{"do":"ask","to":%d,"game":"seabattle","opts":{"mode":"linked"},"first":"me"}`, a.me().ID))
	v := a.waitHall("the invitation", func(v link.HallView) bool { return len(v.Asks) == 1 })
	a.lobby(fmt.Sprintf(`{"do":"answer","ask":%d,"yes":true}`, v.Asks[0].ID))
	for _, p := range []*slate{a, b} {
		p.wait("the table", func(v togView) bool { return v.Link.Together && v.Link.State == "play" })
	}
}

func (p *slate) lobbyNear() string {
	b, _ := p.k.last(outLobby)
	var v struct{ Near string }
	json.Unmarshal([]byte(b), &v)
	return v.Near
}

// The tablet that shows the code stops play nearby (Stop, or its app closes) with a game open: within 5 s Ben's
// card, lobby and game say "The other tablet stopped play nearby."; his session ends and his lobby goes back
// to its own settings. No line of a game room shows on either tablet.
func TestNearbyHostStops(t *testing.T) {
	for _, how := range []string{"stop", "app"} {
		t.Run(how, func(t *testing.T) {
			air, a, b := nearbyPair(t)
			meet(t, a, b)
			sit(t, a, b)
			t0 := time.Now()
			if how == "stop" {
				a.s.handle(inNearby, `{"do":"stop"}`)
			} else {
				a.s.stop()
			}
			v := b.waitNear("the end", func(v nearbyView) bool { return v.State == "off" })
			if v.Text != nearStoppedText || !v.Error {
				t.Fatalf("Ben's card: %+v", v)
			}
			g := b.wait("the game's end", func(v togView) bool { return v.Link.State == "ended" })
			if g.Link.Text != nearStoppedText {
				t.Fatalf("Ben's game: %+v", g.Link)
			}
			b.waitHall("the lobby", func(link.HallView) bool { return b.lobbyNear() == nearStoppedText })
			if d := time.Since(t0); d > 20*time.Second { // a guard: the end comes on the closed channel, no timer
				t.Fatalf("Ben heard it after %v", d)
			}
			if set := b.s.hall.Settings(); set.Address != "" || set.Near != nil {
				t.Fatalf("Ben's lobby settings %+v", set)
			}
			if how == "stop" {
				if g := a.wait("Anna's game", func(v togView) bool { return v.Link.State == "ended" }); g.Link.Text != nearYouText {
					t.Fatalf("Anna's game: %+v", g.Link)
				}
				if n := a.lobbyNear(); n != "" {
					t.Fatalf("Anna's lobby says %q", n)
				}
			}
			noRoomWords(t, a)
			noRoomWords(t, b)
			b.lobby(`{"do":"connect"}`)
			if n := b.lobbyNear(); n != "" {
				t.Fatalf("after Connect the lobby still says %q", n)
			}
			waitAir(t, air)
		})
	}
}

// drop: the tablet p goes out of range without a goodbye: its channels break, nothing of it is heard, its own
// dials fail. With still, the other tablet's dials to it wait until their time is up (it is asleep).
func drop(air *nearby.Air, p *slate, still bool) {
	r := p.s.radio.(*nearby.StandIn)
	r.Gone.Store(true)
	if still {
		air.Away(r.Addr(), true)
	}
	air.Cut(r.Addr())
}

func back(air *nearby.Air, p *slate) {
	r := p.s.radio.(*nearby.StandIn)
	air.Away(r.Addr(), false)
	r.Gone.Store(false)
}

// bothAway: both cards say "Looking for the other tablet…"; the game stays.
func bothAway(t *testing.T, a, b *slate, at string) {
	t.Helper()
	for _, p := range []*slate{a, b} {
		p.waitNear(at+": away", func(v nearbyView) bool { return v.State == "away" && v.Text == nearLookText && !v.Error })
		if v := p.view(); v.Link.State == "ended" || !v.Link.Together {
			t.Fatalf("%s: the game did not stay: %+v", at, v.Link)
		}
	}
}

// bothBack: the cards are back, with no new code.
func bothBack(t *testing.T, a, b *slate, at string) {
	t.Helper()
	if v := a.waitNear(at+": back", func(v nearbyView) bool { return v.State == "here" }); v.Code != "" {
		t.Fatalf("%s: a new code %+v", at, v)
	}
	b.waitNear(at+": back", func(v nearbyView) bool { return v.State == "joined" })
}

// A tablet drops without a goodbye at five points of an evening (before the first move, in a move, while the
// other thinks, at the end card, during Again) and comes back: both cards say "Looking for the other tablet…",
// the game stays, and it goes on without a new code.
func TestNearbyAwayAndBack(t *testing.T) {
	air, a, b := nearbyPair(t)
	for _, p := range []*slate{a, b} {
		p.s.nearGrace, p.s.nearDial = 200*time.Millisecond, 300*time.Millisecond
	}
	meet(t, a, b)
	sit(t, a, b)
	j := b.s.near.join

	// 1. Before the first move: Ben's tablet drops.
	drop(air, b, false)
	bothAway(t, a, b, "before the first move")
	back(air, b)
	bothBack(t, a, b, "before the first move")

	// 2. In a move: Anna's tablet drops (asleep); Ben places a ship meanwhile, it lands when she is back.
	for _, p := range []*slate{a, b} {
		p.wait("the fleet", func(v togView) bool { return v.Phase == "place" && v.Link.State == "play" })
	}
	drop(air, a, true)
	bothAway(t, a, b, "in a move")
	b.s.handle(inAct, `{"game":"seabattle","act":`+fixedFleet[0]+`}`)
	back(air, a)
	bothBack(t, a, b, "in a move")
	b.wait("Ben's move taken", func(v togView) bool { return !v.Link.Pending })
	for i, p := range []*slate{a, b} {
		for _, x := range fixedFleet[i:] {
			p.act(x)
		}
		p.act(`{"ready":true}`)
	}
	for _, p := range []*slate{a, b} {
		p.wait("play", func(v togView) bool { return v.Phase == "play" })
	}

	// 3. While the other thinks: at the third shot the tablet that waits drops; the other shoots meanwhile.
	tbs := []*slate{a, b}
	next := []int{0, 0}
	over := false
	for shots := 0; shots < 60 && !over; shots++ {
		turn := -1
		deadline := time.Now().Add(10 * time.Second)
		for turn < 0 && !over && time.Now().Before(deadline) {
			for i, p := range tbs {
				v := p.view()
				if v.Phase == "over" {
					over = true
					break
				}
				if v.MyTurn && !v.Link.Pending {
					turn = i
				}
			}
			time.Sleep(5 * time.Millisecond)
		}
		if over {
			break
		}
		if turn < 0 {
			t.Fatalf("nobody's turn: %+v %+v", a.view(), b.view())
		}
		shot := fmt.Sprintf(`{"shot":%d}`, fixedCells[next[turn]])
		next[turn]++
		if shots == 2 {
			drop(air, tbs[1-turn], turn == 1)
			bothAway(t, a, b, "while the other thinks")
			tbs[turn].s.handle(inAct, `{"game":"seabattle","act":`+shot+`}`)
			back(air, tbs[1-turn])
			bothBack(t, a, b, "while the other thinks")
			tbs[turn].wait("the shot taken", func(v togView) bool { return !v.Link.Pending })
			continue
		}
		tbs[turn].act(shot)
	}
	for _, p := range tbs {
		p.wait("the end", func(v togView) bool { return v.Phase == "over" })
	}

	// 4. At the end card: Ben's tablet drops; the end card stays.
	drop(air, b, false)
	bothAway(t, a, b, "at the end card")
	back(air, b)
	bothBack(t, a, b, "at the end card")
	for _, p := range tbs {
		if v := p.view(); v.Phase != "over" || v.Link.State == "ended" {
			t.Fatalf("the end card did not stay: %+v", v)
		}
	}

	// 5. During Again: Anna taps Again, her tablet drops (asleep), Ben taps Again meanwhile.
	a.lobby(`{"do":"again","game":"seabattle"}`)
	drop(air, a, true)
	bothAway(t, a, b, "during Again")
	b.lobby(`{"do":"again","game":"seabattle"}`)
	back(air, a)
	bothBack(t, a, b, "during Again")
	for _, p := range tbs {
		p.wait("the next round", func(v togView) bool { return v.Phase == "place" && v.Link.Together && v.Link.State == "play" })
	}
	if b.s.near.join != j {
		t.Fatal("Ben joined again")
	}
	noRoomWords(t, a)
	noRoomWords(t, b)
}

// A tablet drops and does not come back: after the limit both cards, lobbies and games say "The other tablet
// is gone. Show a code to play again."; a new code works.
func TestNearbyGone(t *testing.T) {
	for _, who := range []string{"guest", "host"} {
		t.Run(who, func(t *testing.T) {
			air, a, b := nearbyPair(t)
			for _, p := range []*slate{a, b} {
				p.s.nearGrace, p.s.nearDial, p.s.nearGone = 200*time.Millisecond, 300*time.Millisecond, 1500*time.Millisecond
			}
			meet(t, a, b)
			sit(t, a, b)
			gone, stays := b, a
			if who == "host" {
				gone, stays = a, b
			}
			t0 := time.Now()
			drop(air, gone, true)
			bothAway(t, a, b, "dropped")
			for _, p := range []*slate{a, b} {
				v := p.waitNear("gone", func(v nearbyView) bool { return v.State == "off" })
				if v.Text != nearGoneText || !v.Error {
					t.Fatalf("the card: %+v", v)
				}
				if g := p.wait("the game's end", func(v togView) bool { return v.Link.State == "ended" }); g.Link.Text != nearGoneText {
					t.Fatalf("the game: %+v", g.Link)
				}
				p.waitHall("the lobby", func(link.HallView) bool { return p.lobbyNear() == nearGoneText })
			}
			if d := time.Since(t0); d < 1400*time.Millisecond {
				t.Fatalf("gone after %v, before the limit", d)
			}
			noRoomWords(t, stays)
			back(air, gone)
			a.s.nearCode = "555123"
			a.s.handle(inNearby, `{"do":"show"}`)
			a.waitNear("a new code", func(v nearbyView) bool { return v.State == "showing" && v.Code == "555123" })
			b.s.handle(inNearby, `{"do":"type","code":"555123"}`)
			b.waitNear("joined", func(v nearbyView) bool { return v.State == "joined" })
			b.s.handle(inNearby, `{"do":"stop"}`)
			a.s.handle(inNearby, `{"do":"stop"}`)
			waitAir(t, air)
		})
	}
}

// Cancel while the search runs ends it at once: the card is back to its start, and a new search or a code can
// start right away.
func TestNearbyCancelLooking(t *testing.T) {
	air, a, b := nearbyPair(t)
	b.s.nearSearch = 2 * time.Minute // a Cancel that waited for the search would show far above the bound below
	for round := 0; round < 2; round++ {
		b.s.handle(inNearby, `{"do":"type","code":"482913"}`)
		b.waitNear("looking", func(v nearbyView) bool { return v.State == "looking" && v.Text == nearLookText })
		time.Sleep(200 * time.Millisecond)
		t0 := time.Now()
		b.s.handle(inNearby, `{"do":"stop"}`)
		v := b.near()
		if d := time.Since(t0); v.State != "off" || v.Text != "" || v.Error || d > 20*time.Second {
			t.Fatalf("round %d: after Cancel (%v): %+v", round, d, v)
		}
	}
	// The cancelled searches end in the background (the helper waits for them at its end): a real join works.
	a.s.handle(inNearby, `{"do":"show"}`)
	a.waitNear("the code", func(v nearbyView) bool { return v.State == "showing" })
	b.s.nearSearch = 500 * time.Millisecond
	b.s.handle(inNearby, `{"do":"type","code":"482913"}`)
	b.waitNear("joined", func(v nearbyView) bool { return v.State == "joined" })
	b.s.handle(inNearby, `{"do":"stop"}`)
	a.s.handle(inNearby, `{"do":"stop"}`)
	waitAir(t, air)
	done := make(chan struct{})
	go func() { b.s.stop(); close(done) }()
	select {
	case <-done:
	case <-time.After(20 * time.Second): // the searches run 2 min when nothing ends them
		t.Fatal("a cancelled search still ran")
	}
}

// A code nobody types ends by itself: the advert stops, the listener closes, the card says "Nobody typed the
// code. Show a code again." with Show a code.
func TestNearbyNobodyJoins(t *testing.T) {
	air, a, _ := nearbyPair(t)
	a.s.nearWait = 500 * time.Millisecond
	a.s.handle(inNearby, `{"do":"show"}`)
	a.waitNear("the code", func(v nearbyView) bool { return v.State == "showing" })
	t0 := time.Now()
	v := a.waitNear("the end of the code", func(v nearbyView) bool { return v.State == "off" })
	if v.Text != nearWaitText || !v.Error || v.Code != "" {
		t.Fatalf("Anna's card: %+v", v)
	}
	if nearWaitText != "Nobody typed the code. Show a code again." {
		t.Errorf("the card's line: %q", nearWaitText)
	}
	if d := time.Since(t0); d > a.s.nearWait+20*time.Second { // a guard: the 500 ms life ends it, no more
		t.Fatalf("the code ended %v late", d)
	}
	waitAir(t, air)
	a.s.handle(inNearby, `{"do":"show"}`)
	a.waitNear("a new code", func(v nearbyView) bool { return v.State == "showing" })
	a.s.handle(inNearby, `{"do":"stop"}`)
	waitAir(t, air)
}

var forbidden = regexp.MustCompile(`(?i)\b(host\w*|join\w*|link\w*|online|multiplayer|ai|computer|bots?)\b`)

// Check review X, M-1: a hello of another version at Anna's code is a stranger's (no tablet of another version
// dials this advert): it counts a try, and Anna's card says a tablet nearby tried, as after a wrong code.
func TestNearbyOtherVersionTried(t *testing.T) {
	air, a, _ := nearbyPair(t)
	a.s.handle(inNearby, `{"do":"show"}`)
	a.waitNear("the code", func(v nearbyView) bool { return v.State == "showing" && v.Text == nearShowText })
	raw, err := air.Radio(3).Dial(context.Background(), air.Radio(1).Addr())
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	// A hello of version 1 (magic, version, kind, 32 bytes) in a frame of two length bytes.
	body := append([]byte("GPN1\x01\x01"), make([]byte, 32)...)
	raw.Write(append([]byte{0, byte(len(body))}, body...))
	a.waitNear("tried", func(v nearbyView) bool { return v.State == "showing" && v.Text == nearTriedText && v.Code == "482913" })
	a.s.handle(inNearby, `{"do":"stop"}`)
	waitAir(t, air)
}

func TestNearbyCardWords(t *testing.T) {
	air, a, b := nearbyPair(t)
	b.s.handle(inNearby, `{"do":"type","code":"12345"}`)
	if v := b.waitNear("five digits refused", func(v nearbyView) bool { return v.Error }); v.State != "off" {
		t.Fatalf("five digits: %+v", v)
	}
	b.s.handle(inNearby, `{"do":"type","code":"482913"}`)
	b.waitNear("nobody", func(v nearbyView) bool { return v.Error && v.Text == nearNobodyText })
	if nearNobodyText != "No tablet with a code found. Hold the tablets close, check that the other shows its code and that Bluetooth is on on both." {
		t.Errorf("the card's line when no tablet was found: %q", nearNobodyText)
	}

	a.s.handle(inNearby, `{"do":"show"}`)
	a.waitNear("the code", func(v nearbyView) bool { return v.State == "showing" })
	b.s.handle(inNearby, `{"do":"type","code":"000000"}`)
	b.waitNear("wrong", func(v nearbyView) bool { return v.Error && v.Text == nearWrongText })
	// The host's card tells that a tablet tried and did not get in; the code stays.
	a.waitNear("tried", func(v nearbyView) bool { return v.State == "showing" && v.Text == nearTriedText && v.Code == "482913" })
	a.s.handle(inNearby, `{"do":"stop"}`)
	a.waitNear("off", func(v nearbyView) bool { return v.State == "off" && !v.Error })

	b.s.radio.(*nearby.StandIn).Off.Store(true)
	b.s.handle(inNearby, `{"do":"type","code":"482913"}`)
	b.waitNear("radio off", func(v nearbyView) bool { return v.Error && v.Text == nearOffText })
	// Bluetooth is switched only by the person, in the tablet's dropdown menu: the card says where.
	if nearOffText != "Bluetooth is off. Switch it on in the tablet's dropdown menu, then tap again." {
		t.Errorf("the card's line with Bluetooth off: %q", nearOffText)
	}
	a.s.radio.(*nearby.StandIn).Off.Store(true)
	a.s.handle(inNearby, `{"do":"show"}`)
	a.waitNear("radio off", func(v nearbyView) bool { return v.Error && v.Text == nearOffText })

	a.s.room.Name = ""
	a.s.radio.(*nearby.StandIn).Off.Store(false)
	a.s.handle(inNearby, `{"do":"show"}`)
	if v := a.waitNear("a name first", func(v nearbyView) bool { return v.Error }); v.Text != nearNameText {
		t.Fatalf("no name: %+v", v)
	}
	waitAir(t, air)
	for _, txt := range []string{nearShowText, nearHereText, nearLookText, nearStartText, nearOffText, nearNoRadioText,
		nearNobodyText, nearNoAnswerText, nearWrongText, nearBusyText, nearVersionText, nearTriesText, nearTriedText, nearFailText} {
		if w := forbidden.FindString(txt); w != "" {
			t.Errorf("%q has the word %q", txt, w)
		}
	}
}

// A game of play nearby comes back after a restart of the app as an ended game: "Played nearby. It ended when
// the app closed." on its card, never "The saved game did not load.", and nothing searches for the other
// tablet. It goes like any ended together game: Back brings the tablet's own game back, New takes its place.
func TestNearbySavedGame(t *testing.T) {
	air, a, b := nearbyPair(t)
	meet(t, a, b)
	sit(t, a, b)
	a.s.stop()
	b.s.stop()
	waitAir(t, air)
	for i, p := range []*slate{a, b} {
		q := newSlate(t, "", p.s.room.Name, p.dir)
		q.s.radio = air.Radio(byte(3 + i))
		q.s.handle(inReady, `{}`)
		if l, _ := q.k.last(outList); !strings.Contains(l, `"id":"seabattle"`) || !strings.Contains(l, `"saved":true`) {
			t.Fatalf("%s: the list does not show the saved game: %s", p.s.room.Name, l)
		}
		q.s.handle(inOpen, `{"game":"seabattle"}`)
		v := q.wait("the saved game", func(v togView) bool { return v.Link.State != "" })
		if v.Link.State != "ended" || v.Link.Text != link.NearClosed || !v.Link.Together {
			t.Fatalf("%s after the restart: %+v", p.s.room.Name, v.Link)
		}
		for _, n := range q.k.all(outNotice) {
			t.Errorf("%s: a notice after the restart: %s", p.s.room.Name, n)
		}
		if air.Adverts() != 0 || q.near().State != "off" {
			t.Fatalf("%s: play nearby runs after the restart: %+v", p.s.room.Name, q.near())
		}
		noRoomWords(t, q)
		if p == b { // Ben had his own game open before the table: Back brings it back
			q.s.handle(inLeave, `{"game":"seabattle","back":true}`)
			q.s.handle(inOpen, `{"game":"seabattle"}`)
			q.wait("Ben's own game back", func(v togView) bool { return v.Link.State == "" })
		} else { // New takes its place
			q.s.handle(inNew, `{"game":"seabattle"}`)
			q.wait("a new game in its place", func(v togView) bool { return v.Link.State == "" })
		}
		q.s.stop()
		r := newSlate(t, "", p.s.room.Name, p.dir)
		r.s.handle(inReady, `{}`)
		r.s.handle(inOpen, `{"game":"seabattle"}`)
		r.wait("the game", func(v togView) bool { return v.Phase != "" || v.Link.State != "" })
		if v := r.view(); v.Link.State != "" || len(r.k.all(outNotice)) != 0 {
			t.Fatalf("%s: the ended game came back after it went: %+v %q", p.s.room.Name, v.Link, r.k.all(outNotice))
		}
	}
	waitAir(t, air)
}
