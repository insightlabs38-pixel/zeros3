#!/usr/bin/env python3
import re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median
p=Path(sys.argv[1]);data={}
for arm in ("base","native","alias"):
    r=defaultdict(lambda:defaultdict(list));n=0
    for s in (p/f"{arm}.bench.log").read_text().splitlines():
        if s=="PASS":n+=1
        if "MA542 file=" not in s:continue
        x=dict(re.findall(r"(\w+)=([^\s]+)",s))
        v=r[n][x["file"],x["mode"]]
        assert len(v)==int(x["repeat"]) and int(x["requests"])==4096
        v.append(tuple(int(x[k]) for k in ("cpuNS","wallNS","allocB","allocs")))
    assert n==2 and len(r[0])==6 and r[0].keys()==r[1].keys()
    assert all(len(v)==4 for q in r.values() for v in q.values())
    data[arm]=r
print("file\tmode\tmetric\tbase\tnative\tnativeP0\tnativeP1\taliasP0\taliasP1")
for f,m in sorted(data["base"][0]):
    for i,k in enumerate(("cpuNS","wallNS","allocB","allocs")):
        v=[[tuple(a[i] for a in data[q][j][f,m]) for j in range(2)] for q in ("base","native","alias")]
        b=list(map(median,v[0]))
        print(f,m,k,median(v[0][0]+v[0][1]),median(v[1][0]+v[1][1]),*[round(median(z)/b[j],6) for a in v[1:] for j,z in enumerate(a)],sep="\t")
