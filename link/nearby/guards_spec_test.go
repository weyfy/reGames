package nearby

// Check review X, M-2: each of the four guards of the key exchange has its own test, in the form of the review's
// probes. Fresh shares each run; a refusal ends a session only with its proof; the tag in the identities; the kind
// in the AAD. The last three talk to a host written from RFC 9382 in this file, not to serverHandshake, so a guard
// broken on both sides at once still shows.

import (
	"bufio"
	"bytes"
	"crypto/elliptic"
	"crypto/rand"
	"errors"
	"net"
	"testing"
	"time"
)

// rfcIDs and rfcAAD are the names and the AAD as docs/nearby.md writes them: A is "guest" and the tag, B is "host"
// and the tag; the AAD is the magic, the version and the kind.
func rfcIDs(tag Tag) (idA, idB []byte) {
	return append([]byte("guest"), tag[:]...), append([]byte("host"), tag[:]...)
}

func rfcAAD(kind byte) []byte { return append([]byte(magic), Version, kind) }

// rfcHost is a host's side of one run from RFC 9382: pB = y·G + w·N, K = y·(pA − w·M), TT with idA and idB, the key
// schedule with aad. Since review Z (N-3) every step comes from the spec* functions of guards_rfcvector_test.go,
// none from spake2.go; only the frames and the record layer are the code's. It reads the guest's cA, sends answer(keys), and on an answer "ok" to a right cA it sends a
// ticket with first byte 7. It tells whether the guest's cA was the one of its own schedule.
func rfcHost(c net.Conn, kind byte, secret, idA, idB, aad []byte, answer func(s specKeys) []byte) (cAok bool, err error) {
	r := bufio.NewReader(c)
	gh, err := readFrame(r, 64, make([]byte, 64))
	if err != nil || len(gh) != helloLen {
		return false, errors.New("no guest hello")
	}
	gh = append([]byte{}, gh...)
	ax, ay := elliptic.UnmarshalCompressed(specCurve, gh[len(gh)-33:])
	if ax == nil {
		return false, errors.New("pA does not parse")
	}
	pA := elliptic.Marshal(specCurve, ax, ay)
	w := specW(kind, secret)
	y, err := rand.Int(rand.Reader, specCurve.Params().N)
	if err != nil {
		return false, err
	}
	pB := specShare(w, y, specN)
	hh := append([]byte{'G', 'P', 'N', '1', 2, 0}, specCompress(pB)...)
	if err := writeFrame(c, hh); err != nil {
		return false, err
	}
	s := specSchedule(specTT(idA, idB, pA, pB, specK(w, y, pA, specM), w), aad)
	cA, err := readFrame(r, 64, make([]byte, 64))
	if err != nil {
		return false, err
	}
	cAok = bytes.Equal(cA, s.cA)
	ans := answer(s)
	if err := writeFrame(c, ans); err != nil {
		return cAok, err
	}
	if cAok && ans[0] == statusOK {
		g2h, h2g := specRecordKeys(s.ke, gh, hh)
		var tk Ticket
		tk[0] = 7
		if _, err := newConn(c, r, g2h, h2g).Write(tk[:]); err != nil {
			return cAok, err
		}
	}
	return cAok, nil
}

// okAnswer: the host's "ok" with its cB.
func okAnswer(s specKeys) []byte { return append([]byte{statusOK}, s.cB...) }

// guestAgainst runs clientHandshake (tag, kind, secret) against rfcHost (kind, hostSecret, ids, aad, answer).
func guestAgainst(t *testing.T, tag Tag, kind byte, secret, hostSecret, idA, idB, aad []byte, answer func(specKeys) []byte) (cAok bool, tk Ticket, gerr error) {
	t.Helper()
	a, c, err := Pair()
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	defer c.Close()
	a.SetDeadline(time.Now().Add(20 * time.Second))
	c.SetDeadline(time.Now().Add(20 * time.Second))
	type res struct {
		ok  bool
		err error
	}
	got := make(chan res, 1)
	go func() {
		ok, err := rfcHost(c, kind, hostSecret, idA, idB, aad, answer)
		got <- res{ok, err}
	}()
	_, tk, gerr = clientHandshake(a, tag, kind, secret)
	r := <-got
	if r.err != nil {
		t.Errorf("the RFC host: %v", r.err)
	}
	return r.ok, tk, gerr
}

var specTag = Tag{9, 8, 7, 6}

