#!/usr/bin/env python3
"""extent.py MANIFEST [BLOCK]: MODELED positional extent update (H5). For each key's consecutive versions, the
changed fixed BLOCK-byte extents of version i+1 against version i (plus any tail) are stored as one zstd-19 patch, alone and (forward_based) matched against the previous version
(extent list: 8 bytes per extent + the new bytes). Reports the forward patch total, the reverse patch total (version i
against i+1: what keeping the newest whole costs), changed extents and their share. Exact counts."""
import sys, zstandard as zs
from collections import defaultdict
B = int(sys.argv[2]) if len(sys.argv) > 2 else 4096
rows = [l.split("\t") for l in open(sys.argv[1]) if l.strip()]
hist = defaultdict(list)
for r in sorted(rows, key=lambda r: (r[0], int(r[1]))):
    hist[r[0]].append(r[5].strip())
z = zs.ZstdCompressor(level=19)
def patch(a, b, based=False):
    out, n = bytearray(), 0
    for o in range(0, len(b), B):
        if a[o:o + B] != b[o:o + B]:
            out += o.to_bytes(8, "little") + b[o:o + B]; n += 1
    if based:  # the same extent list, matched against the whole previous version (raw-content prefix dictionary)
        zb = zs.ZstdCompressor(dict_data=zs.ZstdCompressionDict(a, dict_type=zs.DICT_TYPE_RAWCONTENT),
                               compression_params=zs.ZstdCompressionParameters.from_level(19, window_log=27))
        return len(zb.compress(bytes(out))) + 16, n
    return len(z.compress(bytes(out))) + 16, n
import time
fw = rv = ext = tot = bf = 0
t0 = time.process_time()
for k, ps in hist.items():
    prev = None
    for p in ps:
        cur = open(p, "rb").read()
        if prev is not None:
            a, n = patch(prev, cur); b, _ = patch(cur, prev)
            fw += a; rv += b; ext += n; tot += (len(cur) + B - 1) // B
            if len(prev) == len(cur) or True:
                bf += patch(prev, cur, True)[0]
        prev = cur
print(f"F29EXT\t{sys.argv[1].split('/')[-2]}\tblock={B}\tforward={fw}\treverse={rv}\tchanged_extents={ext}\tof={tot}\tshare={ext / max(1, tot):.4f}\tforward_based={bf}\tpy_cpu_s={time.process_time() - t0:.1f}")
