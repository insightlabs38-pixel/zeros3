#!/usr/bin/env python3
"""Bounded LZRC dictionary candidates on native-versioned public archive inputs."""
import hashlib, pathlib, sys, tarfile, json, collections
MASK=(1<<64)-1
x=0x9e3779b97f4a7c15
gear=[]
for i in range(256):
    x^=(x<<13)&MASK;x^=x>>7;x^=(x<<17)&MASK
    gear.append(x)
A=128
def pieces(b):
    last=h=0
    for i,v in enumerate(b,1):
        h=((h<<1)+gear[v])&MASK
        if (i-last>=A//4 and h&(A-1)==0) or i-last>=A*8:
            yield b[last:i]
            last,h=i,0
    if last<len(b):yield b[last:]
def dictionary(root_ids, per, payload, cap):
    counts=collections.Counter()
    for i in root_ids:counts.update(iter(per[i]))
    lookup=[k for k in counts if counts[k]>=2]
    if cap:
        rank=sorted(lookup,key=lambda k:(-(counts[k]-1)*len(payload[k]),k))
        keep=set()
        size=0
        for k in rank:
            if size+len(payload[k])<=cap:
                keep.add(k);size+=len(payload[k])
        lookup=[k for k in lookup if k in keep]
    return b"".join(payload[k] for k in lookup)
def cluster(per,payload):
    unseen=set(range(len(per)))
    while unseen:
        i=min(unseen);unseen.remove(i)
        ids=[i];pivot=set(per[i])
        while unseen and len(ids)<8:
            j=max(unseen,key=lambda k:(sum(len(payload[d]) for d in pivot.intersection(per[k])),-k))
            overlap=pivot.intersection(per[j])
            if not overlap: break
            unseen.remove(j);ids.append(j);pivot.update(per[j])
        yield ids
def build(src,dst):
    dst.mkdir()
    with tarfile.open(src,mode='r:gz') as t:
        permitted=[m for m in t if m.isfile() and 512<=m.size<=64*1024 and pathlib.PurePosixPath(m.name).suffix in {'.c','.h','.txt','.md','.in'}]
        usable=sorted(permitted,key=lambda m:hashlib.sha256(m.name.encode()).digest())[:64]
        assert len(usable)>=20
        roots=[t.extractfile(m).read() for m in usable]
    roots_path=dst/'roots'
    roots_path.mkdir()
    payload={}
    per=[]
    for i,b in enumerate(roots):
        (roots_path/str(i)).write_bytes(b)
        ks={}
        for p in pieces(b):
            h=hashlib.sha256(p).digest()
            payload.setdefault(h,p)
            ks[h]=None
        per.append(ks)
    variants=[]
    full=list(range(len(roots)))
    for name,group,cap in [('plain',[[i] for i in full],0),('shared',[full],0),('global16',[full],16384),('global64',[full],65536),('cluster16',list(cluster(per,payload)),16384)]:
        rows=[]
        for j,g in enumerate(group):
            b=dictionary(g,per,payload,cap)
            fn=f"{name}-{j}.dict"
            (dst/fn).write_bytes(b)
            rows.append(dict(component=fn,roots=g))
        variants.append(dict(name=name,groups=rows))
    (dst/'manifest.json').write_text(json.dumps(variants,indent=2))
    (dst/'corp.tsv').write_text('\n'.join(f"{i}\t{m.name}\t{len(b)}\t{hashlib.sha256(b).hexdigest()}" for i,(m,b) in enumerate(zip(usable,roots)))+"\n")
if __name__=='__main__':build(pathlib.Path(sys.argv[1]),pathlib.Path(sys.argv[2]))
