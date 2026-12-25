"""Exact TSDB V2 postings delta reference for healthy native source."""
import gzip,lzma,hashlib,random,struct,sys,time
from pathlib import Path
import reference as r
def encode(b,po,lo,offsets):
    stream=bytearray();pos=po
    for off,name,val in offsets:
        gap=off-pos;assert gap>=0 and not any(b[pos:off])
        body,end=r.section(b,off);n=r.U32(body[:4]);assert len(body)==4+4*n
        refs=struct.unpack(">"+str(n)+"I",body[4:]);prev=0
        stream.extend(r.uv(gap)+r.uv(n))
        for ref in refs:
            assert ref>=prev
            stream.extend(r.uv(ref-prev));prev=ref
        pos=end
    assert lo>=pos and not any(b[pos:lo])
    stream.extend(r.uv(lo-pos))
    return r.uv(len(offsets))+stream
def decode(encoded):
    n,p=r.getuv(encoded,0);out=bytearray()
    for _ in range(n):
        gap,p=r.getuv(encoded,p);count,p=r.getuv(encoded,p);out.extend(bytes(gap));body=bytearray(r.be32(count));prev=0
        for i in range(count):
            d,p=r.getuv(encoded,p);prev+=d;body.extend(r.be32(prev))
        out.extend(r.be32(len(body))+body+r.be32(r.crc(body)))
    pad,p=r.getuv(encoded,p);assert p==len(encoded);out.extend(bytes(pad));return bytes(out)
def main(path):
    b=Path(path).read_bytes();t=time.perf_counter()
    parsed=r.parse(b);ser,li,po,lo,symbols,rows,post,offsets=parsed
    original=r.posting_bytes(b,lo,po,post,offsets)
    delta=encode(b,po,lo,offsets);assert decode(delta)==original
    gz=lambda x:gzip.compress(x,mtime=0);lzc=lambda x:lzma.compress(x,preset=3)
    print("postings",len(offsets),"native_raw",len(original),"exact_delta_raw",len(delta),"raw_gzip",len(gz(original)),"delta_gzip",len(gz(delta)),"raw_lzma3",len(lzc(original)),"delta_lzma3",len(lzc(delta)),flush=True)
    for count in [8,32,128]:
        groups=[];raw_total=alt_total=0
        for at in range(0,len(offsets),count):
            a=po if at==0 else offsets[at][0]
            z=lo if at+count>=len(offsets) else offsets[at+count][0]
            d=encode(b,a,z,offsets[at:at+count]);assert decode(d)==b[a:z]
            x,y=len(gz(b[a:z]))+56,len(gz(d))+56;raw_total+=x;alt_total+=y;groups.append((at,min(at+count,len(offsets)),x,y))
        rng=random.Random(680);raw_reads=alt_reads=0
        for i in range(100):
            n=rng.randrange(len(offsets));g=next(x for x in groups if x[0]<=n<x[1]);raw_reads+=g[2];alt_reads+=g[3]
        print("postings_page_group",count,"groups",len(groups),"raw_bytes",raw_total,"delta_bytes",alt_total,"raw_random_reads",raw_reads,"delta_random_reads",alt_reads,flush=True)
    # Full paired codec with exact outside-series/postings bytes, not a selected-only claim.
    cols=r.make_columns(b,parsed);cols[1]=b[li:po]+b[lo:];st=struct.pack(">QQ",po-li,lo-po)
    for name,enc,dec in [("gzip",gz,gzip.decompress),("lzma3",lzc,lzma.decompress)]:
        packed=enc(r.frame(cols+[st,delta]));un=r.unframe(dec(packed));firstlen,postlen=struct.unpack(">QQ",un[-2]);post2=decode(un[-1]);assert len(post2)==postlen
        un[1]=un[1][:firstlen]+post2+un[1][firstlen:];got=r.restore(un[:-2]);assert got==b
        print("complete",name,"raw",len(enc(b)),"series_only",len(enc(r.frame(r.make_columns(b,parsed)))),"series_and_postings",len(packed),"sha",hashlib.sha256(got).hexdigest(),flush=True)
    print("wall",time.perf_counter()-t)
if __name__=="__main__":main(sys.argv[1])
