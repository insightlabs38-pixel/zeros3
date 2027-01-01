"""Genuine SciPy NPZ sparse interoperability and selected row geometry."""
import ast,hashlib,io,json,pathlib,struct,sys,zipfile,collections
import numpy as np,scipy.io as sio,scipy.sparse as sp
class Meter(io.BytesIO):
 def __init__(self,b):super().__init__(b);self.read_bytes=0;self.calls=0
 def read(self,n=-1):p=super().read(n);self.read_bytes+=len(p);self.calls+=1;return p
def canonical(a):
 c=a.tocoo();idx=np.lexsort((c.col,c.row));v=np.ascontiguousarray(c.data[idx]);return c.row[idx].astype('<u8').tobytes(),c.col[idx].astype('<u8').tobytes(),v.astype(v.dtype.newbyteorder('<'),copy=False).tobytes(),a.shape,str(v.dtype)
def typed_sha(a):
 r,c,v,shape,dt=canonical(a);return hashlib.sha256(b'ZeroS3 scipy sparse exact v1\0'+struct.pack('<QQ',*shape)+dt.encode()+b'\0'+r+c+v).hexdigest()
def npy_header(f):
 first=f.read(8);assert first[:6]==b'\x93NUMPY';major=first[6]
 assert major in (1,2,3);nbytes=2 if major==1 else 4;n=int.from_bytes(f.read(nbytes),'little');assert 0<n<=65536
 d=ast.literal_eval(f.read(n).decode('latin1' if major<3 else 'utf8'));dt=np.dtype(d['descr']);assert not dt.hasobject and not d['fortran_order']
 return f.tell(),dt,d['shape']
def stored_member(b,info):
 a=info.header_offset;h=b[a:a+30];assert len(h)==30 and h[:4]==b'PK\x03\x04'
 n,e=struct.unpack_from('<HH',h,26);start=a+30+n+e;assert info.compress_type==zipfile.ZIP_STORED and info.compress_size==info.file_size
 f=io.BytesIO(b[start:start+info.file_size]);off,dt,shape=npy_header(f);assert len(shape)==1 and off+shape[0]*dt.itemsize==info.file_size
 return start+off,dt,shape[0],off
def selected(raw,a,compressed,rows):
 wanted=sorted(set(rows));wire=0;calls=0;body=0;headers=0
 with zipfile.ZipFile(io.BytesIO(raw)) as z:
  infos={k:z.getinfo(k+'.npy') for k in ('indices','indptr','data')}
  if not compressed:
   mapping={k:stored_member(raw,v) for k,v in infos.items()};headers=sum(x[3] for x in mapping.values())
   def read(k,start,n):
    nonlocal wire,calls,body
    off,dt,count,_=mapping[k];assert 0<=start<=start+n<=count;low=off+start*dt.itemsize;size=n*dt.itemsize
    b=raw[low:low+size];assert len(b)==size;wire+=size;calls+=1;body+=size;return np.frombuffer(b,dtype=dt)
   for row in wanted:
    lo,hi=map(int,read('indptr',row,2));ind=read('indices',lo,hi-lo);v=read('data',lo,hi-lo)
    q=a[row:row+1];assert np.array_equal(ind,q.indices) and v.tobytes()==q.data.tobytes()
  else:
   for row in wanted:
    meter=Meter(raw)
    with zipfile.ZipFile(meter) as zz:
     def read(k,start,n):
      nonlocal body
      with zz.open(k+'.npy') as f:
       off,dt,shape=npy_header(f);assert len(shape)==1 and 0<=start<=start+n<=shape[0];f.seek(off+start*dt.itemsize)
       b=f.read(n*dt.itemsize);assert len(b)==n*dt.itemsize;body+=len(b);return np.frombuffer(b,dtype=dt)
     lo,hi=map(int,read('indptr',row,2));ind=read('indices',lo,hi-lo);v=read('data',lo,hi-lo)
     q=a[row:row+1];assert np.array_equal(ind,q.indices) and v.tobytes()==q.data.tobytes()
    wire+=meter.read_bytes;calls+=meter.calls
 return dict(queries=len(wanted),read_bytes=wire,read_calls=calls,selected_array_bytes=body,stored_npy_header_bytes=headers)
for p in sorted(list(pathlib.Path(sys.argv[1]).glob('*.source.mtx'))+list(pathlib.Path(sys.argv[2]).glob('*.mtx'))):
 raw=p.read_bytes();field=raw.splitlines()[0].decode().lower().split()[3];m=sio.mmread(io.BytesIO(raw)).tocoo()
 if field=='pattern':m=sp.coo_array((np.ones(m.nnz,dtype=np.bool_),(m.row,m.col)),shape=m.shape)
 base=typed_sha(m)
 for mode in ('csr','csc','coo'):
  a=m.asformat(mode);assert typed_sha(a)==base
  for compressed in (False,True):
   f=io.BytesIO();sp.save_npz(f,a,compressed=compressed);rawNPZ=f.getvalue();b=sp.load_npz(io.BytesIO(rawNPZ));assert typed_sha(b)==base
   with zipfile.ZipFile(io.BytesIO(rawNPZ)) as z:
    assert z.testzip() is None
    sizes={i.filename:[i.file_size,i.compress_size] for i in z.infolist()}
   row=dict(name=p.name,source_field=field,npz_dtype=str(a.dtype),mode=mode,compressed=compressed,entries=a.nnz,shape=a.shape,wire_bytes=len(rawNPZ),members=sizes,typedSHA=base,wireSHA=hashlib.sha256(rawNPZ).hexdigest(),exact=True)
   if mode=='csr':row.update(selected(rawNPZ,a,compressed,[(i*7919)%a.shape[0] for i in range(32)]))
   print(json.dumps(row,sort_keys=True),flush=True)
# Exact bit and multiplicity controls. COO duplicate preservation is not CSR arithmetic equivalence.
bits=np.array([0x8000000000000000,0,0x7ff8000000000042,0xfff0000000000000,0,0x7ff0000000000000],dtype='<u8')
v=bits.view('<c16');a=sp.coo_array((v,([0,0,1],[0,0,1])),shape=(2,2))
f=io.BytesIO();sp.save_npz(f,a);b=sp.load_npz(io.BytesIO(f.getvalue()));assert np.ascontiguousarray(b.data).view('<u8').tobytes()==bits.tobytes() and b.nnz==3
c=a.tocsr();assert c.nnz==2
i=sp.coo_array((np.array([-(1<<63),(1<<63)-1],dtype='<i8'),([0,1],[1,0])),shape=(2,2));f=io.BytesIO();sp.save_npz(f,i);assert typed_sha(sp.load_npz(io.BytesIO(f.getvalue())))==typed_sha(i)
print(json.dumps(dict(kind='controlled',complex_nonfinite_bits=True,coo_duplicates=3,csr_coalesced=2,signed64_endpoints=True,exact=True),sort_keys=True))
