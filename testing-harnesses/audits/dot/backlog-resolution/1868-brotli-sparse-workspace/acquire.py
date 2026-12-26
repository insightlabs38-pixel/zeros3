import ctypes as c,hashlib,json,pathlib,sys
root=pathlib.Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True)
lib=c.CDLL('libbrotlienc.so.1')
lib.BrotliEncoderVersion.restype=c.c_uint32
lib.BrotliEncoderMaxCompressedSize.argtypes=[c.c_size_t];lib.BrotliEncoderMaxCompressedSize.restype=c.c_size_t
lib.BrotliEncoderCompress.argtypes=[c.c_int,c.c_int,c.c_int,c.c_size_t,c.c_void_p,c.POINTER(c.c_size_t),c.c_void_p];lib.BrotliEncoderCompress.restype=c.c_int
src=pathlib.Path('/tmp/zs-base211/zeros3.go').read_bytes()
gzip=pathlib.Path('/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma3434/fixture/curl-8.24.0.tar.gz').read_bytes()
import gzip as gz
plain=gz.decompress(gzip)
cases=[('source32',src[600000:632768]),('tar32',plain[500000:532768]),('gzip32',gzip[80000:112768]),('repeat32',src[100000:104096]*8),('source64',src[600000:665536]),('source128',src[600000:731072])]
rows=[]
for name,body in cases:
 (root/(name+'.raw')).write_bytes(body)
 for q in (5,8,9):
  cap=c.c_size_t(lib.BrotliEncoderMaxCompressedSize(len(body)));out=c.create_string_buffer(cap.value)
  if not lib.BrotliEncoderCompress(q,22,0,len(body),body,c.byref(cap),out):raise RuntimeError('compress')
  p=out.raw[:cap.value];f=f'{name}-q{q}.br';(root/f).write_bytes(p)
  rows.append(dict(name=name,quality=q,lgwin=22,raw=len(body),packed=len(p),rawsha=hashlib.sha256(body).hexdigest(),packedsha=hashlib.sha256(p).hexdigest(),file=f))
print(json.dumps(dict(version=hex(lib.BrotliEncoderVersion()),rows=rows),indent=2))
