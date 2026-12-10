from collections import defaultdict
from pathlib import Path
from statistics import median
import re
g=defaultdict(lambda:defaultdict(dict))
for l in Path("ma737/raw/matrix.log").read_text().splitlines():
 if ' MA737 checkpoint=' not in l:continue
 d=dict(re.findall(r'(\w+)=([^ ]+)',l))
 g[(d["checkpoint"],d["depth"])][int(d["round"])][int(d["arm"])]=d
for k,rounds in g.items():
 assert len(rounds)==9 and all(len(v)==4 for v in rounds.values())
 for a,b in [(1,0),(2,0),(3,0),(3,1),(3,2)]:
  print(*k,a,b,end=' ')
  for m in ('cpu_us','wall_us','alloc_B','history_B','history_mallocs'):
   vals=[(int(v[a][m]),int(v[b][m])) for v in rounds.values()]
   xs=[x/y for x,y in vals if y]
   if xs: print(f"{m} {median(x for x,y in vals):g}/{median(y for x,y in vals):g}={median(xs):.3f}({sum(x<1 for x in xs)}/9)",end='; ')
  print()
