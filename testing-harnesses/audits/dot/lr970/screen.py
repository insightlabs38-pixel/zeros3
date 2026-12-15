"""Exact framed screen, not the authors' rANS codec or a ZeroS3 file format."""
from array import array
import hashlib
import json
from pathlib import Path
import random
import struct
import sys
import zlib

D=Path(__file__).resolve().parent
Z=6
META=36   # model: one 32-byte content digest and a four-byte frame length

def words(raw,w):
    a=array("H" if w==2 else "I")
    assert a.itemsize==w
    a.frombytes(raw)
    if sys.byteorder!="little":a.byteswap()
    return a

def bits(a,w):
    x=array("H" if w==2 else "I",a)
    assert x.itemsize==w
    if sys.byteorder!="little":x.byteswap()
    return x.tobytes()

def lanes(a,w):
    x=bits(a,w)
    return b"".join(x[i::w] for i in range(w))

def unlanes(b,w):
    x=bytearray(len(b))
    n=len(b)//w
    for i in range(w):x[i::w]=b[n*i:n*(i+1)]
    return words(x,w)

def order(v,sign):
    return v ^ (2*sign-1 if v&sign else sign)

def unorder(v,sign):
    return v ^ (sign if v&sign else 2*sign-1)

def signed(v,sign):
    v&=2*sign-1
    return v if v<sign else v-2*sign

def zig(d):
    return 2*d if d>=0 else -2*d-1

def unzig(z):
    return z//2 if z%2==0 else -(z//2)-1

def residual(t,r,sign):
    return [zig(signed(order(a,sign)-order(b,sign),sign)) for a,b in zip(t,r,strict=True)]

def groups(r,dtype,shift):
    if shift<0:return [0]*len(r)
    drop,sign={"BF16":(7,32768),"F16":(10,32768),"F32":(23,1<<31)}[dtype]
    return [(b&(sign-1))>>(drop+shift) for b in r]

def conditioned(z,ctx):
    table={}
    raw=bytearray()
    acc=n=0
    for value,c in zip(z,ctx,strict=True):
        b=value.bit_length()
        tail=max(0,b-3)
        q=(value ^ (1<<(b-1)))>>tail if b else 0
        table.setdefault(c,bytearray()).append(4*b+q)
        acc|=(value&((1<<tail)-1))<<n
        n+=tail
        while n>=8:
            raw.append(acc&255)
            acc>>=8
            n-=8
    if n:raw.append(acc)
    result=bytearray()
    for c in sorted(table):
        stream=zlib.compress(table[c],Z)
        result+=struct.pack("<I",len(stream))+stream
    return bytes(result+raw)

def unconditioned(payload,ctx):
    table={}
    at=0
    for c in sorted(set(ctx)):
        length=struct.unpack_from("<I",payload,at)[0]
        at+=4
        table[c]=iter(zlib.decompress(payload[at:at+length]))
        at+=length
    acc=n=0
    result=[]
    for c in ctx:
        b,q=divmod(next(table[c]),4)
        k=max(0,b-3)
        while n<k:
            acc|=payload[at]<<n
            at+=1
            n+=8
        result.append(((1<<(b-1)) | (q<<k) | (acc&((1<<k)-1))) if b else 0)
        acc>>=k
        n-=k
    assert at==len(payload) and acc==0 and all(next(a,None) is None for a in table.values())
    return result

def one(t,r,dtype):
    w=4 if dtype=="F32" else 2
    sign=1<<(w*8-1)
    ts,rs=words(t,w),words(r,w)
    prior=hashlib.sha256(t).digest()
    z=residual(ts,rs,sign)
    arms={}
    def record(name,blob,result):
        assert result==t and hashlib.sha256(result).digest()==prior,name
        arms[name]=len(blob)+META
    def restore(vals):
        return bits((unorder((order(b,sign)+unzig(a))&(2*sign-1),sign)
            for a,b in zip(vals,rs,strict=True)),w)
    def unpack(x):
        return unlanes(zlib.decompress(x),w)
    def encode(x):
        return zlib.compress(lanes(x,w),Z)
    for label,payload,inv in [
        ("raw",t,lambda x:x),
        ("independent",encode(ts),lambda x:bits(unpack(x),w)),
        ("xor",encode(a^b for a,b in zip(ts,rs,strict=True)),
         lambda x:bits((a^b for a,b in zip(unpack(x),rs,strict=True)),w)),
        ("ulp",encode(z),lambda x:restore(unpack(x))),
    ]:
        record(label,payload,inv(payload))
    for shift in (-1,0,2,4):
        ctx=groups(rs,dtype,shift)
        payload=conditioned(z,ctx)
        decoded=unconditioned(payload,ctx)
        restored=restore(decoded)
        record("split" if shift==-1 else f"split-e{1<<shift}",payload,restored)
    return arms,sum(a==b for a,b in zip(ts,rs,strict=True))

def run():
    edge=(0,32768,32640,65408,32767,65535,32704,65521,1,32769)
    for dtype in ("BF16","F16"):
        one(bits((a for a in edge for _ in edge),2),bits(edge*len(edge),2),dtype)
    edge32=(0,1<<31,0x7F800000,0xFF800000,0xFFFFFFFF,0x7FBFE000,1,(1<<31)+1)
    one(bits((a for a in edge32 for _ in edge32),4),bits(edge32*len(edge32),4),"F32")
    manifest=json.loads((D/"manifest.json").read_text())
    table={(x["family"],x["role"],x["step"]):x for x in manifest}
    data={k:(D/"data"/v["file"]).read_bytes() for k,v in table.items()}
    assert all(hashlib.sha256(raw).hexdigest()==table[key]["sha256"] for key,raw in data.items())
    report=[]
    for family in sorted({x[0] for x in table}):
        for role in ("embedding","attention","mlp"):
            steps=sorted(k[2] for k in table if k[:2]==(family,role))
            for pair in ("near","wide","unrelated"):
                key=(family,role,steps[-1])
                t=data[key]
                w=4 if table[key]["dtype"]=="F32" else 2
                if pair=="unrelated":
                    # Permutation holds the reference's own histogram constant while
                    # destroying model-position association.
                    r=words(data[(family,role,steps[-2])],w)
                    rng=random.Random(0)
                    rng.shuffle(r)
                    r=bits(r,w)
                else:
                    r=data[(family,role,steps[-2 if pair=="near" else -3])]
                for n in (4096,16384,65536):
                    sums={}
                    extra=equal=0
                    for off in range(0,len(t),n):
                        rb,tb=r[off:off+n],t[off:off+n]
                        row,same=one(tb,rb,table[key]["dtype"])
                        extra+=min(len(zlib.compress(lanes(words(rb,w),w),Z)),len(rb))+META
                        equal+=same
                        for arm,count in row.items():sums[arm]=sums.get(arm,0)+count
                    report.append(dict(family=family,role=role,pair=pair,frame=n,
                        authenticated_anchor_bytes=extra,exact_words=equal,bytes=sums))
    (D/"samples.json").write_text(json.dumps(report,indent=2)+"\n")
    for family in sorted({r["family"] for r in report}):
        for pair in ("near","wide","unrelated"):
            for frame in (4096,16384,65536):
                rows=[r for r in report if (r["family"],r["pair"],r["frame"])==(family,pair,frame)]
                sums={k:sum(r["bytes"][k] for r in rows) for k in rows[0]["bytes"]}
                print(family,pair,frame,sum(r["authenticated_anchor_bytes"] for r in rows),sums,flush=True)

if __name__=="__main__":
    run()
