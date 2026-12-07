#!/usr/bin/env python3
"""Compare exact fixed-work underlying benchmark samples for MA500 or MA502."""
from collections import defaultdict
from pathlib import Path
from statistics import median
import re
import sys

def read(file):
    row=defaultdict(list)
    case=None
    for ln in file.read_text().splitlines():
        m=re.match(r"MA50[02] case=(\S+)$",ln)
        if m:
            assert case is None
            case=m[1]
        if ln.startswith("BenchmarkMA494PhysicalProfile"):
            f=ln.split()
            assert case and int(f[1])==360
            vals={f[j+1]:float(f[j]) for j in range(2,len(f),2)}
            row[case].append(vals)
            case=None
    assert case is None
    assert len(row)==6 and all(len(v)==2 for v in row.values())
    return row
parent=Path(sys.argv[1])
a=read(parent/"base.bench.log"); b=read(parent/"native.bench.log")
assert a.keys()==b.keys()
print("case\tmetric\tbase_median\tvar_median\tpair1_ratio\tpair2_ratio")
for case in sorted(a):
    for field in ('ns/op','process-cpu-ns/op','B/op','allocs/op'):
        base=[r[field] for r in a[case]]
        var=[r[field] for r in b[case]]
        print(case,field,median(base),median(var),*(round(x/y,6) for x,y in zip(var,base)),sep="\t")
