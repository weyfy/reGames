package nearby

// Hosting: the tablet that shows the code. Host is the listener of the game room in the helper: it gives the
// room the channels of the other tablet (after the handshake) and the in-memory connections of this tablet's
// own lobby (DialLocal). No network port opens.

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"
)

// HostConfig: zero values take the defaults in brackets.
type HostConfig struct {
	Radio     Radio
	Code      string        // six digits [random]
	MaxTries  int           // failed tries to join before hosting ends: wrong codes, and callers that said nothing, broke off or spoke another version before anybody came in [10]
	MaxConns  int           // channels of the other tablet at one time, handshakes included [8]
	Handshake time.Duration // time for a caller's handshake after its hello [3 s]
	Hello     time.Duration // time for a caller's hello, its first message (review V, N-2) [1 s]
	Pause     time.Duration // after a wrong try, no handshake for this long [1 s]
	// Grace: after the other tablet's last channel closed without a goodbye, this long until State says Away
	// [3 s]; GoneAfter: this long until hosting ends with ErrGone [3 min]. A new channel of it ends both.
	Grace, GoneAfter time.Duration
	// Wait: a code nobody took ends after this long, with ErrNobodyJoined [10 min]. One timer, no poll.
	Wait time.Duration
	// Again: after the other tablet had been in and its last channel closed, the host advertises again (away
	// and back) for this long at most, then hosting ends with ErrGone [5 min] (security review S, S-5).
	Again time.Duration
	Log   func(string) // [none]
}

// Host ends with one of these (Err), or nil after Close.
var (
	ErrTooManyTries = errors.New("too many failed tries to come in")
	ErrLeft         = errors.New("the other tablet left")
	ErrGone         = errors.New("the other tablet is gone")
	ErrNobodyJoined = errors.New("nobody typed the code")
)

// Guest addresses the room sees: the other tablet's channels come from guestIP, this tablet's own lobby from
// loopback. Both are home addresses for the room; the port counts the connections.
var (
	guestIP = net.IPv4(169, 254, 7, 2)
	localIP = net.IPv4(127, 0, 0, 1)
)

// Host is one hosting. It is a net.Listener for the room's http.Server.
type Host struct {
	cfg    HostConfig
	code   []byte
	tag    Tag
	ln     net.Listener
	conns  chan net.Conn
	done   chan struct{}
	wg     sync.WaitGroup
	mu     sync.Mutex
	err    error
	closed bool
	tries  int
	next   time.Time // no handshake before this (the pause after a wrong try)
	ticket Ticket
	joined bool
	shakes map[*shake]bool    // handshakes before their check (one place before the join; after it the cap bounds them, H-1)
	held   int                // channels whose check passed and whose answer is on its way (count to MaxConns)
	open   map[*hostConn]bool // admitted channels of the guest
	own    map[*hostConn]bool // in-memory connections of this tablet
	stopAd func()             // nil while not advertising
	seq    int
	away   bool            // the other tablet has no channel open since Grace
	timers []*time.Timer   // Grace and GoneAfter while the other tablet has no channel open
	gen    int             // counts stopTimers
	wait   *time.Timer     // Wait while nobody took the code
	waited bool            // the Wait timer fired (it ends the hosting only while nobody is in, N-7)
	state  func()          // called when State changes (outside the lock)
	life   context.Context // ends with the hosting
	kill   context.CancelFunc
}

// HostState is what the screen shows of a hosting.
type HostState struct {
	Code        string
	Advertising bool
	Joined      bool // the other tablet came in with the code
	Channels    int  // its open channels
	Tries       int
	Away        bool // it came in, and has had no channel open for Grace: the card looks for it
}

