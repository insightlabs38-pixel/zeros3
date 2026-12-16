#!/usr/bin/env python3
from pathlib import Path
from statistics import median
import sys
sets={}
for l in Path(sys.argv[1]).read_text().splitlines():
    if "MA4256 parser " not in l:
        continue
    x=dict(v.split("=",1) for v in l.split("MA4256 parser ",1)[1].split())
    k=x["fixture"],x["width"]
    ctl=sets.setdefault(k,{})
    r,a=int(x["round"]),int(x["arm"])
    assert (r,a) not in ctl and int(x["iterations"])==12
    ctl[r,a]=[int(x[f])/12 for f in ("alloc_b","alloc_n","cpu_ns","ns")]
assert len(sets)==2
print("fixture width allocB/op alloc_calls/op CPU_ns/op wall_ns/op wins_alloc/calls/cpu/wall out of 8")
for k,d in sorted(sets.items()):
    assert set(d)=={(r,a) for r in range(8) for a in range(2)}
    fields=[tuple(round(median(d[r,a][j] for r in range(8))) for a in range(2)) for j in range(4)]
    wins=[sum(d[r,1][j]<d[r,0][j] for r in range(8)) for j in range(4)]
    print(*k,*(f"{a}:{b}" for a,b in fields),"/".join(map(str,wins)))
