from collections import defaultdict
from pathlib import Path
from statistics import median
import re,sys
p=Path(sys.argv[1])
for src in ("bench","packed-bench","cold-bench"):
 f=p/(src+".log")
 if not f.exists():continue
 x=defaultdict(list)
 for l in f.read_text().splitlines():
  m=re.match(r"BenchmarkLR185Epoch/(\d+/[a-z0-9.-]+)/shards=(-?\d+)-\d+\s+\d+\s+([\d.]+) ns/op\s+[\d.]+ partition_bits\s+([\d.]+) shared/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
  if m:
   k,a,*v=m.groups();x[k,int(a)].append(tuple(map(float,v)));continue
  m=re.match(r"BenchmarkLR185Cold/shards=(-?\d+)-\d+\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
  if m:
   a,t,b,n=m.groups();x["100000/cold",int(a)].append(tuple(map(float,[t,0,b,n])))
 with (p/(src+".tsv")).open("w") as o:
  print("case","shards","trials","ns_op","shared","bytes_op","allocs_op","cpu_vs_stock","alloc_vs_stock",sep="\t",file=o)
  for (k,a),v in x.items():
   m=list(map(median,zip(*v)));ref=list(map(median,zip(*x[k,0])))
   print(k,a,len(v),*m,f"{m[0]/ref[0]:.4f}",f"{m[2]/ref[2]:.4f}",sep="\t",file=o)
