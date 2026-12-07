#!/usr/bin/env python3
"""Bounded uncompressed Parquet conversion of the ISOLET5 features (no labels)."""
from pathlib import Path
import csv
import random
from decimal import Decimal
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

def emit(cols,rows,values):
    data=bytearray(b"PAR1")
    schema=[obj((4,T_BINARY,string(b"schema")),(5,T_I32,iv(cols)))]
    chunks=[]
    for col in range(cols):
        name=f"v{col:04d}".encode()
        schema.append(obj((1,T_I32,iv(1)),(3,T_I32,iv(0)),(4,T_BINARY,string(name))))
        p=struct.pack("<"+"i"*rows,*(value[col] for value in values))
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

def main():
    inp,out=map(Path,sys.argv[1:])
    out.mkdir(exist_ok=True,parents=True)
    rows=[]
    with inp.open() as f:
        for line in csv.reader(f):
            assert len(line)==618
            q=[Decimal(x.strip())*10**6 for x in line[:-1]]
            assert all(x==int(x) and -(1<<31)<=x<1<<31 for x in q)
            rows.append(tuple(map(int,q)))
    assert len(rows)==1559
    random.Random(477).shuffle(rows)
    for n in (16,128,617):
        for i in range(32):
            name=f"isolet-{n}-{i:02}.parquet"
            vals=rows[i*48:(i+1)*48]
            (out/name).write_bytes(emit(n,len(vals),vals))
if __name__=='__main__':
    main()
