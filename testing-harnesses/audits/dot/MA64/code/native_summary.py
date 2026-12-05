import csv,re,statistics as s,sys
from pathlib import Path
mode=sys.argv[1]
out=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
root=Path("raw")
def sample(f,tag):
 b=f.read_text()
 assert b.splitlines()[-1]=="PASS",(str(f),b[-400:])
 q=[x.split(tag+" ",1)[1] for x in b.splitlines() if tag+" " in x]
 assert len(q)==1,(str(f),q)
 return dict(x.split("=",1) for x in q[0].split())
def cols(values):
 return tuple(round(x,4) for x in (s.median(values),min(values),max(values)))
if mode in ("cache","fixed"):
 fixed=mode=="fixed"
 variant="fixed-native" if fixed else "selected"
 prefix="fixed" if fixed else "final"
 tag="MA64FIXED" if fixed else "MA64NATIVE"
 if fixed:
  out.writerow(["family","pairs","stock_cold_ns","fixed_cold_ns","cold_ratio","cold_min","cold_max","stock_warm_ns","fixed_warm_ns","warm_ratio","warm_min","warm_max","stock_feature_B","fixed_feature_B","stock_feature_phys","fixed_feature_phys","stock_total_cache","fixed_total_cache","entries","feature_hits","option_hits","plan"])
 else:
  out.writerow(["family","pairs","stock_warm_ns","selected_warm_ns","warm_ratio","warm_min","warm_max","stock_warm_B","selected_warm_B","stock_allocs","selected_allocs","cold_evals","warm_evals","feature_hits","option_hits","shortlist_hits","plan"])
 for fam in ("df32","text-wide","ladder-wide"):
  p=[]
  for i in range(1,4):
   a,b=(sample(root/f"{prefix}-{fam}-{m}-{i}.txt",tag) for m in ("stock",variant))
   k=("entries","plan","feature","option","shortlist") if fixed else ("plan","feature","option","shortlist","writes","cold_evals","warm_evals")
   assert all(a[z]==b[z] for z in k),(fam,i,a,b)
   if fixed:
    assert a["kind"]=="F" and b["kind"]=="Q"
   elif fam=="df32":
    aRec,bRec=(sample(root/f"{prefix}-{fam}-{m}-{i}.txt","MA64APPLY") for m in ("stock",variant))
    assert aRec==bRec and int(aRec["records"])>0
   p.append((a,b))
  m=lambda j,k:s.median(int(z[j][k]) for z in p)
  ratio=lambda k:[int(b[k])/int(a[k]) for a,b in p]
  a=p[0][0]
  if fixed:
   out.writerow([fam,len(p),m(0,"cold_ns"),m(1,"cold_ns"),*cols(ratio("cold_ns")),m(0,"warm_ns"),m(1,"warm_ns"),*cols(ratio("warm_ns")),
     m(0,"encoded"),m(1,"encoded"),m(0,"phys"),m(1,"phys"),m(0,"total_cache"),m(1,"total_cache"),a["entries"],a["feature"],a["option"],a["plan"]])
  else:
   out.writerow([fam,len(p),m(0,"warm_ns"),m(1,"warm_ns"),*cols(ratio("warm_ns")),m(0,"warm_B"),m(1,"warm_B"),m(0,"warm_allocs"),m(1,"warm_allocs"),
     a["cold_evals"],a["warm_evals"],a["feature"],a["option"],a["shortlist"],a["plan"]])
elif mode in ("realfeat","estkey"):
 variants=("feature-hint","feature-exact","feature-upper") if mode=="realfeat" else ("estimate-key",)
 data={}
 for i in range(1,5):
  for v in ("stock",*variants):
   raw=(root/f"bench-{mode}-{v}-{i}.txt").read_text()
   assert raw.splitlines()[-1]=="PASS",(mode,v,i)
   for line in raw.splitlines():
    w=line.split()
    if not w or not w[0].startswith("BenchmarkMA64"):continue
    family=w[0].split("/",1)[1]
    m=dict((unit,float(q)) for q,unit in zip(w[2::2],w[3::2]))
    data[i,v,family]=m
 out.writerow(["case","variant","pairs","stock_ns","alt_ns","ratio","min","max","stock_B","alt_B","stock_allocs","alt_allocs","wire"])
 for f in sorted({x[2] for x in data}):
  for v in variants:
   ps=[(data[i,"stock",f],data[i,v,f]) for i in range(1,5)]
   n=lambda j,k:s.median(x[j][k] for x in ps)
   assert all(a.get("wire_B")==b.get("wire_B") and a.get("frames/op")==b.get("frames/op") for a,b in ps)
   out.writerow([f,v,4,n(0,"ns/op"),n(1,"ns/op"),*cols([b["ns/op"]/a["ns/op"] for a,b in ps]),n(0,"B/op"),n(1,"B/op"),n(0,"allocs/op"),n(1,"allocs/op"),ps[0][0].get("wire_B","")])
else: raise SystemExit("invalid matrix")
