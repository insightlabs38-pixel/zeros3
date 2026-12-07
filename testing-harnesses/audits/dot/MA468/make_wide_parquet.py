#!/usr/bin/env python3
"""Small standard-library producer for bounded required-INT32 Parquet files.

One intentionally simple row group, one uncompressed PLAIN page per column.
No statistics, dictionary or page index. The recipe-parser experiment is
not equivalent to the FORMATS paper's page-index query benchmark.
"""
from pathlib import Path
import struct
import sys

T_I32,T_I64,T_BINARY,T_LIST,T_STRUCT=5,6,8,9,12

def var(num):
    out=bytearray()
    while num>=128:
        out.append((num&127)|128)
        num>>=7
    out.append(num)
    return bytes(out)
def iv(n):
    return var(n*2 if n>=0 else -2*n-1)
def string(b):
    return var(len(b))+b
def obj(*fields):
    out=bytearray()
    last=0
    for tag,typ,value in fields:
        delta=tag-last
        if 1<=delta<=15:
            out.append(delta<<4|typ)
        else:
            out.append(typ)
            out.extend(iv(tag))
        out.extend(value)
        last=tag
    out.append(0)
    return bytes(out)
def li(typ,records):
    head=bytes([(len(records)<<4)|typ]) if len(records)<15 else bytes([0xf0|typ])+var(len(records))
    return head+b"".join(records)

def emit(cols,rows):
    data=bytearray(b"PAR1")
    schema=[obj((4,T_BINARY,string(b"schema")),(5,T_I32,iv(cols)))]
    chunks=[]
    for col in range(cols):
        name=f"v{col:04d}".encode()
        schema.append(obj((1,T_I32,iv(1)),(3,T_I32,iv(0)),(4,T_BINARY,string(name))))
        p=b"".join(struct.pack("<i",((j*167+13*col) & 4095)-2048) for j in range(rows))
        header=obj((1,T_I32,iv(0)),(2,T_I32,iv(len(p))),(3,T_I32,iv(len(p))),
                   (5,T_STRUCT,obj((1,T_I32,iv(rows)),(2,T_I32,iv(0)),(3,T_I32,iv(3)),(4,T_I32,iv(3)))))
        at,total=len(data),len(header)+len(p)
        meta=obj((1,T_I32,iv(1)),(2,T_LIST,li(T_I32,[iv(0),iv(3)])),(3,T_LIST,li(T_BINARY,[string(name)])),
                 (4,T_I32,iv(0)),(5,T_I64,iv(rows)),(6,T_I64,iv(total)),(7,T_I64,iv(total)),(9,T_I64,iv(at)))
        chunks.append(obj((2,T_I64,iv(0)),(3,T_STRUCT,meta)))
        data.extend(header);data.extend(p)
    group=obj((1,T_LIST,li(T_STRUCT,chunks)),(2,T_I64,iv(len(data)-4)),(3,T_I64,iv(rows)))
    tail=obj((1,T_I32,iv(1)),(2,T_LIST,li(T_STRUCT,schema)),(3,T_I64,iv(rows)),(4,T_LIST,li(T_STRUCT,[group])))
    return bytes(data)+tail+struct.pack("<I",len(tail))+b"PAR1"

out=Path(sys.argv[1])
out.mkdir(parents=True,exist_ok=True)
for n in (16,128,1024,2048):
    (out/f"wide-{n}-i32.parquet").write_bytes(emit(n,128))
