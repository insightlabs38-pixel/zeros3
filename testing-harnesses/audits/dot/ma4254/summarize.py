#!/usr/bin/env python3
from pathlib import Path
from statistics import median
import sys
r=Path(sys.argv[1])
calls,heap={},{}
for iteration in (1,2,3):
    for arm in ("stock","carry"):
        seen={"replay":0,"retain":0}
        for l in (r/f"r{iteration}-{arm}.log").read_text().splitlines():
            for kind,tab,keys,val in (
                ("replay",calls,("family","cache","workers","width"),("cpu_ns","elapsed_ns","alloc_bytes","alloc_count","requests")),
                ("retain",heap,("family","cache","workers"),("live_heap_delta",)),
            ):
                tag=f"MA4254 {kind} "
                if tag not in l:
                    continue
                x=dict(a.split("=",1) for a in l.split(tag,1)[1].split())
                q=tuple(x[k] for k in keys)
                z=tab.setdefault(q,{})
                assert (iteration,arm) not in z
                z[iteration,arm]=tuple(int(x[i]) for i in val)
                seen[kind]+=1
        assert seen=={"replay":44,"retain":12}
print("family cache parallel width requests CPU_ns stock:carry elapsed_ns stock:carry allocB stock:carry CPU wins/3")
for k,z in sorted(calls.items()):
    nr={v[4] for v in z.values()}
    assert len(nr)==1 and len(z)==6
    m=[tuple(round(median(z[j,a][i] for j in (1,2,3))) for a in ("stock","carry")) for i in range(3)]
    wins=sum(z[j,"carry"][0]<z[j,"stock"][0] for j in (1,2,3))
    print(*k,nr.pop(),*(f"{a}:{b}" for a,b in m),wins)
print("family cache parallel first-write additional live HeapAlloc bytes (three pairs)")
for k,z in sorted(heap.items()):
    print(*k,*(z[j,"carry"][0]-z[j,"stock"][0] for j in (1,2,3)))
