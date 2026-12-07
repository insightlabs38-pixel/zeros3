#!/usr/bin/env python3
"""Compare the paired audit receipts without relying on fixture iteration order."""
from pathlib import Path
import collections,re,statistics,sys

def load(p):
    d=collections.defaultdict(list)
    for l in Path(p).read_text().splitlines():
        m=re.search(r"MA462 (\S+) def_sites=(\d+) orig=(\d+) unique=(\d+) timed_ranges=(\d+) ns=(\d+) alloc_B=(\d+) alloc_n=(\d+)",l)
        if m:
            d[m[1]].append(tuple(map(int,m.groups()[1:])))
    return d

a,b=map(load,sys.argv[1:])
assert a and a.keys()==b.keys()
print("fixture\teligible_sites\tstock_table_parses\tgrouped_equivalent\ttimed_ranges\tA_ns\tB_ns\tAB_pct\tBA_pct\tA_bytes\tB_bytes\tA_allocs\tB_allocs")
for name,x in a.items():
    y=b[name]
    assert len(x)==len(y)==2 and all(t[:4]==x[0][:4] for t in x+y)
    med=lambda arr,k:round(statistics.median(r[k] for r in arr))
    print(name,*x[0][:4],med(x,4),med(y,4),
          *(round(100*(f[4]/e[4]-1),2) for e,f in zip(x,y)),
          med(x,5),med(y,5),med(x,6),med(y,6),sep="\t")
