#!/usr/bin/env python3
"""Native-libzstd size and exact seek ledger, not an archive implementation."""
import ctypes as C
import hashlib
import json
from pathlib import Path
import random
import sys

P,Z,I=C.c_void_p,C.c_size_t,C.c_int
lib=C.CDLL("libzstd.so.1")
def bind(name,args,result):
    f=getattr(lib,"ZSTD_"+name)
    f.argtypes=args;f.restype=result
    return f
cnew=bind("createCCtx",[],P)
dnew=bind("createDCtx",[],P)
cfree=bind("freeCCtx",[P],Z)
dfree=bind("freeDCtx",[P],Z)
bound=bind("compressBound",[Z],Z)
enc=bind("compress_usingDict",[P,P,Z,P,Z,P,Z,I],Z)
dec=bind("decompress_usingDict",[P,P,Z,P,Z,P,Z],Z)
err=bind("isError",[Z],C.c_uint)
ver=bind("versionString",[],C.c_char_p)
cc,dd=cnew(),dnew()
assert cc and dd
def compress(data,dct=b""):
    out=C.create_string_buffer(bound(len(data)))
    n=enc(cc,out,len(out),data,len(data),dct,len(dct),3)
    assert not err(n)
    return out.raw[:n]
def expand(data,n,dct=b""):
    out=C.create_string_buffer(n)
    k=dec(dd,out,n,data,len(data),dct,len(dct))
    assert not err(k) and k==n
    return out.raw
def p95(a): return sorted(a)[(len(a)*95+99)//100-1]
def examine(p):
    src=p.read_bytes()
    if len(src)<512<<10:return
    # Dictionary is disjoint from all measured data and charged once per archive.
    train,hold=src[:64<<10],src[64<<10:]
    dct=train[-(16<<10):]
    baseline=len(compress(hold))
    rng=random.Random(243)
    requests=[rng.randrange(0,len(hold)-4096+1)for _ in range(512)]
    for w in [4096,16384,65536,262144]:
      for d in [b"",dct]:
        chunks=[hold[x:x+w]for x in range(0,len(hold),w)]
        frames=[compress(x,d)for x in chunks]
        # Validate all generated frame outputs, then reconstruct real spans
        # from only their overlapping frames at all sampled offsets.
        for x,q in zip(chunks,frames):
            assert expand(q,len(x),d)==x
        fetch,develop=[],[]
        for off in requests:
            lo,hi=off//w,(off+4095)//w+1
            y=b"".join(expand(frames[j],len(chunks[j]),d)for j in range(lo,hi))
            r=off-lo*w
            assert y[r:r+4096]==hold[off:off+4096]
            fetch.append(sum(len(q)for q in frames[lo:hi]))
            develop.append(len(y))
        # Use Seekable Zstandard's 8B/entry + 17B structural lookaside model
        # with no per-frame checksum in that index. Dictionary object counted raw.
        cost=sum(map(len,frames))+8*len(frames)+17+len(d)
        print(json.dumps(dict(family=p.stem,width=w,dict_B=len(d),lib=ver().decode(),
                 sha256=hashlib.sha256(src).hexdigest(),heldout_B=len(hold),
                 full_B=baseline,packed_B=cost,penalty_pct=100*(cost/baseline-1),
                 warm_p95_fetch_B=p95(fetch)+8,cold_p95_fetch_B=p95(fetch)+8+len(d),
                 p95_decode_B=p95(develop),exact_requests=len(requests)),sort_keys=True))
try:
 seen=set()
 for path in map(Path,sys.argv[1:]):
    st=path.stat()
    key=(st.st_dev,st.st_ino)
    if key in seen: continue
    seen.add(key)
    examine(path)
finally:
 cfree(cc);dfree(dd)
