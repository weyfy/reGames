package nearby

// Point 1 of pack G9d (check review V, C-1): the key exchange is SPAKE2 (RFC 9382). A stranger who talks to a
// guest gets one guess at the code per run, and no offline search over the million codes.

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// rfc9382 holds the test vectors of RFC 9382, appendix B (suite P256-SHA256-HKDF-HMAC, no AAD).
var rfc9382 = []struct{ a, b, w, x, pA, y, pB, k, tt, ke, kcA, kcB, cA, cB string }{
	{a: "server", b: "client",
		w:   "2ee57912099d31560b3a44b1184b9b4866e904c49d12ac5042c97dca461b1a5f",
		x:   "43dd0fd7215bdcb482879fca3220c6a968e66d70b1356cac18bb26c84a78d729",
		pA:  "04a56fa807caaa53a4d28dbb9853b9815c61a411118a6fe516a8798434751470f9010153ac33d0d5f2047ffdb1a3e42c9b4e6be662766e1eeb4116988ede5f912c",
		y:   "dcb60106f276b02606d8ef0a328c02e4b629f84f89786af5befb0bc75b6e66be",
		pB:  "0406557e482bd03097ad0cbaa5df82115460d951e3451962f1eaf4367a420676d09857ccbc522686c83d1852abfa8ed6e4a1155cf8f1543ceca528afb591a1e0b7",
		k:   "0412af7e89717850671913e6b469ace67bd90a4df8ce45c2af19010175e37eed69f75897996d539356e2fa6a406d528501f907e04d97515fbe83db277b715d3325",
		tt:  "06000000000000007365727665720600000000000000636c69656e74410000000000000004a56fa807caaa53a4d28dbb9853b9815c61a411118a6fe516a8798434751470f9010153ac33d0d5f2047ffdb1a3e42c9b4e6be662766e1eeb4116988ede5f912c41000000000000000406557e482bd03097ad0cbaa5df82115460d951e3451962f1eaf4367a420676d09857ccbc522686c83d1852abfa8ed6e4a1155cf8f1543ceca528afb591a1e0b741000000000000000412af7e89717850671913e6b469ace67bd90a4df8ce45c2af19010175e37eed69f75897996d539356e2fa6a406d528501f907e04d97515fbe83db277b715d332520000000000000002ee57912099d31560b3a44b1184b9b4866e904c49d12ac5042c97dca461b1a5f",
		ke:  "0e0672dc86f8e45565d338b0540abe69",
		kcA: "00c12546835755c86d8c0db7851ae86f",
		kcB: "a9fa3406c3b781b93d804485430ca27a",
		cA:  "58ad4aa88e0b60d5061eb6b5dd93e80d9c4f00d127c65b3b35b1b5281fee38f0",
		cB:  "d3e2e547f1ae04f2dbdbf0fc4b79f8ecff2dff314b5d32fe9fcef2fb26dc459b",
	},
	{a: "", b: "client",
		w:   "0548d8729f730589e579b0475a582c1608138ddf7054b73b5381c7e883e2efae",
		x:   "403abbe3b1b4b9ba17e3032849759d723939a27a27b9d921c500edde18ed654b",
		pA:  "04a897b769e681c62ac1c2357319a3d363f610839c4477720d24cbe32f5fd85f44fb92ba966578c1b712be6962498834078262caa5b441ecfa9d4a9485720e918a",
		y:   "903023b6598908936ea7c929bd761af6039577a9c3f9581064187c3049d87065",
		pB:  "04e0f816fd1c35e22065d5556215c097e799390d16661c386e0ecc84593974a61b881a8c82327687d0501862970c64565560cb5671f696048050ca66ca5f8cc7fc",
		k:   "048f83ec9f6e4f87cc6f9dc740bdc2769725f923364f01c84148c049a39a735ebda82eac03e00112fd6a5710682767cff5361f7e819e53d8d3c3a2922e0d837aa6",
		tt:  "00000000000000000600000000000000636c69656e74410000000000000004a897b769e681c62ac1c2357319a3d363f610839c4477720d24cbe32f5fd85f44fb92ba966578c1b712be6962498834078262caa5b441ecfa9d4a9485720e918a410000000000000004e0f816fd1c35e22065d5556215c097e799390d16661c386e0ecc84593974a61b881a8c82327687d0501862970c64565560cb5671f696048050ca66ca5f8cc7fc4100000000000000048f83ec9f6e4f87cc6f9dc740bdc2769725f923364f01c84148c049a39a735ebda82eac03e00112fd6a5710682767cff5361f7e819e53d8d3c3a2922e0d837aa620000000000000000548d8729f730589e579b0475a582c1608138ddf7054b73b5381c7e883e2efae",
		ke:  "642f05c473c2cd79909f9a841e2f30a7",
		kcA: "c6be376fc7cd1301fd0a13adf3e7bffd",
		kcB: "b7243f4ae60440a49b3f8cab3c1fba07",
		cA:  "47d29e6666af1b7dd450d571233085d7a9866e4d49d2645e2df975489521232b",
		cB:  "3313c5cefc361d27fb16847a91c2a73b766ffa90a4839122a9b70a2f6bd1d6df",
	},
	{a: "server", b: "",
		w:   "626e0cdc7b14c9db3e52a0b1b3a768c98e37852d5db30febe0497b14eae8c254",
		x:   "07adb3db6bc623d3399726bfdbfd3d15a58ea776ab8a308b00392621291f9633",
		pA:  "04f88fb71c99bfffaea370966b7eb99cd4be0ff1a7d335caac4211c4afd855e2e15a873b298503ad8ba1d9cbb9a392d2ba309b48bfd7879aefd0f2cea6009763b0",
		y:   "b6a4fc8dbb629d4ba51d6f91ed1532cf87adec98f25dd153a75accafafedec16",
		pB:  "040c269d6be017dccb15182ac6bfcd9e2a14de019dd587eaf4bdfd353f031101e7cca177f8eb362a6e83e7d5e729c0732e1b528879c086f39ba0f31a9661bd34db",
		k:   "0445ee233b8ecb51ebd6e7da3f307e88a1616bae2166121221fdc0dadb986afaf3ec8a988dc9c626fa3b99f58a7ca7c9b844bb3e8dd9554aafc5b53813504c1cbe",
		tt:  "06000000000000007365727665720000000000000000410000000000000004f88fb71c99bfffaea370966b7eb99cd4be0ff1a7d335caac4211c4afd855e2e15a873b298503ad8ba1d9cbb9a392d2ba309b48bfd7879aefd0f2cea6009763b04100000000000000040c269d6be017dccb15182ac6bfcd9e2a14de019dd587eaf4bdfd353f031101e7cca177f8eb362a6e83e7d5e729c0732e1b528879c086f39ba0f31a9661bd34db41000000000000000445ee233b8ecb51ebd6e7da3f307e88a1616bae2166121221fdc0dadb986afaf3ec8a988dc9c626fa3b99f58a7ca7c9b844bb3e8dd9554aafc5b53813504c1cbe2000000000000000626e0cdc7b14c9db3e52a0b1b3a768c98e37852d5db30febe0497b14eae8c254",
		ke:  "005184ff460da2ce59062c87733c299c",
		kcA: "f3da53604f0aeecea5a33be7bddf6edf",
		kcB: "9e3f86848736f159bd92b6e107ec6799",
		cA:  "bc9f9bbe99f26d0b2260e6456e05a86196a3307ec6663a18bf6ac825736533b2",
		cB:  "c2370e1bf813b086dff0d834e74425a06e6390f48f5411900276dcccc5a297ec",
	},
	{a: "", b: "",
		w:   "7bf46c454b4c1b25799527d896508afd5fc62ef4ec59db1efb49113063d70cca",
		x:   "8cef65df64bb2d0f83540c53632de911b5b24b3eab6cc74a97609fd659e95473",
		pA:  "04a65b367a3f613cf9f0654b1b28a1e3a8a40387956c8ba6063e8658563890f46ca1ef6a676598889fc28de2950ab8120b79a5ef1ea4c9f44bc98f585634b46d66",
		y:   "d7a66f64074a84652d8d623a92e20c9675c61cb5b4f6a0063e4648a2fdc02d53",
		pB:  "04589f13218822710d98d8b2123a079041052d9941b9cf88c6617ddb2fcc0494662eea8ba6b64692dc318250030c6af045cb738bc81ba35b043c3dcb46adf6f58d",
		k:   "041a3c03d51b452537ca2a1fea6110353c6d5ed483c4f0f86f4492ca3f378d40a994b4477f93c64d928edbbcd3e85a7c709b7ea73ee97986ce3d1438e135543772",
		tt:  "00000000000000000000000000000000410000000000000004a65b367a3f613cf9f0654b1b28a1e3a8a40387956c8ba6063e8658563890f46ca1ef6a676598889fc28de2950ab8120b79a5ef1ea4c9f44bc98f585634b46d66410000000000000004589f13218822710d98d8b2123a079041052d9941b9cf88c6617ddb2fcc0494662eea8ba6b64692dc318250030c6af045cb738bc81ba35b043c3dcb46adf6f58d4100000000000000041a3c03d51b452537ca2a1fea6110353c6d5ed483c4f0f86f4492ca3f378d40a994b4477f93c64d928edbbcd3e85a7c709b7ea73ee97986ce3d1438e13554377220000000000000007bf46c454b4c1b25799527d896508afd5fc62ef4ec59db1efb49113063d70cca",
		ke:  "fc6374762ba5cf11f4b2caa08b2cd1b9",
		kcA: "5dbd2f477166b7fb6d61febbd77a5563",
		kcB: "7689b4654407a5faeffdc8f18359d8a3",
		cA:  "dfb4db8d48ae5a675963ea5e6c19d98d4ea028d8e898dad96ea19a80ade95dca",
		cB:  "d0f0609d1613138d354f7e95f19fb556bf52d751947241e8c7118df5ef0ae175",
	},
}

