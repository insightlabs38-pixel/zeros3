from collections import defaultdict
from pathlib import Path
from statistics import median
import re
g=defaultdict(lambda:defaultdict(list))
for l in Path('ma744/raw/matrix.log').read_text().splitlines():
 if ' MA744Open ' not in l and ' MA744Scan ' not in l:continue
 d=dict(re.findall(r'(\w+)=([^ ]+)',l))
 lane=d.get('lane','open')
 g[(lane,int(d['depth']))][int(d['round'])].append(d)
for k,rounds in g.items():
 assert len(rounds)==9 and all(len(v)==3 for v in rounds.values())
 parts=[]
 for m in ('cpu_us','wall_us','alloc_B'):
  if m not in next(iter(rounds.values()))[0]:continue
  rs=[]
  for v in rounds.values():
   a=median(int(x[m]) for x in v if x['fast']=='true')
   b=median(int(x[m]) for x in v if x['fast']=='false')
   rs.append(a/b)
  parts.append(f'{m}={median(rs):.3f} ({sum(x<1 for x in rs)}/9) [{min(rs):.3f},{max(rs):.3f}]')
 print(*k,*parts)
