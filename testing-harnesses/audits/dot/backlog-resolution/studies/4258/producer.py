import ctypes as C,pathlib,sys,hashlib,json
p=pathlib.Path(sys.argv[1]);p.parent.mkdir(parents=True,exist_ok=True)
lib=C.CDLL('libcfitsio.so.10');I=C.c_int;L=C.c_longlong;P=C.c_void_p;CP=C.c_char_p
lib.ffinit.argtypes=[C.POINTER(P),CP,C.POINTER(I)];lib.ffcrim.argtypes=[P,I,I,C.POINTER(C.c_long),C.POINTER(I)];lib.ffcrtb.argtypes=[P,I,L,I,C.POINTER(CP),C.POINTER(CP),C.POINTER(CP),CP,C.POINTER(I)]
lib.ffpcl.argtypes=[P,I,I,L,L,L,P,C.POINTER(I)];lib.ffprec.argtypes=[P,CP,C.POINTER(I)];lib.ffclos.argtypes=[P,C.POINTER(I)]
f=P();st=I()
def ok():assert st.value==0,st.value
lib.ffinit(C.byref(f),('!'+str(p)).encode(),C.byref(st));ok()
try:
 lib.ffcrim(f,8,0,None,C.byref(st));ok()
 names=(CP*4)(b'DUPLICATE',b"DUPLICATE",b"O'Brien",b"unique");forms=(CP*4)(b'2J',b'6E',b'2D',b'0I');units=(CP*4)(b'count',b'W/m2',b"O'Brien / s",b'')
 lib.ffcrtb(f,2,2,4,names,forms,units,b'EXACT_SCHEMA',C.byref(st));ok()
 for card in ["TDIM2   = '(2,3)'", "TDIM3   = '(1,2)'","TDISP1  = 'I12'"]:
  lib.ffprec(f,card.ljust(80).encode(),C.byref(st));ok()
 a=(I*4)(1,2,3,4);lib.ffpcl(f,31,1,1,1,4,C.cast(a,P),C.byref(st));ok();b=(C.c_float*12)(*[x/4 for x in range(12)]);lib.ffpcl(f,42,2,1,1,12,C.cast(b,P),C.byref(st));ok();d=(C.c_double*4)(1.25,2.5,3.75,5.0);lib.ffpcl(f,82,3,1,1,4,C.cast(d,P),C.byref(st));ok()
finally:lib.ffclos(f,C.byref(st));ok()
b=p.read_bytes();print(json.dumps(dict(file=p.name,sha=hashlib.sha256(b).hexdigest(),bytes=len(b)),separators=(',',':')))
