import hashlib, json, pathlib, struct, sys, os
DIR=pathlib.Path(sys.argv[1])
OUT=pathlib.Path(sys.argv[2])
MAGIC=b"ZMPACK01"
U32=struct.Struct("<I")
U64=struct.Struct("<Q")
FOOTER=72
def size(p):
    s=p.stat()
    return s.st_size,s.st_blocks*512
def durable(f):
    f.flush()
    os.fsync(f.fileno())
def pages(b):
    assert b.startswith(MAGIC)
    off=len(MAGIC)
    stop=len(b)-FOOTER
    out=[]
    while off<stop:
        n=U32.unpack_from(b,off)[0]
        assert 8<=n<=65536 and off+4+n<=stop
        data=b[off:off+4+n]
        assert data[4:8]==b"ZMP1"
        out.append((hashlib.sha256(data[4:]).digest(),data))
        off+=len(data)
    assert off==stop
    return out,b[stop:]
for trace in sorted(DIR.iterdir()):
    if not trace.is_dir():continue
    files=sorted(trace.glob("*.pack"))
    assert len(files)==5,trace
    dest=OUT/trace.name
    dest.mkdir()
    loose=dest/"loose"
    loose.mkdir()
    packed=dest/"pages.log"
    offset={}
    fresh_total=0
    with packed.open("xb+") as f:
        for k,src in enumerate(files):
            original=src.read_bytes()
            layout,footer=pages(original)
            new=0
            introduced=0
            f.seek(0,os.SEEK_END)
            for sha,raw in layout:
                if sha in offset:continue
                slot=f.tell()+32
                f.write(sha);f.write(raw)
                offset[sha]=(slot,len(raw))
                new+=1
                introduced+=len(raw)
                with (loose/sha.hex()).open("xb") as l:
                    l.write(raw)
                    durable(l)
            durable(f)
            manifest=dest/f"g{k:02d}.manifest"
            with manifest.open("xb") as m:
                m.write(U64.pack(len(layout)))
                for sha,_ in layout:m.write(sha)
                m.write(footer)
                durable(m)
            # Reconstruct exactly from the saved manifest/receipts, not original page order.
            m=manifest.read_bytes()
            rows=U64.unpack_from(m,0)[0]
            assert len(m)==8+rows*32+FOOTER
            reconstructed=bytearray(MAGIC)
            for i in range(rows):
                sha=m[8+i*32:8+(i+1)*32]
                slot,n=offset[sha]
                f.seek(slot-32)
                assert f.read(32)==sha
                stored=f.read(n)
                assert len(stored)==n and hashlib.sha256(stored[4:]).digest()==sha
                assert (loose/sha.hex()).read_bytes()==stored
                reconstructed.extend(stored)
            reconstructed.extend(m[-FOOTER:])
            assert reconstructed==original
            fresh_total+=size(src)[1]
            meta_total=sum(size(x)[1] for x in dest.glob("*.manifest"))
            loose_total=sum(size(x)[1] for x in loose.iterdir())
            print(json.dumps(dict(trace=trace.name,generation=src.stem,exact=True,archive_B=len(original),
                introduced_page_B=introduced,pages_new=new,archive_all_blocks=fresh_total,
                packed_all_blocks=size(packed)[1]+meta_total,loose_all_blocks=loose_total+meta_total,
                manifest_B=len(m),distinct_pages=len(offset),
                sha256=hashlib.sha256(original).hexdigest())),flush=True)
