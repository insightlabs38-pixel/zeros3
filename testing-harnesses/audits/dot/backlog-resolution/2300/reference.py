"""Physical exact page reference, not a PageANN graph reproduction."""
from pathlib import Path
import hashlib,tarfile,sys,struct,tempfile,os,json,time
import numpy as np
sha=lambda b:hashlib.sha256(b).digest()
p=Path(sys.argv[1])
with tarfile.open(p) as t:
 def load(name,kind):
  raw=t.extractfile('siftsmall_'+name+'.'+kind+'vecs').read()
  d=struct.unpack_from('<I',raw)[0];assert len(raw)%(4*(d+1))==0
  i=np.frombuffer(raw,dtype='<u4').reshape(-1,d+1);assert np.all(i[:,0]==d)
  out=i[:,1:].copy()
  print(json.dumps({'member':name,'rows':len(out),'dimension':d,'sha':sha(raw).hex()}))
  return out.view('<f4') if kind=='f' else out
 base=load('base','f');queries=load('query','f');truth=load('groundtruth','i')
assert base.shape==(10000,128) and queries.shape==(100,128) and truth.shape==(100,100)
assert np.isfinite(base).all() and np.isfinite(queries).all()
base64=base.astype(np.float64);q64=queries.astype(np.float64)
true=[]
for q in q64:
 d=np.sum((base64-q)**2,axis=1)
 true.append(np.lexsort((np.arange(len(d)),d))[:10])
overlap=np.mean([len(set(a)&set(b[:10]))/10 for a,b in zip(true,truth)])
print(json.dumps({'official_vs_direct_exact_recall10':overlap,'archive_sha':sha(p.read_bytes()).hex()}))
assert overlap>=.99
# Recursive plane partition uses base vector data only, no query or truth data.
# Split until page capacity; no graph index or ANN algorithm claimed.
def partition(ids,cap):
 if len(ids)<=cap:return [ids]
 a=base64[ids];axis=int(np.argmax(a.var(axis=0)))
 ids=ids[np.lexsort((ids,a[:,axis]))]
 # balanced by page-size multiples to avoid unnecessary half-full pages
 pages=(len(ids)+cap-1)//cap
 split=min(len(ids)-1,(pages//2)*cap)
 return partition(ids[:split],cap)+partition(ids[split:],cap)
for page in [4096,16384,65536]:
 cap=(page-4)//(4+128*4)
 for layout in ['ordered','median-cluster']:
  ids=np.arange(len(base),dtype=np.int32)
  groups=[ids[i:i+cap] for i in range(0,len(ids),cap)] if layout=='ordered' else partition(ids,cap)
  assert sorted(int(i) for g in groups for i in g)==list(range(len(base)))
  starts=np.empty(len(base),dtype=np.int32);centroids=[];hashes=[]
  with tempfile.TemporaryFile(dir=sys.argv[2]) as f:
   for j,g in enumerate(groups):
    starts[g]=j
    centroids.append(base[g].mean(axis=0,dtype=np.float64).astype('<f4'))
    rows=np.empty((len(g),129),dtype='<u4');rows[:,0]=g;rows[:,1:]=base[g].view('<u4')
    data=struct.pack('<I',len(g))+rows.tobytes();data+=bytes(page-len(data))
    assert len(data)==page;f.write(data);hashes.append(sha(data))
   f.flush();os.fsync(f.fileno());centroids=np.array(centroids,dtype=np.float64)
   def fetch(j):
    data=os.pread(f.fileno(),page,int(j)*page)
    assert len(data)==page and sha(data)==hashes[j]
    n=struct.unpack_from('<I',data)[0];assert 0<n<=cap
    rows=np.frombuffer(data,dtype='<u4',offset=4,count=n*129).reshape(n,129)
    return rows[:,0],rows[:,1:].view('<f4')
   # Exact full original row order reconstructed from page bytes and stored IDs.
   reconstructed=np.empty_like(base);seen=[]
   for j in range(len(groups)):
    r,v=fetch(j);reconstructed[r]=v;seen.extend(r.tolist())
   assert sorted(seen)==list(range(len(base))) and reconstructed.tobytes()==base.tobytes()
   budgets=[x for x in [1,2,4,8,16,32,64] if x<=len(groups)]
   scores={k:[] for k in budgets};times={k:[] for k in budgets};oracle=[];order_checks=[]
   for qi,q in enumerate(q64):
    oracle.append(len(set(starts[true[qi]])))
    distance=np.sum((centroids-q)**2,axis=1);route=np.lexsort((np.arange(len(groups)),distance))
    gotids=[];gotdist=[];started=time.monotonic_ns()
    for count,j in enumerate(route[:max(budgets)],1):
     r,v=fetch(j);gotids.extend(r.tolist());gotdist.extend(np.sum((v.astype(np.float64)-q)**2,axis=1).tolist())
     if count in scores:
      order=np.lexsort((gotids,gotdist))[:10];answer={gotids[i] for i in order}
      scores[count].append(len(answer&set(true[qi]))/10);times[count].append(time.monotonic_ns()-started)
   print(json.dumps({'page':page,'layout':layout,'capacity':cap,'pages':len(groups),'physical_file':len(groups)*page,'route_bytes':len(groups)*(128*4+32+8),'exact_original_sha':sha(base.tobytes()).hex(),'oracle_exact_top10_pages_mean':float(np.mean(oracle)),'oracle_exact_top10_pages_p95':float(np.percentile(oracle,95)),'queries':len(queries),'metrics':{str(k):{'recall10_mean':float(np.mean(scores[k])),'verified_bytes':k*page,'local_wall_ns_mean':float(np.mean(times[k]))} for k in budgets}}))
