#!/usr/bin/env python3
"""Check the loopback receipts against a page-aligned replay reference."""
from collections import defaultdict
from pathlib import Path
import re
import statistics
import sys

P=16<<10
pairs=defaultdict(dict)
totals=defaultdict(lambda:[0,0,0,0])
nrows=0
for line in Path(sys.argv[1]).read_text().splitlines():
    x=line.split("\t")
    if x[0]=="LR81":
        _,label,kind,enabled,offset,length,calls,wire,skip,ok=x
        nrows+=1
        offset,length,calls,wire,skip=map(int,(offset,length,calls,wire,skip))
        if kind=="present" and label!="compat":
            pairs[label,offset,length][enabled]=(calls,wire,skip,ok)
        if label=="compat":
            assert (ok=="false")== (kind in {"changed","unconfirmed"})
            assert skip==((786435//P)*P if kind=="present" else 0)
    if x[0]=="PROOF81":
        _,length,kind,metadata,calls,wire,skip,ok=x
        n,meta,calls,wire,skip=map(int,(length,metadata,calls,wire,skip))
        assert meta==32*((n+P-1)//P) and calls==2 and skip==((3*n//4)//P)*P
        assert (ok=="false")== (kind=="new-bytes")
        if ok=="true":assert wire==n+(3*n//4)%P
print("size\tpairs\tfull_replay_bytes\tpinned_bytes\tbytes_saved")
for (label,off,n),cs in pairs.items():
    b,c=cs["false"],cs["true"]
    assert b[-1]==c[-1]=="true" and b[0]==c[0]
    if label=="double":
        cuts=[12*P+7,24*P+9]
        have=[cuts[0]//P*P,(cuts[0]//P+cuts[1]//P)*P]
        assert b[0]==3 and b[1]==n+sum(cuts) and b[2]==0 and c[2]==sum(have) and c[1]==b[1]-have[-1]
        print("double interruptions",*b[:3],*c[:3],sep="\t")
        continue
    x=int(re.search(r"-(\d+)$",label)[1])
    k=n*x//100+3
    assert b[:3]==(2,n+k,0) and c[:3]==(2,n+k%P,k//P*P),(label,n,b,c)
    t=totals[n];t[0]+=1;t[1]+=b[1];t[2]+=c[1];t[3]+=c[2]
for n,t in sorted(totals.items()):print(n,*t,sep="\t")
print("total",*(sum(row[i] for row in totals.values()) for i in range(4)),sep="\t")
if len(sys.argv)>2:
    ns=defaultdict(list)
    for l in Path(sys.argv[2]).read_text().splitlines():
        x=l.split()
        if len(x)>=5 and x[0].startswith("BenchmarkLR81HashPages/"):
            n=int(x[0].split("/")[1].split("-")[0]);ns[n].append(float(x[2]))
    for n,values in sorted(ns.items()):
        print("hash_cpu",n,len(values),int(statistics.median(values)),sep="\t")
