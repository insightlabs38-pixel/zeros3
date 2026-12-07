#!/usr/bin/env python3
"""Exact plaintext read pricing for filename-aligned earlier tar dictionaries.
Read tar headers only and operate on byte strings; never extract members.
"""
from bisect import bisect_right
import gzip,io,hashlib,json,random,sys,tarfile
from pathlib import Path
from native_zstd import cfree,dfree,cc,dd,compress,expand,p95,ver
K=1024

def load(path):
    with gzip.open(path,'rb') as g:
        b=g.read((80<<20)+1)
    assert len(b)<=80<<20
    names={}
    starts=[]
    vals=[]
    with tarfile.open(fileobj=io.BytesIO(b),mode="r:")as t:
        for f in t:
            if not f.isfile()or not f.size:continue
            name=f.name.partition("/")[2]
            if not name:continue
            rng=(f.offset_data,f.offset_data+f.size)
            starts.append(rng[0]);vals.append((name,rng))
            names[name]=rng if name not in names else None
    assert starts==sorted(starts)
    return b,names,starts,vals

def varlen(x):
    return max(1,(x.bit_length()+6)//7)

def screen(oldpath,newpath,label):
    old,names,_,_=load(oldpath)
    new,_,starts,vals=load(newpath)
    def file_anchor(p):
        i=bisect_right(starts,p)-1
        if i<0:return (0,0)
        name,(lo,hi)=vals[i]
        r=names.get(name)
        if not r or p>=hi:return (0,0)
        a,b=r
        w=min(16*K,b-a)
        x=max(a,min(b-w,a+(p-lo)))
        return (x,x+w)
    for win,start in [("early",0),("later",3<<20)]:
        finish=start+(3<<20)
        assert finish<=min(len(old),len(new))
        tile=new[start:finish]
        rng=random.Random(247)
        need=[rng.randrange(0,len(tile)-4*K+1)for _ in range(512)]
        for width in [4*K,16*K]:
            w=[tile[j:j+width]for j in range(0,len(tile),width)]
            independent=[compress(s)for s in w]
            normal=sum(map(len,independent))+8*len(w)+17
            for mode in ["relative","file-aligned"]:
                # LR246 relative slices stay in the same prior 3MiB window.
                # The metadata-aware strategy may reach other old regions,
                # and always pays its explicit byte offset and length.
                refs=[];frames=[];dicts=[];idx=[];count=0
                for j,s in enumerate(w):
                    if mode=="file-aligned":
                        a,b=file_anchor(start+j*width)
                    else:
                        a=min(finish-16*K,start+j*width)
                        b=a+16*K
                    d=old[a:b]
                    q=compress(s,d)if d else independent[j]
                    extra=varlen(a+1)+varlen(b-a)if mode=="file-aligned"else 0
                    if d and len(q)+extra<len(independent[j]):
                        refs.append((a,b));idx.append(9+extra);count+=1
                    else:
                        refs.append(None);idx.append(9);q=independent[j];d=b""
                    frames.append(q);dicts.append(d)
                    assert expand(q,len(s),d)==s
                bytes_on_disk=sum(map(len,frames))+sum(idx)+17
                samples=[]
                for pos in need:
                    lo,hi=pos//width,(pos+4*K-1)//width+1
                    out=b"".join(expand(frames[j],len(w[j]),dicts[j])for j in range(lo,hi))
                    assert out[pos-lo*width:pos-lo*width+4*K]==tile[pos:pos+4*K]
                    samples.append((sum(8+len(independent[j])for j in range(lo,hi)),
                         sum(idx[j]+len(frames[j])for j in range(lo,hi)),[x for x in refs[lo:hi]if x]))
                for bw in [16*K,64*K]:
                    def touched(rs):return {j for a,b in rs for j in range(a//bw,(b-1)//bw+1)}
                    mem={}
                    def charge(ids):
                        for j in ids:
                            if j not in mem:mem[j]=len(compress(old[j*bw:(j+1)*bw]))+8
                        return sum(mem[j]for j in ids)
                    print(json.dumps(dict(label=label,lib=ver().decode(),window=win,strategy=mode,
                      width=width,base_width=bw,logical_target_sha=hashlib.sha256(tile).hexdigest(),
                      target_B=bytes_on_disk,independent_B=normal,paid_anchors_B=charge(touched([x for x in refs if x])),
                      dict_used=count,exact=len(samples),independent_p95=p95([a for a,_,_ in samples]),
                      warm_p95=p95([b for _,b,_ in samples]),cold_p95=p95([b+charge(touched(rr))for _,b,rr in samples])),sort_keys=True))

try:
 for a,b,c in zip(sys.argv[1::3],sys.argv[2::3],sys.argv[3::3]):screen(a,b,c)
finally:
 cfree(cc);dfree(dd)
