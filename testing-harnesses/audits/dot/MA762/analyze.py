from collections import defaultdict
from pathlib import Path
from statistics import median
import re
g=defaultdict(lambda:defaultdict(dict))
for l in Path('ma762/raw/matrix.log').read_text().splitlines():
 if ' MA762 case=' not in l:continue
 d=dict(re.findall(r'(\w+)=([^ ]+)',l))
 g[d['case']][int(d['round'])][int(d['arm'])]=d
for k, rounds in g.items():
 assert len(rounds)==9 and all(len(v)==4 for v in rounds.values())
 for a,b in [(1,0),(2,0),(3,0),(3,1)]:
  vals=[]
  for m in ('cpu_us','wall_us','alloc_B'):
   xs=[int(v[a][m])/int(v[b][m]) for v in rounds.values() if int(v[b][m])]
   vals.append(f'{m}={median(xs):.3f} ({sum(x<1 for x in xs)}/9) [{min(xs):.3f},{max(xs):.3f}]')
  retention=[(int(v[a]["retained_B"])-int(v[b]["retained_B"]))/1024 for v in rounds.values()]
  hit=rounds[0][a]
  print(k,a,b,*vals,f"hold_delta_KiB={median(retention):.1f} [{min(retention):.1f},{max(retention):.1f}] hits={hit['hits']}/{hit['reads']}")
