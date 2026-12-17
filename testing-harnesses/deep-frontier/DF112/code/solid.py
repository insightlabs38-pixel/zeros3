#!/usr/bin/env python3
"""DF112 external references per version TSV: zlib-6 and xz-9e of each version alone, and the solid increment
xz(v0..vi) - xz(v0..vi-1) (an xz -9e stream with a 64 MiB dictionary reaches every earlier version)."""
import sys, lzma, zlib
rows = [l.rstrip('\n').split('\t') for l in open(sys.argv[1])]
F = [{'id': lzma.FILTER_LZMA2, 'preset': 9 | lzma.PRESET_EXTREME, 'dict_size': 64 << 20}]
acc = b''; prev = 0; tot = 0
for r in rows:
    b = open(r[5], 'rb').read()
    acc += b; s = len(lzma.compress(acc, format=lzma.FORMAT_RAW, filters=F))
    print(f"{r[0]}\tv{r[1]}\tsize={len(b)}\tz6={len(zlib.compress(b, 6))}\txz={len(lzma.compress(b, format=lzma.FORMAT_RAW, filters=F))}\tsolid_inc={s-prev}", flush=True)
    prev = s
print(f"TOTAL\tsolid_xz={prev}")
