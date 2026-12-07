from collections import defaultdict
from pathlib import Path
from statistics import median
import re,sys
p=Path(sys.argv[1]); s=defaultdict(list)
for line in (p/"bench.log").read_text().splitlines():
 m=re.match(r"BenchmarkLR181Ordinal/(.+)/([A-Za-z-]+)-\d+\s+\d+\s+([\d.]+) ns/op\s+([\d.]+) fallback/op\s+(\d+) B/op\s+(\d+) allocs/op",line)
 if m:
  case,arm,*vals=m.groups()
  s[case,arm].append(tuple(map(float,vals)))
with (p/"summary.tsv").open("w") as out:
 print("case","arm","n","ns_op","fallback_op_median","fallback_op_max","bytes_op","allocs_op","time_vs_stock","bytes_vs_stock",sep="\t",file=out)
 for (case,arm),values in s.items():
  med=list(map(median,zip(*values))); bas=list(map(median,zip(*s[case,"stock"])))
  print(case,arm,len(values),med[0],med[1],max(x[1] for x in values),med[2],med[3],f"{med[0]/bas[0]:.3f}",f"{med[2]/bas[2]:.3f}",sep="\t",file=out)
gfile=p/"geometry-bench.log"
if gfile.exists():
 g=defaultdict(list)
 for line in gfile.read_text().splitlines():
  m=re.match(r"BenchmarkLR181Geometry/(\d+/[a-z0-9]+)/([0-9]+-[0-9]+-[0-9]+)-\d+\s+\d+\s+([\d.]+) ns/op\s+([\d.]+) fallback/op\s+(\d+) B/op\s+(\d+) allocs/op",line)
  if m:
   case,arm,*vals=m.groups();g[case,arm].append(tuple(map(float,vals)))
 with (p/"geometry.tsv").open("w") as out:
  print("case","arm","n","ns_op","fallback_op_max","bytes_op","allocs_op","time_vs_stock","bytes_vs_stock",sep="\t",file=out)
  for (case,arm),values in g.items():
   med=list(map(median,zip(*values)));base=list(map(median,zip(*g[case,"0-0-0"])))
   print(case,arm,len(values),med[0],max(x[1] for x in values),med[2],med[3],f"{med[0]/base[0]:.3f}",f"{med[2]/base[2]:.3f}",sep="\t",file=out)
