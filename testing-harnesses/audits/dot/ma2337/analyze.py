from pathlib import Path
from collections import defaultdict
from statistics import median
import sys
groups=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if "MA2337 row " not in l: continue
 v=dict(x.split("=",1) for x in l.partition("MA2337 row ")[2].split())
 k=v["source"],int(v["total"])
 r,m,w=[int(v[x]) for x in ("rep","mode","seq")]
 assert int(v["phase"])==w//3 and v["requests"]=="48" and (r,m,w) not in groups[k]
 groups[k][r,m,w]=v
assert len(groups)==4
for k,v in sorted(groups.items()):
 assert set(v)=={(r,m,w) for r in range(3) for m in range(3) for w in range(12)}
 for p in range(4):
  print(*k,"phase",p)
  for m in (0,1,2):
   ws=range(p*3,(p+1)*3)
   vals=[median(sum(int(v[r,m,w][f]) for w in ws) for r in range(3)) for f in ('gets','bytes','cpu','wall')]
   by_wave=[int(median(int(v[r,m,w]['bytes']) for r in range(3))) for w in ws]
   peak=max(int(v[r,m,w]['slice_cache_bytes']) for r in range(3) for w in ws)
   print("arm",m,"gets bytes cpu wall",*vals,"bytes by wave",*by_wave,"peak",peak)
 print(" across all phases")
 for m in (2,1):
  for f in ('gets','bytes','cpu','wall'):
   sums=lambda a:[sum(int(v[r,a,w][f]) for w in range(12)) for r in range(3)]
   actual=sums(m)
   a0,a2=sums(0),sums(2)
   print("arm",m,f,median(actual), "paired vs 0 and 2", *(round(median(x/y for x,y in zip(actual,b)),3) for b in (a0,a2)))
