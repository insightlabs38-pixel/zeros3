#!/usr/bin/env python3
import collections, statistics, sys
from pathlib import Path
print('receipt\tmode\tcells\tregret_B\tworst_B\tmedian_ms')
for path in map(Path,sys.argv[1:]):
    d=collections.defaultdict(list)
    for line in path.read_text().splitlines():
        r=line.split()
        if not r: continue
        if r[0]=='MA156ORACLE':
            d['expanded-baseline'].append((int(r[4]),None))
        if r[0]=='MA156RANK':
            d[r[2]].append((int(r[4]),int(r[6])))
    for name,rows in d.items():
        ns=[v for _,v in rows if v is not None]
        print(path.stem,name,len(rows),sum(r[0] for r in rows),max(r[0] for r in rows),
              f'{statistics.median(ns)/1e6:.3f}' if ns else '',sep='\t')
