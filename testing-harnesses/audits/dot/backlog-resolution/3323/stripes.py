import pathlib,sys,hashlib,gzip,struct,json,time,numpy as np,zstandard as zz
p=pathlib.Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha256(b).hexdigest()=='346e55b948d973a97e58d2351dde16a484bd415d4595297633bb08f03db6a073';raw=gzip.decompress(b);assert struct.unpack('>IIII',raw[:16])==(2051,10000,28,28);allx=np.frombuffer(raw,dtype='u1',offset=16).reshape(10000,784);x=allx[:4096];q=allx[4096:4128];ids=np.arange(len(x));dim=x.shape[1];z=zz.ZstdCompressor(level=3,threads=0,write_checksum=True);d=zz.ZstdDecompressor();oracle=[]
for v in q:
 dist=np.sum((x.astype('i4')-v.astype('i4'))**2,axis=1,dtype='i8');order=np.lexsort((ids,dist))[:10];oracle.append([(int(dist[i]),int(i))for i in order])
orders={'natural':ids,'source-mean':np.lexsort((ids,np.sum(x,axis=1,dtype='i8')))};dimorders={'natural':np.arange(dim),'source-variance':np.lexsort((np.arange(dim),-x.astype('f8').var(axis=0)))}
# Actual serialized metadata charge: each tile contains a 32B digest plus
# dimensions/extents encoded as eight uint32 fields (fixed 64B). Row/dim maps
# are stored only when nonidentity. Track the full representation bytes.
def layout(order,dp,block,width):
 frames=[];meta=bytearray();body=0;verify=np.empty_like(x);tick=time.process_time()
 for i in range(0,len(x),block):
  ri=order[i:i+block];tiles=[]
  for j in range(0,dim,width):
   dj=dp[j:j+width];v=x[np.ix_(ri,dj)].tobytes();w=z.compress(v);sha=hashlib.sha256(v).digest();meta+=struct.pack('<8I',i,len(ri),j,len(dj),body,len(w),len(v),0)+sha;body+=len(w);tiles.append((dj,w,sha))
   got=d.decompress(w);assert hashlib.sha256(got).digest()==sha;verify[np.ix_(ri,dj)]=np.frombuffer(got,dtype='u1').reshape(len(ri),len(dj))
  frames.append((ri,tiles))
 assert np.array_equal(verify,x);maps=(order.astype('<u4').tobytes() if not np.array_equal(order,ids) else b'')+(dp.astype('<u2').tobytes() if not np.array_equal(dp,np.arange(dim)) else b'')
 return frames,len(meta)+len(maps),body,time.process_time()-tick
# Batch search in row-block tiles; read/decompress a later dimension stripe
# iff at least one query still has any candidate in the block. No hidden full
# row copy or reconstructed data used on this path. Exact nonnegative integer
# partial distance; threshold updated only between fully evaluated row blocks.
def search(frames,metadata,nq):
 best=[[]for _ in range(nq)];read=metadata;tiles_read=0;tiles_skip=0;evals=0;start=time.process_time()
 for ri,tiles in frames:
  partial=np.zeros((nq,len(ri)),dtype='i8');active=np.ones_like(partial,dtype=bool);threshold=np.array([v[-1][0]if len(v)==10 else np.iinfo('i8').max for v in best],dtype='i8')
  for dj,w,sha in tiles:
   if not active.any():tiles_skip+=1;continue
   read+=len(w);tiles_read+=1;body=d.decompress(w);assert hashlib.sha256(body).digest()==sha;v=np.frombuffer(body,dtype='u1').reshape(len(ri),len(dj)).astype('i4')
   for j in range(nq):
    ix=np.flatnonzero(active[j]);if0=ix.size
    if not if0:continue
    t=v[ix]-q[j,dj].astype('i4');partial[j,ix]+=np.sum(t*t,axis=1,dtype='i8');evals+=int(if0)*len(dj);active[j,ix]&=partial[j,ix]<=threshold[j]
  for j in range(nq):
   best[j]=sorted(best[j]+[(int(partial[j,k]),int(ri[k]))for k in np.flatnonzero(active[j])])[:10]
 assert best==oracle[:nq]
 return dict(nq=nq,read=read,tiles_read=tiles_read,tiles_skipped=tiles_skip,component_evals=evals,cpu=time.process_time()-start,exact=True)
result=[]
for ordername,order in orders.items():
 for dimname,dp in dimorders.items():
  for block in (16,32,64):
   for width in (64,128,196,784):
    if width==784 and dimname!='natural':continue
    frames,meta,body,build=layout(order,dp,block,width);out=[search(frames,meta,n)for n in (1,8,32)]
    result.append(dict(order=ordername,dimension_order=dimname,block=block,stripe=width,payload=body,metadata=meta,total=body+meta,build_cpu=build,queries=out));print(ordername,dimname,block,width,body+meta,[(v['nq'],v['read'],v['tiles_skipped'])for v in out],file=sys.stderr)
print(json.dumps(dict(source_sha=hashlib.sha256(b).hexdigest(),rows=len(x),dimension=dim,queries=len(q),raw_bytes=x.nbytes,codec='zstd3 with checksum',layouts=result),indent=2))
