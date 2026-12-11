"""Aggregate observed repeat lanes; report range, not only median."""
import collections
import re
import statistics
import sys
by=collections.defaultdict(dict)
for line in open(sys.argv[1]):
    x=dict(re.findall(r"(\w+)=([\w-]+)",line))
    if "family" not in x or "phase" not in x:continue
    key=(int(x["cap"])>>20,x["scan"],int(x["variant"]),int(x["repeat"]))
    if x["phase"] in by[key]:raise ValueError(("duplicate",key,x["phase"]))
    by[key][x["phase"]]=x
assert len(by)==168 and all(len(x)==4 for x in by.values()),len(by)
print("mib revisit arm active_evictions_per_repeat return_GETs_per_repeat return_wire_B_per_repeat physical_cache_B_active")
for cap,lane,mode in sorted({k[:3] for k in by}):
    rows=[by[cap,lane,mode,r] for r in range(3)]
    ev=[int(x["active-scan"]["evictions"]) for x in rows]
    def total(key,x):return sum(int(x[p][key]) for p in ("return","repeat-return"))
    g=[total("gets",x) for x in rows]; b=[total("get_bytes",x) for x in rows]
    physical=[int(x["active-scan"]["actual"]) for x in rows]
    print(cap,lane,mode,",".join(map(str,ev)),",".join(map(str,g)),",".join(map(str,b)),",".join(map(str,physical)))
