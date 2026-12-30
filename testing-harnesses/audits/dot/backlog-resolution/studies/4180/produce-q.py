# Actual STIL table arrays re-encoded by independent CFITSIO Q descriptor producer.
import ctypes as C,struct,pathlib,sys,hashlib
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);source=root/'theap-gap.fits';b=source.read_bytes()
assert hashlib.sha256(b).hexdigest()==next(q.split()[0] for q in pathlib.Path('studies/4178/out/source.sha256').read_text().splitlines() if q.endswith('theap-gap.fits'))
lib=C.CDLL('libcfitsio.so.10');I=C.c_int;L=C.c_longlong;P=C.c_void_p;CP=C.c_char_p
lib.ffinit.argtypes=[C.POINTER(P),CP,C.POINTER(I)]
lib.ffcrim.argtypes=[P,I,I,C.POINTER(C.c_long),C.POINTER(I)]
lib.ffcrtb.argtypes=[P,I,L,I,C.POINTER(CP),C.POINTER(CP),C.POINTER(CP),CP,C.POINTER(I)]
lib.ffpcl.argtypes=[P,I,I,L,L,L,P,C.POINTER(I)]
lib.ffpdes.argtypes=[P,I,L,L,L,C.POINTER(I)]
lib.ffclos.argtypes=[P,C.POINTER(I)]
f=P();st=I()
def ok():assert st.value==0,st.value
lib.ffinit(C.byref(f),('!'+str(out)).encode(),C.byref(st));ok()
try:
 lib.ffcrim(f,8,0,None,C.byref(st));ok()
 names=(CP*2)(b'loop',b'arr');forms=(CP*2)(b'1J',b'1QJ');units=(CP*2)(b'',b'')
 lib.ffcrtb(f,2,500,2,names,forms,units,b'ACTUAL_Q',C.byref(st));ok()
 for i in range(500):
  val,n,o=struct.unpack_from('>iii',b,5760+i*12);assert n>=0 and o>=0 and o+4*n<=4984
  x=I(val);lib.ffpcl(f,31,1,i+1,1,1,C.cast(C.byref(x),P),C.byref(st));ok()
  if n:
   a=(I*n)(*struct.unpack_from('>'+str(n)+'i',b,5760+8640+o));lib.ffpcl(f,31,2,i+1,1,n,C.cast(a,P),C.byref(st));ok()
  else:lib.ffpdes(f,2,i+1,0,0,C.byref(st));ok()
finally:lib.ffclos(f,C.byref(st));ok()
print(hashlib.sha256(out.read_bytes()).hexdigest(),out.stat().st_size)
