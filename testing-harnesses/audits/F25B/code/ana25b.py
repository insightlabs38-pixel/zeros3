#!/usr/bin/env python3
"""ana25b.py MANIFEST DUMPDIR: reference points (xz/liblzma preset 9e, every output decoded and compared).
F25BCTL rows: logical, distinct versions, solid (all distinct versions, key order), per-key solid (each key's
history as one stream: a delta-chain reference without cross-key sharing), independent per version, and for the
engine's roots (DUMPDIR/root, from TestF25Lab F25_DUMP): independent whole roots, roots solid, 64 KiB blocks."""
import lzma, sys, os
from collections import defaultdict
man, dump = sys.argv[1], sys.argv[2] if len(sys.argv) > 2 else ""
hist = defaultdict(list)
for l in open(man):
    f = l.rstrip("\n").split("\t")
    if len(f) < 6: continue
    hist[f[0]].append((int(f[1]), f[5]))
vers = {}
for k, vs in hist.items():
    seq = []
    for _, p in sorted(vs):
        b = open(p, "rb").read()
        if seq and seq[-1] == b: continue
        seq.append(b)
    vers[k] = seq
def xz(b):
    if not b: return 0
    c = lzma.compress(b, preset=9 | lzma.PRESET_EXTREME); assert lzma.decompress(c) == b; return len(c)
def row(name, v, note=""): print(f"F25BCTL\t{name}\t{v}\t{note}", flush=True)
keys = sorted(vers); alls = [b for k in keys for b in vers[k]]
row("logical", sum(map(len, alls)), f"keys={len(keys)} versions={len(alls)}")
row("solid_xz9e", xz(b"".join(alls)))
row("perkey_solid_xz9e", sum(xz(b"".join(vers[k])) for k in keys))
row("indep_xz9e", sum(xz(b) for b in alls))
cur = [vers[k][-1] for k in keys]
row("current_logical", sum(map(len, cur))); row("current_indep_xz9e", sum(xz(b) for b in cur)); row("current_solid_xz9e", xz(b"".join(cur)))
if dump and os.path.isdir(os.path.join(dump, "root")):
    roots = [open(os.path.join(dump, "root", r), "rb").read() for r in sorted(os.listdir(os.path.join(dump, "root")))]
    row("roots_logical", sum(map(len, roots)), f"n={len(roots)}")
    row("roots_indep_xz9e", sum(xz(b) for b in roots)); row("roots_solid_xz9e", xz(b"".join(roots)))
    row("roots_blk64k_xz9e", sum(xz(b[i:i + 65536]) for b in roots for i in range(0, len(b), 65536)))
