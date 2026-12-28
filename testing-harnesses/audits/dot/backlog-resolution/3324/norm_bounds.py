import pathlib,sys,json,numpy as np,time,struct,hashlib
# Same exact source, layouts, oracle and compressor implementation as 3323.
s=pathlib.Path('studies/3323/stripes.py').read_text();exec(s[:s.index('result=[]')]);prior=json.load(open('studies/3323/out/result.json'))['layouts']
def ceilroot(v):
 # Products below2^53 in this actual UINT8 dimension. Convert estimate then
 # check/correct with integer arithmetic, so the bound is always conservative.
 k=np.sqrt(v.astype('f8')).astype('i8');k+=k*k<v;assert np.all(k*k>=v);assert np.all((k==0)|((k-1)*(k-1)<v));return k

def norm_frames(frames,dp,width,mode):
 records=[];total=0
 for ri,tiles in frames:
  v=x[np.ix_(ri,dp)].astype('i8');suffix=np.cumsum((v*v)[:,::-1],axis=1)[:,::-1];positions=np.arange(0,dim,width);a=suffix[:,positions].T
  if mode=='block':a=np.stack((a.min(axis=1),a.max(axis=1)),axis=1)
  raw=a.astype('<u4').tobytes();w=z.compress(raw);sha=hashlib.sha256(raw).digest();records.append((w,sha,a.shape));assert np.array_equal(np.frombuffer(d.decompress(w),dtype='<u4').reshape(a.shape),a);total+=len(w)+64
 return records,total

def bounded(frames,metadata,nq,dp,width,norms,mode):
 best=[[]for _ in range(nq)];read=metadata;tiles_read=tiles_skip=evals=0;nread=0;start=time.process_time();qq=q[:nq,dp].astype('i8');qs=np.cumsum((qq*qq)[:,::-1],axis=1)[:,::-1][:,np.arange(0,dim,width)]
 for (ri,tiles),(wire,nsha,shape) in zip(frames,norms):
  nb=d.decompress(wire);assert hashlib.sha256(nb).digest()==nsha;actual=np.frombuffer(nb,dtype='<u4').reshape(shape).astype('i8');read+=len(wire)+64;nread+=1
  partial=np.zeros((nq,len(ri)),dtype='i8');active=np.ones_like(partial,dtype=bool);threshold=np.array([v[-1][0]if len(v)==10 else np.iinfo('i8').max for v in best],dtype='i8')
  for k,(dj,w,sha) in enumerate(tiles):
   for j in range(nq):
    if not active[j].any():continue
    qm=qs[j,k]
    if mode=='row':v=actual[k];prod=qm*v;lb=np.maximum(0,qm+v-2*ceilroot(prod))
    else:
     lo,hi=actual[k];v=np.int64(min(hi,max(lo,qm)));lb=np.maximum(0,qm+v-2*ceilroot(np.array([qm*v],dtype='i8'))[0])
    active[j]&=partial[j]+lb<=threshold[j]
   if not active.any():tiles_skip+=1;continue
   read+=len(w);tiles_read+=1;body=d.decompress(w);assert hashlib.sha256(body).digest()==sha;v=np.frombuffer(body,dtype='u1').reshape(len(ri),len(dj)).astype('i4')
   for j in range(nq):
    ix=np.flatnonzero(active[j]);n=ix.size
    if not n:continue
    diff=v[ix]-q[j,dj].astype('i4');partial[j,ix]+=np.sum(diff*diff,axis=1,dtype='i8');evals+=int(n)*len(dj);active[j,ix]&=partial[j,ix]<=threshold[j]
  for j in range(nq):best[j]=sorted(best[j]+[(int(partial[j,k]),int(ri[k]))for k in np.flatnonzero(active[j])])[:10]
 assert best==oracle[:nq]
 return dict(nq=nq,read=read,norm_pages_read=nread,tiles_read=tiles_read,tiles_skipped=tiles_skip,component_evals=evals,cpu=time.process_time()-start,exact=True)
results=[]
for ordername,dimname,block,width in [('natural','source-variance',16,128),('natural','source-variance',16,196),('source-mean','natural',64,196),('natural','natural',32,128),('source-mean','natural',64,784),('natural','natural',64,784)]:
 order,dp=orders[ordername],dimorders[dimname];frames,meta,body,build=layout(order,dp,block,width);base=next(r for r in prior if (r['order'],r['dimension_order'],r['block'],r['stripe'])==(ordername,dimname,block,width));assert base['payload']==body and base['metadata']==meta
 for mode in ('block','row'):
  norms,extra=norm_frames(frames,dp,width,mode);qs=[bounded(frames,meta,n,dp,width,norms,mode)for n in (1,8,32)];res=dict(order=ordername,dimension_order=dimname,block=block,stripe=width,mode=mode,base_wire=body+meta,norm_wire=extra,total=body+meta+extra,base_queries=base['queries'],queries=qs);results.append(res);print(ordername,dimname,block,width,mode,extra,[(v['nq'],v['read'],v['tiles_skipped'])for v in qs],file=sys.stderr)
print(json.dumps(results,indent=2))
