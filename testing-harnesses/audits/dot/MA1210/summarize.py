import collections
import re
import statistics
import sys
stats=collections.defaultdict(dict)
metrics=("gets","wire","joined","budget_reject")
for line in open(sys.argv[1]):
    x=dict(re.findall(r"(\w+)=([\w-]+)",line))
    if "budget_reject" not in x or "corpus" not in x:continue
    idx=x["corpus"],x["bundled"],int(x["cap"])>>20,x["view"],int(x["mode"])
    rep=int(x["repeat"])
    assert rep not in stats[idx]
    stats[idx][rep]=tuple(int(x[k]) for k in metrics)
assert len(stats)==108 and all(len(v)==6 for v in stats.values()),len(stats)
print("corpus bundle limit_mib view mode median_GETs median_wire joined_total guard_total wire_delta_range GET_delta_range")
for k,v in sorted(stats.items()):
    raw=list(zip(*v.values())); base=stats[*k[:4],0]
    g=[v[i][0]-base[i][0] for i in v]
    b=[v[i][1]-base[i][1] for i in v]
    print(*k,statistics.median(raw[0]),statistics.median(raw[1]),sum(raw[2]),sum(raw[3]),(min(b),max(b)),(min(g),max(g)))
