# Requires Python 3.11+ for compress(..., wbits=...).
"""Bounded seekable DEFLATE geometry reference: actual bytes + exact reads."""
from hashlib import sha256
from pathlib import Path
from random import Random
from statistics import median
import struct
import sys
import zlib

H = 96
ROW = struct.Struct(">QQIIB7x32s")
assert ROW.size == 64

def archive(data, unit):
    count=(len(data)+unit-1)//unit
    header=struct.pack(">4sQQI",b"LR5G",len(data),unit,count).ljust(H,b"\x00")
    rows, bodies = [], []
    off=H+count*ROW.size
    for start in range(0,len(data),unit):
        block=data[start:start+unit]
        raw=zlib.compress(block,6,wbits=-15)
        is_deflate=len(raw)<len(block)
        body=raw if is_deflate else block
        rows.append(ROW.pack(start,off,len(block),len(body),is_deflate,sha256(block).digest()))
        bodies.append(body)
        off+=len(body)
    return b"".join([header,*rows,*bodies]), sum(map(len,bodies))

def read(image, q, n):
    magic, size, unit, count=struct.unpack_from(">4sQQI",image)
    assert magic==b"LR5G" and 0<=q<=size-n
    buf=[]
    accessed=H
    verified=0
    for i in range(q//unit,(q+n-1)//unit+1):
        assert i<count
        start, payload, raw_n, enc_n, deflated, h=ROW.unpack_from(image,H+i*ROW.size)
        enc=image[payload:payload+enc_n]
        data=zlib.decompress(enc,wbits=-15) if deflated else enc
        assert len(enc)==enc_n and len(data)==raw_n and sha256(data).digest()==h
        a,b=max(0,q-start),min(raw_n,q+n-start)
        assert a<=b
        buf.append(data[a:b])
        accessed+=ROW.size+enc_n
        verified+=raw_n
    return b"".join(buf),accessed,verified

def p95(a): return sorted(a)[(len(a)*95+99)//100-1]

def main():
    p=Path(sys.argv[1])
    print("family\tgeometry\tzlib_version\tlogical_B\tarchive_B\tpayload_B\tmetadata_B\tmode\trequest_B\tp50_selected_B\tp95_selected_B\tp95_verified_B\tsha256")
    for name in ["net.http.server.go","go.tool.elf","tz.zoneinfo.zip","fixed.sst"]:
        with (p/name).open("rb") as f:
            if name=="go.tool.elf": f.seek(1<<20)
            data=f.read(384<<10)
        r=Random(0x12A147)
        offsets=[r.randrange(len(data)-4096+1) for _ in range(256)]
        for label,unit in [(str(n),n<<10) for n in (4,16,64,256)]+[("whole",len(data))]:
            image,payload=archive(data,unit)
            for align in [False,True]:
                a,v=[],[]
                for q in offsets:
                    if align: q=q//4096*4096
                    actual,selected,hashed=read(image,q,4096)
                    assert actual==data[q:q+4096],(name,label,q)
                    a.append(selected);v.append(hashed)
                print(name,label,zlib.ZLIB_RUNTIME_VERSION,len(data),len(image),payload,len(image)-payload,"aligned" if align else "uniform",4096,median(a),p95(a),p95(v),sha256(image).hexdigest(),sep="\t")
if __name__=="__main__": main()
