#!/usr/bin/env python3
"""Compare actual block allocation for inline vs packed integrity metadata.
All written data is generated test content of the captured lengths.
The cache is disposable and the model never substitutes checksums for
application authentication. The layouts aren't native ZeroS3 cache formats.
"""
import itertools
import os
from pathlib import Path
import random
import sys
import tempfile
import zlib
from replay82 import Grouped,load

PAGE=16<<10
META=8

def payload(group,i,n):
    start=(hash_id(group)+i*17)&255
    p=bytes((start,(start+1)&255,(start+11)&255,(start+73)&255))
    return (p*((n+len(p)-1)//len(p)))[:n]

def hash_id(g):
    import hashlib
    return hashlib.sha256(repr(g).encode()).digest()[0]

def tag(i,data):
    return b"R83!" + zlib.crc32(i.to_bytes(8,"little")+data).to_bytes(4,"little")

class File:
    def __init__(self,root,ordinal,mode,nslots,block):
        self.mode=mode
        self.written=0
        self.calls=0
        self.dirty=0
        self.bank=((nslots*META+block-1)//block)*block
        self.data=os.open(root/f"{ordinal:05d}.data",os.O_CREAT|os.O_EXCL|os.O_RDWR,0o600)
        self.meta=os.open(root/f"{ordinal:05d}.meta",os.O_CREAT|os.O_EXCL|os.O_RDWR,0o600) if mode=="side" else self.data
        self.table=bytearray(self.bank) if mode=="batch64" else None
    def write(self,fd,data,off):
        assert os.pwrite(fd,data,off)==len(data)
        self.written+=len(data)
        self.calls+=1
    def flush(self):
        if self.dirty:
            self.write(self.meta,self.table,0)
            self.dirty=0
    def put(self,i,local,data):
        if self.mode=="inline":
            self.write(self.data,data+tag(i,data),local*(PAGE+META))
            return
        off=local*PAGE+(self.bank if self.mode!="side" else 0)
        self.write(self.data,data,off)
        b=tag(i,data)
        if self.table is not None:
            self.table[local*META:(local+1)*META]=b
            self.dirty+=1
            if self.dirty==64:self.flush()
        else:
            self.write(self.meta,b,local*META)
    def get(self,i,local,n,cached=None):
        if self.mode=="inline":
            b=os.pread(self.data,n+META,local*(PAGE+META))
            data,check=b[:n],b[n:]
            new_iops=1
            got=len(b)
        else:
            if cached is None:
                check=os.pread(self.meta,META,local*META);new_iops=1;got=len(check)
            else:check=cached[local*META:(local+1)*META];new_iops=got=0
            if len(check)!=META or not check.startswith(b"R83!"):return None,new_iops,got
            data=os.pread(self.data,n,local*PAGE+(self.bank if self.mode!="side" else 0));new_iops+=1;got+=len(data)
        if len(data)!=n or check!=tag(i,data):return None,new_iops,got
        return data,new_iops,got
    def allocated(self):
        return sum(os.fstat(f).st_blocks*512 for f in {self.data,self.meta})
    def finish(self):
        self.flush()
        for f in {self.data,self.meta}:os.fsync(f)
    def close(self):
        for f in {self.data,self.meta}:os.close(f)

def measure(work,size_name,segment,groups,mode):
    with tempfile.TemporaryDirectory(prefix="layout-",dir=work) as d:
        root=Path(d)
        block=os.statvfs(root).f_frsize
        cached_r_iops=cached_r_bytes=write_iops=write_bytes=payload_bytes=allocated=0
        for k,(group,items) in enumerate(groups.items()):
            nslots=segment or 1+max(items)
            obj=File(root,k,mode,nslots,block)
            logical_group=group[0] if segment else group
            slots=[]
            for i,n in sorted(items.items()):
                local=i%segment if segment else i
                data=payload(logical_group,i,n)
                obj.put(i,local,data)
                payload_bytes+=n
                slots.append((i,local,n))
            obj.finish()
            write_iops+=obj.calls
            write_bytes+=obj.written
            allocated+=obj.allocated()
            bank=os.pread(obj.meta,obj.bank,0) if mode!="inline" else None
            if bank is not None:
                cached_r_iops+=1
                cached_r_bytes+=len(bank)
            for i,local,n in slots:
                got,calls,count=obj.get(i,local,n,bank)
                assert got==payload(logical_group,i,n),(size_name,mode,group,i)
                cached_r_iops+=calls
                cached_r_bytes+=count
            obj.close()
        return allocated,payload_bytes,write_iops,write_bytes,cached_r_iops,cached_r_bytes,len(list(root.iterdir()))

def capture(log,cap,segment):
    c=Grouped(cap,"lru")
    for f,i,n in load(log):
        c.touch((f,i//segment) if segment else f,i,n)
    return dict(c.groups)

def unit(work):
    with tempfile.TemporaryDirectory(prefix="layout-empty-",dir=work) as d:
        root=Path(d)
        for ordinal,mode in enumerate(("inline","bank","side","batch64")):
            x=File(root,ordinal,mode,4,os.statvfs(root).f_frsize)
            assert x.get(0,0,PAGE)[0] is None
            v=payload("group",1,731)
            x.put(1,1,v)
            if mode=="batch64":assert x.get(1,1,len(v))[0] is None
            x.finish()
            assert x.get(1,1,len(v))[0]==v
            assert x.get(2,2,PAGE)[0] is None
            x.close()

if __name__=="__main__":
    work=Path(sys.argv[1]);work.mkdir(exist_ok=True)
    unit(work)
    cases=[]
    for seed in (1738,23613,77121):
        rng=random.Random(seed)
        for n in (1,8,32,128,256,512):
            for profile in ("random","denseprefix"):
                ids=rng.sample(range(512),n) if profile=="random" else range(n)
                # Ensure the final slot exists in some bounded cases without treating every slot as a full read.
                cases.append((f"{profile}-{seed}-{n}",0,{"group":{i:(731 if i==511 else PAGE) for i in ids}}))
    if len(sys.argv)>2:
        for log in sys.argv[2:]:
            for cap in (256,768):
                for segment in (0,64,256):
                    cases.append((f"{Path(log).stem}-{cap}-{segment}",segment,capture(log,cap,segment)))
    print("fixture\tlayout\tallocated\tpayload_bytes\twrites\tapp_write_bytes\twarm_read_calls\twarm_read_bytes\tfiles\tallocation_ratio")
    for label,segment,groups in cases:
        base=None
        for ordinal,mode in enumerate(("inline","bank","side","batch64")):
            x=measure(work,label,segment,groups,mode)
            if base is None:base=x[0]
            print(label,mode,*x,round(x[0]/base,5),sep="\t")
