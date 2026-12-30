import pathlib,sys,json,hashlib,struct,io,numpy as np,scipy.sparse as sp,scipy.io as sio,collections
base=pathlib.Path(sys.argv[1]);res=[];sha=lambda b:hashlib.sha256(b).hexdigest()
for x in json.load(open('studies/3358/out/source.json')):
 f=x['files'][0];p=(base/f['file']).read_bytes();assert sha(p)==f['sha'];n,d,w=struct.unpack_from('<III',p);at=12;row=[];col=[];bits=[]
 for i in range(n):
  k=struct.unpack_from('<I',p,at)[0];at+=4
  for j in range(k):c=struct.unpack_from('<I',p,at)[0];at+=4;v=int.from_bytes(p[at:at+w],'little');at+=w;row.append(i);col.append(c);bits.append(v)
 assert at==len(p);dtype='<f'+str(w);uint='<u'+str(w);arr=np.asarray(bits,dtype=uint).view(dtype);a=sp.coo_matrix((arr,(row,col)),shape=(n,d));info=[]
 for precision in [None,7,9,17]:
  buf=io.BytesIO();sio.mmwrite(buf,a,field='real',symmetry='general',precision=precision);wire=buf.getvalue();b=sio.mmread(io.BytesIO(wire)).tocoo();assert b.shape==a.shape and np.array_equal(b.row,a.row) and np.array_equal(b.col,a.col)
  vals=b.data.astype(dtype).view(uint);diff=int(np.count_nonzero(vals!=np.asarray(bits,dtype=uint)));info.append(dict(precision=precision,wireBytes=len(wire),wireSHA=sha(wire),differentBits=diff,nnz=len(bits),firstLine=wire.splitlines()[0].decode()))
 res.append(dict(name=x['corpus']+'-'+x['mode'],width=w,rows=n,dim=d,nnz=len(bits),cases=info))
# Explicit finite +0/-0, subnormal, extremes, nonfinite values. This is a
# controlled representability study, not a claim every consumer accepts them.
controls=[]
for w,values in [(4,[0,0x80000000,1,0x80000001,0x7f7fffff,0xff7fffff,0x7f800000,0xff800000,0x7fc00042]),(8,[0,0x8000000000000000,1,0x8000000000000001,0x7fefffffffffffff,0xffefffffffffffff,0x7ff0000000000000,0xfff0000000000000,0x7ff8000000000042])]:
 u='<u'+str(w);f='<f'+str(w);a=sp.coo_matrix((np.array(values,dtype=u).view(f),(np.zeros(len(values),dtype=int),np.arange(len(values)))),shape=(1,len(values)))
 for precision in (None,9,17):
  try:
   buf=io.BytesIO();sio.mmwrite(buf,a,field='real',symmetry='general',precision=precision);wire=buf.getvalue();b=sio.mmread(io.BytesIO(wire)).tocoo();got=b.data.astype(f).view(u).tolist();controls.append(dict(width=w,precision=precision,original=[hex(v)for v in values],observed=[hex(v)for v in got],wire=wire.decode(),different=[i for i,(v,g) in enumerate(zip(values,got)) if v!=g]))
  except Exception as e:controls.append(dict(width=w,precision=precision,error=str(e)))
# Actual COO writer preserves explicit input coordinate ordering and
# duplicate physical values; CSR conversion separately sums duplicates.
r=np.array([2,0,2,1,0]);c=np.array([1,3,1,0,3]);v=np.array([1.25,2.5,-.25,0.0,-2.5],dtype='f8');a=sp.coo_matrix((v,(r,c)),shape=(4,5));buf=io.BytesIO();sio.mmwrite(buf,a,field='real',symmetry='general',precision=17);wire=buf.getvalue();b=sio.mmread(io.BytesIO(wire)).tocoo();assert np.array_equal(b.row,r) and np.array_equal(b.col,c)and np.array_equal(b.data,v);csr=b.tocsr();dups=dict(wire=wire.decode(),cooEntries=b.nnz,csrEntries=csr.nnz,csrData=csr.data.tolist(),csrIndices=csr.indices.tolist(),csrIndptr=csr.indptr.tolist())
print(json.dumps(dict(scipy=__import__('scipy').__version__,results=res,controls=controls,duplicates=dups),separators=(',',':')))
