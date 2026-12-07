#!/usr/bin/env python3
import collections
import re
from pathlib import Path
from statistics import median
import sys

r=Path(sys.argv[1]); a={}; allids=[]
for mode in ("normal","random"):
    found=collections.defaultdict(dict); ids=collections.defaultdict(dict); n=0
    for l in (r/f"{mode}.log").read_text().splitlines():
        if l=="PASS": n+=1
        if "LR272 " not in l: continue
        x=dict(re.findall(r"(\w+)=([^\s]+)",l))
        if "input" in x:
            ids[n][x["file"]]=tuple(x[k] for k in ("input","root","recipe"))
        elif "trial" in x:
            assert x["advice"]==mode
            k=(x["cell"], x["span"],x["pattern"],int(x["trial"]))
            assert k not in found[n]
            found[n][k]=x
    assert n==2 and len(ids[0])==3 and ids[0]==ids[1]
    assert set(found[0])==set(found[1]) and len(found[0])==3*2*2*12
    allids.append(ids[0]);a[mode]=found
assert allids[0]==allids[1]
print("file\tspan\tpattern\tpair\ttotal\tqualifiedSameTrace\tcandidateBytesRatio\tcandidateWallRatio\tbaseMedianB\tcandidateMedianB")
for f,n,p,_ in (k for k in sorted(a["normal"][0]) if k[-1]==0):
    for i in range(2):
        v=[]
        for j in range(12):
            x=a["normal"][i][f,n,p,j];y=a["random"][i][f,n,p,j]
            assert x["digest"]==y["digest"] and x["requests"]==y["requests"]
            def cold(z):
                return int(z["pages"])>0 and int(z["resident"])<=max(1,int(z["pages"])//20) and int(z["proved"])>0 and int(z["unknown"])==0 and int(z["newCacheOpens"])==0 and int(z["eviction"])==0 and int(z["adviceErrors"])==0 and int(z["physicalB"])>=4096
            if not (cold(x) and cold(y)) or (x["packB"],x["packReads"]) != (y["packB"],y["packReads"]):continue
            v.append((int(x["physicalB"]),int(y["physicalB"]),int(y["wallNs"])/int(x["wallNs"])))
        print(f,n,p,i,12,len(v),*( (median(b/a for a,b,_ in v),median(t for *_,t in v),median(a for a,b,_ in v),median(b for a,b,_ in v)) if v else ("","","","")),sep="\t")
