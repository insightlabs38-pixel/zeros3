from collections import defaultdict
from pathlib import Path
from statistics import median
import re,sys
p=Path(sys.argv[1]); d=defaultdict(list)
for arm in ["stock","selected","stock-repeat"]:
 source=p/f"forget-{arm}.log"
 if not source.exists():continue
 for l in source.read_text().splitlines():
  m=re.match(r"BenchmarkMA339Forget/(\d+/(?:hit|miss)\d+)-\d+\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
  if m:
   k,*v=m.groups();d[k,arm].append(tuple(map(float,v)))
with (p/"forget.tsv").open("w") as f:
 print("case","arm","trials","ns_op","bytes_op","allocs_op",sep="\t",file=f)
 for k,v in d.items():print(*k,len(v),*map(median,zip(*v)),sep="\t",file=f)
source=p/"e2e.log"
if source.exists():
 d=defaultdict(list)
 for l in source.read_text().splitlines():
  if l.startswith("round="):
   r,a=l.split();r=int(r[6:]);a=a[4:]
  if l.startswith("MA339 "):
   _,n,i,reuse,*v=l.split();d[r,a].append(tuple(map(int,[reuse,*v])))
 with (p/"e2e.tsv").open("w") as f:
  print("round","arm","n","reused","wall_ns","cpu_ns","cumulative_alloc",sep="\t",file=f)
  for k,v in sorted(d.items()):print(*k,len(v),*map(median,zip(*v)),sep="\t",file=f)
source=p/"fixed.log"
if source.exists():
 d=defaultdict(list)
 for l in source.read_text().splitlines():
  if l.startswith("round="):
   r,a=l.split();r=int(r[6:]);a=a.split("=")[1]
  if l.startswith("MA339 "):
   _,n,i,reuse,*v=l.split();d[r,a].append(tuple(map(int,[reuse,*v])))
 with (p/"fixed.tsv").open("w") as f:
  print("round","arm","n","reused","wall_ns","cpu_ns","cumulative_alloc",sep="\t",file=f)
  for k,v in sorted(d.items()):print(*k,len(v),*map(median,zip(*v)),sep="\t",file=f)
 counts={tuple(x[0] for x in v) for v in d.values()}
 print("distinct eight-epoch reuse vectors",len(counts),*sorted(counts))
