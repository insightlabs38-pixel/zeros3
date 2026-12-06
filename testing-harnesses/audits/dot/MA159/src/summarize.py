#!/usr/bin/env python3
from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
print("receipt\tcohort\tarm\tn\tpaired_elapsed\trequest_B\tread_calls\tallocated_B")
for p in map(Path,sys.argv[1:]):
 d=defaultdict(list)
 for line in p.read_text().splitlines():
  f=line.split()
  if f and f[0]=='MA159PROOF':d[f[1],int(f[3])].append(tuple(map(int,f[5:])))
 for (k,c),v in d.items():
  b=d[k,-1]
  assert len(b)==len(v)
  print(p.stem,k,c,len(v),f'{median(y[2]/x[2] for x,y in zip(b,v)):.3f}',*[round(median(m[i] for m in v)) for i in (0,1,3)],sep='\t')