// Guard 1, fresh shares: four runs of the guest and four of the host send eight different hellos (each run draws
// its own x or y). With a fixed scalar the shares repeat, and a recorded run tells the next one's keys.
func TestGuardFreshShares(t *testing.T) {
	seen := map[string]int{}
	gshare := testShare() // one guest hello for all host runs: only the host's y can make its hellos differ
	for i := 0; i < 4; i++ {
		a, c, err := Pair()
		if err != nil {
			t.Fatal(err)
		}
		a.SetDeadline(time.Now().Add(20 * time.Second))
		c.SetDeadline(time.Now().Add(20 * time.Second))
		gh := make(chan []byte, 1)
		go func() {
			b, _ := readFrame(bufio.NewReader(c), 64, make([]byte, 64))
			gh <- append([]byte{}, b...)
			c.Close()
		}()
		clientHandshake(a, specTag, kindCode, []byte(testCode))
		a.Close()
		seen["guest "+string(<-gh)]++

		a2, c2, err := Pair()
		if err != nil {
			t.Fatal(err)
		}
		a2.SetDeadline(time.Now().Add(20 * time.Second))
		c2.SetDeadline(time.Now().Add(20 * time.Second))
		hh := make(chan []byte, 1)
		go func() {
			writeFrame(a2, hello(kindCode, gshare))
			b, _ := readFrame(bufio.NewReader(a2), 64, make([]byte, 64))
			hh <- append([]byte{}, b...)
			a2.Close()
		}()
		serverHandshake(c2, specTag, func(byte) ([]byte, bool) { return []byte(testCode), true },
			func(byte, []byte, bool) hostVerdict { return hostVerdict{} })
		c2.Close()
		seen["host "+string(<-hh)]++
	}
	if len(seen) != 8 {
		t.Fatalf("the shares repeat: %d different hellos of 8 (4 guest, 4 host)", len(seen))
	}
}

// Guard 2, a refusal needs its proof: on a ticket channel "busy" and 32 random bytes from a tablet without the ticket
// end no session; "busy" with HMAC(KcB, "refused" | busy | TT) from the tablet that holds the ticket does.
func TestGuardRefusalNeedsItsProof(t *testing.T) {
	secret := []byte("0123456789abcdef")
	forged := func(specKeys) []byte {
		b := make([]byte, 1+macLen)
		b[0] = statusBusy
		rand.Read(b[1:])
		return b
	}
	idA, idB := rfcIDs(specTag)
	_, _, err := guestAgainst(t, specTag, kindTicket, secret, []byte("fedcba9876543210"), idA, idB, rfcAAD(kindTicket), forged)
	if errors.Is(err, errRefused) || err == nil {
		t.Fatalf("busy and 32 random bytes from a tablet without the ticket: guest %v; want an error that is not the refusal", err)
	}
	proved := func(s specKeys) []byte { return append([]byte{statusBusy}, specRefusal(s)...) }
	if _, _, err := guestAgainst(t, specTag, kindTicket, secret, secret, idA, idB, rfcAAD(kindTicket), proved); !errors.Is(err, errRefused) {
		t.Fatalf("busy with the proof from the tablet that holds the ticket: guest %v; want the refusal", err)
	}
}

// Guard 3, the tag in the identities: against the RFC host whose names are "guest"+tag and "host"+tag, the guest's
// cA is right and it gets in; against names of another tag its cA is wrong and it does not (the tag is used).
func TestGuardIDsCarryTheTag(t *testing.T) {
	for _, kind := range []byte{kindCode, kindTicket} {
		idA, idB := rfcIDs(specTag)
		ok, tk, err := guestAgainst(t, specTag, kind, []byte(testCode), []byte(testCode), idA, idB, rfcAAD(kind), okAnswer)
		if !ok || err != nil || tk[0] != 7 {
			t.Fatalf("kind %d, names with the advert tag: the guest's cA right %v, guest %v, ticket[0] %d; want true, nil, 7", kind, ok, err, tk[0])
		}
		idA, idB = rfcIDs(Tag{1, 2, 3, 4})
		ok, _, err = guestAgainst(t, specTag, kind, []byte(testCode), []byte(testCode), idA, idB, rfcAAD(kind), okAnswer)
		if ok || err == nil {
			t.Fatalf("kind %d, names with another tag: the guest's cA right %v, guest %v; want false and an error", kind, ok, err)
		}
	}
}

// Guard 4, the kind in the AAD: against the RFC host whose AAD is magic | version | kind the guest's cA is right; with
// the AAD of the other kind (and the same w) it is wrong. w alone does not tell the kinds apart here.
func TestGuardAADCarriesTheKind(t *testing.T) {
	idA, idB := rfcIDs(specTag)
	for _, kind := range []byte{kindCode, kindTicket} {
		other := kindTicket
		if kind == kindTicket {
			other = kindCode
		}
		ok, tk, err := guestAgainst(t, specTag, kind, []byte(testCode), []byte(testCode), idA, idB, rfcAAD(kind), okAnswer)
		if !ok || err != nil || tk[0] != 7 {
			t.Fatalf("kind %d, AAD with the kind: the guest's cA right %v, guest %v, ticket[0] %d; want true, nil, 7", kind, ok, err, tk[0])
		}
		ok, _, err = guestAgainst(t, specTag, kind, []byte(testCode), []byte(testCode), idA, idB, rfcAAD(other), okAnswer)
		if ok || err == nil {
			t.Fatalf("kind %d, AAD of kind %d: the guest's cA right %v, guest %v; want false and an error", kind, other, ok, err)
		}
	}
}
