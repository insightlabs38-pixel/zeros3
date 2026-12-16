import re,statistics,sys
from collections import defaultdict
g=defaultdict(list)
for line in open(sys.argv[1]):
    m=re.match(r"BenchmarkMA4210Window/(\S+?)/(stock|bounded)(?:-\d+)?\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",line)
    if not m:continue
    profile,arm,ns,b,alloc=m.groups()
    g[profile,arm].append((float(ns),int(b),int(alloc)))
assert len(g)==6 and all(len(v)==6 for v in g.values()), {str(k):len(v) for k,v in g.items()}
for profile in ("small","wide-early","wide-tail"):
    for arm in ("stock","bounded"):
        rows=g[profile,arm]
        xs=[q[0] for q in rows]
        print(profile,arm, "median_ns",statistics.median(xs), "min",min(xs),"max",max(xs),
              "bytes",statistics.median(q[1] for q in rows),"allocs",statistics.median(q[2] for q in rows))
