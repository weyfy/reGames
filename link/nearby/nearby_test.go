package nearby

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// The tests run on the stand-in radio (standin.go): channels are kernel packet socket pairs, adverts live in
// an Air. Each guard of docs/nearby.md section 5 has a test here that fails without the guard.

const testCode = "482913"

func quick(r Radio, code string) HostConfig {
	return HostConfig{Radio: r, Code: code, Hello: 300 * time.Millisecond, Handshake: 300 * time.Millisecond, Pause: 50 * time.Millisecond}
}

func newJoiner(r Radio) *Joiner {
	j := NewJoiner(r)
	j.Search, j.Settle, j.DialTime, j.Refind = 10*time.Second, 50*time.Millisecond, time.Second, 300*time.Millisecond
	return j
}

// echo serves the host's channels: every byte comes back.
func echo(h *Host) {
	go func() {
		for {
			c, err := h.Accept()
			if err != nil {
				return
			}
			go func() { io.Copy(c, c); c.Close() }()
		}
	}()
}

func roundTrip(t *testing.T, c net.Conn, msg []byte) {
	t.Helper()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	defer c.SetDeadline(time.Time{})
	if _, err := c.Write(msg); err != nil {
		t.Fatalf("write: %v", err)
	}
	got := make([]byte, len(msg))
	if _, err := io.ReadFull(c, got); err != nil {
		t.Fatalf("read: %v", err)
	}
	if !bytes.Equal(got, msg) {
		t.Fatalf("the echo differs")
	}
}

