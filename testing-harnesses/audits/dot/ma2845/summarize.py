import json,re,sys
from pathlib import Path
from statistics import median

out={}
for f in map(Path,sys.argv[1:]):
    rows={}
    for ln in f.read_text().splitlines():
        if 'MA2845 ' not in ln:continue
        r=dict(re.findall(r'(\w+)=([\w.\-]+)',ln));k=r['arm'],int(r['pair'])
        assert k not in rows
        rows[k]=r
    assert set(rows)=={(a,i) for a in ('stock','word') for i in range(6)},f.name
    exact={}
    for field in ('rows','shape','exact','reps'):
        vals={r[field] for r in rows.values()};assert len(vals)==1,(f.name,field,vals)
        exact[field]=vals.pop()
    ms={}
    for f0 in ('alloc','cpu','wall'):
        x,y=([int(rows[a,i][f0]) for i in range(6)] for a in ('stock','word'))
        ms[f0]=dict(stock=x,candidate=y,ratio=median(b/a for a,b in zip(x,y)) if min(x)>0 else None,
                    wins=sum(b<a for a,b in zip(x,y)),stock_median=median(x),candidate_median=median(y))
    out[f.stem]=dict(exact=exact,metrics=ms)
assert len(out)==8
print(json.dumps(out,indent=2))
