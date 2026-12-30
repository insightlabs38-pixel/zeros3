import ctypes as C,pathlib,sys,json,hashlib,struct,math,numpy as np
ref=pathlib.Path('studies/4178/reference.py').read_text().split('result=[]\nfor p in sorted',1)[0];exec(ref)
lib.ffgcfd.argtypes=[P,I,L,L,L,C.POINTER(C.c_double),C.POINTER(C.c_char),C.POINTER(I),C.POINTER(I)]
root=pathlib.Path(sys.argv[1]);source={q.split()[1]:q.split()[0] for q in pathlib.Path('studies/4252/out/source.sha256').read_text().splitlines()};out=[]
for name,expected in source.items():
 p=root/name;b=p.read_bytes();assert sha(b)==expected
 h=parse(b);t=h[1];assert t['kind']=='BINTABLE';m={}
 for i in range(t['head'],t['data'],80):
  c=b[i:i+80];k=c[:8].decode().strip()
  if k=='END':break
  if c[8:10]!=b'= ':continue
  x=c[10:].decode().strip()
  if k.startswith(('TTYPE','TFORM')):m[k]=x.split("'",2)[1].strip()
  elif k=='TFIELDS' or k.startswith(('TSCAL','TZERO','TNULL')):m[k]=x.split('/',1)[0].strip()
 n=t['tableRows'];width=t['rowBytes'];assert width==100 and int(m['TFIELDS'])==20
 cols=[];at=0
 f=P();st=I();lib.ffopen(C.byref(f),str(p).encode(),0,C.byref(st));assert st.value==0;ty=I();lib.ffmahd(f,2,C.byref(ty),C.byref(st));assert st.value==0
 try:
  for i in range(1,21):
   typ=m['TFORM'+str(i)];dt={'D':'>f8','E':'>f4','J':'>i4'}[typ];w=np.dtype(dt).itemsize;assert not any(k+str(i) in m for k in ('TSCAL','TZERO','TNULL'))
   a=np.ndarray((n,),dtype=dt,buffer=b,offset=t['data']+at,strides=(width,));raw=a.tobytes()
   val=(C.c_double*n)();mask=(C.c_char*n)();anynul=I();st=I();lib.ffgcfd(f,i,1,1,n,val,mask,C.byref(anynul),C.byref(st));assert st.value==0,(name,i,st.value)
   actual=np.ctypeslib.as_array(val);missing=np.frombuffer(mask,dtype='u1')!=0
   null=np.isnan(a) if typ!='J' else np.zeros(n,dtype=bool);assert np.array_equal(null,missing),(name,i,int(np.count_nonzero(null!=missing)))
   expected=a.astype('float64');available=~missing
   rawBits=expected[available].view('u8');oracleBits=actual[available].view('u8');different=int(np.count_nonzero(rawBits!=oracleBits))
   assert different==0,(name,i,different)
   output=np.zeros((n,9),dtype=np.uint8);output[:,0]=null;safe=np.where(null,0.,expected).astype('>f8');output[:,1:]=safe.view('u1').reshape(n,8)
   rng=np.random.default_rng(4252+i);sel=set([0,n-1,n//2]+list(map(int,rng.integers(0,n,size=256))));nullIndices=np.flatnonzero(null);goodIndices=np.flatnonzero(available)
   for z in (nullIndices,goodIndices):
    if len(z):sel.update([int(z[0]),int(z[-1]),int(z[len(z)//2])])
   sel=sorted(sel)
   cols.append(dict(index=i-1,name=m['TTYPE'+str(i)],code=typ,width=w,offset=at,rows=n,nulls=int(np.count_nonzero(null)),wireSHA=sha(raw),oracleSHA=sha(output.tobytes()),finite=int(np.count_nonzero(available)),sampleRows=sel,sampleSHA=sha(output[sel].tobytes())))
   at+=w
  assert at==width
 finally:st=I();lib.ffclos(f,C.byref(st))
 out.append(dict(file=name,sha=source[name],size=len(b),rows=n,rowBytes=width,hdu=1,dataOffset=t['data'],columns=cols))
print(json.dumps(out,separators=(',',':')))
