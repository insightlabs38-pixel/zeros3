import json,re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median
rx=re.compile(r"\b(\w+)=([\w-]+)")
rows=defaultdict(dict)
for ln in Path(sys.argv[1]).read_text().splitlines():
 if "MA2763 shape=" not in ln: continue
 d=dict(rx.findall(ln));k=(d.pop("arm"),int(d.pop("pair")))
 sub=rows[d.pop("shape")]
 assert k not in sub
 sub[k]=d
assert set(rows)=={"single","small","wide-batch"}
out={}
for shape,s in sorted(rows.items()):
 assert len(s)==12
 a,b=([s[x,i] for i in range(6)] for x in ("stock","suffix"))
 def stat(k):
  x,y=([int(d[k]) for d in z] for z in (a,b))
  return dict(stock=x,suffix=y,stock_med=median(x),suffix_med=median(y),
    ratio=median([j/i for i,j in zip(x,y)]),wins=sum(j<i for i,j in zip(x,y)))
 exact={}
 for k in ("loc_sha","disk_sha","groups","checked","grown"):
  v={d[k] for d in a+b}
  assert len(v)==1,(shape,k,v)
  exact[k]=v.pop()
 out[shape]={"exact":exact,"measures":{k:stat(k) for k in ("read","alloc","elapsed_ns","cpu_ns")}}
print(json.dumps(out,indent=2,sort_keys=True))