func unhex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestSpake2Vectors(t *testing.T) {
	for _, v := range rfc9382 {
		name := fmt.Sprintf("A=%q B=%q", v.a, v.b)
		w := new(big.Int).SetBytes(unhex(t, v.w))
		x := new(big.Int).SetBytes(unhex(t, v.x))
		y := new(big.Int).SetBytes(unhex(t, v.y))
		pA, pB := share(w, x, pointM), share(w, y, pointN)
		if got := pA.uncompressed(); !bytes.Equal(got, unhex(t, v.pA)) {
			t.Fatalf("%s: pA %x", name, got)
		}
		if got := pB.uncompressed(); !bytes.Equal(got, unhex(t, v.pB)) {
			t.Fatalf("%s: pB %x", name, got)
		}
		// The points as they come over the radio: parsed and checked.
		rA, okA := parsePoint(pA.compressed())
		rB, okB := parsePoint(unhex(t, v.pB))
		if !okA || !okB {
			t.Fatalf("%s: a share does not parse", name)
		}
		kA, okA := sharedKey(w, x, rB, pointN)
		kB, okB := sharedKey(w, y, rA, pointM)
		if !okA || !okB || !bytes.Equal(kA.uncompressed(), unhex(t, v.k)) || !bytes.Equal(kB.uncompressed(), unhex(t, v.k)) {
			t.Fatalf("%s: K %x / %x", name, kA.uncompressed(), kB.uncompressed())
		}
		tt := transcript([]byte(v.a), []byte(v.b), pA, pB, kA, w)
		if !bytes.Equal(tt, unhex(t, v.tt)) {
			t.Fatalf("%s: TT %x", name, tt)
		}
		s := keySchedule(tt, nil)
		for _, c := range []struct {
			what      string
			got, want []byte
		}{{"Ke", s.ke, unhex(t, v.ke)}, {"KcA", s.kcA, unhex(t, v.kcA)}, {"KcB", s.kcB, unhex(t, v.kcB)},
			{"A conf", s.cA, unhex(t, v.cA)}, {"B conf", s.cB, unhex(t, v.cB)}} {
			if !bytes.Equal(c.got, c.want) {
				t.Fatalf("%s: %s %x, want %x", name, c.what, c.got, c.want)
			}
		}
	}
}

