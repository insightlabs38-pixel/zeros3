import collections
import re
import statistics
import sys
by=collections.defaultdict(dict)
fields=("first_ns","done_ns","gets","wire","joined")
for l in open(sys.argv[1]):
    x=dict(re.findall(r"(\w+)=([\w-]+)",l))
    if "first_ns" not in x:continue
    k=x["corpus"],x["bundled"],int(x["width"]),x["view"],int(x["repeat"])
    mode=int(x["mode"])
    assert mode not in by[k]
    by[k][mode]=tuple(int(x[m]) for m in fields)
assert len(by)==288 and all(len(x)==2 for x in by.values()),len(by)
print("corpus bundle width lane first_ms_stock/new done_ms_stock/new first_ratio[min,med,max] done_ratio[min,med,max] GETs_stock/new wire_delta_B_range")
for lane in sorted({k[:4] for k in by}):
    reps=[by[*lane,i] for i in range(8)]
    before=list(zip(*(r[0] for r in reps)));after=list(zip(*(r[2] for r in reps)))
    tm=lambda a,b:f"{statistics.median(a)/1e6:.3f}/{statistics.median(b)/1e6:.3f}"
    def rr(a,b):
        v=[y/x for x,y in zip(a,b)]
        return tuple(round(fn(v),3) for fn in (min,statistics.median,max))
    d=[y-x for x,y in zip(before[3],after[3])]
    print(*lane,tm(before[0],after[0]),tm(before[1],after[1]),rr(before[0],after[0]),rr(before[1],after[1]),f"{statistics.median(before[2])}/{statistics.median(after[2])}",(min(d),max(d)))
