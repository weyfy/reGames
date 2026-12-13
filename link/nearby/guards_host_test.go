package nearby

// The host's guards of security review S (pack G9c, points 2 and 3): each test fails without its guard.

import (
	"bufio"
	"context"
	"crypto/rand"
	"errors"
	"testing"
	"time"
)

// S-2: wrong tickets do not end a running game: they get a close, no pause (H-1) and no try.
func TestWrongTicketsKeepTheGame(t *testing.T) {
	air := NewAir()
	h := host(t, air, quick(air.Radio(1), testCode))
	echo(h)
	j := newJoiner(air.Radio(2))
	if err := j.Join(context.Background(), testCode); err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	gc, err := j.Dial(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(t, gc, []byte("a move"))
	stranger := air.Radio(4)
	wrong := 0
	for i := 0; i < 12; i++ {
		raw, err := stranger.Dial(context.Background(), air.Radio(1).Addr())
		if err != nil {
			t.Fatalf("dial %d: %v", i, err)
		}
		raw.SetDeadline(time.Now().Add(20 * time.Second)) // a guard
		var bad Ticket
		rand.Read(bad[:])
		_, _, err = clientHandshake(raw, h.tag, kindTicket, bad[:])
		raw.Close()
		if errors.Is(err, ErrWrongCode) {
			wrong++
		}
		time.Sleep(10 * time.Millisecond)
	}
	if wrong < 10 {
		t.Fatalf("only %d of 12 wrong tickets reached the check", wrong)
	}
	select {
	case <-h.Done():
		t.Fatalf("hosting ended after %d wrong tickets: %v", wrong, h.Err())
	default:
	}
	if s := h.State(); s.Tries != 0 || !s.Joined {
		t.Fatalf("after %d wrong tickets: %+v", wrong, s)
	}
	roundTrip(t, gc, []byte("the next move"))
}

// S-3: a silent caller and a caller that sends a hello and then junk each cost a try and the pause; at MaxTries
// hosting ends.
func TestSilentCallerCostsATry(t *testing.T) {
	air := NewAir()
	cfg := quick(air.Radio(1), testCode)
	cfg.MaxTries = 3
	cfg.Pause = 3 * time.Second // the pause must still run when the test looks, also on a busy machine
	h := host(t, air, cfg)
	echo(h)
	silent := func() {
		t.Helper()
		raw, err := air.Radio(3).Dial(context.Background(), air.Radio(1).Addr())
		if err != nil {
			t.Fatal(err)
		}
		defer raw.Close()
		raw.SetReadDeadline(time.Now().Add(20 * time.Second)) // a guard
		raw.Read(make([]byte, 64))                            // until the host's deadline (Hello, 300 ms) closes it
	}
	junk := func() {
		t.Helper()
		raw, err := air.Radio(3).Dial(context.Background(), air.Radio(1).Addr())
		if err != nil {
			t.Fatal(err)
		}
		defer raw.Close()
		raw.Write(frame(hello(kindCode, testShare())))
		raw.SetReadDeadline(time.Now().Add(20 * time.Second)) // a guard
		if _, err := readFrame(bufio.NewReader(raw), 64, make([]byte, 64)); err != nil {
			t.Fatalf("the host's hello: %v", err)
		}
		raw.Write(frame(make([]byte, 40))) // a record that does not open
		raw.Read(make([]byte, 8))
	}
	before := deadlineLate(t, cfg.Hello)
	t0 := time.Now()
	silent()
	closedBy(t, time.Since(t0), cfg.Hello, before)
	if s := h.State(); s.Tries != 1 {
		t.Fatalf("after a silent caller: %+v, want 1 try", s)
	}
	h.mu.Lock()
	paused := time.Now().Before(h.next)
	h.mu.Unlock()
	if !paused {
		t.Fatal("no pause after a silent caller")
	}
	pauseOver(t, h, 1)
	junk()
	if s := h.State(); s.Tries != 2 {
		t.Fatalf("after a hello and junk: %+v, want 2 tries", s)
	}
	pauseOver(t, h, 2)
	silent()
	select {
	case <-h.Done():
	case <-time.After(20 * time.Second): // a guard
		t.Fatalf("hosting did not end after %d failed tries", h.State().Tries)
	}
	if !errors.Is(h.Err(), ErrTooManyTries) {
		t.Fatalf("hosting ended with %v", h.Err())
	}
	quiet(t, air)
}

// S-3: after the other tablet came in, a silent caller gets no pause and costs no try (its game goes on; review V,
// N-3: a pause there would let a stranger slow the comeback).
func TestSilentCallerAfterTheJoin(t *testing.T) {
	air := NewAir()
	cfg := quick(air.Radio(1), testCode)
	cfg.MaxTries = 2
	h := host(t, air, cfg)
	echo(h)
	j := newJoiner(air.Radio(2))
	if err := j.Join(context.Background(), testCode); err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	gc, err := j.Dial(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		raw, err := air.Radio(3).Dial(context.Background(), air.Radio(1).Addr())
		if err != nil {
			t.Fatal(err)
		}
		raw.SetReadDeadline(time.Now().Add(3 * time.Second))
		raw.Read(make([]byte, 64))
		raw.Close()
		time.Sleep(60 * time.Millisecond)
	}
	if s := h.State(); s.Tries != 0 || !s.Joined {
		t.Fatalf("after silent callers in a game: %+v", s)
	}
	roundTrip(t, gc, []byte("still here"))
}

// S-3: the handshake deadline is 3 seconds by default.
func TestHandshakeDeadline(t *testing.T) {
	air := NewAir()
	h, err := StartHost(context.Background(), HostConfig{Radio: air.Radio(1), Code: testCode}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	if d := h.cfg.Handshake; d != 3*time.Second {
		t.Fatalf("handshake deadline %v, want 3 s", d)
	}
}

// S-5: the advert has an end. A code nobody types ends after Wait; after the other tablet had been in and its
// last channel closed, the host advertises again for Again at most (even with a longer GoneAfter), then hosting
// ends: Done closes and nothing is left in the air.
func TestHostingEnds(t *testing.T) {
	air := NewAir()
	cfg := quick(air.Radio(1), testCode)
	cfg.Wait = 100 * time.Millisecond
	h := host(t, air, cfg)
	select {
	case <-h.Done():
	case <-time.After(20 * time.Second): // a guard
		t.Fatal("a code nobody typed did not end")
	}
	if !errors.Is(h.Err(), ErrNobodyJoined) {
		t.Fatalf("ended with %v", h.Err())
	}
	quiet(t, air)

	air = NewAir()
	cfg = quick(air.Radio(1), testCode)
	cfg.GoneAfter, cfg.Again = time.Minute, 3*time.Second // the advert must still be up when the test looks
	h = host(t, air, cfg)
	echo(h)
	j := newJoiner(air.Radio(2))
	if err := j.Join(context.Background(), testCode); err != nil {
		t.Fatal(err)
	}
	c, err := j.Dial(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(t, c, []byte("a game"))
	c.Close() // no goodbye: the other tablet went away
	waitFor(t, "the advert back", func() bool { return air.Adverts() == 1 })
	select {
	case <-h.Done():
	case <-time.After(cfg.Again + 20*time.Second): // a guard; GoneAfter is a minute
		t.Fatalf("hosting still runs %v after the other tablet went; %d adverts", cfg.Again+20*time.Second, air.Adverts())
	}
	if !errors.Is(h.Err(), ErrGone) {
		t.Fatalf("ended with %v", h.Err())
	}
	if n := air.Adverts(); n != 0 {
		t.Fatalf("%d adverts after the end", n)
	}
	quiet(t, air)
}
