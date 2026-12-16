#!/usr/bin/env python3
"""Minimal read-only Vortex v1 plain segment locator; no layout or codec parsing."""
from pathlib import Path
import os,struct

class Refusal(ValueError): pass

def req(test,reason):
    if not test:raise Refusal(reason)

def get(b,p,fmt):
    n=struct.calcsize(fmt)
    req(0<=p<=len(b)-n,"scalar bounds")
    return struct.unpack_from(fmt,b,p)[0]

def table(b,p):
    q=p-get(b,p,"<i")
    v,w=get(b,q,"<H"),get(b,q+2,"<H")
    req(v>=4 and not v%2 and q+v<=len(b),"vtable extent")
    req(w>=4 and p+w<=len(b),"table extent")
    def field(i,n):
        j=q+4+i*2
        a=get(b,j,"<H") if j+2<=q+v else 0
        req(a==0 or 4<=a<=w-n,"field extent")
        return p+a if a else None
    return field

def indirect(b,p):
    q=get(b,p,"<I")
    req(q>=4 and p+q<len(b),"relative target")
    return p+q

def root(b):
    return table(b,indirect(b,0))

def value(b,field,i,fmt,default=0):
    p=field(i,struct.calcsize(fmt))
    return default if p is None else get(b,p,fmt)

def parse(path):
    with Path(path).open("rb") as f:
        size=os.fstat(f.fileno()).st_size
        seen=0
        def pull(a,n):
            nonlocal seen
            req(0<=a<=size-n and n>=0,"file bounds")
            f.seek(a);r=f.read(n);seen+=len(r)
            req(len(r)==n,"short file input")
            return r
        req(size>=12 and pull(0,4)==b"VTXF","start magic")
        end=pull(size-8,8)
        v,n=struct.unpack_from("<HH",end)
        req(v==1 and end[4:]==b"VTXF" and 8<=n<=65527,"v1 postscript")
        p=size-8-n
        ps=pull(p,n)
        m=root(ps)
        req(m(4,4) is None,"custom metadata not supported by the scout")
        caps=[]
        for slot in range(4):
            at=m(slot,4)
            if at is None:
                req(slot not in (1,3),"required metadata locator")
                continue
            row=table(ps,indirect(ps,at))
            req(row(3,4) is None and row(4,4) is None,"opaque footer codec")
            a=value(ps,row,0,"<Q")
            n=value(ps,row,1,"<I")
            align=value(ps,row,2,"<B")
            req(align<=20,"metadata alignment cap")
            req(4<=a<a+n<=p and 0<n<=16<<20,"metadata extent")
            caps.append((a,a+n,slot))
        a,z=next((a,z) for a,z,slot in caps if slot==3)
        b=pull(a,z-a)
        ft=root(b)
        req(ft(3,4) is None and ft(4,4) is None,"codec dictionaries unsupported")
        at=ft(2,4)
        req(at is not None,"segment vector missing")
        i=indirect(b,at)
        n=get(b,i,"<I")
        req(n<=1<<20 and i+4+16*n<=len(b),"segment vector bound")
        segs=[]
        for j in range(i+4,i+4+16*n,16):
            a,z,align,comp,enc=struct.unpack_from("<QIBBH",b,j)
            req(comp==0 and enc==0 and align<=20,"plain segment flags only")
            req(4<=a<=min(x[0] for x in caps)-z,"segment file bounds")
            if z:segs.append((a,a+z))
        layout=sorted(segs+[(a,b) for a,b,_ in caps])
        req(all(a[1]<=b[0] for a,b in zip(layout,layout[1:])),"physical overlap: normal fallback")
        return {"segments":segs,"metadata":caps,"postscript":(p,size),"read_bytes":seen,"file_bytes":size}
