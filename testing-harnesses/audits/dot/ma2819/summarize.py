#!/usr/bin/env python3
import json, re, sys
from collections import defaultdict
from statistics import median

d = defaultdict(dict)
for line in open(sys.argv[1]):
    if ' MA2819 shape=' not in line:
        continue
    r = dict(re.findall(r'(\w+)=([\w-]+)', 'shape=' + line.split('MA2819 shape=',1)[1]))
    k = r['arm'], int(r['pair'])
    assert k not in d[r['shape']]
    d[r['shape']][k] = r
assert set(d) == {'raw-small','compressed-small','wide-last','wide-mixed'}
summary = {}
for k,m in sorted(d.items()):
    assert len(m)==12
    exact = {}
    for kf in ('id','encoded','records','scans'):
        s={r[kf] for r in m.values()}
        assert len(s)==1
        exact[kf]=s.pop()
    assert k != 'compressed-small' or int(exact['encoded']) > 0
    rows={}
    for key in ('alloc','cpu','wall'):
        a,b=([int(m[x,i][key]) for i in range(6)] for x in ('stock','sized'))
        rows[key]=dict(stock=a,sized=b,stock_median=median(a),sized_median=median(b),
                       ratio=median(y/x for x,y in zip(a,b)),wins=sum(y<x for x,y in zip(a,b)))
    summary[k] = dict(exact=exact, metrics=rows)
print(json.dumps(summary,indent=2))
