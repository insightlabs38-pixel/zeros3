import ctypes as C,pathlib,sys,hashlib,json,struct,random,collections
import numpy as np
# Use the same official CFITSIO whole-file public interface as 4188.
lib=C.CDLL('libcfitsio.so.10');I=C.c_int;L=C.c_long;LL=C.c_longlong;P=C.c_void_p;CP=C.c_char_p
lib.ffinit.argtypes=[C.POINTER(P),CP,C.POINTER(I)];lib.ffopen.argtypes=[C.POINTER(P),CP,I,C.POINTER(I)];lib.ffcrim.argtypes=[P,I,I,C.POINTER(L),C.POINTER(I)]
lib.ffppr.argtypes=[P,I,LL,LL,P,C.POINTER(I)];lib.ffclos.argtypes=[P,C.POINTER(I)];lib.ffmahd.argtypes=[P,I,C.POINTER(I),C.POINTER(I)]
lib.fits_set_compression_type.argtypes=[P,I,C.POINTER(I)];lib.fits_set_tile_dim.argtypes=[P,I,C.POINTER(L),C.POINTER(I)];lib.fits_img_compress.argtypes=[P,P,C.POINTER(I)];lib.ffpscl.argtypes=[P,C.c_double,C.c_double,C.POINTER(I)];lib.ffgpv.argtypes=[P,I,LL,LL,P,P,C.POINTER(I),C.POINTER(I)]
exec(pathlib.Path('studies/4178/reference.py').read_text().split('result=[]\nfor p in sorted',1)[0])
decode_src=pathlib.Path('studies/4268/reference.py').read_text();exec(decode_src[decode_src.index('def decode('):decode_src.index('for f in mf:')])
lib.ffpscl.argtypes=[P,C.c_double,C.c_double,C.POINTER(I)];lib.ffgpv.argtypes=[P,I,LL,LL,P,P,C.POINTER(I),C.POINTER(I)]
out=pathlib.Path(sys.argv[1]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest();rng=random.Random(4269)
cases=[('u8',1,128,16,[0,1,255,127,128,0,64,1]*256),
 ('i16',2,256,32,[0,1,32767,4096,4095,1,0,16384]*1024),
 ('max24',4,256,16,[0,1,0xffffff,0x100000,4096,4095,1,0]*512),
 ('long',4,4096,16,[1+(i%2) for i in range(65536)]),
 ('runs',4,4096,4,[0]*4096+[0xffffff]*4096+[0]*4095+[42]+[42]*4096)]
rows=[]
for name,w,nx,ny,v in cases:
 assert len(v)==nx*ny;arr=np.asarray(v,dtype='=u'+str(w));expected=arr.astype('>u'+str(w)).tobytes()
 st=I();src=P();dst=P();axes=(L*2)(nx,ny)
 def ok():assert st.value==0,(name,st.value)
 raw=out/(name+'-raw.fits');packed=out/(name+'-plio.fits')
 lib.ffinit(C.byref(src),('!'+str(raw)).encode(),C.byref(st));ok()
 lib.ffcrim(src,w*8,2,axes,C.byref(st));ok();lib.ffppr(src,{1:11,2:21,4:31}[w],1,len(arr),P(arr.ctypes.data),C.byref(st));ok();lib.ffclos(src,C.byref(st));ok()
 src=P();lib.ffopen(C.byref(src),str(raw).encode(),0,C.byref(st));ok()
 lib.ffinit(C.byref(dst),('!'+str(packed)).encode(),C.byref(st));ok();lib.fits_set_compression_type(dst,31,C.byref(st));ok();lib.fits_set_tile_dim(dst,2,axes,C.byref(st));ok();lib.fits_img_compress(src,dst,C.byref(st));ok();lib.ffclos(dst,C.byref(st));ok();lib.ffclos(src,C.byref(st));ok()
 b=packed.read_bytes();h=next(q for q in parse(b) if q['zimage']);assert h['tableRows']==1
 n,off=struct.unpack_from('>ii',b,h['data']);at=h['data']+h['heapOffset']+off;wire=b[at:at+2*n];pixels,ops=decode(wire,len(arr));assert pixels==v
 dst=P();lib.ffopen(C.byref(dst),str(packed).encode(),0,C.byref(st));ok();typ=I();lib.ffmahd(dst,2,C.byref(typ),C.byref(st));ok();lib.ffpscl(dst,1.,0.,C.byref(st));ok()
 got=np.empty_like(arr);anynul=I();lib.ffgpv(dst,{1:11,2:21,4:31}[w],1,len(arr),None,P(got.ctypes.data),C.byref(anynul),C.byref(st));ok();lib.ffclos(dst,C.byref(st));ok();assert np.array_equal(got,arr)
 hdr=struct.unpack('>7H',wire[:14]);rows.append(dict(file=packed.name,sourceSHA=sha(b),rawSourceFile=raw.name,rawSourceSHA=sha(raw.read_bytes()),count=len(arr),width=w,offset=at,wireBytes=len(wire),wireSHA=sha(wire),decodedSHA=sha(expected),opcounts=dict(sorted(ops.items())),header=list(hdr)))
print(json.dumps(rows,separators=(',',':')))
