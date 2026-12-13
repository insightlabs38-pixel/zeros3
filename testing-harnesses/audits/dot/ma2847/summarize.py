import json,re,sys
from statistics import median
from collections import defaultdict
from pathlib import Path

d=defaultdict(dict)
for f in sys.argv[1:]:
    for ln in Path(f).read_text().splitlines():
        if "MA2847 packs=" not in ln:continue
        r=dict(re.findall(r'(\w+)=([\w-]+)',ln))
        k=r['arm'],int(r['pair'])
        assert k not in d[r['packs']]
        d[r['packs']][k]=r
assert set(d)=={"192","2048"}
out={}
for lane,rows in sorted(d.items()):
    assert set(rows)=={(a,i) for a in ('stock','placebo','word') for i in range(6)}
    exact={}
    for f in ('packs','loops','id','signed'):
        s={r[f] for r in rows.values()};assert len(s)==1
        exact[f]=s.pop()
    ms={}
    for a in ('placebo','word'):
        ms[a]={}
        for f in ('alloc','cpu','wall'):
            x,y=([int(rows[z,i][f]) for i in range(6)] for z in ('stock',a))
            ms[a][f]=dict(stock=x,trial=y,ratio=median(b/a for a,b in zip(x,y)),wins=sum(b<a for a,b in zip(x,y)),stock_median=median(x),trial_median=median(y))
    out[lane]=dict(exact=exact,metrics=ms)
print(json.dumps(out,indent=2))
