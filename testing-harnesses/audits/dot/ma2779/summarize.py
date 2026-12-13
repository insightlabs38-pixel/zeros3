import json,re,sys
from pathlib import Path
from collections import defaultdict
from statistics import median
rx=re.compile(r"\b(\w+)=(\w+)")
rows=defaultdict(dict)
for ln in Path(sys.argv[1]).read_text().splitlines():
 if "MA2772 arm=" in ln:shape="short"
 elif "MA2766 shape=release" in ln:shape="release"
 elif "MA2776Signed arm=" in ln:shape="signed"
 else:continue
 d=dict(rx.findall(ln));k=(d.pop("arm"),int(d.pop("pair")))
 sub=rows[shape];assert k not in sub;sub[k]=d
assert set(rows)=={"short","release"}
out={}
for shape,r in sorted(rows.items()):
 assert len(r)==48
 exact={}
 ex={"short":("retained","sha256"),"release":("groups","report_sha"),
   "signed":("requests","updates","reopened")}[shape]
 for k in ex:
  v={d[k] for d in r.values()}; assert len(v)==1,(shape,k,v); exact[k]=v.pop()
 if shape=="signed":assert exact==dict(requests="288",updates="96",reopened="1536")
 cov={}
 for x0,x1 in (("owner","placebo"),("owner","extent"),("owner","both"),("extent","both")):
  a,z=([r[x,i] for i in range(12)] for x in (x0,x1))
  def stat(k):
   x,y=([int(d[k]) for d in v] for v in (a,z))
   return dict(base=x,variant=y,base_med=median(x),variant_med=median(y),
      ratio=median([j/i for i,j in zip(x,y)]),losses=sum(j>i for i,j in zip(x,y)))
  keys={"short":("shallow_alloc","deep_alloc","shallow_ns","deep_ns","shallow_cpu_ns","deep_cpu_ns"),
    "release":("alloc","cpu_ns","elapsed_ns","whole_alloc","whole_elapsed_ns"),
    "signed":("wall","cpu")}[shape]
  cov[x0+"_"+x1]={k:stat(k) for k in keys}
 chosen=("whole_elapsed_ns",) if shape=="release" else ("shallow_ns","deep_ns")
 def loss(v):return v["ratio"]>1.08 and v["losses"]>=9
 bad=[k for k in chosen if loss(cov["owner_both"][k]) and not loss(cov["owner_placebo"][k])]
 out[shape]=dict(exact=exact,measures=cov,repeated_light_loss=bad)
print(json.dumps(out,indent=2,sort_keys=True))