// w comes from the code with the version and the kind in it; a received point that is not on the curve does
// not parse, and a share that cancels with w to the identity gives no key.
func TestSpake2Checks(t *testing.T) {
	w := secretScalar(kindCode, []byte(testCode))
	if w.Cmp(secretScalar(kindCode, []byte("482914"))) == 0 || w.Cmp(secretScalar(kindTicket, []byte(testCode))) == 0 {
		t.Fatal("two secrets give the same w")
	}
	x, _ := randomScalar()
	pA := share(w, x, pointM)
	bad := pA.compressed()
	bad[0] ^= 1 // the other y: still on the curve
	if _, ok := parsePoint(bad); !ok {
		t.Fatal("the other y of a point did not parse")
	}
	for _, b := range [][]byte{
		offCurve(pA),
		append([]byte{4}, make([]byte, 64)...),               // the identity's (0, 0)
		append([]byte{2}, bytes.Repeat([]byte{0xff}, 32)...), // x over the field
		{0},
		pA.uncompressed()[:64],
	} {
		if _, ok := parsePoint(b); ok {
			t.Fatalf("%x parsed as a point", b)
		}
	}
	// The other side sends exactly w·N (or w·M): K would be the identity; no key.
	wn := share(w, big.NewInt(0), pointN)
	if _, ok := sharedKey(w, x, wn, pointN); ok {
		t.Fatal("a share of w·N gave a key")
	}
	wm := share(w, big.NewInt(0), pointM)
	if _, ok := sharedKey(w, x, wm, pointM); ok {
		t.Fatal("a share of w·M gave a key")
	}
}

