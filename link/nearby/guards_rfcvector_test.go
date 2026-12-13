package nearby

// N-3 (review Z): the guard tests of guards_spec_test.go talk to a host written from RFC 9382, but that host took
// the transcript, the key schedule, w and the record keys from the code it checks: a wrong shared function passed
// both sides. Here the RFC's steps are written a second time (spec*, from crypto/elliptic, crypto/sha256,
// crypto/hmac and crypto/hkdf only, no function of spake2.go or secure.go), checked against the four vectors of
// RFC 9382 appendix B, and used by rfcHost.
//
// Where the game departs from the RFC on purpose, the bytes are pinned (nearbyPinned), computed a second way by
// a pure-Python P-256 with hashlib, hmac, its own HKDF and AES-GCM of the cryptography package (testdata/
// spake2_pin.py; "python3 testdata/spake2_pin.py" prints the table). The departures and why:
//   - w: the RFC derives w from the password with a memory-hard function (section 3.2, MHF). Here w is SHA-512 of
//     "games nearby spake2" | 0 | version | length of the label | label ("code" or "ticket") | secret, mod n. An
//     MHF only slows an offline search, and nothing on the radio allows one; a code has six digits and a ticket
//     128 random bits. The version and the kind in it make a code and a ticket of the same bytes, and two
//     versions, give different w.
//   - The identities: A is "guest" with the advert's 4-byte tag, B "host" with it (the RFC leaves A and B to the
//     application): a run is bound to one hosting.
//   - AAD: "GPN1" | version | kind, in the confirmation keys' HKDF info "ConfirmationKeys" | AAD (the RFC's AAD
//     place; its vectors have none).
//   - On the radio the shares are compressed (33 bytes) inside a hello "GPN1" | version | kind or status; TT holds
//     them uncompressed, as the RFC says.
//   - The host sends cB only in its "ok", after it checked cA: a caller without the secret gets no cB.
//   - Record keys: HKDF-SHA256(Ke, salt SHA-256(guest hello | host hello), "games nearby v2 records", 64), the
//     first 32 bytes guest to host, the rest host to guest (the RFC leaves the use of Ke to the application).
//     Records are AES-256-GCM with the nonce 4 zero bytes | an 8-byte big-endian counter and the frame length as
//     associated data.
//   - The refusal: HMAC-SHA256(KcB, "refused" | busy (2) | TT), the host's proof that it holds the ticket.

import (
	"bytes"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"math/big"
	"testing"
)

// The constants of RFC 9382 section 6 for P-256, read again from the RFC's text.
var (
	specCurve = elliptic.P256()
	specM     = mustSpecPoint("02886e2f97ace46e55ba9dd7242579f2993b64e16ef3dcab95afd497333d8fa12f")
	specN     = mustSpecPoint("03d8bbd6c639c62937b04d997f38c3770719c629d7014d49a24b4f98baa1292b49")
)

func mustSpecPoint(h string) [2]*big.Int {
	b := make([]byte, len(h)/2)
	for i := range b {
		var v byte
		for _, c := range h[2*i : 2*i+2] {
			v <<= 4
			switch {
			case c >= '0' && c <= '9':
				v |= byte(c - '0')
			default:
				v |= byte(c-'a') + 10
			}
		}
		b[i] = v
	}
	x, y := elliptic.UnmarshalCompressed(specCurve, b)
	if x == nil {
		panic("not a point")
	}
	return [2]*big.Int{x, y}
}

func specScalar(k *big.Int) []byte {
	return new(big.Int).Mod(k, specCurve.Params().N).FillBytes(make([]byte, 32))
}

// specShare is s·G + w·base, uncompressed.
func specShare(w, s *big.Int, base [2]*big.Int) []byte {
	ax, ay := specCurve.ScalarBaseMult(specScalar(s))
	bx, by := specCurve.ScalarMult(base[0], base[1], specScalar(w))
	x, y := specCurve.Add(ax, ay, bx, by)
	return elliptic.Marshal(specCurve, x, y)
}

// specK is s·(peer − w·base), uncompressed; peer is uncompressed.
func specK(w, s *big.Int, peer []byte, base [2]*big.Int) []byte {
	px, py := elliptic.Unmarshal(specCurve, peer)
	if px == nil {
		return nil
	}
	nw := new(big.Int).Sub(specCurve.Params().N, new(big.Int).Mod(w, specCurve.Params().N))
	tx, ty := specCurve.ScalarMult(base[0], base[1], specScalar(nw))
	sx, sy := specCurve.Add(px, py, tx, ty)
	kx, ky := specCurve.ScalarMult(sx, sy, specScalar(s))
	return elliptic.Marshal(specCurve, kx, ky)
}

