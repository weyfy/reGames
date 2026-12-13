package link

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"gamespaper/games/seabattle"
)

// The room of play nearby (docs/nearby.md) has the address "nearby": nobody can type or save it, and a client
// for it reaches the room only through Settings.Near, never through the network.
func TestNearbyAddress(t *testing.T) {
	if _, err := ParseAddress(NearbyAddress); err == nil {
		t.Fatal("the nearby address can be typed")
	}
	if err := SaveSettings(t.TempDir(), Settings{Address: NearbyAddress}); err == nil {
		t.Fatal("the nearby address can be saved")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cl, err := NewClient(NearbyAddress)
	if err != nil {
		t.Fatal(err)
	}
	if err := cl.do(ctx, http.MethodGet, "/v1/lobby", nil, nil); !errors.Is(err, errNearbyOff) {
		t.Fatalf("without a dial: %v", err)
	}

	pl := &pipeListener{in: make(chan net.Conn, 4), done: make(chan struct{})}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{}`))
	})}
	go srv.Serve(pl)
	defer srv.Close()
	dials := 0
	set := Settings{Address: NearbyAddress, Near: &NearbyDial{Dial: func(context.Context) (net.Conn, error) {
		dials++
		a, b := net.Pipe()
		pl.in <- b
		return a, nil
	}}}
	cl, err = newClient(set)
	if err != nil {
		t.Fatal(err)
	}
	defer cl.CloseIdle()
	if err := cl.do(ctx, http.MethodGet, "/v1/lobby", nil, func([]byte) error { return nil }); err != nil {
		t.Fatalf("through the dial: %v", err)
	}
	if dials != 1 {
		t.Fatalf("%d dials", dials)
	}
}

// Settings stay comparable (a func field would break the == of other code): this line does not compile then.
var _ = Settings{} == Settings{}

type pipeListener struct {
	in   chan net.Conn
	done chan struct{}
}

func (l *pipeListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.in:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}

func (l *pipeListener) Close() error {
	select {
	case <-l.done:
	default:
		close(l.done)
	}
	return nil
}

func (l *pipeListener) Addr() net.Addr { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)} }

// During play nearby a game and the lobby never show a line of a game room on the network: a failing request is
// "Looking for the other tablet…" (never offline, never "Trying again"), and the helper ends the game (End).
func TestNearbyWords(t *testing.T) {
	FakeClock(t)
	ctx := context.Background()
	down := &NearbyDial{Dial: func(context.Context) (net.Conn, error) { return nil, errors.New("not reached") }}
	set := Settings{Address: NearbyAddress, Label: NearbyLabel, Name: "Anna", Key: NewKey(), Near: down}

	h := NewHall(set, []string{"seabattle"})
	if err := h.Connect(); err != nil {
		t.Fatal(err)
	}
	if v := h.View(); v.Text != NearConnecting {
		t.Fatalf("the lobby connects: %q", v.Text)
	}
	for i := 0; i < 20; i++ {
		job, _ := h.Think()
		if job == nil {
			t.Fatalf("the lobby stopped trying after %d tries (phase %s)", i, h.phase)
		}
		if apply := job(ctx); apply != nil {
			apply()
		}
		if v := h.View(); v.Trying || v.State == "offline" || roomLine(v.Text) {
			t.Fatalf("the lobby after %d failed tries: %+v", i+1, v)
		}
	}

	cl, err := newClient(set)
	if err != nil {
		t.Fatal(err)
	}
	r := &Remote{set: set, cl: cl, game: "seabattle", check: func(json.RawMessage) error { return nil },
		intent: "join", token: NewKey(), phase: phPlay, since0: true}
	p := &Paired{Remote: r, tb: Table{Game: "seabattle", Seat: 0, With: 2, Names: []string{"Anna", "Ben"},
		Signs: []int{0, 1}, Wins: []int{0, 0}}}
	link := func() map[string]any {
		var lv map[string]any
		json.Unmarshal(p.View().(map[string]json.RawMessage)["link"], &lv)
		return lv
	}
	for i := 0; i < 20; i++ {
		job := p.Think()
		if job == nil {
			t.Fatalf("the game stopped trying after %d tries", i)
		}
		if apply := job(ctx); apply != nil {
			apply()
		}
		lv := link()
		if lv["state"] != "away" || lv["text"] != NearLooking || lv["hint"] != NearClose || lv["trying"] != false || lv["near"] != true {
			t.Fatalf("the game after %d failed tries: %v", i+1, lv)
		}
	}
	// With the radio's word, it decides: a failing request with the other tablet's channel open is no away
	// (a held request after the other tablet came back), and an away tablet is away before a request fails.
	radioAway := false
	r.set.Near = &NearbyDial{Dial: down.Dial, Away: func() bool { return radioAway }}
	if lv := link(); lv["state"] == "away" || lv["text"] == NearLooking {
		t.Fatalf("failing, the radio says here: %v", lv)
	}
	radioAway, r.fail = true, 0
	if lv := link(); lv["state"] != "away" || lv["text"] != NearLooking || lv["hint"] != NearClose {
		t.Fatalf("the radio says away: %v", lv)
	}
	radioAway = false
	r.set.Near = down
	// The room's own ends, in the words of play nearby.
	for why, want := range map[string]string{WhyClosed: NearStopped, WhyAge: NearAge} {
		r.phase, r.final, r.st = phPlay, false, &State{Ended: EndedClosed, Why: why}
		r.take(*r.st)
		if lv := link(); lv["state"] != "ended" || lv["text"] != want {
			t.Fatalf("why %s: %v", why, lv)
		}
	}
	r.st = &State{Ended: EndedClosed}
	r.take(*r.st)
	if lv := link(); lv["text"] != NearEnded {
		t.Fatalf("the room closed the game: %v", lv)
	}
	// The helper ends the game: its sentence stays, whatever the room said last.
	r.st = &State{Ended: EndedClosed, Why: WhyClosed}
	p.End("You stopped play nearby.")
	if lv := link(); lv["state"] != "ended" || lv["text"] != "You stopped play nearby." || !p.Ended() || p.Think() != nil {
		t.Fatalf("after End: %v", lv)
	}
}

func roomLine(s string) bool {
	return strings.Contains(s, "game room") || strings.Contains(s, "does not answer") || strings.Contains(s, "Trying")
}

// A game of play nearby saved on the tablet comes back after a restart as an ended game that says so ("Played
// nearby. It ended when the app closed."): never a save that did not load, never a search for the other tablet.
func TestNearbySaveAfterRestart(t *testing.T) {
	tok := strings.Repeat("0a", 16)
	dial := &NearbyDial{Dial: func(context.Context) (net.Conn, error) {
		t.Error("a saved game of play nearby dialled")
		return nil, errors.New("no")
	}}
	set := Settings{Address: NearbyAddress, Near: dial}
	p, err := Seat(seabattle.Def(), set, Table{Game: "seabattle", Seat: 1, With: 7, Names: []string{"Anna", "Ben"},
		Signs: []int{0, 1}, Wins: []int{1, 0}, Ticket: &Ticket{Seat: 1, Token: tok, Game: "seabattle"}})
	if err != nil {
		t.Fatal(err)
	}
	paired, err := p.Save()
	if err != nil {
		t.Fatal(err)
	}
	plain, err := p.Remote.Save()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(plain), `"address":"nearby"`) {
		t.Fatalf("the save: %s", plain)
	}
	check := func(what string, r *Remote) {
		t.Helper()
		if !r.Ended() || r.Think() != nil {
			t.Fatalf("%s: not ended: phase %v", what, r.phase)
		}
		var v struct {
			Link linkView `json:"link"`
		}
		b, _ := json.Marshal(r.View())
		json.Unmarshal(b, &v)
		if v.Link.State != "ended" || v.Link.Text != NearClosed || !v.Link.Near {
			t.Fatalf("%s: %+v", what, v.Link)
		}
	}
	// The helper's own settings come in (with or without a session of play nearby running): the save wins.
	for _, in := range []Settings{{}, {Address: "127.0.0.1:8116", Name: "Anna"}, set} {
		r, err := Load(plain, seabattle.Def(), in)
		if err != nil {
			t.Fatalf("a game with a code: %v", err)
		}
		check("a game with a code", r)
		q, err := LoadPaired(paired, seabattle.Def(), in)
		if err != nil {
			t.Fatalf("a together game: %v", err)
		}
		check("a together game", q.Remote)
		if !q.Done() || q.Live() || q.Holds() {
			t.Fatalf("the together game is not behind the reader: done %v live %v", q.Done(), q.Live())
		}
	}
	if NearClosed != "Played nearby. It ended when the app closed." {
		t.Fatalf("the sentence: %q", NearClosed)
	}
}
