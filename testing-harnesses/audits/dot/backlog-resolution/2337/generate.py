"""Source-derived fixed vector pages and independent exact selected-page query answers."""
from pathlib import Path
import hashlib,tarfile,sys,struct,json
import numpy as np
sha=lambda b:hashlib.sha256(b).hexdigest()
a=Path(sys.argv[1]);out=Path(sys.argv[2]);out.mkdir(exist_ok=True)
assert sha(a.read_bytes())=='df5907f88abf25ea8a4ead853266f8405b27f43e64bc306be32dc5531d1e7a93'
with tarfile.open(a) as t:
 def load(name,typ):
  v=t.extractfile('siftsmall_'+name+'.'+typ+'vecs').read();d=struct.unpack_from('<I',v)[0];i=np.frombuffer(v,dtype='<u4').reshape(-1,d+1);assert np.all(i[:,0]==d)
  return i[:,1:].copy()
 base=load('base','f').view('<f4');q=load('query','f').view('<f4');truth=load('groundtruth','i')
assert base.shape==(10000,128) and q.shape==(100,128)
b=base.astype(np.float64);page=16384;cap=(page-4)//516
def partition(ids):
 if len(ids)<=cap:return [ids]
 x=b[ids];axis=int(np.argmax(x.var(axis=0)));ids=ids[np.lexsort((ids,x[:,axis]))]
 k=((len(ids)+cap-1)//cap//2)*cap
 return partition(ids[:k])+partition(ids[k:])
(out/'base.bin').write_bytes(base.tobytes())
qids=list(range(0,100,4));qs=q[qids].copy()
(out/'queries.bin').write_bytes(qs.tobytes())
doc={'page':page,'base_sha':sha(base.tobytes()),'query_sha':sha(qs.tobytes()),'queries':qids,'layouts':[]}
for name in ('ordered','cluster'):
 ids=np.arange(len(b),dtype=np.int32)
 groups=[ids[i:i+cap] for i in range(0,len(ids),cap)] if name=='ordered' else partition(ids)
 cent=np.array([base[g].mean(0,dtype=np.float64) for g in groups],dtype='<f4').astype(np.float64)
 pages=[]
 for g in groups:
  r=np.empty((len(g),129),dtype='<u4');r[:,0]=g;r[:,1:]=base[g].view('<u4')
  raw=struct.pack('<I',len(g))+r.tobytes();pages.append(raw+bytes(page-len(raw)))
 raw=b''.join(pages);(out/(name+'.bin')).write_bytes(raw)
 layout={'name':name,'sha':sha(raw),'page_sha':[sha(p) for p in pages],'results':[]}
 for i,qq in zip(qids,qs.astype(np.float64)):
  d=np.sum((b-qq)**2,axis=1);alltop=np.lexsort((np.arange(len(b)),d))[:10]
  assert set(alltop)==set(truth[i,:10])
  route=np.lexsort((np.arange(len(groups)),np.sum((cent-qq)**2,axis=1)))[:32]
  top={}
  for k in (8,16,32):
   selected=np.concatenate([groups[j] for j in route[:k]])
   order=np.lexsort((selected,d[selected]))[:10]
   top[str(k)]=selected[order].tolist()
  layout['results'].append({'route':route.tolist(),'top':top,'truth':alltop.tolist()})
 doc['layouts'].append(layout)
(out/'manifest.json').write_text(json.dumps(doc,indent=1)+'\n')
print('manifest',sha((out/'manifest.json').read_bytes()),'layouts',[(x['name'],x['sha'],len(x['page_sha'])) for x in doc['layouts']])
