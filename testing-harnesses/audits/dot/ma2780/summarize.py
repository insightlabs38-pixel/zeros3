import json,re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median
rx=re.compile(r"\b(\w+)=([\w-]+)")
rows=defaultdict(dict)
for ln in Path(sys.argv[1]).read_text().splitlines():
 if "MA2777 shape=" not in ln:continue
 d=dict(rx.findall(ln));k=(d.pop("arm"),int(d.pop("pair")))
 sub=rows[d.pop("shape"),d.pop("hit")];assert k not in sub;sub[k]=d
assert set(rows)=={(z,m) for z in ("large","archive") for m in ("0","30","100")}
out={}
for (shape,hit),r in sorted(rows.items()):
 assert len(r)==72
 a=[r["owner",i] for i in range(12)]
 exact={}
 for k in ("disk","runs","records","found","single_rows","batch_rows","sha256"):
  v={d[k] for d in r.values()};assert len(v)==1,(shape,hit,k,v);exact[k]=v.pop()
 stats={}
 for arm in ("placebo","prior","original","hoisted","fused"):
  b=[r[arm,i] for i in range(12)]
  assert all((int(x["packed_runs"])>0)==(arm!="placebo") for x in b)
  def stat(k):
   x,y=([int(d[k]) for d in z] for z in (a,b))
   assert min(x)>0
   return dict(owner=x,variant=y,owner_med=median(x),variant_med=median(y),
     ratio=median([j/i for i,j in zip(x,y)]),losses=sum(j>i for i,j in zip(x,y)))
  stats[arm]={k:stat(k) for k in ("resident","open_ns","open_cpu_ns","open_alloc","single_ns","single_cpu_ns","batch_ns","batch_cpu_ns")}
 def loss(q):return q["ratio"]>1.08 and q["losses"]>=9
 gate={}
 for arm in ("hoisted","fused"):
  gate[arm]=[k for k in ("single_ns","single_cpu_ns","batch_ns","batch_cpu_ns")
     if loss(stats[arm][k]) and not loss(stats["placebo"][k])]
  if stats[arm]["resident"]["ratio"]>0.82: gate[arm].append("resident")
  if shape=="large" and hit=="30":
   v=[int(r[arm,i]["batch_cpu_ns"])/int(r["original",i]["batch_cpu_ns"]) for i in range(12)]
   stats[arm]["mixed_batch_vs_original"]=dict(ratio=median(v),wins=sum(x<1 for x in v))
   if median(v)>0.96:gate[arm].append("mixed_batch_vs_original")

 out[f"{shape}/{hit}"]={"exact":exact,"measures":stats,"failed_gate":gate}
print(json.dumps(out,indent=2,sort_keys=True))
