"""Group WAL frames physically, preserve exact original SQLite byte order."""
import importlib.util
import json
from pathlib import Path
import random
import sys
import tempfile
import zlib

root=Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location("lr986_screen",root/"lr986"/"screen.py")
base=importlib.util.module_from_spec(spec)
sys.modules[spec.name]=base
spec.loader.exec_module(base)

def packed_extent(frames,order,n,width):
    groups=[]
    index=[None]*len(frames)
    step=max(1,n//(width+24))
    for g,off in enumerate(range(0,len(order),step)):
        gathered=order[off:off+step]
        payload=b"".join(bytes(frames[i][2])+frames[i][3] for i in gathered)
        zipped=zlib.compress(payload,6)
        mode,data=(1,zipped) if len(zipped)<len(payload) else (0,payload)
        groups.append(bytes([mode])+base.varint(len(data))+data)
        for j,i in enumerate(gathered):index[i]=(g,j)
    assert all(r is not None for r in index)
    directory=bytearray()
    for g,j in index:directory+=base.varint(g)+base.varint(j)
    return groups,directory

def rebuild(wal_header,groups,directory,width,n):
    pieces=[]
    for group in groups:
        payload,off=base.read_v(group,1)
        assert len(group)-off==payload
        raw=zlib.decompress(group[off:]) if group[0] else group[off:]
        row=width+24
        assert len(raw)%row==0
        pieces.append([raw[i:i+row] for i in range(0,len(raw),row)])
    out=bytearray(wal_header)
    off=0
    loc=[]
    for _ in range(n):
        g,off=base.read_v(directory,off)
        j,off=base.read_v(directory,off)
        out+=pieces[g][j]
        loc.append(g)
    assert off==len(directory)
    return out,loc

def measure(page,shape,tmp):
    _,wal,ident=base.produce(tmp,page,shape)
    frames=base.parse(wal,page)
    heads={}
    for i,(pg,_,*_) in enumerate(frames):heads[pg]=i
    picks=random.Random(4122)
    queries=[picks.randrange(len(frames)) for _ in range(64)]
    out=[]
    stock=base.encode(frames,0)
    for w in (64<<10,256<<10):
        for mode,order in (("chronological",list(range(len(frames)))),
                           ("page-major",sorted(range(len(frames)),key=lambda i:(frames[i][0],i)))):
            groups,directory=packed_extent(frames,order,w,page)
            exact,locations=rebuild(wal[:32],groups,directory,page,len(frames))
            assert exact==wal
            out.append(dict(mode=mode,extent=w,groups=len(groups),directory_bytes=len(directory),
                            wire=32+len(base.varint(len(groups)))+sum(map(len,groups))+len(directory),
                            source_64_isolated_frames=sum(len(groups[locations[i]]) for i in queries),
                            latest_per_page_batch=sum(len(groups[k]) for k in {locations[i] for i in heads.values()})))
    return dict(page=page,workload=shape,frames=len(frames),raw=len(wal),pages=len(heads),query_sha256=ident,
                independent=dict(wire=32+sum(len(x.wire(i)) for i,x in enumerate(stock)),
                            source_64_isolated_frames=sum(base.cold_read([i],stock) for i in queries),
                            latest_per_page_batch=base.cold_read(heads.values(),stock)),extents=out)
if __name__=="__main__":
    panels=[]
    for p in (4096,16384):
        for shape in ("hot","scattered","append","recycle"):
            with tempfile.TemporaryDirectory(prefix="lr988-sqlite-") as d:panels.append(measure(p,shape,Path(d)))
    assert len(panels)==8
    print(json.dumps(panels,indent=2))
