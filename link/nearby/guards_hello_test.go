package nearby

import (
	"bufio"
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// helloTimes: the host's Hello and Pause, real under a full run, shorter under -short.
func helloTimes() (hello, pause time.Duration) {
	if testing.Short() {
		return 150 * time.Millisecond, 150 * time.Millisecond
	}
	return time.Second, time.Second
}

// lateCaller dials a, waits, sends hb and reads the answer (review V's holder: it does not see a close while it
// waits).
func lateCaller(ctx context.Context, r *StandIn, a Addr, wait time.Duration, hb []byte) error {
	raw, err := r.Dial(ctx, a)
	if err != nil {
		return err
	}
	defer raw.Close()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(wait):
	}
	if err := writeFrame(raw, hb); err != nil {
		return err
	}
	raw.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, err = readFrame(bufio.NewReader(raw), 64, make([]byte, 64))
	return err
}

// holdPlace runs lateCaller again and again until ctx ends; answered counts the hellos the host answered.
func holdPlace(ctx context.Context, wg *sync.WaitGroup, r *StandIn, a Addr, wait time.Duration, hb []byte, answered *atomic.Int32) {
	defer wg.Done()
	for ctx.Err() == nil {
		if lateCaller(ctx, r, a, wait, hb) == nil {
			answered.Add(1)
		} else {
			time.Sleep(2 * time.Millisecond)
		}
	}
}

// v1Hello: a hello of version 1 (32 bytes of X25519 after the kind).
func v1Hello() []byte {
	return append(append([]byte(magic), 1, kindCode), make([]byte, 32)...)
}

// N-2: a stranger holds the one handshake place before the join with hellos sent just inside the hello time: a
// ticket hello (nobody holds a ticket yet) or a hello of another version. Of 15 joins of the right guest, each on a
// fresh hosting, most get in; both count tries (the host card says a tablet nearby tried; M-1 for the version).
func TestLateHellos(t *testing.T) {
	hl, pause := helloTimes()
	for _, tc := range []struct {
		name string
		hb   []byte
		try  bool
	}{
		{"ticket hello", hello(kindTicket, testShare()), true},
		{"version hello", v1Hello(), true},
	} {
		in, tries, answered := 0, 0, int32(0)
		const guests = 15
		for i := 0; i < guests; i++ {
			air := NewAir()
			hr := air.Radio(1)
			h := host(t, air, HostConfig{Radio: hr, Code: testCode, Hello: hl, Pause: pause})
			echo(h)
			ctx, cancel := context.WithCancel(context.Background())
			var wg sync.WaitGroup
			var n atomic.Int32
			wg.Add(1)
			go holdPlace(ctx, &wg, air.Radio(3), hr.Addr(), hl*9/10, tc.hb, &n)
			time.Sleep(hl / 5)
			j := newJoiner(air.Radio(2))
			j.JoinTime = 10 * hl
			if err := j.Join(context.Background(), testCode); err == nil {
				in++
			} else if i == 0 {
				t.Logf("%s: the guest's join: %v", tc.name, err)
			}
			st := h.State()
			tries += st.Tries
			cancel()
			wg.Wait()
			answered += n.Load()
			j.Close()
			h.Close()
		}
		t.Logf("%s: %d of %d joins got in; the stranger's hellos answered %d; tries counted %d", tc.name, in, guests, answered, tries)
		if in < guests*2/3 {
			t.Fatalf("%s: only %d of %d joins got in", tc.name, in, guests)
		}
		if answered == 0 {
			t.Fatalf("%s: the stranger never held the place", tc.name)
		}
		if tc.try && tries == 0 {
			t.Fatalf("%s: no try counted: the host card would not say a tablet nearby tried", tc.name)
		}
	}
}

