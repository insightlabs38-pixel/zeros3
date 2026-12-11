import collections
import re
import statistics
import sys
data=collections.defaultdict(dict)
for line in open(sys.argv[1]):
    x=dict(re.findall(r"(\w+)=([\w-]+)",line))
    if "corpus" not in x or "joined" not in x:continue
    k=x["corpus"],x["bundled"],x["view"],int(x["mode"])
    pair=int(x["repeat"])
    assert pair not in data[k],(k,pair)
    data[k][pair]=tuple(int(x[key]) for key in ("gets","wire","joined"))
assert len(data)==54 and all(len(x)==6 for x in data.values()),len(data)
print("corpus bundled view arm median_GETs median_wire_B mean_joined delta_GETs_range delta_wire_B_range")
for k,rows in sorted(data.items()):
    base=data[*k[:3],0]
    columns=list(zip(*rows.values()))
    span=lambda c:(min(c),max(c))
    dg=[rows[p][0]-base[p][0] for p in rows];dw=[rows[p][1]-base[p][1] for p in rows]
    print(*k,statistics.median(columns[0]),statistics.median(columns[1]),statistics.mean(columns[2]),span(dg),span(dw))
