import csv,os,re,statistics as s,sys
from pathlib import Path
m=sys.argv[1]
o=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
kinds={
"feature":("Features",("inline","inline-copy","rolling","inline-roll")),
"index":("Index",("scatter","pack48","groups")),
"group":("Index",("groups","groups-dir","scatter-groups")),
"rank":("Ranking",("range","rank-heap","coverage")),
"captured":("Captured",("groups","groups-dir","scatter-groups")),
"bounded":("Captured",("scatter-groups","scatter-bounded","scatter-groups-bounded")),
"follow":(("ShareDensity","UniformMarginal"),("share-fast","coverage-share","rank-core")),
"copyroll":("Features",("inline-copy-roll",)),
"rankcapture":("CapturedRank",("feature-rank",)),
}
def med(z):return s.median(z)
def rt(t):
 return tuple(round(z,5) for z in (med(t),min(t),max(t)))
if m in kinds:
 name,variants=kinds[m];rs={}
 for i in range(1,6):
  for v in ("stock",*variants):
   p=Path(f"raw/bench-{m}-{v}-{i}.txt")
   lines=p.read_text().splitlines()
   assert lines[-1]=="PASS",(p,lines[-5:])
   for row in lines:
    w=row.split()
    nset=(name,) if isinstance(name,str) else name
    if not w or not any(w[0].startswith(f"BenchmarkMA66{x}/") for x in nset):continue
    k=w[0].split("/",1)[1] if isinstance(name,str) else w[0].removeprefix("BenchmarkMA66")
    rs[k,v,i]={unit:float(val) for val,unit in zip(w[2::2],w[3::2])}
 o.writerow(("mode","lane","variant","pairs","stock_ns","variant_ns","ratio","min","max","stock_alloc_B","variant_alloc_B","stock_allocs","variant_allocs","stock_resident_B","variant_resident_B","queries"))
 for k in sorted({k for k,v,i in rs}):
  for v in variants:
   p=[(rs[k,"stock",i],rs[k,v,i]) for i in range(1,6)]
   val=lambda j,k:med(r[j][k] for r in p)
   K=p[0][0]
   assert all(a.get("queries/op")==b.get("queries/op") and a.get("postings/op")==b.get("postings/op") and a.get("targets/op")==b.get("targets/op") for a,b in p)
   o.writerow((m,k,v,len(p),val(0,"ns/op"),val(1,"ns/op"),*rt([b["ns/op"]/a["ns/op"] for a,b in p]),val(0,"B/op"),val(1,"B/op"),val(0,"allocs/op"),val(1,"allocs/op"),val(0,"resident_B") if "resident_B" in K else "",val(1,"resident_B") if "resident_B" in K else "",K.get("queries/op","")))
elif m=="native":
 def row(file,tag):
  w=Path(file).read_text().splitlines();out=[]
  assert w[-1]=="PASS",(file,w[-5:])
  for l in w:
   if tag+" " in l:
    out.append(dict(re.findall(r"(\w+)=([^ ]+)",l.split(tag+" ",1)[1])))
  return out
 prefix=os.getenv("MA66_NATIVE_PREFIX","native")
 n=int(sys.argv[2]);variants=sys.argv[3].split(",");families=sys.argv[4:]
 o.writerow(("family","variant","phase","pairs","stock_index_B","variant_index_B","stock_index_alloc_B","variant_index_alloc_B","index_time_ratio","index_min","index_max","extract_ratio","extract_min","extract_max","rank_time_ratio","rank_min","rank_max","whole_time_ratio","whole_min","whole_max","stock_alloc_B","variant_alloc_B","features","changes","verified","plan"))
 for fam in families:
  for v in variants:
   states={"cold":[],"warm":[]}
   for j in range(1,n+1):
    aa,bb=(row(f"raw/{prefix}-{fam}-{p}-{j}.txt","MA66NATIVE") for p in ("stock",v))
    assert len(aa)==len(bb)==2
    for a,b in zip(aa,bb):
     eq=("family","phase","n","features","verified","singles","multi","multigain","encodes","evals","changes","featurehits","optionhits","shortlisthits","cachewrites","plan")
     assert all(a[k]==b[k] for k in eq),(fam,v,j,a,b)
     states[a["phase"]].append((a,b))
    if fam=="df32":
     aa,bb=(row(f"raw/{prefix}-{fam}-{p}-{j}.txt","MA66APPLY") for p in ("stock",v))
     assert len(aa)==1 and aa==bb,(fam,v,aa,bb)
   for ph,p in states.items():
    val=lambda j,k:med(int(z[j][k]) for z in p)
    ratios=lambda k:rt([int(b[k])/int(a[k]) for a,b in p])
    a=p[0][0]
    o.writerow((fam,v,ph,len(p),val(0,"index_B"),val(1,"index_B"),val(0,"index_alloc_B"),val(1,"index_alloc_B"),*ratios("index_ns"),*ratios("extract_ns"),*ratios("rank_ns"),*ratios("whole_ns"),val(0,"alloc_B"),val(1,"alloc_B"),a["features"],a["changes"],a["verified"],a["plan"]))
else:raise ValueError(m)
