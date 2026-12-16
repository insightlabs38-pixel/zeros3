"""Trace-based scope oracle, not a ZeroS3 codec or physical I/O simulator."""
import hashlib
import itertools
import json
from pathlib import Path
import sys
import zlib

def digest(x):
    return hashlib.sha256(x).digest()

def xor(a,b):
    assert len(a)==len(b)
    return (int.from_bytes(a,'little') ^ int.from_bytes(b,'little')).to_bytes(len(a),'little')

def blob(raw):
    z=zlib.compress(raw,6)
    b=b'z'+z if len(z)<len(raw) else b'r'+raw
    assert (zlib.decompress(b[1:]) if b[0]==122 else b[1:])==raw
    return b

def trace(roles, width):
    n=4
    own={}
    payload={}
    all_frames={}
    for k,seq in roles.items():
        elem=2 if seq[0][0]=='BF16' else 4
        for off in range(0,len(seq[0][1]),width):
            raw=[b[off:off+width] for _,b in seq]
            assert len({len(r) for r in raw})==1
            flat=[b''.join(r[i::elem] for i in range(elem)) for r in raw]
            for i in range(n):
                for j in (-1,*(p for p in range(n) if p!=i)):
                    source=flat[i] if j==-1 else xor(flat[i],flat[j])
                    if j>=0: assert xor(source,flat[j])==flat[i]
                    packed=blob(source)
                    id=digest(packed)
                    payload[id]=len(packed)
                    own[k,off,i,j]=id
            all_frames[k,off]=len(raw[0])
    def storage(bases, first=0, last=4):
        active={}
        for i in range(first,last):
            for k,o in all_frames:
                j=bases[i]
                rel=own[k,o,i,j]
                selected={rel}
                if j>=0:
                    assert bases[j]==-1
                    selected.add(own[k,o,j,-1])
                active[k,o,i]=selected
        records=set().union(*active.values())
        return sum(payload[id] for id in records),active,records
    def plan(m):
        return {i: (m if i!=m else -1) for i in range(n)}
    def frontier(m):
        return [i for i in range(m)]+[-1] # older anchored unless explicit more recent offline
    standalone={i:-1 for i in range(n)}
    seeds=[]
    for v in itertools.product(*(frontier(i) for i in range(n))):
        if all(j==-1 or v[j]==-1 for j in v):
            bases=dict(enumerate(v))
            b,_,_=storage(bases)
            seeds.append((b,v,bases))
    fwd=min(seeds)[2]
    out=[]
    for name,p in [('standalone',standalone),('best-past-one-hop',fwd),('latest-anchor',plan(n-1)),('oldest-anchor',plan(0))]:
        full,_,fs=storage(p)
        keep2,_,_=storage(p,2)
        new,active,_=storage(p,3)
        # Five deterministic scattered 4KiB queries per tensor. Each request is cold;
        # sum only unique encoded records within each request (not across requests).
        reads=0
        for k,seq in roles.items():
            length=len(seq[-1][1])
            for o in [0,width-29,length//4,length//2+13,length-4096]:
                ids=set().union(*(active[k,inp,3] for inp in range(o//width*width,(o+4095)//width*width+1,width)))
                reads+=sum(payload[x] for x in ids)
        # Incremental write estimate for latest-anchor: recompute all older leaves
        # at every publish, retain old closure until the new one is ready, then GC.
        # Others publish a prefix of their fixed past-only map with no new rewrite.
        record_writes=0
        peak=0
        prior=set()
        for end in range(1,5):
            phase=plan(end-1) if name=='latest-anchor' else p
            _,_,current=storage(phase,0,end)
            record_writes+=sum(payload[x] for x in current-prior)
            peak=max(peak,sum(payload[x] for x in current|prior))
            prior=current
        assert fs==prior
        out.append(dict(policy=name,bases=list(p.values()),retained_four=full,retained_two=keep2,retained_latest=new,cold_input=reads,records_written=record_writes,transition_peak=peak))
    return out

def main():
    families={}
    for directory in map(Path,sys.argv[1:]):
        for e in json.loads((directory/'manifest.json').read_text()):
            raw=(directory/'data'/e['file']).read_bytes()
            assert digest(raw).hex()==e['sha256'] and len(raw)==e['count']
            fs=families.setdefault(e['family'],{})
            rs=fs.setdefault(e['role'],{})
            assert e['step'] not in rs
            rs[e['step']]=(e['dtype'],raw)
    receipts=[]
    for family,roles in sorted(families.items()):
        assert len(roles)==3 and len({tuple(sorted(r)) for r in roles.values()})==1
        seq={k:[r[i] for i in sorted(r)] for k,r in sorted(roles.items())}
        assert all(len(s)==4 and len({(t,len(b)) for t,b in s})==1 for s in seq.values())
        for width in (16384,65536,262144):
            receipts.extend(dict(family=family,width=width,**m) for m in trace(seq,width))
    assert len(receipts)==36
    print(json.dumps(receipts,indent=2))
if __name__=='__main__':
    main()
