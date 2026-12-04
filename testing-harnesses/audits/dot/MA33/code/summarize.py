#!/usr/bin/env python3
"""Pair exact Go benchtapes by round and report median per-pair deltas."""
from statistics import median
from pathlib import Path
import re,sys

root = Path(sys.argv[1])
group = sys.argv[2]
stock_logs = sorted(root.glob(f'{group}-stock-*.log'))
if not stock_logs:
    raise SystemExit(f'no stock logs for {group}')

def read(p):
    data = {}
    for line in p.read_text().splitlines():
        if not line.startswith('Benchmark'):
            continue
        q=line.split()
        name=re.sub(r'-\d+$','',q[0])
        data[name]=tuple(float(q[q.index(unit)-1]) if unit in q else 0.0 for unit in ('ns/op','B/op','allocs/op','cpu-ns/op'))
    if not data:
        raise ValueError(f'empty or failed benchmark tape {p}')
    return data

prefix=f'{group}-'
cand = sorted({r.name.removeprefix(prefix).rsplit('-',1)[0] for r in root.glob(f'{group}-*-*.log')
               if r.name.rsplit('-',1)[-1].removesuffix('.log').isdigit()}-{'stock'})
print('candidate\tbenchmark\tpairs\tstock_ns\tnew_ns\tns_paired_pct\tfaster_pairs\tstock_B\tnew_B\tstock_allocs\tnew_allocs\tcpu_paired_pct\tcpu_faster_pairs')
for variant in cand:
    pairs=[]
    for path in stock_logs:
        seq=path.name.rsplit('-',1)[-1]
        alt=root/f'{prefix}{variant}-{seq}'
        if alt.is_file():
            pairs.append((read(path),read(alt)))
    if not pairs:
        continue
    for name in sorted(pairs[0][0].keys() & pairs[0][1].keys()):
        x=[p[0][name] for p in pairs]
        y=[p[1][name] for p in pairs]
        xm,ym=[tuple(median(x[i] for x in l) for i in range(4)) for l in (x,y)]
        delta=100*median((y[0]-x[0])/x[0] for x,y in zip(x,y))
        win=sum(y[0]<x[0] for x,y in zip(x,y))
        cc=[(a[3],b[3]) for a,b in zip(x,y) if a[3]>0 and b[3]>0]
        cpu=f'{100*median((b-a)/a for a,b in cc):.2f}\t{sum(b<a for a,b in cc)}' if cc else '-\t-'
        print(f"{variant}\t{name}\t{len(pairs)}\t{xm[0]:.3f}\t{ym[0]:.3f}\t{delta:.2f}\t{win}\t{xm[1]:.0f}\t{ym[1]:.0f}\t{xm[2]:.0f}\t{ym[2]:.0f}\t{cpu}")
