package nearby

// G9c point 7: the bus reader against review S's hostile messages (S-8) and signals of other programs (S-9).

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"runtime"
	"testing"
	"time"
)

// rawMsg builds a message by hand: little endian, the header fields as given (already marshalled), the body;
// bodyLen, when not negative, is the length the message claims.
func rawMsg(typ byte, fields, body []byte, bodyLen int64) []byte {
	b := []byte{'l', typ, 0, 1}
	n := uint32(len(body))
	if bodyLen >= 0 {
		n = uint32(bodyLen)
	}
	b = binary.LittleEndian.AppendUint32(b, n)
	b = binary.LittleEndian.AppendUint32(b, 1)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(fields)))
	b = append(b, fields...)
	for len(b)%8 != 0 {
		b = append(b, 0)
	}
	return append(b, body...)
}

// sigField is header field 8 (the signature) holding s.
func sigField(s string) []byte {
	f := []byte{8, 1, 'g', 0, byte(len(s))}
	f = append(f, s...)
	return append(f, 0)
}

func u32le(v uint32) []byte { return binary.LittleEndian.AppendUint32(nil, v) }

// The reviewer's two messages of 8 MB: two million one-byte variants, two million empty arrays.
func floodAV() []byte {
	n := (8<<20 - 64) / 4
	b := u32le(uint32(4 * n))
	for i := 0; i < n; i++ {
		b = append(b, 1, 'y', 0, 7)
	}
	return rawMsg(mSignal, sigField("av"), b, -1)
}

func floodAAY() []byte {
	n := (8<<20 - 64) / 4
	b := u32le(uint32(4 * n))
	b = append(b, make([]byte, 4*n)...)
	return rawMsg(mSignal, sigField("aay"), b, -1)
}

func allocOf(f func()) uint64 {
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	f()
	runtime.ReadMemStats(&b)
	return b.TotalAlloc - a.TotalAlloc
}

// S-8: a message of more than 1<<20 values is refused, and refusing it takes under 16 MB (the 8 MB it is
// read into, and little more); a message of many but fewer values still reads.
func TestTooManyValues(t *testing.T) {
	for name, raw := range map[string][]byte{"av": floodAV(), "aay": floodAAY()} {
		var err error
		alloc := allocOf(func() { _, err = readMessage(bytes.NewReader(raw)) })
		if !errors.Is(err, errSkipped) {
			t.Errorf("%s of 8 MB: %v", name, err)
		}
		t.Logf("%s of 8 MB: %v, %.1f MB", name, err, float64(alloc)/(1<<20))
		if alloc >= 16<<20 {
			t.Errorf("%s of 8 MB took %.1f MB", name, float64(alloc)/(1<<20))
		}
	}
	// N-4: a signal of 2·30 000 values reads, of 2·40 000 not; a reply of 2·120 000 reads, of 2·140 000 not.
	for _, c := range []struct {
		typ  byte
		n    int
		read bool
	}{{mSignal, 30000, true}, {mSignal, 40000, false}, {mReturn, 120000, true}, {mReturn, 140000, false}} {
		vs := make([]any, c.n)
		for i := range vs {
			vs[i] = variant{"y", byte(i)}
		}
		m := &message{typ: c.typ, serial: 1, path: "/a", iface: "a.b", member: "C", sig: "av", body: []any{vs}}
		if c.typ == mReturn {
			m.path, m.iface, m.member, m.replySerial = "", "", "", 1
		}
		raw, err := m.marshal()
		if err != nil {
			t.Fatal(err)
		}
		got, err := readMessage(bytes.NewReader(raw))
		if c.read && (err != nil || len(got.body) != 1 || len(got.body[0].([]any)) != len(vs)) {
			t.Fatalf("type %d, %d variants: %v", c.typ, c.n, err)
		}
		if !c.read && !errors.Is(err, errSkipped) {
			t.Fatalf("type %d, %d variants: %v, want it skipped", c.typ, c.n, err)
		}
	}
}

