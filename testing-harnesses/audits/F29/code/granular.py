#!/usr/bin/env python3
"""granular.py MANIFEST [AVG_KIB...]: MODELED dedup granularity frontier over every content of a family (all versions).
Gear CDC (min avg/4, max avg*4) at each average; per average: unique chunk bytes, unique chunks compressed
individually with zstd-19 (the per-record context), and metadata priced at 92 bytes per unique chunk (52-byte pack
index entry + 40 bytes of locator) plus 8 bytes per chunk reference in a version recipe. Exact counts."""
import sys, hashlib, random, zstandard as zs
G = [random.Random(29).getrandbits(64) for _ in range(256)]
M64 = (1 << 64) - 1
def cuts(b, avg):
    mn, mx = avg // 4, avg * 4
    bits = avg.bit_length() - 1
    mask = ((1 << bits) - 1) << (64 - bits)
    out, s, h, i, n = [], 0, 0, 0, len(b)
    while s < n:
        e = min(n, s + mx); i = min(n, s + mn); h = 0
        while i < e:
            h = ((h << 1) + G[b[i]]) & M64
            i += 1
            if h & mask == 0:
                break
        out.append((s, i)); s = i
    return out
rows = [l.split("\t") for l in open(sys.argv[1]) if l.strip()]
data = [open(r[5].strip(), "rb").read() for r in rows]
avgs = [int(a) << 10 for a in sys.argv[2:]] or [4 << 10, 8 << 10, 16 << 10, 64 << 10]
z = zs.ZstdCompressor(level=19)
for avg in avgs:
    seen, refs, uniq, comp = set(), 0, 0, 0
    for b in data:
        for s, e in cuts(b, avg):
            refs += 1
            h = hashlib.sha256(b[s:e]).digest()
            if h in seen:
                continue
            seen.add(h); uniq += e - s; comp += len(z.compress(b[s:e]))
    meta = 92 * len(seen) + 8 * refs
    print(f"F29GRAN\t{sys.argv[1].split('/')[-2]}\tavg_kib={avg >> 10}\tlogical={sum(map(len, data))}\tunique={uniq}"
          f"\tchunks={len(seen)}\trefs={refs}\tcomp={comp}\tmeta={meta}\ttotal={comp + meta}", flush=True)
