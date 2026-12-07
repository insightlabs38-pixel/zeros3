#!/usr/bin/env python3
"""Compare native pack paths only; don't claim local results represent WAN."""
from collections import defaultdict
from statistics import median
import re
import sys
a=defaultdict(dict)
for s in open(sys.argv[1]):
    if 'LR266 file=' not in s or ' trial=' not in s:
        continue
    x=dict(re.findall(r"(\w+)=([^\s]+)",s))
    k=(x["file"],int(x["n"]))
    t=(int(x["trial"]),x["cold"]=="true")
    assert t not in a[k]
    a[k][t]=x
print("file\tn\tpairs\ttraceMatchedPairs\tqualified\twarmAccountedB\tcoldMedianAccountedB\tcoldMedianPackB\tcoldWarmMedianTimeRatio")
assert len(a)==6
for (f,n),v in sorted(a.items()):
    assert len(v)==36
    records=[]
    for i in range(18):
        x,y=v[i,True],v[i,False]
        for z in ("digest","off"):
            assert x[z]==y[z],(z,x,y)
        if (x["packedB"],x["reads"]) != (y["packedB"],y["reads"]):
            continue
        records.append(tuple(int(q) for q in (x["pages"],x["warmAfter"],x["evictionErrors"],x["physicalB"],y["physicalB"],x["packedB"],x["wallNS"],y["wallNS"])))
    good=sum(r[0]>0 and r[1]<=max(1,int(.05*r[0])) and r[2]==0 and r[3]>=4096 and r[4]<=0.1*r[5] for r in records)
    assert records, "no engine-trace-matched pairs"
    ratio=median(r[-2]/r[-1] for r in records)
    print(f,n,18,len(records),"yes" if good>=16 and ratio>=1.3 else "no",sum(r[4] for r in records),median(r[3] for r in records),median(r[5] for r in records),round(ratio,3),sep="\t")
