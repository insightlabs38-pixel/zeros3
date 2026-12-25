"""Generate actual liblz4 v1.10.0 frames from existing local authentic source fixtures.
ABI reference https://raw.githubusercontent.com/lz4/lz4/v1.10.0/lib/lz4frame.h .
No source reconstruction/remote fetch; each original slice recorded by SHA.
"""
import ctypes as C, hashlib, pathlib, sys
w=pathlib.Path(sys.argv[1]); out=w/'lz4archive901-frames'
class Frame(C.Structure):
    _fields_=[('blockSizeID',C.c_int),('blockMode',C.c_int),('contentChecksumFlag',C.c_int),('frameType',C.c_int),('contentSize',C.c_ulonglong),('dictID',C.c_uint),('blockChecksumFlag',C.c_int)]
class Pref(C.Structure):
    _fields_=[('frameInfo',Frame),('compressionLevel',C.c_int),('autoFlush',C.c_uint),('favorDecSpeed',C.c_uint),('reserved',C.c_uint*3)]
l=C.CDLL('liblz4.so.1')
for name,args,ret in [('LZ4_versionString',[],C.c_char_p),('LZ4F_compressFrameBound',[C.c_size_t,C.POINTER(Pref)],C.c_size_t),('LZ4F_compressFrame',[C.c_void_p,C.c_size_t,C.c_void_p,C.c_size_t,C.POINTER(Pref)],C.c_size_t),('LZ4F_isError',[C.c_size_t],C.c_uint)]:
    f=getattr(l,name);f.argtypes=args;f.restype=ret
version=l.LZ4_versionString().decode();assert version=='1.10.0',version
print('liblz4',version,'ABI structure sizes',C.sizeof(Frame),C.sizeof(Pref))

sources={
'go':['wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt','wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt','wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt'],
'elf':['elf116-corpus/rg-14.1.1.elf','elf116-corpus/rg-15.0.0.elf','elf116-corpus/rg-15.1.0.elf']}
for family,files in sources.items():
    for i,f in enumerate(files):
        b=(w/f).read_bytes()
        p=Pref();p.frameInfo=Frame(4,1,1,0,len(b),0,1)
        maxn=l.LZ4F_compressFrameBound(len(b),C.byref(p));assert not l.LZ4F_isError(maxn)
        buf=C.create_string_buffer(maxn)
        n=l.LZ4F_compressFrame(buf,maxn,b,len(b),C.byref(p));assert not l.LZ4F_isError(n)
        data=buf.raw[:n];assert data[:4]==b'\x04\x22\x4d\x18' and data[4]&0x3c==0x3c
        name=f'{family}-{i}.lz4';(out/name).write_bytes(data)
        print(name,f,len(b),len(data),hashlib.sha256(b).hexdigest(),hashlib.sha256(data).hexdigest())
