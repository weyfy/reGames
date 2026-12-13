package nearby

// The two guards of the handshake that review S found without a failing test (S-4), for SPAKE2 (pack G9d): the
// two confirmation MACs have their own keys (KcA, KcB), and one record key per direction.

import (
	"bufio"
	"bytes"
	"errors"
	"testing"
	"time"
)

// A host that does not know the code and sends the guest's own cA back as its cB is refused: cA is keyed with
// KcA, cB with KcB. (Sending the guest's own pA back as pB does not help it either: the guest's K would be
// x·(pA − w·N), which it cannot compute.)
func TestReflectedProof(t *testing.T) {
	a, b, err := Pair()
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	defer b.Close()
	a.SetDeadline(time.Now().Add(30 * time.Second)) // guards
	b.SetDeadline(time.Now().Add(30 * time.Second))
	echoed := make(chan error, 1)
	go func() {
		r := bufio.NewReaderSize(b, 4096)
		if _, err := readFrame(r, 64, make([]byte, 64)); err != nil {
			echoed <- err
			return
		}
		y, _ := randomScalar()
		pB := share(secretScalar(kindCode, []byte("000000")), y, pointN)
		if err := writeFrame(b, hello(statusOK, pB.compressed())); err != nil {
			echoed <- err
			return
		}
		cA, err := readFrame(r, 64, make([]byte, 64))
		if err != nil {
			echoed <- err
			return
		}
		echoed <- writeFrame(b, append([]byte{statusOK}, cA...)) // the guest's own MAC, back
	}()
	t0 := time.Now()
	_, _, err = clientHandshake(a, Tag{1, 2, 3, 4}, kindCode, []byte(testCode))
	if e := <-echoed; e != nil {
		t.Fatalf("the reflecting host: %v", e)
	}
	// At once: a guest that waited for more would wait out the 30 s deadline; 20 s tell the two apart on a busy
	// machine too.
	if !errors.Is(err, ErrBroken) || time.Since(t0) > 20*time.Second {
		t.Fatalf("a host that sent the guest's own MAC back: %v after %v, want refused at once", err, time.Since(t0))
	}
}

// Both sides get the same keys; the two confirmation keys differ, and so do the two record keys; the first records
// of both directions differ under the same plain text (both counters start at 0: one key would repeat the nonce).
func TestKeysDiffer(t *testing.T) {
	w := secretScalar(kindCode, []byte(testCode))
	x, _ := randomScalar()
	y, _ := randomScalar()
	pA, pB := share(w, x, pointM), share(w, y, pointN)
	kA, okA := sharedKey(w, x, pB, pointN)
	kB, okB := sharedKey(w, y, pA, pointM)
	if !okA || !okB {
		t.Fatal("no key")
	}
	idA, idB := spakeIDs(Tag{1, 2, 3, 4})
	sg := keySchedule(transcript(idA, idB, pA, pB, kA, w), spakeAAD(kindCode))
	sh := keySchedule(transcript(idA, idB, pA, pB, kB, w), spakeAAD(kindCode))
	if !bytes.Equal(sg.ke, sh.ke) || !bytes.Equal(sg.cA, sh.cA) || !bytes.Equal(sg.cB, sh.cB) {
		t.Fatal("the two sides derived different keys")
	}
	if bytes.Equal(sg.kcA, sg.kcB) || bytes.Equal(sg.cA, sg.cB) {
		t.Fatal("the two confirmation keys are the same")
	}
	gh, hh := hello(kindCode, pA.compressed()), hello(statusOK, pB.compressed())
	g2h, h2g := recordKeys(sg.ke, gh, hh)
	if bytes.Equal(g2h, h2g) {
		t.Fatal("the two record keys are the same")
	}
	a, b, err := Pair()
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	defer b.Close()
	a.SetDeadline(time.Now().Add(5 * time.Second))
	b.SetDeadline(time.Now().Add(5 * time.Second))
	guest := newConn(a, bufio.NewReader(a), h2g, g2h)
	host := newConn(b, bufio.NewReader(b), g2h, h2g)
	msg := []byte("the same plain text in both directions")
	if _, err := guest.Write(msg); err != nil {
		t.Fatal(err)
	}
	if _, err := host.Write(msg); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 2048)
	n, err := b.Read(buf)
	if err != nil {
		t.Fatal(err)
	}
	first := append([]byte{}, buf[:n]...)
	n, err = a.Read(buf)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(first, buf[:n]) {
		t.Fatal("the first records of the two directions are the same")
	}
}
