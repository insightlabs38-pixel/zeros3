from collections import defaultdict
from pathlib import Path
from statistics import median
import re,sys
p=Path(sys.argv[1]);x=defaultdict(list)
for arm in ["stock","selected","stock-repeat"]:
 for l in (p/f"bench-{arm}.log").read_text().splitlines():
  m=re.match(r"BenchmarkMA340Materialize/(\d+/(?:valid|invalid-tail))-\d+\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
  if m:
   k,*v=m.groups();x[k,arm].append(tuple(map(float,v)))
with (p/"summary.tsv").open("w") as o:
 print("case","arm","trials","ns_op","bytes_op","allocs_op","time_vs_stock",sep="\t",file=o)
 for (k,a),v in x.items():
  m=list(map(median,zip(*v)));base=median(r[0] for r in x[k,"stock"])
  print(k,a,len(v),*m,f"{m[0]/base:.4f}",sep="\t",file=o)
