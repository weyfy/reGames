package nearby

import (
	"bufio"
	"context"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// hangRadio: a radio service that does not answer Check or Advertise until the caller gives up.
type hangRadio struct {
	*StandIn
	check, advertise bool
}

func (r hangRadio) Check(ctx context.Context) error {
	if r.check {
		<-ctx.Done()
		return ctx.Err()
	}
	return r.StandIn.Check(ctx)
}

func (r hangRadio) Advertise(ctx context.Context, data []byte) (func(), error) {
	if r.advertise {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return r.StandIn.Advertise(ctx, data)
}

// N-5: StartHost and Join give Check and Advertise radioTime each; a radio service that does not answer ends
// them with ErrNoRadio. A cancel of the caller stays a cancel.
func TestRadioTime(t *testing.T) {
	old := radioTime.Swap(int64(200 * time.Millisecond))
	defer radioTime.Store(old)
	within := func(what string, want error, f func() error) {
		t.Helper()
		done := make(chan error, 1)
		go func() { done <- f() }()
		select {
		case err := <-done:
			if !errors.Is(err, want) {
				t.Fatalf("%s: %v, want %v", what, err, want)
			}
		case <-time.After(20 * time.Second): // a guard: radioTime is 200 ms, a radio that hangs would hang for good
			t.Fatalf("%s: still waiting for the radio after 20 s", what)
		}
	}
	air := NewAir()
	for _, r := range []hangRadio{{StandIn: air.Radio(1), check: true}, {StandIn: air.Radio(2), advertise: true}} {
		within("hosting", ErrNoRadio, func() error {
			h, err := StartHost(context.Background(), HostConfig{Radio: r, Code: testCode}, nil)
			if err == nil {
				h.Close()
			}
			return err
		})
	}
	within("joining", ErrNoRadio, func() error {
		return newJoiner(hangRadio{StandIn: air.Radio(3), check: true}).Join(context.Background(), testCode)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	within("joining, cancelled", context.DeadlineExceeded, func() error {
		return newJoiner(hangRadio{StandIn: air.Radio(4), check: true}).Join(ctx, testCode)
	})
	// The listener of the hosting that did not start is closed: a new one starts on the same radio.
	h, err := StartHost(context.Background(), HostConfig{Radio: air.Radio(2), Code: testCode}, nil)
	if err != nil {
		t.Fatal(err)
	}
	h.Close()
}

// guestUpTo runs the guest's side on a up to its proof: hello, the host's hello, cA. The answer is not read.
func guestUpTo(t *testing.T, a net.Conn, tag Tag, code string) *bufio.Reader {
	t.Helper()
	w := secretScalar(kindCode, []byte(code))
	x, _ := randomScalar()
	pA := share(w, x, pointM)
	if err := writeFrame(a, hello(kindCode, pA.compressed())); err != nil {
		t.Fatal(err)
	}
	r := bufio.NewReader(a)
	hh, err := readFrame(r, 64, make([]byte, 64))
	if err != nil {
		t.Fatal(err)
	}
	_, _, pB, short, ok := parseHello(hh)
	if !ok || short {
		t.Fatalf("the host's hello: %x", hh)
	}
	k, ok := sharedKey(w, x, pB, pointN)
	if !ok {
		t.Fatal("no key")
	}
	idA, idB := spakeIDs(tag)
	s := keySchedule(transcript(idA, idB, pA, pB, k, w), spakeAAD(kindCode))
	if err := writeFrame(a, s.cA); err != nil {
		t.Fatal(err)
	}
	return r
}

// pipeCaller hands one end of a pipe to the host's handshake as a caller its listener accepted; the pipe's
// writes block until the other end reads, so the host's answer waits for the test.
func pipeCaller(h *Host) net.Conn {
	a, b := net.Pipe()
	h.mu.Lock()
	s := h.addShake(b, Addr{})
	h.mu.Unlock()
	h.wg.Add(1)
	go h.handshake(s)
	a.SetDeadline(time.Now().Add(10 * time.Second))
	return a
}

// N-6 (S-10, S-15): the host does its bookkeeping in one locked step before its answer goes out. Its answer
// blocks here until the test has seen it: a wrong code is counted and a caller right after it is refused; a
// right code has the guest in.
func TestBookkeepingBeforeAnswer(t *testing.T) {
	air := NewAir()
	hr := air.Radio(1)
	// A long handshake time: the host's answer can wait for the test, never for a deadline.
	h := host(t, air, HostConfig{Radio: hr, Code: testCode, Pause: 2 * time.Second, Handshake: 10 * time.Second})
	echo(h)
	a := pipeCaller(h)
	r := guestUpTo(t, a, h.tag, "000001")
	waitFor(t, "the wrong code counted while its answer waits", func() bool { return h.State().Tries == 1 })
	raw, err := air.Radio(3).Dial(context.Background(), hr.Addr())
	if err != nil {
		t.Fatal(err)
	}
	raw.SetDeadline(time.Now().Add(20 * time.Second)) // a guard: alone the host refuses at once
	if _, _, err := clientHandshake(raw, h.tag, kindCode, []byte(testCode)); !errors.Is(err, errNoHello) {
		t.Fatalf("a caller while the wrong code's answer waits: %v", err)
	}
	raw.Close()
	if ans, err := readFrame(r, 64, make([]byte, 64)); err != nil || len(ans) != 1 || ans[0] != statusWrong {
		t.Fatalf("the answer to the wrong code: %x, %v", ans, err)
	}
	a.Close()

	h2 := host(t, air, HostConfig{Radio: air.Radio(5), Code: testCode, Handshake: 10 * time.Second})
	echo(h2)
	a = pipeCaller(h2)
	r = guestUpTo(t, a, h2.tag, testCode)
	waitFor(t, "the right code in while its answer waits", func() bool { return h2.State().Joined })
	if ans, err := readFrame(r, 64, make([]byte, 64)); err != nil || len(ans) != 1+macLen || ans[0] != statusOK {
		t.Fatalf("the answer to the right code: %x, %v", ans, err)
	}
	a.Close()
}

// N-2 with S-15: a ticket hello while nobody is in is counted, with its pause, before its "busy" goes out. The
// "busy" blocks here until the test has seen the try (run C of the guard runs: 1 in 200 saw it late).
func TestEarlyTicketCountedBeforeBusy(t *testing.T) {
	air := NewAir()
	h := host(t, air, HostConfig{Radio: air.Radio(1), Code: testCode, Pause: 2 * time.Second, Handshake: 10 * time.Second})
	echo(h)
	a := pipeCaller(h)
	defer a.Close()
	if err := writeFrame(a, hello(kindTicket, testShare())); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the early ticket counted while its busy waits", func() bool { return h.State().Tries == 1 })
	ans, err := readFrame(bufio.NewReader(a), 64, make([]byte, 64))
	if ver, st, _, short, ok := parseHello(ans); err != nil || !ok || ver != Version || st != statusBusy || !short {
		t.Fatalf("the answer to an early ticket: %x, %v", ans, err)
	}
}

// M-1 with S-15: a hello of another version while nobody is in is counted, with its pause, before "another
// version" goes out. The answer blocks here until the test has seen the try.
func TestVersionCountedBeforeOld(t *testing.T) {
	air := NewAir()
	h := host(t, air, HostConfig{Radio: air.Radio(1), Code: testCode, Pause: 2 * time.Second, Handshake: 10 * time.Second})
	echo(h)
	a := pipeCaller(h)
	defer a.Close()
	if err := writeFrame(a, v1Hello()); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the hello of another version counted while its answer waits", func() bool { return h.State().Tries == 1 })
	h.mu.Lock()
	paused := time.Now().Before(h.next)
	h.mu.Unlock()
	ans, err := readFrame(bufio.NewReader(a), 64, make([]byte, 64))
	if ver, st, _, short, ok := parseHello(ans); err != nil || !ok || ver != Version || st != statusOld || !short || !paused {
		t.Fatalf("the answer to a hello of another version: %x, %v (the pause set before it: %v)", ans, err, paused)
	}
}

// N-7: the right code's answer does not go out (the caller went), and Wait ran out meanwhile: the code is not
// spent, nobody took it, and the hosting ends with ErrNobodyJoined.
func TestWaitWhileAnswerFails(t *testing.T) {
	air := NewAir()
	h := host(t, air, HostConfig{Radio: air.Radio(1), Code: testCode, Wait: 300 * time.Millisecond})
	echo(h)
	a := pipeCaller(h)
	guestUpTo(t, a, h.tag, testCode)
	waitFor(t, "the right code in while its answer waits", func() bool { return h.State().Joined })
	// Wait fires and finds somebody in: the event, not a fixed sleep.
	waitFor(t, "the Wait timer fired", func() bool { h.mu.Lock(); defer h.mu.Unlock(); return h.waited })
	select {
	case <-h.Done():
		t.Fatalf("hosting ended with somebody in: %v", h.Err())
	default:
	}
	a.Close() // the answer does not go out
	select {
	case <-h.Done():
	case <-time.After(20 * time.Second): // a guard: alone it ends at once
		t.Fatalf("hosting still waits after Wait ran out (joined %v)", h.State().Joined)
	}
	if !errors.Is(h.Err(), ErrNobodyJoined) {
		t.Fatalf("hosting ended with %v", h.Err())
	}
}

// N-4 (review Z): the right code's answer does not go out while channels that came after it are in their
// handshake. The code is not spent again, and those channels were let in without the one place and the pause
// before the join: they close without a word. Without that, each code hello among them got a code check side by
// side with the others, and each silent one a try when its hello time ran out.
func TestAnswerFailsWithOthersInFlight(t *testing.T) {
	air := NewAir()
	hr := air.Radio(1)
	var told atomic.Int32
	h, err := StartHost(context.Background(), HostConfig{Radio: hr, Code: testCode, Hello: 300 * time.Millisecond,
		Handshake: 10 * time.Second, Pause: 50 * time.Millisecond, Log: func(s string) {
			if s == "nearby: a try to come in failed" {
				told.Add(1)
			}
		}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	echo(h)
	a := pipeCaller(h)
	guestUpTo(t, a, h.tag, testCode)
	waitFor(t, "the right code in while its answer waits", func() bool { return h.State().Joined })
	const guessers, silent = 3, 3
	var raws []net.Conn
	for i := 0; i < guessers+silent; i++ {
		raw, err := air.Radio(byte(10+i)).Dial(context.Background(), hr.Addr())
		if err != nil {
			t.Fatal(err)
		}
		defer raw.Close()
		raws = append(raws, raw)
		// One after the other: the stand-in's listener queues two channels at most.
		waitFor(t, "the strangers' channels in their handshake", func() bool {
			h.mu.Lock()
			defer h.mu.Unlock()
			return len(h.shakes) == i+1
		})
	}
	a.Close() // the answer does not go out
	waitFor(t, "the code not spent", func() bool { return !h.State().Joined })
	var wg sync.WaitGroup
	var wrong atomic.Int32
	for _, raw := range raws[:guessers] {
		wg.Add(1)
		go func() {
			defer wg.Done()
			raw.SetDeadline(time.Now().Add(20 * time.Second)) // a guard
			if _, _, err := clientHandshake(raw, h.tag, kindCode, []byte("000001")); errors.Is(err, ErrWrongCode) {
				wrong.Add(1)
			}
		}()
	}
	wg.Wait()
	// The silent ones' hello time: wait until their handshakes are gone, not a fixed time. That they go after
	// Hello is pinned by TestSilentCaller and its kin; here only what they leave behind counts.
	waitFor(t, "the silent ones' handshakes closed", func() bool { h.mu.Lock(); defer h.mu.Unlock(); return len(h.shakes) == 0 })
	if n := h.State().Tries; n != 0 || told.Load() != 0 || wrong.Load() != 0 {
		t.Fatalf("the channels that came after the failed answer: %d tries, %d log lines, %d code checks answered",
			n, told.Load(), wrong.Load())
	}
	// The code still works, at once.
	j := newJoiner(air.Radio(2))
	defer j.Close()
	if err := j.Join(context.Background(), testCode); err != nil {
		t.Fatalf("the join after the failed answer: %v", err)
	}
}
