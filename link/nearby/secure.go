package nearby

// The coded channel. SPAKE2 (spake2.go, RFC 9382) over the code (or a ticket the host gave for the code) gives
// both ends one shared key, and only when both hold the same secret; the confirmation MACs prove it to each end.
// After that every byte goes in sealed records (AES-256-GCM, one key and a counter per direction).
//
//	guest -> host  hello: magic, version, kind (code or ticket), pA (33 bytes)               (plain frame)
//	host -> guest  hello: magic, version, status; on OK pB (33 bytes)                        (plain frame)
//	guest -> host  cA: the guest's confirmation MAC (32 bytes)                               (plain frame)
//	host -> guest  status; on OK cB, the host's confirmation MAC (32 bytes)                  (plain frame)
//	host -> guest  record: the ticket (16 bytes; zero for a ticket join)                     (sealed)
//
// The host sends nothing that depends on its secret but pB (which hides it) before cA proved the guest's; the
// guest sends cA, its one guess, only after pB came, and takes no key before cB proved the host's. Record keys =
// HKDF-SHA256(Ke, salt = SHA-256(both hellos)): guest-to-host, host-to-guest. A frame is a two-byte length (big
// endian) and its bytes; a record frame holds the sealed bytes.
//
// A record with no plain bytes is the goodbye: the session ends on purpose (Stop, the app closes). Write never
// sends one (a write of nothing sends nothing), so a goodbye cannot be mistaken for data.

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"
)

const (
	magic = "GPN1"
	// MaxRecord is the largest plain part of one record; a longer write is cut into several.
	MaxRecord = 1024
	maxFrame  = MaxRecord + 16
	helloLen  = len(magic) + 2 + 33 // a guest's hello, and a host's with status OK
	shortLen  = len(magic) + 2      // a host's hello without a point: busy, another version
	macLen    = 32

	kindCode   byte = 1
	kindTicket byte = 2
	kindOther  byte = 0 // what serverHandshake gives admit for a hello of another version

	statusOK    byte = 0
	statusWrong byte = 1 // wrong code or ticket
	statusBusy  byte = 2 // the host takes no code now (a guest is in, or it stops)
	statusOld   byte = 3 // another version
)

// Handshake errors a joining tablet tells apart.
var (
	ErrWrongCode = errors.New("the code is not right")
	ErrBusy      = errors.New("that tablet plays with another one already")
	ErrVersion   = errors.New("the other tablet has another version of Games")
	ErrBroken    = errors.New("the other tablet sent something this tablet does not understand")
)

// Ticket lets a joined tablet open more channels without the code.
type Ticket [16]byte

func writeFrame(w io.Writer, b []byte) error {
	if len(b) > maxFrame {
		return errors.New("frame too large")
	}
	out := make([]byte, 2+len(b))
	binary.BigEndian.PutUint16(out, uint16(len(b)))
	copy(out[2:], b)
	_, err := w.Write(out)
	return err
}

// readFrame reads one frame of at most limit bytes; a longer one is broken.
func readFrame(r *bufio.Reader, limit int, buf []byte) ([]byte, error) {
	var h [2]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return nil, err
	}
	n := int(binary.BigEndian.Uint16(h[:]))
	if n > limit {
		return nil, ErrBroken
	}
	buf = buf[:n]
	if _, err := io.ReadFull(r, buf); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return nil, err
	}
	return buf, nil
}

func hello(status byte, pub []byte) []byte {
	b := append([]byte(magic), Version, status)
	return append(b, pub...)
}

