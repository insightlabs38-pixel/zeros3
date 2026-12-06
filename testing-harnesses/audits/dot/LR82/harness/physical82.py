#!/usr/bin/env python3
"""Materialize simulated file groups and check physical allocation.
Uses disposable authenticated fixture slots, not the engine's file format.
The metric is st_blocks on this filesystem, not SSD writes or GET counts.
"""
from hashlib import sha256
import os
from pathlib import Path
import sys
import tempfile
from replay82 import Grouped,SLOT,load

def payload(file,i,n):
    d=sha256(repr((file,i,n)).encode()).digest()
    data=(d*((n+31)//32))[:n]
    return data+sha256(data+d).digest()[:8]

def run(rows,cap,seg):
    c=Grouped(cap,"lru")
    with tempfile.TemporaryDirectory(prefix="cache82-") as root:
        fs={}
        peak=0
        peak_live=0
        checked=0
        seq=0
        for rep,(original,i,n) in enumerate(rows):
            key=(original,i//seg) if seg else original
            local=i%seg if seg else i
            got=c.groups.get(key,{})
            stored=i in got
            data=payload(original,i,n)
            if stored:
                fd=fs[key][0]
                assert os.pread(fd,n+8,local*SLOT)==data
                checked+=1
            c.touch(key,i,n)
            for gone in set(fs)-set(c.groups):
                fd,path=fs.pop(gone)
                os.close(fd); os.unlink(path)
            if not stored and i in c.groups.get(key,{}):
                if key not in fs:
                    seq+=1
                    path=Path(root)/str(seq)
                    fs[key]=os.open(path,os.O_RDWR|os.O_CREAT|os.O_EXCL,0o600),path
                fd=fs[key][0]
                assert os.pwrite(fd,data,local*SLOT)==len(data)
            footprint=sum(os.fstat(fd).st_blocks*512 for fd,_ in fs.values())
            peak=max(peak,footprint);peak_live=max(peak_live,len(fs))
        final=sum(os.fstat(fd).st_blocks*512 for fd,_ in fs.values())
        for key,group in c.groups.items():
            fd,path=fs[key]
            os.close(fd)
            fd=os.open(path,os.O_RDONLY)
            for i,n in group.items():
                original=key[0] if seg else key
                off=i%seg if seg else i
                assert os.pread(fd,n+8,off*SLOT)==payload(original,i,n)
            os.close(fd)
        return(c.misses,c.miss_bytes,c.writes,c.physical_writes,seq,peak_live,peak,final,checked,c.used)

if __name__=="__main__":
    print("trace\tcap_slots\tsegment_pages\tmisses\tmiss_bytes\twrites\tpwrite_bytes\tfile_creations\tpeak_open_units\tpeak_allocated_bytes\tfinal_allocated_bytes\tverified_hits\tfinal_slots")
    for f in sys.argv[1:]:
        for cap in (256,768):
            for seg in (0,16,64,256):
                print(Path(f).stem,cap,seg,*run(load(f),cap,seg),sep="\t")
