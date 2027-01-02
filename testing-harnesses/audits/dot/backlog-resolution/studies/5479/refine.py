import pathlib,hashlib
p=pathlib.Path(__file__).resolve().parents[1]/'5478/replay.py'
ns={'__file__':str(p)}
exec(compile(p.read_text().split('rows=[];summary=[]',1)[0],str(p),'exec'),ns)
import json, numpy as np
base=ns['base'];out=base/'5479/out';n=ns['n'];sp=ns['pages'](ns['spatial'](np.arange(n)))
def refine(ts,kind,hot):
 W=np.zeros((n,len(ts)),dtype=np.int16)
 for i,t in enumerate(ts): W[list(set(t[kind])),i]=1
 W[list(hot)]=0
 m=sp.copy();pg=[list(map(int,np.flatnonzero(m==i))) for i in range(n//64)]
 counts=np.stack([W[a].sum(axis=0) for a in pg],axis=0).astype(np.int16)
 initial=int(np.count_nonzero(counts));start=initial;swaps=0
 rnd=np.random.default_rng(5479+kind)
 for _ in range(2):
  for v in rnd.permutation(n):
   v=int(v);old=int(m[v]);w=W[v]
   if not w.any():continue
   # pages already covering these scopes are candidate destinations.
   overlap=(counts>0)@w
   order=np.argsort(-overlap,kind='stable')[:9]
   best=(0,-1)
   for b in order:
    b=int(b)
    if b==old:continue
    partners=np.array(pg[b],dtype=np.int32)
    # Candidates of varying access profile; exact evaluate each, no optimistic score.
    # Include deterministic random partners and the four least overlapping with current page.
    g=(counts[old]>0).astype(np.int16)
    affinity=W[partners]@g
    least=partners[np.argsort(-affinity,kind='stable')[:4]]
    cand=np.unique(np.concatenate([least,rnd.choice(partners,4,replace=False)]))
    ov=W[cand];old2=counts[old]-w+ov;new2=counts[b]+w-ov
    before=np.count_nonzero(counts[old])+np.count_nonzero(counts[b])
    delta=np.count_nonzero(old2,axis=1)+np.count_nonzero(new2,axis=1)-before
    i=int(np.argmin(delta));pair=(int(delta[i]),int(cand[i]))
    if pair[0]<best[0]:best=pair
   if best[0]<0:
    u=best[1];b=int(m[u]);assert b!=old
    counts[old]+=W[u]-w;counts[b]+=w-W[u]
    pg[old].remove(v);pg[old].append(u);pg[b].remove(u);pg[b].append(v)
    m[v]=b;m[u]=old;start+=best[0];swaps+=1
 assert all(len(x)==64 for x in pg) and sorted(x for q in pg for x in q)==list(range(n))
 actual=int(np.count_nonzero(np.stack([W[a].sum(axis=0) for a in pg])))
 assert actual==start and actual<=initial and np.all(np.bincount(m)==64)
 return m,{'training_before':initial,'training_after':actual,'swaps':swaps,'moved':int(np.sum(m!=sp))}
rows=[];selected=[]
for steps in (64,128):
 tr,_,_=ns['trace'](ns['train'],steps);va,_,_=ns['trace'](ns['valid'],steps);ho,_,_=ns['trace'](ns['held'],steps);te,rec,digest=ns['trace'](ns['Q'],steps)
 ranks=[np.argsort(-np.bincount([v for t in tr for v in t[k]],minlength=n),kind='stable') for k in range(2)]
 for budget in (256,1024,2048):
  choices=[]
  for share in (0,.25,.5):
   hot=[set(map(int,r[:int(budget*share)])) for r in ranks]
   maps=[];stats=[]
   for kind in range(2):
    m,s=refine(tr,kind,hot[kind]);maps.append(m);stats.append(s)
   for mask in (0,1,2,3):
    layout=[maps[k] if mask&(1<<k) else sp for k in range(2)]
    z={'steps':steps,'budget':budget,'share':share,'refine_mask':mask,'stats':stats,'validation':ns['score'](va,layout,hot,budget),'held':ns['score'](ho,layout,hot,budget),'official':ns['score'](te,layout,hot,budget)}
    choices.append(z);rows.append(z)
  control=min((r for r in choices if r['refine_mask']==0),key=lambda r:sum(r['validation']['miss']))
  winner=min(choices,key=lambda r:(sum(r['validation']['miss']),r['refine_mask']!=0,r['share'],r['refine_mask']))
  s={'steps':steps,'budget':budget,'control':control,'selected':winner,'recall':rec,'official_trace':digest}
  selected.append(s);print(steps,budget, 'selected',winner['refine_mask'],winner['share'],'validation',control['validation']['miss'],winner['validation']['miss'],'held',control['held']['miss'],winner['held']['miss'],'official',control['official']['miss'],winner['official']['miss'],flush=True)
(out/'refine.json').write_text(json.dumps({'rows':rows,'selected':selected},indent=2)+'\n')
