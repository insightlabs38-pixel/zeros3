"""Typed sparse coordinate storage ablation; exact raw geometry, external Zstd3."""
import pathlib,sys,json,hashlib,struct,collections
import numpy as np,scipy.io as sio,zstandard as zstd
import io
def uv(x):
 out=bytearray()
 while x>=128:out.append((x&127)|128);x>>=7
 out.append(x);return bytes(out)
def zz(x):return (x<<1) if x>=0 else ((-x<<1)-1)
def shuffle(b,w):return b''.join(b[i::w] for i in range(w))
def compress(data):return len(zstd.ZstdCompressor(level=3).compress(data))
def frame(coords,n,data,width):
 head=uv(n)+uv(len(coords))+coords
 raw0=b'\0'+head+data
 if width>0:
  raw1=b'\1'+head+shuffle(data,width)
  return len(raw0),min(compress(raw0),compress(raw1))
 return len(raw0),compress(raw0)
