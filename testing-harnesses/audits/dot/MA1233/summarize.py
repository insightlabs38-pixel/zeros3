from pathlib import Path
from statistics import median
from collections import defaultdict
import re
m=defaultdict(dict)
for line in (Path(__file__).resolve().parent/'raw/focused.log').read_text().splitlines():
 if 'chunk_cache=' not in line:continue
 d=dict(re.findall(r'(\w+)=([^ ]+)',line[line.index('lane='):]))
 key=(d.pop('lane'),d.pop('chunk_cache'),int(d['pair']))
 mode=int(d['mode']); assert mode not in m[key]
 m[key][mode]={k:int(v) for k,v in d.items()}
assert len(m)==36 and all(set(v)=={0,1,2} for v in m.values())
for lane in ('raw','blocked','native'):
 for cache in ('true','false'):
  v=[m[lane,cache,i] for i in range(6)]
  print(lane,cache,'median_stock_borrow',*[f'{k}={median([x[0][k] for x in v])}/{median([x[1][k] for x in v])}' for k in ['opens','loans','mismatch','gets','wire']])
  for k in ('cpu','wall','alloc','mallocs'):
   y=[x[1][k]/x[0][k] for x in v]; aa=[x[2][k]/x[0][k] for x in v]
   print(k,f'{median(y):.4f}',f'({min(y):.4f}..{max(y):.4f})',f'{sum(z<1 for z in y)}/6',f'A/A median {median(aa):.4f}',f'({min(aa):.4f}..{max(aa):.4f})')
  print('traffic_differing_triples',sum(len({(a['gets'],a['wire']) for a in t.values()})!=1 for t in v))