// A share that cancels with w to the identity: the host closes the caller and counts a try; the guest sends no cA
// and refuses.
func TestSpake2Cancels(t *testing.T) {
	air := NewAir()
	h := host(t, air, quick(air.Radio(1), testCode))
	echo(h)
	w := secretScalar(kindCode, []byte(testCode))
	raw, err := air.Radio(3).Dial(context.Background(), air.Radio(1).Addr())
	if err != nil {
		t.Fatal(err)
	}
	raw.Write(frame(hello(kindCode, share(w, big.NewInt(0), pointM).compressed())))
	// A guard: alone the host closes at once, and only after it counted the try; a deadline that ends the read
	// before that would find no try counted on a busy machine.
	raw.SetReadDeadline(time.Now().Add(20 * time.Second))
	if n, err := raw.Read(make([]byte, 64)); n > 0 || err == nil {
		t.Fatalf("the host answered a share of w·M: %d bytes", n)
	}
	raw.Close()
	if s := h.State(); s.Tries != 1 || s.Joined {
		t.Fatalf("after a share of w·M: %+v, want 1 try", s)
	}

	a, b, err := Pair()
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	defer b.Close()
	a.SetDeadline(time.Now().Add(20 * time.Second)) // guards: alone the handshake breaks off at once
	b.SetDeadline(time.Now().Add(20 * time.Second))
	sent := make(chan []byte, 1)
	go func() {
		r := bufio.NewReader(b)
		readFrame(r, 64, make([]byte, 64))
		writeFrame(b, hello(statusOK, share(w, big.NewInt(0), pointN).compressed()))
		rest, _ := io.ReadAll(r)
		sent <- rest
	}()
	if _, _, err := clientHandshake(a, Tag{}, kindCode, []byte(testCode)); !errors.Is(err, ErrBroken) {
		t.Fatalf("a host share of w·N: %v", err)
	}
	a.Close()
	if rest := <-sent; len(rest) != 0 {
		t.Fatalf("the guest sent %d bytes after a host share of w·N", len(rest))
	}
}

// searchCodes: the codes the stranger's search goes through: all million; with -short (the guard runs of 200 and
// the race runs) the real code, the stranger's guess and 20 000 others.
func searchCodes(code, guess string) []string {
	if !testing.Short() {
		all := make([]string, 0, 1_000_000)
		for n := 0; n < 1_000_000; n++ {
			all = append(all, fmt.Sprintf("%06d", n))
		}
		return all
	}
	some := []string{code, guess}
	for n := 0; n < 20_000; n++ {
		some = append(some, NewCode())
	}
	return some
}

