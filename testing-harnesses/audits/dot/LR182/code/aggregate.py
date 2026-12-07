from pathlib import Path
from statistics import median
from collections import defaultdict
import re,sys
p=Path(sys.argv[1]); rows=defaultdict(list)
for l in (p/"bench.log").read_text().splitlines():
 m=re.match(r"BenchmarkLR182Decode/(\d+/indent=(?:true|false))/([a-z-]+)-\d+\s+\d+\s+([\d.]+) ns/op\s+[\d.]+ MB/s\s+(\d+) B/op\s+(\d+) allocs/op",l)
 if m:
  case,arm,*vals=m.groups();rows[case,arm].append(tuple(map(float,vals)))
with (p/"summary.tsv").open("w") as out:
 print("case","arm","n","ns_op","bytes_op","allocs_op","time_vs_stock","bytes_vs_stock",sep="\t",file=out)
 for (case,arm),v in rows.items():
  m=list(map(median,zip(*v))); ref=list(map(median,zip(*rows[case,"stock"])))
  print(case,arm,len(v),*m,f"{m[0]/ref[0]:.4f}",f"{m[1]/ref[1]:.4f}",sep="\t",file=out)
