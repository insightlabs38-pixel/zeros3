#!/usr/bin/env python3
"""fulldelta.py MANIFEST: MODELED codec control for extent.py: each version compressed whole with zstd-19, window
2^27, against the previous version as a raw-content dictionary (forward), and the previous against the next
(reverse). Same codec as extent.py's forward_based, but every byte re-matched. Exact counts."""
import sys, time, zstandard as zs
from collections import defaultdict
rows = [l.split("\t") for l in open(sys.argv[1]) if l.strip()]
hist = defaultdict(list)
for r in sorted(rows, key=lambda r: (r[0], int(r[1]))):
    hist[r[0]].append(r[5].strip())
def d(a, b):
    z = zs.ZstdCompressor(dict_data=zs.ZstdCompressionDict(a, dict_type=zs.DICT_TYPE_RAWCONTENT),
                          compression_params=zs.ZstdCompressionParameters.from_level(19, window_log=27))
    return len(z.compress(b))
fw = rv = 0; t0 = time.process_time()
for k, ps in hist.items():
    for i in range(1, len(ps)):
        a, b = open(ps[i - 1], "rb").read(), open(ps[i], "rb").read()
        fw += d(a, b); rv += d(b, a)
print(f"F29FULLD\t{sys.argv[1].split('/')[-2]}\tforward={fw}\treverse={rv}\tpy_cpu_s={time.process_time() - t0:.1f}")
