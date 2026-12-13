package nearby

import (
	"bufio"
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// The program never switches Bluetooth, never makes the tablet discoverable and never pairs (docs/nearby.md,
// "Calls to the radio service"). These tests put a stand-in system bus behind dialBus that records every call
// the program makes and every property it would write, and drive each use of the bus: the check, an advert
// with its stop (also the second try without the interval), and a search that hears two tablets. Only the
// calls the page lists may come, and no property is ever written.

// fakeBus is the stand-in of the system bus with the radio service behind it.
type fakeBus struct {
	t       *testing.T
	mu      sync.Mutex
	calls   []string // "interface.member" of every call the program made
	writes  []string // every Properties.Set, with its interface and name
	powered bool
	noRadio bool
	refuse  int                // RegisterAdvertisement calls to refuse (an older service)
	advert  map[string]variant // the advert's properties as the program gave them
	found   chan struct{}      // closed when the program asked a device of the search
	devices []func(*fakeConn)  // signals a search gets after StartDiscovery
	silent  bool               // a device's properties have no signal strength
}

type fakeConn struct {
	f       *fakeBus
	c       net.Conn
	wmu     sync.Mutex
	serial  uint32
	pending map[uint32]chan *message
	pmu     sync.Mutex
}

// streamPair: a connected pair of stream sockets of the kernel, as the bus's socket is.
func streamPair() (net.Conn, net.Conn, error) {
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, nil, err
	}
	var out [2]net.Conn
	for i, fd := range fds {
		f := os.NewFile(uintptr(fd), "bus")
		c, err := net.FileConn(f)
		f.Close()
		if err != nil {
			return nil, nil, err
		}
		out[i] = c
	}
	return out[0], out[1], nil
}

func newFakeBus(t *testing.T) *fakeBus {
	f := &fakeBus{t: t, powered: true, found: make(chan struct{})}
	old := dialBus
	dialBus = func(ctx context.Context) (net.Conn, error) {
		mine, theirs, err := streamPair()
		if err != nil {
			return nil, err
		}
		fc := &fakeConn{f: f, c: theirs, pending: map[uint32]chan *message{}}
		go fc.serve()
		return mine, nil
	}
	t.Cleanup(func() { dialBus = old })
	return f
}

func (fc *fakeConn) send(m *message) {
	fc.wmu.Lock()
	defer fc.wmu.Unlock()
	fc.serial++
	m.serial = fc.serial
	if m.sender == "" {
		m.sender = fakeService // as the bus does, it names the sender: here the radio service
	}
	raw, err := m.marshal()
	if err != nil {
		fc.f.t.Errorf("fake bus: %v", err)
		return
	}
	fc.c.Write(raw)
}

func (fc *fakeConn) reply(to *message, sig string, args ...any) {
	fc.send(&message{typ: mReturn, replySerial: to.serial, sig: sig, body: args})
}

func (fc *fakeConn) fail(to *message, name string) {
	fc.send(&message{typ: mError, replySerial: to.serial, errName: name, sig: "s", body: []any{"no"}})
}

// ask calls an object of the program, as the radio service calls the advert, and waits for the answer.
func (fc *fakeConn) ask(path objPath, iface, member, sig string, args ...any) *message {
	ch := make(chan *message, 1)
	fc.wmu.Lock()
	fc.serial++
	m := &message{typ: mCall, serial: fc.serial, path: path, iface: iface, member: member, sig: sig, body: args}
	fc.pmu.Lock()
	fc.pending[m.serial] = ch
	fc.pmu.Unlock()
	raw, _ := m.marshal()
	fc.c.Write(raw)
	fc.wmu.Unlock()
	select {
	case r := <-ch:
		return r
	case <-time.After(20 * time.Second): // a guard: alone the answer comes at once
		return nil
	}
}

func (fc *fakeConn) serve() {
	defer fc.c.Close()
	br := bufio.NewReader(fc.c)
	if b, err := br.ReadByte(); err != nil || b != 0 {
		return
	}
	if l, err := br.ReadString('\n'); err != nil || !strings.HasPrefix(l, "AUTH EXTERNAL ") {
		return
	}
	fc.c.Write([]byte("OK 0123456789abcdef0123456789abcdef\r\n"))
	if l, err := br.ReadString('\n'); err != nil || l != "BEGIN\r\n" {
		return
	}
	for {
		m, err := readMessage(br)
		if err != nil {
			return
		}
		if m.typ == mReturn || m.typ == mError {
			fc.pmu.Lock()
			ch := fc.pending[m.replySerial]
			fc.pmu.Unlock()
			if ch != nil {
				ch <- m
			}
			continue
		}
		if m.typ != mCall {
			continue
		}
		go fc.answer(m)
	}
}

