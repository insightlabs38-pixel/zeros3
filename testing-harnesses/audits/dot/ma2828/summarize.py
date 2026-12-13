from collections import defaultdict
import json
from pathlib import Path
import re
from statistics import median
import sys

cells=defaultdict(dict)
for file in map(Path,sys.argv[1:]):
    for line in file.read_text().splitlines():
        if ' MA2828 shape=' not in line:continue
        r=dict(re.findall(r'(\w+)=([\w-]+)',line))
        k=r['arm'],int(r['pair'])
        assert k not in cells[r['shape']]
        cells[r['shape']][k]=r
assert set(cells)=={'tiny','singleton','medium','mostly-hot','crossover','large','many'}
arms=('stock','indexed','grouped','guarded')
out={}
for cell,rows in sorted(cells.items()):
    assert set(rows)=={(a,i) for a in arms for i in range(6)}
    exact={}
    for f in ('rows','doomed','marks','reps'):
        x={r[f] for r in rows.values()}
        assert len(x)==1,(cell,f,x)
        exact[f]=x.pop()
    metrics={}
    for key in ('alloc','cpu'):
        a=[int(rows['stock',i][key]) for i in range(6)]
        m={}
        for arm in arms[1:]:
            b=[int(rows[arm,i][key]) for i in range(6)]
            m[arm]=dict(stock=a,trial=b,ratio=median(y/x for x,y in zip(a,b)),wins=sum(y<x for x,y in zip(a,b)))
        metrics[key]=m
    out[cell]=dict(exact=exact,metrics=metrics)
print(json.dumps(out,indent=2))
