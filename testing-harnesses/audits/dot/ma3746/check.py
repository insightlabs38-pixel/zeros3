from collections import defaultdict
from pathlib import Path
from statistics import median
import json,re
p=Path(__file__).resolve().parent/'raw'
seen={}; rows=defaultdict(dict); geometry=defaultdict(dict)
for r in range(3):
 for a in range(3):
  f=p/f'r{r}-m{a}.log'
  for line in f.read_text().splitlines():
   d=dict(token.split('=',1) for token in line.split() if '=' in token)
   if 'MA3746 fixture' in line:seen[r,a]=d
   if 'MA3746 geometry' in line:geometry[d['shape']][r,a]=d
   if 'MA3746 price' in line:
    key=tuple(d[k] for k in ('transport','reset','shape','size'))
    rows[key].setdefault((r,a),[]).append((int(d['ns']),int(d['bytes'])))
assert len(rows)==20 and len(seen)==9 and all(x==seen[0,0] for x in seen.values())
assert len(geometry)==5 and all(set(v)==set(seen) and all(x==v[0,0] for x in v.values()) for v in geometry.values())
out={}
for k,r in sorted(rows.items()):
 assert set(r)==set(seen) and len({len(v) for v in r.values()})==1
 sm=lambda a,i:median(n[i] for t in range(3) for n in r[t,a])
 med=lambda t,a,i:median(n[i] for n in r[t,a])
 out['/'.join(k)]={'arms': [[sm(a,i) for i in range(2)] for a in range(3)],'candidate_beats_both_medians':[sum(med(t,1,i)<min(med(t,0,i),med(t,2,i)) for t in range(3)) for i in range(2)]}
print(json.dumps({'fixture':seen[0,0],'geometry':{k:v[0,0] for k,v in geometry.items()},'metrics':out},sort_keys=True,indent=2))
