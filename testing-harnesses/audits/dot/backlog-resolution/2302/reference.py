"""Route representation sensitivity on real exact vector pages; no native ANN."""
from pathlib import Path
import hashlib,tarfile,sys,struct,tempfile,os,json
import numpy as np
sha=lambda p:hashlib.sha256(p).digest()
p=Path(sys.argv[1]);assert sha(p.read_bytes()).hex()=='df5907f88abf25ea8a4ead853266f8405b27f43e64bc306be32dc5531d1e7a93'
with tarfile.open(p) as t:
 def load(name):
  raw=t.extractfile('siftsmall_'+name+'.fvecs').read();i=np.frombuffer(raw,dtype='<u4').reshape(-1,129);assert (i[:,0]==128).all()
  print(json.dumps({'member':name,'bytes':len(raw),'sha':sha(raw).hex()}))
  return i[:,1:].copy().view('<f4')
 base=load('base');queries=load('query');learn=load('learn')
assert base.shape==(10000,128) and len(queries)==100 and len(learn)==25000
# Neither official query nor deterministic second query subset enters routing
# construction. The latter is a separate source member, not a new data domain.
query_sets={'official':queries,'separate-learn-subset':learn[np.arange(100)*241+17]}
b64=base.astype(np.float64)
def partition(ids,cap):
 if len(ids)<=cap:return [ids]
 a=b64[ids];axis=int(np.argmax(a.var(axis=0)));ids=ids[np.lexsort((ids,a[:,axis]))]
 n=((len(ids)+cap-1)//cap//2)*cap
 return partition(ids[:n],cap)+partition(ids[n:],cap)
truth={}
for name,q in query_sets.items():
 truth[name]=[np.lexsort((np.arange(len(base)),np.sum((b64-x.astype(np.float64))**2,axis=1)))[:10] for x in q]
for page in [4096,16384,65536]:
 cap=(page-4)//516;groups=partition(np.arange(len(base),dtype=np.int32),cap)
 cent=np.array([base[g].mean(0,dtype=np.float64) for g in groups],dtype='<f4')
 lo=cent.min(0);hi=cent.max(0);scale=(hi-lo)/255;scale[scale==0]=1
 qcent=np.clip(np.rint((cent-lo)/scale),0,255).astype(np.uint8)
 # Exact immutable metadata byte accounting; the route's digest is additional
 # standard object identity. Decoded centroids only for the reference calculation.
 restored=qcent.astype(np.float32)*scale+lo
 meta32=cent.nbytes+len(groups)*40
 meta8=qcent.nbytes+lo.nbytes+scale.nbytes+len(groups)*40
 with tempfile.TemporaryFile(dir=sys.argv[2]) as f:
  hashes=[]
  for g in groups:
   r=np.empty((len(g),129),dtype='<u4');r[:,0]=g;r[:,1:]=base[g].view('<u4')
   data=struct.pack('<I',len(g))+r.tobytes();data+=bytes(page-len(data));f.write(data);hashes.append(sha(data))
  f.flush();os.fsync(f.fileno())
  def fetch(j):
   data=os.pread(f.fileno(),page,int(j)*page);assert len(data)==page and sha(data)==hashes[j]
   n=struct.unpack_from('<I',data)[0];assert 0<n<=cap
   r=np.frombuffer(data,dtype='<u4',offset=4,count=n*129).reshape(n,129)
   ids=r[:,0];v=r[:,1:].view('<f4');assert v.tobytes()==base[ids].tobytes()
   return ids,v
  for name,qs in query_sets.items():
   budgets=[k for k in (8,16,32,64) if k<=len(groups)]
   metrics={k:{'full':[],'q8':[],'page_overlap':[]} for k in budgets}
   for qi,q in enumerate(qs):
    q=q.astype(np.float64);exact=set(truth[name][qi])
    routes=[]
    for c in (cent,restored):routes.append(np.lexsort((np.arange(len(groups)),np.sum((c.astype(np.float64)-q)**2,axis=1))))
    for arm,route in zip(('full','q8'),routes):
     ids=[];dist=[]
     for n,j in enumerate(route[:max(budgets)],1):
      r,v=fetch(j);ids.extend(r.tolist());dist.extend(np.sum((v.astype(np.float64)-q)**2,axis=1).tolist())
      if n in metrics:
       top=np.lexsort((ids,dist))[:10];metrics[n][arm].append(len({ids[i] for i in top}&exact)/10)
    for k in budgets:metrics[k]['page_overlap'].append(len(set(routes[0][:k])&set(routes[1][:k]))/k)
   print(json.dumps({'page':page,'query_set':name,'queries':len(qs),'pages':len(groups),'float32_route_wire_bytes':meta32,'uint8_route_wire_bytes':meta8,'max_error':float(np.max(np.abs(restored-cent))),'metrics':{k:{a:float(np.mean(x)) for a,x in v.items()} for k,v in metrics.items()}}))
