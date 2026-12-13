"""Check each paired full-reload or ordinal-index cell before aggregation."""
import argparse
import json
from collections import defaultdict
from pathlib import Path
import re
from statistics import median

p=argparse.ArgumentParser(description=__doc__)
p.add_argument("study",choices=("2833","2835","2836"))
p.add_argument("logs",type=Path,nargs="+")
a=p.parse_args()
d=defaultdict(dict)
if a.study=="2833":
    arms=("stock","empty");categories=("packs",);fields=("packs","loops","id","signed")
    costs=("alloc","cpu","wall");n=2
else:
    arms=("stock","fixed","anchored") if a.study=="2835" else ("stock","fixed44","raw40","anchored")
    categories=("rows","shape");fields=("rows","shape","pack","calls","exact");costs=("cpu","ns");n=4
for path in a.logs:
    for l in path.read_text().splitlines():
        if f'MA{a.study} ' not in l:continue
        r=dict(re.findall(r'(\w+)=([\w-]+)',l))
        k='-'.join(r[x] for x in categories); k2=r['arm'],int(r['pair'])
        assert k2 not in d[k]
        d[k][k2]=r
assert len(d)==n,list(d)
out={}
for k,m in sorted(d.items()):
    assert set(m)=={(arm,i) for arm in arms for i in range(6)}
    e={}
    for f in fields:
        v={r[f] for r in m.values()};assert len(v)==1,(k,f,v);e[f]=v.pop()
    ms={}
    for arm in arms[1:]:
        m2={}
        for f in costs:
            x,y=([int(m[z,i][f]) for i in range(6)] for z in (arms[0],arm))
            m2[f]=dict(owner=x,candidate=y,ratio=median(b/a for a,b in zip(x,y)),wins=sum(b<a for a,b in zip(x,y)),owner_median=median(x),candidate_median=median(y))
        ms[arm]=m2
    out[k]=dict(exact=e,metrics=ms)
print(json.dumps(out,indent=2))
