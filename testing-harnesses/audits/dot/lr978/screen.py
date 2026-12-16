"""Cost the complete independent frame, including uncoded float bits."""
import collections
import hashlib
import importlib.util
import json
from pathlib import Path
import zlib

ROOT = Path(__file__).resolve().parent.parent
spec = importlib.util.spec_from_file_location("lr976", ROOT/"lr976"/"screen.py")
base = importlib.util.module_from_spec(spec)
spec.loader.exec_module(base)

def planes(src,w):
    return b"".join(src[i::w] for i in range(w))

def split(src,w,dtype):
    exp = base.exponent(src,dtype)
    # Retain the sign and seven remaining fraction bits in one packed byte.
    rest = b"".join(src[i::w] for i in range(w-2))
    rest += bytes((a&127)|(b&128) for a,b in zip(src[w-2::w],src[w-1::w]))
    return exp, rest

def combine(exp,rest,w):
    n=len(exp)
    assert len(rest)==n*(w-1)
    out=bytearray(n*w)
    for i in range(w-2):
        out[i::w]=rest[i*n:(i+1)*n]
    packed=rest[(w-2)*n:]
    out[w-2::w]=bytes((p&127)|((e&1)<<7) for p,e in zip(packed,exp))
    out[w-1::w]=bytes((p&128)|(e>>1) for p,e in zip(packed,exp))
    return bytes(out)

def measure(h,table):
    bits,_=base.wirebits(h,table)
    return (bits+7)//8

def table_bytes(t):
    return 2+3*len(t)

samples=collections.defaultdict(list)
for folder in ("ma4106","ma4118"):
    for spec in json.loads((ROOT/folder/"manifest.json").read_text()):
        f,r,s,d=(spec[k] for k in ("family","role","step","dtype"))
        b=(ROOT/folder/"data"/spec["file"]).read_bytes()
        assert len(b)==spec["count"] and hashlib.sha256(b).hexdigest()==spec["sha256"]
        samples[f,r].append((s,d,b))
assert len(samples)==9 and all(len(v)==4 for v in samples.values())
rows=[]
full_exact=0
for (f,r),caps in sorted(samples.items()):
    caps.sort()
    s_old,d,b_old=caps[0]
    # At each stage refresh can only use an earlier snapshot, never validation data.
    t_old=base.table(collections.Counter(base.exponent(b_old,d)),True)
    for k,(s,d,src) in enumerate(caps[1:],1):
        assert s>s_old and caps[k-1][0]<s
        w={"F32":4,"BF16":2}[d]
        t_roll=base.table(collections.Counter(base.exponent(caps[k-1][2],d)),True)
        if k==1:
            assert t_old==t_roll
        for window in base.WINDOWS:
            totals=collections.Counter()
            wins=collections.Counter()
            for start in range(0,len(src),window):
                raw=src[start:start+window]
                exp,rest=split(raw,w,d)
                planar=planes(raw,w)
                as_is=zlib.compress(raw,6)
                pz=zlib.compress(planar,6)
                restz=zlib.compress(rest,6)
                expz=zlib.compress(exp,6)
                assert zlib.decompress(as_is)==raw and zlib.decompress(pz)==planar
                assert combine(zlib.decompress(expz),zlib.decompress(restz),w)==raw
                full_exact+=1
                # Fixed eight-byte outer frame metadata in every arm. Two-lane
                # split uses four bytes for the exponent section length and
                # one byte to distinguish raw from DEFLATE in the rest lane.
                h=collections.Counter(exp)
                td=base.table(h)
                common=8
                incumbent=min(len(raw),len(as_is),len(pz))+common
                splitcommon=common+5+min(len(rest),len(restz))
                old=measure(h,t_old)
                rolling=measure(h,t_roll)
                local=measure(h,td)+table_bytes(td)
                opts=dict(incumbent=incumbent, split_deflate=splitcommon+len(expz),
                          split_dynamic=splitcommon+min(len(exp),local),
                          split_old=splitcommon+old, split_rolling=splitcommon+rolling)
                # Two variants must justify their retained book after charging
                # one full SHA-256 and explicit book bytes per tested object.
                opts["oracle_without_anchor"]=min(incumbent,opts["split_deflate"],opts["split_dynamic"])
                opts["old_fallback"]=min(incumbent,opts["split_old"])
                opts["rolling_fallback"]=min(incumbent,opts["split_rolling"])
                for name,n in opts.items():
                    totals[name]+=n
                    wins[name]+=n<incumbent
                if start==0 and k==3:
                    assert base.roundtrip(exp,t_old)==base.wirebits(h,t_old)[0]
                    assert base.roundtrip(exp,t_roll)==base.wirebits(h,t_roll)[0]
                    assert base.roundtrip(exp,td)==base.wirebits(h,td)[0]
            # Dependency overhead is paid if and only if an arm used its book;
            # min against object-wide incumbent to avoid an unprofitable dependency.
            for name,t in (("old_fallback",t_old),("rolling_fallback",t_roll)):
                if wins[name]:
                    totals[name]=min(totals["incumbent"],totals[name]+32+table_bytes(t))
            rows.append(dict(family=f,role=r,step=s,width=window,bytes=dict(totals),
                             winning_frames=dict(wins)))
assert len(rows)==81 and full_exact>1000
print(json.dumps(dict(frames_exact=full_exact,huffman_sample_roundtrips=81,rows=rows),indent=2))
