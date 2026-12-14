#!/usr/bin/env python3
"""Model retained representation only; bytes, not latency or Go heap measurements."""
import argparse, hashlib, json, tarfile
from pathlib import Path

def prefix(x,y):
    n=0
    while n<min(len(x),len(y)) and x[n]==y[n]: n+=1
    return x[:n]

def measure(xs):
    rows=sorted(set(xs))
    raw=sum(map(len,rows))
    p=prefix(rows[0],rows[-1])
    arena=b''.join(x[len(p):] for x in rows)
    pos=[0]
    for x in rows: pos.append(pos[-1]+len(x)-len(p))
    decoded=[p+arena[pos[i]:pos[i+1]] for i in range(len(rows))]
    assert rows==decoded
    n=len(rows)
    out=dict(rows=n, raw_key_bytes=raw, common_prefix=len(p), baseline=112*n+raw,
             flat=72*n+4+raw, global_prefix=72*n+4+len(p)+len(arena))
    for b in (8,32,128):
        size=0
        for i in range(0,n,b):
            group=rows[i:i+b]
            bp=prefix(group[0],group[-1])
            suffix=[x[len(bp):] for x in group]
            assert [bp+s for s in suffix]==group
            # block prefix + suffix bytes, n+1 suffix offsets, 2 u32 block indexes
            size+=len(bp)+sum(map(len,suffix))+8
        out['block'+str(b)]=72*n+4+size
    out['exact_rows']=len(decoded)
    return out

def main():
    p=argparse.ArgumentParser()
    p.add_argument('archives',type=Path,nargs='+')
    args=p.parse_args()
    out={}
    for path in args.archives:
        with tarfile.open(path) as f:
            keys=[m.name.encode() for m in f if m.isfile()]
        out[path.name]={"sha256": hashlib.sha256(path.read_bytes()).hexdigest(), "native_names":measure(keys),
            "mixed_roots":measure([bytes([97+i%23])+b'/'+k.partition(b'/')[2] for i,k in enumerate(keys)])}
    out["long_incompressible"]=measure([hashlib.sha256(str(i).encode()).hexdigest().encode() for i in range(20000)])
    out["long_common_prefix"]=measure([b'org/project/release/version/'+str(i).zfill(6).encode() for i in range(20000)])
    print(json.dumps(out,indent=2,sort_keys=True))
if __name__=='__main__': main()
