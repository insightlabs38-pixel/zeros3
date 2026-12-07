"""Research-only reversible index encoding. Never writes or alters a pack."""
import argparse, hashlib, pathlib, random, statistics, struct, time, zlib

ROW=struct.Struct("<32sQIIB3x")
FOOT=struct.Struct("<4sHHQQ32sII")
BLOCK=struct.Struct("<QII")
RH=44

def uv(v):
    out=bytearray()
    while v>=128:
        out.append((v&127)|128)
        v>>=7
    out.append(v)
    return out

def duv(data,p):
    v=0
    for i in range(5):
        if p==len(data): raise ValueError("truncated varint")
        b=data[p];p+=1
        v|=(b&127)<<(7*i)
        if not b&128:
            if v>0xffffffff or i and b==0: raise ValueError("out of range or overlong")
            return v,p
    raise ValueError("long varint")

def payload(raw, mode):
    h=bytearray()
    tail=bytearray()
    for digest,off,s,l,c in ROW.iter_unpack(raw):
        if c>=128: raise ValueError("codec unsuitable")
        h+=digest
        tail.append(c|(128 if mode!="pair" and s==l else 0))
        tail+=uv(s)
        if mode=="pair" or s!=l: tail+=uv(l)
    return h+(zlib.compress(tail,3) if mode=="sidez" else tail)

def enc(raw,mode):
    count=len(raw)//ROW.size
    first=ROW.unpack_from(raw)[1]
    data=zlib.compress(raw,3) if mode=="zraw" else payload(raw,mode)
    return BLOCK.pack(first,count,zlib.crc32(data))+data

def dec(frame, mode):
    base,n,crc=BLOCK.unpack_from(frame)
    data=frame[BLOCK.size:]
    if zlib.crc32(data)!=crc: raise ValueError("CRC")
    if mode=="zraw":
        out=zlib.decompress(data)
        if len(out)!=n*ROW.size: raise ValueError("wrong block size")
        return out
    h,tail=data[:32*n],data[32*n:]
    if len(h)!=32*n: raise ValueError("short digests")
    if mode=="sidez": tail=zlib.decompress(tail)
    p=0
    out=bytearray()
    for i in range(n):
        if p==len(tail): raise ValueError("short codec")
        c=tail[p];p+=1
        s,p=duv(tail,p)
        if c&128: length=s
        else: length,p=duv(tail,p)
        out+=ROW.pack(h[i*32:i*32+32],base,s,length,c&127)
        base+=s+RH
    if p!=len(tail): raise ValueError("trailing bytes")
    return out

def native(path):
    plen=path.stat().st_size
    with path.open("rb") as f:
        f.seek(-FOOT.size,2)
        _,ver,flags,count,off,_,_,_=FOOT.unpack(f.read())
        assert ver==1 and not flags and plen-FOOT.size-off==count*ROW.size
        f.seek(off)
        rows=f.read(count*ROW.size)
    # Production parser independently validated these generated packs. Assert
    # the copied panel has the geometry this research transform requires.
    off=16+RH
    for row in ROW.iter_unpack(rows):
        assert row[1]==off
        off+=row[2]+RH
    return rows,plen

def synthetic(n,seed,shape):
    rng=random.Random(seed);off=16+RH
    rows=bytearray()
    for i in range(n):
        if shape=="raw-tiny":
            l=rng.randrange(1,512);s=l;c=0
        elif shape=="mixed":
            l=rng.randrange(4096,200001)
            c=rng.choice([0,0,1,1,3,6])
            s=l if not c else rng.randrange(1,l)
        elif shape=="short-repeat":
            l=rng.choice([32,64,128,256,1024,65536]);c=rng.choice([0,0,0,1])
            s=l if not c else max(1,l//2)
        rows+=ROW.pack(hashlib.sha256(i.to_bytes(8,"little")+seed.to_bytes(8,"little")).digest(),off,s,l,c)
        off+=s+RH
    plen=off-RH+len(rows)+64
    return rows,plen

def study(name,rows,plen):
    n=len(rows)//ROW.size
    for width in (64,256,1024):
        blocks=[rows[i:i+width*ROW.size] for i in range(0,len(rows),width*ROW.size)]
        for mode in ("zraw","pair","elide","sidez"):
            at=time.perf_counter_ns()
            frames=[enc(b,mode) for b in blocks]
            encns=time.perf_counter_ns()-at
            at=time.perf_counter_ns()
            for frame,raw in zip(frames,blocks):
                assert dec(frame,mode)==raw,(name,width,mode)
            decns=time.perf_counter_ns()-at
            directory=8*(len(frames)+1)
            bytes=sum(map(len,frames))+directory
            assert bytes>0
            # Charge the selected frame plus two adjacent directory offsets for
            # uniform independent lookup; weight the final block by row count.
            access=sum((len(f)+16)*(len(b)//ROW.size) for f,b in zip(frames,blocks))/n
            print(name,n,width,mode,len(rows),bytes,plen,plen-len(rows)+bytes,round(access,1),encns,decns,sep="\t",flush=True)

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--native-large",type=pathlib.Path)
    p.add_argument("--native-many",type=pathlib.Path,nargs="*")
    p.add_argument("--seed",type=int,required=True)
    p.add_argument("--skip-synthetic",action="store_true")
    a=p.parse_args()
    print("family\trows\tblock_rows\tmode\told_index\tnew_index\told_pack\tnew_pack\tmodeled_read_bytes\tenc_ns\tdec_ns",flush=True)
    if not a.skip_synthetic:
        for name in ("raw-tiny","mixed","short-repeat"):
            study(name,*synthetic(16384,a.seed,name))
    if a.native_large:
        study("native-signed-32768",*native(a.native_large))
    for i,path in enumerate(a.native_many or []):
        study("native-locator-"+str(i),*native(path))
if __name__=="__main__":main()