const fakeAdapter = objPath("/org/bluez/hci0")

// fakeService is the radio service's unique name on the fake bus.
const fakeService = ":1.7"

func (fc *fakeConn) answer(m *message) {
	f := fc.f
	f.mu.Lock()
	f.calls = append(f.calls, m.iface+"."+m.member)
	if m.iface == ifProps && m.member == "Set" {
		w := m.member
		for _, a := range m.body {
			if s, ok := a.(string); ok {
				w += " " + s
			}
		}
		f.writes = append(f.writes, w)
	}
	powered, noRadio := f.powered, f.noRadio
	f.mu.Unlock()
	switch m.iface + "." + m.member {
	case "org.freedesktop.DBus.Hello":
		fc.reply(m, "s", ":1.42")
	case "org.freedesktop.DBus.AddMatch":
		fc.reply(m, "")
	case ifObjects + ".GetManagedObjects":
		if noRadio {
			fc.reply(m, "a{oa{sa{sv}}}", dict{})
			return
		}
		fc.reply(m, "a{oa{sa{sv}}}", dict{{fakeAdapter, dict{
			{ifAdapter, dict{{"Powered", variant{"b", powered}}, {"Discoverable", variant{"b", false}}}},
			{ifAdvManager, dict{{"ActiveInstances", variant{"y", byte(0)}}}},
		}}})
	case ifAdvManager + ".RegisterAdvertisement":
		f.mu.Lock()
		refuse := f.refuse > 0
		if refuse {
			f.refuse--
		}
		f.mu.Unlock()
		// The service reads the advert's properties before it answers.
		r := fc.ask(advertPath, ifProps, "GetAll", "s", ifAdvert)
		if r == nil || r.typ != mReturn || len(r.body) != 1 {
			fc.fail(m, "org.bluez.Error.InvalidArguments")
			return
		}
		f.mu.Lock()
		f.advert = props(r.body[0])
		f.mu.Unlock()
		if refuse {
			fc.fail(m, "org.bluez.Error.InvalidArguments")
			return
		}
		fc.reply(m, "")
	case ifAdvManager + ".UnregisterAdvertisement", ifAdapter + ".SetDiscoveryFilter", ifAdapter + ".StopDiscovery":
		fc.reply(m, "")
	case ifAdapter + ".StartDiscovery":
		fc.reply(m, "")
		f.mu.Lock()
		devs := f.devices
		f.mu.Unlock()
		for _, d := range devs {
			d(fc)
		}
	case ifProps + ".GetAll":
		if strings.HasPrefix(string(m.path), string(fakeAdapter)+"/dev_") {
			f.mu.Lock()
			silent := f.silent
			f.mu.Unlock()
			all := deviceProps("02:00:00:00:00:0A", 2)
			if silent {
				all = withoutRSSI(all)
			}
			fc.reply(m, "a{sv}", all)
			select {
			case <-f.found:
			default:
				close(f.found)
			}
			return
		}
		fc.fail(m, "org.freedesktop.DBus.Error.UnknownObject")
	default:
		fc.fail(m, "org.freedesktop.DBus.Error.UnknownMethod")
	}
}

func deviceProps(addr string, tag byte) dict {
	return dict{
		{"Address", variant{"s", addr}},
		{"AddressType", variant{"s", "random"}},
		{"RSSI", variant{"n", int16(-48)}},
		{"ServiceData", variant{"a{sv}", dict{{ServiceUUID, variant{"ay", beacon(Version, Tag{tag, 0, 0, 0})}}}}},
	}
}

func withoutRSSI(all dict) dict {
	var out dict
	for _, kv := range all {
		if kv[0] != "RSSI" {
			out = append(out, kv)
		}
	}
	return out
}

