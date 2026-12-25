"""Healthy public Prometheus/Thanos V2 index reference, no production decoder.
Exact reversible column separation and derivable postings. All sections outside
the selected records remain the original bytes; verify every touched CRC32C.
"""
import collections, gzip, hashlib, lzma, struct, sys, time
from pathlib import Path
U32=lambda b:struct.unpack(">I",b)[0]
def uv(n):
    b=bytearray()
    while n>=128:b.append(128|(n&127));n>>=7
    b.append(n);return bytes(b)
def getuv(b,p):
    start=p;n=0
    for sh in range(0,70,7):
        x=b[p];p+=1;n|=(x&127)<<sh
        if x<128:
            assert b[start:p]==uv(n)
            return n,p
    raise ValueError("varint")
tab=[]
for i in range(256):
    x=i
    for k in range(8):x=(x>>1)^ (0x82F63B78 if x&1 else 0)
    tab.append(x)
def crc(b):
    x=0xffffffff
    for c in b:x=tab[(x^c)&255]^(x>>8)
    return x^0xffffffff
def be32(x):return struct.pack(">I",x)
def frame(parts):
    return uv(len(parts))+b"".join(uv(len(p))+p for p in parts)
def unframe(b):
    n,p=getuv(b,0);out=[]
    for _ in range(n):
        k,p=getuv(b,p);out.append(b[p:p+k]);p+=k
    assert p==len(b);return out
def decomp(cols):
    return frame([gzip.compress(c,mtime=0) for c in cols])
def recomp(b):return [gzip.decompress(c) for c in unframe(b)]
def section(b,off):
    n=U32(b[off:off+4]);p=off+4;body=b[p:p+n]
    assert crc(body)==U32(b[p+n:p+n+4])
    return body,p+n+4
def str_at(b,p):
    n,p=getuv(b,p);return b[p:p+n],p+n
def parse(b):
    assert b[:5]==bytes.fromhex("baaad70002")
    toc=b[-52:-4];assert crc(toc)==U32(b[-4:])
    sy,ser,li,lo,po,pt=struct.unpack(">6Q",toc)
    sb,end=section(b,sy);n=U32(sb[:4]);p=4;symbols=[]
    for _ in range(n):
        x,p=str_at(sb,p);symbols.append(x)
    assert p==len(sb)
    rows=[];p=ser;post=collections.defaultdict(list)
    while p<li:
        aligned=(p+15)//16*16
        if aligned>=li:
            assert not any(b[p:li]);break
        assert not any(b[p:aligned]);p=aligned
        ref=p//16;size,q=getuv(b,p);payload=b[q:q+size]
        assert crc(payload)==U32(b[q+size:q+size+4])
        k,x=getuv(payload,0);labels=[]
        for _ in range(k):
            n,x=getuv(payload,x);v,x=getuv(payload,x);labels.append((n,v))
            post[(symbols[n],symbols[v])].append(ref)
        post[(b"",b"")].append(ref)
        count,x2=getuv(payload,x);tail=[];pos=x2
        for _ in range(count):
            vals=[]
            for _ in range(3):
                v,pos=getuv(payload,pos);vals.append(v)
            tail.append(tuple(vals))
        assert pos==len(payload)
        rows.append((ref,tuple(labels),tuple(tail)));p=q+size+4
    table,end=section(b,pt);n=U32(table[:4]);p=4;offsets=[]
    for _ in range(n):
        x,p=getuv(table,p);assert x==2
        name,p=str_at(table,p);val,p=str_at(table,p);off,p=getuv(table,p)
        offsets.append((off,name,val))
    assert p==len(table)
    return ser,li,po,lo,symbols,rows,post,sorted(offsets)
