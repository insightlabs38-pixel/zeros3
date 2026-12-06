#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import csv,sys
d=defaultdict(list)
for fn in sys.argv[1:]:
    f=Path(fn)
    for l in f.read_text().splitlines():
        q=l.split()
        if q and q[0].startswith('BenchmarkMA125/'):
            mode=f.stem.removeprefix('bench-');cohort=q[0].split('/')[1].split('-')[0]
            d[cohort,mode].append(tuple(map(int,[q[2],q[6],q[8]])))
w=csv.writer(sys.stdout,delimiter='\t',lineterminator='\n')
w.writerow(('cohort','mode','samples','ns','allocated_bytes','allocations','ns_ratio_base','bytes_ratio_base'))
for (cohort,mode),x in sorted(d.items()):
    v=[median(a) for a in zip(*x)]
    b=[median(a) for a in zip(*d[cohort,'base'])]
    w.writerow((cohort,mode,len(x),*v,f'{v[0]/b[0]:.6f}',f'{v[1]/b[1]:.6f}'))