// allowedCalls reads the table of docs/nearby.md between its two marks: the calls the program may make.
func allowedCalls(t *testing.T) map[string]bool {
	t.Helper()
	b, err := os.ReadFile("../../docs/nearby.md")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	i, j := strings.Index(s, "<!-- radio-calls -->"), strings.Index(s, "<!-- /radio-calls -->")
	if i < 0 || j < i {
		t.Fatal("docs/nearby.md has no table of the calls to the radio service")
	}
	out := map[string]bool{}
	for _, m := range regexp.MustCompile("(?m)^\\| `([A-Za-z0-9.]+)` \\|").FindAllStringSubmatch(s[i:j], -1) {
		out[m[1]] = true
	}
	if len(out) == 0 {
		t.Fatal("the table of calls is empty")
	}
	return out
}

func TestRadioServiceCalls(t *testing.T) {
	f := newFakeBus(t)
	z := &BlueZ{AdvertMs: 100}
	ctx := context.Background()

	if err := z.Check(ctx); err != nil {
		t.Fatalf("Check with Bluetooth on: %v", err)
	}
	f.mu.Lock()
	f.powered = false
	f.mu.Unlock()
	if err := z.Check(ctx); !errors.Is(err, ErrRadioOff) {
		t.Fatalf("Check with Bluetooth off: %v", err)
	}
	if _, err := z.Advertise(ctx, beacon(Version, Tag{1})); !errors.Is(err, ErrRadioOff) {
		t.Fatalf("an advert with Bluetooth off: %v", err)
	}
	if err := z.Search(ctx, func(Peer) {}); !errors.Is(err, ErrRadioOff) {
		t.Fatalf("a search with Bluetooth off: %v", err)
	}
	f.mu.Lock()
	f.powered, f.noRadio = true, true
	f.mu.Unlock()
	if err := z.Check(ctx); !errors.Is(err, ErrNoRadio) {
		t.Fatalf("Check without an adapter: %v", err)
	}
	f.mu.Lock()
	f.noRadio = false
	f.refuse = 1 // an older service that does not know the interval: the second try goes without it
	f.mu.Unlock()
	stop, err := z.Advertise(ctx, beacon(Version, Tag{7, 7, 7, 7}))
	if err != nil {
		t.Fatalf("Advertise: %v", err)
	}
	f.mu.Lock()
	sd := props(f.advert["ServiceData"].v)[ServiceUUID]
	_, interval := f.advert["MinInterval"]
	f.mu.Unlock()
	if raw, _ := sd.v.([]byte); string(raw) != string(beacon(Version, Tag{7, 7, 7, 7})) || interval {
		t.Fatalf("the advert the service read: %+v", f.advert)
	}
	stop()

	// A search that hears one tablet in a new device's signal and one whose signal has only its strength.
	f.mu.Lock()
	f.devices = []func(*fakeConn){
		func(fc *fakeConn) {
			fc.send(&message{typ: mSignal, path: "/org/bluez", iface: ifObjects, member: "InterfacesAdded",
				sig: "oa{sa{sv}}", body: []any{fakeAdapter + "/dev_02_00_00_00_00_09",
					dict{{ifDevice, deviceProps("02:00:00:00:00:09", 1)}}}})
		},
		func(fc *fakeConn) {
			fc.send(&message{typ: mSignal, path: fakeAdapter + "/dev_02_00_00_00_00_0A", iface: ifProps,
				member: "PropertiesChanged", sig: "sa{sv}as",
				body: []any{ifDevice, dict{{"RSSI", variant{"n", int16(-60)}}}, []string{}}})
		},
	}
	f.mu.Unlock()
	sctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	var mu sync.Mutex
	heard := map[Tag]bool{}
	err = z.Search(sctx, func(p Peer) {
		mu.Lock()
		heard[p.Tag] = true
		if len(heard) == 2 {
			cancel()
		}
		mu.Unlock()
	})
	cancel()
	if err != nil || len(heard) != 2 {
		t.Fatalf("the search: %v, heard %d of 2", err, len(heard))
	}
	// StopDiscovery is answered after the search returns: wait for the call, not a fixed time.
	waitFor(t, "the search's StopDiscovery", func() bool {
		f.mu.Lock()
		defer f.mu.Unlock()
		for _, c := range f.calls {
			if c == ifAdapter+".StopDiscovery" {
				return true
			}
		}
		return false
	})

	allowed := allowedCalls(t)
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.writes) > 0 {
		t.Errorf("the program wrote properties of the radio service: %v", f.writes)
	}
	seen := map[string]bool{}
	for _, c := range f.calls {
		seen[c] = true
		if !allowed[c] {
			t.Errorf("a call docs/nearby.md does not list: %s", c)
		}
	}
	for c := range allowed {
		if !seen[c] {
			t.Errorf("docs/nearby.md lists %s, but no use of the bus made it", c)
		}
	}
}

