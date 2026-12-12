#!/usr/bin/env python3
"""codecctx.py FILE [RECORD_BYTES]: MODELED split of a root's compression gap into codec strength and record
context. Cuts FILE into fixed records (default 81920, near the engine's measured mean pin record) and prints
per-record raw DEFLATE-9 (the hot codec family), per-record xz -9e and zstd-19, per-record zstd-19 with a
shared 64 KiB dictionary trained on the file itself (dictionary bytes counted once), and solid xz / zstd-19
(window 2^27, long-distance matching). Exact byte counts; no engine code runs."""
import sys, zlib, lzma, zstandard as zs
p = sys.argv[1]; R = int(sys.argv[2]) if len(sys.argv) > 2 else 81920
d = open(p, "rb").read()
recs = [d[i:i + R] for i in range(0, len(d), R)]
def defl(b):
    c = zlib.compressobj(9, zlib.DEFLATED, -15, 9); return len(c.compress(b) + c.flush())
xzf = lambda b: len(lzma.compress(b, preset=9 | lzma.PRESET_EXTREME))
z19 = zs.ZstdCompressor(level=19)
out = {"logical": len(d), "records": len(recs),
       "rec_deflate9": sum(map(defl, recs)), "rec_xz": sum(map(xzf, recs)),
       "rec_zstd19": sum(len(z19.compress(r)) for r in recs)}
try:
    samples = [r[j:j + 4096] for r in recs for j in range(0, len(r), 4096)]
    dic = zs.train_dictionary(65536, samples)
    zd = zs.ZstdCompressor(level=19, dict_data=dic)
    out["rec_zstd19_dict64k"] = sum(len(zd.compress(r)) for r in recs) + len(dic.as_bytes())
except Exception as e:
    out["rec_zstd19_dict64k"] = -1
out["solid_xz"] = xzf(d)
out["solid_zstd19"] = len(zs.ZstdCompressor(compression_params=zs.ZstdCompressionParameters.from_level(19, window_log=27, enable_ldm=True)).compress(d))
print("F29CTX\t" + p.split("/")[-1][:12] + "\t" + "\t".join(f"{k}={v}" for k, v in out.items()))
