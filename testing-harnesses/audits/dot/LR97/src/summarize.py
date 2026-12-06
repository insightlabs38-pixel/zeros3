#!/usr/bin/env python3
from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
root=Path(sys.argv[1])
print("receipt\tjobs\tmode\tn\tpaired_batch\tpaired_p95_release\tpaired_alloc\tpaired_cpu")
actual=defaultdict(dict)
for p in sorted(root.glob('actual-*-*.log')):
 m,run=p.stem.split('-')[1:]
 for ln in p.read_text().splitlines():
  f=ln.split()
  if f and f[0]=='LR97OPEN':actual[f[1],run,f[2]][m]=[int(x) for x in f[3:]]
for n in ('1','4','12','24'):
 rows=[v for k,v in actual.items() if k[0]==n and len(v)==2]
 print("actual",n,"cap",len(rows),*[f"{median(v['cap'][i]/v['base'][i] for v in rows):.3f}" for i in range(3)],'',sep='\t')
for p in sorted(root.glob('strict-*.log')):
 d=defaultdict(dict)
 for ln in p.read_text().splitlines():
  f=ln.split()
  if f and f[0]=='LR97STRICT':d[f[2],f[3]][f[4]]=tuple(map(int,f[5:]))
 for n in ('1','4','12','24'):
  rows=[v for k,v in d.items() if k[0]==n]
  for m in ('one-per-worker','global-credit','serial','admit','partial'):
   print(p.stem,n,m,len(rows),*[f"{median(v[m][i]/v['selected'][i] for v in rows):.3f}" for i in (0,4,2,5)],sep='\t')
