import json,re,sys
from pathlib import Path
from statistics import median
rx=re.compile(r"\b(\w+)=(\w+)")
rows={}
for ln in Path(sys.argv[1]).read_text().splitlines():
 if "MA2772 arm=" not in ln:continue
 d=dict(rx.findall(ln));k=(d.pop("arm"),int(d.pop("pair")))
 assert k not in rows;rows[k]=d
assert len(rows)==18
exact={}
for k in ("retained","sha256"):
 v={d[k] for d in rows.values()};assert len(v)==1,(k,v);exact[k]=v.pop()
m={}
for arm in ("direct","reuse"):
 a,b=([rows[x,i] for i in range(6)] for x in ("stock",arm))
 def stat(k):
  x,y=([int(d[k]) for d in z] for z in (a,b))
  return dict(stock=x,variant=y,stock_med=median(x),variant_med=median(y),
    ratio=median([j/i for i,j in zip(x,y)]),wins=sum(j<i for i,j in zip(x,y)))
 m[arm]={k:stat(k) for k in ("shallow_ns","shallow_cpu_ns","shallow_alloc","deep_ns","deep_cpu_ns","deep_alloc")}
print(json.dumps(dict(exact=exact,measures=m),indent=2,sort_keys=True))