// N-4: the most a message just under its bound takes once read (review V measured 63.6, 117.4 and 61.3 MB at
// 1<<20 values): the shapes that cost the most per value, as a signal and as a reply.
func TestUnderBound(t *testing.T) {
	shapes := map[string]func(n int) (string, []byte){
		"av of one-byte variants": func(n int) (string, []byte) {
			k := n/2 - 10
			body := u32le(uint32(4 * k))
			for i := 0; i < k; i++ {
				body = append(body, 1, 'y', 0, 7)
			}
			return "av", body
		},
		"aay of empty arrays": func(n int) (string, []byte) {
			k := n - 10
			body := u32le(uint32(4 * k))
			return "aay", append(body, make([]byte, 4*k)...)
		},
		"a{sv} of one-byte entries": func(n int) (string, []byte) {
			k := n/4 - 10
			body := append(u32le(0), 0, 0, 0, 0)
			start := len(body)
			for i := 0; i < k; i++ {
				for len(body)%8 != 0 {
					body = append(body, 0)
				}
				body = append(body, u32le(1)...)
				body = append(body, 'k', 0, 1, 'y', 0, 9)
			}
			copy(body, u32le(uint32(len(body)-start)))
			return "a{sv}", body
		},
	}
	for name, shape := range shapes {
		for _, typ := range []byte{mSignal, mReturn} {
			sig, body := shape(maxValues(typ))
			raw := rawMsg(typ, sigField(sig), body, int64(len(body)))
			var err error
			a := allocOf(func() { _, err = readMessage(bytes.NewReader(raw)) })
			t.Logf("%-26s type %d (at most %7d values): %4.1f MB message, read %v, %5.1f MB", name, typ, maxValues(typ), float64(len(raw))/1e6, err, float64(a)/1e6)
			if err != nil {
				t.Errorf("%s, type %d: %v", name, typ, err)
			}
			if limit := map[byte]float64{mSignal: 10, mReturn: 40}[typ]; float64(a)/1e6 > limit {
				t.Errorf("%s, type %d took %.1f MB, more than %.0f", name, typ, float64(a)/1e6, limit)
			}
		}
	}
}

// S-8: a message over 8 MB, or over the values, is read past and left out; the next one reads.
func TestOversizedSkipped(t *testing.T) {
	big := rawMsg(mSignal, sigField("ay"), append(u32le(9<<20), make([]byte, 9<<20)...), -1)
	good, err := (&message{typ: mSignal, serial: 2, path: "/a", iface: "a.b", member: "Good", sig: "s", body: []any{"x"}}).marshal()
	if err != nil {
		t.Fatal(err)
	}
	stream := bufio.NewReader(bytes.NewReader(append(append(append(big, floodAV()...), good...), good...)))
	for i, want := range []string{"skip", "skip", "Good", "Good"} {
		m, err := readMessage(stream)
		switch {
		case want == "skip" && !errors.Is(err, errSkipped):
			t.Fatalf("message %d: %v, want it skipped", i, err)
		case want == "Good" && (err != nil || m.member != "Good"):
			t.Fatalf("message %d: %v", i, err)
		}
	}
	if _, err := readMessage(stream); err != io.EOF {
		t.Fatalf("after the stream: %v", err)
	}

	// The connection's reader goes on after them.
	mine, theirs, err := streamPair()
	if err != nil {
		t.Fatal(err)
	}
	defer theirs.Close()
	got := make(chan string, 4)
	b := &bus{c: mine, calls: map[uint32]chan *message{}, done: make(chan struct{}),
		handle: func(m *message) { got <- m.member }}
	go b.read(bufio.NewReader(mine))
	defer b.close()
	go theirs.Write(append(append(big, floodAAY()...), good...))
	select {
	case m := <-got:
		if m != "Good" {
			t.Fatalf("the reader passed on %q", m)
		}
	case <-b.closed():
		t.Fatalf("the connection ended: %v", b.err)
	case <-time.After(10 * time.Second):
		t.Fatal("the message after the skipped ones did not come")
	}
}

// S-9: a signal another program sends to this one (the bus delivers it whatever the match rules say) is not
// taken: only the radio service's own, by the unique name that answered GetManagedObjects.
func TestSignalsOnlyFromTheService(t *testing.T) {
	f := newFakeBus(t)
	z := &BlueZ{}
	f.mu.Lock()
	f.devices = []func(*fakeConn){
		func(fc *fakeConn) {
			fc.send(&message{typ: mSignal, sender: ":1.99", path: "/org/bluez", iface: ifObjects, member: "InterfacesAdded",
				sig: "oa{sa{sv}}", body: []any{fakeAdapter + "/dev_02_00_00_00_00_0C",
					dict{{ifDevice, deviceProps("02:00:00:00:00:0C", 9)}}}})
		},
		func(fc *fakeConn) {
			fc.send(&message{typ: mSignal, path: "/org/bluez", iface: ifObjects, member: "InterfacesAdded",
				sig: "oa{sa{sv}}", body: []any{fakeAdapter + "/dev_02_00_00_00_00_09",
					dict{{ifDevice, deviceProps("02:00:00:00:00:09", 1)}}}})
		},
	}
	f.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	heard := map[byte]bool{}
	err := z.Search(ctx, func(p Peer) {
		heard[p.Tag[0]] = true
		if p.Tag[0] == 1 {
			cancel()
		}
	})
	cancel()
	if err != nil || !heard[1] {
		t.Fatalf("the search: %v, heard %v", err, heard)
	}
	if heard[9] {
		t.Fatal("a signal of another program was taken")
	}
}
