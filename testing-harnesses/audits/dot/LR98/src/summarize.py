#!/usr/bin/env python3
from pathlib import Path
from collections import defaultdict
from statistics import median
import sys
print("receipt\tjobs\tmode\tn\tpaired_wall\twall_ms\tcpu_ms\tallocated_B\trequest_B\tread_calls")
for p in map(Path,sys.argv[1:]):
 d=defaultdict(dict)
 for l in p.read_text().splitlines():
  a=l.split()
  if a and a[0]=='LR98SCAN':d[a[2],a[3]][a[4]]=tuple(map(int,a[5:]))
 for j in ('1','2'):
  v=[q for k,q in d.items() if k[0]==j]
  if not v:continue
  for m in sorted(v[0]):
   vals=[median(q[m][i] for q in v) for i in range(5)]
   print(p.stem,j,m,len(v),f"{median(q[m][0]/q['base'][0] for q in v):.3f}",f'{vals[0]/1e6:.3f}',f'{vals[1]/1e6:.3f}',*[round(x) for x in vals[2:]],sep='\t')
