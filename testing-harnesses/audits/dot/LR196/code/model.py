"""Factor authenticated remote stub payloads into resident metadata and lazy dictionary witnesses."""
import json, os, random, statistics, sys, time, zlib
from collections import Counter, OrderedDict
from hashlib import sha256
from pathlib import Path
from struct import unpack_from

def factor(z):
    assert z[:5]==b"ZSRI\1"
    n,=unpack_from("<I",z,8)
    head=16+16*n
    at=head
    digests=[]
    proofs=[]
    parts=[z[:head]]
    members=[]
    for i in range(n):
        _,kind,size=unpack_from("<QB3xI",z,16+16*i)
        row=z[at:at+size]
        assert len(row)==size
        members.append((kind,size))
        if kind==0:
            assert size%32==0
            digests.extend(row[i:i+32] for i in range(0,size,32))
        if kind==1:
            k,=unpack_from("<H",row,2)
            assert size==36+36*k
            digests.extend(row[40+i*36:72+i*36] for i in range(k))
        if kind==2:
            proofs.append((at,size,sha256(row).digest()))
            row=None
        parts.append(row)
        at+=size
    assert at==len(z)
    return n,parts,proofs,Counter(digests),members

def join(parts,proofs,get):
    out=[]
    it=iter(proofs)
    for p in parts:
        if p is None:
            off,n,d=next(it)
            p=get(off,n)
            if len(p)!=n or sha256(p).digest()!=d:
                raise ValueError("dictionary read does not match verified index")
        out.append(p)
    return b"".join(out)

def simulate(keys,uses,wire,dictsize,cap,lazy,ndict=64):
    ix,dc=OrderedDict(), OrderedDict()
    indexMiss,dictMiss,read=0,0,0
    for key, use in zip(keys,uses):
        if key in ix:
            ix.move_to_end(key)
        else:
            read+=wire
            indexMiss+=1
            ix[key]=None
            if len(ix)>cap:ix.popitem(last=False)
        if not use: continue
        if key not in dc:
            dictMiss+=1
            if lazy: read+=dictsize
            dc[key]=None
            if len(dc)>ndict:dc.popitem(last=False)
    return indexMiss,dictMiss,read

def hybrid(keys,uses,wire,dictsize,icap,rcap,ndict=64):
    ix,raw,decoded=OrderedDict(),OrderedDict(),OrderedDict()
    indexMiss,dictMiss,local=0,0,0
    def likely(buf,key,cap):
        buf[key]=None
        buf.move_to_end(key)
        if len(buf)>cap: buf.popitem(last=False)
    for key,use in zip(keys,uses):
        loaded=key not in ix
        if loaded:
            indexMiss+=1
            local+=wire
            likely(raw,key,rcap)
        likely(ix,key,icap)
        if use and key not in decoded:
            dictMiss+=1
            if not loaded and key not in raw:
                local+=dictsize
            likely(decoded,key,ndict)
            likely(raw,key,rcap)
    return indexMiss,dictMiss,local

def main():
    p=Path(sys.argv[1])
    side=json.loads(p.read_bytes())
    fd=os.open(p.with_suffix(".pack"),os.O_RDONLY)
    read=lambda off,n:os.pread(fd,n,16+off)
    z=read(0,side["read_index_bytes"])
    assert sha256(z).hexdigest()==side["read_index_sha256"]
    n,parts,proofs,hashes,members=factor(z)
    assert proofs
    assert join(parts,proofs,read)==z
    def wrong(off,n):
        data=read(off,n)
        return data[:-1]+bytes([data[-1]^1])
    for mutation in (wrong,lambda off,n:read(off,n-1)):
        try:join(parts,proofs,mutation)
        except ValueError:pass
        else:raise AssertionError("inexact dictionary accepted")
    raw=len(z)
    omitted=sum(size for _,size,_ in proofs)
    costs=(raw+8*n,raw+8*n-omitted+48*len(proofs))
    dups=sum(hashes.values())-len(hashes)
    print("kind bytes",[(k,sum(size for kd,size in members if kd==k)) for k in range(3)])
    print("hashes",sum(hashes.values()),"duplicates",dups,"packed-zlib",len(zlib.compress(z)))
    print("dicts",len(proofs),"bytes",omitted,"zlib",sum(len(zlib.compress(read(o,s))) for o,s,_ in proofs),"resident-floor",costs)
    print("capacity-at-32MiB",(*((32<<20)//i for i in costs),))
    print("exact reconstruction and defensive refusal PASS")
    for mode in ("pread","pread+sha","sha"):
        times=[]
        for _ in range(7):
            start=time.perf_counter_ns()
            for _ in range(200):
                for off,sz,d in proofs:
                    if mode=="pread": read(off,sz)
                    elif mode=="pread+sha": assert sha256(read(off,sz)).digest()==d
                    else: assert sha256(z[off:off+sz]).digest()==d
            times.append((time.perf_counter_ns()-start)/200)
        print("local-warm-ns",mode,round(statistics.median(times)),[round(t) for t in times])
    os.close(fd)
    print("keys,shape,use,policy,index_misses,dict_misses,local_bytes")
    for keys in (64,256,512,1024):
        for mode in ("uniform","skew","drift"):
            rng=random.Random(196713)
            ks=[rng.randrange(keys) if mode=="uniform" else (int(keys*rng.random()**5)+(i//4000)*17*(mode=="drift"))%keys for i in range(30000)]
            flags=[rng.random() for _ in ks]
            for ratio in (.25,.75):
                for i,c in enumerate(costs):
                    output=simulate(ks,[v<ratio for v in flags],raw,omitted,(32<<20)//c,i==1)
                    print(keys,mode,ratio,"lazy" if i else "eager",*output)
                for raw_mib in (0,4,8,16):
                    indexslots=((32-raw_mib)<<20)//costs[1]
                    rawslots=(raw_mib<<20)//omitted
                    output=hybrid(ks,[v<ratio for v in flags],raw,omitted,indexslots,rawslots)
                    print(keys,mode,ratio,f"hybrid-{raw_mib}",*output)
if __name__=="__main__": main()
