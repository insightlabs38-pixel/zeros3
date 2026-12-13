import json,re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median
rx=re.compile(r"\b(\w+)=(\w+)")
t=defaultdict(dict)
for ln in Path(sys.argv[1]).read_text().splitlines():
 if "MA2786 lane=" not in ln:continue
 d=dict(rx.findall(ln));k=(d.pop("arm"),d.pop("pair"));a=t[d.pop("lane")]
 assert k not in a;a[k]=d
assert set(t)=={"default","windowed"}
out={}
failed=False
for lane,r in sorted(t.items()):
 assert len(r)==24
 for k in ("requests","bytes","trace","windows"):
  assert len({x[k] for x in r.values()})==1,(lane,k)
 assert all(x["trace"]=="false" and x["bytes"]=="334880" for x in r.values())
 a=[r["owner",str(i)] for i in range(8)]; stats={}
 for arm in ("placebo","primary"):
  b=[r[arm,str(i)] for i in range(8)]; stats[arm]={}
  for key in ("wall","cpu","alloc"):
   x,y=([int(d[key]) for d in z] for z in (a,b))
   stats[arm][key]=dict(base=x,variant=y,base_med=median(x),variant_med=median(y),ratio=median([j/i for i,j in zip(x,y)]),losses=sum(j>i for i,j in zip(x,y)))
 def loss(v):return v["ratio"]>1.08 and v["losses"]>=6
 bad=[k for k in ("wall","cpu") if loss(stats["primary"][k]) and not loss(stats["placebo"][k])]
 failed|=bool(bad)
 out[lane]=dict(measures=stats,failed_gate=bad)
print(json.dumps({"admitted":not failed,"lanes":out},indent=2,sort_keys=True))