// specTT is TT of RFC 9382 section 4: each of A, B, pA, pB, K, w with its length as 8 bytes little endian.
func specTT(idA, idB, pA, pB, k []byte, w *big.Int) []byte {
	var tt []byte
	for _, part := range [][]byte{idA, idB, pA, pB, k, specScalar(w)} {
		var l [8]byte
		binary.LittleEndian.PutUint64(l[:], uint64(len(part)))
		tt = append(append(tt, l[:]...), part...)
	}
	return tt
}

// specKeys is the key schedule of RFC 9382 section 4 with HKDF-SHA256 and HMAC-SHA256.
type specKeys struct{ tt, ke, ka, kcA, kcB, cA, cB []byte }

func specSchedule(tt, aad []byte) specKeys {
	h := sha256.Sum256(tt)
	kc, err := hkdf.Key(sha256.New, h[16:], nil, string(append([]byte("ConfirmationKeys"), aad...)), 32)
	if err != nil {
		panic(err)
	}
	s := specKeys{tt: tt, ke: h[:16], ka: h[16:], kcA: kc[:16], kcB: kc[16:]}
	ma := hmac.New(sha256.New, s.kcA)
	ma.Write(tt)
	mb := hmac.New(sha256.New, s.kcB)
	mb.Write(tt)
	s.cA, s.cB = ma.Sum(nil), mb.Sum(nil)
	return s
}

// specCompress is a share as it goes on the radio: 33 bytes.
func specCompress(p []byte) []byte {
	x, y := elliptic.Unmarshal(specCurve, p)
	return elliptic.MarshalCompressed(specCurve, x, y)
}

// The game's departures, written from the list above.
func specW(kind byte, secret []byte) *big.Int {
	label := map[byte]string{kindCode: "code", kindTicket: "ticket"}[kind]
	h := sha512.Sum512(append(append([]byte("games nearby spake2\x00\x02"), byte(len(label))), append([]byte(label), secret...)...))
	return new(big.Int).Mod(new(big.Int).SetBytes(h[:]), specCurve.Params().N)
}

func specRecordKeys(ke, gh, hh []byte) (g2h, h2g []byte) {
	salt := sha256.Sum256(append(append([]byte{}, gh...), hh...))
	out, err := hkdf.Key(sha256.New, ke, salt[:], "games nearby v2 records", 64)
	if err != nil {
		panic(err)
	}
	return out[:32], out[32:]
}

func specRefusal(s specKeys) []byte {
	m := hmac.New(sha256.New, s.kcB)
	m.Write(append(append([]byte("refused"), 2), s.tt...))
	return m.Sum(nil)
}

// The spec side against every value of the RFC's four vectors.
func TestSpecAgainstRFC9382(t *testing.T) {
	for _, v := range rfc9382 {
		w := new(big.Int).SetBytes(unhex(t, v.w))
		x := new(big.Int).SetBytes(unhex(t, v.x))
		y := new(big.Int).SetBytes(unhex(t, v.y))
		pA, pB := specShare(w, x, specM), specShare(w, y, specN)
		kA, kB := specK(w, x, pB, specN), specK(w, y, pA, specM)
		s := specSchedule(specTT([]byte(v.a), []byte(v.b), pA, pB, kA, w), nil)
		for _, c := range []struct {
			what      string
			got, want []byte
		}{{"pA", pA, unhex(t, v.pA)}, {"pB", pB, unhex(t, v.pB)}, {"K of A", kA, unhex(t, v.k)}, {"K of B", kB, unhex(t, v.k)},
			{"TT", s.tt, unhex(t, v.tt)}, {"Ke", s.ke, unhex(t, v.ke)}, {"KcA", s.kcA, unhex(t, v.kcA)},
			{"KcB", s.kcB, unhex(t, v.kcB)}, {"A conf", s.cA, unhex(t, v.cA)}, {"B conf", s.cB, unhex(t, v.cB)}} {
			if !bytes.Equal(c.got, c.want) {
				t.Fatalf("A=%q B=%q: the spec's %s %x, want %x", v.a, v.b, c.what, c.got, c.want)
			}
		}
	}
}

