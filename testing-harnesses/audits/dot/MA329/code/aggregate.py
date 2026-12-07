from collections import defaultdict
from pathlib import Path
from statistics import median
import re,sys
p=Path(sys.argv[1])
for f in ["bench","ablation","e2e"]:
 series=defaultdict(list)
 if f!="e2e":
  for l in (p/f"{f}.log").read_text().splitlines():
   m=re.match(r"Benchmark\w+/(.+)/([A-Za-z-]+)-\d+\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
   if m:
    case,arm,*numbers=m.groups();series[case,arm].append(tuple(map(float,numbers)))
 else:
  for arm in ["stock","selected","stock-repeat"]:
   for l in (p/f"e2e-{arm}.log").read_text().splitlines():
    if l.startswith("MA329E2E "):
     _,n,_,wall,cpu,alloc=l.split();series[f"rows={n}",arm].append(tuple(map(int,[wall,cpu,alloc])))
 metrics=["wall_ns","cpu_ns","bytes"] if f=="e2e" else ["ns_op","bytes_op","allocs_op"]
 with (p/f"{f}.tsv").open("w") as out:
  print("case","arm","n",*metrics,*[m+"_vs_stock" for m in metrics],sep="\t",file=out)
  for (case,arm),values in series.items():
   med=list(map(median,zip(*values)))
   base=list(map(median,zip(*series[case,"stock"])))
   print(case,arm,len(values),*[f"{m:.2f}" for m in med],*[f"{a/b:.3f}" if b else "." for a,b in zip(med,base)],sep="\t",file=out)
series=defaultdict(list)
for l in (p/"e2e-confirm.log").read_text().splitlines():
 if l.startswith("round="):
  r,a=l.split(); r=int(r.split("=")[1]); a=a.split("=")[1]
 if l.startswith("MA329E2E "):
  _,n,_,wall,cpu,alloc=l.split(); series[n,a,r].append(tuple(map(int,[wall,cpu,alloc])))
with (p/"e2e-confirm.tsv").open("w") as out:
 print("rows","arm","round","n","median_wall_ns","median_cpu_ns","median_alloc_bytes","wall_vs_stock","cpu_vs_stock","alloc_vs_stock",sep="\t",file=out)
 for (n,a,r),values in sorted(series.items()):
  v=list(map(median,zip(*values))); ref=list(map(median,zip(*series[n,"stock",r])))
  print(n,a,r,len(values),*v,*[f"{x/y:.4f}" for x,y in zip(v,ref)],sep="\t",file=out)
