"""Price reversible page-number-local encoding of genuine SQLite-produced WAL."""
from dataclasses import dataclass
import hashlib
import json
from pathlib import Path
import random
import sqlite3
import struct
import tempfile
import zlib

def sha(data):
    return hashlib.sha256(data).hexdigest()

def query_digest(db):
    h=hashlib.sha256()
    for k,g,v in db.execute("SELECT k,g,v FROM sample ORDER BY k"):
        h.update(struct.pack("<QQQ",k,g,len(v)))
        h.update(v)
    return h.hexdigest()

def produce(tmp,page,shape,on_commit=None):
    src=tmp/"source.db"
    with sqlite3.connect(src) as db:
        db.execute(f"PRAGMA page_size={page}")
        db.execute("CREATE TABLE sample(k INTEGER PRIMARY KEY,g INTEGER NOT NULL,v BLOB NOT NULL)")
        rr=random.Random(3561)
        db.executemany("INSERT INTO sample VALUES(?,0,?)",[(k,rr.randbytes(327)) for k in range(384)])
        db.commit()
        assert db.execute("PRAGMA journal_mode=WAL").fetchone()==("wal",)
        db.execute("PRAGMA wal_autocheckpoint=0")
        db.execute("PRAGMA wal_checkpoint(TRUNCATE)")
        for i in range(112):
            if shape=="hot":
                for k in range(4):
                    idx=(i+k)%32
                    db.execute("UPDATE sample SET g=?,v=? WHERE k=?",(i,rr.randbytes(327),idx))
            if shape=="scattered":
                for idx in rr.sample(range(384),5):
                    db.execute("UPDATE sample SET g=?,v=? WHERE k=?",(i,rr.randbytes(327),idx))
            if shape=="append":
                for k in range(6):
                    db.execute("INSERT INTO sample VALUES(?,?,?)",(384+6*i+k,i,rr.randbytes(327)))
            if shape=="recycle":
                for k in range(5):
                    idx=(i*7+k)%384
                    db.execute("DELETE FROM sample WHERE k=?",(idx,))
                    db.execute("INSERT INTO sample VALUES(?,?,?)",(idx,i,rr.randbytes(150+rr.randrange(360))))
            db.commit()
            if on_commit is not None and (i+1)%28==0:
                on_commit(i+1,(tmp/"source.db-wal").read_bytes())
        base=src.read_bytes()
        wal=(tmp/"source.db-wal").read_bytes()
        result=query_digest(db)
        assert db.execute("PRAGMA integrity_check").fetchone()==("ok",)
    db.close()
    return base,wal,result

def varint(n):
    assert n>=0
    out=bytearray()
    while n>=128:
        out.append((n&127)|128)
        n>>=7
    out.append(n)
    return out

def read_v(data,off):
    n,shift=0,0
    while off<len(data) and shift<63:
        x=data[off];off+=1
        n|=(x&127)<<shift
        if x<128:return n,off
        shift+=7
    raise ValueError("invalid bounded lab record")

@dataclass
class Record:
    header:bytes
    raw:bytes
    parent:int
    depth:int
    payload:bytes
    mode:int

    def wire(self,i):
        frame=bytearray([self.mode])
        if self.parent>=0:
            frame+=varint(i-self.parent)
        frame+=varint(len(self.payload))
        return self.header+frame+self.payload

def parse(data,p):
    assert len(data)>=32
    magic,version,page=struct.unpack_from(">III",data)
    assert magic in (0x377f0682,0x377f0683) and version==3007000 and page==p
    assert (len(data)-32)%(24+p)==0
    frames=[]
    for off in range(32,len(data),24+p):
        hdr=data[off:off+24]
        pg,commit=struct.unpack_from(">II",hdr)
        assert pg>0 and hdr[8:16]==data[16:24]
        frames.append((pg,commit,hdr,data[off+24:off+24+p]))
    assert len(frames)>20 and frames[-1][1]!=0
    return frames

