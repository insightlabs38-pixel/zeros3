import collections
import re
import statistics
import sys
obs=collections.defaultdict(dict)
cols=("cpu","wall","alloc","mallocs","wire","gets","writes","stack_inuse_before","stack_inuse_after","misses","hits")
for line in open(sys.argv[1]):
    x=dict(re.findall(r"(\w+)=([\w-]+)",line))
    if "stack" not in x: continue
    k=(x["limit"],x["cold"],int(x["pair"]))
    mode=x["stack"]
    assert mode not in obs[k]
    obs[k][mode]=tuple(int(x[c]) for c in cols)
assert len(obs)==24 and all(len(v)==2 for v in obs.values()),len(obs)
print("limit cold metric stock_median fixed_median paired_ratio_min_median_max delta_range improved_pairs")
for lane in sorted({k[:2] for k in obs}):
    for i,c in enumerate(cols):
        rows=[obs[*lane,p] for p in range(6)]
        a=[row["false"][i] for row in rows]
        b=[row["true"][i] for row in rows]
        q=[y/x for x,y in zip(a,b) if x]; deltas=[y-x for x,y in zip(a,b)]
        ratios=tuple(round(f(q),3) for f in (min,statistics.median,max)) if q else None
        print(*lane,c,statistics.median(a),statistics.median(b),ratios,(min(deltas),max(deltas)),sum(y<x for x,y in zip(a,b)))
