import pathlib,struct,sys,json,zlib,bz2,hashlib,ctypes,ctypes.util,zstandard,numpy as np
zd=zstandard.ZstdDecompressor();lib=ctypes.CDLL(ctypes.util.find_library('lz4'));lib.LZ4_decompress_safe.argtypes=[ctypes.c_void_p,ctypes.c_void_p,ctypes.c_int,ctypes.c_int];lib.LZ4_decompress_safe.restype=ctypes.c_int
def sha(b):return hashlib.sha256(b).hexdigest()
def lz4(b,n):
 d=ctypes.create_string_buffer(n);src=ctypes.create_string_buffer(b);assert lib.LZ4_decompress_safe(src,d,len(b),n)==n;return d.raw

def chunks(b):
 pos=0;out=[]
 while pos<len(b):
  start=pos;count=struct.unpack_from('<Q',b,pos)[0];pos+=8;assert count==1;o,w,m=struct.unpack_from('<III',b,pos);pos+=12;meta=b[pos:pos+m];pos+=m;d=b[pos:pos+w];pos+=w;out.append((start,pos,o,meta,d))
 assert pos==len(b);return out
root=pathlib.Path(sys.argv[1]);p=next((root/'__fragments').iterdir());oracle=json.load(open('studies/3020/out/result.json'));raw=chunks((p/'a0.tdb').read_bytes());out=[]
for i,name in enumerate(oracle['names']):
 path=p/f'a{i}.tdb';b=path.read_bytes();rr=[]
 for j,(start,end,n,m,d) in enumerate(chunks(b)):
  expected=raw[j][4];assert len(expected)==n and sha(expected)==oracle['tiles'][j]
  extra={};declared='exact';v=None
  if name=='raw':assert not m;v=d
  elif name in ('byte_zstd','bit_zstd','delta_zstd'):
   nm,nd,meta_orig,meta_wire,data_orig,data_wire=struct.unpack('<6I',m);assert (nm,nd)==(1,1) and meta_wire+data_wire==len(d);prior=zd.decompress(d[:meta_wire],max_output_size=meta_orig);payload=zd.decompress(d[meta_wire:],max_output_size=data_orig);assert len(prior)==meta_orig and len(payload)==data_orig;extra=dict(prior_metadata=prior.hex(),transformed_bytes=len(payload),transformed_sha=sha(payload))
   if name=='byte_zstd':assert prior==struct.pack('<II',1,n);v=np.frombuffer(payload,dtype='u1').reshape(2,-1).T.copy().tobytes()
   elif name=='bit_zstd':
    if n%16==0:
     assert prior==struct.pack('<II',1,n);v=np.packbits(np.unpackbits(np.frombuffer(payload,dtype='u1').reshape(16,-1),axis=1,bitorder='little').T.copy(),axis=1,bitorder='little').tobytes()
    else:
     assert n==2 and prior==struct.pack('<III',2,0,n);v=payload
   else:declared='outer-zstd-only';assert struct.unpack('<4I',prior)==(0,1,n,len(payload))
  else:
   assert struct.unpack('<4I',m)==(0,1,n,len(d))
   if name=='gzip':v=zlib.decompress(d)
   elif name=='zstd':v=zd.decompress(d,max_output_size=n)
   elif name=='lz4':v=lz4(d,n)
   elif name=='rle':
    assert len(d)%4==0;v=b''.join(d[k:k+2]*int.from_bytes(d[k+2:k+4],'big') for k in range(0,len(d),4))
   elif name=='bzip2':v=bz2.decompress(d)
   else:raise AssertionError(name)
  if v is not None:assert v==expected
  rr.append(dict(tile=j,byte_range=[start,end],wire_bytes=end-start,decoded_bytes=n,expected_sha=sha(expected),status=declared,**extra))
 out.append(dict(field=name,wire_bytes=len(b),tiles=rr))
print(json.dumps(out,indent=2))
