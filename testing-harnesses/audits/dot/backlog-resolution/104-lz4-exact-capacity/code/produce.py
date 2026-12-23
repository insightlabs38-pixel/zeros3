import ctypes as C, pathlib, hashlib, random, sys
p=pathlib.Path(sys.argv[1]); p.mkdir(exist_ok=True)
root=pathlib.Path(sys.argv[2])
lib=C.CDLL('liblz4.so.1')
for name,args,out in [('LZ4_versionString',[],C.c_char_p),('LZ4_compressBound',[C.c_int],C.c_int),('LZ4_compress_default',[C.c_void_p,C.c_void_p,C.c_int,C.c_int],C.c_int),('LZ4_compress_HC',[C.c_void_p,C.c_void_p,C.c_int,C.c_int,C.c_int],C.c_int)]:
    f=getattr(lib,name); f.argtypes=args;f.restype=out
print('liblz4',lib.LZ4_versionString().decode())
src=(root/'wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt').read_bytes()
logs=(root/'f49-measure/data/HDFS_2k.log').read_bytes()+(root/'f49-measure/hold-data/Linux_2k.log').read_bytes()
rng=random.Random(20427)
cases={'source64k':src[:65536],'source1m':src[:1<<20],'logs':logs,'repeating1m':b'x'*(1<<20),'periodic1m':(b'0123456789ABCDEF'*65536),'random64k':rng.randbytes(65536), 'longliteral':rng.randbytes(130000)+b'repeat'*20000}
for name,data in cases.items():
    (p/(name+'.plain')).write_bytes(data)
    for mode in ['fast','hc']:
        bound=lib.LZ4_compressBound(len(data)); buf=C.create_string_buffer(bound)
        n=lib.LZ4_compress_default(data,buf,len(data),bound) if mode=='fast' else lib.LZ4_compress_HC(data,buf,len(data),bound,12)
        assert n>0
        (p/(name+'-'+mode+'.lz4')).write_bytes(buf.raw[:n])
        print(name,mode,len(data),n,hashlib.sha256(data).hexdigest(),hashlib.sha256(buf.raw[:n]).hexdigest())
