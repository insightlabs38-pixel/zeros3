"""Read-only physical-layout accounting for intact, pinned native pack copies."""
from collections import Counter
from pathlib import Path
from hashlib import sha256
from random import Random
import json
import struct
import sys

def le(fmt, data, i):
    return struct.unpack_from("<"+fmt, data, i)[0]

def crc_table():
    table=[]
    for k in range(256):
        for _ in range(8):k=k>>1^(0x82f63b78 if k&1 else 0)
        table.append(k)
    return table

CRC=crc_table()
def crc32c(b):
    n=0xffffffff
    for x in b:n=(n>>8)^CRC[(x^n)&255]
    return n^0xffffffff

def packs(root):
    out={}; entries=0; sizes={}
    for f in sorted((Path(root)/"packs").glob("*.pack")):
        b=f.read_bytes()
        sizes[f.stem]=len(b)
        assert b[:4]==b"ZSPK" and b[-64:-60]==b"ZSPF"
        v=le("H",b,4)
        assert v in (1,2) and v==le("H",b,len(b)-60)
        footer=b[-64:];end=len(b)-64
        assert crc32c(footer[:60])==le("I",footer,60)
        identity=sha256(memoryview(b)[:end]).digest()
        assert identity==footer[24:56] and f.stem==identity.hex()
        count,start=struct.unpack_from("<QQ",footer,8)
        assert end==start+52*count and crc32c(memoryview(b)[start:end])==le("I",footer,56)
        hdr=44 if v==1 else 16
        at=16
        for i in range(count):
            q=start+52*i;key=b[q:q+32]
            offset,stored,logical,codec=struct.unpack_from("<QIIB",b,q+32)
            assert at==offset-hdr and offset+stored<=start and b[q+49:q+52]==b"\0"*3
            out.setdefault(key,[]).append((f.stem,at,offset+stored,logical,codec))
            at=offset+stored;entries+=1
        assert at==start
    assert entries>0
    return out,entries,sizes

def cohort(root, width):
    paths=[Path(root)/f"libarchive-3.8.{v}.tar.gz" for v in ("7","8","9")]
    if width==64:
        corpus=b"".join(p.read_bytes()[(i+1)*4096:(i+1)*4096+(131072//3+(i<131072%3))*64] for i,p in enumerate(paths))
        assert len(corpus)==131072*64
        return [corpus[64*start:64*(start+128)] for start in [((i+1)*16001)%(131072-128) for i in range(8)]]
    corpus=b"".join(p.read_bytes()[(i+1)*84*1024:(i+1)*84*1024+96*width] for i,p in enumerate(paths))
    assert len(corpus)==288*width
    return [corpus[i*8*width:(i+1)*8*width] for i in range(36)]

def reqs(cohort_bytes,width):
    n=96 if width==64 else 108
    for i in range(n):
        j=i%8 if width==64 else (i*19+11)%36
        blob=cohort_bytes[j]
        at,end=0,len(blob)
        if width==64 and i%3:
            at=(i*331+19)%(len(blob)-1450);end=at+991+(i%3)*97
        elif width!=64 and i%12:
            size=54133 if i%3==0 else 4096
            at=(i*761+17)%(len(blob)-size);end=at+size
        yield [sha256(blob[k*width:(k+1)*width]).digest() for k in range(at//width,(end+width-1)//width)]

def merge(records,gap,cap):
    n=0; byte_count=0;last=None
    for f,a,b,_,_ in records:
        if last is not None and f==last[0] and 0<=a-last[2]<=gap and b-last[1]<=cap:
            byte_count+=b-last[2]
            last=f,last[1],b
        else:
            n+=1;byte_count+=b-a;last=f,a,b
    return n,byte_count

def windows(records,size,files):
    # Request-local FIFO of eight windows, perfect same-window settlement.
    # The real prefetch workers can issue duplicate overlapping reads.
    cached=[]
    reads=stored=0
    for f,lo,hi,_,_ in records:
        if any(f==p and a<=lo and hi<=b for p,a,b in cached):
            continue
        start=lo&-size;end=min(files[f],max(start+size,hi))
        assert end>=hi
        cached.append((f,start,end))
        if len(cached)>8:cached.pop(0)
        reads+=1;stored+=end-start
    return reads,stored

def lens(store,root,width):
    loc,entries,sizes=packs(store)
    trace=list(reqs(cohort(root,width),width))
    distinct={k for line in trace for k in line}
    assert all(len(loc[k])==1 and loc[k][0][3]==width for k in distinct), "fixture must have unique exact-width records"
    allsort=sorted(loc)
    # How much adjacent physical placement survives sorting by content ID?
    adjacent=sum(loc[a][0][0]==loc[b][0][0] and loc[a][0][2]==loc[b][0][1]
                 for a,b in zip(allsort,allsort[1:]))
    totals=Counter()
    rng=Random(818)
    limits=[(g,c) for g in (0,4096,65536) for c in (256<<10,1<<20)]
    for keys in trace:
        for size in (4096,16384,65536,131072):
            n,b=windows([loc[k][0] for k in keys],size,sizes)
            totals[f"aligned/{size}/runs"]+=n
            totals[f"aligned/{size}/bytes"]+=b
        for order in ("manifest","digest","grouped-physical","shuffled-control"):
            ids=keys[:]
            if order=="digest":ids.sort()
            if order=="shuffled-control":rng.shuffle(ids)
            seq=[loc[k][0] for k in ids]
            if order=="grouped-physical":seq.sort()
            for g,c in limits:
                n,b=merge(seq,g,c)
                totals[f"{order}/{g}/{c}/runs"]+=n
                totals[f"{order}/{g}/{c}/bytes"]+=b
    return dict(width=width,records=entries,distinct_requested=len(distinct),
                sha_adjacent_physical=adjacent,requests=len(trace),
                demand=sum(map(len,trace)),totals=dict(totals))

if __name__=="__main__":
    root=sys.argv[1]
    out=[lens(sys.argv[2],root,64)]
    if len(sys.argv)>3:out.append(lens(sys.argv[3],root,65536))
    print(json.dumps(out,indent=2,sort_keys=True))