// StartHost checks the radio, opens the channel listener and starts the advert. onChange runs (on another
// goroutine) whenever the state changes, and once more when hosting ends.
func StartHost(ctx context.Context, cfg HostConfig, onChange func()) (*Host, error) {
	if cfg.Radio == nil {
		return nil, ErrNoRadio
	}
	if cfg.MaxTries <= 0 {
		cfg.MaxTries = 10
	}
	if cfg.MaxConns <= 0 {
		cfg.MaxConns = 8
	}
	if cfg.Handshake <= 0 {
		cfg.Handshake = 3 * time.Second
	}
	if cfg.Hello <= 0 {
		cfg.Hello = time.Second
	}
	if cfg.Pause <= 0 {
		cfg.Pause = time.Second
	}
	if cfg.Grace <= 0 {
		cfg.Grace = 3 * time.Second
	}
	if cfg.GoneAfter <= 0 {
		cfg.GoneAfter = 3 * time.Minute
	}
	if cfg.Wait <= 0 {
		cfg.Wait = 10 * time.Minute
	}
	if cfg.Again <= 0 {
		cfg.Again = 5 * time.Minute
	}
	if cfg.Log == nil {
		cfg.Log = func(string) {}
	}
	if onChange == nil {
		onChange = func() {}
	}
	code := cfg.Code
	if code == "" {
		code = NewCode()
	} else if !ValidCode(code) {
		return nil, errors.New("a code is six digits")
	}
	if err := radioCall(ctx, cfg.Radio.Check); err != nil {
		return nil, err
	}
	h := &Host{cfg: cfg, code: []byte(code), conns: make(chan net.Conn), done: make(chan struct{}),
		open: map[*hostConn]bool{}, own: map[*hostConn]bool{}, shakes: map[*shake]bool{}, state: onChange}
	h.life, h.kill = context.WithCancel(context.Background())
	rand.Read(h.tag[:])
	ln, err := cfg.Radio.Listen()
	if err != nil {
		h.kill()
		return nil, err
	}
	h.ln = ln
	var stop func()
	err = radioCall(ctx, func(c context.Context) (err error) {
		stop, err = cfg.Radio.Advertise(c, beacon(Version, h.tag))
		return err
	})
	if err != nil {
		ln.Close()
		h.kill()
		return nil, err
	}
	h.stopAd = stop
	// The code waits for Wait at most: then the advert stops and the listener closes. A timer, so nothing of
	// the helper runs while the code waits.
	h.mu.Lock()
	h.wait = time.AfterFunc(cfg.Wait, func() {
		h.mu.Lock()
		nobody := !h.joined
		h.waited = true
		h.mu.Unlock()
		if nobody {
			h.end(ErrNobodyJoined)
		}
	})
	h.mu.Unlock()
	h.wg.Add(1)
	go h.acceptLoop()
	return h, nil
}

// NewCode returns six random digits.
func NewCode() string {
	var b [4]byte
	rand.Read(b[:])
	n := (uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])) % 1_000_000
	return fmt.Sprintf("%06d", n)
}

