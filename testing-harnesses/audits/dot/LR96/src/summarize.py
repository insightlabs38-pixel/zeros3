#!/usr/bin/env python3
import sys
from pathlib import Path
from collections import defaultdict
from statistics import median
root=Path(sys.argv[1])
print('cohort\tcase\trange_B\tmode\tn\tpaired_elapsed\tbase_median_alloc_B\tmode_median_alloc_B')
for cohort,pat,base in [('fresh','n-*-*.log','stock'),('recheck','compare-*-*.log','base')]:
 d=defaultdict(dict)
 for p in sorted(root.glob(pat)):
  m,rep=p.stem.split('-')[1:]
  for l in p.read_text().splitlines():
   r=l.split()
   if r and r[0]=='MA158NATIVE':
    d[r[1],r[2],rep,r[3]][m]=tuple(map(int,r[5:]))
 for key in sorted({k[:2] for k in d}):
  for m in ('virtual','copy','prev','both'):
   v=[(a[base],a[m]) for k,a in d.items() if k[:2]==key and base in a and m in a]
   if not v:continue
   print(cohort,*key,m,len(v),f'{median(b[0]/a[0] for a,b in v):.3f}',round(median(a[1] for a,b in v)),round(median(b[1] for a,b in v)),sep='\t')
