#!/usr/bin/env python3
"""Role-local admission at the same charged XD program budget."""
from collections import OrderedDict, Counter
import json
import random

def make_trace(kind, seed):
    rng=random.Random(seed)
    es=[]
    for i in range(18000):
        p=i//4500
        foreground=i%3==0
        if foreground:
            k=int(rng.random()**2*(48 if kind!='filling' else 300))
            if kind=='shifted': k+=p*96
            scan=i%42==0
        else:
            scan=False
            if kind in ('overlap','shifted') and i%9!=2:
                k=int(rng.random()**2*48)+(p*96 if kind=='shifted' and i%4 else 0)
            elif kind=='burst' and i%193<80:
                k=1000+i
            else:
                k=1000+(i%128)
        size=(8+(k*2654435761)%27)*4096
        es.append((int(not foreground),k,size,scan))
    return es

def replay(events,cap,mode):
    qs=[OrderedDict(),OrderedDict()]
    ghosts=[OrderedDict(),OrderedDict()]
    size=0
    cnt=Counter()
    for role,key,n,scan in events:
        route=role if mode=='borrow' else 0
        hit=next((j for j,q in enumerate(qs) if key in q),None)
        label=('fg','bg')[role]
        stat='hit' if hit is not None else 'decode'
        cnt[label+'_'+stat]+=1
        if mode=='probe' and role: continue
        if hit is not None:
            if mode=='shared' or not role or hit==1:
                actual=qs[hit].pop(key);qs[route][key]=actual
            assert len(qs[0])+len(qs[1])>0
            continue
        if not scan and key not in ghosts[route]:
            ghosts[route][key]=True
            if len(ghosts[route])>4096: ghosts[route].popitem(last=False)
            continue
        if n>cap:continue
        if mode=='borrow' and role and size+n-sum(qs[1].values())>cap:
            cnt['bg_protected_reject']+=1
            continue
        while size+n>cap:
            victim=1 if qs[1] else 0
            assert not (mode=='borrow' and role and victim==0)
            _,v=qs[victim].popitem(last=False)
            size-=v
            cnt['evict_'+str(victim)]+=1
        qs[route][key]=n
        size+=n
        cnt[label+'_admit']+=1
        assert size<=cap
    assert size==sum(sum(q.values()) for q in qs) and not (qs[0].keys()&qs[1].keys())
    return dict(cnt)

answer={}
for trace in ['disjoint','overlap','shifted','filling','burst']:
  for cap in (2,16):
    rows=[]
    for seed in (860,861,862):
        es=make_trace(trace,seed)
        rows.append({m:replay(es, cap<<20,m) for m in ('shared','probe','borrow')})
    answer[f'{trace}:{cap}']={m:{k:sum(r[m][k] for r in rows) for k in ('fg_decode','bg_decode')} for m in rows[0]}
print(json.dumps(answer,indent=2))