// waitFor polls cond for up to 3 s.
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	// A guard against a wait that never ends; the conditions come within milliseconds alone. A wall clock says
	// little on a busy machine, so the bound is wide.
	end := time.Now().Add(20 * time.Second)
	for !cond() {
		if time.Now().After(end) {
			t.Fatalf("waited in vain: %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// deadlineLate measures, in the same run and under the same load, how late a read deadline of d fires: a read
// on a fresh pair that nobody answers. A host's deadline is bounded by it, not by a fixed wall clock.
func deadlineLate(t *testing.T, d time.Duration) time.Duration {
	t.Helper()
	a, b, err := Pair()
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	defer b.Close()
	end := time.Now().Add(d)
	a.SetReadDeadline(end)
	if _, err := a.Read(make([]byte, 8)); err == nil {
		t.Fatal("the reference read got bytes")
	}
	return max(0, time.Since(end))
}

// closedBy checks that a silent caller, closed after took, was closed by the host's Hello deadline: at most
// Hello, a second and three times how late a reference deadline of the same length fired just before and just
// after. A host that kept the caller for Hello and 5 s more fails it.
func closedBy(t *testing.T, took, hello, before time.Duration) {
	t.Helper()
	late := max(before, deadlineLate(t, hello))
	most := hello + time.Second + 3*late
	t.Logf("the silent caller was closed after %v; a reference deadline of %v fired %v late, so at most %v",
		took.Round(time.Millisecond), hello, late.Round(time.Millisecond), most.Round(time.Millisecond))
	if took > most {
		t.Fatalf("the silent caller was closed after %v, more than Hello %v, a second and three times the reference",
			took.Round(time.Millisecond), hello)
	}
}

// quiet checks that nothing of play nearby is left in the air: no advert, no listener.
// shut: c was closed from the other side; a read that only waits out its deadline does not count.
func shut(t *testing.T, c net.Conn, what string) {
	t.Helper()
	c.SetReadDeadline(time.Now().Add(20 * time.Second)) // a guard: the close comes at once alone
	_, err := c.Read(make([]byte, 8))
	var ne net.Error
	if err == nil || errors.As(err, &ne) && ne.Timeout() {
		t.Fatalf("%s is still open (%v)", what, err)
	}
}

// pauseOver waits until the host counted tries tries and the pause after the last one is over: the event, not a
// fixed sleep (on a busy machine the host may count the try after the caller saw its close).
func pauseOver(t *testing.T, h *Host, tries int) {
	t.Helper()
	waitFor(t, "the pause after the try", func() bool {
		h.mu.Lock()
		defer h.mu.Unlock()
		return h.tries == tries && !time.Now().Before(h.next)
	})
}

func quiet(t *testing.T, air *Air) {
	t.Helper()
	waitFor(t, "no advert and no listener", func() bool { return air.Adverts() == 0 && air.Listeners() == 0 })
}

func host(t *testing.T, air *Air, cfg HostConfig) *Host {
	t.Helper()
	h, err := StartHost(context.Background(), cfg, nil)
	if err != nil {
		t.Fatalf("StartHost: %v", err)
	}
	t.Cleanup(func() { h.Close() })
	return h
}

func TestJoinTalkAndTickets(t *testing.T) {
	air := NewAir()
	h := host(t, air, quick(air.Radio(1), testCode))
	echo(h)
	if air.Adverts() != 1 || air.Listeners() != 1 {
		t.Fatalf("hosting: %d adverts, %d listeners", air.Adverts(), air.Listeners())
	}
	j := newJoiner(air.Radio(2))
	if err := j.Join(context.Background(), testCode); err != nil {
		t.Fatalf("Join: %v", err)
	}
	c, err := j.Dial(context.Background())
	if err != nil {
		t.Fatalf("first Dial: %v", err)
	}
	roundTrip(t, c, []byte("hello"))
	roundTrip(t, c, bytes.Repeat([]byte("x"), 5000)) // several records
	// While the other tablet has a channel open, the host does not advertise.
	waitFor(t, "advert off while joined", func() bool { return air.Adverts() == 0 && h.State().Joined })
	c2, err := j.Dial(context.Background())
	if err != nil {
		t.Fatalf("ticket Dial: %v", err)
	}
	roundTrip(t, c2, []byte("again"))
	if n := h.State().Channels; n != 2 {
		t.Fatalf("channels %d, want 2", n)
	}
	// With no channel left, the advert comes back (a sleep, out of range and back).
	c.Close()
	c2.Close()
	waitFor(t, "advert back", func() bool { return air.Adverts() == 1 && h.State().Channels == 0 })
	c3, err := j.Dial(context.Background())
	if err != nil {
		t.Fatalf("Dial after all closed: %v", err)
	}
	roundTrip(t, c3, []byte("back"))
	h.Close()
	quiet(t, air)
	if h.Err() != nil {
		t.Fatalf("Err after Close: %v", h.Err())
	}
	j.Close()
}

// The guest's Close says goodbye inside the sealed channel: the host ends at once with ErrLeft, with a channel
// open and with none (then Close opens one with the ticket for it).
func TestGoodbye(t *testing.T) {
	for _, open := range []bool{true, false} {
		air := NewAir()
		h := host(t, air, quick(air.Radio(1), testCode))
		echo(h)
		j := newJoiner(air.Radio(2))
		if err := j.Join(context.Background(), testCode); err != nil {
			t.Fatal(err)
		}
		c, err := j.Dial(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		roundTrip(t, c, []byte("hello"))
		if !open {
			c.Close()
			waitFor(t, "no channel open", func() bool { return h.State().Channels == 0 })
		}
		t0 := time.Now()
		j.Close()
		select {
		case <-h.Done():
		case <-time.After(30 * time.Second): // a guard: alone the goodbye comes within milliseconds
			t.Fatalf("open %v: the host did not hear the goodbye", open)
		}
		if !errors.Is(h.Err(), ErrLeft) {
			t.Fatalf("open %v: hosting ended with %v", open, h.Err())
		}
		// Without the goodbye the host would wait GoneAfter (3 minutes); 30 seconds tell the two apart on a busy
		// machine too.
		if d := time.Since(t0); d > 30*time.Second {
			t.Fatalf("open %v: the goodbye took %v", open, d)
		}
		quiet(t, air)
	}
}

// The host stops: the guest's joiner ends with ErrStopped. With a channel open its goodbye comes inside it; with
// none open the next channel finds nobody listening. A new code on that tablet answers the old ticket only with a
// plain "busy" that proves nothing (anybody nearby could send it, review V N-1): that channel fails, the session
// lives on and ends with ErrGone after GoneAfter.
func TestHostStops(t *testing.T) {
	for _, how := range []string{"goodbye", "nobody listens", "new code"} {
		air := NewAir()
		h := host(t, air, quick(air.Radio(1), testCode))
		echo(h)
		j := newJoiner(air.Radio(2))
		want := ErrStopped
		if how == "new code" {
			j.GoneAfter, want = 2*time.Second, ErrGone
		}
		if err := j.Join(context.Background(), testCode); err != nil {
			t.Fatal(err)
		}
		c, err := j.Dial(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		roundTrip(t, c, []byte("hello"))
		if how != "goodbye" {
			c.Close()
			waitFor(t, "no channel open", func() bool { return h.State().Channels == 0 })
		} else {
			go io.Copy(io.Discard, c) // the lobby's held request reads
		}
		h.Close()
		if how == "new code" {
			h2 := host(t, air, quick(air.Radio(1), "555123"))
			echo(h2)
			defer h2.Close()
		}
		if how == "nobody listens" {
			if _, err := j.Dial(context.Background()); !errors.Is(err, ErrStopped) {
				t.Fatalf("%s: a channel after the host stopped: %v", how, err)
			}
		}
		if how == "new code" {
			if _, err := j.Dial(context.Background()); !errors.Is(err, ErrBusy) {
				t.Fatalf("%s: a channel after the host stopped: %v", how, err)
			}
			if _, err := j.Dial(context.Background()); errors.Is(err, ErrStopped) || err == nil {
				t.Fatalf("%s: the second channel: %v", how, err)
			}
			select {
			case <-j.Done():
				t.Fatalf("%s: a plain busy ended the session: %v", how, j.Err())
			default:
			}
		}
		select {
		case <-j.Done():
		case <-time.After(30 * time.Second): // a guard: GoneAfter is 2 seconds here, the rest milliseconds
			t.Fatalf("%s: the guest did not hear the end", how)
		}
		if !errors.Is(j.Err(), want) {
			t.Fatalf("%s: the guest ended with %v", how, j.Err())
		}
		if _, err := j.Dial(context.Background()); err == nil {
			t.Fatalf("%s: a channel after the end", how)
		}
		j.Close()
	}
}

// A goodbye is an empty record: data never makes one, and the reader ends with io.EOF after it.
func TestGoodbyeRecord(t *testing.T) {
	a, b, _ := sealedPair(t)
	if n, err := a.Write(nil); n != 0 || err != nil {
		t.Fatalf("a write of nothing: %d, %v", n, err)
	}
	a.Write([]byte("last"))
	heard := false
	b.OnBye(func() { heard = true })
	a.Goodbye()
	got, err := io.ReadAll(b)
	if string(got) != "last" || err != nil || !heard {
		t.Fatalf("read %q, %v, goodbye heard %v", got, err, heard)
	}
	if n, err := b.Read(make([]byte, 4)); n != 0 || err != io.EOF {
		t.Fatalf("a read after the goodbye: %d, %v", n, err)
	}
}

// The host's own lobby reaches the room in memory, with the loopback address; the other tablet's channels
// carry the fixed guest address.
func TestAddresses(t *testing.T) {
	air := NewAir()
	h := host(t, air, quick(air.Radio(1), testCode))
	got := make(chan net.Conn, 2)
	go func() {
		for {
			c, err := h.Accept()
			if err != nil {
				return
			}
			got <- c
		}
	}()
	own, err := h.DialLocal(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer own.Close()
	if a := (<-got).RemoteAddr().String(); !strings.HasPrefix(a, "127.0.0.1:") {
		t.Fatalf("own lobby address %s", a)
	}
	j := newJoiner(air.Radio(2))
	if err := j.Join(context.Background(), testCode); err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	if a := (<-got).RemoteAddr().String(); !strings.HasPrefix(a, "169.254.7.2:") {
		t.Fatalf("guest address %s", a)
	}
	if s := (Addr{B: [6]byte{1, 2, 3, 4, 5, 6}}).String(); strings.Contains(s, ":") {
		t.Fatalf("an address prints as %q", s)
	}
}

// Guard: the code check (wrong code refused, counted).
func TestWrongCode(t *testing.T) {
	air := NewAir()
	h := host(t, air, quick(air.Radio(1), testCode))
	echo(h)
	j := newJoiner(air.Radio(2))
	if err := j.Join(context.Background(), "000000"); !errors.Is(err, ErrWrongCode) {
		t.Fatalf("Join with a wrong code: %v", err)
	}
	if s := h.State(); s.Tries != 1 || s.Joined {
		t.Fatalf("after a wrong code: %+v", s)
	}
	if _, err := j.Dial(context.Background()); err == nil {
		t.Fatal("a refused joiner opened a channel")
	}
	pauseOver(t, h, 1)
	if err := newJoiner(air.Radio(3)).Join(context.Background(), testCode); err != nil {
		t.Fatalf("the right code after a wrong one: %v", err)
	}
}

// Guard: the try limit ends hosting, and with it the advert and the listener.
func TestTooManyTries(t *testing.T) {
	air := NewAir()
	cfg := quick(air.Radio(1), testCode)
	cfg.MaxTries = 3
	h := host(t, air, cfg)
	echo(h)
	for i := 0; i < 3; i++ {
		pauseOver(t, h, i)
		if err := newJoiner(air.Radio(2)).Join(context.Background(), "111111"); !errors.Is(err, ErrWrongCode) {
			t.Fatalf("try %d: %v", i, err)
		}
	}
	select {
	case <-h.Done():
	case <-time.After(20 * time.Second): // a guard: alone it ends at once
		t.Fatal("hosting did not end after the try limit")
	}
	if !errors.Is(h.Err(), ErrTooManyTries) {
		t.Fatalf("Err %v", h.Err())
	}
	quiet(t, air)
	time.Sleep(60 * time.Millisecond)
	if err := newJoiner(air.Radio(3)).Join(context.Background(), testCode); err == nil {
		t.Fatal("the right code worked after hosting ended")
	}
}

// Guard: the pause after a wrong try (no handshake for a moment, so guessing is slow).
func TestPauseAfterWrongTry(t *testing.T) {
	air := NewAir()
	cfg := quick(air.Radio(1), testCode)
	cfg.Pause = 3 * time.Second // the next dial must land in it, also on a busy machine
	h := host(t, air, cfg)
	echo(h)
	if err := newJoiner(air.Radio(2)).Join(context.Background(), "222222"); !errors.Is(err, ErrWrongCode) {
		t.Fatalf("wrong code: %v", err)
	}
	t0 := time.Now()
	raw, err := air.Radio(3).Dial(context.Background(), air.Radio(1).Addr())
	if err != nil {
		t.Fatal(err)
	}
	raw.SetDeadline(time.Now().Add(20 * time.Second))
	if _, _, err := clientHandshake(raw, h.tag, kindCode, []byte(testCode)); !errors.Is(err, errNoHello) {
		t.Fatalf("a try right after a wrong one: %v", err)
	}
	raw.Close()
	if n := h.State().Tries; n != 1 {
		t.Fatalf("tries %d: a refused caller in the pause must not count", n)
	}
	// Join dials again after a channel closed before the host's hello: it gets in when the pause is over.
	if err := newJoiner(air.Radio(3)).Join(context.Background(), testCode); err != nil {
		t.Fatalf("a join after the pause: %v", err)
	}
	if d := time.Since(t0); d < 300*time.Millisecond {
		t.Fatalf("a join %v after the wrong try, in the pause", d)
	}
	if n := h.State().Tries; n != 1 {
		t.Fatalf("tries %d: a refused caller in the pause must not count", n)
	}
}

// Guard: the code works once; a third tablet, even with the right code, is told the host is busy.
func TestThirdCaller(t *testing.T) {
	air := NewAir()
	h := host(t, air, quick(air.Radio(1), testCode))
	echo(h)
	j := newJoiner(air.Radio(2))
	if err := j.Join(context.Background(), testCode); err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	c, _ := j.Dial(context.Background())
	defer c.Close()
	// The advert is off now; the third caller dials the host directly, as a stranger who heard it before.
	raw, err := air.Radio(3).Dial(context.Background(), air.Radio(1).Addr())
	if err != nil {
		t.Fatal(err)
	}
	raw.SetDeadline(time.Now().Add(20 * time.Second))
	if _, _, err := clientHandshake(raw, h.tag, kindCode, []byte(testCode)); !errors.Is(err, ErrBusy) {
		t.Fatalf("third caller with the code: %v", err)
	}
	raw.Close()
	if s := h.State(); s.Tries != 0 || s.Channels != 1 {
		t.Fatalf("after the third caller: %+v", s)
	}
}

// Guard: a ticket opens channels, a wrong ticket does not: it gets a close, no pause and no try (S-2, H-1).
func TestWrongTicket(t *testing.T) {
	air := NewAir()
	h := host(t, air, quick(air.Radio(1), testCode))
	echo(h)
	j := newJoiner(air.Radio(2))
	if err := j.Join(context.Background(), testCode); err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	raw, err := air.Radio(3).Dial(context.Background(), air.Radio(1).Addr())
	if err != nil {
		t.Fatal(err)
	}
	raw.SetDeadline(time.Now().Add(20 * time.Second))
	var forged Ticket
	// The host sends its "no" and closes: the stand-in's socket pair may report the close first (a reset).
	_, _, err = clientHandshake(raw, h.tag, kindTicket, forged[:])
	if !errors.Is(err, ErrWrongCode) && !errors.Is(err, syscall.ECONNRESET) {
		t.Fatalf("a forged ticket: %v", err)
	}
	raw.Close()
	// A wrong ticket counts no try and sets no pause (S-2; check review X, H-1): a pause would keep the guest's
	// channels out. The host freed its place before its "no" went out (S-15): at once, no try, no pause, the
	// place is free.
	h.mu.Lock()
	tries, paused, busy := h.tries, time.Now().Before(h.next), len(h.shakes)
	h.mu.Unlock()
	if tries != 0 || paused || busy != 0 {
		t.Fatalf("after a forged ticket: tries %d, pause %v, handshakes %d; want 0, false, 0", tries, paused, busy)
	}
	// The guest's own channel opens at the first dial, right after the stranger's "no".
	raw2, err := air.Radio(2).Dial(context.Background(), air.Radio(1).Addr())
	if err != nil {
		t.Fatal(err)
	}
	raw2.SetDeadline(time.Now().Add(20 * time.Second))
	_, _, err = clientHandshake(raw2, h.tag, kindTicket, j.ticket[:])
	raw2.Close()
	if err != nil {
		t.Fatalf("the guest's ticket right after a forged one: %v", err)
	}
}

// Guard: the handshake deadline. A silent caller is closed, and the right guest gets in afterwards.
func TestSilentCaller(t *testing.T) {
	air := NewAir()
	cfg := quick(air.Radio(1), testCode)
	h := host(t, air, cfg)
	echo(h)
	before := deadlineLate(t, cfg.Hello)
	t0 := time.Now()
	raw, err := air.Radio(3).Dial(context.Background(), air.Radio(1).Addr())
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	raw.SetReadDeadline(time.Now().Add(30 * time.Second)) // a guard
	if _, err := raw.Read(make([]byte, 64)); err == nil {
		t.Fatal("the silent caller got bytes")
	}
	// The host closes after Hello (300 ms), bounded by a reference deadline in the same run.
	closedBy(t, time.Since(t0), cfg.Hello, before)
	// A silent caller costs a try while nobody is in (S-3), counted before the host closes it.
	if n := h.State().Tries; n != 1 {
		t.Fatalf("a silent caller counted %d tries, want 1", n)
	}
	if err := newJoiner(air.Radio(2)).Join(context.Background(), testCode); err != nil {
		t.Fatalf("join after the silent caller: %v", err)
	}
}

// Guard: one handshake at a time. A second caller during a check is closed at once.
func TestOneHandshakeAtATime(t *testing.T) {
	air := NewAir()
	cfg := quick(air.Radio(1), testCode)
	cfg.Hello, cfg.Handshake = time.Minute, time.Minute // the silent caller holds its place all through the test
	h := host(t, air, cfg)
	echo(h)
	silent, err := air.Radio(3).Dial(context.Background(), air.Radio(1).Addr())
	if err != nil {
		t.Fatal(err)
	}
	defer silent.Close()
	waitFor(t, "the silent caller in its handshake", func() bool {
		h.mu.Lock()
		defer h.mu.Unlock()
		return len(h.shakes) == 1
	})
	second, err := air.Radio(4).Dial(context.Background(), air.Radio(1).Addr())
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	second.SetDeadline(time.Now().Add(time.Second))
	if _, _, err := clientHandshake(second, h.tag, kindCode, []byte(testCode)); err == nil {
		t.Fatal("a second handshake ran beside the first")
	}
	if h.State().Joined {
		t.Fatal("the second caller came in")
	}
}

// Guard: the cap on channels of the other tablet.
func TestChannelCap(t *testing.T) {
	air := NewAir()
	cfg := quick(air.Radio(1), testCode)
	cfg.MaxConns = 2
	h := host(t, air, cfg)
	echo(h)
	j := newJoiner(air.Radio(2))
	if err := j.Join(context.Background(), testCode); err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	c1, _ := j.Dial(context.Background())
	c2, err := j.Dial(context.Background())
	if err != nil {
		t.Fatalf("second channel: %v", err)
	}
	roundTrip(t, c1, []byte("1"))
	roundTrip(t, c2, []byte("2"))
	if _, err := j.Dial(context.Background()); err == nil {
		t.Fatal("a third channel opened over the cap")
	}
	if n := h.State().Channels; n != 2 {
		t.Fatalf("channels %d", n)
	}
	c2.Close()
	waitFor(t, "a channel freed", func() bool { return h.State().Channels == 1 })
	c3, err := j.Dial(context.Background())
	if err != nil {
		t.Fatalf("a channel after one closed: %v", err)
	}
	roundTrip(t, c3, []byte("3"))
}

// Guard: the size limit, and broken messages, before and after the handshake.
func TestBrokenAndOversized(t *testing.T) {
	air := NewAir()
	h := host(t, air, quick(air.Radio(1), testCode))
	echo(h)
	send := func(name string, b []byte) {
		t.Helper()
		raw, err := air.Radio(3).Dial(context.Background(), air.Radio(1).Addr())
		if err != nil {
			t.Fatal(err)
		}
		defer raw.Close()
		raw.Write(b)
		raw.SetReadDeadline(time.Now().Add(20 * time.Second)) // a guard: the close comes at once alone
		n, err := raw.Read(make([]byte, 128))
		if err == nil && n > 0 {
			t.Fatalf("%s: the host answered %d bytes", name, n)
		}
		var ne net.Error
		if errors.As(err, &ne) && ne.Timeout() {
			t.Fatalf("%s: the host kept the channel open", name)
		}
	}
	big := make([]byte, 2)
	binary.BigEndian.PutUint16(big, 0xffff)
	// Each broken caller costs a try and the pause (S-3): wait the pause out between them.
	send("a huge length", append(big, make([]byte, 100)...))
	pauseOver(t, h, 1)
	send("not a hello", append([]byte{0, 38}, bytes.Repeat([]byte("z"), 38)...))
	pauseOver(t, h, 2)
	send("a short hello", frame(append([]byte(magic), Version)))
	pauseOver(t, h, 3)
	send("a hello without a point", frame(hello(kindCode, nil)))
	pauseOver(t, h, 4)
	send("an unknown kind", frame(hello(9, testShare())))
	pauseOver(t, h, 5)
	send("a point not on the curve", frame(hello(kindCode, append([]byte{2}, bytes.Repeat([]byte{0xff}, 32)...))))
	pauseOver(t, h, 6)
	if s := h.State(); s.Joined || s.Tries != 6 {
		t.Fatalf("after broken callers: %+v, want 6 tries", s)
	}
	if err := newJoiner(air.Radio(2)).Join(context.Background(), testCode); err != nil {
		t.Fatalf("join after broken callers: %v", err)
	}
}

func frame(b []byte) []byte {
	var buf bytes.Buffer
	writeFrame(&buf, b)
	return buf.Bytes()
}

// sealedPair runs a handshake over a socket pair: the guest's Conn, the host's Conn, and the guest's raw side.
func sealedPair(t *testing.T) (*Conn, *Conn, net.Conn) {
	t.Helper()
	a, b, err := Pair()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Close(); b.Close() })
	var hc *Conn
	var herr error
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		hc, _, herr = serverHandshake(b, Tag{1, 2, 3, 4}, func(byte) ([]byte, bool) { return []byte(testCode), true },
			func(k byte, secret []byte, proved bool) hostVerdict { return hostVerdict{ok: proved} })
	}()
	gc, _, err := clientHandshake(a, Tag{1, 2, 3, 4}, kindCode, []byte(testCode))
	wg.Wait()
	if err != nil || herr != nil {
		t.Fatalf("handshake: %v / %v", err, herr)
	}
	return gc, hc, a
}

func TestRecords(t *testing.T) {
	gc, hc, raw := sealedPair(t)
	go gc.Write(bytes.Repeat([]byte("r"), 3000))
	got := make([]byte, 3000)
	if _, err := io.ReadFull(hc, got); err != nil {
		t.Fatal(err)
	}
	// An oversized record ends the reading side.
	big := make([]byte, 2+maxFrame+1)
	binary.BigEndian.PutUint16(big, uint16(maxFrame+1))
	raw.Write(big)
	hc.SetReadDeadline(time.Now().Add(20 * time.Second))
	if _, err := hc.Read(make([]byte, 10)); !errors.Is(err, ErrBroken) {
		t.Fatalf("an oversized record: %v", err)
	}
}

func TestRecordTampered(t *testing.T) {
	gc, hc, raw := sealedPair(t)
	_ = gc
	// A record sealed with no key the host knows (a sniffer replaying or forging) does not open.
	raw.Write(frame(bytes.Repeat([]byte{7}, 40)))
	hc.SetReadDeadline(time.Now().Add(20 * time.Second))
	if _, err := hc.Read(make([]byte, 10)); !errors.Is(err, ErrBroken) {
		t.Fatalf("a forged record: %v", err)
	}
}

// The host's proof: a tablet that does not know the code cannot pass as the host (it still gets the guest's
// proof, docs/nearby.md section 5: so the guest sends it once, to one tablet).
func TestFakeHost(t *testing.T) {
	a, b, err := Pair()
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	defer b.Close()
	go serverHandshake(b, Tag{1, 2, 3, 4}, func(byte) ([]byte, bool) { return []byte("999999"), true },
		func(byte, []byte, bool) hostVerdict { return hostVerdict{ok: true} }) // says yes to anything, without the code
	a.SetDeadline(time.Now().Add(20 * time.Second))
	if _, _, err := clientHandshake(a, Tag{1, 2, 3, 4}, kindCode, []byte(testCode)); !errors.Is(err, ErrBroken) {
		t.Fatalf("a host without the code: %v", err)
	}
}

// Another version: the host answers "old", the joiner says so; a joiner that hears only another version's
// advert says so too.
func TestOtherVersion(t *testing.T) {
	air := NewAir()
	h := host(t, air, quick(air.Radio(1), testCode))
	echo(h)
	raw, err := air.Radio(3).Dial(context.Background(), air.Radio(1).Addr())
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	// A guest of version 1: its hello carried 32 bytes of X25519. The answer: "another version", in a form a
	// tablet of version 1 reads as such (magic, then a version byte not its own).
	var v1 [32]byte
	rand.Read(v1[:])
	raw.Write(frame(append([]byte{'G', 'P', 'N', '1', 1, kindCode}, v1[:]...)))
	raw.SetReadDeadline(time.Now().Add(20 * time.Second))
	hh, err := readFrame(bufio.NewReader(raw), 64, make([]byte, 64))
	if err != nil {
		t.Fatal(err)
	}
	if _, st, _, short, ok := parseHello(hh); !ok || st != statusOld || !short || string(hh[:4]) != magic || hh[4] == 1 {
		t.Fatalf("answer to version 1: %x", hh)
	}
	// No tablet of another version dials this advert: such a hello is a stranger's, and costs a try (check review
	// X, M-1): the card says a tablet tried.
	if s := h.State(); s.Tries != 1 {
		t.Fatalf("a hello of version 1 counted no try: %+v", s)
	}
	h.Close()

	air2 := NewAir()
	old := air2.Radio(1)
	stop, _ := old.Advertise(context.Background(), []byte{Version + 1, 1, 2, 3, 4})
	defer stop()
	if err := newJoiner(air2.Radio(2)).Join(context.Background(), testCode); !errors.Is(err, ErrVersion) {
		t.Fatalf("only another version nearby: %v", err)
	}
}

func TestJoinErrors(t *testing.T) {
	air := NewAir()
	r := air.Radio(2)
	j := newJoiner(r)
	j.Search = 200 * time.Millisecond
	if err := j.Join(context.Background(), testCode); !errors.Is(err, ErrNobody) {
		t.Fatalf("nobody: %v", err)
	}
	if err := j.Join(context.Background(), "12345"); !errors.Is(err, ErrWrongCode) {
		t.Fatalf("five digits: %v", err)
	}
	r.Off.Store(true)
	if err := j.Join(context.Background(), testCode); !errors.Is(err, ErrRadioOff) {
		t.Fatalf("radio off: %v", err)
	}
	if _, err := StartHost(context.Background(), quick(air.Radio(1), "12a456"), nil); err == nil {
		t.Fatal("a code with a letter")
	}
	off := air.Radio(1)
	off.Off.Store(true)
	if _, err := StartHost(context.Background(), quick(off, testCode), nil); !errors.Is(err, ErrRadioOff) {
		t.Fatalf("host with the radio off: %v", err)
	}
	quiet(t, air)
}

// slowDial: the hosting tablet is heard, but no channel to it opens until the time is up.
type slowDial struct{ *StandIn }

func (slowDial) Dial(ctx context.Context, _ Addr) (net.Conn, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

// Join lasts at most JoinTime, whatever part is slow (the search, the channel, the code check), and a cancel
// ends it at once.
func TestJoinTime(t *testing.T) {
	air := NewAir()
	// A silent tablet: it advertises and takes a channel, and never answers the code check.
	sr := air.Radio(3)
	ln, err := sr.Listen()
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	held := make(chan net.Conn, 8)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			held <- c
		}
	}()
	timed := func(what string, r Radio, cancelAfter time.Duration, want error) {
		t.Helper()
		j := NewJoiner(r)
		j.Settle, j.JoinTime = 50*time.Millisecond, 600*time.Millisecond
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		if cancelAfter > 0 {
			j.JoinTime = time.Minute
			time.AfterFunc(cancelAfter, cancel)
		}
		t0 := time.Now()
		err := j.Join(ctx, testCode)
		d := time.Since(t0)
		if !errors.Is(err, want) {
			t.Fatalf("%s: %v, want %v", what, err, want)
		}
		if limit := j.JoinTime; cancelAfter > 0 {
			if d > cancelAfter+5*time.Second { // without the cancel Join would run JoinTime, a minute
				t.Fatalf("%s: Join ended %v after the cancel", what, d-cancelAfter)
			}
		} else if d < limit-100*time.Millisecond || d > limit+5*time.Second { // a lower bound and a guard
			t.Fatalf("%s: Join took %v (JoinTime %v)", what, d, limit)
		}
		j.Close()
	}
	timed("nobody", air.Radio(2), 0, ErrNobody)
	timed("nobody, cancel", air.Radio(2), 200*time.Millisecond, context.Canceled)

	stop, err := sr.Advertise(context.Background(), beacon(Version, Tag{1, 2, 3, 4}))
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	timed("no channel opens", slowDial{air.Radio(2)}, 0, ErrNoAnswer)
	timed("no channel opens, cancel", slowDial{air.Radio(2)}, 200*time.Millisecond, context.Canceled)
	timed("a silent code check", air.Radio(2), 0, ErrNoAnswer)
	timed("a silent code check, cancel", air.Radio(2), 300*time.Millisecond, context.Canceled)
	if len(held) == 0 {
		t.Fatal("the silent tablet took no channel")
	}
}

// The host vanishes in the middle: the guest's channels end, and a new channel fails in bounded time.
func TestHostVanishes(t *testing.T) {
	air := NewAir()
	hr := air.Radio(1)
	h := host(t, air, quick(hr, testCode))
	echo(h)
	gr := air.Radio(2)
	j := newJoiner(gr)
	j.Search = 300 * time.Millisecond
	if err := j.Join(context.Background(), testCode); err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	c, _ := j.Dial(context.Background())
	roundTrip(t, c, []byte("before"))
	hr.Gone.Store(true)
	air.Away(hr.Addr(), true)
	air.Cut(hr.Addr())
	shut(t, c, "a channel to a vanished host")
	t0 := time.Now()
	if _, err := j.Dial(context.Background()); err == nil {
		t.Fatal("a channel to a vanished host opened")
	}
	if d := time.Since(t0); d > 10*time.Second {
		t.Fatalf("Dial to a vanished host took %v", d)
	}
}

// The other tablet drops without a goodbye (asleep, out of range): after Grace the host's State says Away; its
// ticket brings it back without a new code; gone for longer than GoneAfter, the hosting ends with ErrGone.
func TestAwayAndBack(t *testing.T) {
	air := NewAir()
	cfg := quick(air.Radio(1), testCode)
	cfg.Grace, cfg.GoneAfter = 150*time.Millisecond, 5*time.Second // each round must come back inside GoneAfter
	h := host(t, air, cfg)
	echo(h)
	gr := air.Radio(2)
	j := newJoiner(gr)
	j.Grace, j.GoneAfter = cfg.Grace, time.Minute
	if err := j.Join(context.Background(), testCode); err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	drop := func() {
		gr.Gone.Store(true)
		air.Cut(gr.Addr())
	}
	for round := 0; round < 3; round++ {
		c, err := j.Dial(context.Background())
		if err != nil {
			t.Fatalf("round %d: the ticket did not bring the guest back: %v", round, err)
		}
		roundTrip(t, c, []byte("move"))
		if h.State().Away || j.Away() {
			t.Fatalf("round %d: away with a channel open", round)
		}
		drop()
		shut(t, c, "a channel of a dropped guest")
		c.Close() // the lobby closes a broken channel
		waitFor(t, "the host sees the guest away", func() bool { return h.State().Away })
		waitFor(t, "the guest looks for the host", func() bool { return j.Away() })
		select {
		case <-h.Done():
			t.Fatalf("round %d: hosting ended while the guest was away: %v", round, h.Err())
		default:
		}
		gr.Gone.Store(false)
	}
	c, err := j.Dial(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(t, c, []byte("last"))
	drop()
	t0 := time.Now()
	select {
	case <-h.Done():
	case <-time.After(cfg.GoneAfter + 20*time.Second): // a guard
		t.Fatal("hosting did not end after GoneAfter")
	}
	if !errors.Is(h.Err(), ErrGone) {
		t.Fatalf("hosting ended with %v", h.Err())
	}
	if d := time.Since(t0); d < cfg.GoneAfter-100*time.Millisecond {
		t.Fatalf("hosting ended after %v, before GoneAfter", d)
	}
	quiet(t, air)
}

// The hosting tablet drops without a goodbye: the joiner's Away turns (Changed is called), and after GoneAfter
// its session ends with ErrGone.
func TestJoinerGone(t *testing.T) {
	air := NewAir()
	hr := air.Radio(1)
	h := host(t, air, quick(hr, testCode))
	echo(h)
	j := newJoiner(air.Radio(2))
	var turns atomic.Int32
	j.Grace, j.GoneAfter, j.Changed = 100*time.Millisecond, time.Second, func() { turns.Add(1) }
	if err := j.Join(context.Background(), testCode); err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	c, _ := j.Dial(context.Background())
	roundTrip(t, c, []byte("before"))
	hr.Gone.Store(true)
	air.Away(hr.Addr(), true)
	air.Cut(hr.Addr())
	shut(t, c, "a channel to a vanished host")
	c.Close()
	t0 := time.Now()
	waitFor(t, "the guest looks for the host", func() bool { return j.Away() && turns.Load() == 1 })
	select {
	case <-j.Done():
	case <-time.After(20 * time.Second): // a guard: GoneAfter is a second here
		t.Fatal("the joiner did not end after GoneAfter")
	}
	if !errors.Is(j.Err(), ErrGone) {
		t.Fatalf("the joiner ended with %v", j.Err())
	}
	if d := time.Since(t0); d < 900*time.Millisecond {
		t.Fatalf("the joiner ended after %v, before GoneAfter", d)
	}
	if _, err := j.Dial(context.Background()); !errors.Is(err, ErrGone) {
		t.Fatalf("a channel after the end: %v", err)
	}
}

// The joining tablet slept longer than GoneAfter (its timers stood still): the hosting tablet ended for that,
// and its first channel after the wake says ErrGone, not ErrStopped.
func TestJoinerWokeLate(t *testing.T) {
	air := NewAir()
	h := host(t, air, quick(air.Radio(1), testCode))
	echo(h)
	j := newJoiner(air.Radio(2))
	j.GoneAfter = time.Minute
	if err := j.Join(context.Background(), testCode); err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	c, _ := j.Dial(context.Background())
	roundTrip(t, c, []byte("before"))
	c.Close()
	waitFor(t, "no channel open", func() bool { return h.State().Channels == 0 })
	j.mu.Lock()
	j.lostAt = j.lostAt.Add(-2 * time.Minute) // the wall clock went on while the tablet slept
	j.mu.Unlock()
	h.Close()
	if _, err := j.Dial(context.Background()); !errors.Is(err, ErrGone) {
		t.Fatalf("the first channel after the wake: %v", err)
	}
	if !errors.Is(j.Err(), ErrGone) {
		t.Fatalf("the joiner ended with %v", j.Err())
	}
}

// A code nobody takes ends after Wait: the advert stops, the listener closes. A code taken before Wait stays.
func TestNobodyJoins(t *testing.T) {
	air := NewAir()
	cfg := quick(air.Radio(1), testCode)
	cfg.Wait = 400 * time.Millisecond
	t0 := time.Now()
	h := host(t, air, cfg)
	select {
	case <-h.Done():
	case <-time.After(20 * time.Second): // a guard: Wait is 400 ms here
		t.Fatal("the code did not end after Wait")
	}
	if !errors.Is(h.Err(), ErrNobodyJoined) {
		t.Fatalf("hosting ended with %v", h.Err())
	}
	if d := time.Since(t0); d < cfg.Wait {
		t.Fatalf("ended after %v, before Wait", d)
	}
	quiet(t, air)

	cfg.Wait = 5 * time.Second // the join must come inside Wait, also on a busy machine
	h = host(t, air, cfg)
	echo(h)
	j := newJoiner(air.Radio(2))
	if err := j.Join(context.Background(), testCode); err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	select {
	case <-h.Done():
		t.Fatalf("a taken code ended after Wait: %v", h.Err())
	case <-time.After(cfg.Wait + 2*time.Second):
	}
	h.Close()
}

// Exit paths: every way hosting ends leaves no advert and no listener.
func TestExitPaths(t *testing.T) {
	t.Run("Close", func(t *testing.T) {
		air := NewAir()
		h := host(t, air, quick(air.Radio(1), testCode))
		h.Close()
		quiet(t, air)
	})
	t.Run("Close while joined", func(t *testing.T) {
		air := NewAir()
		h := host(t, air, quick(air.Radio(1), testCode))
		echo(h)
		j := newJoiner(air.Radio(2))
		if err := j.Join(context.Background(), testCode); err != nil {
			t.Fatal(err)
		}
		c, _ := j.Dial(context.Background())
		h.Close()
		quiet(t, air)
		shut(t, c, "the guest's channel after Close")
		j.Close()
	})
	t.Run("Close during a handshake", func(t *testing.T) {
		air := NewAir()
		cfg := quick(air.Radio(1), testCode)
		cfg.Handshake = time.Minute
		h := host(t, air, cfg)
		raw, err := air.Radio(3).Dial(context.Background(), air.Radio(1).Addr())
		if err != nil {
			t.Fatal(err)
		}
		defer raw.Close()
		waitFor(t, "in the handshake", func() bool { h.mu.Lock(); defer h.mu.Unlock(); return len(h.shakes) == 1 })
		t0 := time.Now()
		h.Close()
		// Waiting for the handshake would take Handshake, a minute; 20 seconds tell the two apart on a busy machine.
		if d := time.Since(t0); d > 20*time.Second {
			t.Fatalf("Close waited %v for a handshake", d)
		}
		quiet(t, air)
	})
	t.Run("the listener fails", func(t *testing.T) {
		air := NewAir()
		r := air.Radio(1)
		ln, _ := r.Listen() // the channel number is taken
		if _, err := StartHost(context.Background(), quick(r, testCode), nil); err == nil {
			t.Fatal("hosting started without a listener")
		}
		if air.Adverts() != 0 {
			t.Fatal("an advert without a listener")
		}
		ln.Close()
		quiet(t, air)
	})
	t.Run("the advert fails", func(t *testing.T) {
		air := NewAir()
		if _, err := StartHost(context.Background(), quick(&noAdvert{air.Radio(1)}, testCode), nil); err == nil {
			t.Fatal("hosting started without an advert")
		}
		quiet(t, air)
	})
	t.Run("the listener breaks", func(t *testing.T) {
		air := NewAir()
		h := host(t, air, quick(air.Radio(1), testCode))
		air.mu.Lock()
		l := air.lns[air.Radio(1).Addr()]
		air.mu.Unlock()
		l.Close()
		select {
		case <-h.Done():
		case <-time.After(20 * time.Second): // a guard: alone it ends at once
			t.Fatal("hosting went on without its listener")
		}
		quiet(t, air)
	})
}

type noAdvert struct{ *StandIn }

func (noAdvert) Advertise(context.Context, []byte) (func(), error) {
	return nil, errors.New("stand-in: no advert")
}

func TestCodes(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 200; i++ {
		c := NewCode()
		if !ValidCode(c) {
			t.Fatalf("NewCode gave %q", c)
		}
		seen[c] = true
	}
	if len(seen) < 190 {
		t.Fatalf("only %d different codes of 200", len(seen))
	}
	for _, bad := range []string{"", "12345", "1234567", "12 456", "١٢٣٤٥٦"} {
		if ValidCode(bad) {
			t.Fatalf("ValidCode(%q)", bad)
		}
	}
}

func TestBeacon(t *testing.T) {
	v, tag, ok := parseBeacon(beacon(Version, Tag{9, 8, 7, 6}))
	if !ok || v != Version || tag != (Tag{9, 8, 7, 6}) {
		t.Fatal("beacon round trip")
	}
	if _, _, ok := parseBeacon([]byte{1, 2}); ok {
		t.Fatal("a short beacon")
	}
}
