#!/usr/bin/env python3
"""Broaden beyond the tiny components; use changed-only and wider cohorts."""
import importlib.util, pathlib, hashlib, tarfile, json, sys
p=pathlib.Path(__file__).resolve().parents[1]/'lr321'/'group.py'
mod=importlib.util.module_from_spec(spec:=importlib.util.spec_from_file_location('components',p))
spec.loader.exec_module(mod)
def collect(src):
    with tarfile.open(src,'r:gz') as t:
        ok=(m for m in t if m.isfile() and 512<=m.size<=64*1024 and pathlib.PurePosixPath(m.name).suffix in {'.c','.h','.txt','.md','.in'})
        return {m.name.partition('/')[2]: t.extractfile(m).read() for m in ok}
def materialize(dst,mapping):
    dst.mkdir(); (dst/'roots').mkdir()
    all_pieces={}; per=[]; rows=[]
    for i,(k,b) in enumerate(mapping):
        h=hashlib.sha256(b).hexdigest()
        (dst/'roots'/str(i)).write_bytes(b)
        members={}
        for chunk in mod.pieces(b):
            d=hashlib.sha256(chunk).digest()
            all_pieces.setdefault(d,chunk);members[d]=None
        per.append(members)
        rows.append((i,k,len(b),h))
    memory=[]
    assert len(per)>=20
    all_idx=list(range(len(per)))
    for name,buck,cap in [('plain',[[i] for i in all_idx],0),('shared',[all_idx],0),('global16',[all_idx],16384),('global64',[all_idx],65536),('cluster16',list(mod.cluster(per,all_pieces)),16384)]:
        groups=[]
        for j,idx in enumerate(buck):
            fn=f"{name}-{j}.dict"
            (dst/fn).write_bytes(mod.dictionary(idx,per,all_pieces,cap))
            groups.append(dict(component=fn,roots=idx))
        memory.append(dict(name=name,groups=groups))
    (dst/'manifest.json').write_text(json.dumps(memory))
    (dst/'corp.tsv').write_text('\n'.join('\t'.join(map(str,row)) for row in rows)+'\n')
if __name__=='__main__':
    new,old,dst=map(pathlib.Path,sys.argv[1:])
    a,b=collect(new),collect(old)
    order=lambda k:hashlib.sha256(k.encode()).digest()
    broad=list(dict((hashlib.sha256(a[k]).digest(),(k,a[k])) for k in sorted(a,key=order)[:240]).values())
    changed=[k for k in sorted(a.keys()&b.keys(),key=order) if a[k]!=b[k]][:70]
    picked=list(dict((hashlib.sha256(v).digest(),(k+"@"+role,v)) for k in changed for role,v in (('previous',b[k]),('new',a[k]))).values())
    materialize(dst.with_name(dst.name+'-broad'), broad)
    if len(picked)>=20:materialize(dst.with_name(dst.name+'-changed'),picked)
