from pathlib import Path
from collections import defaultdict
from statistics import median
import sys
groups=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if "MA2327 row " not in l: continue
 v=dict(x.split("=",1) for x in l.partition("MA2327 row ")[2].split())
 k=v["source"],int(v["total"])
 r,m,w=[int(v[x]) for x in ("rep","mode","seq")]
 assert int(v["phase"])==w//3 and v["requests"]=="48" and (r,m,w) not in groups[k]
 groups[k][r,m,w]=v
assert len(groups)==4
for k,v in sorted(groups.items()):
 assert set(v)=={(r,m,w) for r in range(3) for m in range(5) for w in range(12)}
 for p in range(4):
  print(*k,"phase",p)
  for m in (0,1,2,3,4):
   ws=range(p*3,(p+1)*3)
   vals=[median(sum(int(v[r,m,w][f]) for w in ws) for r in range(3)) for f in ('gets','bytes','cpu','wall')]
   by_wave=[int(median(int(v[r,m,w]['bytes']) for r in range(3))) for w in ws]
   peak=max(int(v[r,m,w]['slice_cache_bytes']) for r in range(3) for w in ws)
   print("arm",m,"gets bytes cpu wall",*vals,"bytes by wave",*by_wave,"peak",peak)
