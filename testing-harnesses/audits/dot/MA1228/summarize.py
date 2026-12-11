import collections
import re
import statistics
import sys
obs=collections.defaultdict(dict)
for l in open(sys.argv[1]):
    x=dict(re.findall(r"(\w+)=([\w-]+)",l))
    if "fused" not in x:continue
    k=int(x["part"]),int(x["pair"]);m=x["fused"]
    assert m not in obs[k]
    obs[k][m]=x
assert len(obs)==12 and all(len(v)==2 for v in obs.values())
for part in sorted({k[0] for k in obs}):
    for field in ("alloc","cpu","wall","reads","tail"):
        a=[int(obs[part,i]["false"][field]) for i in range(6)]
        b=[int(obs[part,i]["true"][field]) for i in range(6)]
        r=[y/x for x,y in zip(a,b)]
        print(part,field,statistics.median(a),statistics.median(b),tuple(round(fn(r),4) for fn in (min,statistics.median,max)),sum(y<x for x,y in zip(a,b)))
