# Restart-only reader: rebuild the append-log index, then reconstruct all
# archived generations from stored digests. Has no in-process writer state.
import hashlib, pathlib, sys, struct, json
dest=pathlib.Path(sys.argv[1])
original=pathlib.Path(sys.argv[2])
u32=struct.Struct("<I")
u64=struct.Struct("<Q")
def read_n(f,n):
    b=f.read(n)
    if len(b)!=n:raise EOFError(n)
    return b
for d in sorted(dest.iterdir()):
    index={}
    with (d/"pages.log").open("rb") as f:
        while sha:=f.read(32):
            if len(sha)!=32 or sha in index:raise ValueError("bad digest key")
            offset=f.tell()
            rawlen=u32.unpack(read_n(f,4))[0]
            if not 8<=rawlen<=65536:raise ValueError("invalid page size")
            if hashlib.sha256(read_n(f,rawlen)).digest()!=sha:raise ValueError("page digest disagreement")
            index[sha]=(offset,rawlen+4)
        source=sorted((original/d.name).glob("*.pack"))
        man=sorted(d.glob("*.manifest"))
        assert len(source)==len(man)==5
        for src,m in zip(source,man):
            mb=m.read_bytes()
            n=u64.unpack_from(mb)[0]
            assert 8+n*32+72==len(mb)
            b=bytearray(b"ZMPACK01")
            for x in range(n):
                sha=mb[8+x*32:8+(x+1)*32]
                off,k=index[sha]
                f.seek(off)
                payload=read_n(f,k)
                if hashlib.sha256(payload[4:]).digest()!=sha:raise ValueError("wrong restored page")
                b.extend(payload)
            b.extend(mb[-72:])
            if b!=src.read_bytes():raise ValueError("changed reconstructed archive")
            print(json.dumps(dict(trace=d.name,generation=src.stem,exact=True,sha256=hashlib.sha256(b).hexdigest(),all_indexed_pages=len(index))))
