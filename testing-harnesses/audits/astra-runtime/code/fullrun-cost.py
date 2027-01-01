"""No censoring. Per-process pairing in steps.py order, same code A/CF.
Log scatter versus sharing is descriptive. Shared bytes depend on cadence."""
import sys,statistics as s,math
from collections import defaultdict
rows=defaultdict(list)
for line in open(sys.argv[1]).read().splitlines()[1:]:
    g,i,spec,pair,ref,arm,*r=line.split()
    assert ref=="CF" and arm in ("A","EJ","EL")
    rows[g,spec,arm].append([float(r[j]) for j in (0,1,2,3,4,5,6)])
print("group spec arm rate cpu first95 p99 alloc pack addedSharedMB cpuRange logCpuVsDelta")
for k,v in sorted(rows.items()):
    assert len(v)==4
    cols=list(zip(*v))
    cpu=cols[1]
    y=cols[-1]
    rho=s.correlation([math.log(q) for q in cpu],y) if len(set(y))>1 else None
    print(*k,*(round(s.median(z),3) for z in cols),f"{min(cpu)}..{max(cpu)}",round(rho,2) if rho!=None else "-")
