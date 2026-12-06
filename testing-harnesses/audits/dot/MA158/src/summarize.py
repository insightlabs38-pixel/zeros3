#!/usr/bin/env python3
from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
root=Path(sys.argv[1]); rows=defaultdict(dict)
print('stage\tcase\twidth_or_workers\tarm\tn\tpaired_elapsed\tmedian_alloc_B\tmedian_base_B')
for p in sorted(root.glob('native-*-*.log')):
 mode,rep=p.stem.split('-')[1:]
 for line in p.read_text().splitlines():
  f=line.split()
  if f and f[0]=='MA158NATIVE':
   rows['native',f[1],f[2],rep,f[3]][mode]=(int(f[5]),int(f[6]))
r=0
for line in (root/'lean.log').read_text().splitlines():
 if line.startswith('=== RUN'): r+=1
 f=line.split()
 if f and f[0]=='MA158LEAN':
  rows['warm',f[1]+' keys',f[2],r,f[3]][{'0':'base','1':'hot','2':'lean'}[f[4]]]=(int(f[5]),int(f[6]))
groups=set(k[:3] for k in rows)
for g in sorted(groups):
 for m in ('virtual','common','lean','hot'):
  p=[(v['base'],v[m]) for k,v in rows.items() if k[:3]==g and 'base' in v and m in v]
  if not p:continue
  print(*g,m,len(p),f'{median(b[0]/a[0] for a,b in p):.3f}',round(median(b[1] for a,b in p)),round(median(a[1] for a,b in p)),sep='\t')
