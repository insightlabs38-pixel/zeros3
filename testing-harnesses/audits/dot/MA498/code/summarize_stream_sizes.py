#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import math
import re
import sys

def parse(l):
    group=defaultdict(list); p=0; paths=defaultdict(dict)
    for ln in l.read_text().splitlines():
        if ln.startswith("ok"):
            p+=1
        if 'MA492 input=' in ln or 'MA498 file=' in ln:
            kv=dict(re.findall(r'(\w+)=(\S+)',ln))
            if 'rep' in kv:
                paths[p][kv['file']]=tuple(kv[a] for a in ('input','recipe','rep'))
                continue
            group[p,kv['file'],int(kv['n'])].append([int(kv[x]) for x in ('reads','cpu_ns_op','wall_ns_op','alloc_B_op','allocs_op','gc')])
    assert p==2 and all(len(x)==3 for x in group.values()) and paths[0]==paths[1] and len(paths[0])==5
    return group,paths

out={}
for l in ('base','small'):out[l]=parse(Path(sys.argv[1])/f'{l}.bench.log')
base,bp=out['base']; cand,cp=out['small'];assert base.keys()==cand.keys() and bp==cp
print('exact_measured',sum(s[0] for r in base.values() for s in r)*2,file=sys.stderr)
print('file\tlen\tmetric\tbase_median\tcandidate_median\tpair1_ratio\tpair2_ratio')
for k in sorted({q[1:] for q in base}):
    for n,m in enumerate(('cpu_ns_op','wall_ns_op','alloc_B_op','allocs_op','gc'),1):
        a=[[x[n] for x in base[p,*k]] for p in (0,1)]
        b=[[x[n] for x in cand[p,*k]] for p in (0,1)]
        ratios=[round(median(b[p])/median(a[p]),6) if median(a[p]) else (1.0 if not median(b[p]) else math.inf) for p in (0,1)]
        print(*k,m,median(sum(a,[])),median(sum(b,[])),*ratios,sep='\t')
