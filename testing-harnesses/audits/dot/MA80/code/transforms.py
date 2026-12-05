#!/usr/bin/env python3
"""Compute one digest per dictionary word-length lane using a C Brotli oracle."""
from pathlib import Path
import ctypes as C
import hashlib
import sys
root=Path(sys.argv[1])
raw=(root/"reference.dictionary").read_bytes()
bits,offset=[[int(n) for n in line.split()] for line in (root/"reference.layout").read_text().splitlines()]
d=C.CDLL("libbrotlicommon.so.1")
d.BrotliGetTransforms.restype=C.c_void_p
d.BrotliTransformDictionaryWord.argtypes=[C.c_void_p,C.c_void_p,C.c_int,C.c_void_p,C.c_int]
d.BrotliTransformDictionaryWord.restype=C.c_int
transform=d.BrotliTransformDictionaryWord
table=d.BrotliGetTransforms()
out=C.create_string_buffer(80)
holder=C.create_string_buffer(raw)
cursor=C.addressof(holder)
for l in range(4,25):
 count=1<<bits[l]
 h=hashlib.sha256()
 for word in range(count):
  at=cursor+offset[l]+word*l
  for i in range(121):
   n=transform(out,at,l,table,i)
   assert 0<=n<=80
   h.update(bytes((n,)))
   h.update(out.raw[:n])
 print(l,count*121,h.hexdigest())
