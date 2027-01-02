import collections, gzip, hashlib, heapq, json, pathlib, tarfile
import numpy as np
base=pathlib.Path(__file__).resolve().parents[1]
out=base/'5478/out'
p=pathlib.Path('/tmp/zs-siftsmall5313.tgz')
assert hashlib.sha256(p.read_bytes()).hexdigest()=='df5907f88abf25ea8a4ead853266f8405b27f43e64bc306be32dc5531d1e7a93'
with tarfile.open(p,'r:gz') as z:
 def vec(name):
  b=z.extractfile('siftsmall_'+name+'.fvecs').read()
  a=np.frombuffer(b,dtype='<i4').reshape(-1,129)
  assert np.all(a[:,0]==128)
  v=a[:,1:].copy().view('<f4')
  assert np.all(np.isfinite(v)) and np.all(v==v.astype(np.int32))
  return v.astype(np.int32)
 X=vec('base')[:4096];Q=vec('query');L=vec('learn')
raw=gzip.decompress((base/'5345/out/native-graphs.json.gz').read_bytes())
assert hashlib.sha256(raw).hexdigest()=='d8e33d1027829aac24093d5136b7a66494b67d6c85ad2b781462673332685256'
g=next(x for x in json.loads(raw) if x['Name']=='full')
assert g['Nodes']==len(X)==4096 and g['Links']==69458
assert hashlib.sha256(X.astype('<f4').tobytes()).hexdigest()==json.load(open(base/'5345/out/plan.json'))['source_sha']
assert hashlib.sha256(Q.astype('<f4').tobytes()).hexdigest()==json.load(open(base/'5345/out/plan.json'))['query_sha']
n=len(X);edges=[g['Edges'][str(i)] for i in range(n)]
assert sum(map(len,edges))==69458 and all(0<=w<n for l in edges for w in l)
entries=list(g['Entries']);assert len(set(entries))==len(entries)
rng=np.random.default_rng(5478);split=rng.permutation(len(L))[:240];train=L[split[:128]];valid=L[split[128:192]];held=L[split[192:]]
assert not set(split[:128])&set(split[128:]);assert not set(split[:192])&set(split[192:])
def trace(queries,steps):
 traces=[];recall=[];dig=hashlib.sha256()
 for q in queries:
  d=np.sum((X-q)**2,axis=1,dtype=np.int64)
  seen=set(entries);h=[(int(d[v]),v) for v in entries];heapq.heapify(h);visit=[];discover=[]
  for _ in range(steps):
   if not h:break
   _,v=heapq.heappop(h);visit.append(v)
   for w in edges[v]:
    if w not in seen: seen.add(w);discover.append(w);heapq.heappush(h,(int(d[w]),w))
  found=sorted(seen,key=lambda v:(d[v],v))[:10];exact=np.argsort(d,kind='stable')[:10];recall.append(len(set(found)&set(exact))/10)
  dig.update(np.asarray(found+visit+discover,dtype='<u4').tobytes());traces.append((discover,visit))
 return traces,float(np.mean(recall)),dig.hexdigest()
def spatial(ids):
 if len(ids)<=64:return list(ids)
 a=X[ids];dim=int(np.argmax(a.var(axis=0)));ids=ids[np.lexsort((ids,a[:,dim]))];m=len(ids)//2
 return spatial(ids[:m])+spatial(ids[m:])
def pages(order):
 assert len(order)==n and len(set(order))==n
 m=np.empty(n,dtype=np.int32);m[order]=np.arange(n)//64
 assert np.all(np.bincount(m)==64)
 return m
