#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import json
import sys

runs = defaultdict(dict)
fields = 'elapsed_ns cpu_ns allocated selected output_packs written kept'.split()
for line in Path(sys.argv[1]).read_text().splitlines():
    if 'MA2732 lane=' not in line:
        continue
    d = dict(x.split('=',1) for x in line.split('MA2732 ',1)[1].split())
    k = (d.pop('lane'),int(d.pop('worker')),int(d.pop('pair')))
    arm = d.pop('arm')
    assert arm in ('owner','pack') and arm not in runs[k], (k,arm)
    assert set(d) == set(fields) | {'sha256'}
    runs[k][arm] = {x:int(v) if x in fields else v for x,v in d.items()}
lanes = ['bounded','consolidation','raw-pricing']
expected = {(lane,w,i) for lane in lanes for w in [1,4] for i in range(6)}
assert set(runs) == expected, (expected - set(runs),set(runs)-expected)
out = {}
for lane in lanes:
    exact = None
    for workers in (1,4):
        t = {}
        pairs = [runs[lane,workers,i] for i in range(6)]
        for pair in pairs:
            assert set(pair) == {'owner','pack'}
            for row in pair.values():
                e = {f:row[f] for f in ['selected','output_packs','written','kept','sha256']}
                if exact is None:
                    exact = e
                # Worker count appears in some reports. Compare exact JSON
                # within a worker count, and physical counters across both.
                assert all(e[k] == exact[k] for k in e if k != 'sha256'), (lane, workers,e,exact)
                assert e['sha256'] == pairs[0]['owner']['sha256'], (lane,workers,e)
        t['exact'] = {**exact,'sha256':pairs[0]['owner']['sha256']}
        for key,threshold in [('elapsed_ns',1.08),('cpu_ns',1.05),('allocated',None)]:
            r = [d['pack'][key]/d['owner'][key] for d in pairs]
            t[key] = dict(paired_median_ratio=median(r), slower=sum(x>1 for x in r),
                          owner_median=median([d['owner'][key] for d in pairs]),
                          pack_median=median([d['pack'][key] for d in pairs]),
                          fails_gate=threshold is not None and median(r)>threshold and sum(x>1 for x in r)>=5)
        out[f'{lane}/{workers}'] = t
print(json.dumps(out,indent=2,sort_keys=True))
