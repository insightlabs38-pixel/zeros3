#!/usr/bin/env python3
"""Verify per-process real fixture+operation scope, then summarize mirrored controls."""
import re
import sys
from pathlib import Path
from collections import defaultdict
from statistics import median
p=Path(sys.argv[1])
ident=[]; res={}
for arm in ("base","native","alias"):
    ids=defaultdict(dict); x=defaultdict(lambda:defaultdict(list)); n=0
    valid=defaultdict(dict)
    for line in (p/f"{arm}.bench.log").read_text().splitlines():
        if line=="PASS":
            n+=1
        if "MA538 " not in line: continue
        kv=dict(re.findall(r"(\w+)=([^\s]+)",line))
        if "fixture" in kv: ids[n][kv["fixture"]]=(kv["keys"],kv["digest"],kv["pages"])
        if "verified" in kv: valid[n][kv["verified"]]=tuple(kv[k] for k in ("nativeListKeys","listPages","signedHead","signedList"))
        if "cell" not in kv: continue
        s=x[n][kv["cell"],kv["mode"]]; assert int(kv["reads"])==65536 and int(kv["repeat"])==len(s)
        s.append(tuple(int(kv[k]) for k in ("cpuNS","wallNS","allocB","mallocs")))
    assert n==2 and len(ids[0])==3 and ids[0]==ids[1] and valid[0]==valid[1] and valid[0].keys()==ids[0].keys()
    target={(k,m) for k in ids[0] for m in ("hit","miss","mixed")}
    assert set(x[0])==set(x[1])==target and all(len(v)==4 for z in x.values() for v in z.values())
    ident.append((ids[0],valid[0]));res[arm]=x
assert all(x==ident[0] for x in ident)
print("file\tmode\tmetric\tbase\tnative\tnativePair0\tnativePair1\taliasPair0\taliasPair1")
for f,m in sorted(res["base"][0]):
    for i,metric in enumerate(("cpuNS","wallNS","allocB","mallocs")):
        data=[[tuple(s[i] for s in res[key][j][f,m]) for j in (0,1)] for key in ("base","native","alias")]
        b=[median(x) for x in data[0]]
        def rel(x,y): return f"{x/y:.6f}" if y else ("equal_zero" if x==0 else "increases_from_zero")
        out=[rel(median(z),b[j]) for a in data[1:] for j,z in enumerate(a)]
        print(f,m,metric,median(data[0][0]+data[0][1]),median(data[1][0]+data[1][1]),*out,sep="\t")
print("exact timed points",6*3*3*4*65536,file=sys.stderr)
