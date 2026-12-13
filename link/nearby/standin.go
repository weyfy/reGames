package nearby

// The stand-in radio of the tests: a shared Air where adverts are seen by every search, and channels are
// kernel socket pairs (packets, as on the radio). It counts adverts and listeners, so a test sees that both
// end on every way out.

import (
	"context"
	"errors"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// Air is the room of stand-in radios.
type Air struct {
	mu      sync.Mutex
	adverts map[*standAdvert]bool
	lns     map[Addr]*standListener
	pairs   map[Addr][]net.Conn
	absent  map[Addr]bool
}

type standAdvert struct {
	from Addr
	data []byte
}

func NewAir() *Air {
	return &Air{adverts: map[*standAdvert]bool{}, lns: map[Addr]*standListener{}, pairs: map[Addr][]net.Conn{}, absent: map[Addr]bool{}}
}

// Adverts and Listeners count what is open in the air now.
func (a *Air) Adverts() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.adverts)
}

func (a *Air) Listeners() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.lns)
}

// Cut closes every channel of the radio at addr, as when that tablet is gone.
func (a *Air) Cut(addr Addr) {
	a.mu.Lock()
	cs := a.pairs[addr]
	delete(a.pairs, addr)
	a.mu.Unlock()
	for _, c := range cs {
		c.Close()
	}
}

// StandIn is one stand-in radio in an Air.
type StandIn struct {
	air  *Air
	addr Addr
	// Off makes Check say the radio is off; Gone makes the tablet unreachable (no adverts heard, dials fail).
	Off, Gone atomic.Bool
	// Dials counts Dial calls.
	Dials atomic.Int32
}

// Radio makes the stand-in radio with the address ending in n.
func (a *Air) Radio(n byte) *StandIn {
	return &StandIn{air: a, addr: Addr{B: [6]byte{2, 0, 0, 0, 0, n}}}
}

func (s *StandIn) Addr() Addr { return s.addr }

func (s *StandIn) Check(context.Context) error {
	if s.Off.Load() {
		return ErrRadioOff
	}
	return nil
}

func (s *StandIn) Advertise(ctx context.Context, data []byte) (func(), error) {
	if s.Off.Load() {
		return nil, ErrRadioOff
	}
	ad := &standAdvert{from: s.addr, data: append([]byte{}, data...)}
	s.air.mu.Lock()
	s.air.adverts[ad] = true
	s.air.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			s.air.mu.Lock()
			delete(s.air.adverts, ad)
			s.air.mu.Unlock()
		})
	}, nil
}

func (s *StandIn) Search(ctx context.Context, found func(Peer)) error {
	if s.Off.Load() {
		return ErrRadioOff
	}
	t := time.NewTicker(20 * time.Millisecond)
	defer t.Stop()
	for {
		s.air.mu.Lock()
		var heard []*standAdvert
		for ad := range s.air.adverts {
			if ad.from != s.addr {
				heard = append(heard, ad)
			}
		}
		s.air.mu.Unlock()
		for _, ad := range heard {
			if v, tag, ok := parseBeacon(ad.data); ok && !s.air.gone(ad.from) {
				found(Peer{Addr: ad.from, Version: v, Tag: tag, RSSI: -50})
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

// away tells whether a radio at addr was marked gone (Away).
func (a *Air) away(addr Addr) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.absent[addr]
}

// Away marks the tablet at addr as gone or back: dials to it wait until their time is up.
func (a *Air) Away(addr Addr, gone bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.absent[addr] = gone
}

// gone tells whether the radio at addr is marked Gone (radios register their state when they listen).
func (a *Air) gone(addr Addr) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if l := a.lns[addr]; l != nil {
		return l.radio.Gone.Load()
	}
	return false
}

func (s *StandIn) Listen() (net.Listener, error) {
	s.air.mu.Lock()
	defer s.air.mu.Unlock()
	if s.air.lns[s.addr] != nil {
		return nil, syscall.EADDRINUSE
	}
	l := &standListener{air: s.air, radio: s, in: make(chan net.Conn, 2), done: make(chan struct{})}
	s.air.lns[s.addr] = l
	return l, nil
}

func (s *StandIn) Dial(ctx context.Context, a Addr) (net.Conn, error) {
	s.Dials.Add(1)
	if s.Gone.Load() {
		return nil, errors.New("stand-in: this radio is gone")
	}
	s.air.mu.Lock()
	l := s.air.lns[a]
	s.air.mu.Unlock()
	if l == nil && !s.air.away(a) {
		// The tablet is there but nothing listens: the radio says no at once.
		return nil, syscall.ECONNREFUSED
	}
	if l == nil || l.radio.Gone.Load() {
		// The tablet is gone (asleep, out of range): the radio tries until the time is up.
		<-ctx.Done()
		return nil, ctx.Err()
	}
	mine, pair, err := Pair()
	if err != nil {
		return nil, err
	}
	// The listener's side carries this radio's address, as a channel the kernel accepts does (peerName).
	var theirs net.Conn = fromConn{Conn: pair, from: s.addr}
	s.air.mu.Lock()
	s.air.pairs[a] = append(s.air.pairs[a], theirs, mine)
	s.air.pairs[s.addr] = append(s.air.pairs[s.addr], theirs, mine)
	s.air.mu.Unlock()
	select {
	case l.in <- theirs:
		return mine, nil
	case <-l.done:
	default:
	}
	mine.Close()
	theirs.Close()
	return nil, syscall.ECONNREFUSED
}

// fromConn is the listener's side of a stand-in channel: its remote address is the dialling radio's.
type fromConn struct {
	net.Conn
	from Addr
}

func (c fromConn) RemoteAddr() net.Addr { return c.from }

type standListener struct {
	air   *Air
	radio *StandIn
	in    chan net.Conn
	done  chan struct{}
	once  sync.Once
}

func (l *standListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.in:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}

func (l *standListener) Close() error {
	l.once.Do(func() {
		l.air.mu.Lock()
		if l.air.lns[l.radio.addr] == l {
			delete(l.air.lns, l.radio.addr)
		}
		l.air.mu.Unlock()
		close(l.done)
		for {
			select {
			case c := <-l.in:
				c.Close()
				continue
			default:
			}
			break
		}
	})
	return nil
}

func (l *standListener) Addr() net.Addr { return l.radio.addr }

// Pair returns two connected packet sockets of the kernel (a socket pair), as the radio's channels are.
func Pair() (net.Conn, net.Conn, error) {
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_SEQPACKET|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, nil, err
	}
	var out [2]net.Conn
	for i, fd := range fds {
		f := os.NewFile(uintptr(fd), "pair")
		c, err := net.FileConn(f)
		f.Close()
		if err != nil {
			if i == 0 {
				syscall.Close(fds[1])
			} else {
				out[0].Close()
			}
			return nil, nil, err
		}
		out[i] = c
	}
	return out[0], out[1], nil
}