// ValidCode: six ASCII digits.
func ValidCode(s string) bool {
	if len(s) != 6 {
		return false
	}
	for _, c := range []byte(s) {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func (h *Host) State() HostState {
	h.mu.Lock()
	defer h.mu.Unlock()
	return HostState{Code: string(h.code), Advertising: h.stopAd != nil, Joined: h.joined, Channels: len(h.open), Tries: h.tries,
		Away: h.away}
}

// Done is closed when hosting has ended; Err says why (nil after Close).
func (h *Host) Done() <-chan struct{} { return h.done }

func (h *Host) Err() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.err
}

func (h *Host) changed() { go h.state() }

func (h *Host) acceptLoop() {
	defer h.wg.Done()
	for {
		raw, err := h.ln.Accept()
		if err != nil {
			h.end(err)
			return
		}
		from, _ := raw.RemoteAddr().(Addr) // the caller's radio address; one that has none shares the zero address
		h.mu.Lock()
		// Before the join one handshake place and the pause after a wrong try: the code's tries are counted one
		// by one. After the join only the channel cap bounds the handshakes, and nothing sets the pause: a
		// stranger that holds places (silent callers, ticket hellos it cannot finish, wrong tickets) never keeps
		// the other tablet's channels out while a place under the cap is free (review V, N-3; check review X,
		// H-1).
		places := 1
		if h.joined {
			places = h.cfg.MaxConns
		}
		full := len(h.shakes) >= places || len(h.shakes)+h.held+len(h.open) >= h.cfg.MaxConns
		var out *shake
		if full && h.joined && !h.closed {
			// All places taken after the join: a caller from an address that holds fewer handshakes than another
			// takes a place of that other one (review Z, M-1). A stranger that fills the places from its radio
			// never keeps the other tablet out, however fast it opens channels.
			out = h.pushOut(from)
		}
		if h.closed || full && out == nil || time.Now().Before(h.next) {
			// One handshake at a time before the join, no more channels than the guest needs, and the pause
			// after a wrong try: a caller over a limit is closed at once.
			h.mu.Unlock()
			raw.Close()
			continue
		}
		if out != nil {
			// The pushed-out handshake ends without a word and without bookkeeping: no try, no pause, no log
			// line, no state callback.
			out.out = true
			delete(h.shakes, out)
		}
		s := h.addShake(raw, from)
		h.mu.Unlock()
		if out != nil {
			out.raw.Close()
		}
		h.wg.Add(1)
		go h.handshake(s)
	}
}

// shake is a handshake before its check.
type shake struct {
	raw   net.Conn
	from  Addr
	since time.Time
	after bool // it came while the other tablet was in: nothing it does is a try, a log line or a state callback
	heard bool // its hello came
	out   bool // pushed out (pushOut), or closed when the code's answer did not go out: it ends without bookkeeping
}

// addShake gives raw a handshake place; the caller holds h.mu.
func (h *Host) addShake(raw net.Conn, from Addr) *shake {
	s := &shake{raw: raw, from: from, since: time.Now(), after: h.joined}
	h.shakes[s] = true
	return s
}

// pushOut picks the handshake whose place a caller from addr takes when all places are taken, or nil: one of
// the address that holds the most handshakes, if that is more than addr holds; of it a handshake without a hello
// first, then the oldest. The other tablet's channels hold places for a handshake's time only, so the place of a
// handshake of its own is never taken by an address that holds as many already. The caller holds h.mu.
func (h *Host) pushOut(addr Addr) *shake {
	n := map[Addr]int{}
	for s := range h.shakes {
		n[s.from]++
	}
	var pick *shake
	for s := range h.shakes {
		if n[s.from] <= n[addr] {
			continue
		}
		switch {
		case pick == nil, n[s.from] > n[pick.from]:
			pick = s
		case n[s.from] < n[pick.from]:
		case pick.heard && !s.heard, pick.heard == s.heard && s.since.Before(pick.since):
			pick = s
		}
	}
	return pick
}

func (h *Host) handshake(s *shake) {
	defer h.wg.Done()
	raw := s.raw
	// The hello has its own short time: a caller that holds the one handshake place without a word holds it
	// for Hello at most (review V, N-2); the rest of the exchange has Handshake.
	raw.SetDeadline(time.Now().Add(h.cfg.Hello))
	stop := context.AfterFunc(h.life, func() { raw.Close() })
	defer stop()
	var fresh Ticket
	rand.Read(fresh[:])
	// settled: the check ran and did the bookkeeping (the place freed, a try counted, the pause set) under the
	// lock, before the answer went out: a dial right after the answer meets a free place or the pause (S-15),
	// never a place still held, and no caller slips in between the freed place and the pause (S-10).
	settled, codeOK, over, early, nobody := false, false, false, false, false
	c, v, err := serverHandshake(raw, h.tag,
		func(kind byte) ([]byte, bool) {
			raw.SetDeadline(time.Now().Add(h.cfg.Handshake))
			h.mu.Lock()
			defer h.mu.Unlock()
			if s.out {
				return nil, false
			}
			s.heard = true
			if kind == kindOther {
				// A hello of another version. No tablet of another version dials this advert (a guest skips an
				// advert of another version), so it is a stranger's or a broken build's: before the join it costs
				// a try and the pause like a wrong code, set before "another version" goes out (S-15). Ten end the
				// hosting, and the card says a tablet tried (check review X, M-1).
				if !h.joined && !h.closed {
					over = h.failed()
				}
				return nil, false
			}
			// A ticket while nobody is in: no tablet holds one, so it is a stranger's (review V, N-2).
			early = kind == kindTicket && !h.joined
			// The code works once: after the other tablet came in, only its ticket opens channels. A hosting
			// that ends still runs the exchange with the ticket: its refusal then carries a proof (N-1).
			if (kind == kindTicket) != h.joined || h.closed && kind == kindCode {
				if early {
					// Its try and the pause are set before "busy" goes out, as for a wrong code (S-15).
					over = h.failed()
				}
				return nil, false
			}
			if kind == kindTicket {
				return append([]byte{}, h.ticket[:]...), true
			}
			return h.code, true
		},
		func(kind byte, secret []byte, proved bool) hostVerdict {
			h.mu.Lock()
			defer h.mu.Unlock()
			settled = true
			if s.out {
				return hostVerdict{}
			}
			delete(h.shakes, s)
			if kind == kindCode && !h.joined && proved {
				// The other tablet is in from here on, before the answer goes out: its first ticket channel,
				// dialled at once after the answer, finds the ticket taken (S-15).
				h.held++
				h.joined, h.ticket, codeOK = true, fresh, true
				return hostVerdict{ok: true, ticket: fresh}
			}
			if kind == kindTicket && h.joined && proved && subtle.ConstantTimeCompare(secret, h.ticket[:]) == 1 {
				if h.closed {
					// This hosting ends: the other tablet's ticket channel gets the proved refusal and ends its
					// session too.
					return hostVerdict{refuse: true}
				}
				h.held++
				return hostVerdict{ok: true, ticket: h.ticket}
			}
			// A wrong code counts a try and sets the pause. A wrong ticket does neither (S-2; check review X,
			// H-1): a ticket of 128 bits is not guessed, a running game does not end for a stranger's tickets,
			// and a pause would keep the other tablet's channels out.
			if kind == kindCode {
				over = h.failed()
			}
			return hostVerdict{}
		})
	h.mu.Lock()
	if !settled {
		// The handshake ended before its check: the caller said nothing until the deadline, broke off, sent
		// what this tablet does not read, or got "busy" or "another version". Before the join a silent or broken
		// caller costs a try and the pause (S-3), and so do a ticket and a hello of another version (review V,
		// N-2; check review X, M-1): such a caller holds the one place for the hello time at most. After the join
		// no try is at stake and every place under the cap is open: such a caller gets no pause, which would keep
		// the other tablet's channels out (N-3, H-1).
		delete(h.shakes, s)
		switch {
		case h.closed, h.joined, s.after, s.out:
		case errors.Is(err, ErrBusy), errors.Is(err, ErrVersion):
			// An early ticket's or another version's try and pause were set at its hello, before the answer.
		default:
			over = h.failed()
		}
	}
	var drop []net.Conn
	if err != nil {
		if v.ok {
			// The check passed but the answer did not go out: the place it held is free again.
			h.held--
			if codeOK && len(h.open) == 0 {
				// Its answer never went out: the code is not spent. When Wait ran out meanwhile (its timer found
				// somebody in), nobody took the code after all: hosting ends (review V, N-7).
				h.joined, h.ticket = false, Ticket{}
				nobody = h.waited
				// The handshakes that came while the guest seemed in were let in without the one place and the
				// pause before the join: they close now without a word or a count, as pushed out. A stranger gets
				// no code checks side by side from them, and its silent channels no tries (review Z, N-4).
				for o := range h.shakes {
					if o.after {
						o.out = true
						delete(h.shakes, o)
						drop = append(drop, o.raw)
					}
				}
			}
		}
		// A failed try before the join is told (the log, the card's "tried"). After the join nothing is a try and
		// nothing of the state changed: a stranger's channels, now without the pause, cost no log line and no
		// state callback each (check review X, H-1).
		count := !h.joined && !s.after && !s.out && (settled && !v.ok && !v.refuse || !settled && (early || !errors.Is(err, ErrBusy)))
		h.mu.Unlock()
		raw.Close()
		for _, c := range drop {
			c.Close()
		}
		if nobody {
			h.end(ErrNobodyJoined)
		}
		if count {
			h.wrong(over)
		}
		return
	}
	h.held--
	if h.closed {
		h.mu.Unlock()
		raw.Close()
		return
	}
	if codeOK {
		if subtle.ConstantTimeCompare(v.ticket[:], h.ticket[:]) != 1 {
			h.mu.Unlock()
			raw.Close()
			return
		}
		h.wait.Stop()
	}
	raw.SetDeadline(time.Time{})
	// The guest's goodbye (Stop, its app closes) ends the hosting: the card offers a new code.
	c.OnBye(func() { go h.end(ErrLeft) })
	h.seq++
	hc := &hostConn{Conn: c, h: h, addr: &net.TCPAddr{IP: guestIP, Port: 1024 + h.seq%60000}}
	h.open[hc] = true
	h.stopTimers() // the other tablet is back
	h.away = false
	stopAd := h.stopAd
	h.stopAd = nil
	h.mu.Unlock()
	if stopAd != nil {
		// The other tablet is here: no advert while it has a channel open.
		stopAd()
	}
	h.cfg.Log("nearby: a channel of the other tablet is open")
	h.changed()
	select {
	case h.conns <- hc:
	case <-h.done:
		hc.Close()
	}
}

// failed: a try to get in failed while nobody is in (a wrong code; a caller that said nothing, broke off, sent a
// ticket or spoke another version); the caller holds h.mu. It counts the try and sets the pause, and tells whether
// the tries reached MaxTries. After the join nothing is a try (H-1).
func (h *Host) failed() bool {
	h.tries++
	h.next = time.Now().Add(h.cfg.Pause)
	return h.tries >= h.cfg.MaxTries
}

// stopTimers ends the Grace and GoneAfter timers; the caller holds h.mu.
func (h *Host) stopTimers() {
	for _, t := range h.timers {
		t.Stop()
	}
	h.timers = nil
	h.gen++ // a timer that already fired finds a newer generation and does nothing
}

// wrong: a try to get in failed (counted in failed); with over, the tries reached MaxTries and hosting ends.
func (h *Host) wrong(over bool) {
	h.cfg.Log("nearby: a try to come in failed")
	h.changed()
	if over {
		h.end(ErrTooManyTries)
	}
}

// connClosed: a guest channel ended. With none left the advert comes back, so the other tablet can come
// again (after a sleep, or out of range and back).
func (h *Host) connClosed(c *hostConn) {
	h.mu.Lock()
	if !h.open[c] && !h.own[c] {
		h.mu.Unlock()
		return
	}
	delete(h.own, c)
	if !h.open[c] {
		h.mu.Unlock()
		return
	}
	delete(h.open, c)
	again := len(h.open) == 0 && !h.closed && h.stopAd == nil
	if len(h.open) == 0 && h.joined && !h.closed && h.timers == nil {
		gen := h.gen
		// No channel of the other tablet, and no goodbye (that ends the hosting at once): it sleeps, or it
		// is out of range. Its ticket brings it back; after GoneAfter the session ends.
		h.timers = []*time.Timer{
			time.AfterFunc(h.cfg.Grace, func() {
				h.mu.Lock()
				turn := len(h.open) == 0 && !h.closed && h.gen == gen
				if turn {
					h.away = true
				}
				h.mu.Unlock()
				if turn {
					h.cfg.Log("nearby: the other tablet is away")
					h.changed()
				}
			}),
			time.AfterFunc(min(h.cfg.GoneAfter, h.cfg.Again), func() {
				h.mu.Lock()
				gone := len(h.open) == 0 && !h.closed && h.gen == gen
				h.mu.Unlock()
				if gone {
					h.end(ErrGone)
				}
			}),
		}
	}
	h.mu.Unlock()
	if again {
		var stop func()
		err := radioCall(context.Background(), func(c context.Context) (err error) {
			stop, err = h.cfg.Radio.Advertise(c, beacon(Version, h.tag))
			return err
		})
		h.mu.Lock()
		if err == nil && !h.closed && h.stopAd == nil && len(h.open) == 0 {
			h.stopAd, stop = stop, nil
		}
		h.mu.Unlock()
		if stop != nil {
			stop()
		}
		if err != nil {
			h.end(err)
			return
		}
	}
	h.changed()
}

// Accept gives the room the next connection: a channel of the other tablet or one of this tablet's lobby.
func (h *Host) Accept() (net.Conn, error) {
	select {
	case c := <-h.conns:
		return c, nil
	case <-h.done:
		return nil, net.ErrClosed
	}
}

func (h *Host) Addr() net.Addr { return &net.TCPAddr{IP: localIP} }

// DialLocal is the dial function of this tablet's own lobby: an in-memory connection to the room.
func (h *Host) DialLocal(ctx context.Context) (net.Conn, error) {
	a, b := net.Pipe()
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return nil, net.ErrClosed
	}
	h.seq++
	hc := &hostConn{Conn: b, h: h, addr: &net.TCPAddr{IP: localIP, Port: 1024 + h.seq%60000}}
	h.own[hc] = true
	h.mu.Unlock()
	select {
	case h.conns <- hc:
		return a, nil
	case <-h.done:
		a.Close()
		hc.Close()
		return nil, net.ErrClosed
	case <-ctx.Done():
		a.Close()
		hc.Close()
		return nil, ctx.Err()
	}
}

