"""Median of cell readings across runs. A tail is the median of within-run tails."""
from collections import defaultdict
from statistics import median
import sys

def fields(line):
    return dict(p.split("=",1) for p in line.split() if "=" in p)

rows=defaultdict(list)
for line in open(sys.argv[1]):
    if line.startswith("arm="):
        arm=fields(line)
        group="hold" if arm["HOLD"]=="1" else "auth" if arm["AUTH"]=="1" else "noTrace" if arm["NOTRACE"]=="1" else "dev"
        if group=="hold" and arm["NOTRACE"]=="1": group="holdNoTrace"
        if arm.get("PRIME_LONG")=="1": group+="Prime"
        group=arm.get("set",group)
    if line.startswith("case="):
        v=fields(line)
        rows[group,v["case"],arm["arm"]].append(v)
keys="MBs cpuUSop first50 first95 p50 p95 p99 heapBop allocOp rssKiB preads packBop scrub".split()
print("set case arm runs",*keys)
for k,vs in sorted(rows.items()):
    print(*k,len(vs),*(f"{median(float(v[f]) for v in vs):.2f}" for f in keys))
