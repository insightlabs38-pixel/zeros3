#!/usr/bin/env python3
"""Summarize interleaved Go benchmarks. Allocation and observed reads are distinct from wall time."""
from pathlib import Path
from statistics import median
from collections import defaultdict
import re,sys
p=Path(sys.argv[1])
for f in ("cost-ab.txt","index-ab.txt","range-ab.txt","encode-ab.txt","page-ab.txt"):
    src=p/f
    if not src.exists():
        continue
    rows=defaultdict(list)
    v="?"
    for ln in src.read_text().splitlines():
        if ln.startswith("variant="):
            v=ln.split()[0].split("=")[1]
        if not ln.startswith("Benchmark"):
            continue
        cols=ln.split()
        assert len(cols)%2==0, ln
        name=re.sub(r"-\d+$", "", cols[0])
        for n,u in zip(cols[2::2],cols[3::2]):
            rows[name,v,u].append(float(n))
    print(f)
    for (name,v,u), vv in rows.items():
        if u not in {"MB/s"}:
            print(f"{name}\t{v}\t{u}\t{median(vv):.5g}\t[{min(vv):.5g}, {max(vv):.5g}]\tn={len(vv)}")
