import json,re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median
rx=re.compile(r"\b(\w+)=(\w+)")
rows=defaultdict(dict)
for ln in Path(sys.argv[1]).read_text().splitlines():
 if "MA2764 shape=" not in ln: continue
 d=dict(rx.findall(ln));k=(d.pop("arm"),int(d.pop("pair")))
 sub=rows[d.pop("shape")]
 assert k not in sub
 sub[k]=d
assert set(rows)=={"tiny","wide","default"}
out={}
for shape,s in sorted(rows.items()):
 assert len(s)==16
 exact={}
 for k in ("sha256","groups","sealed","frames","reloads"):
  v={d[k] for d in s.values()}
  assert len(v)==1,(shape,k,v)
  exact[k]=v.pop()
 measures={}
 for arm in ("scratch","hint","both"):
  a,b=([s[x,i] for i in range(4)] for x in ("stock",arm))
  def stat(k):
   x,y=([int(d[k]) for d in z] for z in (a,b))
   return dict(stock=x,variant=y,stock_med=median(x),variant_med=median(y),
    ratio=median([j/i for i,j in zip(x,y)]),wins=sum(j<i for i,j in zip(x,y)))
  measures[arm]={k:stat(k) for k in ("alloc","elapsed_ns","cpu_ns")}
 out[shape]={"exact":exact,"measures":measures}
print(json.dumps(out,indent=2,sort_keys=True))