// parseHello reads a hello: its version, its kind (guest) or status (host) and its point. A hello of another
// version is ok with ver set and nothing else read (a tablet of version 1 sent 32 bytes of X25519 there). A
// hello without a point (short) has pub empty; a point that is not on the curve is not ok.
func parseHello(b []byte) (ver, kind byte, pub point, short, ok bool) {
	if len(b) < len(magic)+1 || string(b[:len(magic)]) != magic {
		return 0, 0, point{}, false, false
	}
	ver = b[len(magic)]
	if ver != Version {
		return ver, 0, point{}, false, true
	}
	switch len(b) {
	case shortLen:
		return ver, b[len(magic)+1], point{}, true, true
	case helloLen:
		p, ok := parsePoint(b[len(magic)+2:])
		return ver, b[len(magic)+1], p, false, ok
	}
	return 0, 0, point{}, false, false
}

// sealer is one direction of records.
type sealer struct {
	aead cipher.AEAD
	n    uint64
}

func newSealer(key []byte) *sealer {
	b, _ := aes.NewCipher(key)
	g, _ := cipher.NewGCM(b)
	return &sealer{aead: g}
}

func (s *sealer) nonce() []byte {
	var n [12]byte
	binary.BigEndian.PutUint64(n[4:], s.n)
	s.n++
	return n[:]
}

// Conn is a channel after the handshake: a net.Conn of sealed records over the radio channel.
type Conn struct {
	raw   net.Conn
	r     *bufio.Reader
	rmu   sync.Mutex
	in    *sealer
	plain []byte
	frame []byte
	wmu   sync.Mutex
	out   *sealer
	bye   bool   // the other side said goodbye: every read ends
	onBye func() // runs once, on the reader's goroutine, when the goodbye comes
	// Ticket is the ticket of this channel's guest (the host's side).
	Ticket Ticket
}

// OnBye sets what runs when the other side's goodbye comes on this channel; set it before the first Read.
func (c *Conn) OnBye(f func()) { c.onBye = f }

// Goodbye sends the goodbye record: the other side's reads end with io.EOF and its OnBye runs.
func (c *Conn) Goodbye() error {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	var ad [2]byte
	binary.BigEndian.PutUint16(ad[:], 16)
	return writeFrame(c.raw, c.out.aead.Seal(nil, c.out.nonce(), nil, ad[:]))
}

// sayGoodbye sends the goodbye on c within a short time, so a channel that no longer moves does not hold the
// end of a session.
func sayGoodbye(c net.Conn) {
	sc, ok := c.(*Conn)
	if !ok {
		return
	}
	sc.SetWriteDeadline(time.Now().Add(time.Second))
	sc.Goodbye()
}

func newConn(raw net.Conn, r *bufio.Reader, in, out []byte) *Conn {
	return &Conn{raw: raw, r: r, in: newSealer(in), out: newSealer(out), frame: make([]byte, maxFrame)}
}

func (c *Conn) Read(p []byte) (int, error) {
	c.rmu.Lock()
	defer c.rmu.Unlock()
	for len(c.plain) == 0 {
		if c.bye {
			return 0, io.EOF
		}
		f, err := readFrame(c.r, maxFrame, c.frame)
		if err != nil {
			return 0, err
		}
		var ad [2]byte
		binary.BigEndian.PutUint16(ad[:], uint16(len(f)))
		pt, err := c.in.aead.Open(f[:0], c.in.nonce(), f, ad[:])
		if err != nil {
			c.raw.Close()
			return 0, ErrBroken
		}
		if len(pt) == 0 {
			c.bye = true
			if c.onBye != nil {
				c.onBye()
			}
			return 0, io.EOF
		}
		c.plain = pt
	}
	n := copy(p, c.plain)
	c.plain = c.plain[n:]
	return n, nil
}

func (c *Conn) Write(p []byte) (int, error) {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	done := 0
	for done < len(p) {
		chunk := p[done:min(len(p), done+MaxRecord)]
		var ad [2]byte
		binary.BigEndian.PutUint16(ad[:], uint16(len(chunk)+16))
		if err := writeFrame(c.raw, c.out.aead.Seal(nil, c.out.nonce(), chunk, ad[:])); err != nil {
			return done, err
		}
		done += len(chunk)
	}
	return done, nil
}

