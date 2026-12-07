from pathlib import Path
from collections import defaultdict
from statistics import median
import re,sys
p=Path(sys.argv[1])
for fname in ["e2e","ablation"]:
 source=p/(fname+".log")
 if not source.exists():continue
 d=defaultdict(list)
 for l in source.read_text().splitlines():
  if l.startswith("round="):
   r,a=l.split();r=int(r[6:]);a=a[4:]
  if l.startswith("MA334 "):
   _,n,w,i,*x=l.split();d[r,a].append(tuple(map(int,x)))
 with (p/(fname+".tsv")).open("w") as f:
  print("round","arm","n","wall_ns","cumulative_alloc","heap_delta_at_barrier",sep="\t",file=f)
  for (r,a),v in sorted(d.items()):
   print(r,a,len(v),*map(median,zip(*v)),sep="\t",file=f)
source=p/"capture.log"
if source.exists():
 d=defaultdict(list)
 for l in source.read_text().splitlines():
  m=re.match(r"BenchmarkMA334Capture/(\d+)/([a-z-]+)-\d+\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
  if m:
   n,a,*x=m.groups();d[int(n),a].append(tuple(map(float,x)))
 with (p/"capture.tsv").open("w") as f:
  print("input","arm","n","ns_op","bytes_op","allocs_op",sep="\t",file=f)
  for (n,a),v in sorted(d.items()):
   print(n,a,len(v),*map(median,zip(*v)),sep="\t",file=f)
for source in [p/"bench.log",p/"optimized-bench.log"]:
 if not source.exists():continue
 d=defaultdict(list)
 for l in source.read_text().splitlines():
  m=re.match(r"BenchmarkMA337Digest/(mixed=(?:true|false))/([a-z-]+)-\d+\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
  if m:
   n,a,*x=m.groups();d[n,a].append(tuple(map(float,x)))
 with source.with_suffix(".tsv").open("w") as f:
  print("case","arm","n","ns_op","bytes_op","allocs_op",sep="\t",file=f)
  for (n,a),v in d.items():
   print(n,a,len(v),*map(median,zip(*v)),sep="\t",file=f)
source=p/"optimized-e2e.log"
if source.exists():
 d=defaultdict(list)
 for l in source.read_text().splitlines():
  if l.startswith("round="):
   r,a=l.split();r=int(r[6:]);a=a[4:]
  if l.startswith("MA334 "):
   _,n,w,i,*x=l.split();d[r,a].append(tuple(map(int,x)))
 with source.with_suffix(".tsv").open("w") as f:
  print("round","arm","n","wall_ns","cumulative_alloc","barrier_heap_delta",sep="\t",file=f)
  for (r,a),v in sorted(d.items()):
   print(r,a,len(v),*map(median,zip(*v)),sep="\t",file=f)
