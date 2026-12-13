package nearby

// A small client of the system message bus (D-Bus), only what the radio needs: method calls, their replies,
// signals, and answers to the calls the system's radio service makes to an object of this program (the
// advertisement). Standard library only. Everything that comes from the bus is bounded: a message is at most
// maxMessage bytes with at most maxValues(type) values, nesting at most maxDepth. A message over a bound is skipped,
// and the connection goes on (S-8).
//
// The wire format: https://dbus.freedesktop.org/doc/dbus-specification.html (marshaling, message format,
// authentication).

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	maxMessage = 8 << 20
	maxDepth   = 32
	// The values of one message, header and body: 8 MB of one-byte variants would be two million values and
	// some 200 MB once decoded (review S, S-8). A reply (the radio service's list of objects, a device each)
	// may hold maxReplyValues, any other message (a signal: one device's change) maxOtherValues (review V,
	// N-4).
	maxReplyValues = 1 << 18
	maxOtherValues = 1 << 16
	// maxSpec is the largest message the specification allows; a longer length means the stream is broken.
	maxSpec = 1 << 27
)

// Message types.
const (
	mCall   = 1
	mReturn = 2
	mError  = 3
	mSignal = 4
)

// objPath is a value of type "o"; signature one of type "g".
type objPath string
type signature string

// variant is a value of type "v".
type variant struct {
	sig string
	v   any
}

// dict is a decoded array of dict entries: key and value pairs in their order.
type dict [][2]any

// message is one message on the bus.
type message struct {
	typ         byte
	flags       byte
	serial      uint32
	path        objPath
	iface       string
	member      string
	errName     string
	replySerial uint32
	dest        string
	sender      string
	sig         string
	body        []any
}

// ---- Types ----

// nextType splits the first complete type off a signature.
func nextType(s string) (string, string, error) {
	if s == "" {
		return "", "", errors.New("dbus: empty type")
	}
	switch s[0] {
	case 'y', 'b', 'n', 'q', 'i', 'u', 'x', 't', 'd', 'h', 's', 'o', 'g', 'v':
		return s[:1], s[1:], nil
	case 'a':
		t, rest, err := nextType(s[1:])
		if err != nil {
			return "", "", err
		}
		return "a" + t, rest, nil
	case '(', '{':
		end := byte(')')
		if s[0] == '{' {
			end = '}'
		}
		i := 1
		for i < len(s) && s[i] != end {
			_, rest, err := nextType(s[i:])
			if err != nil {
				return "", "", err
			}
			i = len(s) - len(rest)
		}
		if i >= len(s) || i == 1 {
			return "", "", errors.New("dbus: bad struct type")
		}
		return s[:i+1], s[i+1:], nil
	}
	return "", "", fmt.Errorf("dbus: unknown type %q", s[0])
}

func types(s string) ([]string, error) {
	var out []string
	for s != "" {
		t, rest, err := nextType(s)
		if err != nil {
			return nil, err
		}
		out, s = append(out, t), rest
	}
	return out, nil
}

func align(t byte) int {
	switch t {
	case 'n', 'q':
		return 2
	case 'b', 'i', 'u', 'h', 's', 'o', 'a':
		return 4
	case 'x', 't', 'd', '(', '{':
		return 8
	}
	return 1
}

// ---- Encoding ----

type encoder struct {
	b []byte
}

func (e *encoder) pad(n int) {
	for len(e.b)%n != 0 {
		e.b = append(e.b, 0)
	}
}

func (e *encoder) u32(v uint32) { e.pad(4); e.b = binary.LittleEndian.AppendUint32(e.b, v) }

func (e *encoder) str(s string) {
	e.u32(uint32(len(s)))
	e.b = append(append(e.b, s...), 0)
}

