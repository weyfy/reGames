package nearby

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// N-3: after the join a stranger holds a handshake place with code hellos sent just inside the hello time and
// dials again at once. The guest's channel closed (a short absence); its next channels open while the stranger
// keeps at it, and the hosting does not end through GoneAfter.
func TestAfterJoinHold(t *testing.T) {
	hl, pause := helloTimes()
	for _, wait := range []time.Duration{hl * 9 / 10, hl * 3} { // a code hello in time; a silent caller
		air := NewAir()
		hr := air.Radio(1)
		h := host(t, air, HostConfig{Radio: hr, Code: testCode, Hello: hl, Pause: pause, GoneAfter: 20 * hl})
		echo(h)
		j := newJoiner(air.Radio(2))
		if err := j.Join(context.Background(), testCode); err != nil {
			t.Fatal(err)
		}
		c, err := j.Dial(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		roundTrip(t, c, []byte("in"))
		ctx, cancel := context.WithCancel(context.Background())
		var wg sync.WaitGroup
		var answered atomic.Int32
		wg.Add(1)
		go holdPlace(ctx, &wg, air.Radio(3), hr.Addr(), wait, hello(kindCode, testShare()), &answered)
		time.Sleep(hl / 2)
		c.Close()
		t0 := time.Now()
		ok, first, dialing := 0, time.Duration(0), time.Duration(0)
		const rounds = 10
		for i := 0; i < rounds; i++ {
			t1 := time.Now()
			dc, err := j.Dial(context.Background())
			dialing += time.Since(t1)
			if err == nil {
				if ok == 0 {
					first = time.Since(t0)
				}
				ok++
				roundTrip(t, dc, []byte("back"))
				dc.Close()
			}
			time.Sleep(hl)
		}
		cancel()
		wg.Wait()
		st := h.State()
		select {
		case <-h.Done():
			t.Fatalf("wait %v: hosting ended: %v", wait, h.Err())
		default:
		}
		t.Logf("wait %v: %d of %d channels opened, the first after %v, %v a channel; the stranger's hellos answered %d; host %+v",
			wait, ok, rounds, first.Round(time.Millisecond), (dialing / rounds).Round(time.Millisecond), answered.Load(), st)
		if ok < rounds*7/10 || first > 10*hl || dialing/rounds > hl {
			t.Fatalf("wait %v: %d of %d channels opened, the first after %v, %v a channel", wait, ok, rounds, first, dialing/rounds)
		}
		if wait < hl && answered.Load() == 0 {
			t.Fatalf("wait %v: the stranger never held the place", wait)
		}
		j.Close()
		h.Close()
	}
}

// A stranger after the join (check review X, H-1). It heard the host's address (from the advert before the join, or
// when the advert came back) and dials it in a loop. Each kind of stranger runs until its ctx ends; answered counts
// the hellos the host answered with its share.
type afterJoinStranger func(ctx context.Context, r *StandIn, a Addr, answered *atomic.Int32)

// wrongTicketCaller: a ticket hello, then a cA it cannot make; the host answers "wrong". Before H-1's fix each
// "wrong" set the pause for every caller.
func wrongTicketCaller(ctx context.Context, r *StandIn, a Addr, answered *atomic.Int32) {
	for ctx.Err() == nil {
		raw, err := r.Dial(ctx, a)
		if err != nil {
			time.Sleep(2 * time.Millisecond)
			continue
		}
		raw.SetDeadline(time.Now().Add(5 * time.Second))
		writeFrame(raw, hello(kindTicket, testShare()))
		br := bufio.NewReader(raw)
		if f, err := readFrame(br, 64, make([]byte, 64)); err == nil && len(f) == helloLen {
			answered.Add(1)
			writeFrame(raw, bytes.Repeat([]byte{7}, macLen))
			readFrame(br, 64, make([]byte, 64))
		}
		raw.Close()
	}
}

// silentTicketHolder: a ticket hello, then nothing: it holds a handshake place for the handshake time, until the
// host closes it, and dials again at once.
func silentTicketHolder(ctx context.Context, r *StandIn, a Addr, answered *atomic.Int32) {
	for ctx.Err() == nil {
		raw, err := r.Dial(ctx, a)
		if err != nil {
			time.Sleep(2 * time.Millisecond)
			continue
		}
		raw.SetDeadline(time.Now().Add(5 * time.Second))
		writeFrame(raw, hello(kindTicket, testShare()))
		br := bufio.NewReader(raw)
		if f, err := readFrame(br, 64, make([]byte, 64)); err == nil && len(f) == helloLen {
			answered.Add(1)
			readFrame(br, 64, make([]byte, 64)) // until the host closes it
		}
		raw.Close()
	}
}

var afterJoinStrangers = []struct {
	name string
	run  []afterJoinStranger
}{
	{"one wrong-ticket caller", []afterJoinStranger{wrongTicketCaller}},
	{"two wrong-ticket callers", []afterJoinStranger{wrongTicketCaller, wrongTicketCaller}},
	{"two silent ticket holders", []afterJoinStranger{silentTicketHolder, silentTicketHolder}},
}

// strangerAfterJoin: a host with the app's proportions (hello, three hellos for the handshake, the pause; GoneAfter
// 20 hellos), a guest that is in with its lobby channel open, and the strangers of run at it. It gives the host, the
// joiner, the lobby channel and stop, which ends the strangers and reports what they got and the most handshakes
// and channels the host held at once.
func strangerAfterJoin(t *testing.T, run []afterJoinStranger) (h *Host, j *Joiner, lobby net.Conn, stop func() (answered int32, most int)) {
	t.Helper()
	hl, pause := helloTimes()
	air := NewAir()
	hr := air.Radio(1)
	// The host's log and state callbacks while the strangers run: no line or callback per stranger's channel.
	var told, changes atomic.Int32
	var counting atomic.Bool
	logf := func(s string) {
		if counting.Load() && s == "nearby: a try to come in failed" {
			told.Add(1)
		}
	}
	h, err := StartHost(context.Background(), HostConfig{Radio: hr, Code: testCode, Hello: hl, Handshake: 3 * hl, Pause: pause,
		Grace: 2 * hl, GoneAfter: 20 * hl, Log: logf}, func() {
		if counting.Load() {
			changes.Add(1)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close() })
	echo(h)
	j = newJoiner(air.Radio(2))
	j.GoneAfter = 20 * hl
	if err := j.Join(context.Background(), testCode); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { j.Close() })
	lobby, err = j.Dial(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(t, lobby, []byte("in"))
	time.Sleep(10 * time.Millisecond) // the join's own state callbacks
	counting.Store(true)
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	var answered atomic.Int32
	var most atomic.Int32
	for i, r := range run {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r(ctx, air.Radio(byte(10+i)), hr.Addr(), &answered)
		}()
	}
	// The cap: handshakes, answered checks and open channels together never pass MaxConns.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for ctx.Err() == nil {
			h.mu.Lock()
			n := int32(len(h.shakes) + h.held + len(h.open))
			h.mu.Unlock()
			if n > most.Load() {
				most.Store(n)
			}
			time.Sleep(time.Millisecond)
		}
	}()
	// The strangers are at it: the first answer they get, not a fixed time.
	waitFor(t, "the strangers reach a check", func() bool { return answered.Load() > 0 })
	return h, j, lobby, func() (int32, int) {
		cancel()
		wg.Wait()
		counting.Store(false)
		// The guest's own channels change the state (open, closed, back): a few callbacks, never one per
		// stranger's channel.
		if told.Load() != 0 || int(changes.Load()) > 4*rounds {
			t.Errorf("while the strangers ran: %d log lines of a failed try, %d state callbacks", told.Load(), changes.Load())
		}
		return answered.Load(), int(most.Load())
	}
}

