package nearby

import (
	"bufio"
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// M-1 (review Z): after the join a stranger opens channels as fast as it likes, silent or with a ticket's hello
// that then goes silent. Each such channel holds a handshake place for the hello time or the handshake time; at
// about 7 channels a hello time they took every place, and the guest's new channels (a table, a request, the way
// back after a sleep) were refused for as long as the stranger kept at it.

// floodUnit is a second of the test clock: the app's hello time (1 s) is one unit, its handshake time three.
const floodUnit = 150 * time.Millisecond

// floodBound is the guest's way back under a flood: its channel opens at its first dial, within one hello time
// (1 s on the tablet).
const floodBound = floodUnit

// flooder opens a channel to a every `every` from the radio radios(i) gives for its i-th channel, until ctx ends.
// With hb it sends hb and reads the host's hello; then it stays silent until the host closes the channel.
func flooder(ctx context.Context, wg *sync.WaitGroup, radios func(i int) *StandIn, a Addr, every time.Duration, hb []byte, opened, answered *atomic.Int32) {
	defer wg.Done()
	tick := time.NewTicker(every)
	defer tick.Stop()
	for i := 0; ; i++ {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			raw, err := radios(i).Dial(ctx, a)
			if err != nil {
				return
			}
			opened.Add(1)
			defer raw.Close()
			stop := context.AfterFunc(ctx, func() { raw.Close() })
			defer stop()
			raw.SetDeadline(time.Now().Add(time.Minute))
			br := bufio.NewReader(raw)
			if hb != nil {
				if writeFrame(raw, hb) != nil {
					return
				}
				if f, err := readFrame(br, 64, make([]byte, 64)); err != nil || len(f) != helloLen {
					return
				}
				answered.Add(1)
			}
			readFrame(br, 64, make([]byte, 64)) // silent until the host closes it
		}()
	}
}

type floodResult struct {
	ops, fails, retries, opened, answered, told, changes, most, tries int
	worst, calm                                                       time.Duration
	ended                                                             string
}

