import collections
import re
import statistics
import sys
d=collections.defaultdict(dict)
for line in open(sys.argv[1]):
    x=dict(re.findall(r"(\w+)=([\w-]+)",line))
    if "reuse" not in x:continue
    k=int(x["input"]),x["bundled"],int(x["pair"]);r=x["reuse"]
    assert r not in d[k]
    d[k][r]=x
assert len(d)==16 and all(len(v)==2 for v in d.values())
print("input bundled metric stock_median reuse_median paired_min_median_max improved_pairs")
for lane in sorted({k[:2] for k in d}):
    for metric in ("alloc","mallocs","cpu","wall","wire","gets","packs","signed"):
        a=[int(d[*lane,j]["false"][metric]) for j in range(4)]
        b=[int(d[*lane,j]["true"][metric]) for j in range(4)]
        q=[y/x for x,y in zip(a,b) if x]
        print(*lane,metric,statistics.median(a),statistics.median(b),tuple(round(f(q),3) for f in (min,statistics.median,max)) if q else None,sum(y<x for x,y in zip(a,b)))
