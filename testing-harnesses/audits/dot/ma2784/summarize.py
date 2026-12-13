import json,re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median
rx=re.compile(r"\b(\w+)=([\w-]+)")
def get(p):
 t=defaultdict(dict)
 for ln in Path(p).read_text().splitlines():
  if "MA2784 lane=" not in ln:continue
  d=dict(rx.findall(ln));k=(d.pop("arm"),d.pop("pair"));s=t[d.pop("lane")];assert k not in s;s[k]=d
 assert set(t)=={"default","windowed"}
 return t
def exact(r):
 result={}
 for k in ("requests","result_bytes"):
  v={x[k] for x in r.values()};assert len(v)==1,(k,v);result[k]=v.pop()
 return result
c=get(sys.argv[2]);d=get(sys.argv[1]);out={}
for lane,r in sorted(d.items()):
 ctr=c[lane];assert len(r)==32 and len(ctr)==4
 ex=exact(r);assert ex==exact(ctr)
 assert all(v["count"]=="false" for v in r.values()) and all(v["count"]=="true" for v in ctr.values())
 counters={arm:{k:int(ctr[arm,"count"][k]) for k in ("levels","windows")} for arm in ("stock","lazy","primary","both")}
 assert all((v["windows"]>0)==(lane=="windowed") for v in counters.values())
 a=[r["stock",str(i)] for i in range(8)]
 stats={}
 for arm in ("lazy","primary","both"):
  b=[r[arm,str(i)] for i in range(8)]
  def stat(k):
   x,y=([int(v[k]) for v in z] for z in (a,b))
   return dict(stock=x,other=y,stock_med=median(x),other_med=median(y),ratio=median([j/i for i,j in zip(x,y)]),losses=sum(j>i for i,j in zip(x,y)))
  stats[arm]={m:stat(m) for m in ("wall","cpu","alloc")}
 out[lane]=dict(exact=ex,counters=counters,measures=stats)
print(json.dumps(out,indent=2,sort_keys=True))
