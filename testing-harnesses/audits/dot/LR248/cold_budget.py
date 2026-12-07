#!/usr/bin/env python3
"""Exact two-anchor screen with a hard per-frame charged cold-byte budget."""
from bisect import bisect_right
import json,random,sys
from base_geometry import load,varlen
from native_zstd import compress,expand,p95,cc,dd,cfree,dfree,ver

K=1024
def candidates(oldpath,newpath,label):
    old,names,_,_=load(oldpath)
    new,_,starts,slices=load(newpath)
    def byname(cur):
        i=bisect_right(starts,cur)-1
        if i<0:return None
        name,(a,b)=slices[i]
        r=names.get(name)
        if not r or cur>=b:return None
        lo,hi=r
        w=min(16*K,hi-lo)
        pos=max(lo,min(hi-w,lo+cur-a))
        return pos,pos+w

    for window,beg in (("early",0),("later",3<<20)):
        end=beg+(3<<20)
        assert end<=min(len(old),len(new))
        target=new[beg:end]
        rng=random.Random(248)
        samples=[rng.randrange(0,len(target)-4*K+1) for _ in range(512)]
        for w in [4*K,16*K]:
            frames=[]
            for j in range(0,len(target),w):
                data=target[j:j+w]
                options=[("independent",compress(data),None,0)]
                x=min(end-16*K,beg+j)
                for mode,anchor in [("relative",(x,x+16*K)),("file",byname(beg+j))]:
                    if not anchor: continue
                    a,b=anchor
                    compressed=compress(data,old[a:b])
                    # Side table records only actual anchored ordinals; charge
                    # ordinal + mode, and explicit offsets/length for file rule.
                    tag=varlen(j//w+1)+1+(varlen(a+1)+varlen(b-a) if mode=="file" else 0)
                    if len(compressed)+tag<len(options[0][1]):
                        options.append((mode,compressed,anchor,tag))
                for _,p,at,_ in options:
                    ddict=old[at[0]:at[1]]if at else b""
                    assert expand(p,len(data),ddict)==data
                frames.append(options)
            newind=sum(len(m[0][1])+8 for m in frames)+17

            for bw in [16*K,64*K]:
                sizes={}
                def touched(a,b):
                    return range(a//bw,(b-1)//bw+1)
                def charge(js):
                    for j in js:
                        if j not in sizes:
                            sizes[j]=len(compress(old[j*bw:(j+1)*bw]))+8
                    return sum(sizes[j]for j in js)
                for budget in [1.0,1.5,2.0,3.0,6.0,None]:
                    chosen=[]; allseen=set()
                    modes={"independent":0,"relative":0,"file":0}
                    for arr in frames:
                        baseline=len(arr[0][1])+8
                        ok=[]
                        for mode,p,at,extra in arr:
                            dep = charge(touched(*at))+17 if at else 0
                            if budget is None or 8+len(p)+extra+dep <= budget*baseline:
                                ok.append((len(p)+extra,p,at,extra,mode))
                        _,p,at,extra,mode=min(ok,key=lambda x:x[0])
                        chosen.append((p,at,len(p)+8+extra))
                        modes[mode]+=1
                        if at:allseen.update(touched(*at))
                    result=sum(c for _,_,c in chosen)+17+(17 if allseen else 0)
                    warm,cold,base=[],[],[]
                    for a in samples:
                        lo,hi=a//w,(a+4*K-1)//w+1
                        data=b"".join(expand(p,min(w,len(target)-i*w),old[at[0]:at[1]]if at else b"")
                           for i,(p,at,_)in enumerate(chosen[lo:hi],start=lo))
                        assert data[a-lo*w:a-lo*w+4*K]==target[a:a+4*K]
                        hot=sum(n for _,_,n in chosen[lo:hi])
                        anchors={j for _,at,_ in chosen[lo:hi] if at for j in touched(*at)}
                        fetch=hot+charge(anchors)+(17 if anchors else 0)
                        ind=sum(len(x[0][1])+8 for x in frames[lo:hi])
                        if budget is not None:assert fetch<=budget*ind
                        warm.append(hot);cold.append(fetch);base.append(ind)
                    print(json.dumps(dict(family=label,window=window,target_width=w,base_width=bw,budget=budget,
                      strategy_counts=modes,independent_storage_B=newind,target_B=result,
                      charged_base_after_expiry_B=charge(allseen),independent_p95=p95(base),
                      warm_p95=p95(warm),cold_p95=p95(cold),exact=len(samples),lib=ver().decode()),sort_keys=True))

try:
 for old,new,label in zip(sys.argv[1::3],sys.argv[2::3],sys.argv[3::3]):candidates(old,new,label)
finally:
 cfree(cc);dfree(dd)
