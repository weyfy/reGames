# N-3 (review Z): the nearby handshake's bytes computed a second way: pure-Python P-256 (affine, no library),
# hashlib, hmac, a hand-written HKDF (RFC 5869), AES-GCM from the 'cryptography' package. Checked first against
# RFC 9382 appendix B (vector 1), then run with the game's own choices.
import hashlib, hmac, struct
from cryptography.hazmat.primitives.ciphers.aead import AESGCM

p = 0xffffffff00000001000000000000000000000000ffffffffffffffffffffffff
a = p - 3
b = 0x5ac635d8aa3a93e7b3ebbd55769886bc651d06b0cc53b0f63bce3c3e27d2604b
n = 0xffffffff00000000ffffffffffffffffbce6faada7179e84f3b9cac2fc632551
G = (0x6b17d1f2e12c4247f8bce6e563a440f277037d812deb33a0f4a13945d898c296,
     0x4fe342e2fe1a7f9b8ee7eb4a7c0f9e162bce33576b315ececbb6406837bf51f5)

def add(P, Q):
    if P is None: return Q
    if Q is None: return P
    if P[0] == Q[0] and (P[1] + Q[1]) % p == 0: return None
    if P == Q:
        l = (3 * P[0] * P[0] + a) * pow(2 * P[1], -1, p) % p
    else:
        l = (Q[1] - P[1]) * pow(Q[0] - P[0], -1, p) % p
    x = (l * l - P[0] - Q[0]) % p
    return (x, (l * (P[0] - x) - P[1]) % p)

def mul(k, P):
    R = None
    k %= n
    while k:
        if k & 1: R = add(R, P)
        P = add(P, P)
        k >>= 1
    return R

def decompress(h):
    bs = bytes.fromhex(h)
    x = int.from_bytes(bs[1:], 'big')
    y = pow((x ** 3 + a * x + b) % p, (p + 1) // 4, p)
    if y % 2 != bs[0] % 2: y = p - y
    assert (y * y - x ** 3 - a * x - b) % p == 0
    return (x, y)

M = decompress("02886e2f97ace46e55ba9dd7242579f2993b64e16ef3dcab95afd497333d8fa12f")
N = decompress("03d8bbd6c639c62937b04d997f38c3770719c629d7014d49a24b4f98baa1292b49")
unc = lambda P: b'\x04' + P[0].to_bytes(32, 'big') + P[1].to_bytes(32, 'big')
comp = lambda P: bytes([2 + (P[1] & 1)]) + P[0].to_bytes(32, 'big')
neg = lambda P: (P[0], (-P[1]) % p)

def hkdf(ikm, salt, info, length):
    prk = hmac.new(salt if salt else b'\x00' * 32, ikm, hashlib.sha256).digest()
    out, t, i = b'', b'', 1
    while len(out) < length:
        t = hmac.new(prk, t + info + bytes([i]), hashlib.sha256).digest()
        out += t
        i += 1
    return out[:length]

def lp(b): return struct.pack('<Q', len(b)) + b

def run(w, x, y, idA, idB, aad):
    pA = add(mul(x, G), mul(w, M))
    pB = add(mul(y, G), mul(w, N))
    K = mul(x, add(pB, neg(mul(w, N))))
    assert K == mul(y, add(pA, neg(mul(w, M))))
    TT = lp(idA) + lp(idB) + lp(unc(pA)) + lp(unc(pB)) + lp(unc(K)) + lp(w.to_bytes(32, 'big'))
    h = hashlib.sha256(TT).digest()
    Ke, Ka = h[:16], h[16:]
    kc = hkdf(Ka, b'', b'ConfirmationKeys' + aad, 32)
    KcA, KcB = kc[:16], kc[16:]
    return dict(pA=pA, pB=pB, K=K, TT=TT, Ke=Ke, KcA=KcA, KcB=KcB,
                cA=hmac.new(KcA, TT, hashlib.sha256).digest(), cB=hmac.new(KcB, TT, hashlib.sha256).digest())

# RFC 9382 appendix B, vector 1 (A='server', B='client', no AAD).
x = 0x43dd0fd7215bdcb482879fca3220c6a968e66d70b1356cac18bb26c84a78d729
y = 0xdcb60106f276b02606d8ef0a328c02e4b629f84f89786af5befb0bc75b6e66be
w = 0x2ee57912099d31560b3a44b1184b9b4866e904c49d12ac5042c97dca461b1a5f
r = run(w, x, y, b'server', b'client', b'')
assert unc(r['pA']).hex().startswith('04a56fa807caaa53a4d28dbb9853b9815c61a411')
assert unc(r['K']).hex().endswith('4d97515fbe83db277b715d3325')
assert r['Ke'].hex() == '0e0672dc86f8e45565d338b0540abe69'
assert r['KcA'].hex() == '00c12546835755c86d8c0db7851ae86f' and r['KcB'].hex() == 'a9fa3406c3b781b93d804485430ca27a'
assert r['cA'].hex() == '58ad4aa88e0b60d5061eb6b5dd93e80d9c4f00d127c65b3b35b1b5281fee38f0'
assert r['cB'].hex() == 'd3e2e547f1ae04f2dbdbf0fc4b79f8ecff2dff314b5d32fe9fcef2fb26dc459b'
print('# RFC 9382 vector 1: ok')

# The game's choices (docs/nearby.md section 4): Version 2, magic GPN1, kinds code 1 and ticket 2.
VERSION, MAGIC = 2, b'GPN1'
tag = bytes([9, 8, 7, 6])
def wOf(kind, secret):
    label = b'code' if kind == 1 else b'ticket'
    d = hashlib.sha512(b'games nearby spake2' + bytes([0, VERSION, len(label)]) + label + secret).digest()
    return int.from_bytes(d, 'big') % n

for kind, secret in ((1, b'482913'), (2, bytes(range(16)))):
    w = wOf(kind, secret)
    aad = MAGIC + bytes([VERSION, kind])
    r = run(w, x, y, b'guest' + tag, b'host' + tag, aad)
    gh = MAGIC + bytes([VERSION, kind]) + comp(r['pA'])
    hh = MAGIC + bytes([VERSION, 0]) + comp(r['pB'])
    keys = hkdf(r['Ke'], hashlib.sha256(gh + hh).digest(), b'games nearby v2 records', 64)
    refusal = hmac.new(r['KcB'], b'refused' + bytes([2]) + r['TT'], hashlib.sha256).digest()
    ticket = bytes(range(16, 32))
    rec = AESGCM(keys[32:]).encrypt(bytes(12), ticket, struct.pack('>H', len(ticket) + 16))
    print(f'kind {kind} secret {secret.hex()}')
    for name, v in (('w', w.to_bytes(32, 'big')), ('pA', unc(r['pA'])), ('pB', unc(r['pB'])), ('K', unc(r['K'])),
                    ('TT', r['TT']), ('Ke', r['Ke']), ('KcA', r['KcA']), ('KcB', r['KcB']), ('cA', r['cA']), ('cB', r['cB']),
                    ('guestHello', gh), ('hostHello', hh), ('g2h', keys[:32]), ('h2g', keys[32:]), ('refusal', refusal),
                    ('ticketRecord', rec)):
        print(f'\t{name}: "{v.hex()}",')
