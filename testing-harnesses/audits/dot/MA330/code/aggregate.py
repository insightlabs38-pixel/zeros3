from collections import defaultdict
from pathlib import Path
from statistics import median
import sys
p=Path(sys.argv[1]); samples=defaultdict(list)
for line in (p/"e2e.log").read_text().splitlines():
 if line.startswith("round="):
  r,a=line.split();r=int(r.split("=")[1]);a=a.split("=")[1]
 if line.startswith("MA330 "):
  _,n,e,_,wall,cpu,alloc=line.split()
  samples[int(n),e,r,a].append(tuple(map(int,[wall,cpu,alloc])))
with (p/"same-process.tsv").open("w") as out:
 print("rows","equivalent","round","arm","n","wall_ns","cpu_ns","allocated_bytes","wall_vs_stock","cpu_vs_stock","bytes_vs_stock",sep="\t",file=out)
 for (n,e,r,a),values in sorted(samples.items()):
  v=list(map(median,zip(*values)))
  stock=list(map(median,zip(*samples[n,e,r,"stock"])))
  print(n,e,r,a,len(values),*v,*[f"{i/j:.4f}" for i,j in zip(v,stock)],sep="\t",file=out)
