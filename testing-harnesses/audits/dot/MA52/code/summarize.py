import re,statistics
from pathlib import Path
from collections import defaultdict
data=defaultdict(list)
for f in Path("raw").glob("member-*.txt"):
 mode=f.stem.split("-")[1]
 for l in f.read_text().splitlines():
  q=re.match(r"BenchmarkMA52Membership/([^\s]+)\s+\d+\s+([.\d]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
  if q:c,ns,b,a=q.groups();data[c,mode].append((float(ns),int(b),int(a)))
print("case\tmode\tn\tmedian_ns\tmin_ns\tmax_ns\tB/op\tallocs/op")
for (c,m),v in sorted(data.items()):
 ns,b,a=zip(*v)
 print(c,m,len(v),statistics.median(ns),min(ns),max(ns),statistics.median(b),statistics.median(a),sep="\t")
print("\n# isolated local signed peer process-scope allocations")
print("grouped\tmode\tn\tmedian_B\tmin_B\tmax_B\tallocs")
a=defaultdict(list)
for f in Path("raw").glob("native-*-?.txt"):
 mode=f.stem.split("-")[1]
 for l in f.read_text().splitlines():
  q=re.search(r"MA52ALLOC grouped=(true|false) bytes=(\d+) allocs=(\d+)",l)
  if q:g,b,n=q.groups();a[g,mode].append((int(b),int(n)))
for (g,m),v in sorted(a.items()):
 b,n=zip(*v)
 print(g,m,len(v),statistics.median(b),min(b),max(b),statistics.median(n),sep="\t")
