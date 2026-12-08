#!/usr/bin/env python3
"""screen_comp.py DUMPDIR [caps...]: shared-component screen over a family's root contents (F25 B1).
Rows F25SCR: variant, total bytes (objects + charged shared state), shared-state bytes, max per-object shared bytes
a whole read must load (dictionary variants load all of it). Proxy coder zstd 1.5.5 level 19; shared state xz -9e."""
import lzma, os, subprocess, sys, zstandard as zs
dump = sys.argv[1]; caps = [int(c) for c in sys.argv[2:]] or [65536, 262144, 1 << 20, 4 << 20, 0]
idx = [l.rstrip("\n").split("\t") for l in open(os.path.join(dump, "index.tsv"))]
paths = [os.path.join(dump, "root", r[1]) for r in idx if r[0] == "root"]
objs = [open(p, "rb").read() for p in paths]
L = sum(map(len, objs))
def xz(b): return len(lzma.compress(b, preset=9 | lzma.PRESET_EXTREME)) if b else 0
P = zs.ZstdCompressionParameters.from_level(19, window_log=27)
def zd(b, d):
    if d is None:
        c = zs.ZstdCompressor(compression_params=P).compress(b)
        assert zs.ZstdDecompressor(max_window_size=1 << 27).decompressobj().decompress(c) == b
        return len(c)
    c = zs.ZstdCompressor(dict_data=d, compression_params=P).compress(b)
    assert zs.ZstdDecompressor(dict_data=d, max_window_size=1 << 27).decompressobj().decompress(c) == b
    return len(c)
def row(*a): print("F25SCR\t" + "\t".join(map(str, a)), flush=True)
row("logical", L, len(objs))
row("indep_zstd19", sum(zd(b, None) for b in objs), 0, 0)
row("solid_xz9e", xz(b"".join(objs)), 0, L)
lst = os.path.join(dump, "roots.list"); open(lst, "w").write("\n".join(paths) + "\n")
for cap in caps:
    if cap and cap < L // 1:
        try:
            td = zs.train_dictionary(cap, objs, k=1024, d=8, steps=4, threads=4) if len(objs) >= 8 else None
        except Exception as e:
            td = None
        if td is not None:
            raw = td.as_bytes(); dd = zs.ZstdCompressionDict(raw)
            row(f"trained_dict_{cap}", sum(zd(b, dd) for b in objs) + xz(raw), xz(raw), len(raw))
    for avg in (64, 256):
        comp = os.path.join(dump, f"comp_{avg}_{cap}.bin")
        out = subprocess.run(["/home/user/w/f25comp", "-list", lst, "-out", comp, "-avg", str(avg), "-cap", str(cap)], capture_output=True, text=True, check=True).stdout.strip()
        cb = open(comp, "rb").read()
        if not cb: continue
        dd = zs.ZstdCompressionDict(cb, dict_type=zs.DICT_TYPE_RAWCONTENT)
        row(f"component_avg{avg}_cap{cap}", sum(zd(b, dd) for b in objs) + xz(cb), xz(cb), len(cb), out.split("\t")[4])
