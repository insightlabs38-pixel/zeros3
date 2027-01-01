import hashlib,json,pathlib,tarfile,struct,math
import numpy as np
base=pathlib.Path(__file__).resolve().parents[1];out=base/'5313/out'
with tarfile.open('/tmp/zs-siftsmall5313.tgz','r:gz') as z:
 def vec(name,typ):
  b=z.extractfile(name).read();d=struct.unpack('<i',b[:4])[0];a=np.frombuffer(b,dtype='<i4').reshape(-1,d+1);assert np.all(a[:,0]==d)
  return a[:,1:].copy().view(typ)
 sift=(vec('siftsmall_base.fvecs','<f4'),vec('siftsmall_query.fvecs','<f4'),vec('siftsmall_learn.fvecs','<f4'),vec('siftsmall_groundtruth.ivecs','<i4'))
ns={'__file__':str(base/'5308/drift.py')};exec(compile((base/'5308/drift.py').read_text().split('rows=[];manifest=[]',1)[0],str(base/'5308/drift.py'),'exec'),ns)
f=ns['fashion']();fashion=(np.concatenate([f['base'],f['stable']]),f['shift'][:100],f['mild'],None)
def encode(x,bits):
 lo=x.min(axis=0);hi=x.max(axis=0);levels=(1<<bits)-1;step=np.where(hi>lo,(hi-lo)/levels,1)
 code=np.clip(np.rint((x-lo)/step),0,levels).astype(np.uint16);v=lo+code.astype(np.float64)*step
 err=np.max(np.abs(x-v),axis=0)+np.maximum(1,np.max(np.abs(x),axis=0))*2e-12
 return v,err
def exact_top(d,k=10):return np.argsort(d,axis=1,kind='stable')[:,:k]
def family(name,data):
 X,Q,L,GT=data;X=X.astype(np.float64);Q=Q.astype(np.float64);L=L.astype(np.float64)
 mu=L.mean(axis=0);Lc=L-mu;C=Lc.T@Lc
 vals,U=np.linalg.eigh(C);U=U[:,::-1]
 x=X-mu;q=Q-mu
 # Full actual float64 independent exact distances.
 true=np.stack([np.sum((X-z)**2,axis=1) for z in Q]);truth=exact_top(true)
 if GT is not None:
  for i in range(len(Q)):
   expected=set(GT[i,:10]);got=set(truth[i]);assert expected==got or np.allclose(true[i,list(expected-got)],true[i,truth[i,-1]],rtol=0,atol=1e-7)
 rows=[];bounds={}
 for k in (4,8,16,32,64):
  if k>X.shape[1]:continue
  P=U[:,:k];G=P.T@P;lam=float(np.max(np.sum(np.abs(G),axis=1)))+1e-10
  Xp=x@P;Qp=q@P
  RX=x-Xp@P.T;RQ=q-Qp@P.T
  rn=np.linalg.norm(RX,axis=1);qn=np.linalg.norm(RQ,axis=1);rc,re=encode(rn[:,None],16);rc=rc[:,0];re=float(re[0])
  joint=max(1.0,1-lam+lam*lam)
  for bits in (4,8):
   c,e=encode(Xp,bits)
   # Conservative slack for this finite reference; no production outward proof.
   scale=np.maximum(1,np.max(np.abs(Xp),axis=0)+np.max(np.abs(Qp),axis=0))*2e-11
   proj=np.stack([np.sum(np.maximum(np.abs(c-z)-e-scale,0)**2,axis=1) for z in Qp])
   residual=np.stack([np.maximum(np.abs(rc-z)-re-max(1,np.max(rn),np.max(qn))*2e-11,0)**2 for z in qn])
   for add in (False,True):
    bound=np.maximum(0,(proj+residual)/joint if add else proj/max(1,lam))
    # Actual all-pair no false lower-bound claim, within arithmetic slack.
    assert np.all(bound<=true+1e-7), (name,k,bits,add,float(np.max(bound-true)))
    if add:bounds[k,bits]=bound
    candidates=[]
    for i in range(len(Q)):
     seed=np.argsort(bound[i],kind='stable')[:min(64,len(X))]
     t0=np.partition(true[i,seed],9)[9]
     chosen=np.flatnonzero(bound[i]<=t0)
     final=chosen[np.argsort(true[i,chosen],kind='stable')[:10]]
     assert np.array_equal(final,truth[i]),(name,k,bits,add,i)
     candidates.append(len(chosen))
    bytesPer=(k*bits+7)//8+(2 if add else 0)
    rows.append({'family':name,'dim':X.shape[1],'rows':len(X),'queries':len(Q),'axes':k,'bits':bits,'residual':add,'code_bytes':bytesPer,'median_candidates':float(np.median(candidates)),'p95_candidates':float(np.quantile(candidates,.95)),'mean_candidates':float(np.mean(candidates)),'mean_payload':len(X)*bytesPer+float(np.mean(candidates))*X.shape[1]*4,'max_over':float(np.max(bound-true))})
 for a,b in ((4,16),(8,32),(16,64)):
  first=bounds[a,4];second=bounds[b,8];cs=[];rs=[]
  for i in range(len(Q)):
   seed=np.argsort(first[i],kind='stable')[:64];t0=np.partition(true[i,seed],9)[9]
   cand=np.flatnonzero(first[i]<=t0);cs.append(len(cand))
   refined=cand[second[i,cand]<=t0];rs.append(len(refined))
   final=refined[np.argsort(true[i,refined],kind='stable')[:10]]
   assert np.array_equal(final,truth[i])
  code1=(a*4+7)//8+2;code2=b+2
  rows.append({'family':name,'kind':'cascade','axes_first':a,'axes_second':b,'code1':code1,'code2':code2,'mean_refine':float(np.mean(cs)),'mean_exact':float(np.mean(rs)),'payload':len(X)*code1+float(np.mean(cs))*code2+float(np.mean(rs))*X.shape[1]*4,'raw_payload':len(X)*X.shape[1]*4})
 print(name,'rows',len(X),'queries',len(Q),'dim',X.shape[1],'codes',len(rows),flush=True)
 for r in rows[-3:]:print(r,flush=True)
 return rows
rows=family('sift',sift)+family('fashion',fashion)
(out/'bounds.json').write_text(json.dumps(rows,indent=2)+'\n')
