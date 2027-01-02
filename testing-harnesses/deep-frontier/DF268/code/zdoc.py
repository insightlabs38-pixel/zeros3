"""Independent reader and writer of documents of section 16zz30 (DF268): JSON by Python's json with exact numbers, and the stored form
from its description alone. Nothing of zeros3 is used.
  zdoc.py encode < lines of JSON        -> lines of hex, the stored form
  zdoc.py same A B                      lines of JSON, equal by value, line by line
"""
import json, sys
from decimal import Decimal

sys.setrecursionlimit(10000)
TABLE = []
for i in range(256):
    c = i
    for _ in range(8):
        c = c >> 1 ^ (0x82F63B78 if c & 1 else 0)
    TABLE.append(c)

def crc(b):
    c = 0xFFFFFFFF
    for x in b:
        c = TABLE[(c ^ x) & 255] ^ c >> 8
    return c ^ 0xFFFFFFFF

def uv(n):
    o = bytearray()
    while n > 127:
        o.append(n & 127 | 128)
        n >>= 7
    o.append(n)
    return bytes(o)

def zz(n):
    return uv(n << 1 if n >= 0 else -n * 2 - 1)

class Num:
    """sign, digits without zeros at the end, power of ten"""
    def __init__(self, s):
        self.neg = s[0] == '-'
        s = s.lstrip('-').lower()
        m, _, e = s.partition('e')
        w, _, f = m.partition('.')
        d = (w + f).lstrip('0')
        p = int(e or 0) - len(f)
        t = d.rstrip('0')
        self.d, self.p = (t, p + len(d) - len(t)) if t else ('', 0)
        self.neg = self.neg and bool(t)
    def key(self):
        return self.neg, self.d, self.p
    def __eq__(self, o):
        return isinstance(o, Num) and self.key() == o.key()
    def whole(self):
        if self.p < 0 or self.p + len(self.d) > 19:
            return None
        v = int(self.d or 0) * 10 ** self.p * (-1 if self.neg else 1)
        return v if -2**63 <= v < 2**63 else None

def once(pairs):
    d = dict(pairs)
    if len(d) != len(pairs):
        raise ValueError('a name twice')
    return d

def loads(s, pairs=once):
    def no(x):
        raise ValueError(x)
    sys.set_int_max_str_digits(0)
    return json.loads(s, parse_int=Num, parse_float=Num, parse_constant=no, object_pairs_hook=pairs)

def cut(n, obj, name, val):
    if n < 16:
        return False
    return n >= 256 or (crc(name) if obj else crc(val[:64]) + len(val)) % 64 == 0

def encode(v):
    if v is None: return b'\0'
    if v is False: return b'\1'
    if v is True: return b'\2'
    if isinstance(v, str): return b'\6' + v.encode()
    if isinstance(v, Num):
        w = v.whole()
        if w is not None: return b'\3' + zz(w)
        m = int(v.d)
        return (b'\5' if v.neg else b'\4') + zz(v.p) + m.to_bytes((m.bit_length() + 7) // 8, 'big')
    obj = isinstance(v, dict)
    parts = sorted((k.encode(), encode(x)) for k, x in v.items()) if obj else [(b'', encode(x)) for x in v]
    groups, g = [], []
    for p in parts:
        g.append(p)
        if len(parts) > 64 and cut(len(g), obj, *p):
            groups.append(g)
            g = []
    if g: groups.append(g)
    def body(g):
        h = b''.join((uv(len(k)) if obj else b'') + uv(len(x)) for k, x in g)
        return h + b''.join(k for k, _ in g) + b''.join(x for _, x in g)
    out = b'\x09' if obj else b'\x08'
    bodies = [body(g) for g in groups]
    if len(groups) < 2:
        return out + uv(len(parts) * 2) + b''.join(bodies)
    index = b''.join(uv(len(g)) + uv(len(b)) + (uv(len(g[0][0])) + g[0][0] if obj else b'') for g, b in zip(groups, bodies))
    return out + uv(len(parts) * 2 + 1) + uv(len(groups)) + uv(len(index)) + index + b''.join(bodies)

if __name__ == '__main__':
    if sys.argv[1] == 'encode':
        for l in sys.stdin.buffer:
            print(encode(loads(l)).hex())
    else:
        n = 0
        with open(sys.argv[2], 'rb') as a, open(sys.argv[3], 'rb') as b:
            for x, y in zip(a, b, strict=True):
                assert loads(x) == loads(y), n
                n += 1
        print(n, 'documents equal')
