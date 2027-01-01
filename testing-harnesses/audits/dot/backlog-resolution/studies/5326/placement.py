import pathlib,tarfile,struct,json,collections,hashlib
import numpy as np
base=pathlib.Path(__file__).resolve().parents[1];out=base/'5326/out'
with tarfile.open('/tmp/zs-siftsmall5313.tgz','r:gz') as z:
 def vec(name):
  b=z.extractfile(name).read();d=struct.unpack('<i',b[:4])[0];a=np.frombuffer(b,dtype='<i4').reshape(-1,d+1);assert np.all(a[:,0]==d);return a[:,1:].copy().view('<f4')
 sift=(vec('siftsmall_base.fvecs'),vec('siftsmall_query.fvecs'),vec('siftsmall_learn.fvecs'))
import ast,gzip
ns={'np':np,'gzip':gzip,'struct':struct,'root':pathlib.Path('/tmp/zs-fashion5308')}
src=ast.parse((base/'5308/drift.py').read_text())
for fn in src.body:
 if isinstance(fn,ast.FunctionDef) and fn.name in ('fashion','assign'):
  exec(compile(ast.Module(body=[fn],type_ignores=[]),'frozen-5308-function','exec'),ns)
F=ns['fashion']();fashion=(np.concatenate([F['base'],F['stable']]),F['shift'][np.linspace(0,len(F['shift'])-1,100,dtype=int)],F['mild'])
def train(L,k):
 rng=np.random.default_rng(5326+k);c=L[rng.choice(len(L),k,replace=False)].copy()
 for _ in range(12):
  ids=ns['assign'](L,c);cnt=np.bincount(ids,minlength=k);s=np.zeros_like(c,dtype=np.float64);np.add.at(s,ids,L)
  for j in range(k):
   if cnt[j]:c[j]=s[j]/cnt[j]
 return c
def digest(x):return hashlib.sha256(np.ascontiguousarray(x).tobytes()).hexdigest()
def model(qpages,sizes,cap,win):
 cache=collections.OrderedDict();reads=bytes_read=runs=0;used=0
 for i in range(0,len(qpages),win):
  pages=np.unique(np.concatenate(qpages[i:i+win]))
  misses=[]
  for page in pages:
   page=int(page)
   if page in cache:cache.move_to_end(page);continue
   misses.append(page);reads+=1;sz=int(sizes[page]);bytes_read+=sz
   if sz<=cap:
    while used+sz>cap:
     _,evicted=cache.popitem(last=False);used-=evicted
    cache[page]=sz;used+=sz
  runs+=len(misses)-sum(a+1==b for a,b in zip(misses,misses[1:]))
 return reads,bytes_read,runs
results=[]; data=[]
for family,(X,Q,L) in [('sift',sift),('fashion',fashion)]:
 D=np.stack([np.sum((X.astype(np.float64)-q.astype(np.float64))**2,axis=1) for q in Q])
 truth=np.argsort(D,axis=1,kind='stable')[:,:10];c=train(L,256);ids=ns['assign'](X,c)
 qcd=np.stack([np.sum((c.astype(np.float64)-q)**2,axis=1) for q in Q])
 choice=np.argsort(qcd,axis=1,kind='stable');rowbytes=X.shape[1]*4
 orders={'input':np.arange(len(X)),'shuffled':np.random.default_rng(5326).permutation(len(X)),'cell-stable':np.argsort(ids,kind='stable')}
 data.append({'family':family,'x_sha':digest(X),'q_sha':digest(Q),'learn_sha':digest(L),'cell_sha':digest(ids)})
 for probes in (4,16):
  cand=[np.flatnonzero(np.isin(ids,choice[i,:probes])) for i in range(len(Q))]
  expected=[v[np.argsort(D[i,v],kind='stable')[:10]] for i,v in enumerate(cand)]
  recall=float(np.mean([len(set(t)&set(v))/10 for t,v in zip(truth,expected)]))
  for target in (4096,16384,65536):
   rows=max(1,target//rowbytes)
   for ordername,order in orders.items():
    inverse=np.empty(len(X),dtype=np.int64);inverse[order]=np.arange(len(X))
    pages=[np.unique(inverse[v]//rows) for v in cand]
    # Verify exact reconstructed candidate membership and ranking from page plan.
    for i,pp in enumerate(pages):
     physical=np.concatenate([order[p*rows:(p+1)*rows] for p in pp])
     selected=np.sort(physical[np.isin(physical,cand[i])])
     assert np.array_equal(selected,cand[i])
     assert np.array_equal(selected[np.argsort(D[i,selected],kind='stable')[:10]],expected[i])
    sizes=np.minimum(rows,len(X)-np.arange(0,len(X),rows))*rowbytes
    for cache in (0,256*1024,2*1024*1024):
     for width in (1,4,16):
      p,b,r=model(pages,sizes,cache,width)
      results.append({'family':family,'probes':probes,'target_page_bytes':target,'page_rows':rows,'order':ordername,'cache_bytes':cache,'window':width,'reads':p,'bytes':b,'runs':r,'recall_at10':recall,'candidate_bytes':sum(map(len,cand))*rowbytes,'total_vector_bytes':X.nbytes,'extra_row_mapping_bytes':0 if ordername=='input' else 4*len(X)})
   print(f'{family} {probes} {target} completed',flush=True)
(out/'place.json').write_text(json.dumps({'inputs':data,'arms':results},indent=2)+'\n')
