"""Model content-addressed extent sharing across actual append-only WAL cuts."""
import importlib.util
import json
from pathlib import Path
import tempfile
import zlib

root=Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location("lr990_screen",root/"lr990"/"screen.py")
layout=importlib.util.module_from_spec(spec)
spec.loader.exec_module(layout)
base=layout.base

def page_local(frames,page):
    # Store sorted groups that never cross SQLite page identities. A new
    # page's frames cannot shift any other page's already full group.
    by={}
    for i,(pg,*_) in enumerate(frames):
        by.setdefault(pg,[]).append(i)
    payload=[]
    ref={}
    for pg,ids in sorted(by.items()):
        groups,d=model.packed_extent([frames[i] for i in ids],list(range(len(ids))),64<<10,page)
        p=0
        for i in ids:
            j,p=base.read_v(d,p)
            at,p=base.read_v(d,p)
            ref[i]=(len(payload)+j,at)
        assert p==len(d)
        payload+=groups
    ix=bytearray()
    for i in range(len(frames)):
        j,at=ref[i]
        ix+=base.varint(j)+base.varint(at)
    return payload,ix

model=layout.model
def cut(wal,page,mode):
    frames=base.parse(wal,page)
    if mode=="raw-zlib-64":
        # Favorably split baseline at a fixed 64 KiB file offset, independent
        # DEFLATE per group. This is NOT the ZeroS3 CDC or pack writer.
        blocks=[]
        for off in range(0,len(wal),64<<10):
            r=wal[off:off+(64<<10)]
            z=zlib.compress(r,6)
            blocks.append(b"\1"+z if len(z)<len(r) else b"\0"+r)
        assert b"".join(zlib.decompress(x[1:]) if x[0] else x[1:] for x in blocks)==wal
        m=20+8*(len(blocks)+1)
        return blocks,m
    blocks,idx=page_local(frames,page) if mode=="page-local" else layout.plan(frames,page,mode)
    rebuilt,_=model.rebuild(wal[:32],blocks,idx,page,len(frames))
    assert rebuilt==wal
    m=20+32+8*(len(blocks)+1)+len(idx)
    return blocks,m

def measure(page,shape,tmp):
    cuts=[]
    _,wal,q=base.produce(tmp,page,shape,lambda n,b:cuts.append((n,b)))
    assert cuts[-1][1]==wal and [n for n,_ in cuts]==[28,56,84,112]
    for i,(_,b) in enumerate(cuts[:-1]):
        assert cuts[i+1][1].startswith(b)
    modes=("raw-zlib-64","chronological","page-major","page-major-isolate-latest","page-local")
    output=[]
    for mode in modes:
        known={}
        trend=[]
        sum_metadata=0
        for n,b in cuts:
            blocks,md=cut(b,page,mode)
            u={}
            for x in blocks:
                key=base.sha(x)
                # Prove key equality by payload rather than trusting only digest.
                assert known.get(key,x)==x and u.get(key,x)==x
                u[key]=x
            fresh={k:x for k,x in u.items() if k not in known}
            known.update(fresh)
            sum_metadata+=md
            trend.append(dict(commits=n,fresh_bytes=sum(map(len,fresh.values())),
                            shared_extent_bytes=sum(len(x) for k,x in u.items() if k not in fresh),
                            standalone=sum(map(len,u.values()))+md,
                            total_live_set=sum(map(len,known.values()))+sum_metadata,
                            root_metadata=md))
        output.append(dict(mode=mode,trend=trend))
    return dict(page=page,workload=shape,query_sha256=q,output=output)

r=[]
for p in (4096,16384):
    for shape in ("hot","scattered","append","recycle"):
        with tempfile.TemporaryDirectory(prefix="lr992-wal-") as tmp:
            r.append(measure(p,shape,Path(tmp)))
assert len(r)==8
print(json.dumps(r,indent=2))
