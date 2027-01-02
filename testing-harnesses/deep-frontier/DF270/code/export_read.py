#!/usr/bin/env python3
"""Reads an export of a collection from its bytes alone, by the texts of sections 16zz4 and 16zz32, without the engine (DF270).

export_read.py FILE KEY DIR   the value of KEY in every generation of FILE is the canonical text of the revision of DIR (*.json, sorted,
                              equal neighbours once) that is as far from the last one; structured rows are checked against their text
"""
import glob, hashlib, json, os, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import oracle
def uv(b, i):
    n = s = 0
    while True:
        c = b[i]; i += 1; n |= (c & 127) << s; s += 7
        if c < 128: return n, i
def nesting(b, i):
    f = b[i]; i += 1; v = [0, 0, 0]; name = None
    for k in range(3):
        if f >> (4 + k) & 1: v[k], i = uv(b, i)
    if f & 4: n, i = uv(b, i); name = b[i:i+n]; i += n
    return (f & 1, f >> 1 & 1, f >> 3 & 1, *v, name), i
def parts(b, i, n, groups):
    out = []
    for _ in range(n):
        d = b[i:i+32]; size, i = uv(b, i + 32); node = segs = 0
        if groups: node, i = uv(b, i); segs, i = uv(b, i)
        s, i = nesting(b, i); out.append((d, size, node, segs, s))
    assert i == len(b); return out
def see(t, mid):  # what a piece of text does to the nesting, from its bytes one by one
    up = opened = commas = 0; name = None; cut = 0; i = 0; began = mid; quote = mid
    while i < len(t):
        if quote:
            at = i
            while i < len(t) and t[i] != 34: i += 2 if t[i] == 92 else 1
            if i >= len(t): return (mid, int(began and at == 0), cut, up, opened, commas, name), 1
            i += 1; quote = False; continue
        c = t[i]
        if c in b'{[': opened += 1
        elif c in b'}]':
            if opened: opened -= 1
            else: up += 1; commas = 0; name = None; cut = 0
        elif c == 44: commas += opened == 0
        elif c == 34:
            j = i + 1
            while j < len(t) and t[j] != 34: j += 2 if t[j] == 92 else 1
            whole = j < len(t)
            if opened == 0 and (i == 0 or t[i-1] == 44) and (not whole or t[j+1:j+2] == b':'):
                q = t[i+1:min(j, len(t))]
                if whole: k = json.loads(b'"' + q + b'"').encode(); cut = int(len(k) > 64)
                else: k, cut = None, 1
                name = k[:64] if k is not None and len(k) <= 64 else True  # a long or cut one: only that there is one
            quote = True; i += 1; began = 0
            continue
        began = 0; i += 1
    return (mid, 0, cut, up, opened, commas, name), 0
class Export:
    def __init__(s, path):
        b = open(path, 'rb').read(); assert b.startswith(b'ZS3RECX1\n') and b[-32:] == hashlib.sha256(b[:-32]).digest()
        i = b.index(b'\n', 9) + 1; s.held = {}; s.roots = []
        while b[i:i+8] != b'ZS3RECXE':
            kind = b[i]; n = int.from_bytes(b[i+1:i+5], 'little'); d = b[i+5:i+37]; x = b[i+37:i+37+n]; i += 37 + n
            assert hashlib.sha256(x).digest() == d
            if kind == 3: s.roots.append(x)
            else: s.held[d] = x
        s.proven = set(); s.count = [0, 0, 0]
    def rows(s, d, level):
        b = s.held[d]; assert b[:4] == b'ZRN1' and b[4] == level; n = int.from_bytes(b[8:12], 'little'); i = 12; prev = b''
        for _ in range(n):
            a, i = uv(b, i); f, i = uv(b, i); prev = prev[:a] + b[i:i+f]; i += f
            if level:
                kid = b[i:i+32]; _, i = uv(b, i + 32); yield from s.rows(kid, level - 1)
            else:
                f, i = uv(b, i); yield prev, b[i:i+f-1]; i += f - 1
    def value(s, v):
        if v[0] == 0: return v[1:]
        size, i = uv(v, 33 if v[0] == 1 else 1)
        if v[0] == 1:
            n, i = uv(v, i); out = b''
            for _ in range(n): out += s.held[v[i:i+32]]; _, i = uv(v, i + 32)
            assert hashlib.sha256(out).digest() == v[1:33]; return out
        groups = v[i]; n, i = uv(v, i + 1); out = []; mid = 0; s.count[0] += 1
        def walk(l):
            nonlocal mid
            for d, size, node, segs, say in l:
                if segs:
                    g = s.held[d]; assert len(g) == node and g[:4] == b'ZRD1' and int.from_bytes(g[4:8], 'little') == segs
                    before = len(out); walk(parts(g, 8, segs, 0)); assert sum(map(len, out[before:])) == size; s.count[1] += 1
                    continue
                t = s.held[d]; assert len(t) == size and say[0] == mid
                if (d, mid) in s.proven: mid = s.ends[d, mid]
                else:
                    is_, end = see(t, mid); s.proven.add((d, mid)); s.ends[d, mid] = end; s.count[2] += 1
                    assert is_[:6] == say[:6] and (is_[6] == say[6] or is_[6] is True and say[6] is not None), (is_, say)
                    mid = end
                out.append(t)
        s.ends = getattr(s, 'ends', {}); walk(parts(v, i, n, groups)); out = b''.join(out); assert len(out) == size; return out
def last(l): return dict(l)
if __name__ == '__main__':
    sys.setrecursionlimit(10000); e = Export(sys.argv[1]); key = sys.argv[2].encode(); want = []
    for f in sorted(glob.glob(sys.argv[3] + '/*.json')):
        c = oracle.canon(json.load(open(f), object_pairs_hook=last, parse_int=oracle.Num, parse_float=oracle.Num)).encode()
        if not want or want[-1] != c: want.append(c)
    n = 0; gens = []
    for r in e.roots:
        at = 16 + 16 + 8 + 8 + 8 + 32 + 16 + 8 + 32 + 24; d = r[at:at+32]; level = r[at+36]
        if int.from_bytes(r[at+32:at+36], 'little') == 0: continue
        gens.append(e.value(dict(e.rows(d, level))[key]))
    for a, b in zip(reversed(gens), reversed(want[:len(gens)] if len(want) >= len(gens) else want)): assert a == b, n; n += 1
    print('%s: %d generations equal the canonical text of their revisions (%d bytes the last); %d structured rows, %d groups, %d distinct segments whose nesting was seen in their text' % (sys.argv[1].split('/')[-1], n, len(gens[-1]), *e.count))
