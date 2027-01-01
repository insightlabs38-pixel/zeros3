"""Independent SciPy Matrix Market complex bit-boundary and integer controls."""
import io,json,hashlib,numpy as np,scipy,scipy.sparse as sp,scipy.io as sio
def sha(b):return hashlib.sha256(b).hexdigest()
for w,vals in [(4,[0,0x80000000,1,0x80000001,0x007fffff,0x00800000,0x7f7fffff,0xff7fffff,0x3f800000,0xbf800000,0x7f800000,0xff800000,0x7fc00001,0x7fc00002,0xffc00003]),(8,[0,0x8000000000000000,1,0x8000000000000001,0x000fffffffffffff,0x0010000000000000,0x7fefffffffffffff,0xffefffffffffffff,0x3ff0000000000000,0xbff0000000000000,0x7ff0000000000000,0xfff0000000000000,0x7ff8000000000001,0x7ff8000000000002,0xfff8000000000003])]:
 u=np.array([(a,b) for a in vals for b in vals],dtype='<u'+str(w));dtype='<c'+str(2*w);v=u.reshape(-1).view(dtype);N=len(v)
 # Distinct coordinates even for explicit zeros.
 m=sp.coo_matrix((v,(np.arange(N),np.zeros(N,dtype=int))),shape=(N,1))
 for precision in (9,17):
  b=io.BytesIO()
  try:
   sio.mmwrite(b,m,field='complex',symmetry='general',precision=precision);raw=b.getvalue()
   x=sio.mmread(io.BytesIO(raw)).tocoo();ix=np.argsort(x.row);got=x.data[ix].astype(dtype).view('<u'+str(w)).reshape(-1,2);assert np.array_equal(x.row[ix],np.arange(N))
   finite=np.isfinite(u.reshape(-1).view('<f'+str(w))).reshape(-1,2);nan=np.isnan(u.reshape(-1).view('<f'+str(w))).reshape(-1,2)
   mism=u!=got
   print(json.dumps(dict(width=w,precision=precision,pairs=N,finite_components=int(finite.sum()),finite_diff=int(np.sum(mism&finite)),nan_components=int(nan.sum()),nan_diff=int(np.sum(mism&nan)),all_diff=int(mism.sum()),wireSHA=sha(raw),producer=scipy.__version__),sort_keys=True))
  except Exception as exc:print(json.dumps(dict(width=w,precision=precision,error=type(exc).__name__+': '+str(exc))))
 # Exact Hermitian lower/upper pair controlled from finite values.
 for sign in (0,1):
  unit=np.array([vals[8],vals[0] if sign==0 else vals[1]],dtype='<u'+str(w)).view(dtype)[0]
  matrix=sp.coo_matrix((np.array([unit,np.conj(unit)],dtype=dtype),([1,0],[0,1])),shape=(2,2))
  b=io.BytesIO();sio.mmwrite(b,matrix,field='complex',symmetry='hermitian',precision=9 if w==4 else 17)
  raw=b.getvalue();m=sio.mmread(io.BytesIO(raw)).tocoo();ix=np.lexsort((m.col,m.row));got=m.data[ix].astype(dtype).view('<u'+str(w)).reshape(-1,2)
  expect=np.array([np.conj(unit),unit],dtype=dtype).view('<u'+str(w)).reshape(-1,2)
  print(json.dumps(dict(width=w,hermitian_zero=sign,exact=bool(np.array_equal(got,expect)),wire=raw.decode()),sort_keys=True))
