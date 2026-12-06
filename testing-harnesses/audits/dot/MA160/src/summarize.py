#!/usr/bin/env python3
from pathlib import Path
from collections import defaultdict
from statistics import median
import sys
root=Path(sys.argv[1])
print("receipt\tcase\tmode\tn\tpaired_elapsed\tallocated_B\tbase_alloc_B\trequest_B\tread_calls")
for p in sorted(root.glob('hash.log'))+sorted(root.glob('file.log')):
 d=defaultdict(dict)
 for ln in p.read_text().splitlines():
  f=ln.split()
  if f and f[0]=='MA160HASH':d[f[1],f[2]][f[3]]=tuple(map(int,f[4:]))
 for k in dict.fromkeys(x[0] for x in d):
  v=[q for x,q in d.items() if x[0]==k]
  for m in ('early','sized','small','direct','combined'):
   print(p.stem,k,m,len(v),f"{median(q[m][0]/q['base'][0] for q in v):.3f}",round(median(q[m][1] for q in v)),round(median(q['base'][1] for q in v)),round(median(q[m][2] for q in v)),round(median(q[m][3] for q in v)),sep='\t')
for p in sorted(root.glob('pair-*.log')):
 d=defaultdict(dict)
 for ln in p.read_text().splitlines():
  f=ln.split()
  if f and f[0]=='MA160PAIR':d[int(f[1])//2][f[2]]=tuple(map(int,f[3:5]))
 v=list(d.values())
 print(p.stem,"native-open","combined",len(v),f"{median(q['true'][0]/q['false'][0] for q in v):.3f}",round(median(q['true'][1] for q in v)),round(median(q['false'][1] for q in v)),'','',sep='\t')
