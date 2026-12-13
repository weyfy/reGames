package nearby

// Joining: the tablet that types the code. Join searches for a hosting tablet, opens one channel with the
// code and keeps the ticket; Dial then opens the channels of the lobby with the ticket, to the same tablet.

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net"
	"slices"
	"sync"
	"syscall"
	"time"
)

// ErrNobody: the search heard no hosting tablet.
var ErrNobody = errors.New("no tablet nearby shows a code")

// ErrNoAnswer: a hosting tablet was heard but no channel to it opened.
var ErrNoAnswer = errors.New("the tablet that shows a code did not answer")

// ErrTwoHosts: the search heard more than one tablet that shows a code; the guest dials none of them.
var ErrTwoHosts = errors.New("two tablets nearby show a code")

// joinRetry: the wait before Join dials the same tablet again after a channel it closed before its hello.
const joinRetry = 250 * time.Millisecond

// errJoinOnce: Join dialled already on this joiner (the code's proof leaves the tablet at most once per typed code).
var errJoinOnce = errors.New("nearby: the code went out once already")

// ErrStopped: the hosting tablet ended play nearby (its goodbye came, or it no longer listens).
var ErrStopped = errors.New("the other tablet stopped play nearby")

// ErrGone (host.go) ends a joiner too: no channel to the hosting tablet opened for GoneAfter.

// Joiner is the joining side. Its zero value is not usable: make it with NewJoiner.
type Joiner struct {
	dialMu sync.Mutex // one ticket channel opens at a time
	radio  Radio
	// Search is the longest search for a hosting tablet; Settle the time after the first one heard to hear
	// a closer one; DialTime the longest wait for one channel; Refind the search for the same tablet when it
	// is not at its address any more.
	Search, Settle, DialTime, Refind time.Duration
	// ByeTime bounds the goodbye of Close when no channel is open.
	ByeTime time.Duration
	// JoinTime bounds the whole of Join: search, channel and code check (the card says "Looking for the other
	// tablet…" this long at most).
	JoinTime time.Duration
	// Grace: after the last channel closed without a goodbye, this long until Away tells it; GoneAfter: this long
	// until the session ends with ErrGone. A new channel ends both. Changed is called (in a goroutine) when
	// Away turns; set these before Join.
	Grace, GoneAfter time.Duration
	Changed          func()

	mu     sync.Mutex
	peer   Peer
	ticket Ticket
	// suspect: addresses whose ticket channel got a plain "busy" or "wrong" since the last channel opened; a
	// ticket channel looks for the tag before it dials one of them again
	suspect map[Addr]bool
	joined  bool
	tried   bool // Join dialled a tablet with the code
	ended   bool // the session ended from the other side: no goodbye back
	err     error
	done    chan struct{}
	closed  bool
	first   net.Conn // the channel of the join, for the first Dial
	conns   map[net.Conn]bool
	timing  Timing
	away    bool
	timers  []*time.Timer
	gen     int       // counts stopTimers
	lostAt  time.Time // wall clock of the last channel's close (timers stand still while the tablet sleeps)
}

// Timing: how long the parts of the join took (for the command line test).
type Timing struct {
	Search, Connect, Handshake time.Duration
}

func NewJoiner(r Radio) *Joiner {
	return &Joiner{radio: r, Search: 20 * time.Second, Settle: 1500 * time.Millisecond, DialTime: 15 * time.Second,
		Refind: 5 * time.Second, ByeTime: 2 * time.Second, JoinTime: 30 * time.Second, Grace: 3 * time.Second, GoneAfter: 3 * time.Minute, conns: map[net.Conn]bool{}, suspect: map[Addr]bool{}, done: make(chan struct{})}
}

