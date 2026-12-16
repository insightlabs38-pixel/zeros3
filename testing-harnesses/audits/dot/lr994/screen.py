"""Test reversible raw-header separation across genuine fresh SQLite WAL epochs."""
import hashlib
import json
from pathlib import Path
import random
import sqlite3
import struct
import tempfile
import zlib
import importlib.util

root=Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location("lr990_screen",root/"lr990"/"screen.py")
prior=importlib.util.module_from_spec(spec)
spec.loader.exec_module(prior)
base=prior.base

def checkpoint_work(path,p,shape):
    rnd=random.Random(1204)
    src=path/"epoch.db"
    snapshots=[]
    db=sqlite3.connect(src)
    try:
        db.execute(f"PRAGMA page_size={p}")
        db.execute("CREATE TABLE sample(k INTEGER PRIMARY KEY,g INTEGER NOT NULL,v BLOB NOT NULL)")
        db.executemany("INSERT INTO sample VALUES(?,0,?)",[(i,rnd.randbytes(327)) for i in range(320)])
        db.commit()
        assert db.execute("PRAGMA journal_mode=WAL").fetchone()==("wal",)
        db.execute("PRAGMA wal_autocheckpoint=0")
        val=[[rnd.randbytes(327) for _ in range(32)] for _ in range(2)]
        for epoch in range(4):
            assert db.execute("PRAGMA wal_checkpoint(TRUNCATE)").fetchone()==(0,0,0)
            original=src.read_bytes()
            for step in range(32):
                ids=[(step+j)%32 for j in range(4)]
                for q in ids:
                    n=step%2
                    b=val[n][q] if shape=="toggle" else rnd.randbytes(327)
                    db.execute("UPDATE sample SET g=?,v=? WHERE k=?",(step if shape=="toggle" else step+32*epoch,b,q))
                db.commit()
            wal=(path/"epoch.db-wal").read_bytes()
            snapshots.append((original,wal,base.query_digest(db)))
    finally:
        db.close()
    assert len({b[16:24] for _,b,_ in snapshots})==4
    return snapshots

def frame_rebuild(wal,page,mode):
    frames=base.parse(wal,page)
    order=sorted(range(len(frames)),key=lambda i:(frames[i][0],i))
    tight=max(1,(64<<10)//(page+24))
    wide=max(1,(64<<10)//page)
    q=wide if mode.endswith("-wide") else tight
    if mode.startswith("joined"):
        groups,idx=prior.model.packed_extent(frames,order,q*(page+24),page)
        b,_=prior.model.rebuild(wal[:32],groups,idx,page,len(frames))
        assert b==wal
        return groups,20+32+len(idx)+8*(len(groups)+1)
    assert mode.startswith("split")
    raw_headers=b"".join(x[2] for x in frames)
    header_groups=[]
    for i in range(0,len(raw_headers),24*128):
        raw=raw_headers[i:i+24*128]
        z=zlib.compress(raw,6)
        header_groups.append(b"\1"+z if len(z)<len(raw) else b"\0"+raw)
    headers=b"".join(zlib.decompress(g[1:]) if g[0] else g[1:] for g in header_groups)
    assert len(headers)==24*len(frames)
    loc={}
    groups=[]
    for at in range(0,len(order),q):
        ids=order[at:at+q]
        raw=b"".join(frames[i][3] for i in ids)
        z=zlib.compress(raw,6)
        for qj,i in enumerate(ids):loc[i]=(len(groups),qj)
        groups.append(b"\1"+z if len(z)<len(raw) else b"\0"+raw)
    location=bytearray()
    for i in range(len(frames)):
        g,j=loc[i]
        location+=base.varint(g)+base.varint(j)
    decoded=[zlib.decompress(g[1:]) if g[0] else g[1:] for g in groups]
    out=bytearray(wal[:32])
    off=0
    for i in range(len(frames)):
        g,off=base.read_v(location,off)
        j,off=base.read_v(location,off)
        out+=headers[24*i:24*i+24]+decoded[g][page*j:page*j+page]
    assert off==len(location) and out==wal
    # Root offset table, two stream lengths, directory and unchanged WAL header.
    return header_groups+groups,28+32+len(location)+8*(len(header_groups)+len(groups)+2)

def verify_base(path,i,db0,wal,q):
    d=path/f"checked-{i}.db"
    d.write_bytes(db0)
    (path/f"checked-{i}.db-wal").write_bytes(wal)
    conn=sqlite3.connect(d)
    try:
        assert base.query_digest(conn)==q
        assert conn.execute("PRAGMA integrity_check").fetchone()==("ok",)
    finally:
        conn.close()

def run(path,page,shape):
    samples=checkpoint_work(path,page,shape)
    for i,(db0,wal,q) in enumerate(samples):verify_base(path,i,db0,wal,q)
    stats=[]
    for mode in ("joined-tight","split-tight","joined-wide","split-wide"):
        unique={}
        total_meta=0
        epochs=[]
        for i,(_,wal,q) in enumerate(samples):
            groups,md=frame_rebuild(wal,page,mode)
            own={}
            for x in groups:
                key=hashlib.sha256(x).hexdigest()
                assert own.get(key,x)==x and unique.get(key,x)==x
                own[key]=x
            matches=sum(len(v) for k,v in own.items() if k in unique)
            unique.update(own)
            total_meta+=md
            epochs.append(dict(n=i,wal_bytes=len(wal),standalone=sum(map(len,own.values()))+md,
                        shared=matches,resident=sum(map(len,unique.values()))+total_meta,query_sha256=q))
        stats.append(dict(mode=mode,epochs=epochs))
    return dict(page=page,shape=shape,stats=stats)

out=[]
for p in (4096,16384):
    for shape in ("toggle","drift"):
        with tempfile.TemporaryDirectory(prefix="lr994-sqlite-") as d:
            out.append(run(Path(d),p,shape))
assert len(out)==4
print(json.dumps(out,indent=2))