// rounds: the guest's new channels in TestStrangerAfterJoinInPlay.
const rounds = 6

// H-1 (i): during play a stranger sends wrong tickets, or holds places with silent ticket hellos: the guest's new
// channels (a table, a request) open, no try is counted, and the host never holds more than MaxConns.
func TestStrangerAfterJoinInPlay(t *testing.T) {
	for _, tc := range afterJoinStrangers {
		h, j, lobby, stop := strangerAfterJoin(t, tc.run)
		ok, slow := 0, time.Duration(0)
		var last error
		for i := 0; i < rounds; i++ {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second) // a guard
			t0 := time.Now()
			c, err := j.Dial(ctx)
			cancel()
			slow = max(slow, time.Since(t0))
			if err != nil {
				last = err
				continue
			}
			ok++
			roundTrip(t, c, []byte("a table"))
			c.Close()
		}
		roundTrip(t, lobby, []byte("the lobby"))
		answered, most := stop()
		st := h.State()
		t.Logf("%s: %d of %d new channels opened, the slowest dial %v (last error %v); the stranger's hellos answered %d; at most %d of %d places held; host %+v",
			tc.name, ok, rounds, slow.Round(time.Millisecond), last, answered, most, h.cfg.MaxConns, st)
		if ok < rounds {
			t.Errorf("%s: %d of %d new channels opened during play (last: %v)", tc.name, ok, rounds, last)
		}
		if answered == 0 {
			t.Errorf("%s: the stranger never reached a check", tc.name)
		}
		if most > h.cfg.MaxConns || st.Tries != 0 || !st.Joined {
			t.Errorf("%s: at most %d places held, host %+v", tc.name, most, st)
		}
		lobby.Close()
		j.Close()
		h.Close()
	}
}

