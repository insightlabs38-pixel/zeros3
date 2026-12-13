import json,re,collections,statistics as st,sys
from pathlib import Path
rows=collections.defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
    if 'MA2788 arm=' not in l:continue
    x=dict(re.findall(r'(\w+)=([\w-]+)',l))
    k=x.pop('budget'),x.pop('phase')
    h=x.pop('arm'),int(x.pop('pair'))
    assert h not in rows[k];rows[k][h]={a:int(b) for a,b in x.items()}
assert len(rows)==6
out={}
for k,r in sorted(rows.items()):
    assert len(r)==32
    for f in ('hits','rows','bytes','requests'):assert len({m[f] for m in r.values()})==1
    x={}
    for arm in ('owner','pointer','value','placebo'):
        z={}
        for f in ('cpu','wall','alloc'):
            a,b=([r[n,i][f] for i in range(8)] for n in ('owner',arm))
            z[f]=dict(vals=b,owner=a,ratio=st.median(y/x for x,y in zip(a,b)),
                      wins=sum(y<x for x,y in zip(a,b)),diff=st.median(y-x for x,y in zip(a,b)))
        x[arm]=z
    out['/'.join(k)]=x
print(json.dumps(out,indent=2))
