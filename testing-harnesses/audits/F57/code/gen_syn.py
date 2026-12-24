#!/usr/bin/env python3
"""gen_syn.py OUTDIR N: a SYNTHETIC adverse history in the layout of fetch_tars.sh: N releases a week apart, each a tar of
64 files of 128 KiB of fresh incompressible bytes (nothing deduplicates, nothing compresses: no-overlap control).
Run the lab with LAB_KEEP=2 so most content dies young."""
import os, sys, tarfile, io, random
out, n = sys.argv[1], int(sys.argv[2]); os.makedirs(out, exist_ok=True)
r = random.Random(57); t0 = 1767225600  # 2026-01-01
with open(os.path.join(out, 'dates.tsv'), 'w') as d:
    for i in range(n):
        name = f'{i:03d}-s{i}.tar'
        with tarfile.open(os.path.join(out, name), 'w') as tf:
            for j in range(64):
                b = r.randbytes(128 << 10); ti = tarfile.TarInfo(f'f{j:02d}.bin'); ti.size = len(b); tf.addfile(ti, io.BytesIO(b))
        d.write(f'{name}\ts{i}\t{t0 + i * 7 * 86400}\n')
