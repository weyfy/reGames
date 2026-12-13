package nearby

// SPAKE2 (RFC 9382), suite P256-SHA256-HKDF-HMAC: the key exchange of the coded channel. The six digits (or the
// ticket) become a scalar w; each side sends its share of a Diffie-Hellman exchange blinded by w (the guest
// w·M + x·P, the host w·N + y·P) and computes the shared point K. A side gets the same K as the other only with
// the same w; a stranger who talks to a side computes K for at most the one w it chose before it sent its share,
// and the confirmation MACs then tell that one guess right or wrong. Nothing on the radio lets anybody test a
// code offline.
//
// The group operations are those of crypto/elliptic (P-256): no curve or field arithmetic of this package. A
// scalar is a big.Int in [0, n); math/big only reduces and subtracts scalars modulo the group order n.

import (
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"encoding/hex"
	"math/big"
)

var (
	p256  = elliptic.P256()
	order = p256.Params().N
	// M and N of RFC 9382 for P-256 (section 6), compressed.
	pointM = mustPoint("02886e2f97ace46e55ba9dd7242579f2993b64e16ef3dcab95afd497333d8fa12f")
	pointN = mustPoint("03d8bbd6c639c62937b04d997f38c3770719c629d7014d49a24b4f98baa1292b49")
)

// point is an element of P-256 in affine coordinates; (0, 0) is the identity, as in crypto/elliptic.
type point struct{ x, y *big.Int }

func mustPoint(s string) point {
	b, _ := hex.DecodeString(s)
	p, ok := parsePoint(b)
	if !ok {
		panic("nearby: a constant of SPAKE2 is not a point of P-256")
	}
	return p
}

// parsePoint reads a compressed (33 bytes) or uncompressed (65 bytes) point. It fails for anything that is not
// a point of the curve; the identity has no such encoding, so it fails too.
func parsePoint(b []byte) (point, bool) {
	var x, y *big.Int
	switch {
	case len(b) == 33 && (b[0] == 2 || b[0] == 3):
		x, y = elliptic.UnmarshalCompressed(p256, b)
	case len(b) == 65 && b[0] == 4:
		x, y = elliptic.Unmarshal(p256, b)
	}
	if x == nil {
		return point{}, false
	}
	return point{x, y}, true
}

func (p point) identity() bool { return p.x.Sign() == 0 && p.y.Sign() == 0 }

// compressed is the 33-byte form on the radio; uncompressed (65 bytes) is the form in the transcript (RFC 9382,
// section 4: SEC1 uncompressed).
func (p point) compressed() []byte   { return elliptic.MarshalCompressed(p256, p.x, p.y) }
func (p point) uncompressed() []byte { return elliptic.Marshal(p256, p.x, p.y) }

func scalarBytes(k *big.Int) []byte { return new(big.Int).Mod(k, order).FillBytes(make([]byte, 32)) }

// randomScalar: uniform in [1, n).
func randomScalar() (*big.Int, error) {
	k, err := rand.Int(rand.Reader, new(big.Int).Sub(order, big.NewInt(1)))
	if err != nil {
		return nil, err
	}
	return k.Add(k, big.NewInt(1)), nil
}

// secretScalar is w: SHA-512 (64 bytes, 32 more than the order's 32) over the version, the kind of secret and the
// secret, reduced modulo n (RFC 9382, section 3.2: at least 64 bits longer than the order, so w is close to
// uniform). A code and a ticket of the same bytes give different w; so do two versions.
func secretScalar(kind byte, secret []byte) *big.Int {
	label := "code"
	if kind == kindTicket {
		label = "ticket"
	}
	h := sha512.New()
	h.Write([]byte("games nearby spake2"))
	h.Write([]byte{0, Version, byte(len(label))})
	h.Write([]byte(label))
	h.Write(secret)
	return new(big.Int).Mod(new(big.Int).SetBytes(h.Sum(nil)), order)
}

