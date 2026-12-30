import ctypes as C,struct,pathlib,sys,hashlib,json
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);source=root/'theap-gap.fits';b=source.read_bytes()
sha=lambda x:hashlib.sha256(x).hexdigest();assert sha(b)==next(q.split()[0] for q in pathlib.Path('studies/4178/out/source.sha256').read_text().splitlines() if q.endswith('theap-gap.fits'))
lib=C.CDLL('libcfitsio.so.10');I=C.c_int;L=C.c_longlong;P=C.c_void_p;CP=C.c_char_p
lib.ffinit.argtypes=[C.POINTER(P),CP,C.POINTER(I)];lib.ffcrim.argtypes=[P,I,I,C.POINTER(C.c_long),C.POINTER(I)];lib.ffcrtb.argtypes=[P,I,L,I,C.POINTER(CP),C.POINTER(CP),C.POINTER(CP),CP,C.POINTER(I)];lib.ffpcl.argtypes=[P,I,I,L,L,L,P,C.POINTER(I)];lib.ffpdes.argtypes=[P,I,L,L,L,C.POINTER(I)];lib.ffclos.argtypes=[P,C.POINTER(I)]
rows=[]
for form in ('1PJ','1QJ'):
 name=form+'-mixed.fits';f=P();st=I()
 def ok():assert st.value==0,(name,st.value)
 lib.ffinit(C.byref(f),('!'+str(out/name)).encode(),C.byref(st));ok();lib.ffcrim(f,8,0,None,C.byref(st));ok()
 names=(CP*2)(b'loop',b'arr');forms=(CP*2)(b'1J',form.encode());units=(CP*2)(b'',b'')
 lib.ffcrtb(f,2,500,2,names,forms,units,b'ACTUAL_MIXED',C.byref(st));ok();arrays=[]
 for i in range(500):
  val,n,o=struct.unpack_from('>iii',b,5760+i*12);assert n>=0 and o>=0 and o+4*n<=4984
  x=I(val);lib.ffpcl(f,31,1,i+1,1,1,C.cast(C.byref(x),P),C.byref(st));ok()
  if n:
   values=list(struct.unpack_from('>'+str(n)+'i',b,5760+8640+o))*[1,64,128,1][i%4];a=(I*len(values))(*values);lib.ffpcl(f,31,2,i+1,1,len(values),C.cast(a,P),C.byref(st));ok()
  else:values=[];lib.ffpdes(f,2,i+1,0,0,C.byref(st));ok()
  arrays.append(dict(row=i,count=len(values),sha=sha(b''.join(struct.pack('>i',v) for v in values))))
 lib.ffclos(f,C.byref(st));ok()
 rows.append(dict(file=name,sourceSHA=sha((out/name).read_bytes()),bytes=(out/name).stat().st_size,form=form,arrays=arrays))
print(json.dumps(rows,separators=(',',':')))
