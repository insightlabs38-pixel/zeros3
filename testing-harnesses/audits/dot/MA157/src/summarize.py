#!/usr/bin/env python3
from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
print("receipt\tkind\tcontext\tmode\treps\tmedian_loads\tmedian_ms\tallocated_B_or_GETs")
for p in map(Path,sys.argv[1:]):
 d=defaultdict(list)
 for l in p.read_text().splitlines():
  r=l.split()
  if not r: continue
  if r[0]=='MA157LOCAL': d[r[0],r[2],r[1]].append(tuple(map(int,r[4:])))
  if r[0]=='MA157WARM': d[r[0],r[2],r[1]].append((int(r[5]),int(r[4]),0))
  if r[0]=='MA157REMOTE': d[r[0],r[1]+':'+r[2],r[3]].append(tuple(map(int,r[4:])))
 for (k,c,m),rows in d.items():
  values=[median(x[i] for x in rows) for i in range(3)]
  print(p.stem,k,c,m,len(rows),values[0],f'{values[1]/1e6:.4f}',values[2],sep="\t")