// share is x·P + w·base: the guest's pA (base M) or the host's pB (base N).
func share(w, x *big.Int, base point) point {
	ax, ay := p256.ScalarBaseMult(scalarBytes(x))
	bx, by := p256.ScalarMult(base.x, base.y, scalarBytes(w))
	cx, cy := p256.Add(ax, ay, bx, by)
	return point{cx, cy}
}

// sharedKey is K = x·(peer − w·base): the guest's with the host's pB and base N, the host's with pA and base M.
// It fails when peer − w·base is the identity (the other side sent exactly w·base: its K would be the identity,
// known to anybody) and when K is the identity. peer must be a point of the curve (parsePoint).
func sharedKey(w, x *big.Int, peer, base point) (point, bool) {
	neg := new(big.Int).Sub(order, new(big.Int).Mod(w, order))
	tx, ty := p256.ScalarMult(base.x, base.y, scalarBytes(neg))
	sx, sy := p256.Add(peer.x, peer.y, tx, ty)
	if (point{sx, sy}).identity() {
		return point{}, false
	}
	kx, ky := p256.ScalarMult(sx, sy, scalarBytes(x))
	k := point{kx, ky}
	if k.identity() {
		return point{}, false
	}
	return k, true
}

// transcript is TT of RFC 9382, section 4: each part with its length (8 bytes, little endian) before it.
func transcript(idA, idB []byte, pA, pB, k point, w *big.Int) []byte {
	var tt []byte
	for _, part := range [][]byte{idA, idB, pA.uncompressed(), pB.uncompressed(), k.uncompressed(), scalarBytes(w)} {
		tt = binary.LittleEndian.AppendUint64(tt, uint64(len(part)))
		tt = append(tt, part...)
	}
	return tt
}

// spakeKeys is the key schedule of RFC 9382, section 4: Ke || Ka = SHA-256(TT); KcA || KcB = HKDF(Ka, no salt,
// "ConfirmationKeys" || AAD); the confirmation MACs are HMAC-SHA256 over TT, cA with KcA (the guest's), cB with
// KcB (the host's).
type spakeKeys struct {
	tt, ke, kcA, kcB, cA, cB []byte
}

func keySchedule(tt, aad []byte) spakeKeys {
	h := sha256.Sum256(tt)
	kc, err := hkdf.Key(sha256.New, h[16:], nil, "ConfirmationKeys"+string(aad), 32)
	if err != nil {
		panic(err) // a length of 32 never fails
	}
	s := spakeKeys{tt: tt, ke: h[:16], kcA: kc[:16], kcB: kc[16:]}
	s.cA, s.cB = mac(s.kcA, tt), mac(s.kcB, tt)
	return s
}

func mac(key []byte, parts ...[]byte) []byte {
	m := hmac.New(sha256.New, key)
	for _, p := range parts {
		m.Write(p)
	}
	return m.Sum(nil)
}

// spakeIDs: A is the guest, B the host; both names carry the host's advert tag, so a run with one hosting cannot
// be replayed into a run with another.
func spakeIDs(tag Tag) (idA, idB []byte) {
	return append([]byte("guest"), tag[:]...), append([]byte("host"), tag[:]...)
}

// spakeAAD binds the confirmation keys to the protocol, its version and the kind of secret.
func spakeAAD(kind byte) []byte { return append([]byte(magic), Version, kind) }

// recordKeys are the two directions of the sealed records: HKDF over Ke (the shared key of SPAKE2), salted with
// both hellos. g2h and h2g differ, so a record cannot be sent back to its sender.
func recordKeys(ke, guestHello, hostHello []byte) (g2h, h2g []byte) {
	th := sha256.New()
	th.Write(guestHello)
	th.Write(hostHello)
	out, err := hkdf.Key(sha256.New, ke, th.Sum(nil), "games nearby v2 records", 64)
	if err != nil {
		panic(err)
	}
	return out[:32], out[32:]
}
