from collections import defaultdict
from pathlib import Path
from statistics import median
import json,re
d=Path(__file__).resolve().parent/'raw'
rows=defaultdict(dict)
space=defaultdict(dict)
for r in range(3):
 for a in range(3):
  log=d/f'r{r}-m{a}.log'
  for l in log.read_text().splitlines():
   kv=dict(token.split('=',1) for token in l.split() if '=' in token)
   if 'MA3758 footprint' in l:space[kv['case']][r,a]=[int(kv[k]) for k in ('retained','entry','key')]
   if 'MA3758 price' in l:
    key=kv['case']+'/'+kv['cluster']
    rows[key].setdefault((r,a),[]).append([int(kv[k]) for k in ('ns','alloc')])
allarms={(r,a) for r in range(3) for a in range(3)}
assert len(rows)==4 and len(space)==2
out={}
for k,values in rows.items():
 assert set(values)==allarms and all(len(x)==5 for x in values.values())
 out[k]={'medians':[[median(v[j] for r in range(3) for v in values[r,a]) for j in range(2)] for a in range(3)],'nsBeatsBoth':sum(median(v[0] for v in values[r,1])<min(median(v[0] for v in values[r,0]),median(v[0] for v in values[r,2])) for r in range(3))}
mem={}
for k,v in space.items():
 assert set(v)==allarms
 mem[k]=[[median(v[r,a][j] for r in range(3)) for j in range(3)] for a in range(3)]
print(json.dumps({'heap_entry_key':mem,'time_alloc':out},sort_keys=True,indent=2))
