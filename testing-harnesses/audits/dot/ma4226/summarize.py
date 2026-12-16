#!/usr/bin/env python3
import sys
from pathlib import Path

def report(path):
    tables=[{},{}]
    for l in Path(path).read_text().splitlines():
        m="MA4226 cache " if "MA4226 cache " in l else "MA4226 load " if "MA4226 load " in l else None
        if not m:
            continue
        x=dict(y.split("=",1) for y in l.split(m,1)[1].split())
        i=int(m.endswith("load "))
        if i and x["zn7"]!="true":
            continue
        k=(x["family"],x["mode"],int(x["width"]))
        assert k not in tables[i]
        fields=("raw_base","raw_calls","input","decode_calls","high_cache") if not i else (
            "packed","calls","loose","loose_calls","container_payload","container_records","other_payload")
        tables[i][k]=tuple(int(x[f]) for f in fields)
    assert set(tables[0])==set(tables[1]) and len(tables[0])==40
    return tables

n=report(sys.argv[1])
r=report(sys.argv[2])
assert r==n, [(i,k,n[i][k],r[i].get(k)) for i in range(2) for k in n[i] if n[i][k]!=r[i].get(k)]
t,p=n
print("family width cohort fresh/reused_raw fresh/reused_raw_calls fresh/reused_packed fresh/reused_packed_calls reused_cache")
for fam,mode,w in sorted(t):
    if mode not in ("fresh","fresh16"):
        continue
    alt=mode.replace("fresh","reuse")
    f,k=(fam,mode,w),(fam,alt,w)
    a,b=t[f],t[k]
    assert a[2:4]==b[2:4] and p[f]==p[k] and b[4]<=1048576
    if w<=131072:
        assert a[:4]==b[:4]
    if w==524288:
        assert b[0]<a[0] and b[1]<a[1]
    print(fam,w,mode,f"{a[0]}/{b[0]}",f"{a[1]}/{b[1]}",f"{p[f][0]}/{p[k][0]}",f"{p[f][1]}/{p[k][1]}",b[4])
