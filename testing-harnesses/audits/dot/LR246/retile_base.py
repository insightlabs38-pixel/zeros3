#!/usr/bin/env python3
"""Retained base-frame granularity cost at fixed 16KiB dictionary windows."""
from collections import defaultdict
import hashlib,json,random,sys
from pathlib import Path
from native_zstd import cfree,dfree,cc,dd,compress,expand,p95,ver
K=1024

def pairs(root,f,window):
    return [(root/f"{f}-{window}-{side}.tar").read_bytes() for side in ["old","new"]]

def split(data,width):
    return [data[i:i+width] for i in range(0,len(data),width)]

def screen(old,new,f,window):
    assert len(old)>=3*1024*K and len(new)>=3*1024*K
    bw=[4*K,16*K,64*K,256*K]
    versions={x: [len(compress(p))+8 for p in split(old,x)] for x in bw}
    base64=sum(versions[64*K])+17
    rng=random.Random(246)
    req=[rng.randrange(len(new)-4*K+1) for _ in range(512)]
    for w in [4*K,16*K]:
        plain=split(new,w)
        simple=[compress(p)for p in plain]
        n=0
        refs=[]
        best=[]
        ds=[]
        for i,x in enumerate(plain):
            a=max(0,min(len(old)-16*K,(i*w*len(old)//len(new))//K*K))
            dr=old[a:a+16*K]
            z=compress(x,dr)
            if len(z)>=len(simple[i]):
                z=simple[i]; dr=b""; refs.append(None)
            else:
                refs.append((a,a+len(dr)));n+=1
            best.append(z);ds.append(dr)
            assert expand(z,len(x),dr)==x
        stored=sum(map(len,best))+9*len(best)+17
        independent_stored=sum(map(len,simple))+8*len(simple)+17
        entries=[]
        for a in req:
            lo,hi=a//w,(a+4*K-1)//w+1
            b=b"".join(expand(best[j],len(plain[j]),ds[j])for j in range(lo,hi))
            assert b[a-lo*w:a-lo*w+4*K]==new[a:a+4*K]
            entries.append((sum(len(simple[j])+8 for j in range(lo,hi)),
                            sum(len(best[j])+9 for j in range(lo,hi)),[r for r in refs[lo:hi]if r]))
        for x in bw:
            def refs_to_blocks(rr):
                return {j for a,b in rr for j in range(a//x,(b-1)//x+1)}
            base=versions[x]
            all_used=refs_to_blocks([r for r in refs if r])
            cold=[warm+sum(base[j]for j in refs_to_blocks(rr))for _,warm,rr in entries]
            retile=sum(base)+17-base64
            print(json.dumps(dict(family=f,window=window,target_width=w,base_width=x,code=ver().decode(),
                     old_sha=hashlib.sha256(old).hexdigest(),new_sha=hashlib.sha256(new).hexdigest(),
                     target_only_B=stored,plain_target_B=independent_stored,base_retile_vs_64_B=retile,
                     retained_if_expired_B=sum(base[j]for j in all_used),
                     independent_p95=p95([ind for ind,_,_ in entries]),
                     warm_p95=p95([hot for _,hot,_ in entries]),cold_p95=p95(cold),
                     cold_mean=sum(cold)/len(cold),dict_frames=n,exact=len(entries)),sort_keys=True))

try:
 root=Path(sys.argv[1])
 for f in ["curl","nginx"]:
    for win in ["early","later"]:
        screen(*pairs(root,f,win),f,win)
finally:
 cfree(cc);dfree(dd)
