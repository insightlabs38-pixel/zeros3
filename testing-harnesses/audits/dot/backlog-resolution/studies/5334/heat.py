import pathlib,json,hashlib,collections,numpy as np
base=pathlib.Path(__file__).resolve().parents[1];p=base/'5326/placement.py';ns={'__file__':str(p)}
exec(compile(p.read_text().split('results=[]; data=[]',1)[0],str(p),'exec'),ns)
X,Q,L=ns['sift'];c=ns['train'](L,256);qcd=np.stack([np.sum((c.astype(np.float64)-q)**2,axis=1) for q in Q]);choice=np.argsort(qcd,axis=1,kind='stable')
assert np.array_equal(X,X.astype(np.uint8)) and np.array_equal(L,L.astype(np.uint8))
rng=np.random.default_rng(5334);order=rng.permutation(len(X));gens=[X.copy()]
for j,n in enumerate((64,256,1024)):
 Y=gens[-1].copy();Y[order[:n]]=L[j*1024:j*1024+n];gens.append(Y)
# Preserve stable source slot order, actual values. Identical raw blocks share exact digest.
blocks={};roots=[];traces=[]
for Y in gens:
 ids=ns['ns']['assign'](Y,c);logical=[]
 for i in range(0,len(Y),64):
  b=Y[i:i+64].astype(np.uint8).tobytes();h=hashlib.sha256(b).hexdigest();assert blocks.setdefault(h,len(b))==len(b);logical.append(h)
 roots.append({'root':hashlib.sha256(Y.tobytes()).hexdigest(),'blocks':logical})
 for j in (2,4,16):
  queries=[]
  for qi in range(len(Q)):
   cand=np.flatnonzero(np.isin(ids,choice[qi,:j]));pids=np.unique(cand//64);queries.append([logical[k] for k in pids])
  traces.append((len(roots)-1,j,queries))
lookup={(g,j):q for g,j,q in traces}
# Fixed exact query-order schedules, synthetic workload placement changes while genuine query vectors unchanged.
def events(probe):
 out=[]
 for i in range(300):
  phase=i//100;g=([0,0,0,1,2,3] if phase==0 else [2,2,2,3,0,1] if phase==1 else [1,1,1,0,2,3])[i%6];out.append((g,i%100,lookup[g,probe][i%100]))
 return out
def experiment(probe,policy,decay,persist,cap):
 gheat=[0.0]*4;heat=collections.defaultdict(float);cache=set();spent=0;hit=0;requested=0;relocation=0;epoch=[]
 for i,(g,q,need) in enumerate(events(probe)):
  if i in (100,200):
   # Real restart model: all local cache entries lost, durable telemetry may survive.
   cache=set()
   if not persist:gheat=[0.0]*4;heat.clear()
  if i%20==0:
   gheat=[x*decay for x in gheat];heat=collections.defaultdict(float,{k:v*decay for k,v in heat.items() if v*decay>1e-10})
   if policy=='generation':
    # Spread generation demand across all its physical blocks, preserving sharing.
    score=collections.defaultdict(float)
    for gi,r in enumerate(roots):
     for h in set(r['blocks']):score[h]+=gheat[gi]/max(1,len(set(r['blocks'])))
   else:score=heat
   selected=set();used=0
   for h,v in sorted(score.items(),key=lambda x:(-x[1]/blocks[x[0]],x[0])):
    if v<=0:continue
    if used+blocks[h]<=cap:selected.add(h);used+=blocks[h]
   relocation+=sum(blocks[h] for h in selected-cache);cache=selected
  for h in set(need):
   sz=blocks[h];requested+=sz
   if h in cache:hit+=sz
   else:spent+=sz
   heat[h]+=sz
  gheat[g]+=sum(blocks[h] for h in set(need))
  if i%100==99:epoch.append({'spent':spent,'hit':hit,'relocation':relocation})
 return {'probe':probe,'policy':policy,'decay':decay,'persist':persist,'capacity_bytes':cap,'requested_bytes':requested,'origin_read_bytes':spent,'local_hit_bytes':hit,'relocation_bytes':relocation,'total_external_bytes':spent+relocation,'epochs':epoch}
out=[]
for p in (2,4,16):
 for pol in ('generation','digest'):
  for d in (.25,.65,1.0):
   for keep in (False,True):
    r=experiment(p,pol,d,keep,sum(blocks.values())//4);out.append(r);print(p,pol,d,keep,round(r['total_external_bytes']/r['requested_bytes'],4),flush=True)
(base/'5334/out/heat.json').write_text(json.dumps({'roots':roots,'unique_blocks':len(blocks),'unique_bytes':sum(blocks.values()),'logical_bytes':sum(sum(blocks[h] for h in r['blocks']) for r in roots),'arms':out},separators=(',',':'))+'\n')
