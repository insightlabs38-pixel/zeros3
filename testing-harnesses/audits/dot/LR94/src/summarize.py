#!/usr/bin/env python3
from pathlib import Path
from collections import defaultdict
from statistics import median
import sys
print('receipt\twidth\tn\tpaired_elapsed\tpaired_alloc\tpaired_reads\tpaired_stored_read\tbytes_saved\tregressions')
for p in map(Path,sys.argv[1:]):
 cells=defaultdict(dict)
 pack={}
 for line in p.read_text().splitlines():
  r=line.split()
  if not r or r[0]!='LR94ONE': continue
  c,rep,k=r[1],int(r[2]),int(r[3])
  cells[c,rep][k]=tuple(map(int,r[4:]))
  assert (c,k) not in pack or pack[c,k]==int(r[8])
  pack[c,k]=int(r[8])
 for k in (3,6,9):
  pairs=[(v[0],v[k]) for v in cells.values() if 0 in v and k in v]
  cs=[c for c in {j[0] for j in pack} if (c,0) in pack and (c,k) in pack]
  print(p.stem,k,len(pairs),*[f'{median(b[i]/a[i] for a,b in pairs if a[i]):.4f}' for i in range(4)],
        sum(pack[c,0]-pack[c,k] for c in cs),sum(pack[c,k]>pack[c,0] for c in cs),sep='\t')