func (c *Conn) Close() error                       { return c.raw.Close() }
func (c *Conn) LocalAddr() net.Addr                { return c.raw.LocalAddr() }
func (c *Conn) RemoteAddr() net.Addr               { return c.raw.RemoteAddr() }
func (c *Conn) SetDeadline(t time.Time) error      { return c.raw.SetDeadline(t) }
func (c *Conn) SetReadDeadline(t time.Time) error  { return c.raw.SetReadDeadline(t) }
func (c *Conn) SetWriteDeadline(t time.Time) error { return c.raw.SetWriteDeadline(t) }

func (c *Conn) readRecord() ([]byte, error) {
	buf := make([]byte, 64)
	n, err := c.Read(buf)
	return buf[:n], err
}

// clientHandshake runs the guest's side on raw: kind and secret are the code (six digits) or a ticket; tag is
// the advert tag of the host it dialled. The caller sets a deadline on raw. On success the host's ticket comes
// back (zero for a ticket join).
func clientHandshake(raw net.Conn, tag Tag, kind byte, secret []byte) (*Conn, Ticket, error) {
	w := secretScalar(kind, secret)
	x, err := randomScalar()
	if err != nil {
		return nil, Ticket{}, err
	}
	pA := share(w, x, pointM)
	gh := hello(kind, pA.compressed())
	if err := writeFrame(raw, gh); err != nil {
		return nil, Ticket{}, fmt.Errorf("%w (%v)", errNoHello, err)
	}
	r := bufio.NewReaderSize(raw, 4096)
	hh, err := readFrame(r, 64, make([]byte, 64))
	if err != nil {
		return nil, Ticket{}, fmt.Errorf("%w (%v)", errNoHello, err)
	}
	hh = append([]byte{}, hh...)
	ver, status, pB, short, ok := parseHello(hh)
	switch {
	case !ok:
		return nil, Ticket{}, ErrBroken
	case ver != Version || status == statusOld:
		return nil, Ticket{}, ErrVersion
	case status == statusBusy:
		return nil, Ticket{}, ErrBusy
	case status != statusOK || short:
		return nil, Ticket{}, ErrBroken
	}
	k, ok := sharedKey(w, x, pB, pointN)
	if !ok {
		return nil, Ticket{}, ErrBroken
	}
	idA, idB := spakeIDs(tag)
	s := keySchedule(transcript(idA, idB, pA, pB, k, w), spakeAAD(kind))
	// The one guess of this run: cA goes out once, after pB came.
	if err := writeFrame(raw, s.cA); err != nil {
		return nil, Ticket{}, err
	}
	ans, err := readFrame(r, 64, make([]byte, 64))
	if err != nil {
		return nil, Ticket{}, err
	}
	if len(ans) == 1 && ans[0] == statusWrong {
		return nil, Ticket{}, ErrWrongCode
	}
	if len(ans) == 1+macLen && ans[0] == statusBusy && hmac.Equal(ans[1:], refusal(s)) {
		// A refusal proved by a tablet that holds the same secret (the host that gave the ticket).
		return nil, Ticket{}, errRefused
	}
	if len(ans) != 1+macLen || ans[0] != statusOK || !hmac.Equal(ans[1:], s.cB) {
		return nil, Ticket{}, ErrBroken
	}
	g2h, h2g := recordKeys(s.ke, gh, hh)
	c := newConn(raw, r, h2g, g2h)
	t, err := c.readRecord()
	if err != nil {
		return nil, Ticket{}, err
	}
	if len(t) != len(Ticket{}) {
		return nil, Ticket{}, ErrBroken
	}
	return c, Ticket(t), nil
}

// errNoHello: the channel ended before the host's hello came: the host closed it at once (its handshake place was
// taken, or it pauses after a failed try), or it said nothing. Nothing that depends on the secret went out yet.
var errNoHello = errors.New("the channel ended before the other tablet's hello")

