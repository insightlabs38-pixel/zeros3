#!/usr/bin/env python3
"""Refuse to spend retention bytes on old frames; charge a reusable dictionary object."""
import ctypes as C
import hashlib
import json
import random
import sys
from base_geometry import load, varlen
from native_zstd import lib, P, Z, compress, expand, p95, cc, dd, cfree, dfree, ver
K = 1024

train = lib.ZDICT_trainFromBuffer
train.argtypes, train.restype = [P, Z, P, C.POINTER(Z), C.c_uint], Z
zerr = lib.ZDICT_isError
zerr.argtypes, zerr.restype = [Z], C.c_uint
zname = lib.ZDICT_getErrorName
zname.argtypes, zname.restype = [Z], C.c_char_p

def trained(buf, cap):
    assert len(buf) % K == 0
    n = len(buf) // K
    sizes = (Z * n)(*[K] * n)
    out = C.create_string_buffer(cap)
    got = train(out, cap, buf, sizes, n)
    if zerr(got):
        raise ValueError(zname(got).decode())
    return out.raw[:got]

def ntile(lo, hi, w):
    return range(lo // w, (hi - 1) // w + 1)

def measure(label, target, w, variant, dic, window):
    win = target[window*(3<<20):(window+1)*(3<<20)]
    assert len(win) == 3<<20
    chunks = [win[i:i+w] for i in range(0, len(win), w)]
    base = [compress(x) for x in chunks]
    cand = [compress(x,dic) for x in chunks]
    dc = len(compress(dic)) + 8 + 17
    assert expand(compress(dic),len(dic)) == dic
    for d, p, q in zip(chunks, base, cand):
        assert expand(p,len(d)) == expand(q,len(d),dic) == d
    baseline = 17 + sum(8+len(p) for p in base)
    rng = random.Random(249)
    native = ver().decode()
    sample = [rng.randrange(0,len(win)-4*K+1) for _ in range(512)]
    dig = hashlib.sha256(dic).hexdigest()
    for cap in (1.,1.5,2.,None):
        anchors, fc = [], []
        for i,(p,q) in enumerate(zip(base,cand)):
            tag = varlen(i+1)+1
            accept = len(q)+tag < len(p) and (cap is None or (8+len(q)+tag+dc+17)<=cap*(8+len(p)))
            anchors.append(accept)
            fc.append(8+(len(q)+tag if accept else len(p)))
        n = sum(anchors)
        store = 17+sum(fc)+(17+dc if n else 0)
        warm,cold,boriginal = [],[],[]
        for off in sample:
            ix = ntile(off,off+4*K,w)
            fs = b''.join(expand(cand[i] if anchors[i] else base[i],len(chunks[i]),dic if anchors[i] else b'') for i in ix)
            skip=off-ix.start*w
            assert fs[skip:skip+4*K] == win[off:off+4*K]
            x=sum(fc[i] for i in ix)
            y=x+(dc+17 if any(anchors[i] for i in ix) else 0)
            before=sum(8+len(base[i]) for i in ix)
            assert cap is None or y<=cap*before
            warm.append(x);cold.append(y);boriginal.append(before)
        print(json.dumps(dict(family=label,width=w,kind=variant,window=window,budget=cap,native=native,
            sha256=dig,dictionary_B=len(dic), dictionary_charge_B=dc,independent_storage_B=baseline,
            expiry_storage_B=store,stored_anchors=n,cold_p95=p95(cold),warm_p95=p95(warm),
            independent_p95=p95(boriginal),exact=len(sample)),sort_keys=True))

def main(paths):
    pairs = {}
    assert len(paths)==6
    for a,b,label in zip(paths[::3],paths[1::3],paths[2::3]):
        old,_,_,_=load(a);new,_,_,_=load(b)
        assert min(len(old),len(new))>=6<<20
        pairs[label]=(old,new)
    trainbytes = 1536*K
    for label,(old,new) in pairs.items():
        unrelated = next(v[0] for k,v in pairs.items() if k!=label)
        src = old[:trainbytes]
        variants = [(f'raw-suffix-{n}',src[-n:]) for n in (512,1024,2048,4096)]
        for n in (512,1024,2048,4096):
            variants.append((f'prior-trained-{n}',trained(src,n)))
            variants.append((f'other-trained-{n}',trained(unrelated[:trainbytes],n)))
        for k,d in variants:
            for window in (0,1):
                for w in (4*K,16*K):
                    measure(label,new,w,k,d,window)

if __name__=='__main__':
    try:
        main(sys.argv[1:])
    finally:
        cfree(cc);dfree(dd)
