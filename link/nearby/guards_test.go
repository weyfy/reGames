package nearby

// The guards of security review S (pack G9c): each test here fails without its guard.

import (
	"bufio"
	"context"
	"errors"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

// loud wraps a guest's radio: adverts from near are heard at -40, all others at -70.
type loud struct {
	*StandIn
	near Addr
}

func (l loud) Search(ctx context.Context, found func(Peer)) error {
	return l.StandIn.Search(ctx, func(p Peer) {
		if p.Addr == l.near {
			p.RSSI = -40
		} else {
			p.RSSI = -70
		}
		found(p)
	})
}

// stranger advertises the public service id with a tag of its own and listens; every channel a guest opens
// to it is counted, and run serves it.
type strangerRadio struct {
	*StandIn
	ln       net.Listener
	stop     func()
	channels atomic.Int32
	done     chan struct{}
}

func newStranger(t *testing.T, r *StandIn, tag Tag, run func(raw net.Conn)) *strangerRadio {
	t.Helper()
	stop, err := r.Advertise(context.Background(), beacon(Version, tag))
	if err != nil {
		t.Fatal(err)
	}
	ln, err := r.Listen()
	if err != nil {
		t.Fatal(err)
	}
	s := &strangerRadio{StandIn: r, ln: ln, stop: stop, done: make(chan struct{})}
	go func() {
		defer close(s.done)
		for {
			raw, err := ln.Accept()
			if err != nil {
				return
			}
			s.channels.Add(1)
			if run != nil {
				run(raw)
			}
			raw.Close()
		}
	}()
	t.Cleanup(s.close)
	return s
}

func (s *strangerRadio) close() {
	s.stop()
	s.ln.Close()
	<-s.done
}

// S-1: a real host and a second tablet that shows a code: the guest refuses and dials neither.
func TestTwoHostsRefused(t *testing.T) {
	air := NewAir()
	h := host(t, air, quick(air.Radio(1), testCode))
	echo(h)
	st := newStranger(t, air.Radio(3), Tag{9, 9, 9, 9}, nil)
	guest := air.Radio(2)
	for _, near := range []Addr{air.Radio(1).Addr(), air.Radio(3).Addr()} {
		j := newJoiner(loud{StandIn: guest, near: near})
		err := j.Join(context.Background(), testCode)
		if !errors.Is(err, ErrTwoHosts) {
			t.Fatalf("Join with two tablets that show a code: %v, want ErrTwoHosts", err)
		}
		j.Close()
	}
	st.close()
	if n := st.channels.Load(); n != 0 {
		t.Fatalf("the second advertiser got %d channels", n)
	}
	if n := guest.Dials.Load(); n != 0 {
		t.Fatalf("the guest dialled %d times", n)
	}
	if s := h.State(); s.Joined || s.Tries != 0 || !s.Advertising {
		t.Fatalf("the real host after the refusals: %+v", s)
	}
	// With the stranger gone, the same code joins.
	j := newJoiner(guest)
	if err := j.Join(context.Background(), testCode); err != nil {
		t.Fatalf("Join with one tablet: %v", err)
	}
	j.Close()
}

// S-1 (review S, probe "fake host"): a stranger heard louder than the host gets no channel and so no proof.
func TestFakeHostGetsNoProof(t *testing.T) {
	air := NewAir()
	code := NewCode()
	hcfg := quick(air.Radio(1), code)
	hcfg.Handshake = 5 * time.Second
	h := host(t, air, hcfg)
	echo(h)
	evil := air.Radio(3)
	var found atomic.Bool
	st := newStranger(t, evil, Tag{9, 9, 9, 9}, func(raw net.Conn) {
		raw.SetDeadline(time.Now().Add(10 * time.Second))
		c, _, err := fakeHost(raw, Tag{9, 9, 9, 9}, code)
		if err != nil {
			return
		}
		found.Store(len(c) > 0)
		r2, err := evil.Dial(context.Background(), air.Radio(1).Addr())
		if err != nil {
			return
		}
		r2.SetDeadline(time.Now().Add(5 * time.Second))
		for _, c := range c {
			clientHandshake(r2, h.tag, kindCode, []byte(c))
		}
	})
	j := NewJoiner(loud{StandIn: air.Radio(2), near: evil.Addr()})
	j.Settle = 100 * time.Millisecond
	jerr := j.Join(context.Background(), code)
	j.Close()
	st.close()
	if n := st.channels.Load(); n != 0 || found.Load() {
		t.Fatalf("the stranger got %d channels (found the code: %v); guest's Join %v; host %+v", n, found.Load(), jerr, h.State())
	}
	if !errors.Is(jerr, ErrTwoHosts) {
		t.Fatalf("guest's Join: %v, want ErrTwoHosts", jerr)
	}
	if h.State().Joined {
		t.Fatal("somebody joined the real host")
	}
}

// S-1 (review S, probe "chain"): the host is heard louder, and the stranger holds the host's one handshake place
// with silent channels; the guest does not move on to the stranger.
func TestChainGetsNoProof(t *testing.T) {
	air := NewAir()
	code := NewCode()
	hcfg := quick(air.Radio(1), code)
	hcfg.Handshake = 5 * time.Second
	hcfg.Pause = time.Second
	h := host(t, air, hcfg)
	echo(h)
	evil := air.Radio(3)
	holdCtx, release := context.WithCancel(context.Background())
	defer release()
	held := make(chan struct{})
	go func() {
		defer close(held)
		for holdCtx.Err() == nil {
			raw, err := evil.Dial(holdCtx, air.Radio(1).Addr())
			if err != nil {
				time.Sleep(5 * time.Millisecond)
				continue
			}
			go func() { <-holdCtx.Done(); raw.Close() }()
			raw.SetReadDeadline(time.Now().Add(7 * time.Second))
			raw.Read(make([]byte, 64))
			raw.Close()
		}
	}()
	// The stranger holds the place before the guest comes: the event, not a fixed sleep.
	waitFor(t, "the stranger in the handshake place", func() bool { h.mu.Lock(); defer h.mu.Unlock(); return len(h.shakes) == 1 })
	var found atomic.Bool
	st := newStranger(t, evil, Tag{9, 9, 9, 9}, func(raw net.Conn) {
		raw.SetDeadline(time.Now().Add(10 * time.Second))
		c, _, err := fakeHost(raw, Tag{9, 9, 9, 9}, code)
		if err != nil {
			return
		}
		found.Store(len(c) > 0)
		release()
		<-held
		r2, err := evil.Dial(context.Background(), air.Radio(1).Addr())
		if err != nil {
			return
		}
		r2.SetDeadline(time.Now().Add(5 * time.Second))
		for _, c := range c {
			clientHandshake(r2, h.tag, kindCode, []byte(c))
		}
	})
	j := NewJoiner(loud{StandIn: air.Radio(2), near: air.Radio(1).Addr()})
	j.Settle = 100 * time.Millisecond
	jerr := j.Join(context.Background(), code)
	j.Close()
	release()
	<-held
	st.close()
	if n := st.channels.Load(); n != 0 || found.Load() {
		t.Fatalf("the stranger got %d channels (found the code: %v); guest's Join %v; host %+v", n, found.Load(), jerr, h.State())
	}
	if !errors.Is(jerr, ErrTwoHosts) {
		t.Fatalf("guest's Join: %v, want ErrTwoHosts", jerr)
	}
}

// S-1: Join runs once per joiner (the code's proof leaves at most once per typed code), and with one tablet heard
// a failed channel ends the join at once.
func TestJoinOnce(t *testing.T) {
	air := NewAir()
	h := host(t, air, quick(air.Radio(1), testCode))
	echo(h)
	guest := air.Radio(2)
	j := newJoiner(guest)
	if err := j.Join(context.Background(), "000000"); !errors.Is(err, ErrWrongCode) {
		t.Fatalf("a wrong code: %v", err)
	}
	if err := j.Join(context.Background(), testCode); err == nil || errors.Is(err, ErrWrongCode) {
		t.Fatalf("a second Join on the same joiner: %v", err)
	}
	if n := guest.Dials.Load(); n != 1 {
		t.Fatalf("the guest dialled %d times, want 1", n)
	}
	j.Close()
}

// S-1: a joined guest that looks for its host again dials only a tablet with its host's tag, and proves itself
// there with the ticket, never with the code.
func TestRefindUsesTheTicket(t *testing.T) {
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
	roundTrip(t, c, []byte("in"))
	j.mu.Lock()
	tag := j.peer.Tag
	j.mu.Unlock()
	// The host goes out of reach; two strangers advertise, one with the host's tag.
	hostRadio := h.cfg.Radio.(*StandIn)
	hostRadio.Gone.Store(true)
	var kinds []byte
	kindc := make(chan byte, 8)
	read := func(raw net.Conn) {
		raw.SetDeadline(time.Now().Add(2 * time.Second))
		gh, err := readFrame(bufio.NewReader(raw), 64, make([]byte, 64))
		if err != nil {
			return
		}
		if _, kind, _, _, ok := parseHello(gh); ok {
			kindc <- kind
		}
	}
	other := newStranger(t, air.Radio(4), Tag{7, 7, 7, 7}, read)
	same := newStranger(t, air.Radio(3), tag, read)
	c.Close()
	d, err := j.Dial(context.Background())
	if err == nil {
		d.Close()
	}
	same.close()
	other.close()
	close(kindc)
	for k := range kindc {
		kinds = append(kinds, k)
	}
	if n := other.channels.Load(); n != 0 {
		t.Fatalf("the stranger with another tag got %d channels", n)
	}
	if same.channels.Load() == 0 {
		t.Fatal("the test did not reach the refind (no channel to the tag's address)")
	}
	for _, k := range kinds {
		if k != kindTicket {
			t.Fatalf("the refind sent a hello of kind %d, want the ticket's", k)
		}
	}
	hostRadio.Gone.Store(false)
}
