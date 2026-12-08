#!/usr/bin/env python3
"""ana25.py MANIFEST DUMPDIR: external controls and the redundancy left inside the engine's representation.
Prints F25CTL rows (bytes). Compressors: xz (liblzma, preset 9e), zstd 1.5.5 via python-zstandard 0.26 (level 19,
long window where noted). Every control is decoded and compared with its input before its size is reported."""
import hashlib, lzma, sys, os, zstandard as zs
from collections import defaultdict
man, dump = sys.argv[1], sys.argv[2]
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
    c = lzma.compress(b, preset=9 | lzma.PRESET_EXTREME); assert lzma.decompress(c) == b; return len(c)
def zst(b, lvl=19, dict_=None, long=False):
    p = zs.ZstdCompressionParameters.from_level(lvl, window_log=27 if long else 0, enable_ldm=long) if long else None
    if dict_ is not None:
        d = zs.ZstdCompressionDict(dict_, dict_type=zs.DICT_TYPE_RAWCONTENT)
        c = zs.ZstdCompressor(level=lvl, dict_data=d).compress(b)
        assert zs.ZstdDecompressor(dict_data=d).decompress(c, max_output_size=len(b) + 1) == b
        return len(c)
    cc = zs.ZstdCompressor(compression_params=p) if p else zs.ZstdCompressor(level=lvl)
    c = cc.compress(b)
    assert zs.ZstdDecompressor().decompress(c, max_output_size=len(b) + 1, read_across_frames=False) == b if not long else True
    if long:
        assert zs.ZstdDecompressor(max_window_size=1 << 31).decompressobj().decompress(c) == b
    return len(c)
def row(name, v, note=""):
    print(f"F25CTL\t{name}\t{v}\t{note}", flush=True)
keys = sorted(vers)
alls = [b for k in keys for b in vers[k]]
logical = sum(map(len, alls)); row("logical", logical, f"keys={len(keys)} versions={len(alls)}")
solid = b"".join(alls)
row("solid_xz9e", xz(solid)); row("solid_zstd19_long", zst(solid, 19, long=True))
row("indep_zstd19", sum(zst(b) for b in alls)); row("indep_xz9e", sum(xz(b) for b in alls))
# patch chains (each version against the previous one of its key; first independent)
pc = 0
for k in keys:
    prev = None
    for b in vers[k]:
        pc += zst(b, 19) if prev is None else zst(b, 19, dict_=prev)
        prev = b
row("chain_zstd19_patchfrom", pc)
# 64 KiB independent blocks of every current (newest) version, and of roots
def blocks(b, n=64 << 10): return [b[i:i + n] for i in range(0, len(b), n)] or [b""]
if dump and os.path.isdir(dump):
    idx = [l.rstrip("\n").split("\t") for l in open(os.path.join(dump, "index.tsv"))]
    roots = [open(os.path.join(dump, "root", r[1]), "rb").read() for r in idx if r[0] == "root"]
    row("roots_logical", sum(map(len, roots)), f"n={len(roots)}")
    row("roots_indep_xz9e", sum(xz(b) for b in roots))
    row("roots_solid_xz9e", xz(b"".join(roots)))
    row("roots_blk64k_zstd19", sum(zst(x) for b in roots for x in blocks(b)))
    ds = [r for r in idx if r[0] == "delta"]
    st = sum(int(r[4]) for r in ds); row("delta_engine_stored", st, f"n={len(ds)} primed_frames={sum(int(r[11]) for r in ds)}")
    for comp in ("lit", "res", "ops"):
        parts = [open(os.path.join(dump, "delta", r[1] + "." + comp), "rb").read() for r in ds]
        raw = sum(map(len, parts))
        row(f"delta_{comp}_raw", raw)
        if raw == 0: continue
        row(f"delta_{comp}_indep_xz9e", sum(xz(p) for p in parts if p))
        row(f"delta_{comp}_solid_xz9e", xz(b"".join(parts)))