def learn(ts,kind,hot):
 seq=[t[kind] for t in ts];counts=np.bincount([v for t in seq for v in t],minlength=n)
 W=np.zeros((n,len(seq)),dtype=np.float32)
 for i,s in enumerate(seq):W[list(set(s)),i]=1
 W[list(hot)]=0
 remain=np.ones(n,dtype=bool);order=[];priority=np.argsort(-counts,kind='stable')
 for _ in range(n//64):
  # Greedy disjoint fixed-slot pages, prioritize frequent residual records.
  seed=next(int(i) for i in priority if remain[i] and i not in hot) if any(remain[i] and i not in hot for i in priority) else int(np.flatnonzero(remain)[0])
  group=[seed];remain[seed]=False;coverage=W[seed].copy()
  for _ in range(63):
   # Favor overlap with scopes already intersecting the page (min incremental connectivity).
   score=W@coverage
   score[~remain]=-np.inf
   v=int(np.argmax(score));group.append(v);remain[v]=False;coverage=np.maximum(coverage,W[v])
  order.extend(group)
 return pages(order)
def score(ts,maps,hot,budget):
 # Separate vertex/link cache, capacity in logical slots (not equal device bytes across regions).
 cache=[collections.OrderedDict(),collections.OrderedDict()];miss=[0,0];unique=[0,0];access=[0,0]
 for t in ts:
  for kind,seq in enumerate(t):
   pageset=set()
   cap=max(0,(budget-len(hot[kind]))//64)
   for v in seq:
    access[kind]+=1
    if v in hot[kind]:continue
    pg=int(maps[kind][v]);pageset.add(pg)
    if pg in cache[kind]:cache[kind].move_to_end(pg);continue
    miss[kind]+=1
    if cap:
     cache[kind][pg]=None
     if len(cache[kind])>cap:cache[kind].popitem(last=False)
   unique[kind]+=len(pageset)
 return {'miss':miss,'unique_per_query':unique,'access':access}
rows=[];summary=[]
for steps in (32,64,128):
 tr,trainrec,trainid=trace(train,steps);va,valrec,validid=trace(valid,steps);ho,heldrec,heldid=trace(held,steps);te,testrec,testid=trace(Q,steps)
 ids=pages(list(range(n)));sp=pages(spatial(np.arange(n)))
 counts=[np.bincount([v for t in tr for v in t[k]],minlength=n) for k in range(2)]
 rank=[np.argsort(-c,kind='stable') for c in counts];freq=[pages(r.tolist()) for r in rank]
 blind=[learn(tr,k,set()) for k in range(2)]
 for budget in (256,1024,2048):
  options=[]
  for share in (0,.25,.5):
   hot=[set(map(int,r[:int(budget*share)])) for r in rank]
   aware=blind if share==0 else [learn(tr,k,hot[k]) for k in range(2)]
   for name,maps in [('id',[ids,ids]),('spatial',[sp,sp]),('frequency',freq),('coaccess',blind),('residual',aware)]:
    val=score(va,maps,hot,budget)
    record={'steps':steps,'budget_slots_each_region':budget,'hot_share':share,'layout':name,'validation':val,'holdout_learn':score(ho,maps,hot,budget),'official':score(te,maps,hot,budget),'moved_records':[int(np.sum(m!=ids)) for m in maps], 'forward_maps_bytes':2*n*4}
    options.append(record);rows.append(record)
  sel=min(options,key=lambda r:(sum(r['validation']['miss']),r['layout']!='id',r['hot_share'],r['layout']))
  control=min((r for r in options if r['layout'] in ('id','spatial','frequency')),key=lambda r:sum(r['validation']['miss']))
  s={'steps':steps,'budget':budget,'selected':sel['layout'],'share':sel['hot_share'],'control':control['layout'],'control_share':control['hot_share'],'validation':[sum(control['validation']['miss']),sum(sel['validation']['miss'])],'held_learn':[sum(control['holdout_learn']['miss']),sum(sel['holdout_learn']['miss'])],'official':[sum(control['official']['miss']),sum(sel['official']['miss'])],'recall':testrec,'official_trace':testid,'train_trace':trainid,'validation_trace':validid,'held_trace':heldid}
  summary.append(s);print(s,flush=True)
(out/'replay.json').write_text(json.dumps({'graph_sha256':hashlib.sha256(raw).hexdigest(),'split_indices':split.tolist(),'rows':rows,'selection':summary},indent=2)+'\n')