def encode(frames,cap):
    latest={}
    root={}
    rows=[]
    for i,(pg,_,hdr,raw) in enumerate(frames):
        z=zlib.compress(raw,6)
        physical=min((1,z),(0,raw),key=lambda x:len(x[1]))
        best=Record(hdr,raw,-1,0,physical[1],physical[0])
        if cap and pg in latest:
            # Compare freshest page and most recent independent anchor only.
            for j in sorted({latest[pg],root[pg]},reverse=True):
                prev=rows[j]
                if prev.depth>=cap:
                    continue
                diff=bytes(a^b for a,b in zip(raw,prev.raw))
                d=Record(hdr,raw,j,prev.depth+1,zlib.compress(diff,6),2)
                if len(d.wire(i))<len(best.wire(i)):
                    best=d
        rows.append(best)
        latest[pg]=i
        if best.parent<0:root[pg]=i
    return rows

def decode(header,rows,p):
    out=bytearray(header)
    decoded=[]
    for i,x in enumerate(rows):
        frame=x.wire(i)
        off=25
        mode=frame[24]
        parent=-1
        if mode==2:
            distance,off=read_v(frame,off)
            assert 0<distance<=i
            parent=i-distance
        n,off=read_v(frame,off)
        assert len(frame)==off+n
        rest=frame[off:]
        p0=rest if mode==0 else zlib.decompress(rest)
        if mode==2:
            p0=bytes(a^b for a,b in zip(p0,decoded[parent]))
        assert len(p0)==p and p0==x.raw
        decoded.append(p0)
        out+=frame[:24]+p0
    return bytes(out)

def cold_read(nodes,rows):
    wanted=set(nodes)
    for i in list(wanted):
        while rows[i].parent>=0:
            i=rows[i].parent
            wanted.add(i)
    return sum(len(rows[i].wire(i)) for i in wanted)

def run(page,shape,tmp):
    base,wal,target=produce(tmp,page,shape)
    frames=parse(wal,page)
    by_commit={}
    for i,(pg,commit,*_) in enumerate(frames):
        by_commit[pg]=i
        if i==len(frames)-1:assert commit
    tail=sorted(by_commit.values())
    rand=random.Random(4122)
    seed=[rand.randrange(len(frames)) for _ in range(64)]
    choices=[]
    for cap in (0,1,2):
        rows=encode(frames,cap)
        rebuilt=decode(wal[:32],rows,page)
        assert rebuilt==wal
        # Reopen the matching base + rebuilt WAL under SQLite, scratch only.
        dst=tmp/f"recovered-{cap}.db"
        dst.write_bytes(base)
        (tmp/f"recovered-{cap}.db-wal").write_bytes(rebuilt)
        with sqlite3.connect(dst) as db:
            assert query_digest(db)==target
            assert db.execute("PRAGMA integrity_check").fetchone()==("ok",)
        db.close()
        choices.append(dict(cap=cap,wire=32+sum(len(x.wire(i)) for i,x in enumerate(rows)),
                            highest_depth=max(x.depth for x in rows),
                            deltas=sum(x.parent>=0 for x in rows),
                            source_64_isolated_frames=sum(cold_read([i],rows) for i in seed),
                            latest_per_page_batch=cold_read(tail,rows)))
    semantic=hashlib.sha256()
    for pg,comm,header,plain in frames:
        semantic.update(struct.pack(">II",pg,comm))
        semantic.update(plain)
    return dict(page=page,workload=shape,raw=len(wal),frames=len(frames),pages=len(tail),
                frame_content_sha256=semantic.hexdigest(),
                commits=sum(c!=0 for _,c,*_ in frames),wal_sha256=sha(wal),query_sha256=target,
                whole_deflate=len(zlib.compress(wal,6)),choices=choices,sqlite_version=sqlite3.sqlite_version)

if __name__=="__main__":
    rows=[]
    for p in (4096,16384):
        for shape in ("hot","scattered","append","recycle"):
            with tempfile.TemporaryDirectory(prefix="lr986-sqlite-") as d:
                rows.append(run(p,shape,Path(d)))
    assert len(rows)==8 and all(r["commits"]==112 for r in rows)
    print(json.dumps(rows,indent=2))
