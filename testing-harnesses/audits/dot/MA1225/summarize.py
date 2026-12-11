from pathlib import Path
from statistics import median
from collections import defaultdict
import re
m=defaultdict(dict)
p=Path(__file__).resolve().parent/'raw/focused.log'
for line in p.read_text().splitlines():
 if 'chunkcache=' not in line:continue
 d=dict(re.findall(r'(\w+)=([^ ]+)',line[line.index('chunkcache='):]))
 cache,lane=d.pop('chunkcache'),d.pop('lane')
 key=(cache,lane,int(d['pair']))
 mode=int(d['mode'])
 assert mode not in m[key]
 m[key][mode]={k:int(v) for k,v in d.items()}
assert len(m)==30 and all(set(v)=={0,1,2} for v in m.values())
print('signed exact (timed):',sum(a['signed'] for t in m.values() for a in t.values()))
for cache in ('false','true'):
 for lane in ('same','pair','rotate'):
  for mode in (0,1,2):
   xs=[m[cache,lane,i] for i in range(5)]; c=[x[mode] for x in xs]
   print(cache,lane,mode,*[f'{k}={median([q[k] for q in c])}' for k in ['hits','tail','second','rows','gets','wire']],
   *[f'{k}={median(x[mode][k]/x[0][k] for x in xs):.4f}({sum(x[mode][k]<x[0][k] for x in xs)}/5)' for k in ['cpu','wall','alloc']])
