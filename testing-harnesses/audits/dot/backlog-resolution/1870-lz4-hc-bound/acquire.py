import ctypes as c,pathlib,hashlib,json,sys,gzip
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True,parents=True)
l=c.CDLL('liblz4.so.1')
l.LZ4_versionNumber.restype=c.c_int
l.LZ4_compressBound.argtypes=[c.c_int];l.LZ4_compressBound.restype=c.c_int
l.LZ4_compress_HC.argtypes=[c.c_void_p,c.c_void_p,c.c_int,c.c_int,c.c_int];l.LZ4_compress_HC.restype=c.c_int
l.LZ4_createStreamHC.restype=c.c_void_p
l.LZ4_freeStreamHC.argtypes=[c.c_void_p];l.LZ4_freeStreamHC.restype=c.c_int
l.LZ4_resetStreamHC_fast.argtypes=[c.c_void_p,c.c_int]
l.LZ4_compress_HC_continue.argtypes=[c.c_void_p,c.c_void_p,c.c_void_p,c.c_int,c.c_int];l.LZ4_compress_HC_continue.restype=c.c_int
src=pathlib.Path('/tmp/zs-base211/zeros3.go').read_bytes()
p=pathlib.Path('/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma3434/fixture/curl-8.24.0.tar.gz').read_bytes()
tar=gzip.decompress(p)
cases=[('source',src[700000:765536]),('tar',tar[200000:265536]),('gzip',p[400000:465536]),('repetitive',(src[100000:104096]*16)),('tailfull',src[200000:232768]+src[200000:232768]),('linked',src[100000:165536]+src[100000:165536]+src[165536:231072])]
rows=[]
for name,b in cases:
 (root/(name+'.raw')).write_bytes(b)
 for level in (3,8,9,10,11,12):
  if name!='linked':
   cap=l.LZ4_compressBound(len(b));out=c.create_string_buffer(cap);n=l.LZ4_compress_HC(b,out,len(b),cap,level)
   if n<=0:raise RuntimeError('compress')
   fn=f'{name}-{level}.lz4';p=out.raw[:n];(root/fn).write_bytes(p)
   rows.append(dict(name=name,level=level,block=0,length=len(b),rawsha=hashlib.sha256(b).hexdigest(),packedsha=hashlib.sha256(p).hexdigest(),file=fn))
  else:
   buf=c.create_string_buffer(b);st=l.LZ4_createStreamHC()
   if not st:raise MemoryError()
   try:
    l.LZ4_resetStreamHC_fast(st,level)
    for k in range(3):
     cap=l.LZ4_compressBound(65536);out=c.create_string_buffer(cap);n=l.LZ4_compress_HC_continue(st,c.byref(buf,k*65536),out,65536,cap)
     if n<=0:raise RuntimeError('continue')
     fn=f'{name}-{level}-{k}.lz4';p=out.raw[:n];(root/fn).write_bytes(p)
     rows.append(dict(name=name,level=level,block=k,length=65536,rawsha=hashlib.sha256(b[k*65536:(k+1)*65536]).hexdigest(),packedsha=hashlib.sha256(p).hexdigest(),file=fn))
   finally:l.LZ4_freeStreamHC(st)
print(json.dumps(dict(libVersion=l.LZ4_versionNumber(),rows=rows),indent=2))
