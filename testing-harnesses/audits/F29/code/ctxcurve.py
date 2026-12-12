#!/usr/bin/env python3
"""ctxcurve.py FILE...: MODELED compressed size versus independent record size (zstd-19, and xz -9e at 80K/whole),
plus 'chain' = each record compressed with the previous 256 KiB of the same object as a zstd prefix (raw content
dictionary): the context a reader would need to decode one record. Exact byte counts; no engine code."""
import sys, lzma, zstandard as zs
for p in sys.argv[1:]:
    d = open(p, "rb").read()
    row = {"logical": len(d)}
    for R in (16 << 10, 80 << 10, 256 << 10, 1 << 20, 4 << 20):
        z = zs.ZstdCompressor(level=19)
        row[f"z19_{R >> 10}k"] = sum(len(z.compress(d[i:i + R])) for i in range(0, len(d), R))
    R, P = 80 << 10, 256 << 10
    tot = 0
    for i in range(0, len(d), R):
        pre = d[max(0, i - P):i]
        if pre:
            cd = zs.ZstdCompressionDict(pre, dict_type=zs.DICT_TYPE_RAWCONTENT)
            z = zs.ZstdCompressor(level=19, dict_data=cd)
        else:
            z = zs.ZstdCompressor(level=19)
        tot += len(z.compress(d[i:i + R]))
    row["z19_80k_chain256k"] = tot
    row["z19_whole"] = len(zs.ZstdCompressor(compression_params=zs.ZstdCompressionParameters.from_level(19, window_log=27, enable_ldm=True)).compress(d))
    print("F29CURVE\t" + p.split("/")[-1][:12] + "\t" + "\t".join(f"{k}={v}" for k, v in row.items()), flush=True)