// value writes v as the complete type t.
func (e *encoder) value(t string, v any, depth int) error {
	if depth > maxDepth {
		return errors.New("dbus: too deep")
	}
	bad := func() error { return fmt.Errorf("dbus: %T is not %s", v, t) }
	switch t[0] {
	case 'y':
		x, ok := v.(byte)
		if !ok {
			return bad()
		}
		e.b = append(e.b, x)
	case 'b':
		x, ok := v.(bool)
		if !ok {
			return bad()
		}
		n := uint32(0)
		if x {
			n = 1
		}
		e.u32(n)
	case 'n':
		x, ok := v.(int16)
		if !ok {
			return bad()
		}
		e.pad(2)
		e.b = binary.LittleEndian.AppendUint16(e.b, uint16(x))
	case 'q':
		x, ok := v.(uint16)
		if !ok {
			return bad()
		}
		e.pad(2)
		e.b = binary.LittleEndian.AppendUint16(e.b, x)
	case 'i':
		x, ok := v.(int32)
		if !ok {
			return bad()
		}
		e.u32(uint32(x))
	case 'u', 'h':
		x, ok := v.(uint32)
		if !ok {
			return bad()
		}
		e.u32(x)
	case 'x':
		x, ok := v.(int64)
		if !ok {
			return bad()
		}
		e.pad(8)
		e.b = binary.LittleEndian.AppendUint64(e.b, uint64(x))
	case 't':
		x, ok := v.(uint64)
		if !ok {
			return bad()
		}
		e.pad(8)
		e.b = binary.LittleEndian.AppendUint64(e.b, x)
	case 'd':
		x, ok := v.(float64)
		if !ok {
			return bad()
		}
		e.pad(8)
		e.b = binary.LittleEndian.AppendUint64(e.b, math.Float64bits(x))
	case 's':
		x, ok := v.(string)
		if !ok {
			return bad()
		}
		e.str(x)
	case 'o':
		x, ok := v.(objPath)
		if !ok || !validPath(string(x)) {
			return bad()
		}
		e.str(string(x))
	case 'g':
		x, ok := v.(signature)
		if !ok || len(x) > 255 {
			return bad()
		}
		e.b = append(append(append(e.b, byte(len(x))), x...), 0)
	case 'v':
		x, ok := v.(variant)
		if !ok {
			return bad()
		}
		if one, rest, err := nextType(x.sig); err != nil || rest != "" || one == "" {
			return bad()
		}
		e.b = append(append(append(e.b, byte(len(x.sig))), x.sig...), 0)
		return e.value(x.sig, x.v, depth+1)
	case 'a':
		elem := t[1:]
		e.u32(0)
		at := len(e.b) - 4
		e.pad(align(elem[0]))
		start := len(e.b)
		switch x := v.(type) {
		case []byte:
			if elem != "y" {
				return bad()
			}
			e.b = append(e.b, x...)
		case []string:
			if elem != "s" {
				return bad()
			}
			for _, s := range x {
				e.str(s)
			}
		case dict:
			if elem[0] != '{' {
				return bad()
			}
			kv, err := types(elem[1 : len(elem)-1])
			if err != nil || len(kv) != 2 {
				return bad()
			}
			for _, p := range x {
				e.pad(8)
				if err := e.value(kv[0], p[0], depth+1); err != nil {
					return err
				}
				if err := e.value(kv[1], p[1], depth+1); err != nil {
					return err
				}
			}
		case []any:
			for _, el := range x {
				if err := e.value(elem, el, depth+1); err != nil {
					return err
				}
			}
		default:
			return bad()
		}
		n := len(e.b) - start
		if n > 1<<26 {
			return errors.New("dbus: array too long")
		}
		binary.LittleEndian.PutUint32(e.b[at:], uint32(n))
	case '(':
		x, ok := v.([]any)
		if !ok {
			return bad()
		}
		fs, err := types(t[1 : len(t)-1])
		if err != nil || len(fs) != len(x) {
			return bad()
		}
		e.pad(8)
		for i, f := range fs {
			if err := e.value(f, x[i], depth+1); err != nil {
				return err
			}
		}
	default:
		return bad()
	}
	return nil
}

func validPath(p string) bool {
	if p == "/" {
		return true
	}
	if !strings.HasPrefix(p, "/") || strings.HasSuffix(p, "/") || len(p) > 255 {
		return false
	}
	for _, part := range strings.Split(p[1:], "/") {
		if part == "" {
			return false
		}
		for _, r := range part {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_') {
				return false
			}
		}
	}
	return true
}

