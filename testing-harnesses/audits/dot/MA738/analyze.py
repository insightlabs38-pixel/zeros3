from collections import defaultdict
from pathlib import Path
from statistics import median
import re
g=defaultdict(lambda:defaultdict(list))
for l in Path('ma738/raw/matrix.log').read_text().splitlines():
 if ' MA738 tail=' not in l:continue
 d=dict(re.findall(r'(\w+)=([^ ]+)',l))
 g[(d['tail'],d['checkpoint'],d['cohort'],int(d['page']))][int(d['round'])].append(d)
for k,rounds in g.items():
 assert len(rounds)==7 and all(len(v)==3 for v in rounds.values())
 parts=[]
 for m in ('cpu_us','wall_us','alloc_B'):
  rs=[]
  for v in rounds.values():
   a=median(int(x[m]) for x in v if x['fast']=='true')
   b=median(int(x[m]) for x in v if x['fast']=='false')
   if b:rs.append(a/b)
  if rs:parts.append(f'{m}={median(rs):.3f} ({sum(x<1 for x in rs)}/7) [{min(rs):.3f},{max(rs):.3f}]')
 print(*k,*parts)