// errRefused: the host refused a ticket channel and proved it holds the ticket (a MAC over the refusal with its
// confirmation key): that tablet ends the session. A plain "busy" or "wrong" proves nothing (anybody can send
// it), so it ends no session (check review V, N-1).
var errRefused = errors.New("the tablet that gave the ticket refused the channel")

// refusal is the host's proof of a refusal: HMAC(KcB, "refused" | status | TT); cB is HMAC(KcB, TT), and TT
// starts with a length, so the two never match.
func refusal(s spakeKeys) []byte { return mac(s.kcB, []byte("refused"), []byte{statusBusy}, s.tt) }

// hostVerdict is what the host's side decides about a guest: ok lets it in; refuse (after a proved secret)
// sends the proved refusal.
type hostVerdict struct {
	ok, refuse bool
	ticket     Ticket
}

// serverHandshake runs the host's side on raw; tag is the host's advert tag. admit gives, for the kind, the
// secret the host takes now (ok false: it answers busy); for a hello of another version it is called with
// kindOther before "another version" goes out, and what it gives is not used. check gets whether the guest's cA
// proved that secret and decides. Both do the bookkeeping before any answer goes out. The caller sets a deadline
// on raw.
func serverHandshake(raw net.Conn, tag Tag, admit func(kind byte) (secret []byte, ok bool), check func(kind byte, secret []byte, proved bool) hostVerdict) (*Conn, hostVerdict, error) {
	r := bufio.NewReaderSize(raw, 4096)
	gh, err := readFrame(r, 64, make([]byte, 64))
	if err != nil {
		return nil, hostVerdict{}, err
	}
	gh = append([]byte{}, gh...)
	ver, kind, pA, short, ok := parseHello(gh)
	if !ok || (ver == Version && (short || kind != kindCode && kind != kindTicket)) {
		return nil, hostVerdict{}, ErrBroken
	}
	if ver != Version {
		admit(kindOther)
		writeFrame(raw, hello(statusOld, nil))
		return nil, hostVerdict{}, ErrVersion
	}
	secret, ok := admit(kind)
	if !ok {
		writeFrame(raw, hello(statusBusy, nil))
		return nil, hostVerdict{}, ErrBusy
	}
	w := secretScalar(kind, secret)
	y, err := randomScalar()
	if err != nil {
		return nil, hostVerdict{}, err
	}
	k, ok := sharedKey(w, y, pA, pointM)
	if !ok {
		return nil, hostVerdict{}, ErrBroken
	}
	pB := share(w, y, pointN)
	hh := hello(statusOK, pB.compressed())
	if err := writeFrame(raw, hh); err != nil {
		return nil, hostVerdict{}, err
	}
	idA, idB := spakeIDs(tag)
	s := keySchedule(transcript(idA, idB, pA, pB, k, w), spakeAAD(kind))
	cA, err := readFrame(r, 64, make([]byte, 64))
	if err != nil {
		return nil, hostVerdict{}, err
	}
	if len(cA) != macLen {
		return nil, hostVerdict{}, ErrBroken
	}
	proved := hmac.Equal(cA, s.cA)
	v := check(kind, secret, proved)
	if v.refuse && proved {
		writeFrame(raw, append([]byte{statusBusy}, refusal(s)...))
		return nil, v, ErrBusy
	}
	if !v.ok {
		writeFrame(raw, []byte{statusWrong})
		return nil, v, ErrWrongCode
	}
	if err := writeFrame(raw, append([]byte{statusOK}, s.cB...)); err != nil {
		return nil, v, err
	}
	g2h, h2g := recordKeys(s.ke, gh, hh)
	c := newConn(raw, r, g2h, h2g)
	var t Ticket
	if kind == kindCode {
		t = v.ticket
	}
	if _, err := c.Write(t[:]); err != nil {
		return nil, v, err
	}
	c.Ticket = v.ticket
	return c, v, nil
}