// Join finds the hosting tablet and proves the code. It returns ErrRadioOff, ErrNoRadio, ErrNobody,
// ErrTwoHosts, ErrNoAnswer, ErrWrongCode, ErrBusy or ErrVersion for the screen. It dials once per joiner, and it
// sends the code's proof at most once, to the one tablet it heard: on any failure it ends, and it never tries
// another address.
func (j *Joiner) Join(ctx context.Context, code string) error {
	if !ValidCode(code) {
		return ErrWrongCode
	}
	if err := radioCall(ctx, j.radio.Check); err != nil {
		return err
	}
	outer := ctx
	ctx, cancel := context.WithTimeout(ctx, j.JoinTime)
	defer cancel()
	t0 := time.Now()
	peers, other, err := j.find(ctx, nil, nil)
	if err != nil {
		if outer.Err() == nil && ctx.Err() != nil {
			return ErrNobody // JoinTime ran out during the search
		}
		return err
	}
	search := time.Since(t0)
	if len(peers) == 0 {
		if other {
			return ErrVersion
		}
		return ErrNobody
	}
	// Only one tablet that shows a code may be heard (S-1): a stranger that pretends to show a code would take
	// the guest's proof and find the six digits offline. The guest dials that one tablet only, once.
	if len(peers) > 1 {
		return ErrTwoHosts
	}
	p := peers[0]
	j.mu.Lock()
	once := j.tried
	j.tried = true
	j.mu.Unlock()
	if once {
		return errJoinOnce
	}
	t1 := time.Now()
	var (
		raw net.Conn
		c   *Conn
		t   Ticket
		t2  time.Time
	)
	for {
		raw, err = j.dial(ctx, p.Addr)
		if err != nil {
			if outer.Err() != nil {
				return outer.Err()
			}
			return fmt.Errorf("%w (%v)", ErrNoAnswer, err)
		}
		t2 = time.Now()
		raw.SetDeadline(time.Now().Add(10 * time.Second))
		// Cancel and JoinTime end the code check at once, too.
		stop := context.AfterFunc(ctx, func() { raw.Close() })
		c, t, err = clientHandshake(raw, p.Tag, kindCode, []byte(code))
		if !stop() && err == nil {
			err = ctx.Err() // the channel was closed under a finished check
			c = nil
		}
		if err == nil || !errors.Is(err, errNoHello) || ctx.Err() != nil {
			break
		}
		// The host closed the channel before its hello (its one handshake place was taken, or it pauses after a
		// failed try): nothing of the code went out, the same tablet is dialled again until JoinTime (N-2).
		raw.Close()
		select {
		case <-ctx.Done():
		case <-time.After(joinRetry):
		}
	}
	if err != nil {
		raw.Close()
		if outer.Err() != nil {
			return outer.Err()
		}
		if errors.Is(err, ErrWrongCode) || errors.Is(err, ErrBusy) || errors.Is(err, ErrVersion) {
			return err
		}
		return fmt.Errorf("%w (%v)", ErrNoAnswer, err)
	}
	raw.SetDeadline(time.Time{})
	c.OnBye(func() { j.stopped(ErrStopped) })
	j.mu.Lock()
	if j.closed {
		j.mu.Unlock()
		c.Close()
		return net.ErrClosed
	}
	j.peer, j.ticket, j.joined = p, t, true
	j.first = c
	j.conns[c] = true
	j.timing = Timing{Search: search, Connect: t2.Sub(t1), Handshake: time.Since(t2)}
	j.mu.Unlock()
	return nil
}

// Timing of the join.
func (j *Joiner) Timing() Timing {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.timing
}

// find searches: with tag nil every hosting tablet of this version, the strongest first; with a tag only that
// one: the search ends at the first address with the tag that is not in avoid (else at the end of the search,
// with every address heard). other tells whether a tablet of another version was heard.
func (j *Joiner) find(ctx context.Context, tag *Tag, avoid map[Addr]bool) ([]Peer, bool, error) {
	c, cancel := context.WithTimeout(ctx, j.Search)
	defer cancel()
	var mu sync.Mutex
	heard := map[Addr]Peer{}
	other := false
	var settle *time.Timer
	err := j.radio.Search(c, func(p Peer) {
		mu.Lock()
		defer mu.Unlock()
		if p.Version != Version {
			other = true
			return
		}
		if tag != nil && p.Tag != *tag {
			return
		}
		heard[p.Addr] = p
		if tag != nil {
			if !avoid[p.Addr] {
				cancel()
			}
			return
		}
		if settle == nil {
			settle = time.AfterFunc(j.Settle, cancel)
		}
	})
	if settle != nil {
		settle.Stop()
	}
	mu.Lock()
	defer mu.Unlock()
	// A search by tag that heard the tag only at avoided addresses still gives them when its time ran out.
	if (err != nil || ctx.Err() != nil) && (tag == nil || len(heard) == 0) {
		if ctx.Err() != nil {
			return nil, false, ctx.Err()
		}
		return nil, false, err
	}
	var out []Peer
	for _, p := range heard {
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b Peer) int { return int(b.RSSI) - int(a.RSSI) })
	return out, other, nil
}

func (j *Joiner) dial(ctx context.Context, a Addr) (net.Conn, error) {
	c, cancel := context.WithTimeout(ctx, j.DialTime)
	defer cancel()
	return j.radio.Dial(c, a)
}

