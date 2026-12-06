#!/usr/bin/env python3
from collections import defaultdict
from statistics import median
from pathlib import Path
import sys
print('receipt\ttype\tcondition\tvariant\tn\treturned_ms\tdrained_ms\tattempts\tdecode_calls\tGETs\tGET_bytes')
for p in map(Path,sys.argv[1:]):
 d=defaultdict(list)
 for line in p.read_text().splitlines():
  f=line.split()
  if not f:continue
  if f[0]=="LR95WIRE":
   ns,ds,attempts,decodes,gets=map(int,f[4:9]); d[f[0],f[1],f[3]].append((ns,ds,attempts,decodes,gets,-1))
  if f[0]=="LR95COPY":
   ns,ds,attempts,gets=map(int,f[4:8])
   d[f[0],f[1],f[3]].append((ns,ds,attempts,-1,gets,int(f[9]) if len(f)>9 else -1))
 for (a,b,c),rows in sorted(d.items()):
  vals=[median(x[i] for x in rows) for i in range(6)]
  print(p.stem,a,b,c,len(rows),*(f'{v/1e6:.4f}' if i<2 else (v if v>=0 else '') for i,v in enumerate(vals)),sep='\t')
