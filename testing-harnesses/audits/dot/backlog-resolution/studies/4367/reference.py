"""Full-container equality and serialized scientific cross-codec carrier costs."""
import pathlib,sys,json,hashlib,struct,zlib,tempfile,ctypes as C,numpy as np
root=pathlib.Path(sys.argv[1]);derived=pathlib.Path(sys.argv[2]);sha=lambda b:hashlib.sha256(b).hexdigest()
# Independent source-proven encoder implementations.
s=pathlib.Path('studies/4363/reference.py').read_text();exec(s[:s.index('rows=[]\nfor f in meta:')])
s=pathlib.Path('studies/4365/reference.py').read_text();exec(s[s.index('def decode('):s.index('rows=[]\nfor idx')])
plio_encode=encode
# HCOMPRESS encode restored following the independent PLIO helper.
s=pathlib.Path('studies/4363/reference.py').read_text();exec(s[s.index('def encode(raw,scale'):s.index('def test(raw,z,row)')])
hencode=encode
hmeta=json.loads(pathlib.Path('studies/4271/out/result.json').read_text())
pmeta=json.loads(pathlib.Path('studies/4268/out/result.json').read_text())
recipes={f['file']:{t['row']:bytes.fromhex(t['recipe']) for t in f['tiles']} for f in json.loads(pathlib.Path('studies/4363/out/result.json').read_text())['rows']}
lib=C.CDLL('libcfitsio.so.10');I=C.c_int;P=C.c_void_p;LL=C.c_longlong
lib.ffopen.argtypes=[C.POINTER(P),C.c_char_p,I,C.POINTER(I)]
lib.ffmahd.argtypes=[P,I,C.POINTER(I),C.POINTER(I)]
lib.ffpscl.argtypes=[P,C.c_double,C.c_double,C.POINTER(I)]
lib.ffgpv.argtypes=[P,I,LL,LL,P,P,C.POINTER(I),C.POINTER(I)]
lib.ffclos.argtypes=[P,C.POINTER(I)]
def physical_decode(b,width,n):
 with tempfile.NamedTemporaryFile(suffix='.fits') as f:
  f.write(b);f.flush();h=P();st=I();typ=I();anynul=I()
  def ok():assert st.value==0,st.value
  try:
   lib.ffopen(C.byref(h),f.name.encode(),0,C.byref(st));ok();lib.ffmahd(h,2,C.byref(typ),C.byref(st));ok();lib.ffpscl(h,1.,0.,C.byref(st));ok()
   a=np.empty(n,dtype='=i'+str(width));lib.ffgpv(h,{1:12,2:21,4:31}[width],1,n,None,P(a.ctypes.data),C.byref(anynul),C.byref(st));ok()
   return a.astype('>i'+str(width)).tobytes()
  finally:
   if h.value:lib.ffclos(h,C.byref(st))
def pack(b):return struct.pack('>Q',len(b))+b
class Reader:
 def __init__(self,b):self.b=b;self.i=0
 def take(self):
  n=struct.unpack_from('>Q',self.b,self.i)[0];self.i+=8;b=self.b[self.i:self.i+n];self.i+=n;assert len(b)==n;return b
def partfile(f,wire,algo,shape,width):
 nx,ny=shape;tx,ty=f['tile'];gx=(nx+tx-1)//tx
 parts=[];pos=0
 for q in sorted(f['tiles'],key=lambda q:q['offset']):
  off=q['offset'];n=q['wireBytes'];assert pos<=off and sha(wire[off:off+n])==q['wireSHA']
  i=q['row'];x,y=i%gx*tx,i//gx*ty;dx,dy=min(tx,nx-x),min(ty,ny-y)
  rec=recipes[f['file']][i] if algo=='H' else b''
  parts.append((wire[pos:off],struct.pack('>IIII',x,y,dx,dy)+bytes.fromhex(q['wireSHA'])+rec));pos=off+n
 return pack(algo.encode())+pack(bytes.fromhex(sha(wire)))+pack(struct.pack('>Q',len(parts)))+b''.join(pack(a)+pack(b) for a,b in parts)+pack(wire[pos:])