// Dial opens a channel to the hosting tablet with the ticket: the dial function of this tablet's lobby. When
// the tablet does not answer at its address, a short search finds it again by its tag.
func (j *Joiner) Dial(ctx context.Context) (net.Conn, error) {
	j.mu.Lock()
	if j.ended {
		j.mu.Unlock()
		return nil, j.err
	}
	if j.closed || !j.joined {
		j.mu.Unlock()
		return nil, net.ErrClosed
	}
	if c := j.first; c != nil {
		j.first = nil
		j.mu.Unlock()
		return &joinConn{Conn: c, j: j}, nil
	}
	j.mu.Unlock()
	// The host checks one channel at a time and closes a caller that comes during a check: the lobby's
	// channels open one after the other here, and a channel the host closed during the check is tried again.
	j.dialMu.Lock()
	defer j.dialMu.Unlock()
	var err error
	for try := 0; try < 3; try++ {
		if try > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(try) * 400 * time.Millisecond):
			}
		}
		var c net.Conn
		var again bool
		if c, again, err = j.ticketDial(ctx); err == nil || !again || ctx.Err() != nil {
			return c, err
		}
	}
	return nil, err
}

// ticketDial opens one channel with the ticket. again tells that the channel opened but its check failed in
// a way a second try may mend (the host was busy with another check).
//
// Only the tablet that holds the ticket ends the session from here: its proved refusal (errRefused), or, when it
// no longer listens at its address and does not advertise its tag, the refused dial. A plain "busy" or "wrong"
// proves nothing, anybody nearby can send it: the channel fails and the session goes on (check review V, N-1).
// The address that sent it is not dialled again before a search hears the tag; the address of a tablet found by
// its tag is kept only after it proved the ticket (N-10).
func (j *Joiner) ticketDial(ctx context.Context) (c net.Conn, again bool, err error) {
	j.mu.Lock()
	p, t, suspect := j.peer, j.ticket, j.suspect[j.peer.Addr]
	avoid := maps.Clone(j.suspect)
	j.mu.Unlock()
	var raw net.Conn
	if !suspect {
		raw, err = j.dial(ctx, p.Addr)
	}
	if suspect || err != nil {
		if ctx.Err() != nil {
			return nil, false, ctx.Err()
		}
		// Not at its address: a short search finds it again by its tag (it advertises when it has no channel).
		refused := err != nil && errors.Is(err, syscall.ECONNREFUSED)
		sc, cancel := context.WithTimeout(ctx, j.Refind)
		peers, _, ferr := j.find(sc, &p.Tag, avoid)
		cancel()
		switch {
		case (ferr != nil || len(peers) == 0) && suspect && err == nil:
			// Not heard by its tag (with a channel open it does not advertise): its address once more.
			if ctx.Err() != nil {
				return nil, false, ctx.Err()
			}
			if raw, err = j.dial(ctx, p.Addr); err != nil {
				return nil, false, err
			}
		case ferr != nil || len(peers) == 0:
			// The tablet answered "nothing listens here", and it does not advertise though no channel of this
			// tablet is open (a hosting tablet without channels advertises): it stopped (or its app closed).
			searched := ferr == nil || errors.Is(ferr, context.DeadlineExceeded)
			if refused && searched && ctx.Err() == nil && j.open() == 0 {
				why := j.endWhy()
				j.stopped(why)
				return nil, false, why
			}
			return nil, false, err
		default:
			// A tablet with the tag, at an address that sent no plain refusal if there is one.
			p = peers[0]
			for _, q := range peers {
				if !avoid[q.Addr] {
					p = q
					break
				}
			}
			if raw, err = j.dial(ctx, p.Addr); err != nil {
				return nil, false, err
			}
		}
	}
	raw.SetDeadline(time.Now().Add(10 * time.Second))
	sc, _, err := clientHandshake(raw, p.Tag, kindTicket, t[:])
	if err != nil {
		raw.Close()
		switch {
		case errors.Is(err, errRefused):
			// The tablet that gave the ticket refused it, with its proof: it ended this session.
			why := j.endWhy()
			j.stopped(why)
			return nil, false, why
		case errors.Is(err, ErrWrongCode) || errors.Is(err, ErrBusy):
			j.mu.Lock()
			if len(j.suspect) < 16 {
				j.suspect[p.Addr] = true
			}
			j.mu.Unlock()
			return nil, false, err
		}
		return nil, !errors.Is(err, ErrVersion), err
	}
	raw.SetDeadline(time.Time{})
	sc.OnBye(func() { j.stopped(ErrStopped) })
	j.mu.Lock()
	if j.closed {
		j.mu.Unlock()
		sc.Close()
		return nil, false, net.ErrClosed
	}
	j.peer = p
	clear(j.suspect)
	j.conns[sc] = true
	turn := j.away
	j.stopTimers() // the other tablet is back
	j.mu.Unlock()
	if turn {
		j.changed()
	}
	return &joinConn{Conn: sc, j: j}, false, nil
}

