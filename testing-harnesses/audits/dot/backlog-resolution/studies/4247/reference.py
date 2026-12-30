import ctypes as C,pathlib,sys,json,struct,math,hashlib
lib=C.CDLL('libcfitsio.so.10');I=C.c_int;L=C.c_longlong;P=C.c_void_p
lib.ffopen.argtypes=[C.POINTER(P),C.c_char_p,I,C.POINTER(I)];lib.ffmahd.argtypes=[P,I,C.POINTER(I),C.POINTER(I)];lib.ffclos.argtypes=[P,C.POINTER(I)]
lib.ffgcfd.argtypes=[P,I,L,L,L,C.POINTER(C.c_double),C.POINTER(C.c_char),C.POINTER(I),C.POINTER(I)]
lib.ffgcfujj.argtypes=[P,I,L,L,L,C.POINTER(C.c_ulonglong),C.POINTER(C.c_char),C.POINTER(I),C.POINTER(I)]
p=pathlib.Path(sys.argv[1]);raw=p.read_bytes();m=json.loads(pathlib.Path('studies/4247/out/result.json').read_text());assert hashlib.sha256(raw).hexdigest()==m['sha']
f=P();st=I();lib.ffopen(C.byref(f),str(p).encode(),0,C.byref(st));assert st.value==0
ty=I();lib.ffmahd(f,2,C.byref(ty),C.byref(st));assert st.value==0
types=['B','h','i','q','f','d','q','h','f'];n=m['rows'];out=[]
try:
 for j,code in enumerate(types):
  col=j+1;off=sum(struct.calcsize('>'+x) for x in types[:j]);w=struct.calcsize('>'+code)
  val=(C.c_double*n)();mask=(C.c_char*n)();anynul=I();st=I();lib.ffgcfd(f,col,1,1,n,val,mask,C.byref(anynul),C.byref(st))
  assert st.value==0,(col,st.value);rows=[]
  for i in range(n):
   rawval=raw[m['dataOffset']+i*m['rowBytes']+off:m['dataOffset']+i*m['rowBytes']+off+w];x=struct.unpack('>'+code,rawval)[0]
   scale=float(m['metadata'].get('TSCAL'+str(col),'1'));zero=float(m['metadata'].get('TZERO'+str(col),'0'));null=m['metadata'].get('TNULL'+str(col))
   specNull=(isinstance(x,int) and null is not None and x==int(null)) or (isinstance(x,float) and math.isnan(x))
   oracleNull=mask[i]!=b'\x00';expected=float(x)*scale+zero
   entry=dict(row=i,raw=rawval.hex(),specNull=specNull,oracleNull=oracleNull,declaredFloat=struct.pack('>d',expected).hex(),oracleFloat=None if oracleNull else struct.pack('>d',val[i]).hex())
   if col==7:entry['exactUnsigned']=str(x+(1<<63))
   rows.append(entry)
  if col==7:
   u=(C.c_ulonglong*n)();mask=(C.c_char*n)();anynul=I();st=I();lib.ffgcfujj(f,col,1,1,n,u,mask,C.byref(anynul),C.byref(st));assert st.value==0
   for i,q in enumerate(rows):assert mask[i]==b'\x00';q['oracleUnsigned']=str(u[i]);assert q['exactUnsigned']==q['oracleUnsigned']
  out.append(dict(column=col,type=code,scale=m['metadata'].get('TSCAL'+str(col),'1'),zero=m['metadata'].get('TZERO'+str(col),'0'),null=m['metadata'].get('TNULL'+str(col)),rows=rows))
finally:st=I();lib.ffclos(f,C.byref(st))
print(json.dumps(out,separators=(',',':')))
