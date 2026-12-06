#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import csv,sys
rows=defaultdict(list)
for x in sys.argv[1:]:
    p=Path(x)
    m=p.stem.removeprefix('bench-')
    for l in p.read_text().splitlines():
        if l.startswith('BenchmarkMA124/'):
            name,iters,ns,_,bandwidth,_,b,_,alloc,_=l.split()
            rows[name,m].append((int(ns),float(bandwidth),int(b),int(alloc)))
w=csv.writer(sys.stdout,delimiter='\t',lineterminator='\n')
w.writerow(('shape','lane','samples','ns','MiB_decimal_s','B','allocs','ns_ratio_base','B_ratio_base','allocs_delta_base'))
for (shape,m),v in sorted(rows.items()):
    q=[median(c) for c in zip(*v)]
    b=[median(c) for c in zip(*rows[shape,'base'])]
    w.writerow((shape.removeprefix("BenchmarkMA124/"),m,len(v),*q,f'{q[0]/b[0]:.5f}',f'{q[2]/b[2]:.5f}',q[3]-b[3]))