// Every call in the code is one the page lists, also on paths the test above does not take: each b.call names
// its method as a literal, and the method is in the table.
func TestRadioServiceCallsInTheCode(t *testing.T) {
	allowed := allowedCalls(t)
	members := map[string]bool{}
	for c := range allowed {
		members[c[strings.LastIndex(c, ".")+1:]] = true
	}
	files, _ := filepath.Glob("*.go")
	call := regexp.MustCompile(`\.call\(`)
	named := regexp.MustCompile(`\.call\([^,]+,[^,]+,[^,]+,[^,]+, "(\w+)"`)
	n := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(b), "\n") {
			if !call.MatchString(line) || strings.HasPrefix(strings.TrimSpace(line), "//") || strings.Contains(line, "func (b *bus) call(") {
				continue
			}
			m := named.FindStringSubmatch(line)
			if m == nil {
				t.Errorf("%s: a call whose method is not a literal: %s", name, strings.TrimSpace(line))
				continue
			}
			n++
			if !members[m[1]] {
				t.Errorf("%s: a call docs/nearby.md does not list: %s", name, m[1])
			}
		}
		for _, w := range []string{`"Set"`, `"Pair"`, `"Discoverable"`, `"Pairable"`, `"Alias"`} {
			if strings.Contains(string(b), w) {
				t.Errorf("%s names %s", name, w)
			}
		}
	}
	if n < 8 {
		t.Fatalf("only %d calls found in the code: the scan is broken", n)
	}
}

// S-6: an advert heard without its signal strength reads as -127 and goes after one heard at -40.
func TestMissingRSSIGoesLast(t *testing.T) {
	f := newFakeBus(t)
	z := &BlueZ{AdvertMs: 100}
	noSignal := withoutRSSI(deviceProps("02:00:00:00:00:0B", 3))
	f.mu.Lock()
	f.silent = true
	f.devices = []func(*fakeConn){func(fc *fakeConn) {
		fc.send(&message{typ: mSignal, path: "/org/bluez", iface: ifObjects, member: "InterfacesAdded",
			sig: "oa{sa{sv}}", body: []any{fakeAdapter + "/dev_02_00_00_00_00_0B", dict{{ifDevice, noSignal}}}})
	}}
	f.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	var heard []Peer
	err := z.Search(ctx, func(p Peer) { heard = append(heard, p); cancel() })
	cancel()
	if err != nil || len(heard) == 0 {
		t.Fatalf("the search: %v, heard %d", err, len(heard))
	}
	if heard[0].RSSI != -127 {
		t.Fatalf("an advert without its signal strength reads %d", heard[0].RSSI)
	}
	if r := rssiOf(variant{"s", "x"}); r != -127 {
		t.Fatalf("an odd signal strength reads %d", r)
	}

	near := Addr{B: [6]byte{1}}
	j := NewJoiner(fixedRadio{{Addr: heard[0].Addr, Version: Version, RSSI: heard[0].RSSI}, {Addr: near, Version: Version, RSSI: -40}})
	j.Settle = 10 * time.Millisecond
	peers, _, err := j.find(context.Background(), nil, nil)
	if err != nil || len(peers) != 2 {
		t.Fatalf("find: %v, %d peers", err, len(peers))
	}
	if peers[0].Addr != near {
		t.Fatalf("the order: %+v", peers)
	}
}

// fixedRadio hears the same adverts again and again.
type fixedRadio []Peer

func (fixedRadio) Check(context.Context) error { return nil }
func (fixedRadio) Advertise(context.Context, []byte) (func(), error) {
	return nil, errors.New("fixedRadio: no advert")
}
func (f fixedRadio) Search(ctx context.Context, found func(Peer)) error {
	for {
		for _, p := range f {
			found(p)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(5 * time.Millisecond):
		}
	}
}
func (fixedRadio) Listen() (net.Listener, error) { return nil, errors.New("fixedRadio: no listener") }
func (fixedRadio) Dial(context.Context, Addr) (net.Conn, error) {
	return nil, errors.New("fixedRadio: no channel")
}
