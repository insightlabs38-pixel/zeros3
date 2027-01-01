import hashlib,io,json,pathlib,struct,sys
import numpy as np,scipy.io as sio,scipy.sparse as sp
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True)
def digest(a,w):
 c=a.tocoo();idx=np.lexsort((c.col,c.row));v=np.ascontiguousarray(c.data[idx],dtype='<c'+str(2*w)).view('<u'+str(w)).reshape(-1,2)
 h=hashlib.sha256(b'ZeroS3 sparse complex bits v1\0'+struct.pack('<QQQ',*c.shape,w))
 for r,col,(x,y) in zip(c.row[idx],c.col[idx],v):h.update(struct.pack('<QQQQ',int(r),int(col),int(x),int(y)))
 return h.hexdigest()

def sample(a,w):
 out=[]
 for row in sorted({(i*7919)%a.shape[0] for i in range(32)}):
  c=a[row:row+1];v=np.ascontiguousarray(c.data,dtype='<c'+str(2*w)).view('<u'+str(w)).reshape(-1,2)
  h=hashlib.sha256()
  for col,(x,y) in zip(c.indices,v):h.update(struct.pack('<QQQ',int(col),int(x),int(y)))
  out.append(dict(row=int(row),entries=len(v),sha=h.hexdigest()))
 return out
def record(name,a,w,raw,profile):
 (out/name).write_bytes(raw)
 print(json.dumps(dict(file=name,width=w,entries=int(a.nnz),rows=int(a.shape[0]),dimensions=int(a.shape[1]),sourceSHA=digest(a,w),wireSHA=hashlib.sha256(raw).hexdigest(),profile=profile,sample=sample(a,w)),sort_keys=True),flush=True)
for p in sorted(root.glob('*.source.mtx')):
 a=sio.mmread(io.BytesIO(p.read_bytes())).tocsr()
 for width in (4,8):
  for compression in (False,True):
   b=a.astype(np.complex64 if width==4 else np.complex128)
   name=f'{p.name}.{width}.{int(compression)}.npz';f=io.BytesIO();sp.save_npz(f,b,compressed=compression);raw=f.getvalue()
   got=sp.load_npz(io.BytesIO(raw));assert digest(got,width)==digest(b,width)
   record(name,b,width,raw,'scipy-deflated' if compression else 'scipy-stored')
# Explicit NumPy standard byte-order control derived from original scientific values.
a=sio.mmread(root/'qc324.source.mtx').tocsr()
f=io.BytesIO();np.savez_compressed(f,format=np.array(b'csr'),shape=np.array(a.shape,dtype='>i8'),indices=a.indices.astype('>i4'),indptr=a.indptr.astype('>i4'),data=a.data.astype('>c16'))
raw=f.getvalue()
with np.load(io.BytesIO(raw),allow_pickle=False) as q:
 assert np.array_equal(q['indices'],a.indices) and np.array_equal(q['indptr'],a.indptr)
 assert q['data'].astype('<c16').tobytes()==a.data.astype('<c16').tobytes()
record('numpy-big-endian.npz',a,8,raw,'numpy-explicit-endian-control')
# Exact binary nonfinite and signed zeros in actual SciPy CSR producer.
bits=np.array([0x8000000000000000,0,0x7ff8000000000042,0xfff0000000000000,0,0x7ff0000000000000],dtype='<u8')
a=sp.csr_array((bits.view('<c16'),np.array([0,2,1],dtype='<i4'),np.array([0,2,3],dtype='<i4')),shape=(2,3));f=io.BytesIO();sp.save_npz(f,a,compressed=True);raw=f.getvalue()
assert sp.load_npz(io.BytesIO(raw)).data.view('<u8').tobytes()==bits.tobytes()
record('binary-bits.npz',a,8,raw,'scipy-nonfinite-control')
for label,indices,ptr in [('duplicate',[0,0],[0,2]),('descending',[2,1],[0,2])]:
 a=sp.csr_array((np.array([1+2j,3+4j]),np.array(indices),np.array(ptr)),shape=(1,3));f=io.BytesIO();sp.save_npz(f,a);(out/(label+'.npz')).write_bytes(f.getvalue())
f=io.BytesIO();sp.save_npz(f,sp.csc_array(np.array([[1+2j]])));(out/'csc.npz').write_bytes(f.getvalue())
f=io.BytesIO();np.savez(f,format=np.array(b'csr'),shape=np.array([1,2]),indices=np.array([0]),indptr=np.array([0,2]),data=np.array([1+2j]));(out/'bad-pointer.npz').write_bytes(f.getvalue())
