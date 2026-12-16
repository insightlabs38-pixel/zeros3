from pathlib import Path
import re,sys

def parse(path):
    rows,model={},{}
    for l in Path(path).read_text().splitlines():
        if " MA4218 frontier " in l:
            q=dict(re.findall(r'(\w+)=([^\s]+)',l))
            k=q.pop('family'),q.pop('geometry'),float(q.pop('weight'))
            assert k not in rows
            rows[k]=q
        elif " MA4218 synthetic " in l:
            q=dict(re.findall(r'(\w+)=([^\s]+)',l))
            model[q.pop('family'),q.pop('mode')]=q
    assert len(rows)==66 and len(model)==6
    return rows,model

def canonical(choices):
    compact=[]
    for elem in choices.split(','):
        id,*bases=elem.split('/')
        compact.append((id,tuple(sorted(bases))))
    return tuple(sorted(compact))
a,b=map(parse,sys.argv[1:])
r,p=a;q,v=b
assert p==v and r.keys()==q.keys()
diff=[]
for k in r:
    x,y=r[k],q[k]
    assert canonical(x['choices'])==canonical(y['choices'])
    assert all(x[a]==y[a] for a in ('zn7','bytes','count'))
    if x!=y:
        assert x['choices']!=y['choices']
        diff.append(k)
print('normal/race rows',len(r),'base-order differences',len(diff),diff)
for fam in ('pythia','olmo'):
    for w in sorted({k[2] for k in r}):
        keys=[(fam,g,w) for g in ('stock','pieces','layout')]
        for d in (r,q):
            modes=[d[k] for k in keys]
            assert len({canonical(x['choices']) for x in modes})==1
        print(fam,w,*((r[k]['zn7'],r[k]['bytes'],r[k]['cold4'],q[k]['cold4']) for k in keys))
    print('synthetic',fam,p[fam,'stock'])
