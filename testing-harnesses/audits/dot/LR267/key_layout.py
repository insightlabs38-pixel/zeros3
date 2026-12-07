#!/usr/bin/env python3
"""Exact logical namespace page accounting, not a new engine writer."""
from bisect import bisect_left, bisect_right
import hashlib
from pathlib import Path
import struct
import sys
import tarfile

def uv(n):
    b=bytearray()
    while n>=128:
        b.append((n&127)|128)
        n>>=7
    b.append(n)
    return b

def duv(s,p):
    n=0
    for k in range(0,70,7):
        v=s[p]
        p+=1
        n|=(v&127)<<k
        if not v&128:
            return n,p
    raise ValueError("bad uvarint")

def lcp(a,b):
    n=min(len(a),len(b)); p=0
    while p<n and a[p]==b[p]:
        p+=1
    return p

def input_names(p,bucket=b"b"):
    with tarfile.open(p, "r:*") as f:
        return sorted({bucket+b"\0"+i.name.encode("utf-8","surrogateescape") for i in f if i.isreg()})

def frames(keys, size, every, rear):
    out=[]; body=bytearray(); offsets=[]; rows=[]
    shared_b=extra_key_b=0
    payload=bytes(size)
    for ki,k in enumerate(keys):
        if len(rows)%every:
            shared=lcp(rows[-1],k)
            control=len(rows[-1])-shared if rear else shared
        else:
            offsets.append(len(body))
            shared=control=0
        u=uv(control)
        shared_b+=len(u)
        extra_key_b+=len(k)-shared
        body+=u+uv(len(k)-shared)+uv(size)+k[shared:]+payload
        rows.append(k)
        if len(body)>=16384 or ki==len(keys)-1:
            # The CRC has fixed width; costed, not presented as the native CRC.
            contents=body+struct.pack("<"+"I"*len(offsets),*offsets)+struct.pack("<III",len(offsets),len(rows),0)
            decoded=[]; ptr=0; restarts=[]
            for i in range(len(rows)):
                if i%every==0:
                    restarts.append(ptr)
                a,ptr=duv(contents,ptr)
                b,ptr=duv(contents,ptr)
                n,ptr=duv(contents,ptr)
                prev=decoded[-1] if decoded else b""
                shared=(len(prev)-a if rear else a) if i%every else 0
                assert 0<=shared<=len(prev)
                decoded.append(prev[:shared]+bytes(contents[ptr:ptr+b]))
                assert contents[ptr+b:ptr+b+n]==payload
                ptr+=b+n
            assert decoded==rows and ptr==len(body) and restarts==offsets
            out.append((tuple(decoded),len(contents),16+len(decoded[0])))
            body=bytearray(); offsets=[]; rows=[]
    assert sum(len(r) for r,_,_ in out)==len(keys)
    return out,shared_b,extra_key_b

def measure(keys, size, every, rear):
    pages,shared,suffix=frames(keys,size,every,rear)
    first=[r[0] for r,_,_ in pages]
    sep=[first[0]]
    for old,new in zip(pages,first[1:]):
        prev=old[0][-1]
        p=lcp(prev,new)
        tiny=new[:p+1]
        assert prev<tiny<=new
        sep.append(tiny)
    directory=sum(d for _,_,d in pages)
    stripped=16*len(first)+sum(map(len,sep))
    hitsteps=[]; misssteps=[]; miss_swaps=0
    rootkeys=set(keys)
    for pi,(rows,_,_) in enumerate(pages):
        for i,k in enumerate(rows):
            hitsteps.append(i%every+1)
            assert bisect_right(first,k)-1==pi==bisect_right(sep,k)-1
    def lower(page,q):
        r=pages[page][0]
        i=bisect_left(r,q)
        return r[i] if i<len(r) else (first[page+1] if page+1<len(first) else None)
    for miss in sorted({k+b"\0" for k in keys}.union(sep).union((b"\0",b"\xff"))-rootkeys):
        p=max(bisect_right(first,miss)-1,0)
        q=max(bisect_right(sep,miss)-1,0)
        miss_swaps+=p!=q
        want=bisect_left(keys,miss)
        assert lower(p,miss)==lower(q,miss)==(keys[want] if want<len(keys) else None)
        old=pages[p][0]
        start=max(0,bisect_right(old[::every],miss)-1)*every
        end=bisect_right(old,miss)
        misssteps.append(min(len(old)-start,max(1,end-start+1)))
    def q95(x): return sorted(x)[(95*len(x)+99)//100-1]
    return (len(pages),sum(n for _,n,_ in pages),directory,stripped,shared,suffix,q95(hitsteps),q95(misssteps),miss_swaps)

files=[Path(p) for p in sys.argv[1:]]
families={}
for p in files:
    print(f"{p.name}\t{hashlib.sha256(p.read_bytes()).hexdigest()}",file=sys.stderr)
    families[p.name]=input_names(p)
families["combined-organic"]=sorted(set().union(*families.values()))
families["long-prefix-stress"]=sorted(b"b\0"+b"version-history/revision/cached/"*8+k.split(b"\0",1)[1] for k in families[files[0].name])
print("family\tkeys\tmean_key_B\tpayload\trestart\tcoding\tpages\tpage_B\tdirectory_array_B\tseparator_directory_B\tshared_varint_B\tsuffix_B\thit_scan_p95\tmiss_scan_p95\tmiss_page_switches")
for name,keys in families.items():
    for size in (8,64,144,320):
        for every in (8,16,32,64):
            for rear in (False,True):
                x=measure(keys,size,every,rear)
                print(name,len(keys),round(sum(map(len,keys))/len(keys),2),size,every,"rear" if rear else "front",*x,sep="\t")
