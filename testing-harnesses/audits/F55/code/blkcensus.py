#!/usr/bin/env python3
"""4 KiB block census of the logical disks of qcow2 images (via qcow2.py): unique nonzero blocks, and how many of a
new image's are not in any earlier image of the series (the floor for any block-dedup representation)."""
import hashlib, json, sys, os
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from qcow2 import Qcow2
seen = set()
for p in sys.argv[1:]:
    q = Qcow2(p)
    blocks = set(); nz = 0
    for c in range(q.ncl):
        k, d, _ = q.read_cluster(c)
        if d is None: continue
        for i in range(0, len(d), 4096):
            b = d[i:i+4096]
            if b.count(0) == 4096: continue
            nz += 1
            blocks.add(hashlib.sha256(b).digest()[:16])
    new = blocks - seen
    print(json.dumps(dict(image=p, nonzero_blocks=nz, unique=len(blocks), new_vs_all_earlier=len(new), new_mib=round(len(new)*4096/2**20,1))))
    seen |= blocks
