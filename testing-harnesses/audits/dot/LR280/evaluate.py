#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import re,sys

old,new=map(Path,sys.argv[1:])
modes=('windows','union','cover','whole')
def parse(folder, marker):
    geo={}; obs=defaultdict(list); ids={}
    logs=list(folder.glob("pin-*.log"))
    assert len(logs)==2
    for f in logs:
        raw=f.read_text()
        assert '\nPASS\n' in raw
        for l in raw.splitlines():
            if f'{marker} ' not in l: continue
            d=dict(re.findall(r'(\w+)=(\S+)',l))
            name=d['file']
            if 'input' in d:
                id_=(d['input'],d['root'],d['sourceB'])
                assert ids.setdefault(name,id_)==id_
                continue
            key=(name,d['shape'],int(d['n']),d['mode'])
            if f'{marker} geom ' in l:
                g=tuple(int(d[k]) for k in ('calls','recipeB','segments','expandedPlain','expandedPacked','logical'))+(d['hold']=='true',)
                assert geo.setdefault(key,g)==g
                continue
            assert int(d["exact"])==key[2]
            obs[f.stem,key].append((int(d['cpuNS']),int(d['allocB'])))
    assert all(len(a)==4 for a in obs.values())
    return geo,obs,ids

_,training,oldids=parse(old,'LR279')
geo,hold,ids=parse(new,'LR280')
assert all(ids[k]==v for k,v in oldids.items())
assert len(geo)==6*2*6*4
assert len(training)==3*2*6*5*2
assert len(hold)==3*2*6*5*2

def feats(g):
    calls,recipe,segs,plain,packed,logical,_=g
    return 1.,float(calls),calls*recipe/1024,segs,plain/1024,packed/1024,logical/1024
def measured(rows,pin,key,which):
    a=rows[pin,key]
    if key[-1]=='windows':
        a=a+rows[pin,key[:-1]+('alias',)]
    return median(x[which] for x in a)

# Freeze this model and its nonnegative schedule before reading holdout times.
tr=[(feats(geo[k]),measured(training,p,k,0)) for p,k in training if k[-1] in modes]
scales=[max(max(v[j] for v,y in tr),1) for j in range(len(tr[0][0]))]
_x=[tuple(x/s/y for x,s in zip(v,scales)) for v,y in tr]
beta=[0.]*len(scales); pred=[0.]*len(tr)
for _ in range(3000):
    for j in range(len(beta)):
        col=[x[j] for x in _x]
        norm=sum(x*x for x in col)
        if not norm:continue
        v=max(0,beta[j]+sum(x*(1-u) for x,u in zip(col,pred))/norm)
        delta=v-beta[j]
        pred=[p+delta*x for p,x in zip(pred,col)]
        beta[j]=v
coeff=[b/s for b,s in zip(beta,scales)]
print('# model nonnegative',*map(lambda x:f'{x:.5f}',coeff))
print('pin\tfile\tshape\tbatch\toracle\tmodel\tsimple\tmodelRegret\tsimpleRegret\tmodelRelWindows\tsimpleRelWindows\tmodelHeapRel')
p={}
for pin,key in hold:
    if key[-1]!='windows':continue
    targets={m:key[:-1]+(m,) for m in modes}
    assert all(geo[k][-1] for k in targets.values())
    obs={m:measured(hold,pin,k,0) for m,k in targets.items()}
    alloc={m:measured(hold,pin,k,1) for m,k in targets.items()}
    pred={m:sum(a*b for a,b in zip(feats(geo[k]),coeff)) for m,k in targets.items()}
    oracle=min(obs,key=obs.get); model=min(pred,key=pred.get)
    simple='cover' if geo[targets['cover']][5] <= 128*1024 else ('union' if geo[targets['union']][0] <= .85*key[2] else 'windows')
    print(pin,*key[:-1],oracle,model,simple,*[f'{x:.4f}' for x in (obs[model]/obs[oracle],obs[simple]/obs[oracle],obs[model]/obs['windows'],obs[simple]/obs['windows'],alloc[model]/alloc['windows'])],sep='\t')
