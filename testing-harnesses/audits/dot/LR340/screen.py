#!/usr/bin/env python3
"""Packed cache reference on captured native CRC-valid entries. No engine writes."""
from hashlib import sha256
import itertools
import os
from pathlib import Path
import struct
import sys
import tempfile

H=struct.Struct("<4sII")
E=struct.Struct("<33sQI")
def alloc(p): return p.stat().st_blocks*512

def segments(rows,cap,bykind):
    q=sorted(rows,key=lambda x:(x[0][0],x[0][1:]) if bykind else (x[0][1:],))
    buf=[];n=0
    for row in q:
        cost=len(row[1])+E.size
        if buf and (n+cost>cap or bykind and row[0][0]!=buf[-1][0][0]):
            yield buf
            buf=[];n=0
        n+=cost;buf.append(row)
    if buf:yield buf

def durable_tmp(path,data):
    with path.open("xb") as f:
        f.write(data);f.flush();os.fsync(f.fileno())

def materialize(rows,cap,bykind,inline):
    # Physical cache data are exact existing entry frames. The compact index
    # is independently read for the check; both file block counts are paid.
    with tempfile.TemporaryDirectory() as temp:
        root=Path(temp)
        result=[];count=0;written=0
        for i,group in enumerate(segments(rows,cap,bykind)):
            pack=root/f"{i}.pc"
            index=root/f"{i}.idx"
            data=bytearray()
            ix=bytearray(H.pack(b"R340",1,len(group)))
            expected={}
            for key,val,orig in group:
                ix+=E.pack(key,len(data),len(val))
                data+=val
                expected[key]=val
            if inline:
                durable_tmp(pack,ix+data)
                with pack.open("rb") as ff:exact=ff.read(len(ix))
                base=len(ix)
            else:
                durable_tmp(pack,data);durable_tmp(index,ix)
                exact=index.read_bytes()
                base=0
            n=len(data)+len(ix)
            head=H.unpack_from(exact)
            if head!=(b"R340",1,len(group)) or len(exact)!=H.size+len(group)*E.size:
                raise ValueError("index header mismatch")
            with pack.open("rb") as f:
                for at in range(H.size,len(exact),E.size):
                    key,off,ln=E.unpack_from(exact,at)
                    if off>len(data) or ln>len(data)-off:
                        raise ValueError("extent crosses data file")
                    f.seek(base+off)
                    if f.read(ln)!=expected.pop(key):
                        raise ValueError("native cache entry changed")
            assert not expected
            result.append(([key for key,_,_ in group],alloc(pack)+(0 if inline else alloc(index))))
            written+=n;count+=1 if inline else 2
        return result,count,written,alloc(root)

def check(family):
    rows=[]
    for f in family.iterdir():
        tag=f.name
        key=tag[0].encode()+bytes.fromhex(tag[1:])
        b=f.read_bytes()
        if len(key)!=33 or len(b)<45 or b[4:37]!=key:
            raise ValueError("missing captured native entry header")
        rows.append((key,b,alloc(f)))
    native=sum(row[2] for row in rows)
    directory=alloc(family)
    for cap in (32<<10,128<<10,512<<10):
      for bykind,inline in itertools.product((False,True),repeat=2):
        initial,nfile,writes,ad=materialize(rows,cap,bykind,inline)
        livefile=sum(p for _,p in initial)
        print(f"layout family={family.name} cap={cap} kind={bykind} inline={inline} entries={len(rows)} packed_files={nfile} native_alloc={native} packed_alloc={livefile} native_dir={directory} packed_dir={ad} wire={writes} exact=true")
        for name,keep in [
            ("50pct",lambda k:int.from_bytes(sha256(k).digest()[:4],"little")%100<50),
            ("10pct",lambda k:int.from_bytes(sha256(k).digest()[:4],"little")%100<10),
            ("rank",lambda k:k[:1] in (b"S",b"P",b"O",b"R")),
        ]:
           survivors=[x for x in rows if keep(x[0])]
           lean={x[0] for x in survivors}
           before=sum(b for keys,b in initial if any(k in lean for k in keys))
           after,n,w,ad=materialize(survivors,cap,bykind,inline)
           total_after=sum(b for _,b in after)
           stock_after=sum(x[2] for x in survivors)
           print(f"retire family={family.name} cap={cap} kind={bykind} inline={inline} pattern={name} survivors={len(survivors)} stock_after={stock_after} parked={before} compact_after={total_after} compact_dir={ad} compact_write={w} exact=true")

for p in sorted(Path(sys.argv[1]).iterdir()):
    if p.is_dir():check(p)