// marshal writes a whole message (always little endian).
func (m *message) marshal() ([]byte, error) {
	var body encoder
	if m.sig != "" {
		ts, err := types(m.sig)
		if err != nil || len(ts) != len(m.body) {
			return nil, errors.New("dbus: body does not match its signature")
		}
		for i, t := range ts {
			if err := body.value(t, m.body[i], 0); err != nil {
				return nil, err
			}
		}
	}
	var fields []any
	add := func(code byte, sig string, v any) { fields = append(fields, []any{code, variant{sig, v}}) }
	if m.path != "" {
		add(1, "o", m.path)
	}
	if m.iface != "" {
		add(2, "s", m.iface)
	}
	if m.member != "" {
		add(3, "s", m.member)
	}
	if m.errName != "" {
		add(4, "s", m.errName)
	}
	if m.replySerial != 0 {
		add(5, "u", m.replySerial)
	}
	if m.dest != "" {
		add(6, "s", m.dest)
	}
	if m.sender != "" { // the bus writes it; the program's own messages leave it empty
		add(7, "s", m.sender)
	}
	if m.sig != "" {
		add(8, "g", signature(m.sig))
	}
	h := encoder{b: []byte{'l', m.typ, m.flags, 1}}
	h.u32(uint32(len(body.b)))
	h.u32(m.serial)
	if err := h.value("a(yv)", fields, 0); err != nil {
		return nil, err
	}
	h.pad(8)
	out := append(h.b, body.b...)
	if len(out) > maxMessage {
		return nil, errors.New("dbus: message too large")
	}
	return out, nil
}

// ---- Decoding ----

type decoder struct {
	b     []byte
	i     int
	order binary.ByteOrder
	n     int    // values read so far, of the whole message
	max   int    // values one message may hold (maxValues)
	dry   bool   // only count and check: keep nothing, so a message refused costs no memory
	last  string // the last signature read, kept so that a repeated one is not copied again
}

var errShort = errors.New("dbus: message cut short")

// errSkipped: a whole message was read and left out, because it is over a bound; the connection goes on.
var errSkipped = errors.New("dbus: message skipped")

var errTooMany = fmt.Errorf("%w: too many values", errSkipped)

// maxValues: the values a message of type typ may hold.
func maxValues(typ byte) int {
	if typ == mReturn {
		return maxReplyValues
	}
	return maxOtherValues
}

