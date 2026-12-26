import ctypes as c,pathlib,hashlib,json,sys,gzip
d=pathlib.Path(sys.argv[1]);d.mkdir(parents=True,exist_ok=True)
lib=c.CDLL('libbrotlienc.so.1')
lib.BrotliEncoderVersion.restype=c.c_uint32
lib.BrotliEncoderCreateInstance.argtypes=[c.c_void_p,c.c_void_p,c.c_void_p];lib.BrotliEncoderCreateInstance.restype=c.c_void_p
lib.BrotliEncoderDestroyInstance.argtypes=[c.c_void_p]
lib.BrotliEncoderSetParameter.argtypes=[c.c_void_p,c.c_int,c.c_uint32];lib.BrotliEncoderSetParameter.restype=c.c_int
lib.BrotliEncoderCompressStream.argtypes=[c.c_void_p,c.c_int,c.POINTER(c.c_size_t),c.POINTER(c.c_void_p),c.POINTER(c.c_size_t),c.POINTER(c.c_void_p),c.POINTER(c.c_size_t)];lib.BrotliEncoderCompressStream.restype=c.c_int
lib.BrotliEncoderHasMoreOutput.argtypes=[c.c_void_p];lib.BrotliEncoderHasMoreOutput.restype=c.c_int
lib.BrotliEncoderIsFinished.argtypes=[c.c_void_p];lib.BrotliEncoderIsFinished.restype=c.c_int
src=pathlib.Path('/tmp/zs-base211/zeros3.go').read_bytes()
p=pathlib.Path('/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma3434/fixture/curl-8.24.0.tar.gz').read_bytes()
tar=gzip.decompress(p)
cases=[
 ('negative-source-q4',src[400000:432768],4,22,19,[]),
 ('negative-source-q11',src[400000:432768],11,22,19,[]),
 ('negative-tar-q11',tar[234567:251000],11,19,18,[8000]),
 ('positive-q8',src[700000:732768],8,22,20,[7000,24000]),
 ('positive-q9',tar[300000:365535],9,17,17,[12000,50000]),
 ('positive-q5-gzip',p[123456:156224],5,22,20,[10000]),
 ('boundary64k',src[800000:865536],8,22,17,[24000]),
 ('wide128k',src[800000:931072],9,22,17,[65536]),
]
rows=[]
for name,body,q,win,block,flushes in cases:
 st=lib.BrotliEncoderCreateInstance(None,None,None);assert st
 try:
  for param,val in [(1,q),(2,win),(3,block),(5,len(body))]:assert lib.BrotliEncoderSetParameter(st,param,val)
  out=bytearray();pos=0
  for end,op in [(x,1) for x in flushes]+[(len(body),2)]:
   part=body[pos:end];buf=c.create_string_buffer(part);tin=c.c_size_t(len(part));pin=c.c_void_p(c.addressof(buf));total=c.c_size_t()
   while True:
    bout=c.create_string_buffer(65536);tout=c.c_size_t(len(bout));pout=c.c_void_p(c.addressof(bout))
    assert lib.BrotliEncoderCompressStream(st,op,c.byref(tin),c.byref(pin),c.byref(tout),c.byref(pout),c.byref(total))
    out+=bout.raw[:len(bout)-tout.value]
    if op==2 and lib.BrotliEncoderIsFinished(st):break
    if op==1 and tin.value==0 and not lib.BrotliEncoderHasMoreOutput(st):break
   pos=end
  (d/(name+'.raw')).write_bytes(body);(d/(name+'.br')).write_bytes(out)
  rows.append(dict(name=name,quality=q,lgwin=win,lgblock=block,flushes=flushes,rawsha=hashlib.sha256(body).hexdigest(),packedsha=hashlib.sha256(out).hexdigest(),rawlen=len(body),packedlen=len(out)))
 finally:lib.BrotliEncoderDestroyInstance(st)
print(json.dumps(dict(version=hex(lib.BrotliEncoderVersion()),rows=rows),indent=2))
