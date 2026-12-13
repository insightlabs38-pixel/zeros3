import json,re,sys
from pathlib import Path
from collections import defaultdict
from statistics import median
rx=re.compile(r"\b(\w+)=(\w+)")
rows=defaultdict(dict)
for ln in Path(sys.argv[1]).read_text().splitlines():
 if "MA2772 arm=" in ln:shape="history"
 elif "MA2766 shape=release" in ln:shape="release"
 elif "MA2776Signed arm=" in ln:shape="signed"
 else:continue
 d=dict(rx.findall(ln));k=(d.pop("arm"),int(d.pop("pair")))
 sub=rows[shape];assert k not in sub;sub[k]=d
assert set(rows)=={"history","release","signed"}
out={}
for shape,r in sorted(rows.items()):
 assert len(r)==50
 exact={}
 ex={"history":("retained","sha256"),"release":("groups","report_sha"),
   "signed":("requests","updates","reopened")}[shape]
 for k in ex:
  v={d[k] for d in r.values()}; assert len(v)==1,(shape,k,v); exact[k]=v.pop()
 if shape=="signed":assert exact==dict(requests="288",updates="96",reopened="1536")
 cov={}
 for x0,x1 in (("owner","placebo"),("owner","extent"),("owner","compare"),("owner","both"),("extent","both")):
  a,z=([r[x,i] for i in range(10)] for x in (x0,x1))
  def stat(k):
   x,y=([int(d[k]) for d in v] for v in (a,z))
   return dict(base=x,variant=y,base_med=median(x),variant_med=median(y),
      ratio=median([j/i for i,j in zip(x,y)]),losses=sum(j>i for i,j in zip(x,y)))
  keys={"history":("shallow_alloc","deep_alloc","shallow_ns","deep_ns","shallow_cpu_ns","deep_cpu_ns"),
    "release":("alloc","cpu_ns","elapsed_ns","whole_alloc","whole_elapsed_ns"),
    "signed":("wall","cpu")}[shape]
  cov[x0+"_"+x1]={k:stat(k) for k in keys}
 bad={"compare":[],"both":[]}
 def sustained(v):return v["ratio"]>1.08 and v["losses"]>=8
 for arm in bad:
  choices=("owner_"+arm,) if arm=="compare" else ("owner_both","extent_both")
  for x in choices:
   for k,v in cov[x].items():
    material_time=(shape!="release" and "alloc" not in k) or (shape=="release" and k=="whole_elapsed_ns")
    if material_time and sustained(v) and not sustained(cov["owner_placebo"][k]):
     bad[arm].append(x+"."+k)
 if shape=="history":
  for k in ("shallow_alloc","deep_alloc"):
   if cov["extent_both"][k]["ratio"]>0.9:
    bad["both"].append("extent_both."+k)
 out[shape]=dict(exact=exact,measures=cov,failed_gate=bad)
print(json.dumps(out,indent=2,sort_keys=True))
