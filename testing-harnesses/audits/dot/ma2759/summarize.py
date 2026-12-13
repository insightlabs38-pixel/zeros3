import json,re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median
rx=re.compile(r"\b(\w+)=(\w+)")
rows=defaultdict(dict)
for ln in Path(sys.argv[1]).read_text().splitlines():
 if "MA2759 shape=" not in ln:continue
 d=dict(rx.findall(ln));k=(d.pop("arm"),int(d.pop("pair")))
 sub=rows[d.pop("shape")];assert k not in sub;sub[k]=d
assert set(rows)=={"tiny","large"}
out={}
for shape,s in sorted(rows.items()):
 assert len(s)==12
 a,b=([s[x,i] for i in range(6)] for x in ("stock","presize"))
 exact={}
 for k in ("sha256","groups","sealed","frames","reloads"):
  v={d[k] for d in s.values()}
  assert len(v)==1,(shape,k,v)
  exact[k]=v.pop()
 stats={}
 for k in ("alloc","elapsed_ns","cpu_ns"):
  x,y=([int(d[k]) for d in z] for z in (a,b))
  stats[k]=dict(stock=x,presize=y,stock_med=median(x),presize_med=median(y),
     ratio=median([j/i for i,j in zip(x,y)]),wins=sum(j<i for i,j in zip(x,y)))
 out[shape]=dict(exact=exact,measures=stats)
print(json.dumps(out,indent=2,sort_keys=True))
