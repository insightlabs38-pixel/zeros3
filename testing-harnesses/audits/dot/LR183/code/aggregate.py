from statistics import median
from collections import defaultdict
from pathlib import Path
import sys
p=Path(sys.argv[1]); x=defaultdict(list)
for f in ["trials.log","small.log"]:
 if not (p/f).exists(): continue
 for l in (p/f).read_text().splitlines():
  if not l.startswith("LR183 "):continue
  _,size,change,delay,round,arm,*v=l.split()
  x[int(size),int(change),int(delay),int(arm)].append(tuple(map(int,v)))
with (p/"summary.tsv").open("w") as o:
 print("rows_per_object","changed_objects","delay_ms","arm","trials","wall_ns","cpu_ns","response_bytes","wall_vs_stock","cpu_vs_stock","bytes_vs_stock",sep="\t",file=o)
 for (n,c,d,a),v in sorted(x.items()):
  m=list(map(median,zip(*v)));base=list(map(median,zip(*x[n,c,d,0])))
  print(n,c,d,a,len(v),*m,*[f"{i/j:.4f}" for i,j in zip(m,base)],sep="\t",file=o)
