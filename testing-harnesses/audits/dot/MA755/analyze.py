from collections import defaultdict
from pathlib import Path
from statistics import median
import re
g=defaultdict(lambda:defaultdict(dict))
for l in Path('ma755/raw/matrix.log').read_text().splitlines():
 if ' MA755 paged=' not in l:continue
 d=dict(re.findall(r'(\w+)=([^ ]+)',l))
 g[(d['paged'],int(d['rows']))][int(d['round'])][int(d['size'])]=d
for k,rounds in g.items():
 assert len(rounds)==9 and all(len(v)==4 for v in rounds.values())
 for sz in (256,2048,4096):
  vals=[]
  for m in ('cpu_us','wall_us','alloc_B'):
   xs=[int(v[sz][m])/int(v[0][m]) for v in rounds.values() if int(v[0][m])]
   vals.append(f'{m}={median(xs):.3f} ({sum(x<1 for x in xs)}/9)' if xs else m+'=N/A')
  print(*k,sz,*vals)