// Away tells whether no channel to the hosting tablet is open since Grace: the card looks for it.
func (j *Joiner) Away() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.away
}

func (j *Joiner) changed() {
	if f := j.Changed; f != nil {
		go f()
	}
}

// stopTimers ends the Grace and GoneAfter timers and clears Away; the caller holds j.mu.
func (j *Joiner) stopTimers() {
	for _, t := range j.timers {
		t.Stop()
	}
	j.timers, j.away, j.lostAt = nil, false, time.Time{}
	j.gen++ // a timer that already fired finds a newer generation and does nothing
}

// lost: a channel closed; the caller holds j.mu. With none left, and no goodbye (that ends the session at
// once), the other tablet sleeps or is out of range: the timers start.
func (j *Joiner) lost() {
	if len(j.conns) > 0 || !j.joined || j.closed || j.ended || j.timers != nil {
		return
	}
	gen := j.gen
	j.lostAt = time.Now().Round(0)
	j.timers = []*time.Timer{
		time.AfterFunc(j.Grace, func() {
			j.mu.Lock()
			turn := j.gen == gen && !j.closed && !j.ended && len(j.conns) == 0
			if turn {
				j.away = true
			}
			j.mu.Unlock()
			if turn {
				j.changed()
			}
		}),
		time.AfterFunc(j.GoneAfter, func() {
			j.mu.Lock()
			gone := j.gen == gen && len(j.conns) == 0
			j.mu.Unlock()
			if gone {
				j.stopped(ErrGone)
			}
		}),
	}
}

// endWhy: the hosting tablet ended the session. Away for GoneAfter by the wall clock (this tablet slept, and its
// timers stood still), it ended it for that: ErrGone; else ErrStopped.
func (j *Joiner) endWhy() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if !j.lostAt.IsZero() && time.Now().Round(0).Sub(j.lostAt) >= j.GoneAfter {
		return ErrGone
	}
	return ErrStopped
}

// open counts the channels of this tablet that are open.
func (j *Joiner) open() int {
	j.mu.Lock()
	defer j.mu.Unlock()
	return len(j.conns)
}

// stopped ends the session from the other side: Done closes, Err tells why, Close says no goodbye.
func (j *Joiner) stopped(why error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.ended || j.closed {
		return
	}
	j.ended, j.err = true, why
	j.stopTimers()
	close(j.done)
}

// Done is closed when the session ends: from the other side (Err tells why) or by Close (Err nil).
func (j *Joiner) Done() <-chan struct{} { return j.done }

// Err tells why the session ended from the other side (ErrStopped, ErrGone), or nil.
func (j *Joiner) Err() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.err
}

// Joined tells whether Join succeeded and Close has not run.
func (j *Joiner) Joined() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.joined && !j.closed
}

// Close says goodbye to the hosting tablet and closes every channel; the joiner opens no more. The goodbye goes
// inside the sealed channel, on every open one; with none open, one channel opens with the ticket for it (at most
// ByeTime). The host then ends its hosting at once ("The other tablet left."), instead of waiting for a tablet
// that is not coming back.
func (j *Joiner) Close() error {
	j.mu.Lock()
	if j.closed {
		j.mu.Unlock()
		return nil
	}
	j.closed = true
	j.stopTimers()
	bye := j.joined && !j.ended
	if !j.ended {
		close(j.done)
	}
	var all []net.Conn
	for c := range j.conns {
		all = append(all, c)
	}
	j.conns = map[net.Conn]bool{}
	j.first = nil
	p, t, suspect := j.peer, j.ticket, j.suspect[j.peer.Addr]
	j.mu.Unlock()
	for _, c := range all {
		if bye {
			sayGoodbye(c)
		}
		c.Close()
	}
	if bye && len(all) == 0 && !suspect {
		ctx, cancel := context.WithTimeout(context.Background(), j.ByeTime)
		defer cancel()
		if raw, err := j.radio.Dial(ctx, p.Addr); err == nil {
			raw.SetDeadline(time.Now().Add(j.ByeTime))
			if sc, _, err := clientHandshake(raw, p.Tag, kindTicket, t[:]); err == nil {
				sayGoodbye(sc)
			}
			raw.Close()
		}
	}
	return nil
}

type joinConn struct {
	net.Conn
	j    *Joiner
	once sync.Once
}

func (c *joinConn) Close() error {
	err := c.Conn.Close()
	c.once.Do(func() {
		c.j.mu.Lock()
		delete(c.j.conns, c.Conn)
		c.j.lost()
		c.j.mu.Unlock()
	})
	return err
}
