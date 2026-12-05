from pathlib import Path
import sys,ctypes as C,hashlib
plain,wire=map(Path,sys.argv[1:3])
L=C.CDLL('libsnappy.so.1')
L.snappy_uncompress.argtypes=[C.c_char_p,C.c_size_t,C.c_void_p,C.POINTER(C.c_size_t)]
L.snappy_uncompress.restype=C.c_int
for f in sorted(wire.glob('s2*.snappy')):
 expected=(plain/(f.stem.split('-')[-1]+'.body')).read_bytes()
 a=C.create_string_buffer(len(expected));n=C.c_size_t(len(expected));b=f.read_bytes()
 assert L.snappy_uncompress(b,len(b),a,C.byref(n))==0
 assert a.raw[:n.value]==expected
 print(f.name,len(b),n.value,hashlib.sha256(a.raw[:n.value]).hexdigest(),sep='\t')