// strangerSearch is the stranger's best offline search after one run as the host toward a guest. It holds all it
// got (the guest's pA and cA) and all its secrets (y and its guess w1, with pB = w1·N + y·P). For every code c it
// computes what it can: X = pA − w(c)·M is the guest's x·P if c were the code; the guest's K would then be
// x·(pB − w(c)·N) = y·X + (w1 − w(c))·x·N. x·N it can compute only knowing the discrete log d of N (x·N = d·X):
// it tries d = 1 … 64; for the N of RFC 9382 it finds none and takes d = 0. Its K for c is (y + (w1 − w(c))·d)·X;
// it builds the transcript and cA of that K and compares. It returns every code whose cA matched.
func strangerSearch(codes []string, tag Tag, pA, pB point, y, w1 *big.Int, cA []byte) []string {
	d := new(big.Int)
	for i := int64(1); i <= 64; i++ {
		if x, y := p256.ScalarBaseMult(scalarBytes(big.NewInt(i))); x.Cmp(pointN.x) == 0 && y.Cmp(pointN.y) == 0 {
			d.SetInt64(i)
			break
		}
	}
	idA, idB := spakeIDs(tag)
	aad := spakeAAD(kindCode)
	var mu sync.Mutex
	var found []string
	var wg sync.WaitGroup
	workers := runtime.GOMAXPROCS(0)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for n := i; n < len(codes); n += workers {
				wc := secretScalar(kindCode, []byte(codes[n]))
				// s = y + (w1 − w(c))·d; K = s·X = s·pA − (s·w(c))·M
				s := new(big.Int).Sub(w1, wc)
				s.Mul(s, d).Add(s, y).Mod(s, order)
				sw := new(big.Int).Mul(s, wc)
				sw.Sub(order, sw.Mod(sw, order))
				ax, ay := p256.ScalarMult(pA.x, pA.y, scalarBytes(s))
				bx, by := p256.ScalarMult(pointM.x, pointM.y, scalarBytes(sw))
				kx, ky := p256.Add(ax, ay, bx, by)
				k := point{kx, ky}
				if k.identity() {
					continue
				}
				if bytes.Equal(keySchedule(transcript(idA, idB, pA, pB, k, wc), aad).cA, cA) {
					mu.Lock()
					found = append(found, codes[n])
					mu.Unlock()
				}
			}
		}(i)
	}
	wg.Wait()
	return found
}

// fakeHost is a stranger's side of a guest's code channel: it answers as the host with its own guess at the code,
// takes the guest's cA and runs its best search. It returns the codes it found and its guess.
func fakeHost(raw net.Conn, tag Tag, code string) (found []string, guess string, err error) {
	r := bufio.NewReaderSize(raw, 4096)
	gh, err := readFrame(r, 64, make([]byte, 64))
	if err != nil {
		return nil, "", err
	}
	gh = append([]byte{}, gh...)
	_, kind, pA, short, ok := parseHello(gh)
	if !ok || short || kind != kindCode {
		return nil, "", errors.New("bad hello")
	}
	for guess = NewCode(); guess == code; guess = NewCode() {
		// Its one guess is wrong here (one in a million it is right: that is the one guess of the run).
	}
	w1 := secretScalar(kindCode, []byte(guess))
	y, _ := randomScalar()
	pB := share(w1, y, pointN)
	if err := writeFrame(raw, hello(statusOK, pB.compressed())); err != nil {
		return nil, "", err
	}
	cA, err := readFrame(r, 64, make([]byte, 64))
	if err != nil {
		return nil, "", err
	}
	return strangerSearch(searchCodes(code, guess), tag, pA, pB, y, w1, append([]byte{}, cA...)), guess, nil
}

