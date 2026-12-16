"""Independent footer geometry; no ZeroS3 wire data or device-I/O claim."""
import hashlib
import json
import os
from pathlib import Path
import struct
import sys
import tempfile
import zlib

def compress(x):
    z=zlib.compress(x,6)
    return b'z'+z if len(z)<len(x) else b'r'+x

def restore(x):
    if x[0]==ord('z'):
        return zlib.decompress(x[1:])
    assert x[0]==ord('r')
    return x[1:]

def run(b,key,mode,where):
    size=len(b)
    if mode=="whole":
        parts=[b]
    elif mode=="inline8":
        parts=[b[:-8],b[-8:]]
    else:
        width=int(mode.split('-')[-1])
        if mode.startswith("start"):
            parts=[b[p:p+width] for p in range(0,size,width)]
        else:
            parts=[b[:size%width]] if size%width else []
            parts.extend(b[p:p+width] for p in range(size%width,size,width))
    assert b''.join(parts)==b
    phys=[]
    payload=where/'footer'
    with payload.open('wb') as f:
        head=bytearray(24*len(parts))
        f.write(head)
        lo=0
        for i,seg in enumerate(parts):
            assert seg
            enc=compress(seg)
            p=f.tell()
            f.write(enc)
            phys.append((lo,len(seg),p,len(enc)))
            struct.pack_into('<IIIIQ',head,i*24,lo,len(seg),p,len(enc),0)
            lo+=len(seg)
        f.seek(0);f.write(head);f.flush();os.fsync(f.fileno())
    filesz=payload.stat()
    with payload.open("rb") as f:
        reopened=[x[:4] for x in struct.iter_unpack('<IIIIQ',f.read(24*len(parts)))]
        assert phys==reopened
        fd=f.fileno()
        extra={len(parts)-1} if mode=="inline8" else set()
        def case(scopes,cached):
            calls=stored=0
            seen={}
            for lo,hi in scopes:
                o=bytearray()
                for i,(a,n,p,k) in enumerate(phys):
                    x,y=max(lo,a),min(hi,a+n)
                    if x>=y:continue
                    if i in extra:
                        h=parts[i] # analogous to inline trailer authenticated in directory
                    elif cached and i in seen:
                        h=seen[i]
                    else:
                        enc=os.pread(fd,k,p)
                        assert len(enc)==k
                        h=restore(enc)
                        if cached:seen[i]=h
                        calls+=1;stored+=k
                    assert len(h)==n
                    o+=h[x-a:y-a]
                assert o==b[lo:hi]
            return dict(calls=calls,stored=stored)
        workloads={
         'trailer':[(size-8,size)],
         'body':[(0,size-8)],
         'two-phase':[(size-8,size),(0,size-8)],
         'once':[(0,size)]
        }
        for n in (16<<10,64<<10):
            k=max(0,size-n)
            workloads[f'prefetch-{n}']=[(k,size)]
            workloads[f'prefetch-finish-{n}']=[(k,size)]+([(0,k)] if k else [])
        queries={q:{'cold-per-request':case(s,False),'retained':case(s,True)} for q,s in workloads.items()}
    # Inline bytes remain included in file charges above; modeled source excludes
    # the trailer-only get because it comes from the verified recipe.
    return dict(fixture=key,mode=mode,footer=size,file=filesz.st_size,alloc=filesz.st_blocks*512,parts=len(parts),queries=queries)

def main():
    out=[]
    with tempfile.TemporaryDirectory(dir=sys.argv[1]) as t:
        for dirname in map(Path,sys.argv[2:]):
            for row in json.loads((dirname/'manifest.json').read_text()):
                name=row.get('file',row.get('File'))
                if not name or not name.endswith('.parquet'):continue
                raw=(dirname/'data'/name).read_bytes()
                assert hashlib.sha256(raw).hexdigest()==row.get('sha256',row.get('Sha256'))
                assert raw[:4]==raw[-4:]==b'PAR1'
                n=int.from_bytes(raw[-8:-4],'little')
                assert 0<n<=len(raw)-12
                for mode in ('whole','inline8','start-16384','end-16384','start-65536','end-65536'):
                    out.append(run(raw[-8-n:],name,mode,Path(t)))
    for row in out:
        print(json.dumps(row,separators=(',',':')))
if __name__=='__main__':
    main()
