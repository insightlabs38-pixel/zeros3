#!/usr/bin/env python3
"""F44 standalone estimate (not the engine): per-record codec choice on 64 KiB records at unaligned offsets,
the engine's current rule (DEFLATE-6, Huffman-only retry when >=7/8 remains, raw unless 1/16 saved) against the
same rule applied to a byte-plane shuffle of the record with stride 2 or 4 (best of, inverse checked)."""
import sys, zlib, glob, random
def deflen(b, lvl):
    c = zlib.compressobj(lvl, zlib.DEFLATED, -15); return len(c.compress(b) + c.flush())
def eng(b):
    n = len(b); d = deflen(b, 6)
    if n >= 256 and d > n - n // 8:
        c = zlib.compressobj(6, zlib.DEFLATED, -15, 9, zlib.Z_HUFFMAN_ONLY); d = min(d, len(c.compress(b) + c.flush()))
    return d if d <= n - max(1, n // 16) else n
def shuf(b, w):
    m = len(b) - len(b) % w
    out = b"".join(b[j:m:w] for j in range(w)) + b[m:]
    back = bytearray(len(b)); 
    for j in range(w): back[j:m:w] = out[j*(m//w):(j+1)*(m//w)]
    back[m:] = b[m:]; assert bytes(back) == b
    return out
random.seed(44)
for path in sys.argv[1:]:
    files = sorted(glob.glob(path + "/*.safetensors"))[:12]
    tot = {"n": 0, "eng": 0, "s2": 0, "s4": 0, "best": 0}
    for f in files:
        data = open(f, "rb").read()
        for _ in range(6):
            off = random.randrange(0, len(data) - 65536); rec = data[off:off + 65536]
            e = eng(rec); s2 = eng(shuf(rec, 2)); s4 = eng(shuf(rec, 4))
            tot["n"] += len(rec); tot["eng"] += e; tot["s2"] += s2; tot["s4"] += s4; tot["best"] += min(e, s2, s4)
    n = tot["n"]
    print(f"CHUNKSHUF\t{path}\trecords={len(files)*6}\tengine={tot['eng']/n:.4f}\tshuf2={tot['s2']/n:.4f}\tshuf4={tot['s4']/n:.4f}\tbest={tot['best']/n:.4f}")