def reconstruct(r,raw,shape,width):
 algo=r.take();digest=r.take();n=struct.unpack('>Q',r.take())[0];out=bytearray()
 a=np.frombuffer(raw,dtype='>i'+str(width)).reshape(shape[1],shape[0])
 for i in range(n):
  out.extend(r.take());meta=r.take();x,y,dx,dy=struct.unpack('>IIII',meta[:16]);tile=a[y:y+dy,x:x+dx]
  if algo==b'H':
   rec=meta[48:];depth=tuple(rec[1:4]);count=depth[0]+2*depth[1]+depth[2];m=[15 if rec[4+j//8]&(1<<(j%8)) else 0 for j in range(count)]
   z=hencode(tile.astype('=i8'),rec[0],depth,m)
  else:z=plio_encode(tile.ravel().tolist(),False)
  assert hashlib.sha256(z).digest()==meta[16:48]
  out.extend(z)
 out.extend(r.take());assert hashlib.sha256(out).digest()==digest
 return bytes(out)
rows=[]
for p in pmeta:
 h=next(h for h in hmeta if h['file']==p['file'].replace('PLIO_1','HCOMPRESS_1'))
 pfile=(derived/p['file']).read_bytes();hfile=(derived/h['file']).read_bytes()
 assert sha(pfile)==p['sourceSHA'] and sha(hfile)==h['sourceSHA']
 nx,ny=p['axes'];width=p['tiles'][0]['width'];shape=(nx,ny);raw=physical_decode(pfile,width,nx*ny)
 assert raw==physical_decode(hfile,width,nx*ny) and sha(raw)==p['rawSHA']
 pr=partfile(p,pfile,'P',shape,width);hr=partfile(h,hfile,'H',shape,width)
 # Uniform outer framing; all metadata and source digests retained. Names charged in each arm.
 head=pack(p['file'].encode())+pack(h['file'].encode())+pack(struct.pack('>IIB',nx,ny,width))+pack(bytes.fromhex(sha(raw)))
 bundles={'ordinary':head+pack(b'O')+pack(pfile)+pack(hfile),'raw':head+pack(b'R')+pack(raw)+pack(pr)+pack(hr),'plio':head+pack(b'P')+pack(pfile)+pack(hr),'hcomp':head+pack(b'H')+pack(hfile)+pack(pr)}
 costs={}
 for arm,b in bundles.items():
  enc=zlib.compress(b,9);r=Reader(zlib.decompress(enc));assert r.take().decode()==p['file'] and r.take().decode()==h['file'];assert r.take()==struct.pack('>IIB',nx,ny,width);expected=r.take();kind=r.take()
  if kind==b'O':outp,outh=r.take(),r.take()
  else:
   carrier=r.take();v=carrier if kind==b'R' else physical_decode(carrier,width,nx*ny);assert hashlib.sha256(v).digest()==expected
   if kind==b'R':outp=reconstruct(Reader(r.take()),v,shape,width);outh=reconstruct(Reader(r.take()),v,shape,width)
   elif kind==b'P':outp=carrier;outh=reconstruct(Reader(r.take()),v,shape,width)
   else:outh=carrier;outp=reconstruct(Reader(r.take()),v,shape,width)
  assert r.i==len(r.b) and outp==pfile and outh==hfile
  costs[arm]=dict(serialized=len(b),zlib=len(enc),sha=sha(enc))
 rows.append(dict(source=p['file'],raw=len(raw),physical=len(pfile)+len(hfile),costs=costs));print(p['file'],{k:v['zlib'] for k,v in costs.items()},file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'totals':{k:sum(r['costs'][k]['zlib'] for r in rows) for k in ('ordinary','raw','plio','hcomp')}},separators=(',',':')))
