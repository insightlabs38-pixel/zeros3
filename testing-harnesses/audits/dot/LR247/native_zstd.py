#!/usr/bin/env python3
"""Tiny bounded ctypes encoder/decoder for the research harness."""
import ctypes as C

P,Z,I=C.c_void_p,C.c_size_t,C.c_int
lib=C.CDLL("libzstd.so.1")
def bind(name,args,result):
    f=getattr(lib,"ZSTD_"+name)
    f.argtypes=args;f.restype=result
    return f
cnew=bind("createCCtx",[],P)
dnew=bind("createDCtx",[],P)
cfree=bind("freeCCtx",[P],Z)
dfree=bind("freeDCtx",[P],Z)
bound=bind("compressBound",[Z],Z)
enc=bind("compress_usingDict",[P,P,Z,P,Z,P,Z,I],Z)
dec=bind("decompress_usingDict",[P,P,Z,P,Z,P,Z],Z)
err=bind("isError",[Z],C.c_uint)
ver=bind("versionString",[],C.c_char_p)
cc,dd=cnew(),dnew()
assert cc and dd
def compress(data,dct=b""):
    out=C.create_string_buffer(bound(len(data)))
    n=enc(cc,out,len(out),data,len(data),dct,len(dct),3)
    assert not err(n)
    return out.raw[:n]
def expand(data,n,dct=b""):
    out=C.create_string_buffer(n)
    k=dec(dd,out,n,data,len(data),dct,len(dct))
    assert not err(k) and k==n
    return out.raw
def p95(a): return sorted(a)[(len(a)*95+99)//100-1]
