from collections import defaultdict
from pathlib import Path
from statistics import median
import re,sys
p=Path(sys.argv[1]); d=defaultdict(list)
for l in (p/"bench.log").read_text().splitlines():
 m=re.match(r"BenchmarkLR184Complete(Decode|Encode)/(\d+)/([a-z0-9]+)/(\-?\d+)-\d+\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
 if m:
  op,n,shape,arm,*v=m.groups();d[op,n,shape,arm].append(tuple(map(float,v)))
with (p/"bench.tsv").open("w") as out:
 print("operation","rows","shape","arm","trials","ns_op","bytes_op","allocs_op","time_vs_stock","alloc_vs_stock",sep="\t",file=out)
 for (o,n,s,a),v in d.items():
  m=list(map(median,zip(*v)));base=list(map(median,zip(*d[o,n,s,"-3"])))
  print(o,n,s,a,len(v),*m,*[f"{x/y:.4f}" for x,y in zip(m[:2],base[:2])],sep="\t",file=out)
src=p/"fast-bench.log"
if src.exists():
 d=defaultdict(list)
 for l in src.read_text().splitlines():
  m=re.match(r"BenchmarkLR184Complete(Decode|Encode)/(\d+)/([a-z0-9]+)/(-?\d+)-\d+\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
  if m:
   o,n,s,a,*v=m.groups();d[o,n,s,a].append(tuple(map(float,v)))
 with (p/"fast-bench.tsv").open("w") as f:
  print("operation","rows","shape","arm","trials","ns_op","bytes_op","allocs_op",sep="\t",file=f)
  for k,v in d.items():print(*k,len(v),*map(median,zip(*v)),sep="\t",file=f)
