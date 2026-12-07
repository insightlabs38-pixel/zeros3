from collections import defaultdict
from pathlib import Path
from statistics import median
import sys
p=Path(sys.argv[1]); d=defaultdict(list)
for l in (p/"e2e-composed.log").read_text().splitlines():
 if l.startswith("round="):
  r,a=l.split(); r=int(r[6:]); a=a[4:]
 if l.startswith("MA330 "):
  _,n,s,i,*x=l.split(); d[int(n),s,r,a].append(tuple(map(int,x)))
with (p/"e2e.tsv").open("w") as f:
 print("rows","equiv","round","arm","n","wall_ns","cpu_ns","allocated_bytes",sep="\t",file=f)
 for (n,e,r,a),v in sorted(d.items()):
  print(n,e,r,a,len(v),*map(median,zip(*v)),sep="\t",file=f)
with (p/"e2e-merged.tsv").open("w") as f:
 print("rows","equiv","arm","n","wall_ns","cpu_ns","allocated_bytes",sep="\t",file=f)
 for n,e,a in sorted({(n,e,a) for n,e,r,a in d}):
  v=[x for (i,s,_,t),vals in d.items() if (i,s,t)==(n,e,a) for x in vals]
  print(n,e,a,len(v),*map(median,zip(*v)),sep="\t",file=f)
