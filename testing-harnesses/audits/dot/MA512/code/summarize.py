#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import re
import sys

def parse(path):
    parts=[]
    data=defaultdict(list)
    fixtures={}
    for line in path.read_text().splitlines():
        if line=='PASS':
            assert len(fixtures)==4
            assert len(data)==8 and all(len(v)==4 for v in data.values())
            parts.append((data,fixtures))
            data=defaultdict(list);fixtures={}
            continue
        if 'MA495 ' not in line:continue
        x=dict(re.findall(r'(\w+)=(\S+)',line))
        if 'rep' in x:fixtures[x['file']]=tuple(x[k] for k in ('input','rep','recipe','bytes'))
        if 'reads' in x:
            rows=data[(x['file'],x['mode'])]
            assert x['reads']=="72" and int(x['repeat'])==len(rows)
            rows.append(tuple(int(x[k]) for k in ('cpu_ns_op','allocation_B_op','allocs_op','gc')))
    assert len(parts)==2
    assert parts[0][1]==parts[1][1]
    return parts

d=Path(sys.argv[1]);a=parse(d/'base.log')
print('variant\tfile\tmode\tmetric\tbase_median\tvariant_median\tpair1_ratio\tpair2_ratio')
for label in ('ordinal','alias'):
    b=parse(d/f'{label}.log')
    assert a[0][1]==b[0][1]
    for key in sorted(a[0][0]):
        for i,k in enumerate(('cpu_ns_op','allocation_B_op','allocs_op','gc')):
            v=[[r[i] for r in a[p][0][key]] for p in (0,1)]
            w=[[r[i] for r in b[p][0][key]] for p in (0,1)]
            ratios=[median(w[p])/median(v[p]) if median(v[p]) else 1 if not median(w[p]) else float('inf') for p in (0,1)]
            print(label,*key,k,median(v[0]+v[1]),median(w[0]+w[1]),*(round(r,6) for r in ratios),sep='\t')
