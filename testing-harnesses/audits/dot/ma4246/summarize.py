#!/usr/bin/env python3
from fractions import Fraction
from pathlib import Path
import sys

def load(p,label):
    pairs,phys={},{}
    for l in Path(p).read_text().splitlines():
        if f"{label} pair " in l:
            d=dict(s.split("=",1) for s in l.split(f"{label} pair ",1)[1].split())
            if label=="MA4230" and d["profile"]!="2.0.1":
                continue
            k=d["fixture"],int(d["layout"]),int(d["budget" if label=="MA4246" else "parsed_budget"])
            assert k not in pairs
            v=tuple(int(d[f]) for f in ("stored1","stored2","total" if label=="MA4246" else "stored_total"))
            assert v[0]+v[1]==v[2]
            pairs[k]=v
        if f"{label} physical " in l:
            d=dict(s.split("=",1) for s in l.split(f"{label} physical ",1)[1].split())
            k=d["fixture"],int(d["width"])
            assert k not in phys
            phys[k]=tuple(int(d[f]) for f in ("footer","parts","external","blocks","files"))
    assert len(pairs)==16 and len(phys)==8
    return pairs,phys

old,a=load(sys.argv[1],"MA4246")
race,b=load(sys.argv[2],"MA4246")
duck,c=load(sys.argv[3],"MA4230")
assert old==race and a==b==c
print("fixture parse_budget Arrow_End64 Tail16 Arrow_delta DuckDB_delta crossover_if_only_bytes_Duck_share%")
for f,w,budget in sorted(old):
    if w!=-64:
        continue
    a=old[f,-64,budget][-1];b=old[f,-80,budget][-1]
    d=duck[f,-80,budget][-1]-duck[f,-64,budget][-1]
    assert b>a and d<0
    pct=float(Fraction(100*(b-a),b-a-d))
    print(f,budget,a,b,b-a,d,f"{pct:.3f}")
