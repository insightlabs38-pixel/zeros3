import ctypes as C, pathlib,sys,json,hashlib,struct
import numpy as np
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest();m=max(json.loads(pathlib.Path('studies/4252/out/result.json').read_text()),key=lambda x:x['rows']);b=(root/m['file']).read_bytes();assert sha(b)==m['sha']
n=m['rows'];raw=np.frombuffer(b[m['dataOffset']:m['dataOffset']+n*m['rowBytes']],dtype='u1').reshape(n,m['rowBytes'])
cs=[c for c in m['columns'] if c['code']=='E'][:2];assert len(cs)==2
# Treat actual original 4-byte field words as signed32 raw bit patterns;
# no floating-point calibration or scientific interpretation.
arrays=[]
for c in cs:
 z=raw[:,c['offset']:c['offset']+4].copy().tobytes();arrays.append(np.frombuffer(z,dtype='>i4').astype('=i4'))
lib=C.CDLL('libcfitsio.so.10');I=C.c_int;L=C.c_longlong;P=C.c_void_p;CP=C.c_char_p
lib.ffinit.argtypes=[C.POINTER(P),CP,C.POINTER(I)];lib.ffcrim.argtypes=[P,I,I,C.POINTER(C.c_long),C.POINTER(I)];lib.ffcrtb.argtypes=[P,I,L,I,C.POINTER(CP),C.POINTER(CP),C.POINTER(CP),CP,C.POINTER(I)];lib.ffpcl.argtypes=[P,I,I,L,L,L,P,C.POINTER(I)];lib.ffpdes.argtypes=[P,I,L,L,L,C.POINTER(I)];lib.ffclos.argtypes=[P,C.POINTER(I)]
name='1QJ-large.fits';f=P();st=I()
def ok():assert st.value==0,st.value
lib.ffinit(C.byref(f),('!'+str(out/name)).encode(),C.byref(st));ok();lib.ffcrim(f,8,0,None,C.byref(st));ok()
names=(CP*2)(b'row',b'arr');forms=(CP*2)(b'1J',b'1QJ');units=(CP*2)(b'',b'');lib.ffcrtb(f,2,500,2,names,forms,units,b'ACTUAL_LONG_VLA',C.byref(st));ok()
records=[]
for i in range(500):
 val=I(i);lib.ffpcl(f,31,1,i+1,1,1,C.cast(C.byref(val),P),C.byref(st));ok()
 a=arrays[i] if i<2 else arrays[0][i:i+i%5].copy()
 if len(a):lib.ffpcl(f,31,2,i+1,1,len(a),P(a.ctypes.data),C.byref(st));ok()
 else:lib.ffpdes(f,2,i+1,0,0,C.byref(st));ok()
 records.append(dict(row=i,count=len(a),sha=sha(a.astype('>i4').tobytes())))
lib.ffclos(f,C.byref(st));ok()
print(json.dumps([dict(file=name,sourceSHA=sha((out/name).read_bytes()),bytes=(out/name).stat().st_size,form='1QJ',origin=m['file'],originSHA=m['sha'],columns=[c['name'] for c in cs],arrays=records)],separators=(',',':')))
