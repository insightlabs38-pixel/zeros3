#!/usr/bin/env python3
"""RubikFS-inspired physical clustering: exact data, priced directory, simulated I/O."""
import argparse
from collections import OrderedDict
import hashlib
from pathlib import Path
import random
import zlib

K=4096
GROUPS=(1,4,16,64)
ROWS={"mixed":[("code","zeros3.go"),("metadata","testing-harnesses/z4/c4/results/initial-pilot.json"),
               ("metadata","testing-harnesses/z4/t1/costs-normal.json"),("docs","README.md"),("docs","S3_COMPAT.md"),
               ("docs","docs/README.md")],
      "compressed":[("parquet","testing-harnesses/z3/parquetz3/testdata/pa_zstd_v1.parquet"),
                    ("parquet","testing-harnesses/z3/parquetz3/testdata/pa_brotli_q11.parquet"),
                    ("parquet","testing-harnesses/z3/parquetz3/testdata/pa_lz4_raw.parquet"),
                    ("parquet","testing-harnesses/z3/parquetz3/testdata/pa_snappy_v2.parquet"),
                    ("parquet","testing-harnesses/z3/parquetz3/testdata/dd_none.parquet"),
                    ("sst","testdata/p7/rocksdb_lz4_small.sst"),
                    ("sst","testing-harnesses/z3/sstz3/testdata/rocksdb-zstd.sst"),
                    ("trace","testing-harnesses/deep-frontier/DF21/raw/life/lanes.tar.gz"),
                    ("trace","testing-harnesses/deep-frontier/DF20/raw/logs.tar.gz")]}

def rows(repo, exe, source, panel):
    r=ROWS.get(panel,[("code","zeros3.go"),("docs","README.md")])
    out=[]
    for kind,n in r:
        p=source if n=="zeros3.go" else repo/n
        if not p.is_file() and n=="docs/README.md": continue
        data=p.read_bytes()
        if kind=="code": data=data[1<<20:4<<20]
        assert data
        print(f"# input\t{panel}\t{kind}\t{n}\t{len(data)}\t{hashlib.sha256(data).hexdigest()}")
        out.append((kind,data))
    if panel=="binary-and-source":
        data=exe.read_bytes()[1<<20:4<<20]
        print(f"# input\t{panel}\telf\tGo tool slice\t{len(data)}\t{hashlib.sha256(data).hexdigest()}")
        out.append(("elf",data))
    return out

def blobs(data):
    unique={}
    refs=[]
    for i,(kind,buf) in enumerate(data):
        path=[]
        for a in range(0,len(buf),K):
            p=buf[a:a+K]; ident=hashlib.sha256(p).digest()
            path.append(ident)
            unique.setdefault(ident,(kind,i,a,p))
        refs.append(path)
    return unique,refs

def sketch(p):
    # Several sampled local fingerprints; stable under local shifts, cheap to regenerate.
    sig=[hashlib.blake2s(p[i:i+12],digest_size=4).digest()
         for i in range(0,max(1,len(p)-11),11)]
    return min(sig)

def encode(items, blocks, width):
    frames, idx = [], {}
    for a in range(0,len(items),width):
        group=items[a:a+width]
        b=bytearray()
        for k in group:
            p=blocks[k][-1]
            idx[k]=(len(frames),len(b),len(p))
            b+=p
        packed=zlib.compress(b,6)
        # Use equivalent minimum 6.25% net saving rule as the project's record price.
        if len(packed)<=len(b)-max(1,len(b)//16):
            frames.append((True,packed,len(b)))
        else:
            frames.append((False,bytes(b),len(b)))
    return frames,idx

def fetch(key, decoded, idx):
    f, a, n = idx[key]
    return decoded[f][a:a+n]

def drive(frames, idx, refs, held):
    rng=random.Random(217)
    keys=[k for path in refs for k in path]
    if held=="mixed-query":
        requests=[rng.choice(keys) for _ in range(5000)]
    else:
        # Later blocks in the training hot prefixes have quota; stream bursts are
        # generated from a separate seed, not by replaying the grouping order.
        hot=[k for path in refs for k in path[:max(1,len(path)//6)]]
        requests=[rng.choice(hot if rng.random()<.85 else keys) for _ in range(5000)]
    out=[]
    for max_live in (0,64<<10,512<<10):
        lru, used, packed, expanded, opens=OrderedDict(),0,0,0,0
        for k in requests:
            i,_,_ = idx[k]
            if i in lru:
                lru.move_to_end(i);continue
            _, p,n=frames[i]
            packed+=len(p);expanded+=n;opens+=1
            if max_live and n<=max_live:
                while used+n>max_live:
                    _,a=lru.popitem(last=False);used-=a
                lru[i]=n;used+=n
        out.append((max_live,opens,packed,expanded))
    return out

def main():
    p=argparse.ArgumentParser()
    p.add_argument("repository",type=Path);p.add_argument("go_tool",type=Path);p.add_argument("--source",type=Path,required=True)
    a=p.parse_args()
    print("panel\tframe_KiB\torder\tunique_chunks\tframe_count\tlogical_B\tpack_len_B\tdirectory_B\tallocated_proxy_B\ttrace\tcache_B\tframes_read\tencoded_B_read\tdecoded_B")
    for panel in ["mixed","compressed","binary-and-source"]:
        data=rows(a.repository,a.go_tool,a.source,panel)
        unique,refs=blobs(data)
        ins=list(unique)
        shuffled=list(ins);random.Random(13217).shuffle(shuffled)
        # Freeze prediction: first 1/6 of each object is hot. The same assumptions
        # are exposed to all alternatives and always tested on uniform requests too.
        hot=set(k for p in refs for k in p[:max(1,len(p)//6)])
        sig={k:sketch(unique[k][-1]) for k in ins}
        orders={"logical":ins,"interleaved":shuffled,
                "type":sorted(shuffled,key=lambda k:unique[k][0]),
                "signature":sorted(shuffled,key=lambda k:(unique[k][0],sig[k])),
                "hot-signature":sorted(shuffled,key=lambda k:(k not in hot,unique[k][0],sig[k]))}
        for width in GROUPS:
            for lane,keys in orders.items():
                frames,idx=encode(keys,unique,width)
                # Explicit directory: existing identities have a SHA plus frame ordinal,
                # offset and length, plus one absolute offset/size/flags for each physical frame.
                directory=len(idx)*44+len(frames)*16
                payload=sum(len(p)+44 for _,p,_ in frames)
                alloc=(payload+directory+K-1)//K*K
                decoded=[zlib.decompress(p) if comp else p for comp,p,_ in frames]
                assert all(len(r)==z for r,(_,_,z) in zip(decoded,frames))
                for (_,original), path in zip(data,refs):
                    joined=b"".join(fetch(k,decoded,idx) for k in path)
                    assert joined==original
                for trace in ("mixed-query","hot-query"):
                    for cache,reads,packed,expanded in drive(frames,idx,refs,trace):
                        print(panel,4*width,lane,len(unique),len(frames),sum(len(x[1]) for x in data),payload,directory,alloc,
                              trace,cache,reads,packed,expanded,sep="\t")
if __name__=="__main__":
    main()