// N-2, one by one: a silent caller is closed after Hello (not Handshake) and costs a try; a ticket hello while
// nobody is in gets "busy", a try and the pause; a hello of another version gets "another version", a try and the
// pause (check review X, M-1).
func TestHelloDeadlineAndPause(t *testing.T) {
	air := NewAir()
	hr := air.Radio(1)
	// The pause is wide, so the caller right after a try still finds it on a busy machine; Handshake is wider still,
	// so a silent caller closed after Hello is told apart from one closed after Handshake.
	h := host(t, air, HostConfig{Radio: hr, Code: testCode, Hello: 200 * time.Millisecond, Handshake: time.Minute, Pause: 3 * time.Second})
	echo(h)
	call := func(hb []byte) ([]byte, time.Duration) {
		t.Helper()
		raw, err := air.Radio(3).Dial(context.Background(), hr.Addr())
		if err != nil {
			t.Fatal(err)
		}
		defer raw.Close()
		raw.SetDeadline(time.Now().Add(30 * time.Second)) // a guard
		t0 := time.Now()
		if hb != nil {
			writeFrame(raw, hb)
		}
		ans, _ := readFrame(bufio.NewReader(raw), 64, make([]byte, 64))
		return ans, time.Since(t0)
	}
	free := func(tries int) { pauseOver(t, h, tries) } // after the pause
	before := deadlineLate(t, 200*time.Millisecond)
	_, d := call(nil)
	closedBy(t, d, 200*time.Millisecond, before) // after Hello, not after Handshake's minute
	if n := h.State().Tries; n != 1 {
		t.Fatalf("a silent caller: tries %d", n)
	}
	free(1)
	ans, _ := call(hello(kindTicket, testShare()))
	if ver, st, _, short, ok := parseHello(ans); !ok || ver != Version || st != statusBusy || !short {
		t.Fatalf("a ticket hello while nobody is in: answer %x", ans)
	}
	if n := h.State().Tries; n != 2 {
		t.Fatalf("a ticket hello while nobody is in: tries %d", n)
	}
	// The pause: the next caller is closed at once, without a hello.
	if ans, _ := call(hello(kindCode, testShare())); len(ans) != 0 {
		t.Fatalf("a caller right after a ticket hello got %x", ans)
	}
	free(2)
	ans, _ = call(v1Hello())
	if ver, st, _, _, ok := parseHello(ans); !ok || ver != Version || st != statusOld {
		t.Fatalf("a hello of version 1: answer %x", ans)
	}
	if ans, _ := call(hello(kindCode, testShare())); len(ans) != 0 {
		t.Fatalf("a caller right after a hello of another version got %x", ans)
	}
	if n := h.State().Tries; n != 3 {
		t.Fatalf("a hello of another version: tries %d, want 3", n)
	}
	free(3)
	if err := newJoiner(air.Radio(2)).Join(context.Background(), testCode); err != nil {
		t.Fatalf("the guest after it all: %v", err)
	}
	if errors.Is(h.Err(), ErrTooManyTries) {
		t.Fatal("hosting ended")
	}
}

// M-1 (check review X): a stranger sends hellos of another version as fast as the pause lets it, before anybody is
// in. Each is a try the host card shows ("a tablet nearby tried"), and the tenth ends the hosting with the words of
// ten wrong codes: the block is bounded and seen, not silent.
func TestVersionFloodEnds(t *testing.T) {
	hl, pause := helloTimes()
	air := NewAir()
	hr := air.Radio(1)
	var told, shown atomic.Int32
	var h *Host
	ready := make(chan struct{})
	h, err := StartHost(context.Background(), HostConfig{Radio: hr, Code: testCode, Hello: hl, Pause: pause,
		Log: func(s string) {
			if s == "nearby: a try to come in failed" {
				told.Add(1)
			}
		}}, func() {
		<-ready
		if st := h.State(); st.Tries > 0 && !st.Joined {
			shown.Add(1)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	close(ready)
	t.Cleanup(func() { h.Close() })
	echo(h)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var old atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(r *StandIn) {
			defer wg.Done()
			for ctx.Err() == nil {
				raw, err := r.Dial(ctx, hr.Addr())
				if err != nil {
					time.Sleep(2 * time.Millisecond)
					continue
				}
				raw.SetDeadline(time.Now().Add(2 * time.Second))
				writeFrame(raw, v1Hello())
				if ans, err := readFrame(bufio.NewReader(raw), 64, make([]byte, 64)); err == nil {
					if _, st, _, _, ok := parseHello(ans); ok && st == statusOld {
						old.Add(1)
					}
				}
				raw.Close()
			}
		}(air.Radio(byte(10 + i)))
	}
	t0 := time.Now()
	select {
	case <-h.Done():
	case <-time.After(10*pause + time.Minute): // a guard: ten pauses, and the rest is milliseconds alone
	}
	took := time.Since(t0)
	cancel()
	wg.Wait()
	st := h.State()
	t.Logf("ended after %v: %v; tries %d, \"another version\" answers %d, log lines %d, state callbacks with a try shown %d",
		took.Round(time.Millisecond), h.Err(), st.Tries, old.Load(), told.Load(), shown.Load())
	if !errors.Is(h.Err(), ErrTooManyTries) || st.Tries != 10 || old.Load() != 10 {
		t.Fatalf("a flood of hellos of another version: hosting %v, tries %d, answers %d; want ended after 10", h.Err(), st.Tries, old.Load())
	}
	if told.Load() != 10 || shown.Load() == 0 {
		t.Fatalf("a flood of hellos of another version: %d log lines, %d state callbacks with a try shown: silent", told.Load(), shown.Load())
	}
	quiet(t, air)
}
