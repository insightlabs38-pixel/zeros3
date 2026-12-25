#!/usr/bin/env python3
"""Read only the published CC BY 4.0 healthy fixtures. Fixed Blosc1-v2 byte-shuffled unsplit zstd scope."""
from pathlib import Path
import ctypes as C,zipfile,struct,hashlib,collections,json,numpy as np
p=Path(__file__).resolve().parent; corpus=p.parent/'stem918-corpus'
lib=C.CDLL('libblosc.so.1'); zstd=C.CDLL('libzstd.so.1')
lib.blosc_cbuffer_validate.argtypes=[C.c_void_p,C.c_size_t,C.POINTER(C.c_size_t)];lib.blosc_cbuffer_validate.restype=C.c_int
lib.blosc_decompress_ctx.argtypes=[C.c_void_p,C.c_void_p,C.c_size_t,C.c_int];lib.blosc_decompress_ctx.restype=C.c_int
lib.blosc_get_version_string.restype=C.c_char_p
zstd.ZSTD_decompress.argtypes=[C.c_void_p,C.c_size_t,C.c_void_p,C.c_size_t];zstd.ZSTD_decompress.restype=C.c_size_t
zstd.ZSTD_isError.argtypes=[C.c_size_t];zstd.ZSTD_isError.restype=C.c_uint
zstd.ZSTD_versionString.restype=C.c_char_p
print('libraries',lib.blosc_get_version_string().decode(),zstd.ZSTD_versionString().decode())
global_frames=collections.Counter();global_bytes={};prev={}; summary=[]
for source in sorted(corpus.glob('*.zspy')):
 raw=source.read_bytes(); whole_frame=collections.Counter();local_bytes={};position_ids={}
 with zipfile.ZipFile(source) as a:
  assert a.testzip() is None
  for x in a.infolist():
   if '/data/' not in x.filename or x.file_size<=1024:continue
   b=a.read(x);v,version,flags,itemsize,n,bs,c=struct.unpack_from('<BBBBIII',b)
   assert (v,version,flags,itemsize,bs,c)==(2,1,0x91,4,32768,len(b)) and n<=128<<20 and n%bs==0
   N=n//bs;headlen=16+4*N;starts=struct.unpack_from('<'+'I'*N,b,16)
   assert len(set(starts))==N and all(headlen<=o<=len(b)-4 for o in starts)
   # Complete strict physical tiling, no assumption of logical order.
   spans=[]
   for i,o in enumerate(starts):
    size=struct.unpack_from('<i',b,o)[0];assert 0<size<=bs and o+4+size<=len(b)
    spans.append((o,o+4+size,i))
   cursor=headlen
   for lo,hi,i in sorted(spans):
    assert lo==cursor;cursor=hi
   assert cursor==len(b)
   # Exact original compressed bytes reconstructed from logical stream sequence + stored original offsets.
   canonical=b''.join(b[lo:hi] for lo,hi,i in spans)
   assert len(canonical)==len(b)-headlen
   replay=bytearray(b[:headlen]);replay.extend(bytes(len(canonical)))
   logicaloff=0;ids=[]
   # Independent zstd frame decode and byte unshuffle, verified against libblosc entire healthy chunk.
   ncheck=C.c_size_t();assert lib.blosc_cbuffer_validate(b,len(b),C.byref(ncheck))==0 and ncheck.value==n
   full=C.create_string_buffer(n);assert lib.blosc_decompress_ctx(b,full,n,1)==n
   whole=np.frombuffer(full,dtype=np.uint8)
   scratch=C.create_string_buffer(bs);zero=0
   nativehash=hashlib.sha256()
   for lo,hi,i in spans:
    size=hi-lo-4;stream=canonical[logicaloff+4:logicaloff+4+size];replay[lo:hi]=canonical[logicaloff:logicaloff+4+size];logicaloff+=4+size
    assert stream[:4]==b'\x28\xb5\x2f\xfd'
    got=zstd.ZSTD_decompress(scratch,bs,stream,len(stream));assert not zstd.ZSTD_isError(got) and got==bs
    unshuffled=np.frombuffer(scratch,dtype=np.uint8).reshape(itemsize,bs//itemsize).T.reshape(-1)
    assert np.array_equal(unshuffled,whole[i*bs:(i+1)*bs])
    nativehash.update(unshuffled);zero+=int(np.count_nonzero(np.frombuffer(unshuffled,dtype='<i4')==0))
    digest=hashlib.sha256(stream).hexdigest();ids.append(digest);whole_frame[digest]+=1;local_bytes[digest]=size;global_frames[digest]+=1;global_bytes[digest]=size
   assert replay==b and logicaloff==len(canonical)
   # Actual ZIP data offset must match opaque original archive bytes.
   off=x.header_offset;fields=struct.unpack_from('<IHHHHHIIIHH',raw,off);assert fields[0]==0x04034b50 and x.compress_type==0
   off+=30+fields[-2]+fields[-1];assert raw[off:off+len(b)]==b
   k=x.filename.rsplit('/',1)[-1];position_ids[k]=ids
   matches=0 if k not in prev else sum(u==v for u,v in zip(ids,prev[k]))
   row=dict(source=source.name,chunk=k,zip_data_offset=off,header_bytes=headlen,compressed=len(b),logical=n,blocks=N,physical_order_sorted=starts==tuple(sorted(starts)),unique_frames=len(set(ids)),same_coordinate_previous=matches,zero_values=zero,logical_sha256=nativehash.hexdigest(),original_sha256=hashlib.sha256(b).hexdigest(),canonical_sha256=hashlib.sha256(canonical).hexdigest())
   summary.append(row);print(json.dumps(row))
   del full,whole,scratch,replay,canonical
 print('archive',source.name,'totalframes',sum(whole_frame.values()),'unique',len(whole_frame),'unique_stream_bytes',sum(local_bytes.values()),'actual_stream_bytes',sum(local_bytes[d]*n for d,n in whole_frame.items()))
 prev=position_ids
print('GLOBAL frames',sum(global_frames.values()),'unique',len(global_frames),'unique stream bytes',sum(global_bytes.values()),'total stream bytes',sum(global_bytes[d]*n for d,n in global_frames.items()),'top repeated count',max(global_frames.values()))
(p/'geometry.json').write_text(json.dumps(summary,indent=2)+'\n')