// H-1 (ii): the guest's channels closed (it slept a moment); while the stranger keeps at it, the guest dials as the
// lobby does (nearBackoff's waits, in hellos) and comes back well before GoneAfter: the game does not end.
func TestStrangerAfterJoinComeback(t *testing.T) {
	hl, _ := helloTimes()
	backoff := []time.Duration{0, hl, 2 * hl, 3 * hl}
	for _, tc := range afterJoinStrangers {
		h, j, lobby, stop := strangerAfterJoin(t, tc.run)
		lobby.Close()
		t0 := time.Now()
		back, dials := time.Duration(-1), 0
		for fail := 0; time.Since(t0) < 20*hl && j.Err() == nil; fail++ {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second) // a guard
			c, err := j.Dial(ctx)
			cancel()
			dials++
			if err == nil {
				back = time.Since(t0)
				roundTrip(t, c, []byte("back"))
				c.Close()
				break
			}
			time.Sleep(backoff[min(fail, len(backoff)-1)])
		}
		answered, most := stop()
		ended := "running"
		select {
		case <-h.Done():
			ended = "ended: " + h.Err().Error()
		default:
		}
		came := "never"
		if back >= 0 {
			came = "after " + back.Round(time.Millisecond).String()
		}
		t.Logf("%s: back %s (%d dials); the stranger's hellos answered %d; at most %d of %d places held; host %s %+v",
			tc.name, came, dials, answered, most, h.cfg.MaxConns, ended, h.State())
		if back < 0 || back > 10*hl || ended != "running" {
			t.Errorf("%s: the guest came back %s (GoneAfter %v), host %s", tc.name, came, 20*hl, ended)
		}
		if answered == 0 {
			t.Errorf("%s: the stranger never reached a check", tc.name)
		}
		if most > h.cfg.MaxConns || h.State().Tries != 0 {
			t.Errorf("%s: at most %d places held, host %+v", tc.name, most, h.State())
		}
		j.Close()
		h.Close()
	}
}

// The host's work for one stranger's wrong ticket after the join (check review X, H-1: without the pause a stranger
// gets as many as the radio carries): its share, K, the key schedule and the check, with the place's bookkeeping.
// go test -run '^$' -bench WrongTicketHandshake -benchmem ./link/nearby/
func BenchmarkWrongTicketHandshake(b *testing.B) {
	gh := frame(hello(kindTicket, testShare()))
	cA := frame(bytes.Repeat([]byte{7}, macLen))
	var ticket Ticket
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		a, c, err := Pair()
		if err != nil {
			b.Fatal(err)
		}
		a.Write(gh)
		a.Write(cA)
		_, _, err = serverHandshake(c, Tag{}, func(byte) ([]byte, bool) { return ticket[:], true },
			func(byte, []byte, bool) hostVerdict { return hostVerdict{} })
		if !errors.Is(err, ErrWrongCode) {
			b.Fatal(err)
		}
		a.Close()
		c.Close()
	}
}
