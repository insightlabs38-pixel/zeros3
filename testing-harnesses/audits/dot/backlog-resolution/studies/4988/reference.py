"""Matrix Market pattern/integer/complex extension: actual SciPy producer and consumer.
Source-derived structural and value fixtures, not original complex datasets.
"""
import pathlib,sys,json,hashlib,struct,io,numpy as np,scipy,scipy.sparse as sp,scipy.io as sio
try:
 from threadpoolctl import threadpool_limits
 threadpool_limits(1)
except ImportError:pass
def sha(b):return hashlib.sha256(b).hexdigest()
def ordered(a):
 a=a.tocoo();ix=np.lexsort((a.col,a.row));return a.row[ix],a.col[ix],a.data[ix]
def samecoords(x,y):return np.array_equal(x[0],y[0]) and np.array_equal(x[1],y[1])
def wire(a,field,sym,precision=None):
 b=io.BytesIO();sio.mmwrite(b,a,field=field,symmetry=sym,precision=precision);raw=b.getvalue();m=sio.mmread(io.BytesIO(raw));return raw,m
for root,manifest,setname in [(pathlib.Path(sys.argv[1]),'studies/4942/out/source.json','small'),(pathlib.Path(sys.argv[2]),'studies/4946/out/source.json','wide')]:
 for a in json.load(open(manifest)):
  if a['mode']!='symmetric':continue
  if setname=='wide' and not (a['name'].startswith('kos-f32') or a['name'].startswith('nips-f64')):continue
  src=(root/a['file']).read_bytes();assert sha(src)==a['wireSHA']
  mat=sio.mmread(io.BytesIO(src)).tocoo();r,c,v=ordered(mat)
  width=a['width'];v=v.astype('<f'+str(width));bits=v.view('<u'+str(width))
  h=hashlib.sha256(b'ZeroS3 sparse float bits v1\0'+struct.pack('<QQQ',a['rows'],a['dim'],width))
  for rr,cc,b in zip(r,c,bits):h.update(struct.pack('<QQQ',int(rr),int(cc),int(b)))
  assert h.hexdigest()==a['sourceSHA']
  for sym in ('general','symmetric'):
   p=sp.coo_matrix((np.ones(len(r),dtype=np.int8),(r,c)),shape=mat.shape)
   raw,m=wire(p,'pattern',sym);got=ordered(m)
   assert samecoords((r,c,v),got) and np.all(got[2]==1)
   print(json.dumps(dict(sourceSet=setname,name=a['name'],field='pattern',sym=sym,entries=len(r),wire_bytes=len(raw),wireSHA=sha(raw),exact=True),sort_keys=True),flush=True)
  # Derive exact signed 64-bit values from real element bit patterns and
  # coordinates; intentionally exercise the >2^53 integer precision boundary.
  u=bits.astype('<u8');u^=(r.astype('<u8')*np.uint64(100000000000003)+c.astype('<u8')*np.uint64(10000000019))
  iv=u.view('<i8');im=sp.coo_matrix((iv,(r,c)),shape=mat.shape)
  raw,m=wire(im,'integer','general');got=ordered(m);assert samecoords((r,c,v),got) and np.array_equal(got[2],iv)
  fl=iv.astype('<f8');loss=sum(int(x)!=int(float(y)) for x,y in zip(iv,fl))
  print(json.dumps(dict(sourceSet=setname,name=a['name'],field='integer',sym='general',entries=len(r),wire_bytes=len(raw),wireSHA=sha(raw),float64_integer_loss=loss,exact=True),sort_keys=True),flush=True)
  # Exact lower components derived from actual real values, with independently
  # specified upper conjugation and mathematical-real diagonal.
  lower=r>=c;lr,lc,lv=r[lower],c[lower],v[lower]
  imag=np.roll(lv,1).copy();imag[lr==lc]=0
  off=lr!=lc
  rr=np.concatenate([lr,lc[off]]);cc=np.concatenate([lc,lr[off]])
  real=np.concatenate([lv,lv[off]])
  ii=np.concatenate([imag,-imag[off]])
  dtype='<c8' if width==4 else '<c16'
  z=np.empty(len(rr),dtype=dtype);z.real=real;z.imag=ii
  m=sp.coo_matrix((z,(rr,cc)),shape=mat.shape);expected=ordered(m)
  for sym in ('general','hermitian'):
   for precision in (9,17):
    raw,m2=wire(m,'complex',sym,precision);g=ordered(m2);assert samecoords(expected,g)
    old=expected[2].astype(dtype).view('<u'+str(width)).reshape(-1,2)
    new=g[2].astype(dtype).view('<u'+str(width)).reshape(-1,2)
    rr_diff=int(np.sum(old[:,0]!=new[:,0]));ii_diff=int(np.sum(old[:,1]!=new[:,1]))
    print(json.dumps(dict(sourceSet=setname,name=a['name'],field='complex',sym=sym,precision=precision,width=width,entries=len(rr),wire_bytes=len(raw),wireSHA=sha(raw),real_bits_diff=rr_diff,imag_bits_diff=ii_diff,exact=rr_diff==0 and ii_diff==0),sort_keys=True),flush=True)
# Boundary controls: explicit duplicate structure, pattern expansions and exact
# int64 endpoints, complex signed zero and NaN payload cannot be assumed preserved.
for field,data in [('pattern',np.array([0,1,1],dtype=np.int8)),('integer',np.array([-2**63,2**63-1,2**53+1],dtype=np.int64))]:
 a=sp.coo_matrix((data,([0,0,1],[0,0,1])),shape=(2,2));raw,m=wire(a,field,'general');x=ordered(m);print(json.dumps(dict(control=field,coo_entries=m.nnz,csr_entries=m.tocsr().nnz,values=[int(v) for v in x[2]],wire=raw.decode(),producer=scipy.__version__),sort_keys=True))
