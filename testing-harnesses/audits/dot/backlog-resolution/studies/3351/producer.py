import pathlib,sys,gzip,hashlib,json,struct,io,numpy as np,scipy.sparse as sp,scipy.io as sio
from threadpoolctl import threadpool_limits
root=pathlib.Path(sys.argv[1]);dest=pathlib.Path(sys.argv[2]);dest.mkdir(exist_ok=True);m=json.load(open('studies/3350/out/source.json'));res=[]
def sha(x):return hashlib.sha256(x).hexdigest()
def semantic(mat):
 csr=mat.tocsr();csr.sum_duplicates();csr.eliminate_zeros();co=csr.tocoo();order=np.lexsort((co.row,co.col));h=hashlib.sha256();h.update(b'ZeroS3 sparse count values v1\x00');h.update(struct.pack('<QQ',*csr.shape))
 for i in order:h.update(struct.pack('<QQQ',int(co.col[i]),int(co.row[i]),int(co.data[i])))
 return h.hexdigest(),csr
def emit(name,mat,field,sym,expect):
 with threadpool_limits(limits=1):
  a=io.BytesIO();sio.mmwrite(a,mat,field=field,symmetry=sym);wire=a.getvalue();b=io.BytesIO();sio.mmwrite(b,mat,field=field,symmetry=sym);assert b.getvalue()==wire
 parsed=sio.mmread(io.BytesIO(wire));digest,canonical=semantic(parsed);assert digest==expect
 p=dest/(name+'.mtx.gz');z=gzip.compress(wire,compresslevel=6,mtime=0);p.write_bytes(z);lines=wire.splitlines();records=[l for l in lines[1:]if not l.startswith(b'%') and l.strip()];nr,nc,ne=map(int,records[0].split());assert len(records)==ne+1
 xy=[tuple(map(int,r.split()[:2]))for r in records[1:]];ordered=all((a[1],a[0])<=(b[1],b[0])for a,b in zip(xy,xy[1:]))
 res.append(dict(name=name,file=p.name,sha=sha(z),wire_sha=sha(wire),bytes=len(z),raw_bytes=len(wire),rows=nr,dimensions=nc,declared_entries=ne,canonical_nonzero=canonical.nnz,source_sha=digest,field=field,symmetry=sym,column_sorted=ordered,external_replay=True))
for o in m:
 src=(root/(o['corpus']+'.gz')).read_bytes();assert sha(src)==o['archive_sha'];lines=gzip.decompress(src).splitlines();D,W,N=map(int,lines[:3]);held=set(o['heldout']);mp={};j=0
 for i in range(D):
  if i not in held:mp[i]=j;j+=1
 rr=[];cc=[];vv=[]
 for l in lines[3:]:
  row,col,v=map(int,l.split());row-=1;col-=1
  if row in mp:rr.append(mp[row]);cc.append(col);vv.append(v)
 rr=np.array(rr,dtype='i8');cc=np.array(cc,dtype='i8');vv=np.array(vv,dtype='i8');base=sp.coo_matrix((vv,(rr,cc)),shape=(j,W));expected,csr=semantic(base);assert expected==o['source_sha'];emit(o['corpus']+'-original',base,'integer','general',expected)
 # Actual values, independently shuffled coordinates and controlled duplicate
 # splits/explicit zero records that preserve the exact mathematical counts.
 ix=np.flatnonzero(vv>=2)[:128];newv=vv.copy();newv[ix]-=1;nr=np.concatenate([rr,rr[ix],np.array([0,j-1])]);nc=np.concatenate([cc,cc[ix],np.array([0,W-1])]);nv=np.concatenate([newv,np.ones(len(ix),dtype='i8'),np.zeros(2,dtype='i8')]);p=np.random.default_rng(3351).permutation(len(nv));shuf=sp.coo_matrix((nv[p],(nr[p],nc[p])),shape=(j,W));emit(o['corpus']+'-shuffled-duplicates',shuf,'integer','general',expected)
 if o['corpus']=='kos':
  a=csr[:,:64].astype('i8');g=(a.T@a).tocoo();g.data[:]=1;g=sp.coo_matrix(g);expect,_=semantic(g);emit('kos-derived-symmetric-pattern',g,'pattern','symmetric',expect)
print(json.dumps(dict(scipy_version=__import__('scipy').__version__,receipts=res),indent=2))
