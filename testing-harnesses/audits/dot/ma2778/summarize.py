import json,re,sys
from pathlib import Path
from collections import defaultdict
from statistics import median
rx=re.compile(r"\b(\w+)=(\w+)")
rows=defaultdict(dict)
for ln in Path(sys.argv[1]).read_text().splitlines():
 if "MA2772 arm=" in ln:
  shape="history"
 elif "MA2766 shape=release" in ln:
  shape="release"
 else:continue
 d=dict(rx.findall(ln));k=(d.pop("arm"),int(d.pop("pair")))
 sub=rows[shape];assert k not in sub;sub[k]=d
assert set(rows)=={"history","release"}
out={}
for shape,r in sorted(rows.items()):
 assert len(r)==32
 exact={}
 ek=("retained","sha256") if shape=="history" else ("groups","report_sha")
 for k in ek:
  v={d[k] for d in r.values()}; assert len(v)==1,(shape,k,v);exact[k]=v.pop()
 stats={}
 for arm in ("reuse","compare","both"):
  a,b=([r[x,i] for i in range(8)] for x in ("stock",arm))
  def stat(k):
   x,y=([int(d[k]) for d in z] for z in (a,b))
   return dict(stock=x,variant=y,stock_med=median(x),variant_med=median(y),
    ratio=median([j/i for i,j in zip(x,y)]),wins=sum(j<i for i,j in zip(x,y)))
  keys=("deep_alloc","deep_ns","deep_cpu_ns","shallow_alloc","shallow_ns","shallow_cpu_ns") if shape=="history" else ("alloc","elapsed_ns","cpu_ns","whole_alloc","whole_elapsed_ns")
  stats[arm]={k:stat(k) for k in keys}
 out[shape]=dict(exact=exact,measures=stats)
print(json.dumps(out,indent=2,sort_keys=True))
