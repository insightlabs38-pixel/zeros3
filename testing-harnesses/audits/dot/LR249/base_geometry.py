#!/usr/bin/env python3
"""Exact plaintext read pricing for filename-aligned earlier tar dictionaries.
Read tar headers only and operate on byte strings; never extract members.
"""
from bisect import bisect_right
import gzip,io,hashlib,json,random,sys,tarfile
from pathlib import Path
from native_zstd import cfree,dfree,cc,dd,compress,expand,p95,ver
K=1024

def load(path):
    with gzip.open(path,'rb') as g:
        b=g.read((80<<20)+1)
    assert len(b)<=80<<20
    names={}
    starts=[]
    vals=[]
    with tarfile.open(fileobj=io.BytesIO(b),mode="r:")as t:
        for f in t:
            if not f.isfile()or not f.size:continue
            name=f.name.partition("/")[2]
            if not name:continue
            rng=(f.offset_data,f.offset_data+f.size)
            starts.append(rng[0]);vals.append((name,rng))
            names[name]=rng if name not in names else None
    assert starts==sorted(starts)
    return b,names,starts,vals

def varlen(x):
    return max(1,(x.bit_length()+6)//7)

