#!/usr/bin/env python3
"""Generic release members: contrast exact winner cutoff with heuristic single-arm ranking."""
from pathlib import Path
import argparse, hashlib, json, math, tarfile, zlib
from collections import Counter

BLOCK=16384
BASE_HEADER=44

def members(path):
    with tarfile.open(path) as arc:
        out={}
        for m in arc:
            if not m.isfile() or m.size>4*1024*1024:
                continue
            name=m.name.partition("/")[2]
            f=arc.extractfile(m)
            assert f is not None
            out[name]=f.read()
    return out

def emit(data,limit=None,d=b'',level=6):
    p=zlib.compressobj(level=level,wbits=-15,zdict=d) if d else zlib.compressobj(level=level,wbits=-15)
    src=consumed=0
    parts=[]
    for start in range(0,len(data),BLOCK):
        b=data[start:start+BLOCK]
        consumed+=len(b)
        enc=p.compress(b)
        parts.append(enc);src+=len(enc)
        if limit is not None and src>=limit:
            return None,consumed
    x=p.flush();parts.append(x)
    if limit is not None and src+len(x)>=limit:
        return None,consumed
    return b''.join(parts),consumed

def inverse(p,d):
    x=zlib.decompressobj(-15,zdict=d) if d else zlib.decompressobj(-15)
    y=x.decompress(p)+x.flush()
    assert x.eof and not x.unconsumed_tail and not x.unused_data
    return y

def huff_size(data):
    if not data:return 0
    n=len(data)
    return math.ceil(sum(c*math.log2(n/c) for c in Counter(data).values())/8)

def observe(name,base,target):
    overlap=min(len(base),len(target))
    residual=bytes(a^b for a,b in zip(base,target))+target[overlap:]
    common=base[:32768]
    variants=[("plain",target,b"",0),("xor",residual,b"",BASE_HEADER),("prefix-dict",target,common,BASE_HEADER)]
    out={}
    best=None
    for key,data,d,extra in variants:
        p,n=emit(data,d=d)
        y=inverse(p,d)
        if key=="xor": y=bytes(a^b for a,b in zip(y[:overlap],base))+y[overlap:]
        assert y==target
        q,m=emit(data,limit=None if best is None else best-extra,d=d)
        score=len(p)+extra
        assert (q is not None)==(best is None or score<best)
        if q is not None:
            assert q==p
            best=score
        out[key]={"exact":score, "entropy":huff_size(data)+extra,"level1":len(emit(data,d=d,level=1)[0])+extra,
                  "read":n,"bounded_read":m}
    sizes={a:b["exact"] for a,b in out.items()}
    assert min(sizes.values())==best
    return dict(path=name,base=len(base),target=len(target),scores=out)

def compare(paths):
    a,b=map(members,paths)
    keys=sorted((k for k in a.keys()&b.keys() if len(b[k])>=4096 and a[k]!=b[k]),key=lambda k:(-len(b[k]),k))[:24]
    rows=[observe(k,a[k],b[k]) for k in keys]
    modes=("plain","xor","prefix-dict")
    oracle=sum(min(r["scores"][k]["exact"] for k in modes) for r in rows)
    exact_read=sum(sum(v["read"] for v in r["scores"].values()) for r in rows)
    bounded_read=sum(sum(v["bounded_read"] for v in r["scores"].values()) for r in rows)
    costs={}
    for proxy in ("entropy","level1"):
        chosen=[min(modes,key=lambda k:r["scores"][k][proxy]) for r in rows]
        costs[proxy]={"encoded":sum(r["scores"][k]["exact"] for r,k in zip(rows,chosen)),
                      "wrong":sum(r["scores"][k]["exact"]!=min(v["exact"] for v in r["scores"].values()) for r,k in zip(rows,chosen))}
    return dict(sources={p.name:hashlib.sha256(p.read_bytes()).hexdigest() for p in paths},rows=rows,oracle=oracle,read=exact_read,bounded_read=bounded_read,proxy=costs)

def main():
    p=argparse.ArgumentParser()
    p.add_argument("pairs",nargs="+",type=Path)
    a=p.parse_args()
    assert len(a.pairs)%2==0
    print(json.dumps({f"{x.name}":compare((x,y)) for x,y in zip(a.pairs[::2],a.pairs[1::2])},indent=2,sort_keys=True))
if __name__=="__main__":
    main()
