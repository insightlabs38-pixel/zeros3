import collections
import re
import statistics
import sys
stats=collections.defaultdict(dict)
keys=("alloc","mallocs","cpu","wall")
for line in open(sys.argv[1]):
    x=dict(re.findall(r"(\w+)=([\w-]+)",line))
    if "lane" not in x or "index_bytes" not in x:continue
    k=x["lane"],int(x["pair"])
    v=int(x["mode"])
    assert v not in stats[k]
    stats[k][v]=x
assert len(stats)==18 and all(len(x)==4 for x in stats.values()),len(stats)
print("lane mode metric stock_median changed_median paired_min_median_max improved_pairs")
for lane in sorted({x[0] for x in stats}):
    for v in range(1,4):
        for k in keys:
            a=[int(stats[lane,j][0][k]) for j in range(6)]
            b=[int(stats[lane,j][v][k]) for j in range(6)]
            q=[y/x for x,y in zip(a,b)]
            print(lane,v,k,statistics.median(a),statistics.median(b),(round(min(q),3),round(statistics.median(q),3),round(max(q),3)),sum(y<x for x,y in zip(a,b)))
