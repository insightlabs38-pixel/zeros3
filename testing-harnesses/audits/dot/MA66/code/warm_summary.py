import csv,re,statistics as s,sys
from pathlib import Path
o=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
eq=("family","phase","n","features","verified","singles","multi","multigain","encodes","evals","changes","featurehits","optionhits","shortlisthits","cachewrites","plan")
def samples(f):
 p=Path(f);log=p.read_text().splitlines();assert log[-1]=="PASS",(f,log[-3:])
 r=[dict(re.findall(r"(\w+)=([^ ]+)",a.split("MA66NATIVE ",1)[1])) for a in log if "MA66NATIVE " in a]
 cpu=[dict(re.findall(r"(\w+)=([^ ]+)",a.split("MA66WARMCPU ",1)[1])) for a in log if "MA66WARMCPU " in a]
 assert len(r)==len(cpu)==6
 for i,(x,y) in enumerate(zip(r,cpu)):assert int(y["sample"])==i;x.update(y)
 return r
def sizes(z,k,j,first=False):
 return [int(pair[j][0][k]) if first else s.median(int(a[k]) for a in pair[j][1:]) for pair in z]
def ratios(z,k,first=False):
 x,y=(sizes(z,k,j,first) for j in (0,1));t=[b/a for a,b in zip(x,y)]
 return tuple(round(r,5) for r in (s.median(t),min(t),max(t)))
o.writerow(("family","pairs","stock_index_B","group_index_B","stock_build_alloc_B","group_build_alloc_B","first_wall_ratio","first_min","first_max","later_wall_ratio","later_wall_min","later_wall_max","later_cpu_ratio","later_cpu_min","later_cpu_max","later_rank_ratio","later_rank_min","later_rank_max","later_build_ratio","later_build_min","later_build_max","stock_warm_alloc_B","group_warm_alloc_B","plan"))
for f in ("text-wide","ladder-wide","binary-wide"):
 p=[]
 for i in range(1,6):
  aa,bb=(samples(f"raw/warm-{f}-{v}-{i}.txt") for v in ("stock","scatter-groups-bounded"))
  assert all(all(a[k]==b[k] for k in eq) for a,b in zip(aa,bb)),(f,i,aa,bb)
  p.append((aa,bb))
 v=lambda j,k:s.median(sizes(p,k,j))
 o.writerow((f,len(p),v(0,"index_B"),v(1,"index_B"),v(0,"index_alloc_B"),v(1,"index_alloc_B"),*ratios(p,"whole_ns",True),*ratios(p,"whole_ns"),*ratios(p,"cpu_ns"),*ratios(p,"rank_ns"),*ratios(p,"index_ns"),v(0,"alloc_B"),v(1,"alloc_B"),p[0][0][0]["plan"]))