// decode reads one value of each type in ts. It reads them twice: first dry, which counts the values without
// keeping them, then for real, so that a message over maxValues is refused before it takes memory.
func (d *decoder) decode(ts []string) ([]any, error) {
	i, n := d.i, d.n
	d.dry = true
	for _, t := range ts {
		if _, err := d.value(t, 0); err != nil {
			d.dry = false
			return nil, err
		}
	}
	d.i, d.n, d.dry = i, n, false
	var out []any
	for _, t := range ts {
		v, err := d.value(t, 0)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

func (d *decoder) pad(n int) error {
	for d.i%n != 0 {
		if d.i >= len(d.b) {
			return errShort
		}
		if d.b[d.i] != 0 {
			return errors.New("dbus: padding is not zero")
		}
		d.i++
	}
	return nil
}

func (d *decoder) take(n int) ([]byte, error) {
	if n < 0 || d.i+n > len(d.b) {
		return nil, errShort
	}
	out := d.b[d.i : d.i+n]
	d.i += n
	return out, nil
}

func (d *decoder) u32() (uint32, error) {
	if err := d.pad(4); err != nil {
		return 0, err
	}
	b, err := d.take(4)
	if err != nil {
		return 0, err
	}
	return d.order.Uint32(b), nil
}

func (d *decoder) str() (string, error) {
	n, err := d.u32()
	if err != nil {
		return "", err
	}
	b, err := d.take(int(n) + 1)
	if err != nil {
		return "", err
	}
	if b[n] != 0 {
		return "", errors.New("dbus: string without its end")
	}
	if d.dry {
		return "", nil
	}
	return string(b[:n]), nil
}

func (d *decoder) sig() (string, error) {
	b, err := d.take(1)
	if err != nil {
		return "", err
	}
	s, err := d.take(int(b[0]) + 1)
	if err != nil {
		return "", err
	}
	if s[b[0]] != 0 {
		return "", errors.New("dbus: signature without its end")
	}
	if string(s[:b[0]]) != d.last {
		d.last = string(s[:b[0]])
	}
	return d.last, nil
}

func (d *decoder) value(t string, depth int) (any, error) {
	if depth > maxDepth {
		return nil, errors.New("dbus: too deep")
	}
	if d.n++; d.n > d.max {
		return nil, errTooMany
	}
	switch t[0] {
	case 'y':
		b, err := d.take(1)
		if err != nil {
			return nil, err
		}
		return b[0], nil
	case 'b':
		v, err := d.u32()
		if err != nil {
			return nil, err
		}
		if v > 1 {
			return nil, errors.New("dbus: bad boolean")
		}
		return v == 1, nil
	case 'n', 'q':
		if err := d.pad(2); err != nil {
			return nil, err
		}
		b, err := d.take(2)
		if err != nil || d.dry {
			return nil, err
		}
		if t[0] == 'n' {
			return int16(d.order.Uint16(b)), nil
		}
		return d.order.Uint16(b), nil
	case 'i', 'u', 'h':
		v, err := d.u32()
		if err != nil || d.dry {
			return nil, err
		}
		if t[0] == 'i' {
			return int32(v), nil
		}
		return v, nil
	case 'x', 't', 'd':
		if err := d.pad(8); err != nil {
			return nil, err
		}
		b, err := d.take(8)
		if err != nil || d.dry {
			return nil, err
		}
		v := d.order.Uint64(b)
		switch t[0] {
		case 'x':
			return int64(v), nil
		case 'd':
			return math.Float64frombits(v), nil
		}
		return v, nil
	case 's':
		s, err := d.str()
		if err != nil || d.dry {
			return nil, err
		}
		return s, nil
	case 'o':
		s, err := d.str()
		if err != nil || d.dry {
			return nil, err
		}
		if !validPath(s) {
			return nil, errors.New("dbus: bad object path")
		}
		return objPath(s), nil
	case 'g':
		s, err := d.sig()
		if err != nil || d.dry {
			return nil, err
		}
		return signature(s), nil
	case 'v':
		s, err := d.sig()
		if err != nil {
			return nil, err
		}
		one, rest, err := nextType(s)
		if err != nil || rest != "" {
			return nil, errors.New("dbus: a variant holds one type")
		}
		v, err := d.value(one, depth+1)
		if err != nil || d.dry {
			return nil, err
		}
		return variant{one, v}, nil
	case 'a':
		n, err := d.u32()
		if err != nil {
			return nil, err
		}
		elem := t[1:]
		if err := d.pad(align(elem[0])); err != nil {
			return nil, err
		}
		end := d.i + int(n)
		if n > 1<<26 || end > len(d.b) {
			return nil, errShort
		}
		if elem == "y" {
			b, _ := d.take(int(n))
			if d.dry {
				return nil, nil
			}
			return append([]byte{}, b...), nil
		}
		if elem[0] == '{' {
			kv, err := types(elem[1 : len(elem)-1])
			if err != nil || len(kv) != 2 {
				return nil, errors.New("dbus: bad dict type")
			}
			out := dict{}
			for d.i < end {
				if err := d.pad(8); err != nil {
					return nil, err
				}
				k, err := d.value(kv[0], depth+1)
				if err != nil {
					return nil, err
				}
				v, err := d.value(kv[1], depth+1)
				if err != nil {
					return nil, err
				}
				if !d.dry {
					out = append(out, [2]any{k, v})
				}
			}
			if d.i != end {
				return nil, errors.New("dbus: array length is wrong")
			}
			if d.dry {
				return nil, nil
			}
			return out, nil
		}
		out := []any{}
		for d.i < end {
			v, err := d.value(elem, depth+1)
			if err != nil {
				return nil, err
			}
			if !d.dry {
				out = append(out, v)
			}
		}
		if d.i != end {
			return nil, errors.New("dbus: array length is wrong")
		}
		if d.dry {
			return nil, nil
		}
		return out, nil
	case '(':
		fs, err := types(t[1 : len(t)-1])
		if err != nil {
			return nil, err
		}
		if err := d.pad(8); err != nil {
			return nil, err
		}
		var out []any
		if !d.dry {
			out = make([]any, 0, len(fs))
		}
		for _, f := range fs {
			v, err := d.value(f, depth+1)
			if err != nil {
				return nil, err
			}
			if !d.dry {
				out = append(out, v)
			}
		}
		if d.dry {
			return nil, nil
		}
		return out, nil
	}
	return nil, fmt.Errorf("dbus: unknown type %q", t[0])
}

// readMessage reads one message. One larger than maxMessage, or with more than maxValues values, it reads to
// its end and leaves out (an error that wraps errSkipped); after that the stream is at the next message.
func readMessage(r io.Reader) (*message, error) {
	var fixed [16]byte
	if _, err := io.ReadFull(r, fixed[:]); err != nil {
		return nil, err
	}
	var order binary.ByteOrder
	switch fixed[0] {
	case 'l':
		order = binary.LittleEndian
	case 'B':
		order = binary.BigEndian
	default:
		return nil, errors.New("dbus: unknown byte order")
	}
	if fixed[3] != 1 {
		return nil, errors.New("dbus: unknown protocol version")
	}
	bodyLen, fieldsLen := order.Uint32(fixed[4:]), order.Uint32(fixed[12:])
	if bodyLen > maxSpec || fieldsLen > maxSpec {
		return nil, errors.New("dbus: message longer than the specification allows")
	}
	headLen := 16 + int(fieldsLen)
	headPad := (8 - headLen%8) % 8
	total := headLen + headPad + int(bodyLen)
	if total > maxSpec {
		return nil, errors.New("dbus: message longer than the specification allows")
	}
	if total > maxMessage {
		if _, err := io.CopyN(io.Discard, r, int64(total-16)); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("%w: %d bytes, more than %d", errSkipped, total, maxMessage)
	}
	buf := make([]byte, total)
	copy(buf, fixed[:])
	if _, err := io.ReadFull(r, buf[16:]); err != nil {
		return nil, err
	}
	m := &message{typ: buf[1], flags: buf[2], serial: order.Uint32(buf[8:])}
	d := &decoder{b: buf[:headLen], i: 12, order: order, max: maxValues(m.typ)}
	fv, err := d.decode([]string{"a(yv)"})
	if err != nil {
		return nil, err
	}
	for _, f := range fv[0].([]any) {
		st := f.([]any)
		code, v := st[0].(byte), st[1].(variant)
		ok := true
		switch code {
		case 1:
			m.path, ok = v.v.(objPath)
		case 2:
			m.iface, ok = v.v.(string)
		case 3:
			m.member, ok = v.v.(string)
		case 4:
			m.errName, ok = v.v.(string)
		case 5:
			m.replySerial, ok = v.v.(uint32)
		case 6:
			m.dest, ok = v.v.(string)
		case 7:
			m.sender, ok = v.v.(string)
		case 8:
			var s signature
			s, ok = v.v.(signature)
			m.sig = string(s)
		}
		if !ok {
			return nil, errors.New("dbus: a header field has the wrong type")
		}
	}
	if m.sig != "" {
		ts, err := types(m.sig)
		if err != nil {
			return nil, err
		}
		bd := &decoder{b: buf[headLen+headPad:], order: order, n: d.n, max: d.max}
		if m.body, err = bd.decode(ts); err != nil {
			return nil, err
		}
		if bd.i != len(bd.b) {
			return nil, errors.New("dbus: body is longer than its signature")
		}
	}
	return m, nil
}

// ---- The connection ----

// busError is an error reply of the bus or of the called service.
type busError struct {
	Name string
	Text string
}

func (e *busError) Error() string { return e.Name + ": " + e.Text }

// bus is one connection to the message bus. One goroutine reads; its replies go to the waiting calls, every
// other message to handle (which must not block: it runs on the reading goroutine).
type bus struct {
	c      net.Conn
	wmu    sync.Mutex
	mu     sync.Mutex
	serial uint32
	calls  map[uint32]chan *message
	handle func(*message)
	done   chan struct{}
	err    error
	name   string
}

// systemBus is the system bus's socket; tests replace dialBus.
const systemBus = "/run/dbus/system_bus_socket"

var dialBus = func(ctx context.Context) (net.Conn, error) {
	var d net.Dialer
	return d.DialContext(ctx, "unix", systemBus)
}

var uid = os.Getuid

// openBus connects, authenticates as this process's user and says hello. handle gets every message that is no
// reply (signals, calls to this program's objects); it may be nil until the first match or object exists.
func openBus(ctx context.Context, handle func(*message)) (*bus, error) {
	c, err := dialBus(ctx)
	if err != nil {
		return nil, err
	}
	if dl, ok := ctx.Deadline(); ok {
		c.SetDeadline(dl)
	} else {
		c.SetDeadline(time.Now().Add(10 * time.Second))
	}
	br := bufio.NewReaderSize(c, 4096)
	id := hex.EncodeToString([]byte(strconv.Itoa(uid())))
	if _, err := c.Write([]byte("\x00AUTH EXTERNAL " + id + "\r\n")); err != nil {
		c.Close()
		return nil, err
	}
	line, err := readLine(br)
	if err != nil || !strings.HasPrefix(line, "OK ") {
		c.Close()
		return nil, fmt.Errorf("dbus: the bus did not take this program (%q)", clip(line, 60))
	}
	if _, err := c.Write([]byte("BEGIN\r\n")); err != nil {
		c.Close()
		return nil, err
	}
	c.SetDeadline(time.Time{})
	b := &bus{c: c, calls: map[uint32]chan *message{}, handle: handle, done: make(chan struct{})}
	go b.read(br)
	r, err := b.call(ctx, "org.freedesktop.DBus", "/org/freedesktop/DBus", "org.freedesktop.DBus", "Hello", "")
	if err != nil {
		b.close()
		return nil, err
	}
	if len(r.body) == 1 {
		b.name, _ = r.body[0].(string)
	}
	return b, nil
}

func readLine(br *bufio.Reader) (string, error) {
	var sb strings.Builder
	for sb.Len() < 512 {
		c, err := br.ReadByte()
		if err != nil {
			return sb.String(), err
		}
		if c == '\n' {
			return strings.TrimSuffix(sb.String(), "\r"), nil
		}
		sb.WriteByte(c)
	}
	return sb.String(), errors.New("dbus: line too long")
}

func clip(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func (b *bus) read(br *bufio.Reader) {
	var err error
	for {
		var m *message
		m, err = readMessage(br)
		if errors.Is(err, errSkipped) {
			continue // read to its end: the next message follows (S-8)
		}
		if err != nil {
			break
		}
		if m.typ == mReturn || m.typ == mError {
			b.mu.Lock()
			ch := b.calls[m.replySerial]
			delete(b.calls, m.replySerial)
			b.mu.Unlock()
			if ch != nil {
				ch <- m
			}
			continue
		}
		b.mu.Lock()
		h := b.handle
		b.mu.Unlock()
		if h != nil {
			h(m)
		} else if m.typ == mCall {
			b.replyError(m, "org.freedesktop.DBus.Error.UnknownObject", "no such object")
		}
	}
	b.mu.Lock()
	if b.err == nil {
		b.err = err
	}
	b.mu.Unlock()
	close(b.done)
	b.c.Close()
}

func (b *bus) setHandler(h func(*message)) {
	b.mu.Lock()
	b.handle = h
	b.mu.Unlock()
}

func (b *bus) send(m *message) error {
	b.wmu.Lock()
	defer b.wmu.Unlock()
	if m.serial == 0 {
		b.mu.Lock()
		b.serial++
		m.serial = b.serial
		b.mu.Unlock()
	}
	raw, err := m.marshal()
	if err != nil {
		return err
	}
	b.c.SetWriteDeadline(time.Now().Add(5 * time.Second))
	_, err = b.c.Write(raw)
	return err
}

// call sends a method call and waits for its reply, the end of ctx, or the end of the connection.
func (b *bus) call(ctx context.Context, dest string, path objPath, iface, member, sig string, args ...any) (*message, error) {
	ch := make(chan *message, 1)
	m := &message{typ: mCall, path: path, iface: iface, member: member, dest: dest, sig: sig, body: args}
	b.wmu.Lock()
	b.mu.Lock()
	b.serial++
	m.serial = b.serial
	b.calls[m.serial] = ch
	b.mu.Unlock()
	b.wmu.Unlock()
	if err := b.send(m); err != nil {
		b.forget(m.serial)
		return nil, err
	}
	select {
	case r := <-ch:
		if r.typ == mError {
			text := ""
			if len(r.body) > 0 {
				text, _ = r.body[0].(string)
			}
			return nil, &busError{r.errName, clip(text, 200)}
		}
		return r, nil
	case <-ctx.Done():
		b.forget(m.serial)
		return nil, ctx.Err()
	case <-b.done:
		return nil, errors.New("dbus: the connection ended")
	}
}

func (b *bus) forget(serial uint32) {
	b.mu.Lock()
	delete(b.calls, serial)
	b.mu.Unlock()
}

// reply answers a call to one of this program's objects.
func (b *bus) reply(to *message, sig string, args ...any) error {
	if to.flags&1 != 0 { // NO_REPLY_EXPECTED
		return nil
	}
	return b.send(&message{typ: mReturn, replySerial: to.serial, dest: to.sender, sig: sig, body: args})
}

func (b *bus) replyError(to *message, name, text string) error {
	if to.flags&1 != 0 {
		return nil
	}
	return b.send(&message{typ: mError, replySerial: to.serial, dest: to.sender, errName: name, sig: "s", body: []any{text}})
}

func (b *bus) close() {
	b.c.Close()
	<-b.done
}

// Done is closed when the connection has ended.
func (b *bus) closed() <-chan struct{} { return b.done }

// ---- Reading decoded values ----

// props reads an a{sv} as a map; other keys or value kinds are left out.
func props(v any) map[string]variant {
	out := map[string]variant{}
	d, _ := v.(dict)
	for _, p := range d {
		k, ok1 := p[0].(string)
		val, ok2 := p[1].(variant)
		if ok1 && ok2 {
			out[k] = val
		}
	}
	return out
}
