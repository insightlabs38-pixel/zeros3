#!/usr/bin/env python3
from pathlib import Path
from statistics import median
from collections import defaultdict
import re,sys
rows=defaultdict(list); ident={}
for p in sorted(Path(sys.argv[1]).glob('pin-*.log')):
 pin=p.stem.split('-')[-1]
 raw=p.read_text();assert '\nPASS\n' in raw
 for l in raw.splitlines():
  if ' LR284 file=' not in l: continue
  d=dict(re.findall(r'(\w+)=(\S+)',l));f=d['file']
  if 'input' in d:
   id_=(d['input'],d['root'])
   assert ident.setdefault(f,id_)==id_
   continue
  key=(pin,f,d['shape'],d['comb'],int(d['batch']),d['mode'])
  assert int(d['exact'])==key[-2]
  assert int(d['cycle'])==len(rows[key])
  rows[key].append(tuple(int(d[k]) for k in ('cpuNS','allocB','allocs','intervals','parses','comps','bytes','nodes','pages')))
assert len(ident)==4 and len(rows)==2*4*2*2*4*4
assert all(len(r)==6 for r in rows.values())
print('pin\tfile\tshape\tcomb\tn\tbaseCPU\tprepCPU\taliasCPU\toriginalCPU\tprepRelBaseAlias\tprepHeapRel\tprepAllocRel\tintervals\tparsesBefore\tparsesAfter\tcomponentRequests\tcomponentBytes\tnodes\tpages\tinputSHA\trootID')
for k in sorted(rows):
 if k[-1]!='prepared':continue
 m={a:rows[k[:-1]+(a,)] for a in ('prepared','reparse','alias','native')}
 assert len({r[3] for v in m.values() for r in v})==1
 assert len({r[5:] for a,v in m.items() if a!='native' for r in v})==1
 v={a:list(map(median,zip(*rs))) for a,rs in m.items()}
 alias=[median(t[i] for a in ('reparse','alias') for t in m[a]) for i in range(3)]
 b,p,y,n=[v[a] for a in ('reparse','prepared','alias','native')]
 assert p[4]==1 and b[4]==b[3]
 print(*k[:-1],int(b[0]),int(p[0]),int(y[0]),int(n[0]),*(round(p[i]/alias[i],6) for i in range(3)),int(p[3]),int(b[4]),int(p[4]),*map(int,p[5:]),*ident[k[1]],sep='\t')