// Close ends the hosting: the advert stops, the listener closes, every channel closes. It waits for the
// goroutines of the hosting.
func (h *Host) Close() error {
	h.end(nil)
	h.wg.Wait()
	return nil
}

func (h *Host) end(why error) {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}
	h.closed = true
	h.err = why
	h.stopTimers()
	if h.wait != nil {
		h.wait.Stop()
	}
	stop := h.stopAd
	h.stopAd = nil
	var all, guests []*hostConn
	for c := range h.open {
		all = append(all, c)
		guests = append(guests, c)
	}
	for c := range h.own {
		all = append(all, c)
	}
	h.mu.Unlock()
	if stop != nil {
		stop()
	}
	h.ln.Close()
	h.kill()
	close(h.done)
	if why != ErrLeft {
		// The other tablet hears the end inside the sealed channel at once ("The other tablet stopped play
		// nearby."), not only when its next channel finds nobody listening.
		for _, c := range guests {
			sayGoodbye(c.Conn)
		}
	}
	for _, c := range all {
		c.Conn.Close()
	}
	if why != nil {
		h.cfg.Log("nearby: hosting ends: " + why.Error())
	}
	h.changed()
}

// hostConn is a connection the room got; its address is a home address the room takes.
type hostConn struct {
	net.Conn
	h    *Host
	addr net.Addr
	once sync.Once
}

func (c *hostConn) RemoteAddr() net.Addr { return c.addr }
func (c *hostConn) LocalAddr() net.Addr  { return c.h.Addr() }

func (c *hostConn) Close() error {
	err := c.Conn.Close()
	c.once.Do(func() { c.h.connClosed(c) })
	return err
}