// flood: a host with the app's proportions and a guest that is in with its lobby open; a stranger at rate channels
// a unit (from one radio, or from a fresh address each channel with many) for span units. Meanwhile the guest
// opens a table on its open lobby, then closes everything, waits until the host has it away, and comes back, in
// turn, one unit apart.
func flood(t *testing.T, rate, span int, hb []byte, many bool) floodResult {
	t.Helper()
	air := NewAir()
	hr := air.Radio(1)
	var told, changes atomic.Int32
	logf := func(s string) {
		if s == "nearby: a try to come in failed" {
			told.Add(1)
		}
	}
	h, err := StartHost(context.Background(), HostConfig{Radio: hr, Code: testCode, Hello: floodUnit, Handshake: 3 * floodUnit,
		Pause: floodUnit, Grace: 2 * floodUnit, GoneAfter: 20 * floodUnit, Log: logf}, func() { changes.Add(1) })
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	echo(h)
	gr := air.Radio(2)
	j := newJoiner(gr)
	j.GoneAfter = 20 * floodUnit
	var r0 floodResult
	if err := j.Join(context.Background(), testCode); err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	lobby, err := j.Dial(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(t, lobby, []byte("in"))
	// The guest's dials without the stranger, in the same process: on a busy machine every dial is slower, so the
	// bound under the flood is floodBound plus three of the slowest calm dial.
	for range 3 {
		t0 := time.Now()
		c, err := j.Dial(context.Background())
		calm := time.Since(t0)
		if err != nil {
			t.Fatalf("a dial without the stranger: %v", err)
		}
		c.Close()
		r0.calm = max(r0.calm, calm)
	}
	time.Sleep(20 * time.Millisecond) // the join's own state callbacks
	told.Store(0)
	changes.Store(0)

	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	var opened, answered, most atomic.Int32
	one := air.Radio(10)
	radios := func(i int) *StandIn {
		if many {
			return air.Radio(byte(10 + i%240))
		}
		return one
	}
	wg.Add(2)
	go flooder(ctx, &wg, radios, hr.Addr(), floodUnit/time.Duration(rate), hb, &opened, &answered)
	go func() {
		defer wg.Done()
		for ctx.Err() == nil {
			h.mu.Lock()
			n := int32(len(h.shakes) + h.held + len(h.open))
			h.mu.Unlock()
			most.Store(max(most.Load(), n))
			time.Sleep(time.Millisecond)
		}
	}()
	waitFor(t, "the stranger at it", func() bool { return opened.Load() > 0 }) // the event, not a fixed sleep

	r := r0
	dial := func() bool {
		d0 := gr.Dials.Load()
		dc, dcancel := context.WithTimeout(context.Background(), 30*time.Second) // a guard
		t0 := time.Now()
		c, err := j.Dial(dc)
		took := time.Since(t0)
		dcancel()
		r.ops++
		r.worst = max(r.worst, took)
		if n := int(gr.Dials.Load() - d0); n > 1 {
			r.retries += n - 1
		}
		if err != nil {
			r.fails++
			return false
		}
		roundTrip(t, c, []byte("a request"))
		if lobby == nil {
			lobby = c
		} else {
			c.Close()
		}
		return true
	}
	end := time.Now().Add(time.Duration(span) * floodUnit)
	for i := 0; time.Now().Before(end); i++ {
		if i%2 == 1 && lobby != nil {
			// The way back: everything closed, the host has the guest away, then its lobby dials again.
			lobby.Close()
			lobby = nil
			time.Sleep(3 * floodUnit)
		}
		dial()
		time.Sleep(floodUnit)
	}
	cancel()
	wg.Wait()
	if lobby != nil {
		lobby.Close()
	}
	r.opened, r.answered, r.told, r.changes, r.most = int(opened.Load()), int(answered.Load()), int(told.Load()), int(changes.Load()), int(most.Load())
	st := h.State()
	r.tries = st.Tries
	r.ended = "running"
	select {
	case <-h.Done():
		r.ended = "ended: " + h.Err().Error()
	default:
		if !st.Joined {
			r.ended = "not joined"
		}
	}
	return r
}

// The stranger opens channels at 2, 10 and 50 a second, silent or with a ticket's hello, for 60 s of test clock,
// from its one radio. Every time the guest comes back at its first dial within floodBound; the stranger costs no
// try, no pause, no log line and no screen change (the guest's own channels make at most 4 state callbacks each:
// open, closed, away, the advert back), and the host never holds more than MaxConns.
func TestStrangerFloodAfterJoin(t *testing.T) {
	const span = 60
	kinds := []struct {
		name string
		hb   []byte
	}{{"silent", nil}, {"ticket hello, then silent", hello(kindTicket, testShare())}}
	for _, k := range kinds {
		for _, rate := range []int{2, 10, 50} {
			t.Run(fmt.Sprintf("%d a second, %s", rate, k.name), func(t *testing.T) {
				r := flood(t, rate, span, k.hb, false)
				t.Logf("%d of %d guest dials failed, %d dials again, the slowest %v; the stranger opened %d channels (%d hellos answered); at most %d of 8 places; %d log lines, %d state callbacks, %d tries; host %s",
					r.fails, r.ops, r.retries, r.worst.Round(time.Millisecond), r.opened, r.answered, r.most, r.told, r.changes, r.tries, r.ended)
				if bound := floodBound + 3*r.calm; r.fails != 0 || r.retries != 0 || r.worst > bound {
					t.Errorf("the guest: %d of %d dials failed, %d dials again, the slowest %v (bound %v, calm %v)", r.fails, r.ops, r.retries, r.worst, bound, r.calm)
				}
				if r.told != 0 || r.tries != 0 || r.changes > 4*r.ops || r.most > 8 || r.ended != "running" {
					t.Errorf("the stranger cost %d log lines, %d tries, %d state callbacks for %d guest dials; at most %d places; host %s",
						r.told, r.tries, r.changes, r.ops, r.most, r.ended)
				}
				if r.opened < rate*span/4 {
					t.Errorf("the stranger opened only %d channels", r.opened)
				}
			})
		}
	}
}

// What a stranger can still do (docs/nearby.md, threat model): channels from a fresh radio address each, faster
// than the guest's handshake. The host does not tell such a stranger from the guest; this run only logs what the
// guest gets. During play the host does not advertise, so a new radio link has nothing to connect to.
func TestStrangerFloodManyAddresses(t *testing.T) {
	if testing.Short() {
		t.Skip("logs only")
	}
	r := flood(t, 50, 30, hello(kindTicket, testShare()), true)
	t.Logf("50 a second from fresh addresses: %d of %d guest dials failed, %d dials again, the slowest %v; at most %d of 8 places; %d log lines, %d tries; host %s",
		r.fails, r.ops, r.retries, r.worst.Round(time.Millisecond), r.most, r.told, r.tries, r.ended)
	if r.told != 0 || r.tries != 0 || r.most > 8 {
		t.Errorf("the stranger cost %d log lines, %d tries; at most %d places", r.told, r.tries, r.most)
	}
}
