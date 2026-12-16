#!/usr/bin/env python3
from pathlib import Path
import sys
def load(p):
    out={}
    for l in p.read_text().splitlines():
        if "MA4262 span " not in l:
            continue
        x=dict(v.split("=",1) for v in l.split("MA4262 span ",1)[1].split())
        k=x["fixture"],int(x["mib"]),int(x["policy"]),int(x["pass"])
        assert k not in out
        out[k]=tuple(int(x[i]) for i in ("stored","rec","blocked","partial","max_logical","shared_hits","admits","retained"))
    assert len(out)==48 and len({(x[0],x[1]) for x in out})==4
    return out
print("lane fixture MiB read baseline_bytes:candidate_bytes records max_verified_logical retained")
for lane,arg in zip(("ordinary","race"),sys.argv[1:]):
    t=load(Path(arg))
    for fixture,m,p,r in sorted(t):
        if p!=0:
            continue
        a,b=t[fixture,m,0,r],t[fixture,m,1,r]
        if m==32:
            assert a==b
        def show(i):return f"{a[i]}:{b[i]}"
        print(lane,fixture,m,r,show(0),show(1),show(4),show(7))
