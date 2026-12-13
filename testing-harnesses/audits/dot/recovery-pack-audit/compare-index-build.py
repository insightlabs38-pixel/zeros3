import json,re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median

study=sys.argv[1]
assert study in ("2839","2840","2841")
d=defaultdict(dict)
for f in sys.argv[2:]:
    for l in Path(f).read_text().splitlines():
        if f'MA{study} ' not in l:continue
        r=dict(re.findall(r'(\w+)=([\w.\-]+)',l))
        k=(r['rows'],r.get('kind',r.get('shape')))
        z=r['arm'],int(r['pair'])
        assert z not in d[k]
        d[k][z]=r
assert len(d)==4
out={}
for k,m in sorted(d.items()):
    assert set(m)=={(a,i) for a in ('stock','raw40') for i in range(6)}
    exact={}
    for f in ('rows','samples' if study=='2839' else 'reps','exact'):
        vals={r[f] for r in m.values()};assert len(vals)==1;exact[f]=vals.pop()
    ms={}
    for key in ('alloc','cpu','wall'):
        a,b=([int(m[z,i][key]) for i in range(6)] for z in ('stock','raw40'))
        ms[key]=dict(stock=a,raw40=b,ratio=median(y/x for x,y in zip(a,b)) if min(a)>0 else None,
                     wins=sum(y<x for x,y in zip(a,b)),owner_median=median(a),candidate_median=median(b))
    out['/'.join(k)]=dict(exact=exact,metrics=ms)
print(json.dumps(out,indent=2))
