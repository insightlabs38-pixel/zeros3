"""Lossless file-envelope comparison; pread bytes are not device reads."""
from dataclasses import dataclass
import hashlib
import json
import os
from pathlib import Path
import struct
import sys
import tempfile
import zlib

@dataclass(frozen=True)
class Span:
    name: str
    off: int
    size: int
    width: int

def sha(b):
    return hashlib.sha256(b).hexdigest()

def parse(raw):
    n=int.from_bytes(raw[:8],"little")
    obj=json.loads(raw[8:8+n])
    types={'F32':4,'BF16':2,'F16':2,'I64':8,'I32':4,'U8':1,'BOOL':1}
    spans=[Span("_header",0,8+n,1)]
    for name,v in obj.items():
        if name=='__metadata__':continue
        a,b=v['data_offsets']
        from math import prod
        w=types[v['dtype']]
        assert prod(v['shape'])*w==b-a
        spans.append(Span(name,8+n+a,b-a,w))
    spans.sort(key=lambda e:e.off)
    end=0
    for span in spans:
        assert span.off==end, (span,end)
        end+=span.size
    assert end==len(raw)
    return spans

def field(raw,w):
    return b''.join(raw[x::w] for x in range(w))

def undo(b,w):
    if w==1:return b
    out=bytearray(len(b))
    n=len(b)//w
    for x in range(w):out[x::w]=b[x*n:(x+1)*n]
    return bytes(out)

def roundup(n,m):
    return (n+m-1)//m*m

def payload(raw,width):
    p=field(raw,width)
    z=zlib.compress(p,6)
    return b'z'+z if len(z)<len(p) else b'r'+p

def layout(sps,raw,shape,window):
    # Separate tensor planes or transform inline contiguous physical frames.
    if shape=='contiguous':
        return [(p,min(window,len(raw)-p),1) for p in range(0,len(raw),window)]
    out=[]
    for s in sps:
        if shape=='tensor-hybrid' and 0<s.size<=4096 and out and out[-1][0]!=0:
            off,n,w=out[-1]
            if n+s.size<=min(window,16384) and w==s.width and off+n==s.off:
                out[-1]=(off,n+s.size,w)
                continue
        out.extend((s.off+i,min(window,s.size-i),1 if shape=='tensor-unshuffled' else s.width) for i in range(0,s.size,window))
    return out

def run_one(where,sps,raw,shape,window,align):
    files=[]
    stances=layout(sps,raw,shape,window)
    out=bytearray(len(raw))
    bank=where/'archive'
    with bank.open('wb') as f:
        # Explicit paid table: logical address, decoded size, file offset, encoded size, width.
        # Simulation preserves the table width per entry; file header/count/version are 32 bytes.
        table=bytearray(32+32*len(stances))
        struct.pack_into("<8sQQQ",table,0,b"Z3LR998\x01",len(stances),len(raw),len(table))
        f.write(table)
        decoded_extent=0
        for i,(off,n,w) in enumerate(stances):
            data=payload(raw[off:off+n],w)
            if align=="extent":
                if i==0 or decoded_extent+n>256<<10:
                    p=roundup(f.tell(),4096)
                    decoded_extent=0
                else:
                    p=f.tell()
                decoded_extent+=n
            else:
                p=roundup(f.tell(),align)
            f.write(bytes(p-f.tell()))
            f.write(data)
            files.append((off,n,p,len(data),w))
            struct.pack_into('<QQQII',table,32+32*i,off,n,p,len(data),w)
        f.seek(0);f.write(table)
        f.flush();os.fsync(f.fileno())
    with bank.open('rb') as f:
        fd=f.fileno()
        magic,count,final,tabsize=struct.unpack("<8sQQQ",f.read(32))
        assert magic==b"Z3LR998\x01" and final==len(raw) and tabsize==32+32*count
        reopened=list(struct.iter_unpack("<QQQII",f.read(tabsize-32)))
        assert reopened==files
        files=reopened
        for off,n,p,k,w in files:
            b=os.pread(fd,k,p)
            plain=undo(zlib.decompress(b[1:]) if b[:1]==b'z' else b[1:],w)
            assert len(plain)==n
            out[off:off+n]=plain
        assert sha(out)==sha(raw)
        def trace(demand,byte_budget):
            from collections import OrderedDict
            lru=OrderedDict()
            retained=total=pages=syscalls=0
            for start,size in demand:
                for i,(off,n,p,k,_) in enumerate(files):
                    if max(start,off)>=min(start+size,off+n):continue
                    if i in lru:
                        lru.move_to_end(i)
                        continue
                    b=os.pread(fd,k,p)
                    assert len(b)==k
                    total+=k
                    pages+=roundup(p+k,4096)-p//4096*4096
                    syscalls+=1
                    if n<=byte_budget:
                        while retained+n>byte_budget:
                            _,old=lru.popitem(last=False)
                            retained-=old
                        lru[i]=n;retained+=n
            return dict(pread=total,page_cover_no_reuse=pages,syscalls=syscalls)
        header=sps[0]
        rest=[s for s in sps[1:] if s.size]
        # Workloads are defined request orders, not actual execution/GPU traces.
        whole=[(s.off,s.size) for s in sps if s.size]
        small=[(header.off,header.size)]+[(s.off,min(s.size,4096)) for s in rest if 0<s.size<=65536]
        preview=[(header.off,header.size)]+[(s.off,min(s.size,4096)) for s in rest[::max(1,len(rest)//10)]]
        result={}
        for name,seq in [('sequential-tensors',whole),('reverse-tensors',whole[:1]+whole[:0:-1]),('small-tensor-prefixes',small),('spread-prefixes',preview)]:
            result[name]={cap:trace(seq,cap) for cap in (0,65536,512<<10)}
    st=bank.stat()
    return dict(encoded_file=st.st_size,ext4_alloc=st.st_blocks*512,table=len(table),frames=len(files),profiles=result)

def main():
    root=Path(sys.argv[1])
    manifest=json.loads(Path(sys.argv[2]).read_text())
    out=[]
    with tempfile.TemporaryDirectory(dir=sys.argv[3]) as tmp:
        for e in manifest:
            raw=(root/(e['name']+'.safetensors')).read_bytes()
            assert len(raw)==e['size'] and sha(raw)==e['sha256']
            sps=parse(raw)
            for window in (16<<10,64<<10,256<<10):
                for shape in ('contiguous','tensor-unshuffled','tensor-byteshuffle','tensor-hybrid'):
                    for align in (1,4096,"extent"):
                        out.append(dict(family=e['name'],tensors=len(sps)-1,shape=shape,window=window,align=align,**run_one(Path(tmp),sps,raw,shape,window,align)))
    assert len(out)==108
    print(json.dumps(out,indent=2))

if __name__=='__main__':
    main()