def posting_bytes(b,lo,po,post,offsets):
    out=bytearray();pos=po
    for off,n,v in offsets:
        # canonical padding, retained exact by verifying source
        assert off>=pos and not any(b[pos:off])
        out.extend(bytes(off-pos))
        refs=post[(n,v)]
        data=be32(len(refs))+b"".join(be32(r) for r in refs)
        original,end=section(b,off);assert original==data
        out.extend(be32(len(data))+data+be32(crc(data)));pos=end
    assert not any(b[pos:lo]);out.extend(bytes(lo-pos))
    assert bytes(out)==b[po:lo]
    return bytes(out)
def make_columns(b,parsed):
    ser,li,po,lo,symbols,rows,post,offsets=parsed
    lcount=[];names=[];values=[];cc=[];first=[[],[],[]];rest=[[],[],[]]
    src=[];metric=[];metric_name=symbols.index(b"__name__") if b"__name__" in symbols else -1
    for ref,labels,tail in rows:
        lcount.append(len(labels));names.extend(n for n,v in labels);values.extend(v for n,v in labels)
        cc.append(len(tail))
        for i,z in enumerate(tail):
            for j,x in enumerate(z):(first if i==0 else rest)[j].append(x)
        src.append(tuple((n,v) for n,v in labels if n!=metric_name))
        metric.append(tuple((n,v) for n,v in labels if n==metric_name))
    print("series",len(rows),"symbols",len(symbols),"metric_sets",len(set(metric)),"source_sets",len(set(src)),"chunk_rows",sum(cc),"postings",len(offsets))
    var=lambda v:b"".join(uv(x) for x in v)
    # Keep exact original prefix and trailing untransformed sections. Derive only
    # validated padding, lengths and checksums. Optional postings removal is not
    # part of this first codec; baseline compares entire index, not selected bytes.
    columns=[b[:ser],b[li:],struct.pack(">QQ",len(rows),li-ser),var(lcount),var(names),var(values),var(cc)]+list(map(var,first+rest))
    return columns
def iterator(b):
    p=0
    while p<len(b):
        n,p=getuv(b,p);yield n
def restore(cols):
    prefix,suffix,stats,*stream=cols
    n,serieslen=struct.unpack(">QQ",stats)
    lc,ns,vs,cc,*blocks=map(iterator,stream)
    first,rest=blocks[:3],blocks[3:]
    out=bytearray(prefix)
    for i in range(n):
        labels=next(lc);body=bytearray(uv(labels))
        for j in range(labels):body.extend(uv(next(ns))+uv(next(vs)))
        count=next(cc);body.extend(uv(count))
        for j in range(count):
            for x in (first if j==0 else rest):body.extend(uv(next(x)))
        out.extend(bytes((-len(out))%16))
        out.extend(uv(len(body))+body+be32(crc(body)))
    for it in (lc,ns,vs,cc,*blocks):assert next(it,None) is None
    end=len(prefix)+serieslen;assert len(out)<=end
    out.extend(bytes(end-len(out)));out.extend(suffix)
    return bytes(out)
def main(path):
    b=Path(path).read_bytes();t=time.perf_counter();parsed=parse(b)
    ser,li,po,lo,symbols,rows,post,offsets=parsed
    posts=posting_bytes(b,lo,po,post,offsets)
    cols=make_columns(b,parsed);enc=decomp(cols);restored=restore(recomp(enc));assert restored==b
    gzip0=gzip.compress(b,mtime=0);lz0=lzma.compress(b,preset=3)
    print("source",len(b),"sha256",hashlib.sha256(b).hexdigest(),"series_section",li-ser,"postings_section",len(posts),"exact",restored==b)
    print("gzip_raw",len(gzip0),"lzma3_raw",len(lz0),"series_column_gzip",len(enc),"ratio",len(enc)/len(gzip0),"seconds",time.perf_counter()-t)
    print("column_sizes",[(len(x),len(gzip.compress(x,mtime=0))) for x in cols])
    # Store exact alternative as reference artifact, not actual ZeroS3 format.
    Path(path+".column-reference").write_bytes(enc)
if __name__=="__main__":main(sys.argv[1])