// nearbyPinned: one run of each kind with the tag 09080706, x and y of the RFC's first vector, the ticket record
// carrying the bytes 16..31. Printed by testdata/spake2_pin.py.
var nearbyPinned = []struct {
	kind                                                                              byte
	secret, w, pA, pB, k, tt, ke, kcA, kcB, cA, cB, gh, hh, g2h, h2g, refusal, record string
}{
	{kind: kindCode, secret: "343832393133",
		w:       "c66cb4f2893f06bbd7a034b81f6c05b2b95c06b8899e064cd59d4111e8e22a35",
		pA:      "04874d5eda3c17b92c9e89902266e60c82795225b5b38d10bfeed986d2756ddd4b4f8e95139b6fdff2a6f7ead4d7248b694396c662a04534e4cbf6260bf4a03bb2",
		pB:      "04283c42365feaa70f5533373fd8e9848d490fad92454353cdd106d606416852fdd405f544e4a80c36347ab239765eaa3b54b7489905763b299951583b1a89edfe",
		k:       "0412af7e89717850671913e6b469ace67bd90a4df8ce45c2af19010175e37eed69f75897996d539356e2fa6a406d528501f907e04d97515fbe83db277b715d3325",
		tt:      "09000000000000006775657374090807060800000000000000686f737409080706410000000000000004874d5eda3c17b92c9e89902266e60c82795225b5b38d10bfeed986d2756ddd4b4f8e95139b6fdff2a6f7ead4d7248b694396c662a04534e4cbf6260bf4a03bb2410000000000000004283c42365feaa70f5533373fd8e9848d490fad92454353cdd106d606416852fdd405f544e4a80c36347ab239765eaa3b54b7489905763b299951583b1a89edfe41000000000000000412af7e89717850671913e6b469ace67bd90a4df8ce45c2af19010175e37eed69f75897996d539356e2fa6a406d528501f907e04d97515fbe83db277b715d33252000000000000000c66cb4f2893f06bbd7a034b81f6c05b2b95c06b8899e064cd59d4111e8e22a35",
		ke:      "845eb4cde855c23d345a149fadb191c2",
		kcA:     "ff77f1f876e9490f9e80d393cf5469d5",
		kcB:     "8618ecc9e8d69e15af83d1f2f3bcdde5",
		cA:      "5e0d26a9b596dc204780da483dabf6405aa2ee8cbf0f30f2ec9f0e30b1e45fc8",
		cB:      "f4ed8a499859bc10330da54c9f34dace39fcad75b5ae45374144369008ee4e1c",
		gh:      "47504e31020102874d5eda3c17b92c9e89902266e60c82795225b5b38d10bfeed986d2756ddd4b",
		hh:      "47504e31020002283c42365feaa70f5533373fd8e9848d490fad92454353cdd106d606416852fd",
		g2h:     "7a9a55c948143390376215997ff79ddfd8c033937a9bdc150da2e7e95eff7eb7",
		h2g:     "0d14f22f3f68a3af6fc94b2a2151b32d7f79e8536fdf2f6ab551db04ffc73ecc",
		refusal: "1742280c89fbbb87175066113004e94fda5f60d03613d99e24de68e07592c223",
		record:  "a66b2f9b3a2eaaac84778114bbe955eb8aa75ef4a6b2ea86f70a05dabbce173e",
	},
	{kind: kindTicket, secret: "000102030405060708090a0b0c0d0e0f",
		w:       "1e6fda19802ede91d69113ba262ab9498318b80ccc873766b2af8c76e464e8c6",
		pA:      "044dffc5a31b8930a5740aef08ede10777cd84ab4932348f84aa043e6b18723f87bf603953997e1f046405181f62b5aa9b9aa0785cf7f7195b78e88dc62239e3ac",
		pB:      "047b030808753d34dfe35e42eead53f2b2a6ecc74df723d4c51af2e0360c041753dea223d5790066ccc741da102488031127664ceada2c305c70c2b54989512651",
		k:       "0412af7e89717850671913e6b469ace67bd90a4df8ce45c2af19010175e37eed69f75897996d539356e2fa6a406d528501f907e04d97515fbe83db277b715d3325",
		tt:      "09000000000000006775657374090807060800000000000000686f7374090807064100000000000000044dffc5a31b8930a5740aef08ede10777cd84ab4932348f84aa043e6b18723f87bf603953997e1f046405181f62b5aa9b9aa0785cf7f7195b78e88dc62239e3ac4100000000000000047b030808753d34dfe35e42eead53f2b2a6ecc74df723d4c51af2e0360c041753dea223d5790066ccc741da102488031127664ceada2c305c70c2b5498951265141000000000000000412af7e89717850671913e6b469ace67bd90a4df8ce45c2af19010175e37eed69f75897996d539356e2fa6a406d528501f907e04d97515fbe83db277b715d332520000000000000001e6fda19802ede91d69113ba262ab9498318b80ccc873766b2af8c76e464e8c6",
		ke:      "a77524473bcee06a040dc5476118c46d",
		kcA:     "c8190118e484c7cc471256c9ac7d0fef",
		kcB:     "185cf1da7bb908b0ad550424c49719c6",
		cA:      "ff96d7382aeb7bb774ab0e8850f53efabf6dc9c2a06035e98b3b062d45ac7a79",
		cB:      "ce34d9f5f3c9a8b43cdbe9e8cb531953e9d15a1750edefa662f38a5f4041afa9",
		gh:      "47504e310202024dffc5a31b8930a5740aef08ede10777cd84ab4932348f84aa043e6b18723f87",
		hh:      "47504e310200037b030808753d34dfe35e42eead53f2b2a6ecc74df723d4c51af2e0360c041753",
		g2h:     "063a29c4a212ce222ca5a49911929174259d14280d1cee4abb1b01d4f49f7952",
		h2g:     "e1c9c5e205e6846ddc7780a175a6a5de866246dccba0f066cf6e14eb31ca429f",
		refusal: "f6f592a177e95646fe5eb9212bb713b00bdb4592f5566b90a08522e25272bde2",
		record:  "452a6ec053368a7f1910a5df9dcfdbdb6d5d89cc11563c21b534ab3f7b178f5c",
	},
}

