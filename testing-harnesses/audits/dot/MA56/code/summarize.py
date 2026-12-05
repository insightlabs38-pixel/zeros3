from collections import defaultdict
from pathlib import Path
import re,sys,statistics
axis=sys.argv[1]
d=defaultdict(list)
for f in Path("raw").glob(axis+"-*.txt"):
 if not f.stem.rsplit("-",1)[-1].isdigit(): continue
 mode=f.stem.split("-")[1]
 for l in f.read_text().splitlines():
  m=re.match(r"Benchmark(?:MA56)([^\s]+)\s+\d+\s+([.\d]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
  if m:
   c,n,b,a=m.groups();d[c,mode].append((float(n),int(b),int(a)))
print("case\tmode\tn\tmedian_ns\tmin_ns\tmax_ns\tB/op\tallocs/op")
for (c,m),v in sorted(d.items()):
 ns,b,a=zip(*v)
 print(c,m,len(v),statistics.median(ns),min(ns),max(ns),statistics.median(b),statistics.median(a),sep="\t")
