"""Write/read real extent containers; keep the entire original WAL unchanged."""
import importlib.util
import json
import os
from pathlib import Path
import random
import struct
import tempfile
import zlib

root=Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location("lr988_screen",root/"lr988"/"screen.py")
model=importlib.util.module_from_spec(spec)
spec.loader.exec_module(model)
base=model.base
hdr=struct.Struct("<4sIIII")

def plan(frames,page,mode):
    heads={pg:i for i,(pg,*_) in enumerate(frames)}
    if mode=="chronological":
        return model.packed_extent(frames,list(range(len(frames))),64<<10,page)
    order=sorted(range(len(frames)),key=lambda i:(frames[i][0],i))
    if mode=="page-major":
        return model.packed_extent(frames,order,64<<10,page)
    assert mode=="page-major-isolate-latest"
    # Exact current index, determined offline. Neither values nor whole
    # commit records are dropped or rewritten when extents are rearranged.
    current=set(heads.values())
    old_indices=[i for i in order if i not in current]
    old=[frames[i] for i in old_indices]
    groups,db=model.packed_extent(old,list(range(len(old))),64<<10,page)
    direct={}
    off=0
    for i in old_indices:
        j,off=base.read_v(db,off)
        k,off=base.read_v(db,off)
        direct[i]=(j,k)
    assert off==len(db)
    indiv,db=model.packed_extent([frames[i] for i in sorted(current)],list(range(len(current))),page+24,page)
    offs=len(groups)
    assert len(indiv)==len(current)
    groups+=indiv
    for j,i in enumerate(sorted(current)):direct[i]=(offs+j,0)
    directory=bytearray()
    for i in range(len(frames)):
        a,b=direct[i]
        directory+=base.varint(a)+base.varint(b)
    return groups,directory

def write_and_read(tmp,frames,page,mode,wal):
    payload,idx=plan(frames,page,mode)
    off=hdr.size+32+8*(len(payload)+1)+len(idx)
    positions=[off]
    for group in payload:positions.append(positions[-1]+len(group))
    p=tmp/(mode+".bin")
    with p.open("wb") as f:
        f.write(hdr.pack(b"ZAW1",page,len(frames),len(payload),len(idx)))
        f.write(wal[:32])
        f.write(struct.pack(f"<{len(positions)}Q",*positions))
        f.write(idx)
        for group in payload:f.write(group)
        f.flush()
        os.fsync(f.fileno())
    st=p.stat()
    assert st.st_size==positions[-1]
    with p.open("rb",buffering=0) as f:
        fd=f.fileno()
        h=f.read(hdr.size)
        mg,w,n,k,index_n=hdr.unpack(h)
        assert mg==b"ZAW1" and w==page and n==len(frames) and 0<k<=n and 0<index_n<=10*n
        wal_header=f.read(32)
        p0=struct.unpack(f"<{k+1}Q",f.read(8*(k+1)))
        db=f.read(index_n)
        assert p0[0]==f.tell() and p0[-1]==st.st_size and all(a<b for a,b in zip(p0,p0[1:]))
        refs=[]
        i=0
        for _ in range(n):
            g,i=base.read_v(db,i)
            pindex,i=base.read_v(db,i)
            assert g<k
            refs.append((g,pindex))
        assert i==len(db)
        def get(g):
            record=os.pread(fd,p0[g+1]-p0[g],p0[g])
            z,i=base.read_v(record,1)
            assert len(record)==i+z and record[0] in (0,1)
            raw=zlib.decompress(record[i:]) if record[0] else record[i:]
            assert len(raw)%(24+page)==0
            return raw,len(record)
        def slice_frame(raw,i):
            b=raw[i*(page+24):(i+1)*(page+24)]
            assert len(b)==page+24
            return b
        whole=[get(g)[0] for g in range(k)]
        rebuilt=wal_header+b"".join(slice_frame(whole[g],p) for g,p in refs)
        assert rebuilt==wal
        rng=random.Random(4122)
        cost=0
        for _ in range(64):
            frame=rng.randrange(n)
            g,i=refs[frame]
            raw,stored=get(g)
            offset=32+(page+24)*frame
            assert slice_frame(raw,i)==wal[offset:offset+page+24]
            cost+=stored
        heads={pg:i for i,(pg,*_) in enumerate(frames)}
        # Actual backing API calls in this cold batch: one per touched extent.
        fetched={}
        latest=0
        for frame in heads.values():
            g,i=refs[frame]
            if g not in fetched:
                raw,stored=get(g)
                latest+=stored
                fetched[g]=raw
            offset=32+(page+24)*frame
            assert slice_frame(fetched[g],i)==wal[offset:offset+page+24]
    p.unlink()
    return dict(mode=mode,logical=st.st_size,ext4_blocks=st.st_blocks*512,groups=k,
                control_and_directory=p0[0],isolated_64_bytes=cost,latest_batch_bytes=latest)

if __name__=="__main__":
    dst=root/"lr990"
    rows=[]
    for page in (4096,16384):
        for shape in ("hot","scattered","append","recycle"):
            with tempfile.TemporaryDirectory(prefix="actual-ext4.",dir=dst) as d:
                tmp=Path(d)
                _,wal,query=base.produce(tmp,page,shape)
                frames=base.parse(wal,page)
                sizes=[write_and_read(tmp,frames,page,w,wal) for w in ("chronological","page-major","page-major-isolate-latest")]
                rows.append(dict(page=page,workload=shape,wal_bytes=len(wal),frames=len(frames),query_sha256=query,arms=sizes))
    assert len(rows)==8
    print(json.dumps(rows,indent=2))
