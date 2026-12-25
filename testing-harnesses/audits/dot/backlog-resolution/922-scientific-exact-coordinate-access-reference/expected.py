#!/usr/bin/env python3
"""Independent reference queries on the published healthy Blosc data only."""
from pathlib import Path
import ctypes as C,zipfile,struct,hashlib,json
p=Path(__file__).resolve().parent;corpus=p.parent/'stem918-corpus'
lib=C.CDLL('libblosc.so.1')
lib.blosc_cbuffer_validate.argtypes=[C.c_void_p,C.c_size_t,C.POINTER(C.c_size_t)];lib.blosc_cbuffer_validate.restype=C.c_int
lib.blosc_decompress_ctx.argtypes=[C.c_void_p,C.c_void_p,C.c_size_t,C.c_int];lib.blosc_decompress_ctx.restype=C.c_int
lib.blosc_getitem.argtypes=[C.c_void_p,C.c_int,C.c_int,C.c_void_p];lib.blosc_getitem.restype=C.c_int
points=[(0,0),(0,8),(0,9),(2,3),(3,7),(4,4),(7,2),(8,8),(8,9),(9,0),(9,8),(9,9)]
rows=[]
for source in sorted(corpus.glob('*.zspy')):
 with zipfile.ZipFile(source) as z:
  for a,b in [(0,0),(0,1),(1,0),(1,1)]:
   k=f'{a}.{b}.0.0';name='Experiments/__unnamed__/data/'+k
   c=z.read(name);v,ver,fl,ts,n,bs,length=struct.unpack_from('<BBBBIII',c)
   assert(v,ver,fl,ts,n,bs,length)==(2,1,0x91,4,84934656,32768,len(c))
   size=C.c_size_t();assert lib.blosc_cbuffer_validate(c,len(c),C.byref(size))==0 and size.value==n
   whole=C.create_string_buffer(n);assert lib.blosc_decompress_ctx(c,whole,n,1)==n
   dest=C.create_string_buffer(1<<20)
   for x,y in points:
    if(x//9,y//9)!=(a,b):continue
    index=(x%9)*9+(y%9);off=index*(1<<20);assert lib.blosc_getitem(c,index*262144,262144,dest)==1<<20
    data=dest.raw;assert data==whole[off:off+(1<<20)]
    rows.append(dict(source=source.name,chunk=k,x=x,y=y,block=index*32,blocks=32,bytes=len(data),sha256=hashlib.sha256(data).hexdigest()))
   del whole,dest
(p/'expected.json').write_text(json.dumps(rows,indent=2)+'\n');print(len(rows),'verified full actual pattern requests')
