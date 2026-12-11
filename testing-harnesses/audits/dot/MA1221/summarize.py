import collections
import re
import statistics
import sys
d=collections.defaultdict(dict)
for line in open(sys.argv[1]):
    x=dict(re.findall(r"(\w+)=([\w-]+)",line))
    if "project" not in x:continue
    k=x["lane"],int(x["n"]),int(x["pair"]);r=x["project"]
    assert r not in d[k]
    d[k][r]=x
assert len(d)==36 and all(len(v)==2 for v in d.values())
print("lane metric stock_median reuse_median paired_min_median_max improved_pairs")
for lane in sorted({k[:2] for k in d}):
    for metric in ("alloc","mallocs","cpu","wall"):
        a=[int(d[*lane,j]["false"][metric]) for j in range(6)]
        b=[int(d[*lane,j]["true"][metric]) for j in range(6)]
        q=[y/x for x,y in zip(a,b)]
        print(lane,metric,statistics.median(a),statistics.median(b),tuple(round(f(q),3) for f in (min,statistics.median,max)),sum(y<x for x,y in zip(a,b)))
