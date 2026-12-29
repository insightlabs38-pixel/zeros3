#!/usr/bin/env python3
"""Run-compressed fs-verity Merkle construction; no flat giant hash claim."""
import hashlib,json,os,struct,sys,time,errno
from pathlib import Path
def append(rows,value,count):
    if count<=0:return
    if rows and rows[-1][0]==value:rows[-1]=(value,rows[-1][1]+count)
    else:rows.append((value,count))
def regions(fd,size):
    at=0
    while at<size:
        try:d=os.lseek(fd,at,os.SEEK_DATA)
        except OSError as e:
            if e.errno==errno.ENXIO:return
            if e.errno in (errno.EINVAL,errno.ENOTSUP):yield (0,size);return
            raise
        h=min(size,os.lseek(fd,d,os.SEEK_HOLE))
        yield d,h
        at=h
def construct(size,b,alg,salt,source=None):
    ds=hashlib.new(alg).digest_size
    fan=b//ds
    padding=hashlib.new(alg).block_size
    prefix=salt+bytes((-len(salt))%padding)
    calls=0
    def digest(x):
        nonlocal calls
        calls+=1
        return hashlib.new(alg,prefix+x).digest()
    zero=digest(bytes(b)); leaves=[]; n=(size+b-1)//b
    reads=0
    if source:
        fd=os.open(source,os.O_RDONLY)
        try:
            prev=0
            for lo,hi in regions(fd,size):
                begin=max(prev,lo//b); end=min(n,(hi+b-1)//b)
                append(leaves,zero,begin-prev)
                for i in range(begin,end):
                    raw=os.pread(fd,min(b,size-i*b),i*b)
                    if len(raw)!=min(b,size-i*b):raise ValueError('short source')
                    reads+=len(raw)
                    append(leaves,digest(raw.ljust(b,b'\0')),1)
                prev=end
            append(leaves,zero,n-prev)
        finally:os.close(fd)
    else:append(leaves,zero,n)
    levels=[]; rows=leaves
    while n>1:
        blocks=[]; next_rows=[]; pending=bytearray()
        def emit(block,count):
            append(blocks,block,count);append(next_rows,digest(block),count)
        for value,count in rows:
            if pending:
                k=min(count,(b-len(pending))//ds)
                pending.extend(value*k);count-=k
                if len(pending)==b:emit(bytes(pending),1);pending.clear()
            q,r=divmod(count,fan)
            if q:emit(value*fan,q)
            if r:pending.extend(value*r)
        if pending:emit(bytes(pending).ljust(b,b'\0'),1)
        n=(n+fan-1)//fan
        assert sum(c for _,c in blocks)==n
        levels.append(blocks);rows=next_rows
    root=rows[0][0] if rows else bytes(ds)
    desc=struct.pack('<BBBBIQ',1,1 if alg=='sha256' else 2,b.bit_length()-1,len(salt),0,size)+root.ljust(64,b'\0')+salt.ljust(32,b'\0')+bytes(144)
    assert len(desc)==256
    return desc,levels,reads,calls
def tree_check(levels,b,p):
    with open(p,'rb') as f:
        for rows in reversed(levels):
            for block,count in rows:
                for _ in range(count):
                    if f.read(b)!=block:raise ValueError('tree byte difference')
        if f.read(1):raise ValueError('trailing tree')
def main():
    records=json.load(open(sys.argv[1]))['rows']; root=Path(sys.argv[2]); output=[]
    source_hashes={}
    for r in records:
        src=r['source'];size=r['size'];b=r['block'];alg=r['algorithm'];salt=bytes.fromhex(r['salt'])
        if src not in source_hashes:
            with open(src,'rb') as f:source_hashes[src]=hashlib.file_digest(f,'sha256').hexdigest()
        assert source_hashes[src]==r['source_sha']
        t=time.perf_counter_ns()
        desc,levels,reads,calls=construct(size,b,alg,salt,src)
        elapsed=time.perf_counter_ns()-t
        assert desc==(root/r['descriptor']).read_bytes()
        assert hashlib.new(alg,desc).hexdigest()==r['digest']
        tree_check(levels,b,root/r['tree'])
        output.append(dict(name=r['name'],size=size,algorithm=alg,block=b,salt=bool(salt),read_bytes=reads,hash_calls=calls,physical_run_count=sum(len(l) for l in levels),tree_blocks=sum(c for l in levels for _,c in l),ns=elapsed,exact=True))
    giant=[]
    for alg in ('sha256','sha512'):
        for size in (1<<42,(1<<42)+17):
            b=4096;fan=b//hashlib.new(alg).digest_size
            desc,levels,reads,calls=construct(size,b,alg,b'',None)
            n=(size+b-1)//b;counts=[]
            while n>1:n=(n+fan-1)//fan;counts.append(n)
            assert [sum(c for _,c in l) for l in levels]==counts
            # Independent recurrence for the aligned all-zero object.
            if size==1<<42:
                h=lambda v:hashlib.new(alg,v).digest()
                v=h(bytes(b)); n=size//b
                while n>1:
                    q,r=divmod(n,fan)
                    if r and q:break
                    v=h((v*(r or fan)).ljust(b,b'\0'));n=q+(r!=0)
                if n==1:assert desc[16:16+len(v)]==v
            giant.append(dict(size=size,algorithm=alg,blocks=counts,tree_bytes=sum(counts)*b,runs=[len(l) for l in levels],hash_calls=calls,root=desc[16:16+hashlib.new(alg).digest_size].hex(),flat_sha_claim=False))
    print(json.dumps(dict(rows=output,giant=giant),indent=2))
if __name__=='__main__':main()
