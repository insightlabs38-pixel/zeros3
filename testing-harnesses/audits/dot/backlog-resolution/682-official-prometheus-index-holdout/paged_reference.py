"""Bounded exact metadata groups on real published blockgen index bytes.
No native format, no TSDB query server. Compare matched physical group geometry.
"""
import random, struct, gzip, hashlib, time, sys, statistics
from pathlib import Path
import reference as r

def encode(rows, start, end, codec):
    lc=[];ns=[];vs=[];cc=[];first=[[],[],[]];rest=[[],[],[]]
    for ref,labels,tail in rows:
        lc.append(len(labels));ns.extend(n for n,v in labels);vs.extend(v for n,v in labels);cc.append(len(tail))
        for i,z in enumerate(tail):
            for j,v in enumerate(z):(first if i==0 else rest)[j].append(v)
    var=lambda v:b"".join(r.uv(x) for x in v)
    cols=[struct.pack(">QQQ",len(rows),start,end-start)]+list(map(var,[lc,ns,vs,cc]+first+rest))
    return r.frame([codec(c) for c in cols])
def decode(payload):
    header,*streams=r.recomp(payload)
    n,start,size=struct.unpack(">QQQ",header)
    lc,ns,vs,cc,*vals=map(r.iterator,streams);first=vals[:3];rest=vals[3:]
    out=bytearray()
    for _ in range(n):
        k=next(lc);b=bytearray(r.uv(k))
        for _ in range(k):b.extend(r.uv(next(ns))+r.uv(next(vs)))
        c=next(cc);b.extend(r.uv(c))
        for i in range(c):
            for a in first if i==0 else rest:b.extend(r.uv(next(a)))
        out.extend(bytes((-(start+len(out)))%16));out.extend(r.uv(len(b))+b+r.be32(r.crc(b)))
    for it in (lc,ns,vs,cc,*vals):assert next(it,None) is None
    assert len(out)<=size;out.extend(bytes(size-len(out)));return bytes(out)
def main(path):
    b=Path(path).read_bytes();t=time.perf_counter()
    ser,li,po,lo,symbols,rows,post,offsets=r.parse(b)
    gz=lambda x:gzip.compress(x,mtime=0)
    # Fixed 24-byte exact source interval/encoded size directory entry per page,
    # plus SHA-256 per decoded page and a 16-byte format/count header. Both arms
    # charged the same framing. Prefix/suffix remain original gzipped bytes.
    fixed=len(gz(b[:ser]))+len(gz(b[li:]))+16+2*56
    for n in [128,512,1024,2048]:
        pages=[];raw_total=alt_total=fixed;full=hashlib.sha256();full.update(b[:ser]);start_t=time.perf_counter()
        for pos in range(0,len(rows),n):
            lo2=ser if pos==0 else rows[pos][0]*16
            hi2=li if pos+n>=len(rows) else rows[pos+n][0]*16
            source=b[lo2:hi2];raw=gz(source);alt=encode(rows[pos:pos+n],lo2,hi2,gz);got=decode(alt);assert got==source
            full.update(got);raw_total+=len(raw)+56;alt_total+=len(alt)+56;pages.append((lo2,hi2,len(raw)+56,len(alt)+56))
        full.update(b[li:]);assert full.digest()==hashlib.sha256(b).digest()
        rng=random.Random(674); reads=[]
        for i in range(128):
            at=rng.randrange(ser,li-4096)
            matches=[p for p in pages if p[0]<at+4096 and p[1]>at]
            reads.append((sum(p[2] for p in matches),sum(p[3] for p in matches)))
        a=sum(x for x,y in reads);c=sum(y for x,y in reads)
        print("rows_per_page",n,"pages",len(pages),"max_raw",max(p[1]-p[0] for p in pages),"matched_raw_gz_bytes",raw_total,"column_gz_bytes",alt_total,"total_ratio",round(alt_total/raw_total,6),"selected_128_raw",a,"selected_128_column",c,"range_ratio",round(c/a,6),"seconds",round(time.perf_counter()-start_t,3),flush=True)
    print("total_wall",time.perf_counter()-t)
if __name__=="__main__":main(sys.argv[1])
