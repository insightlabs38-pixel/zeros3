"""Disposable plan-cache lifetime overlay, only a scratch format reference."""
from pathlib import Path
from hashlib import sha256
import itertools
import os
import struct
import sys
import tempfile

I=struct.Struct("<33sIQI")
H=struct.Struct("<4sII32s")
VERSION=b"OL44"

def checked(bitmap,index):
    if len(bitmap)<H.size+32 or sha256(bitmap[:-32]).digest()!=bitmap[-32:]:
        raise ValueError("torn visibility state")
    version,n,size,digest=H.unpack_from(bitmap)
    usedbytes=(n+7)//8
    if version!=VERSION or len(index)!=n*I.size or size!=usedbytes or len(bitmap)!=H.size+size+32 or sha256(index).digest()!=digest:
        raise ValueError("visibility state for another index")
    live=bitmap[H.size:-32]
    if n%8 and live and live[-1]>>(n%8):
        raise ValueError("nonzero padding")
    return live

def fswrite(path,v):
    with path.open("xb") as f:
        f.write(v);f.flush();os.fsync(f.fileno())

def make(input_,cap,bykind,want):
    source=[]
    for f in sorted(input_.iterdir()):
        k=f.name[:1].encode()+bytes.fromhex(f.name[1:])
        b=f.read_bytes()
        if len(k)!=33 or k!=b[4:37]:raise ValueError("native key")
        source.append((k,b,f.name))
    source.sort(key=lambda x:(x[0][:1],x[0][1:]) if bykind else x[0][1:])
    groups=[];ix=bytearray();seen=set();liveseen=set()
    needed=set()
    bits=bytearray((len(source)+7)//8)
    for i,(key,b,name) in enumerate(source):
        if key in seen:raise ValueError("duplicate key")
        seen.add(key)
        if not groups or len(groups[-1][1])+len(b)>cap or (bykind and groups[-1][0]!=key[:1]):
            groups.append((key[:1],bytearray()))
        part=len(groups)-1
        p=groups[part][1]
        ix+=I.pack(key,part,len(p),len(b));p+=b
        if name in want:
            needed.add(part)
            bits[i//8]|=1<<(i%8)
            liveseen.add(name)
    if liveseen!=want:raise ValueError("stale liveness selection")
    v=H.pack(VERSION,len(source),len(bits),sha256(ix).digest())+bits
    vis=v+sha256(v).digest()
    return source,groups,ix,vis,needed

def test(family):
    expected=set((family/"retained.txt").read_text().splitlines())
    stock=sum(f.stat().st_blocks*512 for f in (family/"before").iterdir() if f.name in expected)
    for cap,bykind in itertools.product((32768,131072,524288),(False,True)):
        source,groups,ix,vis,needed=make(family/"before",cap,bykind,expected)
        malformed=[vis[:-1],vis[:-33]+bytes([vis[-33]^1])+vis[-32:]]
        for variant in malformed:
            try:checked(variant,ix)
            except ValueError:pass
            else:raise ValueError("bad visibility state admitted")
        other=bytearray(ix);other[-1]^=1
        try:checked(vis,other)
        except ValueError:pass
        else:raise ValueError("wrong-generation index admitted")
        with tempfile.TemporaryDirectory() as td:
            p=Path(td)
            fswrite(p/"index",ix)
            fswrite(p/"live",vis)
            for part in needed: fswrite(p/f"{part}.pack",groups[part][1])
            good_index=(p/"index").read_bytes()
            live=checked((p/"live").read_bytes(),good_index)
            near=0;far=0
            for i,(expected_key,raw,filename) in enumerate(source):
                key,part,off,n=I.unpack_from(good_index,i*I.size)
                if expected_key!=key or n!=len(raw):raise ValueError("index key or length")
                if not live[i//8]&(1<<(i%8)):
                    if filename in expected:raise ValueError("live key lost")
                    far+=1
                    continue
                if filename not in expected:raise ValueError("retired key resurrected")
                path=p/f"{part}.pack"
                st=path.stat().st_size
                if off>st or n>st-off:raise ValueError("extent outside pack")
                with path.open("rb") as f:
                    f.seek(off)
                    if f.read(n)!=raw:raise ValueError("encoded frame differs")
                near+=1
            physical=sum(f.stat().st_blocks*512 for f in p.iterdir())
            meta=sum((p/f).stat().st_blocks*512 for f in ("index","live"))
            print(f"family={family.name} cap={cap} kind={bykind} live={near} misses={far} packed_segments={len(needed)} stock_retained={stock} overlay={physical} meta={meta} visibility_bytes={len(vis)} exact=true")
for family in sorted(Path(sys.argv[1]).iterdir()):
    if family.is_dir():test(family)
