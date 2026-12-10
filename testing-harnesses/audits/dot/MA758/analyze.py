from collections import defaultdict
from pathlib import Path
from statistics import median
import re
g=defaultdict(lambda:defaultdict(dict))
for l in Path('ma758/raw/matrix.log').read_text().splitlines():
 if ' MA758 case=' not in l:continue
 d=dict(re.findall(r'(\w+)=([^ ]+)',l))
 g[d['case']][int(d['round'])][int(d['arm'])]=d
for k,rounds in g.items():
 assert len(rounds)==9 and all(len(v)==3 for v in rounds.values())
 for a in (1,2):
  vals=[]
  for m in ('cpu_us','wall_us','alloc_B'):
   xs=[int(v[a][m])/int(v[0][m]) for v in rounds.values() if int(v[0][m])]
   vals.append(f'{m}={median(xs):.3f} ({sum(x<1 for x in xs)}/9) [{min(xs):.3f},{max(xs):.3f}]')
  first=rounds[0][a]
  print(k,a,*vals, f"hits={first['hits']}/{first['reads']} max_est_B={first['max_est_B']}")
