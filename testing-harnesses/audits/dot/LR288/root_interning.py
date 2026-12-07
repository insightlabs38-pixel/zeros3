#!/usr/bin/env python3
"""Price exact per-root ordinals across snapshot histories and expiry."""
from collections import Counter
from hashlib import sha256
from pathlib import Path
import sys,tarfile,json

d,n,z=map(Path,sys.argv[1:])
families=[
 ("curl",d,[f"curl-8.{i}.0" for i in (20,21,22,23)]),
 ("lua",d,[f"lua-5.4.{i}" for i in (6,7,8,9)]),
 ("nginx",n,["nginx-1.28.2","nginx-1.28.3"]),
 ("zlib-holdout",z,["zlib-1.3.2","zlib-1.4"]),
]
def snapshots(folder, names):
    old={}; views=[]
    for gen,name in enumerate(names):
        p=folder/(name+".tar.gz")
        with tarfile.open(p,"r:gz") as tf:
            now={}
            for m in tf:
                if not m.isfile():continue
                key=m.name.partition("/")[2]
                if not key:continue
                f=tf.extractfile(m); assert f is not None
                s=sha256()
                for data in iter(lambda:f.read(65536),b""):s.update(data)
                digest=s.digest()
                item=old.get(key)
                if item is None or item[0]!=digest:
                    frames=gen.to_bytes(4,"little")+key.encode()+b"\0"+digest
                    item=(digest,sha256(b"m"+frames).digest()+sha256(b"u"+frames).digest()[:16])
                assert key not in now
                now[key]=item
        assert now
        print(json.dumps([p.name,sha256(p.read_bytes()).hexdigest(),len(now)]),file=sys.stderr)
        views.append(tuple(now[k][1] for k in sorted(now)))
        old=now
    return views
def build(views):
    directory={}; roots=[]; pointers=[]
    for v in views:
        p=[]
        for row in v:
            if row not in directory:
                directory[row]=len(roots)
                roots.append(row)
            p.append(directory[row])
        pointers.append(p)
    assert len(roots) < 2**32
    oracle=Counter(x for v in views for x in v)
    assert Counter(roots[i] for p in pointers for i in p)==oracle
    for v,p in zip(views,pointers):
        assert tuple(roots[i] for i in p)==v
    return roots,pointers
def price(roots,p,per_root_extra):
    # Price retained row vector, scalar ordinals, slice headers, and
    # separately the persistent exact key-to-pos maintenance cost.
    return (48+per_root_extra)*roots+4*sum(p)+24*len(p)
print("family\tretained\trefs\toldFlatB\tuniqueAll\tuniqueRetained\twithStaleCompactDirectoryB\twithStaleExactMapB\tcompactedDirectoryB\tcompactedExactMapB\trebuildPeakDirectoryB\texactRefs")
for fam, folder, names in families:
    vs=snapshots(folder,names)
    roots,indices=build(vs)
    for keep in sorted(set([1,2,len(vs)])):
        want=vs[-keep:]; rem=indices[-keep:]; nr,ni=build(want)
        assert [tuple(roots[i] for i in p) for p in rem]==want
        refs=sum(map(len,want)); sizes=list(map(len,rem)); compact_sizes=list(map(len,ni))
        lo=price(len(nr),compact_sizes,8); hi=price(len(nr),compact_sizes,56)
        old=price(len(roots),sizes,8)
        peak=lo+old if keep<len(vs) else lo
        print(fam,keep,refs,48*refs,len(roots),len(nr),old,price(len(roots),sizes,56),lo,hi,peak,2*refs,sep="\t")