// The code and the spec side against the pinned bytes, step by step: w, the shares, K, TT with the tagged names,
// the schedule with the AAD, the hellos, the record keys, the first sealed record and the refusal.
func TestNearbyPinned(t *testing.T) {
	x := new(big.Int).SetBytes(unhex(t, rfc9382[0].x))
	y := new(big.Int).SetBytes(unhex(t, rfc9382[0].y))
	tag := Tag{9, 8, 7, 6}
	for _, v := range nearbyPinned {
		secret := unhex(t, v.secret)
		check := func(side, what string, got []byte, want string) {
			t.Helper()
			if !bytes.Equal(got, unhex(t, want)) {
				t.Errorf("kind %d, %s: %s %x, want %s", v.kind, side, what, got, want)
			}
		}
		// The code.
		w := secretScalar(v.kind, secret)
		pA, pB := share(w, x, pointM), share(w, y, pointN)
		k, _ := sharedKey(w, y, pA, pointM)
		idA, idB := spakeIDs(tag)
		s := keySchedule(transcript(idA, idB, pA, pB, k, w), spakeAAD(v.kind))
		gh, hh := hello(v.kind, pA.compressed()), hello(statusOK, pB.compressed())
		g2h, h2g := recordKeys(s.ke, gh, hh)
		var ad [2]byte
		binary.BigEndian.PutUint16(ad[:], 16+16)
		sl := newSealer(h2g)
		rec := sl.aead.Seal(nil, sl.nonce(), []byte{16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31}, ad[:])
		for _, c := range []struct {
			what string
			got  []byte
			want string
		}{{"w", scalarBytes(w), v.w}, {"pA", pA.uncompressed(), v.pA}, {"pB", pB.uncompressed(), v.pB}, {"K", k.uncompressed(), v.k},
			{"TT", s.tt, v.tt}, {"Ke", s.ke, v.ke}, {"KcA", s.kcA, v.kcA}, {"KcB", s.kcB, v.kcB}, {"cA", s.cA, v.cA}, {"cB", s.cB, v.cB},
			{"guest hello", gh, v.gh}, {"host hello", hh, v.hh}, {"g2h", g2h, v.g2h}, {"h2g", h2g, v.h2g},
			{"ticket record", rec, v.record}, {"refusal", refusal(s), v.refusal}} {
			check("the code", c.what, c.got, c.want)
		}
		// The spec side.
		sw := specW(v.kind, secret)
		sA, sB := specShare(sw, x, specM), specShare(sw, y, specN)
		sk := specK(sw, x, sB, specN)
		ss := specSchedule(specTT(append([]byte("guest"), tag[:]...), append([]byte("host"), tag[:]...), sA, sB, sk, sw),
			[]byte{'G', 'P', 'N', '1', 2, v.kind})
		sgh := append([]byte{'G', 'P', 'N', '1', 2, v.kind}, specCompress(sA)...)
		shh := append([]byte{'G', 'P', 'N', '1', 2, 0}, specCompress(sB)...)
		sg2h, sh2g := specRecordKeys(ss.ke, sgh, shh)
		for _, c := range []struct {
			what string
			got  []byte
			want string
		}{{"w", specScalar(sw), v.w}, {"pA", sA, v.pA}, {"pB", sB, v.pB}, {"K", sk, v.k}, {"TT", ss.tt, v.tt}, {"Ke", ss.ke, v.ke},
			{"KcA", ss.kcA, v.kcA}, {"KcB", ss.kcB, v.kcB}, {"cA", ss.cA, v.cA}, {"cB", ss.cB, v.cB}, {"guest hello", sgh, v.gh},
			{"host hello", shh, v.hh}, {"g2h", sg2h, v.g2h}, {"h2g", sh2g, v.h2g}, {"refusal", specRefusal(ss), v.refusal}} {
			check("the spec", c.what, c.got, c.want)
		}
	}
	if Version != 2 || magic != "GPN1" || kindCode != 1 || kindTicket != 2 || statusOK != 0 || statusBusy != 2 {
		t.Fatalf("the pinned bytes are of version 2, GPN1, kinds 1 and 2, statuses ok 0 and busy 2")
	}
}
