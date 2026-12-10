import re
from pathlib import Path
from collections import defaultdict
from statistics import median
g=defaultdict(lambda:defaultdict(dict))
for l in Path('ma730/raw/matrix.log').read_text().splitlines():
 if ' MA730 _skip_ ' in l: print(l.split(' MA729 ')[1])
 if ' MA730 profile ' not in l:continue
 d=dict(re.findall(r'(\w+)=([^ ]+)',l))
 g[d['suite']][int(d['round'])][int(d['mode'])]=d
for k, rounds in g.items():
 assert len(rounds)==7
 for arm,base in [(1,0),(2,0),(2,1)]:
  for m in ('cpu_us','wall_us'):
   x=[int(r[arm][m])/int(r[base][m]) for r in rounds.values()]
   wins=sum(t<1 for t in x)
   print(k,arm,base,m,round(median(x),3),wins,round(min(x),3),round(max(x),3))
 print(k, 'max allocated B',max(int(v['alloc_B']) for r in rounds.values() for v in r.values()))
