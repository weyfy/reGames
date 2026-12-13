package main

// The actor's play nearby (entry --nearby-host, entry --nearby-join, or --actor host|guest --nearby): the two
// tablets meet over the radio instead of in a game room, then play as the host and guest plans do. The report
// adds the numbers of docs/nearby.md: the search, the connection and the code check, a move there and back,
// the largest reply over the radio, and the helper's memory before, while and after.

import (
	"fmt"
	"net"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

// rss is the memory of this process in the machine (kB), from /proc; 0 where there is none.
func rss() int {
	b, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return 0
	}
	for _, l := range strings.Split(string(b), "\n") {
		if f := strings.Fields(l); len(f) >= 2 && f[0] == "VmRSS:" {
			var n int
			fmt.Sscan(f[1], &n)
			return n
		}
	}
	return 0
}

func (a *actor) enterNearby() bool {
	t0 := time.Now()
	a.send(inReady, struct{}{})
	before := rss()
	if a.o.plan == "host" {
		a.send(inNearby, nearbyMsg{Do: "show"})
		ok := a.until(30*time.Second, false, func() bool { return a.near.State == "showing" || a.near.Error })
		a.mu.Lock()
		nv := a.near
		a.mu.Unlock()
		ok = ok && nv.State == "showing"
		a.report("", "nearby show", ok, a.since(t0), fmt.Sprintf("memory %d kB before, %d kB showing the code; %s",
			before, rss(), a.clean(nv.Text)))
		if !ok {
			return false
		}
		t1 := time.Now()
		ok = a.until(5*time.Minute, false, func() bool { return a.near.State == "here" })
		a.report("", "nearby here", ok, a.since(t1), "the other tablet came with the code")
		if !ok {
			return false
		}
	} else {
		a.send(inNearby, nearbyMsg{Do: "type", Code: a.o.code})
		ok := a.until(2*time.Minute, false, func() bool { return a.near.State == "joined" || a.near.Error })
		a.mu.Lock()
		nv := a.near
		a.mu.Unlock()
		ok = ok && nv.State == "joined"
		detail := a.clean(nv.Text)
		a.s.mu.Lock()
		if j := a.s.near.join; j != nil {
			tm := j.Timing()
			detail = fmt.Sprintf("search %d ms, connect %d ms, code check %d ms", tm.Search.Milliseconds(),
				tm.Connect.Milliseconds(), tm.Handshake.Milliseconds())
		}
		a.s.mu.Unlock()
		a.report("", "nearby code typed", ok, a.since(t0), fmt.Sprintf("%s; memory %d kB before, %d kB with the other tablet", detail, before, rss()))
		if !ok {
			return false
		}
	}
	t2 := time.Now()
	ok := a.until(2*time.Minute, false, func() bool { return a.hall.State == "on" })
	h := a.hallNow()
	a.report("", "enter", ok, a.since(t2), fmt.Sprintf("as %s: %s", h.Name, firstNonEmpty(h.Text, h.State)))
	return ok
}

// nearbyNumbers: the moves there and back, the largest reply over the radio, the memory now.
func (a *actor) nearbyNumbers() {
	a.mu.Lock()
	acts := slices.Clone(a.acts)
	a.mu.Unlock()
	var sum, worst time.Duration
	for _, d := range acts {
		sum += d
		worst = max(worst, d)
	}
	mean := time.Duration(0)
	if len(acts) > 0 {
		mean = sum / time.Duration(len(acts))
	}
	a.report("", "nearby numbers", true, 0, fmt.Sprintf("%d own moves there and back: mean %d ms, worst %d ms; largest reply over the radio %d bytes; memory %d kB",
		len(acts), mean.Milliseconds(), worst.Milliseconds(), a.largest.Load(), rss()))
}

// countConn keeps the largest reply: the bytes read between two writes of one connection.
type countConn struct {
	net.Conn
	max   *atomic.Int64
	burst atomic.Int64
}

func (c *countConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	if b := c.burst.Add(int64(n)); b > c.max.Load() {
		c.max.Store(b)
	}
	return n, err
}

func (c *countConn) Write(p []byte) (int, error) {
	c.burst.Store(0)
	return c.Conn.Write(p)
}
