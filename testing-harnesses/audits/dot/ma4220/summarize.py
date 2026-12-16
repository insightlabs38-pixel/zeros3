#!/usr/bin/env python3
import re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median
def read(path, rounds):
    rows=defaultdict(dict)
    for line in Path(path).read_text().splitlines():
        if "MA4220 trial " not in line:
            continue
        d=dict(re.findall(r'(\w+)=("[^"]+"|\S+)',line.split("MA4220 trial ",1)[1]))
        k=(d["temperature"], int(d["size"]), d["live"], int(d["limit"]))
        arm=int(d["round"]),int(d["arm"])
        assert arm not in rows[k] and d["error"]=='"<nil>"'
        assert int(d["resident"])==(0 if k[0]=="cold" else int(d["pages"]))
        rows[k][arm]=tuple(int(d[f]) for f in ("alloc","ns","sampled","float","pages"))
    assert len(rows)==32
    fingerprints={}
    for k,v in sorted(rows.items()):
        assert set(v)=={(i,j) for i in range(rounds) for j in range(2)}
        fps={q[2:] for q in v.values()}
        assert len(fps)==1, (k,fps)
        fingerprints[k]=fps.pop()
    return rows, fingerprints
normal,nfp=read(sys.argv[1],6)
race,rfp=read(sys.argv[2],2)
assert nfp==rfp
print("temperature records live budget incumbent/candidate median alloc B incumbent/candidate median ns candidate wins/6")
for k,v in sorted(normal.items()):
    a,b=([v[i,j] for i in range(6)] for j in range(2))
    print(*k, "/".join(str(round(median(x[0] for x in p))) for p in (a,b)),
          "/".join(str(round(median(x[1] for x in p))) for p in (a,b)),
          sum(y[1]<x[1] for x,y in zip(a,b)))
