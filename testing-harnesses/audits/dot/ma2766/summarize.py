import json,re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median
rx=re.compile(r"\b(\w+)=(\w+)")
rows=defaultdict(dict)
for ln in Path(sys.argv[1]).read_text().splitlines():
 if "MA2766 shape=" not in ln: continue
 d=dict(rx.findall(ln)); k=(d.pop("arm"),int(d.pop("pair")))
 sub=rows[d.pop("shape")]; assert k not in sub; sub[k]=d
assert set(rows)=={"release","short","default"}
out={}
for shape,s in sorted(rows.items()):
 assert len(s)==18
 exact={}
 for k in ("report_sha","groups"):
  values={d[k] for d in s.values()}; assert len(values)==1,(shape,k,values)
  exact[k]=values.pop()
 measures={}
 for arm in ("direct","reuse"):
  a,b=([s[x,i] for i in range(6)] for x in ("stock",arm))
  def stat(k):
   x,y=([int(d[k]) for d in z] for z in (a,b))
   return dict(stock=x,variant=y,stock_med=median(x),variant_med=median(y),
    ratio=median([j/i for i,j in zip(x,y)]) if min(x)>0 else None,wins=sum(j<i for i,j in zip(x,y)))
  measures[arm]={k:stat(k) for k in ("alloc","elapsed_ns","cpu_ns","whole_elapsed_ns","whole_alloc")}
 out[shape]={"exact":exact,"measures":measures}
print(json.dumps(out,indent=2,sort_keys=True))
