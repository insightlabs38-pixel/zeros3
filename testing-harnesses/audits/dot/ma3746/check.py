from collections import defaultdict
from pathlib import Path
from statistics import median
import json,re
p=Path(__file__).resolve().parent/'raw'
seen={}; rows=defaultdict(dict)
for r in range(3):
 for a in range(3):
  f=p/f'r{r}-m{a}.log'
  for line in f.read_text().splitlines():
   d=dict(re.findall(r'(w+)=([^s]+)',line))
   if 'MA3746 fixture' in line:seen[r,a]=d
   if 'MA3746 price' in line:
    key=tuple(d[k] for k in ('transport','reset','shape','size'))
    rows[key].setdefault((r,a),[]).append((int(d['ns']),int(d['bytes'])))
assert len(rows)==20 and len(seen)==9 and all(x==seen[0,0] for x in seen.values())
out={}
for k,r in sorted(rows.items()):
 assert set(r)==set(seen) and len({len(v) for v in r.values()})==1
 sm=lambda a,i:median(n[i] for t in range(3) for n in r[t,a])
 med=lambda t,a,i:median(n[i] for n in r[t,a])
 out['/'.join(k)]={'arms': [[sm(a,i) for i in range(2)] for a in range(3)],'candidate_beats_both_medians':[sum(med(t,1,i)<min(med(t,0,i),med(t,2,i)) for t in range(3)) for i in range(2)]}
print(json.dumps({'fixture':seen[0,0],'metrics':out},sort_keys=True,indent=2))