// runStranger: the real host with the app's defaults, a stranger that copies the host's tag and answers the guest
// as the host, and a guest whose radio is radio(air, host, stranger). The stranger searches, and with every code
// it found it tries a channel to the real host. The test passes only when the guest gave it one guess (one cA),
// and it found no code and got no channel. A second channel with a second guess fails the test; it does not crash
// the test binary (check review X, L-1).
func runStranger(t *testing.T, radio func(air *Air, host, evil *StandIn) Radio) {
	air := NewAir()
	code := NewCode()
	hr := air.Radio(1)
	h := host(t, air, HostConfig{Radio: hr, Code: code}) // 3 s handshake, 1 s pause, 10 tries
	echo(h)
	evil := air.Radio(3)
	var found []string
	var guess string
	var serr error
	var runs int                       // the stranger's channels; its handler runs one at a time
	var guesses, channels atomic.Int32 // the guest's cA frames the stranger read; its channels to the real host
	searched := make(chan struct{})
	var searchedOnce sync.Once
	st := newStranger(t, evil, h.tag, func(raw net.Conn) {
		defer searchedOnce.Do(func() { close(searched) })
		runs++
		raw.SetDeadline(time.Now().Add(15 * time.Minute)) // a guard over the search, as below
		t0 := time.Now()
		f, g, err := fakeHost(raw, h.tag, code)
		if err == nil {
			guesses.Add(1)
		}
		if runs == 1 {
			guess, serr = g, err
		}
		found = append(found, f...)
		t.Logf("the stranger's channel %d: search %v, found %v, %v (its guess %s, the code %s)", runs, time.Since(t0), f, err, g, code)
		for _, c := range f {
			r2, err := evil.Dial(context.Background(), hr.Addr())
			if err != nil {
				continue
			}
			r2.SetDeadline(time.Now().Add(5 * time.Second))
			if _, _, err := clientHandshake(r2, h.tag, kindCode, []byte(c)); err == nil {
				channels.Add(1)
			}
			r2.Close()
		}
	})
	j := NewJoiner(radio(air, hr, evil))
	j.JoinTime = 2 * time.Minute
	jerr := j.Join(context.Background(), code)
	j.Close()
	select {
	case <-searched:
	// A guard against a search that never ends, not a bound on its speed: it goes through a million codes on
	// every core. Alone on this machine it took 15 s (2026-12-12); with a quarter of one core it took 8 min 36 s
	// and broke the old bound of 3 minutes. A wall clock says little on a busy machine, so the bound is wide.
	case <-time.After(15 * time.Minute):
		t.Fatal("the stranger's search did not end")
	}
	st.close()
	if st.channels.Load() == 0 {
		t.Fatal("the test did not reach the stranger (the guest dialled it not)")
	}
	if n := guesses.Load(); n > 1 {
		t.Fatalf("the guest gave the stranger %d guesses in one Join (%d channels); want 1", n, runs)
	}
	if serr != nil {
		t.Fatalf("the stranger's run: %v (its guess %s)", serr, guess)
	}
	if len(found) != 0 || channels.Load() != 0 {
		t.Fatalf("the stranger found %v (the code %s) and got %d channels to the host", found, code, channels.Load())
	}
	if jerr == nil {
		t.Fatal("the guest's Join with the stranger succeeded")
	}
	if s := h.State(); s.Joined || s.Tries != 0 {
		t.Fatalf("the real host after the stranger: %+v", s)
	}
}

// deaf wraps a guest's radio: it does not hear the adverts of one address (jammed, or out of the guest's range).
type deaf struct {
	*StandIn
	not Addr
}

func (d deaf) Search(ctx context.Context, found func(Peer)) error {
	return d.StandIn.Search(ctx, func(p Peer) {
		if p.Addr != d.not {
			found(p)
		}
	})
}

// sameAddr wraps a guest's radio: the stranger advertises with the host's address (and its tag); the guest hears
// one address, and its channel to that address lands on the stranger (it answered the connect first).
type sameAddr struct {
	*StandIn
	host, evil Addr
}

func (s sameAddr) Search(ctx context.Context, found func(Peer)) error {
	return s.StandIn.Search(ctx, func(p Peer) {
		if p.Addr == s.evil {
			p.Addr = s.host
		}
		found(p)
	})
}

func (s sameAddr) Dial(ctx context.Context, a Addr) (net.Conn, error) {
	if a == s.host {
		a = s.evil
	}
	return s.StandIn.Dial(ctx, a)
}

// Review V, probe "lone fake host": the guest hears only the stranger (the real host jammed or out of its range).
func TestRevVLoneFakeHost(t *testing.T) {
	runStranger(t, func(air *Air, host, evil *StandIn) Radio { return deaf{StandIn: air.Radio(2), not: host.Addr()} })
}

// Review V, probe "same address": the stranger advertises with the real host's address and tag.
func TestRevVSameAddress(t *testing.T) {
	runStranger(t, func(air *Air, host, evil *StandIn) Radio {
		return sameAddr{StandIn: air.Radio(2), host: host.Addr(), evil: evil.Addr()}
	})
}

// offCurve: the uncompressed form of p with its y changed: not a point of the curve.
func offCurve(p point) []byte {
	b := p.uncompressed()
	b[64] ^= 1
	return b
}

// testShare: the share of a guest that does not know the code (a point of the curve).
func testShare() []byte {
	x, _ := randomScalar()
	return share(secretScalar(kindCode, []byte("000000")), x, pointM).compressed()
}
