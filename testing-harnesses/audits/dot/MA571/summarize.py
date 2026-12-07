#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import re,sys
q=Path(sys.argv[1])
data={}; identities={}
for arm in ('base','native','alias'):
    rows=defaultdict(lambda:defaultdict(list)); ids=defaultdict(dict); run=0
    for l in (q/f'{arm}.bench.log').read_text().splitlines():
        if l=='PASS': run+=1; continue
        if 'MA571 file=' not in l: continue
        x=dict(re.findall(r'(\w+)=(\S+)',l)); f=x['file']
        if 'cycle' not in x:
            assert f not in ids[run]
            ids[run][f]=tuple(x[k] for k in ('input','root','meta','components')); continue
        vals=rows[run][f]
        assert int(x['cycle'])==len(vals)
        vals.append(x)
    assert run==2 and ids[0]==ids[1] and len(ids[0])==2
    assert all(len(v)==8 for r in rows.values() for v in r.values())
    data[arm]=rows; identities[arm]=ids[0]
assert identities['base']==identities['native']==identities['alias']
print('file\tmetric\tbase\tnative\tnativeP0\tnativeP1\taliasP0\taliasP1')
for f in sorted(identities['base']):
    for k in ('hashCPU','cpuNS','wallNS','allocB','allocs'):
        v=[[median(int(x[k]) for x in data[arm][r][f]) for r in range(2)] for arm in ('base','native','alias')]
        print(f,k,median(v[0]),median(v[1]),*[round(a/b,6) for r in v[1:] for a,b in zip(r,v[0])],sep='\t')
