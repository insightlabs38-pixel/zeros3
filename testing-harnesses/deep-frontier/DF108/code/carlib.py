# Minimal CARv1 reader/writer for DF108 fixtures (no execution of content). Usage:
#   carlib.py links CAR            -> names and CIDs of the root dag-pb links
#   carlib.py variant IN OUT MODE  -> MODE rev (blocks reversed), dups (every 7th block repeated), roots2 (two roots)
import sys
def uv(b, i):
    x = s = 0
    while True:
        c = b[i]; i += 1; x |= (c & 0x7f) << s; s += 7
        if c < 0x80: return x, i
def enc(x):
    o = bytearray()
    while True:
        c = x & 0x7f; x >>= 7
        if x: o.append(c | 0x80)
        else: o.append(c); return bytes(o)
def cidlen(b, i):
    if b[i] == 0x12 and b[i+1] == 0x20: return 34
    j = i; _, j = uv(b, j); _, j = uv(b, j); _, j = uv(b, j); n, j = uv(b, j); return j + n - i
def read(p):
    b = open(p, 'rb').read(); hl, i = uv(b, 0); hdr = b[i:i+hl]; i += hl; blocks = []
    while i < len(b):
        n, j = uv(b, i); c = cidlen(b, j); blocks.append((b[j:j+c], b[j+c:j+n])); i = j + n
    return hdr, blocks
def write(p, hdr, blocks):
    with open(p, 'wb') as f:
        f.write(enc(len(hdr)) + hdr)
        for c, d in blocks: f.write(enc(len(c) + len(d)) + c + d)
def pblinks(d):
    i, out = 0, []
    while i < len(d):
        k, i = uv(d, i)
        if k & 7 != 2: _, i = uv(d, i); continue
        n, i = uv(d, i); f = d[i:i+n]; i += n
        if k >> 3 != 2: continue
        j, cid, name = 0, b'', ''
        while j < len(f):
            kk, j = uv(f, j); m, j = uv(f, j); v = f[j:j+m]; j += m
            if kk >> 3 == 1: cid = v
            elif kk >> 3 == 2: name = v.decode('utf-8', 'replace')
        out.append((name, cid))
    return out
if sys.argv[1] == 'links':
    hdr, bl = read(sys.argv[2])
    for name, cid in pblinks(bl[0][1]): print(name, cid.hex())
elif sys.argv[1] == 'variant':
    hdr, bl = read(sys.argv[2]); m = sys.argv[4]
    if m == 'rev': bl = bl[:1] + bl[1:][::-1]
    elif m == 'dups': bl = [x for k, x in enumerate(bl) for _ in range(2 if k % 7 == 3 else 1)]
    write(sys.argv[3], hdr, bl)
    print(len(bl))
