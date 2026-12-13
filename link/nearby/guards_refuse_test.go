package nearby

import (
	"bufio"
	"context"
	"errors"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

// Answers a stranger gives a ticket channel: a plain "busy" hello, or the whole exchange with a secret it does
// not know and then "wrong" (its check asks for a refusal, which without the proved ticket is a plain "wrong").
var strangerAnswers = map[string]func(tag Tag) func(raw net.Conn){
	"busy": func(Tag) func(raw net.Conn) {
		return func(raw net.Conn) {
			raw.SetDeadline(time.Now().Add(20 * time.Second))
			if _, err := readFrame(bufio.NewReader(raw), 64, make([]byte, 64)); err == nil {
				writeFrame(raw, hello(statusBusy, nil))
			}
		}
	},
	"wrong": func(tag Tag) func(raw net.Conn) {
		return func(raw net.Conn) {
			raw.SetDeadline(time.Now().Add(20 * time.Second))
			serverHandshake(raw, tag, func(byte) ([]byte, bool) { return []byte("not the ticket"), true },
				func(byte, []byte, bool) hostVerdict { return hostVerdict{refuse: true} })
		}
	},
}

// joinedGuest: a host with echo, a guest joined with one channel open; tag is the host's.
func joinedGuest(t *testing.T, air *Air, gr Radio) (*Host, *Joiner, net.Conn, Tag) {
	t.Helper()
	h := host(t, air, quick(air.Radio(1), testCode))
	echo(h)
	j := newJoiner(gr)
	t.Cleanup(func() { j.Close() })
	if err := j.Join(context.Background(), testCode); err != nil {
		t.Fatal(err)
	}
	c, err := j.Dial(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(t, c, []byte("in"))
	return h, j, c, h.tag
}

func lives(t *testing.T, j *Joiner, what string) {
	t.Helper()
	select {
	case <-j.Done():
		t.Fatalf("%s: the guest's session ended: %v", what, j.Err())
	case <-time.After(500 * time.Millisecond):
	}
}

// N-1 (a): the host is away a moment (asleep); a stranger copies its tag, is found by the refind and refuses the
// ticket channel with a plain answer. The channel fails, the session lives on, the stranger's address is not
// kept (N-10); when the host is back the next channel reaches it, the stranger still nearby.
func TestRefindStrangerRefusal(t *testing.T) {
	for name, answer := range strangerAnswers {
		air := NewAir()
		h, j, c, tag := joinedGuest(t, air, air.Radio(2))
		hr := h.cfg.Radio.(*StandIn)
		hr.Gone.Store(true)
		st := newStranger(t, air.Radio(3), tag, answer(tag))
		c.Close()
		for i := range 2 {
			if _, err := j.Dial(context.Background()); err == nil || errors.Is(err, ErrStopped) {
				t.Fatalf("%s: channel %d with the host away: %v", name, i, err)
			}
		}
		if st.channels.Load() == 0 {
			t.Fatalf("%s: the refind never reached the stranger", name)
		}
		lives(t, j, name)
		j.mu.Lock()
		peer := j.peer.Addr
		j.mu.Unlock()
		if peer != hr.Addr() {
			t.Fatalf("%s: the guest keeps the stranger's address %v", name, peer)
		}
		hr.Gone.Store(false)
		c2, err := j.Dial(context.Background())
		if err != nil {
			t.Fatalf("%s: the host is back, its channel: %v", name, err)
		}
		roundTrip(t, c2, []byte("back"))
		c2.Close()
		j.Close()
		st.close()
		h.Close()
	}
}

// N-1 (b): both tablets present; a stranger answers the guest's next channel at the host's address. That channel
// fails; the session lives and its open channel still answers; with the stranger gone a new channel opens.
func TestSameAddressStrangerRefusal(t *testing.T) {
	for name, answer := range strangerAnswers {
		air := NewAir()
		hr := air.Radio(1)
		evil := air.Radio(3)
		var spoof atomic.Bool
		gr := &switchRadio{StandIn: air.Radio(2), host: hr.Addr(), evil: evil.Addr(), on: &spoof}
		h := host(t, air, quick(hr, testCode))
		echo(h)
		j := newJoiner(gr)
		if err := j.Join(context.Background(), testCode); err != nil {
			t.Fatal(err)
		}
		c, err := j.Dial(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		ln, err := evil.Listen()
		if err != nil {
			t.Fatal(err)
		}
		run := answer(h.tag)
		go func() {
			for {
				raw, err := ln.Accept()
				if err != nil {
					return
				}
				run(raw)
				raw.Close()
			}
		}()
		spoof.Store(true)
		if _, err := j.Dial(context.Background()); err == nil || errors.Is(err, ErrStopped) {
			t.Fatalf("%s: the stranger's channel: %v", name, err)
		}
		lives(t, j, name)
		roundTrip(t, c, []byte("still here"))
		spoof.Store(false)
		c2, err := j.Dial(context.Background())
		if err != nil {
			t.Fatalf("%s: a channel with the stranger gone: %v", name, err)
		}
		roundTrip(t, c2, []byte("again"))
		c.Close()
		c2.Close()
		j.Close()
		ln.Close()
		h.Close()
	}
}

// N-1: a refusal proved with the ticket (only a tablet that holds it can make one) ends the session at once.
func TestProvedRefusalEnds(t *testing.T) {
	air := NewAir()
	h, j, c, tag := joinedGuest(t, air, air.Radio(2))
	j.mu.Lock()
	ticket := j.ticket
	j.mu.Unlock()
	hr := h.cfg.Radio.(*StandIn)
	hr.Gone.Store(true)
	newStranger(t, air.Radio(3), tag, func(raw net.Conn) {
		raw.SetDeadline(time.Now().Add(20 * time.Second))
		serverHandshake(raw, tag, func(byte) ([]byte, bool) { return ticket[:], true },
			func(byte, []byte, bool) hostVerdict { return hostVerdict{refuse: true} })
	})
	c.Close()
	if _, err := j.Dial(context.Background()); !errors.Is(err, ErrStopped) {
		t.Fatalf("a proved refusal: %v", err)
	}
	select {
	case <-j.Done():
	case <-time.After(20 * time.Second): // a guard: alone it ends at once
		t.Fatal("a proved refusal left the session running")
	}
	if !errors.Is(j.Err(), ErrStopped) {
		t.Fatalf("the session ended with %v", j.Err())
	}
}

// The hosting tablet that ends (closed, its listener still answering) refuses the ticket with the proof.
func TestClosingHostProvesRefusal(t *testing.T) {
	air := NewAir()
	h, j, c, tag := joinedGuest(t, air, air.Radio(2))
	j.mu.Lock()
	ticket := j.ticket
	j.mu.Unlock()
	h.mu.Lock()
	h.closed = true // as in end, before its listener closes: a handshake already admitted still runs
	a, b := net.Pipe()
	s := h.addShake(b, Addr{})
	h.mu.Unlock()
	h.wg.Add(1)
	go h.handshake(s)
	a.SetDeadline(time.Now().Add(20 * time.Second))
	_, _, err := clientHandshake(a, tag, kindTicket, ticket[:])
	a.Close()
	h.mu.Lock()
	h.closed = false // the real end runs at Close
	h.mu.Unlock()
	if !errors.Is(err, errRefused) {
		t.Fatalf("the closing host's answer to the ticket: %v", err)
	}
	if n := h.State().Tries; n != 0 {
		t.Fatalf("a proved refusal counted %d tries", n)
	}
	c.Close()
}

// switchRadio dials the evil address instead of the host's while on: a stranger that shows the host's address.
type switchRadio struct {
	*StandIn
	host, evil Addr
	on         *atomic.Bool
}

func (s *switchRadio) Dial(ctx context.Context, a Addr) (net.Conn, error) {
	if s.on.Load() && a == s.host {
		a = s.evil
	}
	return s.StandIn.Dial(ctx, a)
}
