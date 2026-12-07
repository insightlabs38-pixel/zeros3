#!/usr/bin/env python3
"""Exact modeled root-vector interning, on immutable authentic archive histories."""
from collections import Counter
from hashlib import sha256
from pathlib import Path
from sys import argv
import tarfile, json

base=Path(argv[1])
other=Path(argv[2])
families={
 'curl':(base,[f'curl-8.{i}.0' for i in (20,21,22,23)]),
 'lua':(base,[f'lua-5.4.{i}' for i in (6,7,8,9)]),
 'nginx-holdout':(other,['nginx-1.28.2','nginx-1.28.3']),
}
def read(path):
    with tarfile.open(path,'r:gz') as tf:
        r={}
        for m in tf:
            if not m.isfile():continue
            name=m.name.partition('/')[2]
            if not name:continue
            content=tf.extractfile(m)
            assert content is not None
            hs=sha256()
            for chunk in iter(lambda:content.read(65536),b''):hs.update(chunk)
            assert name not in r
            r[name]=hs.digest()
        return r
def snapshots(paths):
    # Model stable manifest and root UUID across unchanged source paths.
    # A changed/deleted-and-recreated file has a new exact logical identity,
    # even if a different file independently has identical body bytes.
    previous={}; out=[]
    for stage,path in enumerate(paths):
        rows=[]
        now=read(path)
        for key,d in sorted(now.items()):
            pos=previous.get(key)
            if not pos or pos[0]!=d:
                blob=stage.to_bytes(4,'little')+key.encode()+b'\0'+d
                # Encode both full modeled manifest digest and UUID identity.
                row=sha256(b'M'+blob).digest()+sha256(b'U'+blob).digest()[:16]
                pos=(d,row)
            previous[key]=pos
            rows.append((key,pos[1]))
        previous={k:previous[k] for k in now}
        assert rows and all(len(v)==48 for _,v in rows)
        out.append(rows)
    return out
def divide(a,mode):
    if mode=='vector':return [[v for _,v in a]]
    if mode.startswith('fixed'):
        n=int(mode[5:]);return [[v for _,v in a[i:i+n]] for i in range(0,len(a),n)]
    assert mode=='key-anchor'
    out=[]; buf=[]
    for k,v in a:
        buf.append(v)
        if len(buf)>=16 and (sha256(k.encode()).digest()[0]<4 or len(buf)==128):
            out.append(buf);buf=[]
    if buf:out.append(buf)
    return out
def run(lists,mode):
    oracle=Counter(v for a in lists for _,v in a)
    blocks={}; sequence=[]; comparisons=0
    for a in lists:
        seq=[]
        for cont in divide(a,mode):
            key=sha256(b''.join(cont)).digest()
            if key in blocks:assert blocks[key]==cont
            else:blocks[key]=cont
            seq.append(key)
        assert [v for k in seq for v in blocks[k]]==[v for _,v in a]
        comparisons+=len(a);sequence.append(seq)
    # Logical multiplicities, including removal in any single position, must
    # match an independent full walk rather than unique physical blocks.
    actual=Counter(v for a in sequence for k in a for v in blocks[k])
    assert actual==oracle
    for i,a in enumerate(sequence):
        left=actual.copy()
        left.subtract(v for k in a for v in blocks[k])
        want=Counter(v for j,b in enumerate(lists) if i!=j for _,v in b)
        assert +left==want and not -left
        comparisons+=sum(len(a) for j,a in enumerate(lists) if j!=i)
    physical=sum(len(a) for a in blocks.values())*48
    refs=sum(len(a) for a in sequence)
    raw=sum(len(a) for a in lists)*48
    return [len(lists),raw,physical,refs,len(blocks),physical+refs*8+len(blocks)*24,physical+refs*8+len(blocks)*80,comparisons]
print('family\ttrace\tmode\tsnapshots\toldB\trootPayloadB\tblockRefs\tuniqueBlocks\tlowerModelB\tconservativeModelB\texactRefs')
for label,(folder,names) in families.items():
    paths=[folder/(k+'.tar.gz') for k in names]
    print(json.dumps([[p.name,sha256(p.read_bytes()).hexdigest()] for p in paths]),file=__import__('sys').stderr)
    tabs=snapshots(paths)
    for stage,ls in [('successive',tabs),('duplicate-control',tabs+[tabs[-1],tabs[-1]])]:
        for variant in ('vector','fixed32','fixed64','fixed128','key-anchor'):
            print(label,stage,variant,*run(ls,variant),sep='\t')
