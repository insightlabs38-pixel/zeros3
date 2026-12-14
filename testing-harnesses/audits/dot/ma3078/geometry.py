#!/usr/bin/env python3
"""No I/O: maximum shard occupancy before page-eviction policy."""
from collections import Counter
import json,random,statistics

MASK=(1<<64)-1
M=0xff51afd7ed558ccd
G=0x9e3779b97f4a7c15
H=0xc4ceb9fe1a85ec53

def mix(x):
    x=((x^(x>>30))*0xbf58476d1ce4e5b9)&MASK
    x=((x^(x>>27))*0x94d049bb133111eb)&MASK
    return x^(x>>31)

def shard(gen,hist,page,mode):
    salt=(gen*M)&MASK
    if hist:salt^=H
    if mode=="stock":
        h=(gen*G + page*M)&MASK
        return (h^(H if hist else 0))>>32&15
    if mode=="high":
        return ((salt+page*G)&MASK)>>60
    if mode=="avalanche":
        return mix((salt+page*G)&MASK)>>60
    return (mix((salt+(page>>4)*G)&MASK)^page)&15

def replay(length,stride,cap):
    rng=random.Random(3078)
    starts=[0,1,15,16,1023,1048576] + [rng.randrange(2**32-length*abs(stride)-1) for _ in range(58)]
    rows={}
    for m in ("stock","high","avalanche","group-mix"):
        vals=[]
        for g in (1,2,64,6871,2**32+1):
            for hist in (0,1):
                for start in starts:
                    cnt=Counter(shard(g,hist,start+i*stride,m) for i in range(length))
                    vals.append((max(cnt.values()),sum(max(0,x-cap) for x in cnt.values())))
        rows[m]={"median_max_shard":statistics.median(x[0] for x in vals),
                 "worst_max_shard":max(x[0] for x in vals),
                 "fraction_over_cap":sum(x[1]!=0 for x in vals)/len(vals),
                 "mean_excess_pages":statistics.fmean(x[1] for x in vals)}
    return {"count":length,"stride":stride,"per_shard_cap_pages":cap,"windows_per_arm":len(starts)*10,"arms":rows}
if __name__=="__main__":
    checks=[replay(n,stride,cap) for n,cap in [(16,3),(48,3),(256,15),(1536,127)]
            for stride in [1,2,4,16,17,64,89,233,1024]]
    a=[shard(6871,False,p,"stock") for p in range(16)]
    assert len(set(a))==4
    assert all(len({shard(g,h,i,"group-mix") for i in range(k,k+16)})==16
               for k in range(0,1024,16) for g in [1,6871] for h in [False,True])
    print(json.dumps({"incumbent_first_16":a,"lanes":checks},indent=2))
